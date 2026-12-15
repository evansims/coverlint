package lines

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/evansims/coverlint/internal/record"
)

const (
	FileName       = "coverlint-lines.json"
	Schema         = 1
	MaxBytes       = 32 << 20
	MaxFiles       = record.MaxFiles
	MaxRunsPerFile = 200_000
	MaxRuns        = 5_000_000
	MaxLine        = 10_000_000
	KindGo         = "go"
	KindLines      = "lines"
)

var ErrTooLarge = errors.New("the line data is larger than 32 MiB")

var errRun = errors.New("lines: a run is not three numbers")

var fieldPattern = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)

type Data struct {
	Schema           int    `json:"schema"`
	WorkingDirectory string `json:"working_directory,omitempty"`
	Files            []File `json:"files"`
}

type File struct {
	Path   string     `json:"path"`
	Kind   string     `json:"kind"`
	Counts bool       `json:"counts"`
	Lines  [][3]int64 `json:"lines"`
}

func (d *Data) Encode(w io.Writer) error {
	if err := d.Validate(); err != nil {
		return err
	}
	out := *d
	if out.Files == nil {
		out.Files = []File{}
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(&out); err != nil {
		return fmt.Errorf("lines: %w", err)
	}
	if buf.Len() > MaxBytes {
		return fmt.Errorf("lines: %w once encoded", ErrTooLarge)
	}
	_, err := buf.WriteTo(w)
	return err
}

func Decode(r io.Reader) (*Data, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("lines: %w", err)
	}
	if len(data) > MaxBytes {
		return nil, ErrTooLarge
	}
	if !utf8.Valid(data) {
		return nil, errors.New("lines: not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var d Data
	if err := dec.Decode(&d); err != nil {
		return nil, decodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("lines: trailing data after the object")
	}
	if err := checkShape(data); err != nil {
		return nil, err
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return &d, nil
}

func (d *Data) Validate() error {
	if err := d.validate(); err != nil {
		return fmt.Errorf("lines: %w", err)
	}
	return nil
}

func (f File) At(line int64) (count int64, ok bool) {
	i := sort.Search(len(f.Lines), func(i int) bool { return f.Lines[i][1] >= line })
	if i < len(f.Lines) && f.Lines[i][0] <= line {
		return f.Lines[i][2], true
	}
	return 0, false
}

func (f File) End() int64 {
	if len(f.Lines) == 0 {
		return 0
	}
	return f.Lines[len(f.Lines)-1][1]
}

func (f File) Uncovered() [][2]int64 {
	var ranges [][2]int64
	for _, run := range f.Lines {
		if run[2] != 0 {
			continue
		}
		if n := len(ranges); n > 0 && ranges[n-1][1]+1 == run[0] {
			ranges[n-1][1] = run[1]
			continue
		}
		ranges = append(ranges, [2]int64{run[0], run[1]})
	}
	return ranges
}

func (f File) UncoveredLines() int64 {
	var lines int64
	for _, run := range f.Lines {
		if run[2] == 0 {
			lines += run[1] - run[0] + 1
		}
	}
	return lines
}

func (d *Data) validate() error {
	if d.Schema != Schema {
		return fmt.Errorf("schema %d is not %d", d.Schema, Schema)
	}
	if d.WorkingDirectory != "" {
		if err := record.CheckRepoPath(d.WorkingDirectory); err != nil {
			return fmt.Errorf("working_directory %w", err)
		}
	}
	if len(d.Files) > MaxFiles {
		return fmt.Errorf("files has more than %d entries", MaxFiles)
	}
	seen := make(map[string]bool, len(d.Files))
	runs := 0
	for i, f := range d.Files {
		if seen[f.Path] {
			return fmt.Errorf("files[%d].path is a duplicate", i)
		}
		seen[f.Path] = true
		runs += len(f.Lines)
		if runs > MaxRuns {
			return fmt.Errorf("the files have more than %d runs in all", MaxRuns)
		}
		if err := f.validate(); err != nil {
			return fmt.Errorf("files[%d].%w", i, err)
		}
	}
	return nil
}

func (f File) validate() error {
	if err := record.CheckPath(f.Path); err != nil {
		return fmt.Errorf("path %w", err)
	}
	if f.Kind != KindGo && f.Kind != KindLines {
		return fmt.Errorf("kind is not %s or %s", KindGo, KindLines)
	}
	if len(f.Lines) > MaxRunsPerFile {
		return fmt.Errorf("lines has more than %d runs", MaxRunsPerFile)
	}
	var prev int64
	for i, run := range f.Lines {
		start, end, count := run[0], run[1], run[2]
		switch {
		case start < 1:
			return fmt.Errorf("lines[%d] starts below line 1", i)
		case end < start:
			return fmt.Errorf("lines[%d] ends before it starts", i)
		case end > MaxLine:
			return fmt.Errorf("lines[%d] ends above line %d", i, MaxLine)
		case start <= prev:
			return fmt.Errorf("lines[%d] is out of order or overlaps the run before it", i)
		case count < 0:
			return fmt.Errorf("lines[%d] has a negative count", i)
		case count > 1 && !f.Counts:
			return fmt.Errorf("lines[%d] has a count above 1 in a file without counts", i)
		}
		prev = end
	}
	return nil
}

type arity struct{}

func (*arity) UnmarshalJSON(b []byte) error {
	var elems []json.RawMessage
	if err := json.Unmarshal(b, &elems); err != nil || len(elems) != 3 {
		return errRun
	}
	return nil
}

func checkShape(data []byte) error {
	var shape struct {
		Files *[]struct {
			Lines []arity `json:"lines"`
		} `json:"files"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		if errors.Is(err, errRun) {
			return errRun
		}
		return decodeError(err)
	}
	if shape.Files == nil {
		return errors.New("lines: files is missing")
	}
	return nil
}

func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &typeErr):
		field := "a value"
		if len(typeErr.Field) <= 100 && fieldPattern.MatchString(strings.ToLower(typeErr.Field)) {
			field = strings.ToLower(typeErr.Field)
		}
		return fmt.Errorf("lines: %s has the wrong type", field)
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		return errors.New("lines: unknown field")
	}
	return errors.New("lines: not valid JSON")
}

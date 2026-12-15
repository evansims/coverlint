package record

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	Schema            = 1
	FileName          = "coverlint-record.json"
	MaxBytes          = 4 << 20
	MaxFiles          = 20000
	MaxPatchFiles     = 3000
	MaxRanges         = 2000
	MaxViolations     = 32
	MaxPathBytes      = 1024
	MaxViolationBytes = 512
)

type Metric struct {
	Hit   int64 `json:"hit"`
	Total int64 `json:"total"`
}

type Thresholds struct {
	MinCoverage *float64 `json:"min_coverage,omitempty"`
	MinLine     *float64 `json:"min_line,omitempty"`
	MinBranch   *float64 `json:"min_branch,omitempty"`
	MinFunction *float64 `json:"min_function,omitempty"`
	MinPatch    *float64 `json:"min_patch,omitempty"`
	MinDelta    *float64 `json:"min_delta,omitempty"`
}

type File struct {
	Path string  `json:"path"`
	Line *Metric `json:"line"`
}

type PatchFile struct {
	Path       string   `json:"path"`
	ReportPath string   `json:"report_path"`
	Covered    int      `json:"covered"`
	Total      int      `json:"total"`
	Uncovered  [][2]int `json:"uncovered"`
}

type Patch struct {
	Covered int         `json:"covered"`
	Total   int         `json:"total"`
	Files   []PatchFile `json:"files"`
}

type Record struct {
	Schema     int        `json:"schema"`
	Tool       string     `json:"tool"`
	Passed     bool       `json:"passed"`
	Score      float64    `json:"score"`
	Line       *Metric    `json:"line"`
	Branch     *Metric    `json:"branch"`
	Function   *Metric    `json:"function"`
	Thresholds Thresholds `json:"thresholds"`
	Violations []string   `json:"violations"`
	Files      []File     `json:"files"`
	Patch      *Patch     `json:"patch"`
}

var ErrTooLarge = fmt.Errorf("record: larger than %d bytes", MaxBytes)

var toolPattern = regexp.MustCompile(`^(dev|v\d+\.\d+\.\d+)$`)

var fieldPattern = regexp.MustCompile(`^[a-z0-9_]+(\.[a-z0-9_]+)*$`)

func (r *Record) Validate() error {
	if err := r.validate(); err != nil {
		return fmt.Errorf("record: %w", err)
	}
	return nil
}

func (r *Record) Encode(w io.Writer) error {
	if err := r.Validate(); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(r); err != nil {
		return fmt.Errorf("record: %w", err)
	}
	if buf.Len() > MaxBytes {
		return fmt.Errorf("%w once encoded", ErrTooLarge)
	}
	_, err := buf.WriteTo(w)
	return err
}

func Decode(r io.Reader) (*Record, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("record: %w", err)
	}
	if len(data) > MaxBytes {
		return nil, ErrTooLarge
	}
	if !utf8.Valid(data) {
		return nil, errors.New("record: not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var rec Record
	if err := dec.Decode(&rec); err != nil {
		return nil, decodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("record: trailing data after the object")
	}
	if err := checkPairs(data); err != nil {
		return nil, err
	}
	if err := rec.Validate(); err != nil {
		return nil, err
	}
	return &rec, nil
}

func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &typeErr):
		field := "a value"
		if len(typeErr.Field) <= 100 && fieldPattern.MatchString(strings.ToLower(typeErr.Field)) {
			field = strings.ToLower(typeErr.Field)
		}
		return fmt.Errorf("record: %s has the wrong type", field)
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		return errors.New("record: unknown field")
	}
	return errors.New("record: not valid JSON")
}

func checkPairs(data []byte) error {
	var shape struct {
		Patch *struct {
			Files []struct {
				Uncovered [][]json.RawMessage `json:"uncovered"`
			} `json:"files"`
		} `json:"patch"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		return decodeError(err)
	}
	if shape.Patch == nil {
		return nil
	}
	for i, f := range shape.Patch.Files {
		for j, pair := range f.Uncovered {
			if len(pair) != 2 {
				return fmt.Errorf("record: patch.files[%d]: uncovered[%d] is not a pair of line numbers", i, j)
			}
		}
	}
	return nil
}

func (r *Record) validate() error {
	if r.Schema != Schema {
		return fmt.Errorf("schema %d is not %d", r.Schema, Schema)
	}
	if !toolPattern.MatchString(r.Tool) {
		return errors.New("tool is not dev or a vX.Y.Z version")
	}
	if !within(r.Score, 0, 100) {
		return fmt.Errorf("score %v is outside 0 to 100", r.Score)
	}
	metrics := []struct {
		name   string
		metric *Metric
	}{{"line", r.Line}, {"branch", r.Branch}, {"function", r.Function}}
	for _, m := range metrics {
		if err := checkMetric(m.metric); err != nil {
			return fmt.Errorf("%s %w", m.name, err)
		}
	}
	if err := r.Thresholds.validate(); err != nil {
		return err
	}
	if err := checkViolations(r.Violations); err != nil {
		return err
	}
	if err := checkFiles(r.Files); err != nil {
		return err
	}
	if r.Patch != nil {
		return r.Patch.validate()
	}
	return nil
}

func (t Thresholds) validate() error {
	thresholds := []struct {
		name  string
		value *float64
		low   float64
	}{
		{"min_coverage", t.MinCoverage, 0},
		{"min_line", t.MinLine, 0},
		{"min_branch", t.MinBranch, 0},
		{"min_function", t.MinFunction, 0},
		{"min_patch", t.MinPatch, 0},
		{"min_delta", t.MinDelta, -100},
	}
	for _, th := range thresholds {
		if th.value != nil && !within(*th.value, th.low, 100) {
			return fmt.Errorf("thresholds.%s %v is outside %v to 100", th.name, *th.value, th.low)
		}
	}
	return nil
}

func checkViolations(violations []string) error {
	if len(violations) > MaxViolations {
		return fmt.Errorf("violations has more than %d entries", MaxViolations)
	}
	for i, v := range violations {
		if err := checkText(v, MaxViolationBytes); err != nil {
			return fmt.Errorf("violations[%d] %w", i, err)
		}
	}
	return nil
}

func checkFiles(files []File) error {
	if len(files) > MaxFiles {
		return fmt.Errorf("files has more than %d entries", MaxFiles)
	}
	seen := make(map[string]bool, len(files))
	for i, f := range files {
		if err := CheckPath(f.Path); err != nil {
			return fmt.Errorf("files[%d].path %w", i, err)
		}
		if seen[f.Path] {
			return fmt.Errorf("files[%d].path is a duplicate", i)
		}
		seen[f.Path] = true
		if err := checkMetric(f.Line); err != nil {
			return fmt.Errorf("files[%d].line %w", i, err)
		}
	}
	return nil
}

func (p *Patch) validate() error {
	if len(p.Files) > MaxPatchFiles {
		return fmt.Errorf("patch has more than %d files", MaxPatchFiles)
	}
	if err := checkCounts(p.Covered, p.Total); err != nil {
		return fmt.Errorf("patch %w", err)
	}
	seen := make(map[string]bool, len(p.Files))
	covered, total := 0, 0
	for i, f := range p.Files {
		if err := f.validate(); err != nil {
			return fmt.Errorf("patch.files[%d]: %w", i, err)
		}
		if seen[f.Path] {
			return fmt.Errorf("patch.files[%d]: path is a duplicate", i)
		}
		seen[f.Path] = true
		if f.Total > math.MaxInt-total {
			return errors.New("patch.total overflows")
		}
		covered += f.Covered
		total += f.Total
	}
	if p.Covered != covered {
		return fmt.Errorf("patch.covered is %d but its files sum to %d", p.Covered, covered)
	}
	if p.Total != total {
		return fmt.Errorf("patch.total is %d but its files sum to %d", p.Total, total)
	}
	return nil
}

func (f PatchFile) validate() error {
	if err := CheckRepoPath(f.Path); err != nil {
		return fmt.Errorf("path %w", err)
	}
	if err := CheckPath(f.ReportPath); err != nil {
		return fmt.Errorf("report_path %w", err)
	}
	if err := checkCounts(f.Covered, f.Total); err != nil {
		return err
	}
	return checkRanges(f.Uncovered, f.Total-f.Covered)
}

func checkRanges(ranges [][2]int, want int) error {
	if len(ranges) > MaxRanges {
		return fmt.Errorf("uncovered has more than %d ranges", MaxRanges)
	}
	prev, lines := 0, 0
	for i, rg := range ranges {
		start, end := rg[0], rg[1]
		switch {
		case start < 1:
			return fmt.Errorf("uncovered[%d] starts below line 1", i)
		case end < start:
			return fmt.Errorf("uncovered[%d] ends before it starts", i)
		case start <= prev:
			return fmt.Errorf("uncovered[%d] is out of order or overlaps the range before it", i)
		}
		lines += end - start + 1
		prev = end
	}
	if lines != want {
		return fmt.Errorf("uncovered spans %d lines, want %d", lines, want)
	}
	return nil
}

func CheckPath(path string) error {
	return checkText(path, MaxPathBytes)
}

func CheckRepoPath(path string) error {
	if err := CheckPath(path); err != nil {
		return err
	}
	if strings.HasPrefix(path, "/") {
		return errors.New("is absolute")
	}
	if strings.Contains(path, `\`) {
		return errors.New("contains a backslash")
	}
	for segment := range strings.SplitSeq(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("has an empty, . or .. segment")
		}
	}
	return nil
}

func checkText(s string, limit int) error {
	switch {
	case s == "":
		return errors.New("is empty")
	case len(s) > limit:
		return fmt.Errorf("is longer than %d bytes", limit)
	case !utf8.ValidString(s):
		return errors.New("is not valid UTF-8")
	case strings.ContainsFunc(s, unicode.IsControl):
		return errors.New("contains a control character")
	}
	return nil
}

func checkMetric(m *Metric) error {
	if m == nil {
		return nil
	}
	return checkCounts(m.Hit, m.Total)
}

func checkCounts[T int | int64](hit, total T) error {
	if hit < 0 || total < 0 {
		return errors.New("has a negative count")
	}
	if hit > total {
		return errors.New("covers more than its total")
	}
	return nil
}

func within(v, low, high float64) bool {
	return v >= low && v <= high
}

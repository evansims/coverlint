package report

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/strictjson"
)

const (
	SnapshotSchema   = 1
	MaxSnapshotBytes = 64 << 20
	MaxChangeFiles   = 2000
	maxTitleRunes    = 200
	unmatchedPrefix  = "\x00"
)

type Snapshot struct {
	Schema int            `json:"schema"`
	SHA    string         `json:"sha"`
	At     string         `json:"at"`
	Files  []SnapshotFile `json:"files"`
}

type SnapshotFile struct {
	Path       *string    `json:"path"`
	ReportPath string     `json:"report_path"`
	Kind       string     `json:"kind,omitempty"`
	Line       *[2]int64  `json:"line"`
	Page       *PageState `json:"page,omitempty"`
}

type PageState struct {
	SHA    string `json:"sha"`
	Inputs string `json:"inputs"`
}

type PullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
}

type Change struct {
	SHA     string       `json:"sha"`
	At      string       `json:"at"`
	PR      *PullRequest `json:"pr,omitempty"`
	Score   [2]*float64  `json:"score"`
	Files   []FileChange `json:"files"`
	More    int          `json:"more,omitempty"`
	Up      int          `json:"up,omitempty"`
	Down    int          `json:"down,omitempty"`
	Added   int          `json:"added,omitempty"`
	Removed int          `json:"removed,omitempty"`
}

type FileChange struct {
	Path      string    `json:"path"`
	Unmatched bool      `json:"unmatched,omitempty"`
	Was       *[2]int64 `json:"was"`
	Now       *[2]int64 `json:"now"`
}

type ChangeInput struct {
	SHA      string
	At       time.Time
	PR       *PullRequest
	Before   *float64
	After    float64
	Previous *Snapshot
	Current  []SnapshotFile
	Rerun    *Change
}

var errSnapshotTooLarge = fmt.Errorf("report: larger than %d bytes", MaxSnapshotBytes)

var snapshotDecoder = strictjson.Decoder{Prefix: "report", MaxBytes: MaxSnapshotBytes, TooLarge: errSnapshotTooLarge}

var commitPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func (f SnapshotFile) ID() string {
	if f.Path != nil {
		return *f.Path
	}
	return unmatchedPrefix + f.ReportPath
}

func (s *Snapshot) Encode() []byte {
	files := slices.Clone(s.Files)
	slices.SortStableFunc(files, func(a, b SnapshotFile) int {
		return strings.Compare(a.ID(), b.ID())
	})
	head, _ := json.Marshal(struct {
		Schema int    `json:"schema"`
		SHA    string `json:"sha"`
		At     string `json:"at"`
	}{SnapshotSchema, s.SHA, s.At})
	var buf bytes.Buffer
	buf.Write(head[:len(head)-1])
	buf.WriteString(`,"files":[` + "\n")
	for i, f := range files {
		line, _ := json.Marshal(f)
		buf.Write(line)
		if i < len(files)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]}\n")
	return buf.Bytes()
}

func DecodeSnapshot(data []byte) (*Snapshot, error) {
	var s Snapshot
	if _, err := snapshotDecoder.Decode(bytes.NewReader(data), &s); err != nil {
		return nil, err
	}
	if err := checkLinePairs(data); err != nil {
		return nil, err
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("report: %w", err)
	}
	return &s, nil
}

func checkLinePairs(data []byte) error {
	var shape struct {
		Files []struct {
			Line *[]json.RawMessage `json:"line"`
		} `json:"files"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		return snapshotDecoder.Error(err)
	}
	for i, f := range shape.Files {
		if f.Line != nil && len(*f.Line) != 2 {
			return fmt.Errorf("report: files[%d]: line is not a pair of counts", i)
		}
	}
	return nil
}

func (s *Snapshot) validate() error {
	if s.Schema != SnapshotSchema {
		return fmt.Errorf("schema is not %d", SnapshotSchema)
	}
	if !commitPattern.MatchString(s.SHA) {
		return errors.New("sha is not a commit id")
	}
	if _, err := time.Parse(time.RFC3339, s.At); err != nil {
		return errors.New("at is not an RFC 3339 time")
	}
	seen := make(map[string]struct{}, len(s.Files))
	for i, f := range s.Files {
		if err := f.validate(); err != nil {
			return fmt.Errorf("files[%d]: %w", i, err)
		}
		id := f.ID()
		if _, dup := seen[id]; dup {
			return fmt.Errorf("files[%d]: is the same file as an earlier entry", i)
		}
		seen[id] = struct{}{}
	}
	return nil
}

func (f SnapshotFile) validate() error {
	if f.Path == nil && f.ReportPath == "" {
		return errors.New("has neither a path nor a report path")
	}
	if f.Path != nil {
		if err := record.CheckRepoPath(*f.Path); err != nil {
			return fmt.Errorf("path %w", err)
		}
	}
	if f.ReportPath != "" {
		if err := record.CheckPath(f.ReportPath); err != nil {
			return fmt.Errorf("report_path %w", err)
		}
	}
	switch f.Kind {
	case "", "go", "lines":
	default:
		return errors.New("kind is not go or lines")
	}
	if f.Line != nil && (f.Line[0] < 0 || f.Line[0] > f.Line[1]) {
		return errors.New("line has a negative count or covers more than its total")
	}
	if f.Page != nil && !commitPattern.MatchString(f.Page.SHA) {
		return errors.New("page sha is not a commit id")
	}
	return nil
}

func NewPullRequest(number int, title string) *PullRequest {
	if number < 1 {
		return nil
	}
	var b strings.Builder
	runes := 0
	for _, r := range title {
		if runes == maxTitleRunes {
			b.WriteString("…")
			break
		}
		if unicode.IsControl(r) {
			r = ' '
		}
		b.WriteRune(r)
		runes++
	}
	return &PullRequest{Number: number, Title: b.String()}
}

func NewChange(in ChangeInput) Change {
	c := Change{
		SHA:   in.SHA,
		At:    in.At.UTC().Format(time.RFC3339),
		PR:    in.PR,
		Score: [2]*float64{copyOf(in.Before), copyOf(&in.After)},
		Files: []FileChange{},
	}
	if in.Rerun != nil {
		if _, err := time.Parse(time.RFC3339, in.Rerun.At); err == nil {
			c.At = in.Rerun.At
		}
		c.Score[0] = copyOf(in.Rerun.Score[0])
		if c.PR == nil {
			c.PR = copyOf(in.Rerun.PR)
		}
		if in.Rerun.More > 0 {
			for _, f := range in.Rerun.Files {
				f.Was, f.Now = copyOf(f.Was), copyOf(f.Now)
				c.Files = append(c.Files, f)
			}
			c.More, c.Up, c.Down, c.Added, c.Removed = in.Rerun.More, in.Rerun.Up, in.Rerun.Down, in.Rerun.Added, in.Rerun.Removed
			return c
		}
	}
	now := make(map[string]*[2]int64, len(in.Current))
	for _, f := range in.Current {
		now[f.ID()] = f.Line
	}
	was := map[string]FileChange{}
	if in.Previous != nil {
		for _, f := range in.Previous.Files {
			was[f.ID()] = fileChange(f, f.Line)
		}
		for _, f := range in.Current {
			if _, ok := was[f.ID()]; !ok {
				was[f.ID()] = fileChange(f, nil)
			}
		}
	}
	if in.Rerun != nil {
		for _, f := range in.Rerun.Files {
			was[changeID(f)] = FileChange{Path: f.Path, Unmatched: f.Unmatched, Was: f.Was}
		}
	}
	for id, f := range was {
		if samePair(f.Was, now[id]) {
			continue
		}
		f.Was, f.Now = copyOf(f.Was), copyOf(now[id])
		c.tally(f)
		c.Files = append(c.Files, f)
	}
	slices.SortFunc(c.Files, func(a, b FileChange) int {
		return cmp.Or(
			cmp.Compare(movement(b), movement(a)),
			strings.Compare(a.Path, b.Path),
			cmp.Compare(boolRank(a.Unmatched), boolRank(b.Unmatched)),
		)
	})
	if len(c.Files) > MaxChangeFiles {
		c.More = len(c.Files) - MaxChangeFiles
		c.Files = c.Files[:MaxChangeFiles:MaxChangeFiles]
	}
	return c
}

func fileChange(f SnapshotFile, was *[2]int64) FileChange {
	if f.Path != nil {
		return FileChange{Path: *f.Path, Was: was}
	}
	return FileChange{Path: f.ReportPath, Unmatched: true, Was: was}
}

func changeID(f FileChange) string {
	if f.Unmatched {
		return unmatchedPrefix + f.Path
	}
	return f.Path
}

func (c *Change) tally(f FileChange) {
	switch {
	case f.Was == nil:
		c.Added++
	case f.Now == nil:
		c.Removed++
	case f.Was[1] == 0 || f.Now[1] == 0:
	case tenths(*f.Now) > tenths(*f.Was):
		c.Up++
	case tenths(*f.Now) < tenths(*f.Was):
		c.Down++
	}
}

func tenths(p [2]int64) int64 {
	return roundTenths(float64(p[0]) * 100 / float64(p[1]))
}

func roundTenths(percent float64) int64 {
	text := strconv.FormatFloat(percent, 'f', 1, 64)
	n, _ := strconv.ParseInt(strings.Replace(text, ".", "", 1), 10, 64)
	return n
}

func movement(f FileChange) int64 {
	d := uncovered(f.Now) - uncovered(f.Was)
	if d < 0 {
		return -d
	}
	return d
}

func uncovered(p *[2]int64) int64 {
	if p == nil {
		return 0
	}
	return p[1] - p[0]
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func samePair(a, b *[2]int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func copyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func AppendChange(stored []byte, c Change) ([]byte, error) {
	line, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("report: %w", err)
	}
	line = append(line, '\n')
	lines := slices.Collect(bytes.Lines(stored))
	replace := -1
	for i, l := range lines {
		if sha, ok := changeSHA(l); ok && sha == c.SHA {
			replace = i
		}
	}
	if replace < 0 {
		out := slices.Clone(stored)
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		return append(out, line...), nil
	}
	out := make([]byte, 0, len(stored)+len(line))
	for i, l := range lines {
		if i == replace {
			l = line
		}
		out = append(out, l...)
	}
	return out, nil
}

func changeSHA(line []byte) (string, bool) {
	var v struct {
		SHA string `json:"sha"`
	}
	if err := json.Unmarshal(line, &v); err != nil || v.SHA == "" {
		return "", false
	}
	return v.SHA, true
}

func DecodeChanges(stored []byte) []Change {
	var changes []Change
	for line := range bytes.Lines(stored) {
		var c Change
		if err := json.Unmarshal(line, &c); err != nil || c.SHA == "" {
			continue
		}
		for i := range c.Files {
			c.Files[i].Was = possiblePair(c.Files[i].Was)
			c.Files[i].Now = possiblePair(c.Files[i].Now)
		}
		for _, n := range []*int{&c.More, &c.Up, &c.Down, &c.Added, &c.Removed} {
			*n = max(*n, 0)
		}
		changes = append(changes, c)
	}
	return changes
}

func possiblePair(p *[2]int64) *[2]int64 {
	if p == nil || p[0] < 0 || p[0] > p[1] {
		return nil
	}
	return p
}

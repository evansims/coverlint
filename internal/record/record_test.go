package record

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func validData(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func validRecord(t testing.TB) *Record {
	t.Helper()
	rec, err := Decode(bytes.NewReader(validData(t)))
	if err != nil {
		t.Fatalf("valid.json: %v", err)
	}
	return rec
}

func padTo(data []byte, size int) []byte {
	return append(bytes.Clone(data), bytes.Repeat([]byte(" "), size-len(data))...)
}

func ptr(v float64) *float64 { return &v }

func roundTrip(t *testing.T, rec *Record) *Record {
	t.Helper()
	var buf bytes.Buffer
	if err := rec.Encode(&buf); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	again, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode after Encode: %v", err)
	}
	return again
}

func TestDecodeValid(t *testing.T) {
	rec := validRecord(t)

	if rec.Schema != Schema || rec.Tool != "v1.5.0" || rec.Passed || rec.Score != 96.7 {
		t.Errorf("header = %d %q %v %v", rec.Schema, rec.Tool, rec.Passed, rec.Score)
	}
	if rec.Line == nil || *rec.Line != (Metric{Hit: 1271, Total: 1315}) || rec.Branch != nil || rec.Function != nil {
		t.Errorf("metrics = %v %v %v", rec.Line, rec.Branch, rec.Function)
	}
	want := Thresholds{MinCoverage: ptr(90), MinPatch: ptr(80)}
	if !reflect.DeepEqual(rec.Thresholds, want) {
		t.Errorf("thresholds = %+v", rec.Thresholds)
	}
	if len(rec.Violations) != 1 || rec.Violations[0] != "coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)" {
		t.Errorf("violations = %q", rec.Violations)
	}
	if len(rec.Files) != 21 {
		t.Errorf("files = %d, want 21", len(rec.Files))
	}
	var sum Metric
	for _, f := range rec.Files {
		sum.Hit += f.Line.Hit
		sum.Total += f.Line.Total
	}
	if rec.Line != nil && sum != *rec.Line {
		t.Errorf("files sum to %v, want the top-level line %v", sum, *rec.Line)
	}
	if rec.Patch == nil || rec.Patch.Covered != 57 || rec.Patch.Total != 87 || len(rec.Patch.Files) != 6 {
		t.Fatalf("patch = %+v", rec.Patch)
	}
	first := PatchFile{
		Path:       "internal/coverage/validate.go",
		ReportPath: "github.com/evansims/coverlint/internal/coverage/validate.go",
		Covered:    15,
		Total:      21,
		Uncovered:  [][2]int{{7, 8}, {11, 12}, {27, 28}},
	}
	if !reflect.DeepEqual(rec.Patch.Files[0], first) {
		t.Errorf("patch.files[0] = %+v", rec.Patch.Files[0])
	}

	if again := roundTrip(t, rec); !reflect.DeepEqual(rec, again) {
		t.Errorf("round trip = %+v, want %+v", again, rec)
	}
}

func TestDecodeAcceptsMaxBytes(t *testing.T) {
	if _, err := Decode(bytes.NewReader(padTo(validData(t), MaxBytes))); err != nil {
		t.Fatalf("Decode of %d bytes: %v", MaxBytes, err)
	}
}

func TestValidateAcceptsBoundaries(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Record)
	}{
		{"tool dev", func(r *Record) { r.Tool = "dev" }},
		{"score 0", func(r *Record) { r.Score = 0 }},
		{"score 100", func(r *Record) { r.Score = 100 }},
		{"thresholds at 0 and 100", func(r *Record) {
			r.Thresholds = Thresholds{MinCoverage: ptr(0), MinLine: ptr(100), MinBranch: ptr(0), MinFunction: ptr(100), MinPatch: ptr(0)}
		}},
		{"min_delta -100", func(r *Record) { r.Thresholds.MinDelta = ptr(-100) }},
		{"min_delta 100", func(r *Record) { r.Thresholds.MinDelta = ptr(100) }},
		{"no optional parts", func(r *Record) { r.Line, r.Violations, r.Files, r.Patch = nil, nil, nil, nil }},
		{"file without a line metric", func(r *Record) { r.Files[0].Line = nil }},
		{"adjacent ranges", func(r *Record) { r.Patch.Files[0].Uncovered = [][2]int{{7, 8}, {9, 10}, {27, 28}} }},
		{"patch path with dots inside a segment", func(r *Record) { r.Patch.Files[0].Path = "internal/.config/a..b.go" }},
		{"empty patch", func(r *Record) { r.Patch = &Patch{Files: []PatchFile{}} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := validRecord(t)
			tt.edit(rec)
			if err := rec.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			if again := roundTrip(t, rec); !reflect.DeepEqual(rec, again) {
				t.Errorf("round trip = %+v, want %+v", again, rec)
			}
		})
	}
}

func TestDecodeRejects(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Record)
		raw  func([]byte) []byte
		want string
	}{
		{name: "unknown field", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"schema": 1,`), []byte(`"schema": 1, "repository": "x",`), 1)
		}, want: "record: unknown field"},
		{name: "unknown nested field", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"covered": 57,`), []byte(`"covered": 57, "percent": 65.5,`), 1)
		}, want: "record: unknown field"},
		{name: "schema 2", edit: func(r *Record) { r.Schema = 2 }, want: "schema 2"},
		{name: "trailing object", raw: func(b []byte) []byte { return append(bytes.Clone(b), "{}"...) }, want: "trailing data"},
		{name: "trailing garbage", raw: func(b []byte) []byte { return append(bytes.Clone(b), "x"...) }, want: "trailing data"},
		{name: "over MaxBytes", raw: func(b []byte) []byte { return padTo(b, MaxBytes+1) }, want: "larger than"},
		{name: "key in another case with the wrong type", raw: func([]byte) []byte { return []byte(`{"SCHEMA": "1"}`) }, want: "record: schema has the wrong type"},
		{name: "array instead of an object", raw: func([]byte) []byte { return []byte("[]") }, want: "record: a value has the wrong type"},
		{name: "truncated", raw: func(b []byte) []byte { return b[:len(b)/2] }, want: "record: not valid JSON"},
		{name: "not an object", raw: func([]byte) []byte { return []byte("null") }, want: "schema 0"},
		{name: "score above 100", edit: func(r *Record) { r.Score = 100.1 }, want: "score"},
		{name: "score below 0", edit: func(r *Record) { r.Score = -1 }, want: "score"},
		{name: "hit above total", edit: func(r *Record) { r.Line.Hit = r.Line.Total + 1 }, want: "line covers more than its total"},
		{name: "negative count", edit: func(r *Record) { r.Function = &Metric{Hit: -1, Total: -1} }, want: "function has a negative count"},
		{name: "negative branch total", edit: func(r *Record) { r.Branch = &Metric{Hit: 0, Total: -1} }, want: "branch has a negative count"},
		{name: "file hit above total", edit: func(r *Record) { r.Files[3].Line = &Metric{Hit: 5, Total: 4} }, want: "files[3].line covers more than its total"},
		{name: "tool short version", edit: func(r *Record) { r.Tool = "v1.5" }, want: "tool"},
		{name: "tool prerelease", edit: func(r *Record) { r.Tool = "v1.5.0-rc.1" }, want: "tool"},
		{name: "tool trailing newline", edit: func(r *Record) { r.Tool = "v1.5.0\n" }, want: "tool"},
		{name: "tool empty", edit: func(r *Record) { r.Tool = "" }, want: "tool"},
		{name: "min_coverage above 100", edit: func(r *Record) { r.Thresholds.MinCoverage = ptr(100.1) }, want: "thresholds.min_coverage"},
		{name: "min_line below 0", edit: func(r *Record) { r.Thresholds.MinLine = ptr(-0.1) }, want: "thresholds.min_line"},
		{name: "min_branch above 100", edit: func(r *Record) { r.Thresholds.MinBranch = ptr(101) }, want: "thresholds.min_branch"},
		{name: "min_function below 0", edit: func(r *Record) { r.Thresholds.MinFunction = ptr(-1) }, want: "thresholds.min_function"},
		{name: "min_patch below 0", edit: func(r *Record) { r.Thresholds.MinPatch = ptr(-1) }, want: "thresholds.min_patch"},
		{name: "min_delta below -100", edit: func(r *Record) { r.Thresholds.MinDelta = ptr(-100.1) }, want: "thresholds.min_delta"},
		{name: "min_delta above 100", edit: func(r *Record) { r.Thresholds.MinDelta = ptr(100.1) }, want: "thresholds.min_delta"},
		{name: "too many violations", edit: func(r *Record) {
			r.Violations = make([]string, MaxViolations+1)
			for i := range r.Violations {
				r.Violations[i] = fmt.Sprintf("violation %d", i)
			}
		}, want: "violations"},
		{name: "violation too long", edit: func(r *Record) { r.Violations[0] = strings.Repeat("a", MaxViolationBytes+1) }, want: "violations[0] is longer than"},
		{name: "violation empty", edit: func(r *Record) { r.Violations[0] = "" }, want: "violations[0] is empty"},
		{name: "violation with escape", edit: func(r *Record) { r.Violations[0] = "\x1b[31mred" }, want: "violations[0] contains a control character"},
		{name: "violation with newline", edit: func(r *Record) { r.Violations[0] = "a\n::error::b" }, want: "violations[0] contains a control character"},
		{name: "too many files", edit: func(r *Record) {
			r.Files = make([]File, MaxFiles+1)
			for i := range r.Files {
				r.Files[i] = File{Path: fmt.Sprintf("f%d.go", i)}
			}
		}, want: "files"},
		{name: "duplicate file path", edit: func(r *Record) { r.Files[1].Path = r.Files[0].Path }, want: "files[1].path is a duplicate"},
		{name: "empty file path", edit: func(r *Record) { r.Files[0].Path = "" }, want: "files[0].path is empty"},
		{name: "file path too long", edit: func(r *Record) { r.Files[0].Path = strings.Repeat("a", MaxPathBytes+1) }, want: "files[0].path is longer than"},
		{name: "invalid UTF-8", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte("validate.go"), []byte("validate\xff.go"), 1)
		}, want: "not valid UTF-8"},
		{name: "range with one element", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte("[7, 8]"), []byte("[7]"), 1)
		}, want: "patch.files[0]: uncovered[0] is not a pair of line numbers"},
		{name: "range with three elements", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte("[7, 8]"), []byte("[7, 8, 99]"), 1)
		}, want: "patch.files[0]: uncovered[0] is not a pair of line numbers"},
		{name: "range with trailing junk elements", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte("[7, 8]"), []byte(`[7, 8, 99, "x", {"a": [1]}]`), 1)
		}, want: "patch.files[0]: uncovered[0] is not a pair of line numbers"},
		{name: "range with a non-integer element", raw: func(b []byte) []byte {
			return bytes.Replace(b, []byte("[7, 8]"), []byte(`[7, "8"]`), 1)
		}, want: "record: patch.files.0.uncovered.0.1 has the wrong type"},
		{name: "file path with NUL", edit: func(r *Record) { r.Files[0].Path = "a\x00b.go" }, want: "files[0].path contains a control character"},
		{name: "patch path absolute", edit: func(r *Record) { r.Patch.Files[0].Path = "/internal/coverage/validate.go" }, want: "patch.files[0]: path is absolute"},
		{name: "patch path backslash", edit: func(r *Record) { r.Patch.Files[0].Path = `internal\coverage\validate.go` }, want: "patch.files[0]: path contains a backslash"},
		{name: "patch path dot segment", edit: func(r *Record) { r.Patch.Files[0].Path = "./internal/coverage/validate.go" }, want: "patch.files[0]: path has an empty, . or .. segment"},
		{name: "patch path dot-dot segment", edit: func(r *Record) { r.Patch.Files[0].Path = "internal/../../validate.go" }, want: "patch.files[0]: path has an empty, . or .. segment"},
		{name: "patch path empty segment", edit: func(r *Record) { r.Patch.Files[0].Path = "internal//validate.go" }, want: "patch.files[0]: path has an empty, . or .. segment"},
		{name: "patch path empty", edit: func(r *Record) { r.Patch.Files[0].Path = "" }, want: "patch.files[0]: path is empty"},
		{name: "patch path with control character", edit: func(r *Record) { r.Patch.Files[0].Path = "a\u0085b.go" }, want: "patch.files[0]: path contains a control character"},
		{name: "report path empty", edit: func(r *Record) { r.Patch.Files[0].ReportPath = "" }, want: "patch.files[0]: report_path is empty"},
		{name: "duplicate patch path", edit: func(r *Record) { r.Patch.Files[1].Path = r.Patch.Files[0].Path }, want: "patch.files[1]: path is a duplicate"},
		{name: "patch file covered above total", edit: func(r *Record) { r.Patch.Files[0].Covered = 22 }, want: "patch.files[0]: covers more than its total"},
		{name: "patch file negative count", edit: func(r *Record) { r.Patch.Files[0].Covered = -1 }, want: "patch.files[0]: has a negative count"},
		{name: "patch covered above total", edit: func(r *Record) { r.Patch.Covered = 88 }, want: "patch covers more than its total"},
		{name: "patch covered differs from files", edit: func(r *Record) { r.Patch.Covered = 56 }, want: "patch.covered"},
		{name: "patch total differs from files", edit: func(r *Record) { r.Patch.Total = 88 }, want: "patch.total"},
		{name: "patch totals overflow", edit: func(r *Record) {
			huge := PatchFile{ReportPath: "r.go", Covered: math.MaxInt, Total: math.MaxInt}
			first, second := huge, huge
			first.Path, second.Path = "a.go", "b.go"
			r.Patch = &Patch{Covered: math.MaxInt, Total: math.MaxInt, Files: []PatchFile{first, second}}
		}, want: "patch.total overflows"},
		{name: "files missing from patch", edit: func(r *Record) { r.Patch.Files = nil }, want: "patch.covered"},
		{name: "range starts below 1", edit: func(r *Record) { r.Patch.Files[0].Uncovered[0] = [2]int{0, 1} }, want: "patch.files[0]: uncovered[0] starts below line 1"},
		{name: "range ends before start", edit: func(r *Record) { r.Patch.Files[0].Uncovered[0] = [2]int{8, 7} }, want: "patch.files[0]: uncovered[0] ends before it starts"},
		{name: "ranges out of order", edit: func(r *Record) {
			u := r.Patch.Files[0].Uncovered
			u[0], u[1] = u[1], u[0]
		}, want: "patch.files[0]: uncovered[1] is out of order or overlaps"},
		{name: "ranges overlap", edit: func(r *Record) { r.Patch.Files[0].Uncovered = [][2]int{{7, 8}, {8, 9}, {27, 28}} }, want: "patch.files[0]: uncovered[1] is out of order or overlaps"},
		{name: "range lengths differ from total - covered", edit: func(r *Record) { r.Patch.Files[0].Uncovered[2] = [2]int{27, 29} }, want: "patch.files[0]: uncovered spans 7 lines, want 6"},
		{name: "too many ranges", edit: func(r *Record) {
			ranges := make([][2]int, MaxRanges+1)
			for i := range ranges {
				ranges[i] = [2]int{2*i + 1, 2*i + 1}
			}
			r.Patch = &Patch{Total: len(ranges), Files: []PatchFile{{Path: "a.go", ReportPath: "a.go", Total: len(ranges), Uncovered: ranges}}}
		}, want: "patch.files[0]: uncovered has more than"},
		{name: "too many patch files", edit: func(r *Record) {
			files := make([]PatchFile, MaxPatchFiles+1)
			for i := range files {
				files[i] = PatchFile{Path: fmt.Sprintf("f%d.go", i), ReportPath: "r.go"}
			}
			r.Patch = &Patch{Files: files}
		}, want: "patch has more than"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data []byte
			if tt.edit != nil {
				rec := validRecord(t)
				tt.edit(rec)
				err := rec.Validate()
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("Validate = %v, want an error containing %q", err, tt.want)
				}
				encoded, err := json.Marshal(rec)
				if err != nil {
					t.Fatal(err)
				}
				data = encoded
			} else {
				data = tt.raw(validData(t))
			}
			rec, err := Decode(bytes.NewReader(data))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Decode = %v, want an error containing %q", err, tt.want)
			}
			if rec != nil {
				t.Errorf("Decode returned a record alongside %q", err)
			}
		})
	}
}

func TestDecodeErrorsOmitInput(t *testing.T) {
	hostile := "@octocat [x](https://example.invalid)" + strings.Repeat("a", 100000-37)
	digits := strings.Repeat("9", 50000)
	tests := []struct {
		name  string
		input string
	}{
		{"long unknown key", `{"` + hostile + `": 1}`},
		{"long number in schema", `{"schema": ` + digits + `}`},
		{"long string in score", `{"score": "` + hostile + `"}`},
		{"long garbage", hostile},
		{"folded key with the wrong type", `{"\u017fchema": "x"}`},
		{"long key in another case", `{"SCHEMA": 1, "` + strings.ToUpper(hostile) + `": 1}`},
		{"long number in a range", strings.Replace(string(validData(t)), "[7, 8]", "[7, "+digits+"]", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decode(strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("Decode accepted the input")
			}
			msg := err.Error()
			if len(msg) > 200 || strings.Contains(msg, "octocat") || strings.Contains(strings.ToLower(msg), "aaaa") || strings.Contains(msg, "9999") || strings.Contains(msg, "\u017f") {
				t.Errorf("error carries input text (%d bytes): %.300s", len(msg), msg)
			}
		})
	}
}

func TestDecodeReadError(t *testing.T) {
	rec, err := Decode(iotest.ErrReader(iotest.ErrTimeout))
	if err == nil || rec != nil {
		t.Fatalf("Decode = %v, %v; want nil and an error", rec, err)
	}
}

func TestEncodeRefusesInvalid(t *testing.T) {
	tests := []struct {
		name     string
		edit     func(*Record)
		want     string
		tooLarge bool
	}{
		{"schema 2", func(r *Record) { r.Schema = 2 }, "schema 2", false},
		{"invalid UTF-8 path", func(r *Record) { r.Files[0].Path = "\xff" }, "not valid UTF-8", false},
		{"larger than MaxBytes once encoded", func(r *Record) {
			r.Files = make([]File, MaxBytes/MaxPathBytes+1)
			for i := range r.Files {
				r.Files[i] = File{Path: fmt.Sprintf("%0*d", MaxPathBytes, i)}
			}
		}, "larger than", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := validRecord(t)
			tt.edit(rec)
			var buf bytes.Buffer
			err := rec.Encode(&buf)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Encode = %v, want an error containing %q", err, tt.want)
			}
			if errors.Is(err, ErrTooLarge) != tt.tooLarge {
				t.Errorf("errors.Is(%v, ErrTooLarge) = %v, want %v", err, !tt.tooLarge, tt.tooLarge)
			}
			if buf.Len() != 0 {
				t.Errorf("Encode wrote %d bytes for a refused record", buf.Len())
			}
		})
	}
}

func TestCheckPath(t *testing.T) {
	if err := CheckPath("/home/runner/work/app/src/a.go"); err != nil {
		t.Errorf("CheckPath of an absolute report path = %v, want nil", err)
	}
	if err := CheckPath("a\nb.go"); err == nil || !strings.Contains(err.Error(), "control character") {
		t.Errorf("CheckPath of a path with a newline = %v, want a control character error", err)
	}
}

func TestCheckRepoPath(t *testing.T) {
	if err := CheckRepoPath("internal/record/record.go"); err != nil {
		t.Errorf("CheckRepoPath of a repository path = %v, want nil", err)
	}
	if err := CheckRepoPath("internal/../../etc/passwd"); err == nil || !strings.Contains(err.Error(), "segment") {
		t.Errorf("CheckRepoPath of a path leaving the repository = %v, want a segment error", err)
	}
}

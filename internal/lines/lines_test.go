package lines

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

const example = `{
  "schema": 1,
  "working_directory": "packages/web",
  "files": [
    {
      "path": "github.com/evansims/coverlint/internal/publish/store.go",
      "kind": "go",
      "counts": true,
      "lines": [[130, 131, 131], [133, 133, 0], [197, 219, 12]]
    }
  ]
}`

func exampleData() *Data {
	return &Data{
		Schema:           Schema,
		WorkingDirectory: "packages/web",
		Files: []File{{
			Path:   "github.com/evansims/coverlint/internal/publish/store.go",
			Kind:   KindGo,
			Counts: true,
			Lines:  [][3]int64{{130, 131, 131}, {133, 133, 0}, {197, 219, 12}},
		}},
	}
}

func manyFiles(n int) []File {
	files := make([]File, n)
	for i := range files {
		files[i] = File{Path: fmt.Sprintf("f%d.go", i), Kind: KindLines, Lines: [][3]int64{{1, 1, 0}}}
	}
	return files
}

func consecutiveRuns(n int, count int64) [][3]int64 {
	runs := make([][3]int64, n)
	for i := range runs {
		runs[i] = [3]int64{int64(i + 1), int64(i + 1), count}
	}
	return runs
}

func TestRoundTrip(t *testing.T) {
	got, err := Decode(strings.NewReader(example))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	want := exampleData()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Decode = %+v, want %+v", got, want)
	}
	var buf bytes.Buffer
	if err := got.Encode(&buf); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	again, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode after Encode: %v", err)
	}
	if !reflect.DeepEqual(again, want) {
		t.Errorf("round trip = %+v, want %+v", again, want)
	}
}

func TestEncodeEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := (&Data{Schema: Schema}).Encode(&buf); err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if got, want := buf.String(), "{\"schema\":1,\"files\":[]}\n"; got != want {
		t.Errorf("Encode = %q, want %q", got, want)
	}
	got, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode after Encode: %v", err)
	}
	if got.Files == nil || len(got.Files) != 0 {
		t.Errorf("files = %#v, want an empty list", got.Files)
	}
}

func TestDecodeAcceptsMaxBytes(t *testing.T) {
	data := []byte(example)
	data = append(data, bytes.Repeat([]byte(" "), MaxBytes-len(data))...)
	if _, err := Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("Decode of %d bytes: %v", MaxBytes, err)
	}
}

func TestValidateAcceptsBoundaries(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Data)
	}{
		{"kind lines", func(d *Data) { d.Files[0].Kind = KindLines }},
		{"no working directory", func(d *Data) { d.WorkingDirectory = "" }},
		{"absolute report path", func(d *Data) { d.Files[0].Path = "/home/runner/work/app/src/a.go" }},
		{"adjacent runs", func(d *Data) { d.Files[0].Lines = [][3]int64{{1, 1, 0}, {2, 3, 0}} }},
		{"last line at MaxLine", func(d *Data) { d.Files[0].Lines = [][3]int64{{MaxLine, MaxLine, 1}} }},
		{"counts false with 0 and 1", func(d *Data) {
			d.Files[0].Counts = false
			d.Files[0].Lines = [][3]int64{{1, 2, 1}, {3, 3, 0}}
		}},
		{"MaxRunsPerFile runs", func(d *Data) { d.Files[0].Lines = consecutiveRuns(MaxRunsPerFile, 1) }},
		{"MaxFiles files", func(d *Data) { d.Files = manyFiles(MaxFiles) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := exampleData()
			tt.edit(d)
			if err := d.Validate(); err != nil {
				t.Fatalf("Validate: %v", err)
			}
			var buf bytes.Buffer
			if err := d.Encode(&buf); err != nil {
				t.Fatalf("Encode: %v", err)
			}
			again, err := Decode(&buf)
			if err != nil {
				t.Fatalf("Decode after Encode: %v", err)
			}
			if !reflect.DeepEqual(again, d) {
				t.Errorf("round trip differs from the data encoded")
			}
		})
	}
}

func TestDecodeRejects(t *testing.T) {
	tests := []struct {
		name         string
		edit         func(*Data)
		raw          func() []byte
		want         string
		validateOnly bool
	}{
		{name: "unknown field", raw: func() []byte {
			return []byte(strings.Replace(example, `"schema": 1,`, `"schema": 1, "repository": "x",`, 1))
		}, want: "lines: unknown field"},
		{name: "unknown field in a file", raw: func() []byte {
			return []byte(strings.Replace(example, `"kind": "go",`, `"kind": "go", "source": "x",`, 1))
		}, want: "lines: unknown field"},
		{name: "schema 2", edit: func(d *Data) { d.Schema = 2 }, want: "schema 2"},
		{name: "trailing object", raw: func() []byte { return []byte(example + "{}") }, want: "trailing data"},
		{name: "trailing garbage", raw: func() []byte { return []byte(example + "x") }, want: "trailing data"},
		{name: "invalid UTF-8", raw: func() []byte {
			return []byte(strings.Replace(example, "store.go", "store\xff.go", 1))
		}, want: "not valid UTF-8"},
		{name: "over MaxBytes", raw: func() []byte {
			return append([]byte(example), bytes.Repeat([]byte(" "), MaxBytes+1-len(example))...)
		}, want: ErrTooLarge.Error()},
		{name: "truncated", raw: func() []byte { return []byte(example[:len(example)/2]) }, want: "lines: not valid JSON"},
		{name: "array instead of an object", raw: func() []byte { return []byte("[]") }, want: "lines: a value has the wrong type"},
		{name: "count with a fraction", raw: func() []byte {
			return []byte(strings.Replace(example, "[133, 133, 0]", "[133, 133, 0.5]", 1))
		}, want: "has the wrong type"},
		{name: "no files key", raw: func() []byte { return []byte(`{"schema": 1}`) }, want: "lines: files is missing"},
		{name: "files null", raw: func() []byte { return []byte(`{"schema": 1, "files": null}`) }, want: "lines: files is missing"},
		{name: "run with two numbers", raw: func() []byte {
			return []byte(strings.Replace(example, "[133, 133, 0]", "[133, 133]", 1))
		}, want: "lines: a run is not three numbers"},
		{name: "run with trailing junk", raw: func() []byte {
			return []byte(strings.Replace(example, "[133, 133, 0]", `[133, 133, 0, "x", {"a": [1]}]`, 1))
		}, want: "lines: a run is not three numbers"},
		{name: "file without a lines key", raw: func() []byte {
			return []byte(strings.Replace(example, `,
      "lines": [[130, 131, 131], [133, 133, 0], [197, 219, 12]]`, "", 1))
		}, want: "lines: files[0].lines has no runs"},
		{name: "file with null lines", raw: func() []byte {
			return []byte(strings.Replace(example, "[[130, 131, 131], [133, 133, 0], [197, 219, 12]]", "null", 1))
		}, want: "lines: files[0].lines has no runs"},
		{name: "file with empty lines", raw: func() []byte {
			return []byte(strings.Replace(example, "[[130, 131, 131], [133, 133, 0], [197, 219, 12]]", "[]", 1))
		}, want: "lines: files[0].lines has no runs"},
		{name: "second file with no runs", edit: func(d *Data) {
			d.Files = append(d.Files, File{Path: "b.go", Kind: KindLines})
		}, want: "lines: files[1].lines has no runs"},
		{name: "duplicate path", edit: func(d *Data) {
			d.Files = append(d.Files, d.Files[0])
		}, want: "files[1].path is a duplicate"},
		{name: "path with a control character", edit: func(d *Data) { d.Files[0].Path = "a\x1bb.go" }, want: "files[0].path contains a control character"},
		{name: "path over 1,024 bytes", edit: func(d *Data) { d.Files[0].Path = strings.Repeat("a", 1025) }, want: "files[0].path is longer than"},
		{name: "empty path", edit: func(d *Data) { d.Files[0].Path = "" }, want: "files[0].path is empty"},
		{name: "kind c", edit: func(d *Data) { d.Files[0].Kind = "c" }, want: "files[0].kind"},
		{name: "run starting at 0", edit: func(d *Data) { d.Files[0].Lines[0] = [3]int64{0, 131, 131} }, want: "files[0].lines[0] starts below line 1"},
		{name: "run ending before it starts", edit: func(d *Data) { d.Files[0].Lines[0] = [3]int64{131, 130, 131} }, want: "files[0].lines[0] ends before it starts"},
		{name: "run starting at the previous run's end", edit: func(d *Data) { d.Files[0].Lines[1] = [3]int64{131, 133, 0} }, want: "files[0].lines[1] is out of order or overlaps"},
		{name: "run starting before the previous run's end", edit: func(d *Data) { d.Files[0].Lines[1] = [3]int64{100, 133, 0} }, want: "files[0].lines[1] is out of order or overlaps"},
		{name: "negative count", edit: func(d *Data) { d.Files[0].Lines[1][2] = -1 }, want: "files[0].lines[1] has a negative count"},
		{name: "line above MaxLine", edit: func(d *Data) { d.Files[0].Lines[2] = [3]int64{197, MaxLine + 1, 12} }, want: "files[0].lines[2] ends above line"},
		{name: "counts false with a count of 2", edit: func(d *Data) {
			d.Files[0].Counts = false
			d.Files[0].Lines[0][2] = 2
		}, want: "files[0].lines[0] has a count above 1 in a file without counts"},
		{name: "too many runs in one file", edit: func(d *Data) {
			d.Files[0].Lines = consecutiveRuns(MaxRunsPerFile+1, 0)
		}, want: "files[0].lines has more than 200000 runs"},
		{name: "too many runs in all", edit: func(d *Data) {
			runs := consecutiveRuns(MaxRunsPerFile, 0)
			d.Files = manyFiles(MaxRuns/MaxRunsPerFile + 1)
			for i := range d.Files {
				d.Files[i].Lines = runs
			}
			d.Files[0].Lines = runs[:1]
		}, want: "more than 5000000 runs in all", validateOnly: true},
		{name: "too many files", edit: func(d *Data) { d.Files = manyFiles(MaxFiles + 1) }, want: "files has more than 20000 entries"},
		{name: "absolute working directory", edit: func(d *Data) { d.WorkingDirectory = "/abs" }, want: "working_directory is absolute"},
		{name: "working directory leaving itself", edit: func(d *Data) { d.WorkingDirectory = "a/../b" }, want: "working_directory has an empty, . or .. segment"},
		{name: "working directory dot", edit: func(d *Data) { d.WorkingDirectory = "." }, want: "working_directory has an empty, . or .. segment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data []byte
			if tt.edit != nil {
				d := exampleData()
				tt.edit(d)
				err := d.Validate()
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("Validate = %v, want an error containing %q", err, tt.want)
				}
				var buf bytes.Buffer
				if err := d.Encode(&buf); err == nil || buf.Len() != 0 {
					t.Errorf("Encode = %v and wrote %d bytes, want an error and nothing written", err, buf.Len())
				}
				if tt.validateOnly {
					return
				}
				encoded, err := json.Marshal(d)
				if err != nil {
					t.Fatal(err)
				}
				data = encoded
			} else {
				data = tt.raw()
			}
			d, err := Decode(bytes.NewReader(data))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Decode = %v, want an error containing %q", err, tt.want)
			}
			if tt.want == ErrTooLarge.Error() && !errors.Is(err, ErrTooLarge) {
				t.Errorf("errors.Is(%v, ErrTooLarge) = false", err)
			}
			if d != nil {
				t.Errorf("Decode returned data alongside %q", err)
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
		{"long string in a run", strings.Replace(example, "[133, 133, 0]", `[133, 133, "`+hostile+`"]`, 1)},
		{"long garbage", hostile},
		{"folded key with the wrong type", `{"\u017fchema": "x"}`},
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
	d, err := Decode(iotest.ErrReader(iotest.ErrTimeout))
	if err == nil || d != nil {
		t.Fatalf("Decode = %v, %v; want nil and an error", d, err)
	}
}

func TestEncodeTooLarge(t *testing.T) {
	runs := make([][3]int64, MaxRunsPerFile)
	for i := range runs {
		line := int64(MaxLine - MaxRunsPerFile + i + 1)
		runs[i] = [3]int64{line, line, 1_000_000_000_000_000_000}
	}
	d := &Data{Schema: Schema, Files: manyFiles(5)}
	for i := range d.Files {
		d.Files[i].Counts = true
		d.Files[i].Lines = runs
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	var buf bytes.Buffer
	err := d.Encode(&buf)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Encode = %v, want ErrTooLarge", err)
	}
	if buf.Len() != 0 {
		t.Errorf("Encode wrote %d bytes for data over MaxBytes", buf.Len())
	}
}

func TestLookups(t *testing.T) {
	f := File{Lines: [][3]int64{{3, 5, 4}, {6, 7, 0}, {9, 9, 0}}}
	at := []struct {
		line  int64
		count int64
		ok    bool
	}{
		{1, 0, false}, {3, 4, true}, {4, 4, true}, {5, 4, true}, {6, 0, true}, {7, 0, true}, {8, 0, false}, {9, 0, true}, {10, 0, false},
	}
	for _, tt := range at {
		if count, ok := f.At(tt.line); count != tt.count || ok != tt.ok {
			t.Errorf("At(%d) = (%d, %v), want (%d, %v)", tt.line, count, ok, tt.count, tt.ok)
		}
	}
	if got := f.End(); got != 9 {
		t.Errorf("End() = %d, want 9", got)
	}
	if got, want := f.Uncovered(), [][2]int64{{6, 7}, {9, 9}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Uncovered() = %v, want %v", got, want)
	}
	if got := f.UncoveredLines(); got != 3 {
		t.Errorf("UncoveredLines() = %d, want 3", got)
	}

	adjacent := File{Lines: [][3]int64{{1, 1, 0}, {2, 3, 0}}}
	if got, want := adjacent.Uncovered(), [][2]int64{{1, 3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Uncovered() of adjacent zero runs = %v, want %v", got, want)
	}
	if got := adjacent.UncoveredLines(); got != 3 {
		t.Errorf("UncoveredLines() of adjacent zero runs = %d, want 3", got)
	}

	var empty File
	if count, ok := empty.At(1); count != 0 || ok {
		t.Errorf("At(1) of no runs = (%d, %v), want (0, false)", count, ok)
	}
	if empty.End() != 0 || empty.Uncovered() != nil || empty.UncoveredLines() != 0 {
		t.Errorf("no runs: End %d, Uncovered %v, UncoveredLines %d", empty.End(), empty.Uncovered(), empty.UncoveredLines())
	}
}

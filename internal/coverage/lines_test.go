package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
)

func goBlocks(blocks map[string]int64) map[string]*BlockEntry {
	out := make(map[string]*BlockEntry, len(blocks))
	for key, count := range blocks {
		out[key] = &BlockEntry{Stmts: 1, Count: count}
	}
	return out
}

func TestBuildLinesGo(t *testing.T) {
	tests := []struct {
		name    string
		blocks  map[string]int64
		setMode bool
		want    lines.File
	}{
		{
			name:   "count mode",
			blocks: map[string]int64{"3.1,5.2": 4, "5.10,7.3": 0, "9.1,9.20": 0},
			want:   lines.File{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{3, 5, 4}, {6, 7, 0}, {9, 9, 0}}},
		},
		{
			name:    "set mode",
			blocks:  map[string]int64{"3.1,5.2": 4, "5.10,7.3": 0, "9.1,9.20": 0},
			setMode: true,
			want:    lines.File{Path: "m/a.go", Kind: lines.KindGo, Lines: [][3]int64{{3, 5, 1}, {6, 7, 0}, {9, 9, 0}}},
		},
		{
			name:   "nested blocks take the largest count",
			blocks: map[string]int64{"1.1,10.2": 0, "4.1,5.2": 2, "5.3,6.2": 7},
			want:   lines.File{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 3, 0}, {4, 4, 2}, {5, 6, 7}, {7, 10, 0}}},
		},
		{
			name:   "adjacent blocks with one count form one run",
			blocks: map[string]int64{"1.1,2.2": 3, "3.1,4.2": 3, "4.3,4.9": 3},
			want:   lines.File{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 4, 3}}},
		},
		{
			name:   "unreadable and reversed blocks are skipped",
			blocks: map[string]int64{"2.1,2.5": 1, "x.1,y.2": 5, "9.1,8.1": 5},
			want:   lines.File{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{2, 2, 1}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combined := &CoverageResult{
				BlockDetails: map[string]map[string]*BlockEntry{"m/a.go": goBlocks(tt.blocks)},
				GoSetMode:    tt.setMode,
			}

			got := buildLines(&Input{WorkDir: "."}, combined)

			want := &lines.Data{Schema: lines.Schema, Files: []lines.File{tt.want}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("buildLines() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestBuildLinesOutOfRange(t *testing.T) {
	combined := &CoverageResult{
		FileDetails: map[string]*FileLineDetail{
			"src/a.ts":    {Lines: map[int]int64{-3: 1, 0: 4, 2: 1, 3: 0, 10_000_000: 2, 10_000_001: 5}},
			"src/gone.ts": {Lines: map[int]int64{0: 1, 10_000_001: 1}},
		},
		BlockDetails: map[string]map[string]*BlockEntry{
			"m/a.go": goBlocks(map[string]int64{
				"-4.1,2.5":              3,
				"4.1,4.2":               0,
				"9999999.1,10000005.2":  1,
				"10000001.1,10000002.1": 5,
				"9223372036854775806.1,9223372036854775807.2": 1,
			}),
			"m/gone.go": goBlocks(map[string]int64{"0.1,0.5": 1, "10000001.1,10000003.1": 1}),
		},
	}

	got := buildLines(&Input{}, combined)

	want := &lines.Data{Schema: lines.Schema, Files: []lines.File{
		{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 2, 3}, {4, 4, 0}, {9_999_999, 10_000_000, 1}}},
		{Path: "src/a.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{2, 2, 1}, {3, 3, 0}, {10_000_000, 10_000_000, 2}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildLines() = %+v, want %+v", got, want)
	}
	if err := got.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestBuildLinesNegativeCount(t *testing.T) {
	combined := &CoverageResult{
		FileDetails: map[string]*FileLineDetail{
			"src/a.ts": {Lines: map[int]int64{1: -1, 2: -5, 3: 2}},
			"src/b.kt": {Lines: map[int]int64{1: -1, 2: 7}, NoCounts: true},
		},
		BlockDetails: map[string]map[string]*BlockEntry{
			"m/a.go": goBlocks(map[string]int64{"1.1,2.2": -3, "2.3,3.1": 0, "5.1,5.2": 1}),
		},
	}

	got := buildLines(&Input{}, combined)

	want := &lines.Data{Schema: lines.Schema, Files: []lines.File{
		{Path: "m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 3, 0}, {5, 5, 1}}},
		{Path: "src/a.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{1, 2, 0}, {3, 3, 2}}},
		{Path: "src/b.kt", Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 0}, {2, 2, 1}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildLines() = %+v, want %+v", got, want)
	}
	if err := got.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestBuildLinesLineFormats(t *testing.T) {
	tests := []struct {
		name   string
		detail *FileLineDetail
		want   lines.File
	}{
		{
			name:   "counts",
			detail: &FileLineDetail{Lines: map[int]int64{1: 2, 2: 2, 3: 0, 5: 1}},
			want:   lines.File{Path: "src/a.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{1, 2, 2}, {3, 3, 0}, {5, 5, 1}}},
		},
		{
			name:   "no counts",
			detail: &FileLineDetail{Lines: map[int]int64{1: 7, 2: 3, 3: 0}, NoCounts: true},
			want:   lines.File{Path: "src/a.ts", Kind: lines.KindLines, Lines: [][3]int64{{1, 2, 1}, {3, 3, 0}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combined := &CoverageResult{FileDetails: map[string]*FileLineDetail{"src/a.ts": tt.detail}}

			got := buildLines(&Input{WorkDir: "."}, combined)

			want := &lines.Data{Schema: lines.Schema, Files: []lines.File{tt.want}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("buildLines() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestBuildLinesLeavesOut(t *testing.T) {
	t.Run("files without per-line data", func(t *testing.T) {
		combined := &CoverageResult{
			Files: []FileCoverage{
				{Path: "totals.ts", Line: &Metric{Hit: 1, Total: 2}},
				{Path: "z.go"},
				{Path: "b.ts"},
			},
			FileDetails: map[string]*FileLineDetail{
				"b.ts":     {Lines: map[int]int64{1: 1}},
				"both.go":  {Lines: map[int]int64{1: 1}},
				"empty.ts": {Lines: map[int]int64{}},
			},
			BlockDetails: map[string]map[string]*BlockEntry{
				"z.go":      goBlocks(map[string]int64{"1.1,1.5": 0}),
				"both.go":   goBlocks(map[string]int64{"1.1,1.5": 1}),
				"a.go":      goBlocks(map[string]int64{"2.1,2.5": 1}),
				"broken.go": goBlocks(map[string]int64{"bad": 1}),
			},
		}

		got := buildLines(&Input{}, combined)

		want := &lines.Data{Schema: lines.Schema, Files: []lines.File{
			{Path: "a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{2, 2, 1}}},
			{Path: "b.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{1, 1, 1}}},
			{Path: "z.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 1, 0}}},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("buildLines() = %+v, want %+v", got, want)
		}
	})

	t.Run("no per-line data at all", func(t *testing.T) {
		for name, combined := range map[string]*CoverageResult{
			"totals only":   {Line: &Metric{Hit: 1, Total: 2}, Files: []FileCoverage{{Path: "a.ts", Line: &Metric{Hit: 1, Total: 2}}}},
			"no lines":      {FileDetails: map[string]*FileLineDetail{"a.ts": {Lines: map[int]int64{}}}},
			"only conflict": {FileDetails: map[string]*FileLineDetail{"a.go": {Lines: map[int]int64{1: 1}}}, BlockDetails: map[string]map[string]*BlockEntry{"a.go": goBlocks(map[string]int64{"1.1,1.2": 1})}},
		} {
			t.Run(name, func(t *testing.T) {
				if got := buildLines(&Input{}, combined); got != nil {
					t.Errorf("buildLines() = %+v, want nil", got)
				}
			})
		}
	})
}

func TestBuildLinesWorkingDirectory(t *testing.T) {
	tests := map[string]string{
		".":               "",
		"":                "",
		"./packages/web/": "packages/web",
		"packages/web":    "packages/web",
		"/abs":            "",
		"../x":            "",
		"a/../..":         "",
	}
	combined := &CoverageResult{FileDetails: map[string]*FileLineDetail{"a.ts": {Lines: map[int]int64{1: 1}}}}
	for workDir, want := range tests {
		t.Run(workDir, func(t *testing.T) {
			got := buildLines(&Input{WorkDir: workDir}, combined)
			if got == nil {
				t.Fatal("buildLines() = nil")
			}
			if got.WorkingDirectory != want {
				t.Errorf("working directory for %q = %q, want %q", workDir, got.WorkingDirectory, want)
			}
		})
	}
}

func overCapLines() *lines.Data {
	runs := make([][3]int64, lines.MaxRunsPerFile)
	for i := range runs {
		line := int64(lines.MaxLine - lines.MaxRunsPerFile + i + 1)
		runs[i] = [3]int64{line, line, 1_000_000_000_000_000_000}
	}
	data := &lines.Data{Schema: lines.Schema}
	for i := range 5 {
		data.Files = append(data.Files, lines.File{Path: fmt.Sprintf("f%d.go", i), Kind: lines.KindGo, Counts: true, Lines: runs})
	}
	return data
}

func TestSaveLines(t *testing.T) {
	valid := &lines.Data{Schema: lines.Schema, WorkingDirectory: "web", Files: []lines.File{
		{Path: "src/a.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{1, 2, 3}, {4, 4, 0}}},
	}}

	t.Run("written beside the record", func(t *testing.T) {
		outputFile, _ := setupGitHubEnv(t)
		dir := t.TempDir()

		if err := saveLines(filepath.Join(dir, record.FileName), valid); err != nil {
			t.Fatalf("saveLines() error = %v", err)
		}

		path := filepath.Join(dir, lines.FileName)
		output, err := os.ReadFile(outputFile)
		if err != nil {
			t.Fatal(err)
		}
		if got := outputValue(t, string(output), "lines"); got != path {
			t.Errorf("lines output = %q, want %q", got, path)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		got, err := lines.Decode(f)
		if err != nil {
			t.Fatalf("lines.Decode() error = %v", err)
		}
		if !reflect.DeepEqual(got, valid) {
			t.Errorf("line data = %+v, want %+v", got, valid)
		}
	})

	failures := []struct {
		name    string
		dir     string
		data    *lines.Data
		message string
	}{
		{
			name:    "past the cap",
			data:    overCapLines(),
			message: "line coverage skipped: the line data would be larger than 32 MiB",
		},
		{
			name: "values the line data cannot hold",
			data: &lines.Data{Schema: lines.Schema, Files: []lines.File{
				{Path: "src/a.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{0, 0, 1}}},
			}},
			message: "line coverage skipped: the report has values the line data cannot hold",
		},
		{
			name:    "unwritable directory",
			dir:     filepath.Join(t.TempDir(), "missing"),
			data:    valid,
			message: "line coverage skipped: the line data file could not be written",
		},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			dir := tt.dir
			if dir == "" {
				dir = t.TempDir()
			}

			err := saveLines(filepath.Join(dir, record.FileName), tt.data)

			if err == nil || err.Error() != tt.message {
				t.Fatalf("saveLines() error = %v, want %q", err, tt.message)
			}
			if _, err := os.Stat(filepath.Join(dir, lines.FileName)); !os.IsNotExist(err) {
				t.Errorf("line data file stat error = %v, want it not to exist", err)
			}
			output, err := os.ReadFile(outputFile)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(output), "lines<<") {
				t.Errorf("output = %q, want no lines output", output)
			}
		})
	}
}

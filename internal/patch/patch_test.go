package patch

import (
	"reflect"
	"slices"
	"testing"
)

func lineRange(from, to int) []int {
	var lines []int
	for n := from; n <= to; n++ {
		lines = append(lines, n)
	}
	return lines
}

func assertResult(t *testing.T, got, want Result) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestComputeLineFormat(t *testing.T) {
	diff := []FileDiff{{Path: "src/main.ts", New: true, Added: lineRange(1, 11)}}
	files := []FileCoverage{{Path: "/src/main.ts", Lines: map[int]int64{1: 5, 2: 5, 3: 0, 10: 3}}}
	assertResult(t, Compute(diff, files, "."), Result{
		Covered: 3,
		Total:   4,
		Percent: 75,
		Files: []FileResult{{
			Path:       "src/main.ts",
			ReportPath: "/src/main.ts",
			Covered:    3,
			Total:      4,
			Uncovered:  [][2]int{{3, 3}},
		}},
	})
}

func TestComputeBlocks(t *testing.T) {
	diff := []FileDiff{{Path: "pkg/main.go", Added: []int{11, 14, 15, 16, 17, 25}}}
	files := []FileCoverage{{
		Path:   "github.com/example/pkg/main.go",
		Blocks: []Block{{10, 12, 1}, {14, 16, 0}, {18, 22, 1}, {24, 26, 0}},
	}}
	assertResult(t, Compute(diff, files, "."), Result{
		Covered: 1,
		Total:   5,
		Percent: 20,
		Files: []FileResult{{
			Path:       "pkg/main.go",
			ReportPath: "github.com/example/pkg/main.go",
			Covered:    1,
			Total:      5,
			Uncovered:  [][2]int{{14, 16}, {25, 25}},
		}},
	})
}

func TestComputeOverlappingBlocks(t *testing.T) {
	diff := []FileDiff{{Path: "a.go", Added: []int{4, 5}}}
	files := []FileCoverage{{Path: "a.go", Blocks: []Block{{1, 9, 0}, {5, 5, 2}}}}
	got := Compute(diff, files, ".")
	if got.Covered != 1 || got.Total != 2 || len(got.Files) != 1 {
		t.Fatalf("got %+v, want 1 of 2 covered in one file", got)
	}
	if want := [][2]int{{4, 4}}; !reflect.DeepEqual(got.Files[0].Uncovered, want) {
		t.Fatalf("uncovered = %v, want %v", got.Files[0].Uncovered, want)
	}
}

func TestComputeNothingMeasurable(t *testing.T) {
	diff := []FileDiff{{Path: "README.md", Added: []int{1, 2}}}
	files := []FileCoverage{{Path: "/src/main.ts", Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, ".")
	if got.Total != 0 || got.Covered != 0 || got.Percent != 100 || len(got.Files) != 0 || len(got.Ambiguous) != 0 {
		t.Fatalf("got %+v, want nothing measurable at 100%%", got)
	}
	if got.Files == nil {
		t.Fatal("Files is nil, want an empty slice")
	}
}

func TestComputeIgnoresLinesWithoutData(t *testing.T) {
	diff := []FileDiff{{Path: "a.go", Added: []int{1, 2, 3, 8}}}
	files := []FileCoverage{{Path: "a.go", Blocks: []Block{{2, 2, 1}, {5, 9, 1}}}}
	got := Compute(diff, files, ".")
	if got.Covered != 2 || got.Total != 2 || got.Percent != 100 {
		t.Fatalf("got %+v, want 2 of 2 covered", got)
	}
	if got.Files[0].Uncovered == nil || len(got.Files[0].Uncovered) != 0 {
		t.Fatalf("uncovered = %#v, want an empty slice", got.Files[0].Uncovered)
	}
}

func TestComputeDropsFilesWithNothingMeasurable(t *testing.T) {
	diff := []FileDiff{{Path: "b.go", Added: []int{1}}, {Path: "a.go", Added: []int{7}}, {Path: "c.go", Added: []int{1}}}
	files := []FileCoverage{
		{Path: "c.go", Lines: map[int]int64{1: 0}},
		{Path: "b.go", Lines: map[int]int64{2: 1}},
		{Path: "a.go", Lines: map[int]int64{7: 1}},
	}
	got := Compute(diff, files, ".")
	var paths []string
	for _, f := range got.Files {
		paths = append(paths, f.Path)
	}
	if !reflect.DeepEqual(paths, []string{"a.go", "c.go"}) {
		t.Fatalf("files = %v, want [a.go c.go]", paths)
	}
	if got.Covered != 1 || got.Total != 2 || got.Percent != 50 {
		t.Fatalf("got %+v, want 1 of 2 at 50%%", got)
	}
}

func TestComputeRoundsPercent(t *testing.T) {
	diff := []FileDiff{{Path: "a.go", Added: []int{1, 2, 3}}}
	files := []FileCoverage{{Path: "a.go", Lines: map[int]int64{1: 1, 2: 1, 3: 0}}}
	if got := Compute(diff, files, ".").Percent; got != 66.7 {
		t.Fatalf("percent = %v, want 66.7", got)
	}
}

func TestMatchExactBeatsPartial(t *testing.T) {
	diff := []FileDiff{{Path: "b/util.go", Added: []int{1}}}
	files := []FileCoverage{
		{Path: "a/util.go", Lines: map[int]int64{1: 0}},
		{Path: "b/util.go", Lines: map[int]int64{1: 1}},
	}
	got := Compute(diff, files, ".")
	if len(got.Files) != 1 || got.Files[0].ReportPath != "b/util.go" || len(got.Ambiguous) != 0 {
		t.Fatalf("got %+v, want b/util.go matched", got)
	}
}

func permutations(files []FileCoverage) [][]FileCoverage {
	if len(files) <= 1 {
		return [][]FileCoverage{slices.Clone(files)}
	}
	var out [][]FileCoverage
	for i := range files {
		rest := slices.Concat(files[:i], files[i+1:])
		for _, tail := range permutations(rest) {
			out = append(out, append([]FileCoverage{files[i]}, tail...))
		}
	}
	return out
}

func reportPaths(files []FileCoverage) []string {
	var paths []string
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	return paths
}

func assertMatchedInEveryOrder(t *testing.T, changed string, files []FileCoverage, wantReport string) {
	t.Helper()
	diff := []FileDiff{{Path: changed, Added: []int{1}}}
	for _, order := range permutations(files) {
		got := Compute(diff, order, ".")
		if len(got.Files) != 1 || got.Files[0].ReportPath != wantReport || len(got.Ambiguous) != 0 {
			t.Fatalf("reports %v: got %+v, want %s matched to %s", reportPaths(order), got, changed, wantReport)
		}
	}
}

func assertAmbiguousInEveryOrder(t *testing.T, changed string, files []FileCoverage) {
	t.Helper()
	diff := []FileDiff{{Path: changed, Added: []int{1}}}
	for _, order := range permutations(files) {
		got := Compute(diff, order, ".")
		if len(got.Files) != 0 || !reflect.DeepEqual(got.Ambiguous, []string{changed}) {
			t.Fatalf("reports %v: got %+v, want %s ambiguous", reportPaths(order), got, changed)
		}
	}
}

func TestMatchLongerSuffixWins(t *testing.T) {
	assertMatchedInEveryOrder(t, "internal/b/util.go", []FileCoverage{
		{Path: "util.go", Lines: map[int]int64{1: 0}},
		{Path: "b/util.go", Lines: map[int]int64{1: 0}},
		{Path: "/repo/internal/b/util.go", Lines: map[int]int64{1: 1}},
	}, "/repo/internal/b/util.go")
	assertMatchedInEveryOrder(t, "internal/b/util.go", []FileCoverage{
		{Path: "util.go", Lines: map[int]int64{1: 0}},
		{Path: "./util.go", Lines: map[int]int64{1: 0}},
		{Path: "/repo/internal/b/util.go", Lines: map[int]int64{1: 1}},
	}, "/repo/internal/b/util.go")
}

func TestMatchRootFileBesideDeeperFile(t *testing.T) {
	assertMatchedInEveryOrder(t, "main.go", []FileCoverage{
		{Path: "github.com/example/main.go", Lines: map[int]int64{1: 1}},
		{Path: "github.com/example/pkg/main.go", Lines: map[int]int64{1: 1}},
		{Path: "github.com/example/cmd/x/main.go", Lines: map[int]int64{1: 1}},
	}, "github.com/example/main.go")
}

func TestMatchRootFileBesideDeeperFileAbsolute(t *testing.T) {
	assertMatchedInEveryOrder(t, "index.ts", []FileCoverage{
		{Path: "/home/runner/work/r/r/index.ts", Lines: map[int]int64{1: 1}},
		{Path: "/home/runner/work/r/r/src/index.ts", Lines: map[int]int64{1: 1}},
	}, "/home/runner/work/r/r/index.ts")
}

func TestMatchTieWithoutRootEntryStaysAmbiguous(t *testing.T) {
	assertAmbiguousInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "/home/r/a/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/app/b/util.go", Lines: map[int]int64{1: 1}},
	})
}

func TestMatchTieBetweenIdenticalEntriesStaysAmbiguous(t *testing.T) {
	assertAmbiguousInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "/r/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/util.go", Lines: map[int]int64{1: 0}},
		{Path: "/r/a/util.go", Lines: map[int]int64{1: 1}},
	})
}

func TestMatchRootEntryWinsTieWithoutCommonRoot(t *testing.T) {
	assertMatchedInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "/r/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/a/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/x/y.go", Lines: map[int]int64{1: 1}},
	}, "/r/util.go")
}

func TestMatchRelativeEntryWinsTieOverAbsolute(t *testing.T) {
	assertMatchedInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/a/x.go", Lines: map[int]int64{1: 1}},
	}, "util.go")
}

func TestMatchTwoRootEntriesStayAmbiguous(t *testing.T) {
	assertAmbiguousInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "/r/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r//util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/a/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/x/y.go", Lines: map[int]int64{1: 1}},
	})
}

func TestMatchRepeatedDirectoryDoesNotWinTie(t *testing.T) {
	tests := []struct {
		changed string
		files   []FileCoverage
		want    string
	}{
		{"src/a.ts", []FileCoverage{lineEntry("src/a.ts"), lineEntry("src/src/a.ts")}, "src/a.ts"},
		{"a/b/c.go", []FileCoverage{lineEntry("a/b/c.go"), lineEntry("a/a/b/c.go")}, "a/b/c.go"},
		{"internal/a.go", []FileCoverage{goEntry("github.com/o/r/internal/a.go"), goEntry("github.com/o/r/internal/internal/a.go")}, "github.com/o/r/internal/a.go"},
	}
	for _, tt := range tests {
		t.Run(tt.changed, func(t *testing.T) {
			assertMatchedInEveryOrder(t, tt.changed, tt.files, tt.want)
		})
	}
}

func TestMatchRepeatedDirectoryBothChanged(t *testing.T) {
	diff := []FileDiff{{Path: "src/a.ts", Added: []int{1}}, {Path: "src/src/a.ts", Added: []int{1}}}
	files := []FileCoverage{
		{Path: "src/a.ts", Lines: map[int]int64{1: 1}},
		{Path: "src/src/a.ts", Lines: map[int]int64{1: 1}},
	}
	for _, order := range permutations(files) {
		got := Compute(diff, order, ".")
		var pairs [][2]string
		for _, f := range got.Files {
			pairs = append(pairs, [2]string{f.Path, f.ReportPath})
		}
		want := [][2]string{{"src/a.ts", "src/a.ts"}, {"src/src/a.ts", "src/src/a.ts"}}
		if !reflect.DeepEqual(pairs, want) || len(got.Ambiguous) != 0 {
			t.Fatalf("reports %v: got %v ambiguous %v, want each changed file matched to its own entry", reportPaths(order), pairs, got.Ambiguous)
		}
	}
}

func TestMatchWorkDir(t *testing.T) {
	diff := []FileDiff{
		{Path: "pkg-a/src/index.ts", Added: []int{1}},
		{Path: "pkg-b/src/index.ts", Added: []int{1}},
	}
	files := []FileCoverage{{Path: "src/index.ts", Lines: map[int]int64{1: 1}}}

	got := Compute(diff, files, "pkg-a")
	if len(got.Files) != 1 || got.Files[0].Path != "pkg-a/src/index.ts" || len(got.Ambiguous) != 0 {
		t.Fatalf("workDir pkg-a: got %+v, want only pkg-a/src/index.ts", got)
	}

	got = Compute(diff, files, ".")
	if len(got.Files) != 0 {
		t.Fatalf("workDir .: files = %+v, want none", got.Files)
	}
	if want := []string{"pkg-a/src/index.ts", "pkg-b/src/index.ts"}; !reflect.DeepEqual(got.Ambiguous, want) {
		t.Fatalf("workDir .: ambiguous = %v, want %v", got.Ambiguous, want)
	}
}

func TestMatchWorkDirSkipsAbsoluteReport(t *testing.T) {
	diff := []FileDiff{
		{Path: "pkg-a/src/index.ts", Added: []int{1}},
		{Path: "pkg-b/src/index.ts", Added: []int{1}},
	}
	files := []FileCoverage{{Path: "/src/index.ts", Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, "./pkg-a/")
	if len(got.Files) != 0 || len(got.Ambiguous) != 2 {
		t.Fatalf("got %+v, want both changed files ambiguous", got)
	}
}

func TestMatchWindowsPath(t *testing.T) {
	diff := []FileDiff{{Path: "src/x.ts", Added: []int{1}}}
	files := []FileCoverage{{Path: `C:\a\repo\repo\src\x.ts`, Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, ".")
	if len(got.Files) != 1 || got.Files[0].Covered != 1 {
		t.Fatalf("got %+v, want src/x.ts matched", got)
	}
}

func TestMatchWindowsPathWithWorkDir(t *testing.T) {
	diff := []FileDiff{{Path: "web/src/x.ts", Added: []int{1}}}
	files := []FileCoverage{{Path: `src\x.ts`, Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, `web`)
	if len(got.Files) != 1 || got.Files[0].Path != "web/src/x.ts" {
		t.Fatalf("got %+v, want web/src/x.ts matched", got)
	}
}

func TestMatchTwoReportsTie(t *testing.T) {
	diff := []FileDiff{{Path: "lib/a.go", Added: []int{1}}}
	files := []FileCoverage{
		{Path: "x/lib/a.go", Lines: map[int]int64{1: 1}},
		{Path: "/y/lib/a.go", Lines: map[int]int64{1: 1}},
	}
	got := Compute(diff, files, ".")
	if len(got.Files) != 0 || !reflect.DeepEqual(got.Ambiguous, []string{"lib/a.go"}) {
		t.Fatalf("got %+v, want lib/a.go ambiguous", got)
	}
}

func TestMatchRequiresWholeSegments(t *testing.T) {
	diff := []FileDiff{{Path: "a.go", Added: []int{1}}, {Path: "src/main.go", Added: []int{1}}}
	files := []FileCoverage{
		{Path: "/repo/xa.go", Lines: map[int]int64{1: 1}},
		{Path: "/repo/mysrc/main.go", Lines: map[int]int64{1: 1}},
	}
	got := Compute(diff, files, ".")
	if len(got.Files) != 0 || len(got.Ambiguous) != 0 {
		t.Fatalf("got %+v, want no match", got)
	}
}

func TestMatchSkipsPathsWithoutSegments(t *testing.T) {
	diff := []FileDiff{{Path: "./", Added: []int{1}}, {Path: "a.go", Added: []int{1}}}
	files := []FileCoverage{{Path: `C:\`, Lines: map[int]int64{1: 1}}, {Path: "a.go", Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, ".")
	if len(got.Files) != 1 || got.Files[0].Path != "a.go" || len(got.Ambiguous) != 0 {
		t.Fatalf("got %+v, want only a.go matched", got)
	}
}

func TestMatchLowerClaimantIgnored(t *testing.T) {
	diff := []FileDiff{
		{Path: "lib/util.go", Added: []int{1}},
		{Path: "other/lib/util.go", Added: []int{1}},
	}
	files := []FileCoverage{{Path: "/repo/other/lib/util.go", Lines: map[int]int64{1: 1}}}
	got := Compute(diff, files, ".")
	if len(got.Files) != 1 || got.Files[0].Path != "other/lib/util.go" || len(got.Ambiguous) != 0 {
		t.Fatalf("got %+v, want only other/lib/util.go matched", got)
	}
}

func goEntry(path string) FileCoverage {
	return FileCoverage{Path: path, Blocks: []Block{{1, 1, 1}}}
}

func lineEntry(path string) FileCoverage {
	return FileCoverage{Path: path, Lines: map[int]int64{1: 1}}
}

func TestMatchLongerReportPathNeedsCommonRoot(t *testing.T) {
	goReport := []FileCoverage{goEntry("github.com/o/r/cmd/coverlint/main.go"), goEntry("github.com/o/r/internal/md/md.go")}
	absReport := []FileCoverage{lineEntry("/home/runner/work/r/r/src/a.ts"), lineEntry("/home/runner/work/r/r/lib/b.ts")}
	winReport := []FileCoverage{lineEntry(`D:\a\r\r\src\a.ts`), lineEntry(`D:\a\r\r\lib\b.ts`)}
	tests := []struct {
		name    string
		changed string
		workDir string
		files   []FileCoverage
		want    string
	}{
		{"relative deeper file", "main.go", ".", []FileCoverage{lineEntry("cmd/coverlint/main.go"), lineEntry("internal/md/md.go")}, ""},
		{"go deeper file", "main.go", ".", goReport, ""},
		{"go under module root", "internal/md/md.go", ".", goReport, "github.com/o/r/internal/md/md.go"},
		{"absolute under checkout", "src/a.ts", ".", absReport, "/home/runner/work/r/r/src/a.ts"},
		{"absolute deeper file", "a.ts", ".", absReport, ""},
		{"kinds kept apart", "pkg/a.go", ".", []FileCoverage{
			goEntry("github.com/o/r/pkg/a.go"), goEntry("github.com/o/r/cmd/x/main.go"),
			lineEntry("web/src/b.ts"), lineEntry("web/lib/c.ts"),
		}, "github.com/o/r/pkg/a.go"},
		{"module path without dot", "pkg/a.go", ".", []FileCoverage{
			goEntry("myapp/pkg/a.go"), goEntry("myapp/cmd/x/main.go"),
			lineEntry("web/src/b.ts"), lineEntry("web/lib/c.ts"),
		}, "myapp/pkg/a.go"},
		{"checkout in subdirectory", "src/a.ts", ".", []FileCoverage{lineEntry("app/src/a.ts"), lineEntry("app/lib/b.ts")}, "app/src/a.ts"},
		{"absolute without common root", "src/a.ts", ".", []FileCoverage{lineEntry("/home/runner/work/r/r/src/a.ts"), lineEntry("/app/lib/b.ts")}, "/home/runner/work/r/r/src/a.ts"},
		{"every file in one directory", "a.ts", ".", []FileCoverage{lineEntry("src/a.ts"), lineEntry("src/b.ts")}, "src/a.ts"},
		{"windows under checkout", "src/a.ts", ".", winReport, `D:\a\r\r\src\a.ts`},
		{"windows deeper file", "a.ts", ".", winReport, ""},
		{"work dir full path", "web/src/a.ts", "web", []FileCoverage{lineEntry("src/a.ts"), lineEntry("lib/b.ts")}, "src/a.ts"},
		{"work dir deeper file", "a.ts", "web", []FileCoverage{lineEntry("src/a.ts"), lineEntry("lib/b.ts")}, ""},
		{"go work dir full path", "svc/myapp/pkg/a.go", "svc", []FileCoverage{goEntry("myapp/pkg/a.go"), goEntry("myapp/cmd/x/main.go")}, "myapp/pkg/a.go"},
		{"go work dir deeper file", "main.go", "svc", []FileCoverage{goEntry("myapp/pkg/a.go"), goEntry("myapp/cmd/x/main.go")}, ""},
		{"absolute deeper files once tied", "util.go", ".", []FileCoverage{lineEntry("/r/a/util.go"), lineEntry("/r/b/util.go")}, ""},
		{"relative deeper files once tied", "lib/a.go", ".", []FileCoverage{lineEntry("x/lib/a.go"), lineEntry("y/lib/a.go")}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := []FileDiff{{Path: tt.changed, Added: []int{1}}}
			for _, order := range permutations(tt.files) {
				got := Compute(diff, order, tt.workDir)
				if len(got.Ambiguous) != 0 {
					t.Fatalf("reports %v: ambiguous %v", reportPaths(order), got.Ambiguous)
				}
				if tt.want == "" {
					if len(got.Files) != 0 {
						t.Fatalf("reports %v: %s matched to %s, want unmatched", reportPaths(order), tt.changed, got.Files[0].ReportPath)
					}
					continue
				}
				if len(got.Files) != 1 || got.Files[0].ReportPath != tt.want {
					t.Fatalf("reports %v: got %+v, want %s matched to %s", reportPaths(order), got.Files, tt.changed, tt.want)
				}
			}
		})
	}
}

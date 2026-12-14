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
		{Path: "/r/a/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/b/util.go", Lines: map[int]int64{1: 1}},
	})
}

func TestMatchTieBetweenIdenticalEntriesStaysAmbiguous(t *testing.T) {
	assertAmbiguousInEveryOrder(t, "util.go", []FileCoverage{
		{Path: "/r/util.go", Lines: map[int]int64{1: 1}},
		{Path: "/r/util.go", Lines: map[int]int64{1: 0}},
		{Path: "/r/a/util.go", Lines: map[int]int64{1: 1}},
	})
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
		{Path: "y/lib/a.go", Lines: map[int]int64{1: 1}},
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

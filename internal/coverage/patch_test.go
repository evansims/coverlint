package coverage

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/evansims/coverlint/internal/patch"
)

const wantPatchSection = "### Changed lines\n\n" +
	"**75.0%** of changed lines are covered (3 of 4). Minimum: 80.0%.\n\n" +
	"| File | Covered | Lines not covered |\n" +
	"|------|---------|-------------------|\n" +
	"| `src/main.ts` | 3 of 4 | 3 |\n"

type patchRun struct {
	err     error
	stdout  string
	output  string
	summary string
}

func diffFixture(name string) string {
	return filepath.Join("..", "..", "testdata", "diff", name)
}

func runWithPatch(t *testing.T, env map[string]string) patchRun {
	t.Helper()
	outputFile, summaryFile := setupGitHubEnv(t)
	buf := captureStdout(t)
	all := map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
		"COVERLINT_DIFF":          diffFixture("main-ts.diff"),
	}
	maps.Copy(all, env)
	setInputEnv(t, all)
	err := Run()
	output, rerr := os.ReadFile(outputFile)
	if rerr != nil {
		t.Fatal(rerr)
	}
	summary, rerr := os.ReadFile(summaryFile)
	if rerr != nil {
		t.Fatal(rerr)
	}
	return patchRun{err: err, stdout: buf.String(), output: string(output), summary: string(summary)}
}

func TestRunMinPatchFails(t *testing.T) {
	r := runWithPatch(t, map[string]string{"INPUT_MIN-PATCH": "80"})

	var thresholdErr *ThresholdError
	if !errors.As(r.err, &thresholdErr) {
		t.Fatalf("Run() error = %v, want a *ThresholdError", r.err)
	}
	if want := "::error::coverage: changed lines 75.0% < 80.0% required (1 of 4 not covered)\n"; !strings.Contains(r.stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", r.stdout, want)
	}
	if !strings.Contains(r.output, "passed=false\n") {
		t.Errorf("output = %q, want passed=false", r.output)
	}
	value := outputValue(t, r.output, "patch")
	for _, want := range []string{`"covered":3`, `"total":4`, `"percent":75`} {
		if !strings.Contains(value, want) {
			t.Errorf("patch output = %s, want it to contain %s", value, want)
		}
	}
	if !strings.Contains(r.summary, wantPatchSection) {
		t.Errorf("summary = %q, want it to contain %q", r.summary, wantPatchSection)
	}
	table := strings.Index(r.summary, "## Coverage Results")
	section := strings.Index(r.summary, "### Changed lines")
	suggestions := strings.Index(r.summary, "### Top Opportunities")
	if table < 0 || section < table || suggestions < section {
		t.Errorf("summary sections out of order: results %d, changed lines %d, suggestions %d", table, section, suggestions)
	}
}

func TestRunMinPatchPasses(t *testing.T) {
	r := runWithPatch(t, map[string]string{"INPUT_MIN-PATCH": "70", "INPUT_MIN-COVERAGE": "50"})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if !strings.Contains(r.output, "passed=true\n") {
		t.Errorf("output = %q, want passed=true", r.output)
	}
	if want := "(3 of 4). Minimum: 70.0%.\n"; !strings.Contains(r.summary, want) {
		t.Errorf("summary = %q, want it to contain %q", r.summary, want)
	}
	if want := "::notice::coverage: score 72.5%, line 75.0%, branch 50.0%, function 100.0% (all minimums met)\n"; !strings.Contains(r.stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", r.stdout, want)
	}
}

func TestRunMinPatchFailsWithMinCoverage(t *testing.T) {
	r := runWithPatch(t, map[string]string{"INPUT_MIN-PATCH": "80", "INPUT_MIN-COVERAGE": "50"})

	var thresholdErr *ThresholdError
	if !errors.As(r.err, &thresholdErr) {
		t.Fatalf("Run() error = %v, want a *ThresholdError", r.err)
	}
	if strings.Contains(r.stdout, "all minimums met") {
		t.Errorf("stdout = %q, want no all minimums met notice", r.stdout)
	}
	if want := "::error::coverage: changed lines 75.0% < 80.0% required (1 of 4 not covered)\n"; !strings.Contains(r.stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", r.stdout, want)
	}
	if results := outputValue(t, r.output, "results"); !strings.Contains(results, `"passed":false`) {
		t.Errorf("results output = %s, want \"passed\":false", results)
	}
	if !strings.Contains(r.summary, "| **Fail** |") {
		t.Errorf("summary = %q, want a **Fail** row", r.summary)
	}
}

func TestPatchViolation(t *testing.T) {
	tests := []struct {
		name     string
		covered  int
		total    int
		percent  float64
		minimum  float64
		wantFail bool
	}{
		{"exactly at the minimum", 29, 50, 58, 58, false},
		{"rounds up to the minimum", 1999, 2000, 100, 100, true},
		{"below the minimum", 3, 4, 75, 80, true},
		{"a rounding error below the minimum", 9, 10, 90, 90.00000000000001, false},
		{"0.01 below the minimum", 9, 10, 90, 90.01, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &patch.Result{Covered: tt.covered, Total: tt.total, Percent: tt.percent}
			v, failed := patchViolation(result, floatPtr(tt.minimum))
			if failed != tt.wantFail {
				t.Errorf("patchViolation() failed = %v (%s), want %v", failed, FormatViolation(v), tt.wantFail)
			}
		})
	}
}

func TestRunPatchWithoutMinimum(t *testing.T) {
	r := runWithPatch(t, nil)

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if want := "**75.0%** of changed lines are covered (3 of 4).\n"; !strings.Contains(r.summary, want) {
		t.Errorf("summary = %q, want it to contain %q", r.summary, want)
	}
	if strings.Contains(r.summary, "Minimum") {
		t.Errorf("summary = %q, want no Minimum sentence", r.summary)
	}
}

func TestRunPatchFailOnErrorFalse(t *testing.T) {
	r := runWithPatch(t, map[string]string{"INPUT_MIN-PATCH": "80", "INPUT_FAIL-ON-ERROR": "false"})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if !strings.Contains(r.stdout, "::warning::coverage: changed lines") {
		t.Errorf("stdout = %q, want a changed lines warning", r.stdout)
	}
	if !strings.Contains(r.output, "passed=false\n") {
		t.Errorf("output = %q, want passed=false", r.output)
	}
}

func TestRunPatchAnnotations(t *testing.T) {
	const want = "::warning file=src/main.ts,line=3,endLine=3::Changed line 3 is not covered by tests\n"

	t.Run("enabled", func(t *testing.T) {
		r := runWithPatch(t, nil)
		if !strings.Contains(r.stdout, want) {
			t.Errorf("stdout = %q, want it to contain %q", r.stdout, want)
		}
	})

	t.Run("disabled", func(t *testing.T) {
		r := runWithPatch(t, map[string]string{"INPUT_ANNOTATIONS": "false"})
		if strings.Contains(r.stdout, "file=") {
			t.Errorf("stdout = %q, want no file annotations", r.stdout)
		}
	})
}

func TestRunNoDiffChangesNothing(t *testing.T) {
	delimiters := regexp.MustCompile(`COVERLINT_[A-Z_]+_[0-9a-f]{32}`)
	timestamps := regexp.MustCompile(`"timestamp":"[^"]*"`)
	normalize := func(s string) string {
		return timestamps.ReplaceAllString(delimiters.ReplaceAllString(s, "DELIMITER"), `"timestamp":"TIMESTAMP"`)
	}

	before := runWithPatch(t, map[string]string{"COVERLINT_DIFF": ""})
	after := runWithPatch(t, map[string]string{"COVERLINT_DIFF": "", "INPUT_MIN-PATCH": "80"})

	if before.err != nil || after.err != nil {
		t.Fatalf("Run() errors = %v, %v", before.err, after.err)
	}
	if after.stdout != before.stdout {
		t.Errorf("stdout = %q, want %q", after.stdout, before.stdout)
	}
	if normalize(after.output) != normalize(before.output) {
		t.Errorf("output = %q, want %q", after.output, before.output)
	}
	if after.summary != before.summary {
		t.Errorf("summary = %q, want %q", after.summary, before.summary)
	}
	if strings.Contains(after.output, "patch<<") {
		t.Errorf("output = %q, want no patch output", after.output)
	}
}

func TestRunPatchNothingMeasurable(t *testing.T) {
	r := runWithPatch(t, map[string]string{
		"COVERLINT_DIFF":  diffFixture("readme.diff"),
		"INPUT_MIN-PATCH": "100",
	})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if !strings.Contains(r.output, "passed=true\n") {
		t.Errorf("output = %q, want passed=true", r.output)
	}
	if want := "### Changed lines\n\nNo measurable changed lines.\n\n"; !strings.Contains(r.summary, want) {
		t.Errorf("summary = %q, want it to contain %q", r.summary, want)
	}
}

func TestRunPatchUnreadableDiff(t *testing.T) {
	malformed := filepath.Join(t.TempDir(), "malformed.diff")
	if err := os.WriteFile(malformed, []byte("diff --git a/x b/x\n+++ b/x\n@@ nonsense\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing":   filepath.Join(t.TempDir(), "missing.diff"),
		"malformed": malformed,
	} {
		t.Run(name, func(t *testing.T) {
			r := runWithPatch(t, map[string]string{"COVERLINT_DIFF": path, "INPUT_MIN-PATCH": "80"})
			if r.err != nil {
				t.Fatalf("Run() error = %v", r.err)
			}
			if !strings.Contains(r.stdout, "::warning::changed-line coverage skipped:") {
				t.Errorf("stdout = %q, want a skipped warning", r.stdout)
			}
			if strings.Contains(r.output, "patch<<") || strings.Contains(r.summary, "### Changed lines") {
				t.Errorf("a skipped check wrote a patch output or summary section")
			}
		})
	}
}

func TestRunPatchGocover(t *testing.T) {
	r := runWithPatch(t, map[string]string{
		"INPUT_PATH":              "basic.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "gocover"),
		"COVERLINT_DIFF":          diffFixture("pkg-main-go.diff"),
	})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if value := outputValue(t, r.output, "patch"); !strings.Contains(value, `"uncovered":[[14,16],[24,26]]`) {
		t.Errorf("patch output = %s, want uncovered [[14,16],[24,26]]", value)
	}
}

func TestComputePatch(t *testing.T) {
	t.Run("no diff", func(t *testing.T) {
		got, err := computePatch(&Input{}, &CoverageResult{})
		if got != nil || err != nil {
			t.Errorf("computePatch() = %v, %v, want nil, nil", got, err)
		}
	})

	t.Run("lines and blocks of one path", func(t *testing.T) {
		diff := filepath.Join(t.TempDir(), "change.diff")
		content := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -0,0 +1,4 @@\n+1\n+2\n+3\n+4\n"
		if err := os.WriteFile(diff, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		combined := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{"a.go": {Lines: map[int]int64{1: 1}}},
			BlockDetails: map[string]map[string]*BlockEntry{"a.go": {
				"2.1,3.2": {Stmts: 1, Count: 0},
				"broken":  {Stmts: 1, Count: 1},
				"4.1,4.9": {Stmts: 1, Count: 2},
			}},
		}
		got, err := computePatch(&Input{DiffPath: diff, WorkDir: "."}, combined)
		if err != nil {
			t.Fatalf("computePatch() error = %v", err)
		}
		if got.Covered != 2 || got.Total != 4 || len(got.Files) != 1 {
			t.Fatalf("computePatch() = %+v, want 2 of 4 in one file", got)
		}
		if fmt.Sprint(got.Files[0].Uncovered) != "[[2 3]]" {
			t.Errorf("uncovered = %v, want [[2 3]]", got.Files[0].Uncovered)
		}
	})
}

func TestPatchSummaryLimits(t *testing.T) {
	result := &patch.Result{Covered: 1, Total: 60, Percent: 1.7, Files: []patch.FileResult{
		{Path: "covered.go", Covered: 1, Total: 1, Uncovered: [][2]int{}},
	}}
	var ranges [][2]int
	for i := range 14 {
		ranges = append(ranges, [2]int{i * 10, i*10 + i%2})
	}
	result.Files = append(result.Files, patch.FileResult{Path: "a|b.go", Total: 21, Uncovered: ranges})
	for i := range 51 {
		result.Files = append(result.Files, patch.FileResult{Path: fmt.Sprintf("f%02d.go", i), Total: 1, Uncovered: [][2]int{{1, 1}}})
	}
	result.Ambiguous = []string{"x`y.go", "z.go"}

	got := patchSummary(result, nil)

	wantRanges := "| `a\\|b.go` | 0 of 21 | 0, 10-11, 20, 30-31, 40, 50-51, 60, 70-71, 80, 90-91, 100, 110-111, +2 more |\n"
	if !strings.Contains(got, wantRanges) {
		t.Errorf("summary = %q, want it to contain %q", got, wantRanges)
	}
	if strings.Contains(got, "covered.go") {
		t.Error("summary lists a file with no uncovered lines")
	}
	if !strings.Contains(got, "| `f48.go` |") || strings.Contains(got, "| `f49.go` |") {
		t.Error("summary should list 50 files: a|b.go and f00.go to f48.go")
	}
	if want := "| `f48.go` | 0 of 1 | 1 |\n\n…and 2 more files\n\n"; !strings.Contains(got, want) {
		t.Errorf("summary = %q, want it to contain %q", got, want)
	}
	if want := "Skipped, matched by more than one report entry: ``x`y.go``, `z.go`\n"; !strings.Contains(got, want) {
		t.Errorf("summary = %q, want it to contain %q", got, want)
	}
}

func TestPatchSummaryMoreFiles(t *testing.T) {
	tests := []struct {
		files int
		want  string
	}{
		{maxPatchRows + 1, "\n\n…and 1 more file\n\n"},
		{maxPatchRows + 2, "\n\n…and 2 more files\n\n"},
	}
	for _, tt := range tests {
		result := &patch.Result{Total: tt.files}
		for i := range tt.files {
			result.Files = append(result.Files, patch.FileResult{Path: fmt.Sprintf("f%02d.go", i), Total: 1, Uncovered: [][2]int{{1, 1}}})
		}
		if got := patchSummary(result, nil); !strings.HasSuffix(got, tt.want) {
			t.Errorf("%d files: summary ends %q, want %q", tt.files, got[max(0, len(got)-40):], tt.want)
		}
	}
}

func TestPatchSummaryNothingMeasurable(t *testing.T) {
	got := patchSummary(&patch.Result{Percent: 100, Files: []patch.FileResult{}}, floatPtr(90))
	if want := "### Changed lines\n\nNo measurable changed lines.\n\n"; got != want {
		t.Errorf("patchSummary() = %q, want %q", got, want)
	}
}

func TestEmitPatchAnnotationsLimit(t *testing.T) {
	var buf bytes.Buffer
	annotator := NewAnnotator(AnnotationConfig{Mode: "all"}, &buf)
	result := &patch.Result{Files: []patch.FileResult{
		{Path: "a.go", Uncovered: [][2]int{{7, 8}, {10, 10}}},
		{Path: "b.go", Uncovered: [][2]int{{1, 1}, {3, 3}, {5, 5}, {7, 7}, {9, 9}, {11, 11}, {13, 13}, {15, 15}, {17, 17}}},
	}}

	emitPatchAnnotations(annotator, result)

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("emitted %d annotations, want 10:\n%s", len(lines), buf.String())
	}
	if want := "::warning file=a.go,line=7,endLine=8::Changed lines 7-8 are not covered by tests"; lines[0] != want {
		t.Errorf("first annotation = %q, want %q", lines[0], want)
	}
	if want := "::warning file=b.go,line=15,endLine=15::Changed line 15 is not covered by tests"; lines[9] != want {
		t.Errorf("last annotation = %q, want %q", lines[9], want)
	}
}

package coverage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func setInputEnv(t *testing.T, env map[string]string) {
	t.Helper()
	// Clear all input env vars first
	for _, key := range []string{
		"INPUT_PATH", "INPUT_FORMAT",
		"INPUT_WORKING-DIRECTORY", "INPUT_FAIL-ON-ERROR",
		"INPUT_MIN-COVERAGE", "INPUT_MIN-LINE", "INPUT_MIN-BRANCH", "INPUT_MIN-FUNCTION",
		"INPUT_WEIGHT-LINE", "INPUT_WEIGHT-BRANCH", "INPUT_WEIGHT-FUNCTION",
		"INPUT_SUGGESTIONS", "INPUT_ANNOTATIONS",
		"INPUT_BASELINE", "INPUT_MIN-DELTA", "INPUT_SARIF",
		"INPUT_MIN-PATCH", "COVERLINT_DIFF", "COVERLINT_TREE",
		"INPUT_RECORD", "COVERLINT_RECORD_DIR", "COVERLINT_TOOL_VERSION",
		"INPUT_BASELINE-BRANCH", "COVERLINT_BASELINE_FILE", "COVERLINT_BASELINE_STATUS",
	} {
		t.Setenv(key, "")
	}
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func setupGitHubEnv(t *testing.T) (outputFile, summaryFile string) {
	t.Helper()
	outputFile = filepath.Join(t.TempDir(), "github_output")
	summaryFile = filepath.Join(t.TempDir(), "github_summary")
	if err := os.WriteFile(outputFile, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(summaryFile, nil, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_OUTPUT", outputFile)
	t.Setenv("GITHUB_STEP_SUMMARY", summaryFile)
	return
}

func outputValue(t *testing.T, content, name string) string {
	t.Helper()
	prefix := name + "<<"
	start := strings.Index("\n"+content, "\n"+prefix)
	if start < 0 {
		t.Fatalf("output %q not found", name)
	}
	rest := content[start+len(prefix):]
	delimiter, body, ok := strings.Cut(rest, "\n")
	if !ok {
		t.Fatalf("output %q has no body", name)
	}
	value, _, ok := strings.Cut(body, "\n"+delimiter+"\n")
	if !ok {
		t.Fatalf("output %q has no closing delimiter", name)
	}
	return value
}

func captureStdout(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := stdout
	stdout = &buf
	t.Cleanup(func() { stdout = previous })
	return &buf
}

func TestRunIntegration(t *testing.T) {
	outputFile, summaryFile := setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_FAIL-ON-ERROR":     "true",
		"INPUT_MIN-LINE":          "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	output, _ := os.ReadFile(outputFile)
	if len(output) == 0 {
		t.Error("expected outputs to be written")
	}

	summary, _ := os.ReadFile(summaryFile)
	if len(summary) == 0 {
		t.Error("expected summary to be written")
	}
}

func TestRunThresholdFailure(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_FAIL-ON-ERROR":     "true",
		"INPUT_MIN-LINE":          "80",
	})

	err := Run()
	if err == nil {
		t.Fatal("expected Run() to return error when threshold not met")
	}
}

func TestRunAutoFormat(t *testing.T) {
	outputFile, summaryFile := setupGitHubEnv(t)

	// Use gocover testdata — place a cover.out in a temp dir so auto-discovery finds it
	dir := t.TempDir()
	src := filepath.Join("..", "..", "testdata", "gocover", "basic.out")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), data, 0644); err != nil {
		t.Fatal(err)
	}

	// No format, no path — both auto-discovered
	setInputEnv(t, map[string]string{
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_MIN-LINE":          "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with auto-format returned error: %v", err)
	}

	output, _ := os.ReadFile(outputFile)
	if len(output) == 0 {
		t.Error("expected outputs to be written")
	}

	summary, _ := os.ReadFile(summaryFile)
	if len(summary) == 0 {
		t.Error("expected summary to be written")
	}
}

func TestRunFailOnErrorFalse(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_FAIL-ON-ERROR":     "false",
		"INPUT_MIN-LINE":          "80",
	})

	// Should NOT error even though threshold fails, because fail-on-error is false
	if err := Run(); err != nil {
		t.Fatalf("Run() should not error with fail-on-error=false, got: %v", err)
	}
}

func TestRunExplicitFormatAutoDiscoverPaths(t *testing.T) {
	setupGitHubEnv(t)

	// Create a temp dir with a gocover file at a default path
	dir := t.TempDir()
	src := filepath.Join("..", "..", "testdata", "gocover", "basic.out")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), data, 0644); err != nil {
		t.Fatal(err)
	}

	// Explicit format, no path — should auto-discover paths for the format
	setInputEnv(t, map[string]string{
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_MIN-LINE":          "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with explicit format and auto-discover paths returned error: %v", err)
	}
}

func TestRunMultiFormat(t *testing.T) {
	outputFile, summaryFile := setupGitHubEnv(t)

	dir := t.TempDir()

	// Create gocover file
	gocoverData, err := os.ReadFile(filepath.Join("..", "..", "testdata", "gocover", "basic.out"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), gocoverData, 0644); err != nil {
		t.Fatal(err)
	}

	// Create lcov file
	lcovData, err := os.ReadFile(filepath.Join("..", "..", "testdata", "lcov", "basic.info"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lcov.info"), lcovData, 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out, lcov.info",
		"INPUT_FORMAT":            "gocover, lcov",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_MIN-LINE":          "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() multi-format returned error: %v", err)
	}

	output, _ := os.ReadFile(outputFile)
	if !strings.Contains(string(output), "passed=true") {
		t.Error("expected passed=true in output")
	}

	summary, _ := os.ReadFile(summaryFile)
	content := string(summary)
	// Multi-format should show Total row
	if !strings.Contains(content, "**Total**") {
		t.Error("expected bold Total row in multi-format summary")
	}

	var results []EntryResult
	if err := json.Unmarshal([]byte(outputValue(t, string(output), "results")), &results); err != nil {
		t.Fatalf("results output is not JSON: %v", err)
	}
	var names []string
	for _, r := range results {
		names = append(names, r.Name)
		if !r.Passed {
			t.Errorf("results entry %q has passed: false, want true", r.Name)
		}
	}
	if strings.Join(names, ",") != "gocover,lcov,Total" {
		t.Errorf("results names = %v, want [gocover lcov Total]", names)
	}
}

func TestRunLineCoverageAtItsMinimumPasses(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	dir := t.TempDir()

	var lcov strings.Builder
	lcov.WriteString("SF:src/app.js\n")
	for line := 1; line <= 100; line++ {
		hits := 0
		if line <= 57 {
			hits = 1
		}
		fmt.Fprintf(&lcov, "DA:%d,%d\n", line, hits)
	}
	lcov.WriteString("LF:100\nLH:57\nend_of_record\n")
	if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(lcov.String()), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "lcov.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_FAIL-ON-ERROR":     "true",
		"INPUT_MIN-LINE":          "57",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	output, _ := os.ReadFile(outputFile)
	if results := outputValue(t, string(output), "results"); !strings.Contains(results, `"line":57,`) && !strings.Contains(results, `"line":57}`) {
		t.Errorf("results output should carry \"line\":57, got %s", results)
	}
}

func TestRunMergesLcovTotalsWithoutLineDetails(t *testing.T) {
	_, summaryFile := setupGitHubEnv(t)
	dir := t.TempDir()
	for name, content := range map[string]string{
		"a.info": "SF:src/a.js\nLF:10\nLH:7\nend_of_record\n",
		"b.info": "SF:src/b.js\nLF:10\nLH:1\nend_of_record\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "a.info, b.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_FAIL-ON-ERROR":     "true",
		"INPUT_MIN-LINE":          "70",
	})
	out := captureStdout(t)

	if err := Run(); err == nil {
		t.Fatal("Run() passed, want it to fail line coverage of 8 of 20 against min-line: 70")
	}
	if want := "line coverage 40.0% < 70.0% required"; !strings.Contains(out.String(), want) {
		t.Errorf("stdout = %q, want it to contain %q", out.String(), want)
	}
	summary, _ := os.ReadFile(summaryFile)
	if !strings.Contains(string(summary), "40.0%") {
		t.Errorf("summary should show 40.0%%, got %s", summary)
	}
}

func TestRunMergesCoberturaBranchTotals(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "cobertura", "basic.xml"))
	if err != nil {
		t.Fatal(err)
	}
	copied := strings.ReplaceAll(string(data), `filename="foo.go"`, `filename="bar.go"`)
	if copied == string(data) {
		t.Fatal("basic.xml has no filename=\"foo.go\" to rename")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.xml"), data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.xml"), []byte(copied), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "a.xml, b.xml",
		"INPUT_FORMAT":            "cobertura",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_FAIL-ON-ERROR":     "true",
		"INPUT_MIN-BRANCH":        "99",
	})
	captureStdout(t)

	if err := Run(); err == nil {
		t.Fatal("Run() passed, want it to fail branch coverage of 70 of 100 against min-branch: 99")
	}
	output, _ := os.ReadFile(outputFile)
	if results := outputValue(t, string(output), "results"); !strings.Contains(results, `"branch":70,`) && !strings.Contains(results, `"branch":70}`) {
		t.Errorf("results output should carry \"branch\":70, got %s", results)
	}
}

func TestRunMergesCoberturaBranchesByCondition(t *testing.T) {
	report := func(covered int) string {
		return fmt.Sprintf(`<?xml version="1.0"?><coverage lines-covered="1" lines-valid="1" branches-covered="%[1]d" branches-valid="2"><packages><package><classes><class filename="foo.go"><lines><line number="5" hits="3" branch="true" condition-coverage="%[2]d%% (%[1]d/2)"/></lines></class></classes></package></packages></coverage>`, covered, covered*50)
	}
	tests := []struct {
		name       string
		a, b       string
		wantPass   bool
		wantBranch string
	}{
		{name: "1 of 2 and 2 of 2", a: report(1), b: report(2), wantPass: true, wantBranch: `"branch":100`},
		{name: "the same report twice", a: report(1), b: report(1), wantPass: false, wantBranch: `"branch":50`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "a.xml"), []byte(tt.a), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "b.xml"), []byte(tt.b), 0644); err != nil {
				t.Fatal(err)
			}
			setInputEnv(t, map[string]string{
				"INPUT_PATH":              "a.xml, b.xml",
				"INPUT_FORMAT":            "cobertura",
				"INPUT_WORKING-DIRECTORY": dir,
				"INPUT_FAIL-ON-ERROR":     "true",
				"INPUT_MIN-BRANCH":        "99",
			})
			captureStdout(t)

			err := Run()
			if tt.wantPass && err != nil {
				t.Fatalf("Run() returned error: %v", err)
			}
			if !tt.wantPass && err == nil {
				t.Fatal("Run() passed, want it to fail min-branch: 99")
			}
			output, _ := os.ReadFile(outputFile)
			if results := outputValue(t, string(output), "results"); !strings.Contains(results, tt.wantBranch+",") && !strings.Contains(results, tt.wantBranch+"}") {
				t.Errorf("results output should carry %s, got %s", tt.wantBranch, results)
			}
		})
	}
}

func TestRunMergesJacocoBranchesAndMethodsBySlot(t *testing.T) {
	report := func(mb, cb, methodsMissed, methodsCovered int) string {
		return fmt.Sprintf(`<report name="r"><package name="com/example"><sourcefile name="Foo.java"><line nr="12" mi="0" ci="3" mb="%[1]d" cb="%[2]d"/><counter type="LINE" missed="0" covered="1"/><counter type="BRANCH" missed="%[1]d" covered="%[2]d"/><counter type="METHOD" missed="%[3]d" covered="%[4]d"/></sourcefile></package><counter type="LINE" missed="0" covered="1"/><counter type="BRANCH" missed="%[1]d" covered="%[2]d"/><counter type="METHOD" missed="%[3]d" covered="%[4]d"/></report>`, mb, cb, methodsMissed, methodsCovered)
	}
	tests := []struct {
		name         string
		a, b         string
		wantBranch   float64
		wantFunction float64
	}{
		{
			name:         "1 of 2 and 2 of 2 branches, 5 of 6 and 6 of 6 methods",
			a:            report(1, 1, 1, 5),
			b:            report(0, 2, 0, 6),
			wantBranch:   100,
			wantFunction: 100,
		},
		{
			name:         "the same report twice",
			a:            report(1, 1, 1, 5),
			b:            report(1, 1, 1, 5),
			wantBranch:   50,
			wantFunction: (&Metric{Hit: 5, Total: 6}).Pct(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "a.xml"), []byte(tt.a), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "b.xml"), []byte(tt.b), 0644); err != nil {
				t.Fatal(err)
			}
			setInputEnv(t, map[string]string{
				"INPUT_PATH":              "a.xml, b.xml",
				"INPUT_FORMAT":            "jacoco",
				"INPUT_WORKING-DIRECTORY": dir,
			})
			captureStdout(t)

			if err := Run(); err != nil {
				t.Fatalf("Run() returned error: %v", err)
			}
			output, _ := os.ReadFile(outputFile)
			var results []EntryResult
			if err := json.Unmarshal([]byte(outputValue(t, string(output), "results")), &results); err != nil {
				t.Fatalf("results output is not JSON: %v", err)
			}
			if len(results) != 1 {
				t.Fatalf("results has %d entries, want one jacoco entry", len(results))
			}
			if results[0].Branch == nil || results[0].Function == nil {
				t.Fatalf("results entry has no branch or function: %+v", results[0])
			}
			if got := *results[0].Branch; got != tt.wantBranch {
				t.Errorf("branch = %v, want %v", got, tt.wantBranch)
			}
			if got := *results[0].Function; got != tt.wantFunction {
				t.Errorf("function = %v, want %v", got, tt.wantFunction)
			}
		})
	}
}

func TestRunFormatListedTwice(t *testing.T) {
	outputFile, summaryFile := setupGitHubEnv(t)
	out := captureStdout(t)

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov,lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if strings.Contains(out.String(), "merged 2 coverage reports") {
		t.Errorf("stdout should not report a merge of 2 reports, got:\n%s", out.String())
	}

	summary, _ := os.ReadFile(summaryFile)
	content := string(summary)
	if n := strings.Count(content, "| lcov |"); n != 1 {
		t.Errorf("summary has %d lcov rows, want 1:\n%s", n, content)
	}
	if strings.Contains(content, "Total") {
		t.Errorf("summary should have no Total row:\n%s", content)
	}

	output, _ := os.ReadFile(outputFile)
	var results []EntryResult
	if err := json.Unmarshal([]byte(outputValue(t, string(output), "results")), &results); err != nil {
		t.Fatalf("results output is not JSON: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("results has %d entries, want one lcov entry", len(results))
	}
	if results[0].Name != "lcov" {
		t.Errorf("results entry is %q, want lcov", results[0].Name)
	}
}

func TestRunWithSuggestions(t *testing.T) {
	_, summaryFile := setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	// Use fixture with DA lines so per-file detail is available for suggestions
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "with_suggestions.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_SUGGESTIONS":       "true",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	summary, _ := os.ReadFile(summaryFile)
	content := string(summary)
	if !strings.Contains(content, "Top Opportunities") {
		t.Error("expected suggestions section in summary")
	}
}

func TestRunSuggestionsDisabled(t *testing.T) {
	_, summaryFile := setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "multi_file.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_SUGGESTIONS":       "false",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	summary, _ := os.ReadFile(summaryFile)
	content := string(summary)
	if strings.Contains(content, "Top Opportunities") {
		t.Error("should not contain suggestions when disabled")
	}
}

func TestRunNoReportsParsed(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	// Create a file that is not a valid gocover file
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("garbage"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when no valid reports parsed")
	}
}

func TestRunSkippedThresholds(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "gocover")

	// Gocover doesn't report branch/function, setting thresholds for them should skip
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_MIN-BRANCH":        "50",
		"INPUT_MIN-FUNCTION":      "50",
	})

	out := captureStdout(t)

	// Should pass (skipped thresholds don't cause failures)
	if err := Run(); err != nil {
		t.Fatalf("Run() with skipped thresholds returned error: %v", err)
	}
	for _, want := range []string{
		"::notice::coverage: branch threshold configured but not reported by gocover format, so it was skipped\n",
		"::notice::coverage: function threshold configured but not reported by gocover format, so it was skipped\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout = %q, want it to contain %q", out.String(), want)
		}
	}
}

func TestRunNoThresholds(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with no thresholds returned error: %v", err)
	}
}

func TestRunMinCoverageThreshold(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_MIN-COVERAGE":      "99",
		"INPUT_FAIL-ON-ERROR":     "true",
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when min-coverage threshold not met")
	}
}

func TestReadCoverageFile(t *testing.T) {
	t.Run("reads valid file", func(t *testing.T) {
		f := filepath.Join(t.TempDir(), "test.out")
		content := []byte("mode: set\nfoo.go:1.1,2.1 1 1\n")
		if err := os.WriteFile(f, content, 0644); err != nil {
			t.Fatal(err)
		}
		data, err := readCoverageFile(f)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(data) != string(content) {
			t.Errorf("data mismatch")
		}
	})

	t.Run("errors on missing file", func(t *testing.T) {
		_, err := readCoverageFile("/nonexistent/path/file.out")
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("errors on oversized file", func(t *testing.T) {
		f := filepath.Join(t.TempDir(), "big.out")
		// Create a file that appears large via sparse file
		fh, err := os.Create(f)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = fh.Close() }()
		// Seek past max size to make a sparse file
		if _, err := fh.Seek(maxCoverageFileSize+1, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := fh.Write([]byte{0}); err != nil {
			t.Fatal(err)
		}

		_, err = readCoverageFile(f)
		if err == nil {
			t.Fatal("expected error for oversized file")
		}
		if !strings.Contains(err.Error(), "exceeds maximum size") {
			t.Errorf("error should mention size: %v", err)
		}
	})
}

func TestParseWithFormats(t *testing.T) {
	t.Run("auto-detect format from files", func(t *testing.T) {
		dir := t.TempDir()
		gocoverData, err := os.ReadFile(filepath.Join("..", "..", "testdata", "gocover", "basic.out"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "cover.out"), gocoverData, 0644); err != nil {
			t.Fatal(err)
		}

		results, err := parseWithFormats([]string{"cover.out"}, formatOrder, dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 format result, got %d", len(results))
		}
		if results[0].Format != "gocover" {
			t.Errorf("expected gocover format, got %s", results[0].Format)
		}
	})

	t.Run("errors on unknown format", func(t *testing.T) {
		_, err := parseWithFormats([]string{"file.out"}, []string{"nonexistent"}, ".")
		if err == nil {
			t.Fatal("expected error for unknown format")
		}
	})

	t.Run("errors when no parser succeeds", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bad.out"), []byte("garbage"), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := parseWithFormats([]string{"bad.out"}, []string{"gocover"}, dir)
		if err == nil {
			t.Fatal("expected error when no parser succeeds")
		}
		if want := `parsing "bad.out": gocover: no coverage blocks found`; err.Error() != want {
			t.Errorf("error = %q, want %q", err, want)
		}
	})

	t.Run("reports the parser's reason when one format is configured", func(t *testing.T) {
		dir := t.TempDir()
		report := `<coverage lines-covered="10" lines-valid="1"></coverage>`
		if err := os.WriteFile(filepath.Join(dir, "over.xml"), []byte(report), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := parseWithFormats([]string{"over.xml"}, []string{"cobertura"}, dir)
		if err == nil {
			t.Fatal("expected an error")
		}
		if want := `parsing "over.xml": cobertura: invalid line counts: 10 covered of 1 total`; err.Error() != want {
			t.Errorf("error = %q, want %q", err, want)
		}
	})

	t.Run("names the format when the parser's reason does not", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bad.out"), []byte("f.go:1.1,2.2 many 1\n"), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := parseWithFormats([]string{"bad.out"}, []string{"gocover"}, dir)
		if err == nil {
			t.Fatal("expected an error")
		}
		if want := `parsing "bad.out": gocover: parsing statement count "many"`; !strings.HasPrefix(err.Error(), want) {
			t.Errorf("error = %q, want it to start with %q", err, want)
		}
	})

	t.Run("lists every parser's reason when several formats are configured", func(t *testing.T) {
		dir := t.TempDir()
		report := `<coverage lines-covered="10" lines-valid="1"></coverage>`
		if err := os.WriteFile(filepath.Join(dir, "over.xml"), []byte(report), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := parseWithFormats([]string{"over.xml"}, []string{"lcov", "cobertura", "clover"}, dir)
		if err == nil {
			t.Fatal("expected an error")
		}
		want := `parsing "over.xml": no configured parser succeeded (lcov: no coverage records found; cobertura: invalid line counts: 10 covered of 1 total; clover: no statement data found (is this a valid clover report?))`
		if err.Error() != want {
			t.Errorf("error = %q, want %q", err, want)
		}
	})

	t.Run("shortens an oversized parser reason", func(t *testing.T) {
		dir := t.TempDir()
		report := "f.go:1.1,2.2 " + strings.Repeat("x", 5000) + " 1\n"
		if err := os.WriteFile(filepath.Join(dir, "bad.out"), []byte(report), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := parseWithFormats([]string{"bad.out"}, []string{"gocover"}, dir)
		if err == nil {
			t.Fatal("expected an error")
		}
		if want := `parsing "bad.out": gocover: parsing statement count "xxx`; !strings.HasPrefix(err.Error(), want) {
			t.Errorf("error = %.80q, want it to start with %q", err, want)
		}
		if len(err.Error()) > 400 {
			t.Errorf("error is %d bytes, want at most 400", len(err.Error()))
		}
		if !strings.HasSuffix(err.Error(), "...") {
			t.Errorf("error = %.80q, want it to end with an ellipsis", err)
		}
	})

	t.Run("errors on missing file", func(t *testing.T) {
		_, err := parseWithFormats([]string{"nonexistent.out"}, []string{"gocover"}, t.TempDir())
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})
}

func TestBuildEntryResult(t *testing.T) {
	t.Run("all metrics", func(t *testing.T) {
		r := &CoverageResult{
			Line:     &Metric{Hit: 80, Total: 100},
			Branch:   &Metric{Hit: 60, Total: 100},
			Function: &Metric{Hit: 90, Total: 100},
		}
		entry := buildEntryResult("test", r, DefaultWeights())
		if entry.Name != "test" {
			t.Errorf("name = %q, want %q", entry.Name, "test")
		}
		if entry.Line == nil || *entry.Line != 80.0 {
			t.Errorf("line = %v, want 80.0", entry.Line)
		}
		if entry.Branch == nil || *entry.Branch != 60.0 {
			t.Errorf("branch = %v, want 60.0", entry.Branch)
		}
		if entry.Function == nil || *entry.Function != 90.0 {
			t.Errorf("function = %v, want 90.0", entry.Function)
		}
		if entry.Score == nil {
			t.Fatal("expected score to be set")
		}
	})

	t.Run("line only", func(t *testing.T) {
		r := &CoverageResult{
			Line: &Metric{Hit: 80, Total: 100},
		}
		entry := buildEntryResult("lineonly", r, DefaultWeights())
		if entry.Branch != nil {
			t.Error("expected nil branch")
		}
		if entry.Function != nil {
			t.Error("expected nil function")
		}
	})

	t.Run("no metrics", func(t *testing.T) {
		r := &CoverageResult{}
		entry := buildEntryResult("empty", r, DefaultWeights())
		if entry.Line != nil {
			t.Error("expected nil line")
		}
		if entry.Score == nil || *entry.Score != 0 {
			t.Errorf("expected score 0, got %v", entry.Score)
		}
	})
}

func TestRunWithBaseline(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	// Create a baseline JSON that has a higher score than what we'll get
	baselineJSON := `{"score":99.0,"line":99.0,"timestamp":"2025-01-01T00:00:00Z"}`

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_BASELINE":          baselineJSON,
		"INPUT_MIN-DELTA":         "-5",
		"INPUT_FAIL-ON-ERROR":     "true",
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when baseline delta violation occurs")
	}
}

func TestRunWithBaselinePassingDelta(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	// Baseline with very low score so delta is positive
	baselineJSON := `{"score":10.0,"timestamp":"2025-01-01T00:00:00Z"}`

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_BASELINE":          baselineJSON,
		"INPUT_MIN-DELTA":         "-50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with passing baseline delta returned error: %v", err)
	}
}

func TestRunWithBaselineDeltaFailOnErrorFalse(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	baselineJSON := `{"score":99.0,"timestamp":"2025-01-01T00:00:00Z"}`

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_BASELINE":          baselineJSON,
		"INPUT_MIN-DELTA":         "-1",
		"INPUT_FAIL-ON-ERROR":     "false",
	})

	// Should not error because fail-on-error is false
	if err := Run(); err != nil {
		t.Fatalf("Run() should not error with fail-on-error=false even with baseline violation: %v", err)
	}
}

func TestRunWithInvalidBaseline(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_BASELINE":          "not valid json",
	})

	// Should still succeed — invalid baseline is a warning, not an error
	if err := Run(); err != nil {
		t.Fatalf("Run() should not error with invalid baseline (just warns): %v", err)
	}
}

func TestRunMinDeltaWithoutBaseline(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_MIN-DELTA":         "-5",
	})
	out := captureStdout(t)

	// Should succeed with a warning about min-delta without baseline
	if err := Run(); err != nil {
		t.Fatalf("Run() with min-delta but no baseline should warn, not error: %v", err)
	}
	want := "::warning::min-delta is set but no baseline was provided, so the delta comparison was skipped\n"
	if !strings.Contains(out.String(), want) {
		t.Errorf("stdout = %q, want it to contain %q", out.String(), want)
	}
}

const genericBaselineWarning = "::warning::min-delta is set but no baseline was provided, so the delta comparison was skipped\n"

func writeBaselineFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "coverage-baseline.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunLoadsBaselineFromFile(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	out := captureStdout(t)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
		"INPUT_MIN-DELTA":         "0",
		"COVERLINT_BASELINE_FILE": writeBaselineFile(t, `{"score":99,"timestamp":"2026-01-01T00:00:00Z"}`),
	})

	if err := Run(); err == nil {
		t.Fatal("expected Run() to fail on the delta against the stored baseline")
	}

	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if results := outputValue(t, string(output), "results"); !strings.Contains(results, `"passed":false`) {
		t.Errorf("results output should contain \"passed\":false, got %s", results)
	}
	if strings.Contains(out.String(), "::warning::") {
		t.Errorf("stdout has a warning:\n%s", out)
	}
}

func TestRunBaselineInputWinsOverFile(t *testing.T) {
	setupGitHubEnv(t)
	out := captureStdout(t)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
		"INPUT_MIN-DELTA":         "0",
		"INPUT_BASELINE":          `{"score":10,"timestamp":"2026-01-01T00:00:00Z"}`,
		"COVERLINT_BASELINE_FILE": writeBaselineFile(t, `{"score":99,"timestamp":"2026-01-01T00:00:00Z"}`),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() compared against the stored baseline instead of the baseline input: %v", err)
	}
	if strings.Contains(out.String(), "::warning::") {
		t.Errorf("stdout has a warning:\n%s", out)
	}
}

func TestRunWarnsWhenStoredBaselineMissing(t *testing.T) {
	testRunWarnsAboutStoredBaseline(t, "missing", "release/x",
		"::warning::min-delta is set but no coverage-baseline.json was found on branch release/x, so the delta comparison was skipped. The publish action stores one after a push to the default branch passes; if it has, check that the token can read this repository.\n")
}

func TestRunWarnsWhenStoredBaselineMissingNamesTheDefaultBranch(t *testing.T) {
	testRunWarnsAboutStoredBaseline(t, "missing", "",
		"::warning::min-delta is set but no coverage-baseline.json was found on branch coverlint, so the delta comparison was skipped. The publish action stores one after a push to the default branch passes; if it has, check that the token can read this repository.\n")
}

func TestRunWarnsWhenStoredBaselineUnreadable(t *testing.T) {
	testRunWarnsAboutStoredBaseline(t, "error", "release/x",
		"::warning::min-delta is set but the stored baseline could not be read from branch release/x, so the delta comparison was skipped. The token needs contents: read.\n")
}

func testRunWarnsAboutStoredBaseline(t *testing.T, status, branch, want string) {
	t.Helper()
	setupGitHubEnv(t)
	out := captureStdout(t)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":                "basic.info",
		"INPUT_FORMAT":              "lcov",
		"INPUT_WORKING-DIRECTORY":   filepath.Join("..", "..", "testdata", "lcov"),
		"INPUT_MIN-DELTA":           "0",
		"COVERLINT_BASELINE_STATUS": status,
	})
	if branch == "" {
		if err := os.Unsetenv("INPUT_BASELINE-BRANCH"); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Setenv("INPUT_BASELINE-BRANCH", branch)
	}

	if err := Run(); err != nil {
		t.Fatalf("Run() should warn, not fail, when the stored baseline is %s: %v", status, err)
	}
	if got := strings.Count(out.String(), want); got != 1 {
		t.Errorf("warning %q appears %d times, want once; stdout:\n%s", want, got, out)
	}
	if strings.Contains(out.String(), genericBaselineWarning) {
		t.Errorf("stdout has the generic no-baseline warning:\n%s", out)
	}
}

func TestRunRejectsOversizedBaselineFile(t *testing.T) {
	setupGitHubEnv(t)
	out := captureStdout(t)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
		"INPUT_MIN-DELTA":         "0",
		"COVERLINT_BASELINE_FILE": writeBaselineFile(t, strings.Repeat("a", maxBaselineSize*2)),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() should warn, not fail, on an oversized stored baseline: %v", err)
	}
	want := fmt.Sprintf("::warning::failed to load baseline: baseline JSON exceeds maximum size of %d bytes\n", maxBaselineSize)
	if got := strings.Count(out.String(), want); got != 1 {
		t.Errorf("warning %q appears %d times, want once; stdout:\n%s", want, got, out)
	}
}

func TestReadBaselineFileStopsOneByteOverTheLimit(t *testing.T) {
	data, err := readBaselineFile(writeBaselineFile(t, strings.Repeat("a", maxBaselineSize*2)))
	if err != nil {
		t.Fatalf("readBaselineFile() error = %v", err)
	}
	if got, want := len(data), maxBaselineSize+1; got != want {
		t.Errorf("readBaselineFile() read %d bytes, want %d", got, want)
	}
}

func TestRunWarnsWhenStoredBaselineFileFailsToLoad(t *testing.T) {
	for _, tc := range []struct {
		name string
		path func(t *testing.T) string
		want string
	}{
		{
			name: "empty",
			path: func(t *testing.T) string { return writeBaselineFile(t, "") },
			want: "::warning::failed to load baseline: baseline JSON is empty\n",
		},
		{
			name: "html body",
			path: func(t *testing.T) string {
				return writeBaselineFile(t, "<!DOCTYPE html><html><body>Not Found</body></html>")
			},
			want: "::warning::failed to load baseline: parsing baseline JSON: ",
		},
		{
			name: "no such file",
			path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "coverage-baseline.json") },
			want: "::warning::failed to load baseline: open ",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			out := captureStdout(t)
			setInputEnv(t, map[string]string{
				"INPUT_PATH":              "basic.info",
				"INPUT_FORMAT":            "lcov",
				"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
				"INPUT_MIN-DELTA":         "0",
				"COVERLINT_BASELINE_FILE": tc.path(t),
			})

			if err := Run(); err != nil {
				t.Fatalf("Run() should warn, not fail, when the stored baseline does not load: %v", err)
			}
			if got := strings.Count(out.String(), "::warning::"); got != 1 {
				t.Errorf("stdout has %d warnings, want one; stdout:\n%s", got, out)
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Errorf("stdout does not contain %q; stdout:\n%s", tc.want, out)
			}
			output, err := os.ReadFile(outputFile)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains("\n"+string(output), "\npassed=true\n") {
				t.Errorf("outputs do not contain passed=true:\n%s", output)
			}
		})
	}
}

func TestRunDeltaFailureMarksResultFailed(t *testing.T) {
	outputFile, summaryFile := setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_BASELINE":          `{"score":99,"timestamp":"2026-01-01T00:00:00Z"}`,
	})
	t.Setenv("INPUT_MIN-DELTA", "0")

	if err := Run(); err == nil {
		t.Fatal("expected error when min-delta fails")
	}

	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if results := outputValue(t, string(output), "results"); !strings.Contains(results, `"passed":false`) {
		t.Errorf("results output should contain \"passed\":false, got %s", results)
	}

	summary, err := os.ReadFile(summaryFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(summary), "**Fail**") {
		t.Errorf("summary should contain **Fail**, got:\n%s", summary)
	}
}

func TestRunWithSARIF(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_SARIF":             "true",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with SARIF returned error: %v", err)
	}

	data, _ := os.ReadFile(outputFile)
	content := string(data)

	if !strings.Contains(content, "sarif<<COVERLINT_SARIF_") {
		t.Error("output should contain SARIF data")
	}
	if !strings.Contains(content, "coverage/uncovered-line") {
		t.Error("SARIF should contain uncovered-line rule")
	}
}

func TestRunWithSARIFGocover(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)

	dir := t.TempDir()
	src := filepath.Join("..", "..", "testdata", "gocover", "basic.out")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), data, 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_SARIF":             "true",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with SARIF gocover returned error: %v", err)
	}

	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}

	var doc SARIFDocument
	if err := json.Unmarshal([]byte(outputValue(t, string(output), "sarif")), &doc); err != nil {
		t.Fatalf("unmarshal sarif output: %v", err)
	}
	if len(doc.Runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(doc.Runs))
	}
	results := doc.Runs[0].Results
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	for i, want := range []int{14, 24} {
		region := results[i].Locations[0].PhysicalLocation.Region
		if region == nil || region.StartLine != want {
			t.Errorf("result %d region = %+v, want start line %d", i, region, want)
		}
	}
}

func TestRunWithSARIFMergedFormats(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)

	dir := t.TempDir()
	for src, dst := range map[string]string{
		filepath.Join("..", "..", "testdata", "gocover", "basic.out"): "cover.out",
		filepath.Join("..", "..", "testdata", "lcov", "basic.info"):   "lcov.info",
	} {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, dst), data, 0644); err != nil {
			t.Fatal(err)
		}
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out, lcov.info",
		"INPUT_FORMAT":            "gocover, lcov",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_SARIF":             "true",
		"COVERLINT_TOOL_VERSION":  "v1.6.0",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with SARIF and two formats returned error: %v", err)
	}

	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	var doc SARIFDocument
	if err := json.Unmarshal([]byte(outputValue(t, string(output), "sarif")), &doc); err != nil {
		t.Fatalf("unmarshal sarif output: %v", err)
	}
	if len(doc.Runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(doc.Runs))
	}
	rules := map[string]int{}
	for _, r := range doc.Runs[0].Results {
		rules[r.RuleID]++
	}
	if rules["coverage/uncovered-line"] == 0 || rules["coverage/uncovered-block"] == 0 {
		t.Errorf("results by rule = %v, want coverage/uncovered-line and coverage/uncovered-block", rules)
	}
	if got := doc.Runs[0].Tool.Driver.Version; got != "v1.6.0" {
		t.Errorf("driver version = %q, want %q", got, "v1.6.0")
	}
}

func TestRunPassedWithAllMetrics(t *testing.T) {
	setupGitHubEnv(t)

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
		"INPUT_MIN-LINE":          "50",
		"INPUT_MIN-BRANCH":        "30",
		"INPUT_MIN-FUNCTION":      "50",
		"INPUT_MIN-COVERAGE":      "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}
}

func TestRunAutoDiscoverNoReports(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()

	setInputEnv(t, map[string]string{
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when no reports found")
	}
}

func TestRunExplicitFormatNoDiscover(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()

	setInputEnv(t, map[string]string{
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when explicit format but no files discovered")
	}
}

func TestRunExplicitPathsParseError(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	// Create a file that no parser can handle
	if err := os.WriteFile(filepath.Join(dir, "bad.txt"), []byte("not a coverage file"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "bad.txt",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when explicit path can't be parsed")
	}
}

func TestRunAutoFormatNoParseableReports(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	// Create a file at a default path but with invalid content
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("not valid"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when auto-discovered files can't be parsed")
	}
}

func TestRunAutoFormatDiscoverError(t *testing.T) {
	setupGitHubEnv(t)

	// Empty dir with no coverage files — auto-discover should fail
	dir := t.TempDir()

	setInputEnv(t, map[string]string{
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when auto-discovery finds nothing")
	}
}

func TestRunAutoFormatParseError(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	// Create coverage.xml (matches cobertura AND clover), but with unparseable content
	if err := os.WriteFile(filepath.Join(dir, "coverage.xml"), []byte("<garbage/>"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when auto-discovered files fail to parse")
	}
}

func TestRunExplicitFormatDiscoverAndParseError(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	// Create gocover file with bad content
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("bad content"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when discovered file fails to parse")
	}
}

func TestRunExplicitPathParseWithFormatsError(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("not valid"), 0644); err != nil {
		t.Fatal(err)
	}

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when explicit path fails to parse with given format")
	}
}

func TestRunExplicitPathResolveFail(t *testing.T) {
	setupGitHubEnv(t)

	dir := t.TempDir()

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "nonexistent.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error when explicit path doesn't exist")
	}
}

func TestRunWithBrokenGitHubEnv(t *testing.T) {
	// Set invalid paths for GITHUB_OUTPUT and GITHUB_STEP_SUMMARY
	// to trigger the warning paths in Run
	t.Setenv("GITHUB_OUTPUT", "/nonexistent/path/output")
	t.Setenv("GITHUB_STEP_SUMMARY", "/nonexistent/path/summary")

	fixtureDir := filepath.Join("..", "..", "testdata", "lcov")

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": fixtureDir,
	})

	// Run should still succeed (broken GitHub env just emits warnings)
	if err := Run(); err != nil {
		t.Fatalf("Run() should not error when GitHub env is broken: %v", err)
	}
}

func TestRunConfigError(t *testing.T) {
	setupGitHubEnv(t)

	setInputEnv(t, map[string]string{
		"INPUT_FORMAT": "invalid_format",
	})

	err := Run()
	if err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestRunExplicitPathsAutoDetectFormat(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)

	dir := t.TempDir()
	gocoverData, err := os.ReadFile(filepath.Join("..", "..", "testdata", "gocover", "basic.out"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cover.out"), gocoverData, 0644); err != nil {
		t.Fatal(err)
	}

	// Explicit path, no format — should auto-detect
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "cover.out",
		"INPUT_WORKING-DIRECTORY": dir,
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() with explicit path and auto-detect format returned error: %v", err)
	}

	output, _ := os.ReadFile(outputFile)
	if len(output) == 0 {
		t.Error("expected outputs")
	}
}

func TestDiscoverAndParse(t *testing.T) {
	t.Run("discovers and parses gocover", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join("..", "..", "testdata", "gocover", "basic.out")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "cover.out"), data, 0644); err != nil {
			t.Fatal(err)
		}

		results, err := discoverAndParse("gocover", dir, NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 result, got %d", len(results))
		}
		if results[0].Line == nil {
			t.Error("expected line metric")
		}
	})

	t.Run("errors for unknown format", func(t *testing.T) {
		_, err := discoverAndParse("nonexistent", ".", NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err == nil {
			t.Fatal("expected error for unknown format")
		}
	})

	t.Run("errors when no files discovered", func(t *testing.T) {
		dir := t.TempDir()
		_, err := discoverAndParse("gocover", dir, NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err == nil {
			t.Fatal("expected error when no files discovered")
		}
	})

	t.Run("errors when discovered file fails to parse", func(t *testing.T) {
		dir := t.TempDir()
		// Create a file at the default path but with invalid content
		if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte("garbage content"), 0644); err != nil {
			t.Fatal(err)
		}

		_, err := discoverAndParse("gocover", dir, NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err == nil {
			t.Fatal("expected error when file fails to parse")
		}
	})

	t.Run("errors when discovered file is unreadable", func(t *testing.T) {
		dir := t.TempDir()
		f := filepath.Join(dir, "cover.out")
		if err := os.WriteFile(f, []byte("mode: set\nfoo.go:1.1,2.1 1 1\n"), 0000); err != nil {
			t.Fatal(err)
		}

		_, err := discoverAndParse("gocover", dir, NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err == nil {
			t.Fatal("expected error when discovered file is unreadable")
		}
	})

	t.Run("discovers and parses lcov", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join("..", "..", "testdata", "lcov", "basic.info")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "lcov.info"), data, 0644); err != nil {
			t.Fatal(err)
		}

		results, err := discoverAndParse("lcov", dir, NewAnnotator(AnnotationConfig{Mode: "none"}, io.Discard))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != 1 {
			t.Fatalf("expected 1 result, got %d", len(results))
		}
	})
}

func TestRunWritesWorkflowCommandsToStdoutWriter(t *testing.T) {
	setupGitHubEnv(t)

	var buf bytes.Buffer
	previous := stdout
	stdout = &buf
	t.Cleanup(func() { stdout = previous })

	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "lcov"),
		"INPUT_MIN-LINE":          "50",
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if !strings.Contains(buf.String(), "::notice::coverage: ") {
		t.Errorf("Run() wrote %q to the stdout writer, want a coverage notice", buf.String())
	}
}

func writeTestFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func sarifOutput(t *testing.T, outputFile string) SARIFDocument {
	t.Helper()
	output, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	var doc SARIFDocument
	if err := json.Unmarshal([]byte(outputValue(t, string(output), "sarif")), &doc); err != nil {
		t.Fatalf("unmarshal sarif output: %v", err)
	}
	return doc
}

func sarifOutputURIs(t *testing.T, outputFile string) []string {
	t.Helper()
	return sarifURIs(sarifOutput(t, outputFile))
}

const (
	sarifTreeWarning = "::warning::SARIF uses the paths in the coverage report, because the repository's file list could not be read\n"
	sarifLeftOut     = "SARIF left out"
)

func TestRunSARIFNamesRepositoryPaths(t *testing.T) {
	for _, tc := range []struct {
		name    string
		profile string
		notice  string
	}{
		{
			name:    "one file left out",
			profile: "mode: set\ngithub.com/acme/app/internal/x/x.go:3.10,5.2 1 0\ngithub.com/acme/app/gen/y.go:3.10,5.2 1 0\n",
			notice:  "::notice::SARIF left out 1 file that matches no single file in the repository\n",
		},
		{
			name:    "two files left out",
			profile: "mode: set\ngithub.com/acme/app/internal/x/x.go:3.10,5.2 1 0\ngithub.com/acme/app/gen/y.go:3.10,5.2 1 0\ngithub.com/acme/app/gen/z.go:3.10,5.2 1 0\n",
			notice:  "::notice::SARIF left out 2 files that match no single file in the repository\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			out := captureStdout(t)
			dir := t.TempDir()
			writeTestFiles(t, dir, map[string]string{
				"go.mod":    "module github.com/acme/app\n",
				"cover.out": tc.profile,
				"tree":      "go.mod\x00internal/x/x.go\x00",
			})
			t.Chdir(dir)
			setInputEnv(t, map[string]string{
				"INPUT_PATH":     "cover.out",
				"INPUT_FORMAT":   "gocover",
				"INPUT_SARIF":    "true",
				"COVERLINT_TREE": filepath.Join(dir, "tree"),
			})

			if err := Run(); err != nil {
				t.Fatalf("Run() returned error: %v", err)
			}

			if got, want := fmt.Sprint(sarifOutputURIs(t, outputFile)), "[internal/x/x.go]"; got != want {
				t.Errorf("uris = %s, want %s", got, want)
			}
			if got := strings.Count(out.String(), tc.notice); got != 1 {
				t.Errorf("notice %q appears %d times, want once; stdout:\n%s", tc.notice, got, out)
			}
			if strings.Contains(out.String(), sarifTreeWarning) {
				t.Errorf("stdout has the file list warning:\n%s", out)
			}
		})
	}
}

func TestRunSARIFDoesNotCountAFullyCoveredFileItLeavesOut(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	out := captureStdout(t)
	dir := t.TempDir()
	writeTestFiles(t, dir, map[string]string{
		"lcov.info": "SF:src/a.ts\nDA:1,0\nend_of_record\nSF:gen/b.ts\nDA:1,0\nend_of_record\nSF:gen/c.ts\nDA:1,1\nDA:2,1\nend_of_record\n",
		"tree":      "src/a.ts\x00",
	})
	t.Chdir(dir)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":     "lcov.info",
		"INPUT_FORMAT":   "lcov",
		"INPUT_SARIF":    "true",
		"COVERLINT_TREE": filepath.Join(dir, "tree"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if got, want := fmt.Sprint(sarifOutputURIs(t, outputFile)), "[src/a.ts]"; got != want {
		t.Errorf("uris = %s, want %s", got, want)
	}
	notice := "::notice::SARIF left out 1 file that matches no single file in the repository\n"
	if got := strings.Count(out.String(), notice); got != 1 {
		t.Errorf("notice %q appears %d times, want once; stdout:\n%s", notice, got, out)
	}
}

func TestRunSARIFMapsEachGoModuleToItsDirectory(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	dir := t.TempDir()
	writeTestFiles(t, dir, map[string]string{
		"go.mod":       "module github.com/acme/app\n",
		"tools/go.mod": "module github.com/acme/tools\n",
		"cover.out":    "mode: set\ngithub.com/acme/app/x.go:3.10,5.2 1 0\ngithub.com/acme/tools/lint/y.go:3.10,5.2 1 0\n",
		"tree":         "go.mod\x00tools/go.mod\x00tools/lint/y.go\x00x.go\x00",
	})
	t.Chdir(dir)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":     "cover.out",
		"INPUT_FORMAT":   "gocover",
		"INPUT_SARIF":    "true",
		"COVERLINT_TREE": filepath.Join(dir, "tree"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if got, want := fmt.Sprint(sarifOutputURIs(t, outputFile)), "[tools/lint/y.go x.go]"; got != want {
		t.Errorf("uris = %s, want %s", got, want)
	}
}

func TestRunSARIFMapsPathsUnderTheWorkingDirectory(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	out := captureStdout(t)
	dir := t.TempDir()
	writeTestFiles(t, dir, map[string]string{
		"svc/lcov.info": "SF:src/a.ts\nDA:1,0\nDA:2,1\nend_of_record\n",
		"tree":          "svc/src/a.ts\x00",
	})
	t.Chdir(dir)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "lcov.info",
		"INPUT_FORMAT":            "lcov",
		"INPUT_WORKING-DIRECTORY": "svc",
		"INPUT_SARIF":             "true",
		"COVERLINT_TREE":          filepath.Join(dir, "tree"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if got, want := fmt.Sprint(sarifOutputURIs(t, outputFile)), "[svc/src/a.ts]"; got != want {
		t.Errorf("uris = %s, want %s", got, want)
	}
	if strings.Contains(out.String(), sarifLeftOut) || strings.Contains(out.String(), sarifTreeWarning) {
		t.Errorf("stdout has a SARIF path annotation:\n%s", out)
	}
}

func TestRunSARIFKeepsFilesThatMergedReportsNameTwoWays(t *testing.T) {
	outputFile, _ := setupGitHubEnv(t)
	out := captureStdout(t)
	dir := t.TempDir()
	writeTestFiles(t, dir, map[string]string{
		"a.info": "SF:src/a.ts\nDA:1,0\nDA:2,1\nend_of_record\n",
		"b.info": "SF:" + filepath.Join(dir, "src", "a.ts") + "\nDA:1,0\nDA:2,1\nend_of_record\nSF:./src/b.ts\nDA:1,0\nend_of_record\n",
		"c.info": "SF:src/b.ts\nDA:1,0\nDA:2,0\nend_of_record\n",
		"tree":   "src/a.ts\x00src/b.ts\x00",
	})
	t.Chdir(dir)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":     "a.info,b.info,c.info",
		"INPUT_FORMAT":   "lcov",
		"INPUT_SARIF":    "true",
		"COVERLINT_TREE": filepath.Join(dir, "tree"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	want := []string{
		"coverage/uncovered-line src/a.ts:1",
		"coverage/uncovered-line src/b.ts:1",
		"coverage/uncovered-line src/b.ts:2",
	}
	if got := sarifPlaces(sarifOutput(t, outputFile)); !slices.Equal(got, want) {
		t.Errorf("results = %q, want %q", got, want)
	}
	if strings.Contains(out.String(), sarifLeftOut) || strings.Contains(out.String(), sarifTreeWarning) {
		t.Errorf("stdout has a SARIF path annotation:\n%s", out)
	}
}

func TestRunSARIFWithoutTheFileList(t *testing.T) {
	for _, tc := range []struct {
		name string
		tree func(t *testing.T) string
	}{
		{name: "unset", tree: func(*testing.T) string { return "" }},
		{name: "unreadable", tree: func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outputFile, _ := setupGitHubEnv(t)
			out := captureStdout(t)
			dir := t.TempDir()
			profile, err := os.ReadFile(filepath.Join("..", "..", "testdata", "gocover", "basic.out"))
			if err != nil {
				t.Fatal(err)
			}
			writeTestFiles(t, dir, map[string]string{"cover.out": string(profile)})
			setInputEnv(t, map[string]string{
				"INPUT_PATH":              "cover.out",
				"INPUT_FORMAT":            "gocover",
				"INPUT_WORKING-DIRECTORY": dir,
				"INPUT_SARIF":             "true",
				"COVERLINT_TREE":          tc.tree(t),
			})

			if err := Run(); err != nil {
				t.Fatalf("Run() returned error: %v", err)
			}

			if got, want := fmt.Sprint(sarifOutputURIs(t, outputFile)), "[github.com/example/pkg/main.go github.com/example/pkg/main.go]"; got != want {
				t.Errorf("uris = %s, want %s", got, want)
			}
			if got := strings.Count(out.String(), sarifTreeWarning); got != 1 {
				t.Errorf("file list warning appears %d times, want once; stdout:\n%s", got, out)
			}
			if strings.Contains(out.String(), sarifLeftOut) {
				t.Errorf("stdout has the left out notice:\n%s", out)
			}
		})
	}
}

func TestRunWithoutSARIFIgnoresTheFileList(t *testing.T) {
	setupGitHubEnv(t)
	out := captureStdout(t)
	setInputEnv(t, map[string]string{
		"INPUT_PATH":              "basic.out",
		"INPUT_FORMAT":            "gocover",
		"INPUT_WORKING-DIRECTORY": filepath.Join("..", "..", "testdata", "gocover"),
		"COVERLINT_TREE":          filepath.Join(t.TempDir(), "missing"),
	})

	if err := Run(); err != nil {
		t.Fatalf("Run() returned error: %v", err)
	}

	if strings.Contains(out.String(), "SARIF") {
		t.Errorf("stdout mentions SARIF with sarif off:\n%s", out)
	}
}

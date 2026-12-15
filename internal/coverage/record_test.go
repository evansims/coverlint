package coverage

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
)

var recordIDPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)

func runRecord(t *testing.T, env map[string]string) (patchRun, string) {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{
		"COVERLINT_DIFF":       "",
		"INPUT_RECORD":         "true",
		"COVERLINT_RECORD_DIR": dir,
	}
	maps.Copy(all, env)
	return runWithPatch(t, all), dir
}

func readRecord(t *testing.T, path string) *record.Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	rec, err := record.Decode(f)
	if err != nil {
		t.Fatalf("record.Decode() error = %v", err)
	}
	return rec
}

func TestRunRecordWritten(t *testing.T) {
	r, dir := runRecord(t, map[string]string{"INPUT_MIN-COVERAGE": "50", "COVERLINT_TOOL_VERSION": "v1.5.0"})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	path := filepath.Join(dir, record.FileName)
	if got := outputValue(t, r.output, "record"); got != path {
		t.Errorf("record output = %q, want %q", got, path)
	}
	if id := outputValue(t, r.output, "record-id"); !recordIDPattern.MatchString(id) {
		t.Errorf("record-id output = %q, want 12 lowercase hex characters", id)
	}
	want := &record.Record{
		Schema:     record.Schema,
		Tool:       "v1.5.0",
		Passed:     true,
		Score:      72.5,
		Line:       &record.Metric{Hit: 3, Total: 4},
		Branch:     &record.Metric{Hit: 1, Total: 2},
		Function:   &record.Metric{Hit: 1, Total: 1},
		Thresholds: record.Thresholds{MinCoverage: floatPtr(50)},
		Violations: []string{},
		Files:      []record.File{{Path: "/src/main.ts", Line: &record.Metric{Hit: 3, Total: 4}}},
	}
	if got := readRecord(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("record = %+v, want %+v", got, want)
	}
}

func TestRunRecordDefaultDir(t *testing.T) {
	for name, useRunnerTemp := range map[string]bool{"runner temp": true, "system temp": false} {
		t.Run(name, func(t *testing.T) {
			runnerTemp, systemTemp := t.TempDir(), t.TempDir()
			for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
				t.Setenv(name, systemTemp)
			}
			want := systemTemp
			t.Setenv("RUNNER_TEMP", "")
			if useRunnerTemp {
				t.Setenv("RUNNER_TEMP", runnerTemp)
				want = runnerTemp
			}
			r, _ := runRecord(t, map[string]string{"COVERLINT_RECORD_DIR": ""})

			if r.err != nil {
				t.Fatalf("Run() error = %v", r.err)
			}
			path := outputValue(t, r.output, "record")
			if filepath.Base(path) != record.FileName || !strings.HasPrefix(filepath.Base(filepath.Dir(path)), "coverlint-record-") {
				t.Errorf("record output = %q, want %s in a new coverlint-record- directory", path, record.FileName)
			}
			if filepath.Dir(filepath.Dir(path)) != want {
				t.Errorf("record output = %q, want it in a new directory under %q", path, want)
			}
			readRecord(t, path)
		})
	}
}

func TestRunRecordThresholds(t *testing.T) {
	r, dir := runRecord(t, map[string]string{
		"COVERLINT_DIFF":     diffFixture("main-ts.diff"),
		"INPUT_MIN-COVERAGE": "11",
		"INPUT_MIN-LINE":     "22",
		"INPUT_MIN-BRANCH":   "33",
		"INPUT_MIN-FUNCTION": "44",
		"INPUT_MIN-PATCH":    "55",
		"INPUT_MIN-DELTA":    "-6",
	})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	want := record.Thresholds{
		MinCoverage: floatPtr(11),
		MinLine:     floatPtr(22),
		MinBranch:   floatPtr(33),
		MinFunction: floatPtr(44),
		MinPatch:    floatPtr(55),
		MinDelta:    floatPtr(-6),
	}
	if got := readRecord(t, filepath.Join(dir, record.FileName)).Thresholds; !reflect.DeepEqual(got, want) {
		t.Errorf("record thresholds = %s, want %s", formatThresholds(got), formatThresholds(want))
	}
}

func formatThresholds(th record.Thresholds) string {
	values := []*float64{th.MinCoverage, th.MinLine, th.MinBranch, th.MinFunction, th.MinPatch, th.MinDelta}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = "nil"
		if v != nil {
			parts[i] = strconv.FormatFloat(*v, 'g', -1, 64)
		}
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func TestBuildRecordMergesDuplicatePaths(t *testing.T) {
	combined := &CoverageResult{
		Line: &Metric{Hit: 5, Total: 10},
		Files: []FileCoverage{
			{Path: "b.go", Line: &Metric{Hit: 1, Total: 2}},
			{Path: "a.go", Line: &Metric{Hit: 3, Total: 4}},
			{Path: "b.go", Line: &Metric{Hit: 1, Total: 3}},
			{Path: "c.go"},
			{Path: "c.go", Line: &Metric{Hit: 0, Total: 1}},
			{Path: "d.go"},
			{Path: "e.go", Line: &Metric{Hit: 2, Total: 3}},
			{Path: "e.go"},
		},
	}

	rec := buildRecord(&Input{ToolVersion: "dev"}, CheckResult{Passed: true}, combined, nil)

	if err := rec.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	want := []record.File{
		{Path: "a.go", Line: &record.Metric{Hit: 3, Total: 4}},
		{Path: "b.go", Line: &record.Metric{Hit: 2, Total: 5}},
		{Path: "c.go", Line: &record.Metric{Hit: 0, Total: 1}},
		{Path: "d.go"},
		{Path: "e.go", Line: &record.Metric{Hit: 2, Total: 3}},
	}
	if !reflect.DeepEqual(rec.Files, want) {
		t.Errorf("record files = %+v, want %+v", rec.Files, want)
	}
}

func TestRunRecordOnFailure(t *testing.T) {
	r, dir := runRecord(t, map[string]string{"INPUT_MIN-LINE": "100"})

	var thresholdErr *ThresholdError
	if !errors.As(r.err, &thresholdErr) {
		t.Fatalf("Run() error = %v, want a *ThresholdError", r.err)
	}
	rec := readRecord(t, filepath.Join(dir, record.FileName))
	if rec.Passed {
		t.Error("record passed = true, want false")
	}
	if want := []string{"coverage: line coverage 75.0% < 100.0% required"}; !reflect.DeepEqual(rec.Violations, want) {
		t.Errorf("record violations = %q, want %q", rec.Violations, want)
	}
	if rec.Thresholds.MinLine == nil || *rec.Thresholds.MinLine != 100 {
		t.Errorf("record min_line = %v, want 100", rec.Thresholds.MinLine)
	}
	if rec.Tool != "dev" {
		t.Errorf("record tool = %q, want dev", rec.Tool)
	}
}

func TestRunRecordIncludesPatch(t *testing.T) {
	r, dir := runRecord(t, map[string]string{"COVERLINT_DIFF": diffFixture("main-ts.diff")})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	want := &record.Patch{
		Covered: 3,
		Total:   4,
		Files: []record.PatchFile{{
			Path:       "src/main.ts",
			ReportPath: "/src/main.ts",
			Covered:    3,
			Total:      4,
			Uncovered:  [][2]int{{3, 3}},
		}},
	}
	if got := readRecord(t, filepath.Join(dir, record.FileName)).Patch; !reflect.DeepEqual(got, want) {
		t.Errorf("record patch = %+v, want %+v", got, want)
	}
}

func TestRunRecordOff(t *testing.T) {
	r, dir := runRecord(t, map[string]string{"INPUT_RECORD": "false", "INPUT_MIN-COVERAGE": "50"})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("record directory has %d entries, want none", len(entries))
	}
	if strings.Contains(r.output, "record<<") || strings.Contains(r.output, "record-id<<") {
		t.Errorf("output = %q, want no record outputs", r.output)
	}
}

func TestRunRecordUnwritableDir(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0644); err != nil {
		t.Fatal(err)
	}
	for name, threshold := range map[string]map[string]string{
		"passing": {"INPUT_MIN-COVERAGE": "50"},
		"failing": {"INPUT_MIN-LINE": "100"},
	} {
		t.Run(name, func(t *testing.T) {
			with, _ := runRecord(t, mergeEnv(threshold, map[string]string{"COVERLINT_RECORD_DIR": notADir}))
			without, _ := runRecord(t, mergeEnv(threshold, map[string]string{"INPUT_RECORD": "false"}))

			assertRecordSkipped(t, with, without, "::warning::coverage record skipped: the record file could not be written")
		})
	}
}

func TestRunRecordEncodeRefused(t *testing.T) {
	for name, path := range map[string]string{
		"over-long path":     "/src/" + strings.Repeat("a", record.MaxPathBytes) + ".ts",
		"invalid UTF-8 path": "/src/\xff\xfe.ts",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			report := "TN:\nSF:" + path + "\nDA:1,1\nDA:2,0\nLF:2\nLH:1\nend_of_record\n"
			if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(report), 0644); err != nil {
				t.Fatal(err)
			}
			env := map[string]string{"INPUT_PATH": "lcov.info", "INPUT_WORKING-DIRECTORY": dir, "INPUT_MIN-LINE": "100"}
			with, recordDir := runRecord(t, env)
			without, _ := runRecord(t, mergeEnv(env, map[string]string{"INPUT_RECORD": "false"}))

			assertRecordSkipped(t, with, without, "::warning::coverage record skipped: the report has values a record cannot hold")
			if strings.Contains(with.stdout, path[len("/src/"):]) {
				t.Errorf("stdout = %q, want it not to echo the report path", with.stdout)
			}
			if entries, err := os.ReadDir(recordDir); err != nil || len(entries) != 0 {
				t.Errorf("record directory entries = %d (%v), want none", len(entries), err)
			}
		})
	}
}

func TestRunRecordFractionalWeightsFullCoverage(t *testing.T) {
	dir := t.TempDir()
	report := "SF:/src/a.ts\nDA:1,1\nLF:1\nLH:1\nBRDA:1,0,0,1\nBRF:1\nBRH:1\nFN:1,a\nFNDA:1,a\nFNF:1\nFNH:1\nend_of_record\n"
	if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(report), 0644); err != nil {
		t.Fatal(err)
	}
	r, recordDir := runRecord(t, map[string]string{
		"INPUT_PATH":              "lcov.info",
		"INPUT_WORKING-DIRECTORY": dir,
		"INPUT_WEIGHT-LINE":       "0.7",
		"INPUT_WEIGHT-BRANCH":     "0.2",
		"INPUT_WEIGHT-FUNCTION":   "0.1",
	})

	if r.err != nil {
		t.Fatalf("Run() error = %v", r.err)
	}
	if strings.Contains(r.stdout, "coverage record skipped") {
		t.Errorf("stdout = %q, want no record warning", r.stdout)
	}
	if got := readRecord(t, filepath.Join(recordDir, record.FileName)).Score; got != 100 {
		t.Errorf("record score = %v, want 100", got)
	}
}

func TestRunRecordTooLarge(t *testing.T) {
	dir := t.TempDir()
	name := strings.Repeat("a", 990)
	var report strings.Builder
	for i := range 4300 {
		fmt.Fprintf(&report, "SF:/src/%05d%s.ts\nDA:1,1\nLF:1\nLH:1\nend_of_record\n", i, name)
	}
	if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(report.String()), 0644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"INPUT_PATH": "lcov.info", "INPUT_WORKING-DIRECTORY": dir, "INPUT_SUGGESTIONS": "false"}
	with, recordDir := runRecord(t, env)
	without, _ := runRecord(t, mergeEnv(env, map[string]string{"INPUT_RECORD": "false"}))

	assertRecordSkipped(t, with, without, "::warning::coverage record skipped: the record would be larger than 4 MiB")
	if strings.Contains(with.stdout, name) {
		t.Errorf("stdout echoes a report path")
	}
	if entries, err := os.ReadDir(recordDir); err != nil || len(entries) != 0 {
		t.Errorf("record directory entries = %d (%v), want none", len(entries), err)
	}
}

func mergeEnv(base, extra map[string]string) map[string]string {
	env := maps.Clone(base)
	maps.Copy(env, extra)
	return env
}

func assertRecordSkipped(t *testing.T, with, without patchRun, warning string) {
	t.Helper()
	if (with.err == nil) != (without.err == nil) || reflect.TypeOf(with.err) != reflect.TypeOf(without.err) {
		t.Errorf("Run() error = %v, want %v as without record", with.err, without.err)
	}
	if !slices.Contains(strings.Split(with.stdout, "\n"), warning) {
		t.Errorf("stdout = %q, want the line %q", with.stdout, warning)
	}
	if strings.Count(with.stdout, "::warning::") != strings.Count(without.stdout, "::warning::")+1 {
		t.Errorf("stdout = %q, want exactly one warning more than %q", with.stdout, without.stdout)
	}
	if strings.Contains(with.output, "record<<") || strings.Contains(with.output, "record-id<<") {
		t.Errorf("output = %q, want no record outputs", with.output)
	}
}

func readLines(t *testing.T, path string) *lines.Data {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	data, err := lines.Decode(f)
	if err != nil {
		t.Fatalf("lines.Decode() error = %v", err)
	}
	return data
}

func TestRunRecordsLines(t *testing.T) {
	env := map[string]string{"INPUT_MIN-COVERAGE": "50", "COVERLINT_TOOL_VERSION": "v1.5.0"}

	t.Run("written beside the record", func(t *testing.T) {
		with, withDir := runRecord(t, env)
		if with.err != nil {
			t.Fatalf("Run() error = %v", with.err)
		}
		path := filepath.Join(withDir, lines.FileName)
		if got := outputValue(t, with.output, "lines"); got != path {
			t.Errorf("lines output = %q, want %q", got, path)
		}
		want := &lines.Data{Schema: lines.Schema, Files: []lines.File{{
			Path:   "/src/main.ts",
			Kind:   lines.KindLines,
			Counts: true,
			Lines:  [][3]int64{{1, 2, 5}, {3, 3, 0}, {10, 10, 3}},
		}}}
		if got := readLines(t, path); !reflect.DeepEqual(got, want) {
			t.Errorf("line data = %+v, want %+v", got, want)
		}
		assertLinesJoinRecord(t, withDir)

		previous := buildLineData
		buildLineData = func(*Input, *CoverageResult) *lines.Data { return nil }
		t.Cleanup(func() { buildLineData = previous })
		without, withoutDir := runRecord(t, env)
		buildLineData = previous
		if without.err != nil {
			t.Fatalf("Run() without line data error = %v", without.err)
		}
		if strings.Contains(without.output, "lines<<") {
			t.Errorf("output = %q, want no lines output without line data", without.output)
		}
		if entries, err := os.ReadDir(withoutDir); err != nil || len(entries) != 1 {
			t.Errorf("record directory entries without line data = %d (%v), want only the record", len(entries), err)
		}
		withRecord, err := os.ReadFile(filepath.Join(withDir, record.FileName))
		if err != nil {
			t.Fatal(err)
		}
		withoutRecord, err := os.ReadFile(filepath.Join(withoutDir, record.FileName))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(withRecord, withoutRecord) {
			t.Errorf("record with line data = %s, want the bytes written without it: %s", withRecord, withoutRecord)
		}
	})

	t.Run("record off", func(t *testing.T) {
		r, dir := runRecord(t, mergeEnv(env, map[string]string{"INPUT_RECORD": "false"}))
		if r.err != nil {
			t.Fatalf("Run() error = %v", r.err)
		}
		if strings.Contains(r.output, "lines<<") {
			t.Errorf("output = %q, want no lines output", r.output)
		}
		if _, err := os.Stat(filepath.Join(dir, lines.FileName)); !os.IsNotExist(err) {
			t.Errorf("line data file stat error = %v, want it not to exist", err)
		}
	})

	t.Run("a line out of range is left out", func(t *testing.T) {
		dir := t.TempDir()
		report := "TN:\nSF:src/a.ts\nDA:0,1\nDA:1,0\nDA:2,3\nLF:3\nLH:2\nend_of_record\n"
		if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
		r, recordDir := runRecord(t, map[string]string{"INPUT_PATH": "lcov.info", "INPUT_WORKING-DIRECTORY": dir})

		if r.err != nil {
			t.Fatalf("Run() error = %v, want the run to pass", r.err)
		}
		if strings.Contains(r.stdout, "::warning::") {
			t.Errorf("stdout = %q, want no warning", r.stdout)
		}
		want := &lines.Data{Schema: lines.Schema, Files: []lines.File{{
			Path:   "src/a.ts",
			Kind:   lines.KindLines,
			Counts: true,
			Lines:  [][3]int64{{1, 1, 0}, {2, 2, 3}},
		}}}
		if got := readLines(t, outputValue(t, r.output, "lines")); !reflect.DeepEqual(got, want) {
			t.Errorf("line data = %+v, want %+v", got, want)
		}
		assertLinesJoinRecord(t, recordDir)
	})

	t.Run("a negative count is not covered", func(t *testing.T) {
		dir := t.TempDir()
		report := "TN:\nSF:src/a.ts\nDA:1,-1\nDA:2,0\nDA:3,4\nLF:3\nLH:1\nend_of_record\n"
		if err := os.WriteFile(filepath.Join(dir, "lcov.info"), []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}
		r, recordDir := runRecord(t, map[string]string{"INPUT_PATH": "lcov.info", "INPUT_WORKING-DIRECTORY": dir})

		if r.err != nil {
			t.Fatalf("Run() error = %v, want the run to pass", r.err)
		}
		if strings.Contains(r.stdout, "::warning::") {
			t.Errorf("stdout = %q, want no warning", r.stdout)
		}
		want := &lines.Data{Schema: lines.Schema, Files: []lines.File{{
			Path:   "src/a.ts",
			Kind:   lines.KindLines,
			Counts: true,
			Lines:  [][3]int64{{1, 2, 0}, {3, 3, 4}},
		}}}
		if got := readLines(t, outputValue(t, r.output, "lines")); !reflect.DeepEqual(got, want) {
			t.Errorf("line data = %+v, want %+v", got, want)
		}
		assertLinesJoinRecord(t, recordDir)
	})

	t.Run("save failure is a warning", func(t *testing.T) {
		previous := buildLineData
		buildLineData = func(*Input, *CoverageResult) *lines.Data {
			return &lines.Data{Schema: lines.Schema, Files: []lines.File{
				{Path: "/src/main.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{0, 0, 1}}},
			}}
		}
		t.Cleanup(func() { buildLineData = previous })

		r, recordDir := runRecord(t, env)

		if r.err != nil {
			t.Fatalf("Run() error = %v, want the run to pass", r.err)
		}
		warning := "::warning::line coverage skipped: the report has values the line data cannot hold"
		if !slices.Contains(strings.Split(r.stdout, "\n"), warning) {
			t.Errorf("stdout = %q, want the line %q", r.stdout, warning)
		}
		if strings.Contains(r.output, "lines<<") {
			t.Errorf("output = %q, want no lines output", r.output)
		}
		recordPath := filepath.Join(recordDir, record.FileName)
		if got := outputValue(t, r.output, "record"); got != recordPath {
			t.Errorf("record output = %q, want %q", got, recordPath)
		}
		readRecord(t, recordPath)
		if _, err := os.Stat(filepath.Join(recordDir, lines.FileName)); !os.IsNotExist(err) {
			t.Errorf("line data file stat error = %v, want it not to exist", err)
		}
	})

	t.Run("go profile", func(t *testing.T) {
		dir := t.TempDir()
		profile := "mode: count\nexample.com/m/a.go:3.1,5.2 1 4\nexample.com/m/a.go:5.10,7.3 1 0\nexample.com/m/b.go:1.1,2.2 2 1\n"
		if err := os.WriteFile(filepath.Join(dir, "cover.out"), []byte(profile), 0o644); err != nil {
			t.Fatal(err)
		}
		r, recordDir := runRecord(t, map[string]string{"INPUT_PATH": "cover.out", "INPUT_FORMAT": "gocover", "INPUT_WORKING-DIRECTORY": dir})

		if r.err != nil {
			t.Fatalf("Run() error = %v", r.err)
		}
		want := &lines.Data{Schema: lines.Schema, Files: []lines.File{
			{Path: "example.com/m/a.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{3, 5, 4}, {6, 7, 0}}},
			{Path: "example.com/m/b.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 2, 1}}},
		}}
		if got := readLines(t, outputValue(t, r.output, "lines")); !reflect.DeepEqual(got, want) {
			t.Errorf("line data = %+v, want %+v", got, want)
		}
		assertLinesJoinRecord(t, recordDir)
	})
}

func assertLinesJoinRecord(t *testing.T, dir string) {
	t.Helper()
	inRecord := map[string]bool{}
	for _, f := range readRecord(t, filepath.Join(dir, record.FileName)).Files {
		inRecord[f.Path] = true
	}
	for _, f := range readLines(t, filepath.Join(dir, lines.FileName)).Files {
		if !inRecord[f.Path] {
			t.Errorf("line data path %q is not a file in the record from the same run", f.Path)
		}
	}
}

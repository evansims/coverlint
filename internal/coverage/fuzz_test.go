package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func FuzzParseLcov(f *testing.F)      { fuzzParser(f, "lcov", parseLcov) }
func FuzzParseGocover(f *testing.F)   { fuzzParser(f, "gocover", parseGocover) }
func FuzzParseCobertura(f *testing.F) { fuzzParser(f, "cobertura", parseCobertura) }
func FuzzParseClover(f *testing.F)    { fuzzParser(f, "clover", parseClover) }
func FuzzParseJacoco(f *testing.F) {
	fuzzParser(f, "jacoco", parseJacoco, assertJacocoExpansionCapped)
}

func fuzzParser(f *testing.F, fixtures string, parse parserFunc, checks ...func(*testing.T, *CoverageResult)) {
	f.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "testdata", fixtures, "*"))
	if err != nil {
		f.Fatal(err)
	}
	if len(paths) == 0 {
		f.Fatalf("no seed reports in testdata/%s", fixtures)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		result, err := parse(data)
		if err != nil {
			if result != nil {
				t.Fatalf("returned a result alongside error %q", err)
			}
			return
		}
		if result == nil {
			t.Fatal("returned neither a result nor an error")
		}
		assertValidMetrics(t, "report", result.Line, result.Branch, result.Function)
		for _, file := range result.Files {
			assertValidMetrics(t, fmt.Sprintf("file %q", file.Path), file.Line, file.Branch, file.Function)
		}
		for _, check := range checks {
			check(t, result)
		}
	})
}

func assertValidMetrics(t *testing.T, scope string, line, branch, function *Metric) {
	t.Helper()
	metrics := []struct {
		name   string
		metric *Metric
	}{{"line", line}, {"branch", branch}, {"function", function}}
	for _, m := range metrics {
		if m.metric == nil {
			continue
		}
		if m.metric.Hit < 0 || m.metric.Total < 0 || m.metric.Hit > m.metric.Total {
			t.Fatalf("%s %s metric is %d covered of %d total", scope, m.name, m.metric.Hit, m.metric.Total)
		}
	}
}

func assertJacocoExpansionCapped(t *testing.T, result *CoverageResult) {
	t.Helper()
	var entries, aggregates int
	for path, detail := range result.FileDetails {
		if limit := maxJacocoCounterExpansion + 2*len(detail.Lines); len(detail.Branches) > limit {
			t.Fatalf("file %q holds %d branch entries, above the %d its %d lines allow", path, len(detail.Branches), limit, len(detail.Lines))
		}
		if limit := 2*maxJacocoCounterExpansion + 2; len(detail.Functions) > limit {
			t.Fatalf("file %q holds %d function entries, above the limit of %d", path, len(detail.Functions), limit)
		}
		entries += len(detail.Branches) + len(detail.Functions)
		aggregates += 2*len(detail.Lines) + 2
	}
	if limit := maxJacocoReportExpansion + aggregates; entries > limit {
		t.Fatalf("report holds %d expanded entries, above the limit of %d", entries, limit)
	}
}

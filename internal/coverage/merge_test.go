package coverage

import (
	"testing"
)

func TestMergeResults(t *testing.T) {
	t.Run("nil for empty input", func(t *testing.T) {
		result := MergeResults(nil)
		if result != nil {
			t.Errorf("expected nil, got %+v", result)
		}
	})

	t.Run("returns single result unchanged", func(t *testing.T) {
		r := &CoverageResult{
			Line: &Metric{Hit: 5, Total: 10},
		}
		result := MergeResults([]*CoverageResult{r})
		if result != r {
			t.Error("expected same pointer for single result")
		}
	})

	t.Run("merges line-based results with deduplication", func(t *testing.T) {
		r1 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"foo.go": {
					Lines:     map[int]int64{1: 1, 2: 0, 3: 1},
					Branches:  map[string]int64{},
					Functions: map[string]int64{"foo": 1},
				},
			},
		}
		r2 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"foo.go": {
					Lines:     map[int]int64{1: 0, 2: 1, 3: 1},
					Branches:  map[string]int64{},
					Functions: map[string]int64{"foo": 1, "bar": 0},
				},
			},
		}

		result := MergeResults([]*CoverageResult{r1, r2})
		if result.Line == nil {
			t.Fatal("expected Line metric")
		}
		// Lines: 1→max(1,0)=1, 2→max(0,1)=1, 3→max(1,1)=1 → 3 hit / 3 total
		if result.Line.Hit != 3 || result.Line.Total != 3 {
			t.Errorf("line: got {%d/%d}, want {3/3}", result.Line.Hit, result.Line.Total)
		}
		// Functions: foo→max(1,1)=1, bar→0 → 1 hit / 2 total
		if result.Function == nil {
			t.Fatal("expected Function metric")
		}
		if result.Function.Hit != 1 || result.Function.Total != 2 {
			t.Errorf("function: got {%d/%d}, want {1/2}", result.Function.Hit, result.Function.Total)
		}
	})

	t.Run("merges different files from different reports", func(t *testing.T) {
		r1 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"a.go": {
					Lines:     map[int]int64{1: 1, 2: 1},
					Branches:  map[string]int64{},
					Functions: map[string]int64{},
				},
			},
		}
		r2 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"b.go": {
					Lines:     map[int]int64{1: 0, 2: 1, 3: 1},
					Branches:  map[string]int64{},
					Functions: map[string]int64{},
				},
			},
		}

		result := MergeResults([]*CoverageResult{r1, r2})
		// a.go: 2/2, b.go: 2/3 → total 4/5
		if result.Line.Hit != 4 || result.Line.Total != 5 {
			t.Errorf("line: got {%d/%d}, want {4/5}", result.Line.Hit, result.Line.Total)
		}
	})

	t.Run("merges block-based results", func(t *testing.T) {
		r1 := &CoverageResult{
			BlockDetails: map[string]map[string]*BlockEntry{
				"foo.go": {
					"1.1,5.1":  {Stmts: 3, Count: 1},
					"6.1,10.1": {Stmts: 2, Count: 0},
				},
			},
		}
		r2 := &CoverageResult{
			BlockDetails: map[string]map[string]*BlockEntry{
				"foo.go": {
					"1.1,5.1":  {Stmts: 3, Count: 0},
					"6.1,10.1": {Stmts: 2, Count: 1},
				},
			},
		}

		result := MergeResults([]*CoverageResult{r1, r2})
		if result.Line == nil {
			t.Fatal("expected Line metric")
		}
		// Block 1: stmts=3, max(1,0)=1 → covered
		// Block 2: stmts=2, max(0,1)=1 → covered
		// Total: 5 covered / 5 total
		if result.Line.Hit != 5 || result.Line.Total != 5 {
			t.Errorf("line: got {%d/%d}, want {5/5}", result.Line.Hit, result.Line.Total)
		}
	})

	t.Run("merges branch data with max", func(t *testing.T) {
		r1 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"foo.go": {
					Lines:     map[int]int64{1: 1},
					Branches:  map[string]int64{"1:0:0": 1, "1:0:1": 0},
					Functions: map[string]int64{},
				},
			},
		}
		r2 := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"foo.go": {
					Lines:     map[int]int64{1: 1},
					Branches:  map[string]int64{"1:0:0": 0, "1:0:1": 1},
					Functions: map[string]int64{},
				},
			},
		}

		result := MergeResults([]*CoverageResult{r1, r2})
		if result.Branch == nil {
			t.Fatal("expected Branch metric")
		}
		// Branch 1:0:0 → max(1,0)=1, 1:0:1 → max(0,1)=1 → 2/2
		if result.Branch.Hit != 2 || result.Branch.Total != 2 {
			t.Errorf("branch: got {%d/%d}, want {2/2}", result.Branch.Hit, result.Branch.Total)
		}
	})

	t.Run("merges mixed format results (line-based + block-based)", func(t *testing.T) {
		// Simulates monorepo: Go project (block-based) + Node project (line-based)
		// Detail data must be consistent since merge recomputes from details.
		goResult := &CoverageResult{
			BlockDetails: map[string]map[string]*BlockEntry{
				"main.go": {
					"1.1,5.1":  {Stmts: 5, Count: 1}, // 5 covered
					"6.1,10.1": {Stmts: 3, Count: 0}, // 0 covered
				},
			},
		}
		nodeResult := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{
				"index.ts": {
					Lines:     map[int]int64{1: 1, 2: 1, 3: 0, 4: 1},
					Branches:  map[string]int64{"1:0:0": 1, "1:0:1": 0},
					Functions: map[string]int64{"main": 1, "helper": 0},
				},
			},
		}

		result := MergeResults([]*CoverageResult{goResult, nodeResult})

		// Go: 5 covered / 8 total stmts. Node: 3/4 lines hit.
		// Combined: (5+3)=8 hit / (8+4)=12 total
		if result.Line == nil {
			t.Fatal("expected Line metric")
		}
		if result.Line.Hit != 8 || result.Line.Total != 12 {
			t.Errorf("line: got {%d/%d}, want {8/12}", result.Line.Hit, result.Line.Total)
		}

		// Branch: only from node = 1/2
		if result.Branch == nil {
			t.Fatal("expected Branch metric")
		}
		if result.Branch.Hit != 1 || result.Branch.Total != 2 {
			t.Errorf("branch: got {%d/%d}, want {1/2}", result.Branch.Hit, result.Branch.Total)
		}

		// Function: only from node = 1/2
		if result.Function == nil {
			t.Fatal("expected Function metric")
		}
		if result.Function.Hit != 1 || result.Function.Total != 2 {
			t.Errorf("function: got {%d/%d}, want {1/2}", result.Function.Hit, result.Function.Total)
		}

		// Files: should have both
		if len(result.Files) != 2 {
			t.Errorf("expected 2 files, got %d", len(result.Files))
		}
	})
}

func TestMergeKeepsLineFlags(t *testing.T) {
	parse := func(t *testing.T, profile string) *CoverageResult {
		t.Helper()
		result, err := parseGocover([]byte(profile))
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	lcov := func(t *testing.T) *CoverageResult {
		t.Helper()
		result, err := parseLcov([]byte("SF:src/b.ts\nDA:1,1\nend_of_record\n"))
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	t.Run("set mode wins", func(t *testing.T) {
		counted := parse(t, "mode: count\nm/a.go:1.1,2.2 1 3\n")
		set := parse(t, "mode: set\nm/a.go:1.1,2.2 1 1\n")
		for name, results := range map[string][]*CoverageResult{
			"count then set": {counted, set},
			"set then count": {set, counted},
			"mixed formats":  {lcov(t), counted, set},
		} {
			t.Run(name, func(t *testing.T) {
				if got := MergeResults(results); !got.GoSetMode {
					t.Error("GoSetMode = false, want true")
				}
			})
		}
	})

	t.Run("count mode stays", func(t *testing.T) {
		counted := parse(t, "mode: count\nm/a.go:1.1,2.2 1 3\n")
		atomic := parse(t, "mode: atomic\nm/b.go:1.1,2.2 1 3\n")
		for name, results := range map[string][]*CoverageResult{
			"go only":       {counted, atomic},
			"mixed formats": {lcov(t), counted},
		} {
			t.Run(name, func(t *testing.T) {
				if got := MergeResults(results); got.GoSetMode {
					t.Error("GoSetMode = true, want false")
				}
			})
		}
	})

	t.Run("no counts wins", func(t *testing.T) {
		detail := func(noCounts bool) *CoverageResult {
			return &CoverageResult{FileDetails: map[string]*FileLineDetail{
				"A.java": {Lines: map[int]int64{1: 2}, NoCounts: noCounts},
			}}
		}
		for name, results := range map[string][]*CoverageResult{
			"no counts first":  {detail(true), detail(false)},
			"no counts second": {detail(false), detail(true)},
			"mixed formats":    {detail(false), detail(true), parse(t, "mode: count\nm/a.go:1.1,2.2 1 3\n")},
		} {
			t.Run(name, func(t *testing.T) {
				if got := MergeResults(results).FileDetails["A.java"]; !got.NoCounts {
					t.Error("NoCounts = false, want true")
				}
			})
		}
		if got := MergeResults([]*CoverageResult{detail(false), detail(false)}).FileDetails["A.java"]; got.NoCounts {
			t.Error("NoCounts = true for two counted reports, want false")
		}
	})
}

func TestMergeAddsTotalsThatHaveNoDetails(t *testing.T) {
	metric := func(t *testing.T, name string, got *Metric, hit, total int64) {
		t.Helper()
		if got == nil {
			t.Fatalf("%s = nil, want %d of %d", name, hit, total)
		}
		if got.Hit != hit || got.Total != total {
			t.Errorf("%s = %d of %d, want %d of %d", name, got.Hit, got.Total, hit, total)
		}
	}
	lines := func(file string, lines map[int]int64) map[string]*FileLineDetail {
		return map[string]*FileLineDetail{file: {Lines: lines, Branches: map[string]int64{}, Functions: map[string]int64{}}}
	}

	t.Run("line totals only", func(t *testing.T) {
		result := MergeResults([]*CoverageResult{
			{Line: &Metric{Hit: 7, Total: 10}},
			{Line: &Metric{Hit: 1, Total: 10}},
		})
		metric(t, "Line", result.Line, 8, 20)
		if result.Branch != nil {
			t.Errorf("Branch = %+v, want nil", result.Branch)
		}
		if result.Function != nil {
			t.Errorf("Function = %+v, want nil", result.Function)
		}
	})

	t.Run("branch totals beside line details", func(t *testing.T) {
		result := MergeResults([]*CoverageResult{
			{Branch: &Metric{Hit: 35, Total: 50}, FileDetails: lines("a.go", map[int]int64{1: 1, 2: 0})},
			{Branch: &Metric{Hit: 10, Total: 50}, FileDetails: lines("b.go", map[int]int64{1: 1})},
		})
		metric(t, "Branch", result.Branch, 45, 100)
		metric(t, "Line", result.Line, 2, 3)
	})

	t.Run("branch details and branch totals", func(t *testing.T) {
		detailed := &CoverageResult{
			Branch: &Metric{Hit: 1, Total: 2},
			FileDetails: map[string]*FileLineDetail{"a.ts": {
				Lines:     map[int]int64{1: 1},
				Branches:  map[string]int64{"1:0:0": 1, "1:0:1": 0},
				Functions: map[string]int64{},
			}},
		}
		result := MergeResults([]*CoverageResult{detailed, {Branch: &Metric{Hit: 3, Total: 10}}})
		metric(t, "Branch", result.Branch, 4, 12)
	})

	t.Run("a metric with details is not added from its totals", func(t *testing.T) {
		result := MergeResults([]*CoverageResult{
			{Line: &Metric{Hit: 170, Total: 200}, FileDetails: lines("a.go", map[int]int64{5: 3, 6: 3})},
			{Line: &Metric{Hit: 0, Total: 1}, FileDetails: lines("b.go", map[int]int64{1: 0})},
		})
		metric(t, "Line", result.Line, 2, 3)
	})

	t.Run("function totals beside branch details", func(t *testing.T) {
		a := &CoverageResult{
			Function: &Metric{Hit: 3, Total: 10},
			FileDetails: map[string]*FileLineDetail{"a.go": {
				Lines:     map[int]int64{1: 1},
				Branches:  map[string]int64{"1:0:0": 1},
				Functions: map[string]int64{},
			}},
		}
		b := &CoverageResult{
			FileDetails: map[string]*FileLineDetail{"b.go": {
				Lines:     map[int]int64{1: 1},
				Branches:  map[string]int64{},
				Functions: map[string]int64{"f": 1, "g": 0},
			}},
		}
		result := MergeResults([]*CoverageResult{a, b})
		metric(t, "Function", result.Function, 4, 12)
	})

	t.Run("a metric reported as 0 of 0", func(t *testing.T) {
		result := MergeResults([]*CoverageResult{
			{Line: &Metric{Hit: 7, Total: 10}, Branch: &Metric{}},
			{Line: &Metric{Hit: 1, Total: 10}, Branch: &Metric{}},
		})
		metric(t, "Line", result.Line, 8, 20)
		if result.Branch != nil {
			t.Errorf("Branch = %+v, want nil", result.Branch)
		}
	})

	t.Run("totals beside a Go profile", func(t *testing.T) {
		goResult := &CoverageResult{BlockDetails: map[string]map[string]*BlockEntry{
			"main.go": {"1.1,5.1": {Stmts: 5, Count: 1}, "6.1,10.1": {Stmts: 3, Count: 0}},
		}}
		result := MergeResults([]*CoverageResult{{Line: &Metric{Hit: 7, Total: 10}}, goResult})
		metric(t, "Line", result.Line, 12, 18)
	})
}

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `types.go`

# `internal/coverage/types.go`

**100.0%** of statements covered: 19 of 19.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/types.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  // Weights defines relative weights for computing a weighted coverage score.
      4  // When a metric is unavailable, its weight is redistributed proportionally.
      5  type Weights struct {
      6      Line     float64
      7      Branch   float64
      8      Function float64
      9  }
     10
     11  // DefaultWeights returns the default coverage score weights.
     12  func DefaultWeights() Weights {
+    13      return Weights{Line: 50, Branch: 30, Function: 20}
+    14  }
     15
     16  // Threshold defines coverage percentage thresholds.
     17  type Threshold struct {
     18      Line        *float64
     19      Branch      *float64
     20      Function    *float64
     21      MinCoverage *float64 // weighted score minimum
     22      Weights     Weights
     23  }
     24
     25  // CoverageResult holds parsed coverage metrics from a report.
     26  type CoverageResult struct {
     27      Line     *Metric
     28      Branch   *Metric
     29      Function *Metric
     30      Files    []FileCoverage
     31
     32      // Detail fields for merge support — populated by parsers.
     33      // Only one of FileDetails or BlockDetails will be set.
     34      FileDetails  map[string]*FileLineDetail        // file → detail (line-based formats)
     35      BlockDetails map[string]map[string]*BlockEntry // file → block_key → entry (gocover)
     36      GoSetMode    bool
     37  }
     38
     39  // FileCoverage holds per-file coverage metrics for suggestions.
     40  type FileCoverage struct {
     41      Path     string
     42      Line     *Metric
     43      Branch   *Metric
     44      Function *Metric
     45  }
     46
     47  // FileLineDetail holds per-line coverage data for accurate merge operations.
     48  // Used by LCOV, Cobertura, Clover, and JaCoCo parsers.
     49  type FileLineDetail struct {
     50      Lines     map[int]int64    // line number → execution count
     51      Branches  map[string]int64 // branch key → taken count (format-specific key)
     52      Functions map[string]int64 // function name → execution count
     53      NoCounts  bool
     54  }
     55
     56  // BlockEntry holds coverage data for a gocover statement block.
     57  type BlockEntry struct {
     58      Stmts int64
     59      Count int64
     60  }
     61
     62  // Metric holds hit/total counts for a coverage metric.
     63  type Metric struct {
     64      Hit   int64
     65      Total int64
     66  }
     67
     68  // Pct returns the coverage percentage, or 0 if total is 0.
     69  func (m *Metric) Pct() float64 {
+    70      if m.Total == 0 {
+    71          return 0
+    72      }
+    73      return float64(m.Hit) / float64(m.Total) * 100
     74  }
     75
     76  // CoverageScore computes a weighted coverage score from available metrics.
     77  // Weights for unavailable metrics are redistributed proportionally.
     78  // Returns 0 if no metrics are available.
     79  func CoverageScore(line, branch, function *float64, w Weights) float64 {
+    80      type entry struct {
+    81          pct    float64
+    82          weight float64
+    83      }
+    84      var entries []entry
+    85      if line != nil && w.Line > 0 {
+    86          entries = append(entries, entry{*line, w.Line})
+    87      }
+    88      if branch != nil && w.Branch > 0 {
+    89          entries = append(entries, entry{*branch, w.Branch})
+    90      }
+    91      if function != nil && w.Function > 0 {
+    92          entries = append(entries, entry{*function, w.Function})
+    93      }
+    94      if len(entries) == 0 {
+    95          return 0
+    96      }
+    97      var totalWeight, weighted float64
+    98      for _, e := range entries {
+    99          totalWeight += e.weight
+   100          weighted += e.pct * e.weight
+   101      }
+   102      return weighted / totalWeight
    103  }
    104
    105  // Violation records a threshold that was not met.
    106  type Violation struct {
    107      Entry    string
    108      Metric   string
    109      Actual   float64
    110      Required float64
    111      Detail   string
    112  }
    113
    114  // SkippedThreshold records a threshold that was configured but had no
    115  // corresponding metric data from the coverage report.
    116  type SkippedThreshold struct {
    117      Entry  string
    118      Metric string
    119  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

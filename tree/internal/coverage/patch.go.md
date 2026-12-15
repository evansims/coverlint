[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `patch.go`

# `internal/coverage/patch.go`

**100.0%** of statements covered: 85 of 85.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/patch.go) at `b4062a0`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "maps"
      6      "os"
      7      "slices"
      8      "strconv"
      9      "strings"
     10
     11      "github.com/evansims/coverlint/internal/md"
     12      "github.com/evansims/coverlint/internal/patch"
     13  )
     14
     15  const (
     16      maxPatchRows        = 50
     17      maxPatchRanges      = 12
     18      maxPatchAnnotations = 10
     19  )
     20
     21  func computePatch(inp *Input, combined *CoverageResult) (*patch.Result, error) {
+    22      if inp.DiffPath == "" {
+    23          return nil, nil
+    24      }
+    25      f, err := os.Open(inp.DiffPath)
+    26      if err != nil {
+    27          return nil, err
+    28      }
+    29      defer func() { _ = f.Close() }()
+    30      diff, err := patch.ParseDiff(f)
+    31      if err != nil {
+    32          return nil, err
+    33      }
+    34      result := patch.Compute(diff, reportFiles(combined), inp.WorkDir)
+    35      return &result, nil
     36  }
     37
     38  func reportFiles(combined *CoverageResult) []patch.FileCoverage {
+    39      byPath := make(map[string]*patch.FileCoverage)
+    40      entry := func(path string) *patch.FileCoverage {
+    41          if byPath[path] == nil {
+    42              byPath[path] = &patch.FileCoverage{Path: path}
+    43          }
+    44          return byPath[path]
     45      }
+    46      for path, detail := range combined.FileDetails {
+    47          entry(path).Lines = detail.Lines
+    48      }
+    49      for path, blocks := range combined.BlockDetails {
+    50          file := entry(path)
+    51          for key, block := range blocks {
+    52              start, end, err := parseBlockRange(key)
+    53              if err != nil {
+    54                  continue
     55              }
+    56              file.Blocks = append(file.Blocks, patch.Block{Start: start, End: end, Count: block.Count})
     57          }
     58      }
+    59      files := make([]patch.FileCoverage, 0, len(byPath))
+    60      for _, path := range slices.Sorted(maps.Keys(byPath)) {
+    61          files = append(files, *byPath[path])
+    62      }
+    63      return files
     64  }
     65
     66  func patchViolation(result *patch.Result, minPatch *float64) (Violation, bool) {
+    67      if minPatch == nil || result.Total == 0 {
+    68          return Violation{}, false
+    69      }
+    70      actual := float64(result.Covered) * 100 / float64(result.Total)
+    71      if !BelowMinimum(actual, *minPatch) {
+    72          return Violation{}, false
+    73      }
+    74      return Violation{
+    75          Entry:    "coverage",
+    76          Metric:   "patch",
+    77          Actual:   actual,
+    78          Required: *minPatch,
+    79          Detail:   fmt.Sprintf("%d of %d not covered", result.Total-result.Covered, result.Total),
+    80      }, true
     81  }
     82
     83  func emitPatchAnnotations(annotator *Annotator, result *patch.Result) {
+    84      emitted := 0
+    85      for _, file := range result.Files {
+    86          for _, lines := range file.Uncovered {
+    87              if emitted == maxPatchAnnotations {
+    88                  return
+    89              }
+    90              message := fmt.Sprintf("Changed line %d is not covered by tests", lines[0])
+    91              if lines[0] != lines[1] {
+    92                  message = fmt.Sprintf("Changed lines %d-%d are not covered by tests", lines[0], lines[1])
+    93              }
+    94              annotator.EmitFile("warning", file.Path, lines[0], lines[1], message)
+    95              emitted++
     96          }
     97      }
     98  }
     99
    100  func patchSummary(result *patch.Result, minPatch *float64) string {
+   101      var sb strings.Builder
+   102      sb.WriteString("### Changed lines\n\n")
+   103      if result.Total == 0 {
+   104          sb.WriteString("No measurable changed lines.\n\n")
+   105      } else {
+   106          fmt.Fprintf(&sb, "**%.1f%%** of changed lines are covered (%d of %d).", result.Percent, result.Covered, result.Total)
+   107          if minPatch != nil {
+   108              fmt.Fprintf(&sb, " Minimum: %.1f%%.", *minPatch)
+   109          }
+   110          sb.WriteString("\n\n")
    111      }
+   112      writeUncoveredTable(&sb, result.Files)
+   113      if len(result.Ambiguous) > 0 {
+   114          paths := make([]string, len(result.Ambiguous))
+   115          for i, path := range result.Ambiguous {
+   116              paths[i] = md.Code(path)
+   117          }
+   118          fmt.Fprintf(&sb, "Skipped, matched by more than one report entry: %s\n\n", strings.Join(paths, ", "))
    119      }
+   120      return sb.String()
    121  }
    122
    123  func writeUncoveredTable(sb *strings.Builder, files []patch.FileResult) {
+   124      var rows []patch.FileResult
+   125      for _, file := range files {
+   126          if len(file.Uncovered) > 0 {
+   127              rows = append(rows, file)
+   128          }
    129      }
+   130      if len(rows) == 0 {
+   131          return
+   132      }
+   133      sb.WriteString("| File | Covered | Lines not covered |\n")
+   134      sb.WriteString("|------|---------|-------------------|\n")
+   135      for _, file := range rows[:min(len(rows), maxPatchRows)] {
+   136          fmt.Fprintf(sb, "| %s | %d of %d | %s |\n", md.Code(file.Path), file.Covered, file.Total, formatRanges(file.Uncovered))
+   137      }
+   138      sb.WriteString("\n")
+   139      if more := len(rows) - maxPatchRows; more > 0 {
+   140          if more == 1 {
+   141              sb.WriteString("…and 1 more file\n\n")
+   142          } else {
+   143              fmt.Fprintf(sb, "…and %d more files\n\n", more)
+   144          }
    145      }
    146  }
    147
    148  func formatRanges(ranges [][2]int) string {
+   149      shown := ranges[:min(len(ranges), maxPatchRanges)]
+   150      parts := make([]string, 0, len(shown)+1)
+   151      for _, lines := range shown {
+   152          if lines[0] == lines[1] {
+   153              parts = append(parts, strconv.Itoa(lines[0]))
+   154          } else {
+   155              parts = append(parts, fmt.Sprintf("%d-%d", lines[0], lines[1]))
+   156          }
    157      }
+   158      if more := len(ranges) - len(shown); more > 0 {
+   159          parts = append(parts, fmt.Sprintf("+%d more", more))
+   160      }
+   161      return strings.Join(parts, ", ")
    162  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

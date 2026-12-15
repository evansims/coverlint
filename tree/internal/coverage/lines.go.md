[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `lines.go`

# `internal/coverage/lines.go`

**100.0%** of statements covered: 79 of 79.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/lines.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "bytes"
      5      "cmp"
      6      "container/heap"
      7      "errors"
      8      "maps"
      9      "os"
     10      "path"
     11      "path/filepath"
     12      "slices"
     13      "strings"
     14
     15      "github.com/evansims/coverlint/internal/lines"
     16      "github.com/evansims/coverlint/internal/record"
     17  )
     18
     19  var (
     20      errLinesTooLarge   = errors.New("line coverage skipped: the line data would be larger than 32 MiB")
     21      errLinesInvalid    = errors.New("line coverage skipped: the report has values the line data cannot hold")
     22      errLinesUnwritable = errors.New("line coverage skipped: the line data file could not be written")
     23  )
     24
     25  var buildLineData = buildLines
     26
     27  func buildLines(inp *Input, combined *CoverageResult) *lines.Data {
+    28      var files []lines.File
+    29      for name, detail := range combined.FileDetails {
+    30          if _, both := combined.BlockDetails[name]; both {
+    31              continue
     32          }
+    33          if runs := lineRuns(detail.Lines, !detail.NoCounts); len(runs) > 0 {
+    34              files = append(files, lines.File{Path: name, Kind: lines.KindLines, Counts: !detail.NoCounts, Lines: runs})
+    35          }
     36      }
+    37      for name, blocks := range combined.BlockDetails {
+    38          if _, both := combined.FileDetails[name]; both {
+    39              continue
     40          }
+    41          if runs := blockRuns(blocks, !combined.GoSetMode); len(runs) > 0 {
+    42              files = append(files, lines.File{Path: name, Kind: lines.KindGo, Counts: !combined.GoSetMode, Lines: runs})
+    43          }
     44      }
+    45      if len(files) == 0 {
+    46          return nil
+    47      }
+    48      slices.SortFunc(files, func(a, b lines.File) int { return strings.Compare(a.Path, b.Path) })
+    49      return &lines.Data{Schema: lines.Schema, WorkingDirectory: lineDataDir(inp.WorkDir), Files: files}
     50  }
     51
     52  func lineDataDir(dir string) string {
+    53      if filepath.IsAbs(dir) || filepath.VolumeName(dir) != "" {
+    54          return ""
+    55      }
+    56      dir = path.Clean(filepath.ToSlash(dir))
+    57      if record.CheckRepoPath(dir) != nil {
+    58          return ""
+    59      }
+    60      return dir
     61  }
     62
     63  func lineRuns(counts map[int]int64, keepCounts bool) [][3]int64 {
+    64      var runs [][3]int64
+    65      for _, line := range slices.Sorted(maps.Keys(counts)) {
+    66          if line < 1 || line > lines.MaxLine {
+    67              continue
     68          }
+    69          runs = appendRun(runs, int64(line), int64(line), runCount(counts[line], keepCounts))
     70      }
+    71      return runs
     72  }
     73
     74  type span struct {
     75      start, end, count int64
     76  }
     77
     78  type spanHeap []span
     79
+    80  func (h spanHeap) Len() int           { return len(h) }
+    81  func (h spanHeap) Less(i, j int) bool { return h[i].count > h[j].count }
+    82  func (h spanHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
+    83  func (h *spanHeap) Push(x any)        { *h = append(*h, x.(span)) }
     84  func (h *spanHeap) Pop() any {
+    85      old := *h
+    86      last := old[len(old)-1]
+    87      *h = old[:len(old)-1]
+    88      return last
+    89  }
     90
     91  func blockRuns(blocks map[string]*BlockEntry, keepCounts bool) [][3]int64 {
+    92      spans := make([]span, 0, len(blocks))
+    93      bounds := make([]int64, 0, 2*len(blocks))
+    94      for key, block := range blocks {
+    95          start, end, err := parseBlockRange(key)
+    96          if err != nil {
+    97              continue
     98          }
+    99          s := span{
+   100              start: max(int64(start), 1),
+   101              end:   min(int64(end), lines.MaxLine),
+   102              count: runCount(block.Count, keepCounts),
+   103          }
+   104          if s.end < s.start {
+   105              continue
    106          }
+   107          spans = append(spans, s)
+   108          bounds = append(bounds, s.start, s.end+1)
    109      }
+   110      slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.start, b.start) })
+   111      slices.Sort(bounds)
+   112      bounds = slices.Compact(bounds)
+   113
+   114      var runs [][3]int64
+   115      active := &spanHeap{}
+   116      next := 0
+   117      for i := 0; i+1 < len(bounds); i++ {
+   118          at := bounds[i]
+   119          for ; next < len(spans) && spans[next].start <= at; next++ {
+   120              heap.Push(active, spans[next])
+   121          }
+   122          for active.Len() > 0 && (*active)[0].end < at {
+   123              heap.Pop(active)
+   124          }
+   125          if active.Len() > 0 {
+   126              runs = appendRun(runs, at, bounds[i+1]-1, (*active)[0].count)
+   127          }
    128      }
+   129      return runs
    130  }
    131
    132  func runCount(count int64, keepCounts bool) int64 {
+   133      if !keepCounts {
+   134          count = min(count, 1)
+   135      }
+   136      return max(count, 0)
    137  }
    138
    139  func appendRun(runs [][3]int64, start, end, count int64) [][3]int64 {
+   140      if n := len(runs); n > 0 && runs[n-1][1]+1 == start && runs[n-1][2] == count {
+   141          runs[n-1][1] = end
+   142          return runs
+   143      }
+   144      return append(runs, [3]int64{start, end, count})
    145  }
    146
    147  func saveLines(recordPath string, data *lines.Data) error {
+   148      var buf bytes.Buffer
+   149      if err := data.Encode(&buf); errors.Is(err, lines.ErrTooLarge) {
+   150          return errLinesTooLarge
+   151      } else if err != nil {
+   152          return errLinesInvalid
+   153      }
+   154      linesPath := filepath.Join(filepath.Dir(recordPath), lines.FileName)
+   155      if os.WriteFile(linesPath, buf.Bytes(), 0o644) != nil || WriteOutput("lines", linesPath) != nil {
+   156          return errLinesUnwritable
+   157      }
+   158      return nil
    159  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

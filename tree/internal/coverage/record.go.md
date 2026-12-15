[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `record.go`

# `internal/coverage/record.go`

**95.3%** of statements covered: 41 of 43. 4 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/record.go) at `bd42826`

## Uncovered lines

[107-108](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/record.go#L107-L108), [116-117](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/record.go#L116-L117)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "bytes"
      5      "crypto/rand"
      6      "encoding/hex"
      7      "errors"
      8      "maps"
      9      "os"
     10      "path/filepath"
     11      "slices"
     12
     13      "github.com/evansims/coverlint/internal/patch"
     14      "github.com/evansims/coverlint/internal/record"
     15  )
     16
     17  var (
     18      errRecordTooLarge   = errors.New("coverage record skipped: the record would be larger than 4 MiB")
     19      errRecordInvalid    = errors.New("coverage record skipped: the report has values a record cannot hold")
     20      errRecordUnwritable = errors.New("coverage record skipped: the record file could not be written")
     21  )
     22
     23  func buildRecord(inp *Input, cr CheckResult, combined *CoverageResult, p *patch.Result) *record.Record {
+    24      rec := &record.Record{
+    25          Schema:   record.Schema,
+    26          Tool:     inp.ToolVersion,
+    27          Passed:   cr.Passed,
+    28          Score:    cr.Score,
+    29          Line:     recordMetric(combined.Line),
+    30          Branch:   recordMetric(combined.Branch),
+    31          Function: recordMetric(combined.Function),
+    32          Thresholds: record.Thresholds{
+    33              MinCoverage: inp.Threshold.MinCoverage,
+    34              MinLine:     inp.Threshold.Line,
+    35              MinBranch:   inp.Threshold.Branch,
+    36              MinFunction: inp.Threshold.Function,
+    37              MinPatch:    inp.MinPatch,
+    38              MinDelta:    inp.MinDelta,
+    39          },
+    40          Violations: make([]string, 0, len(cr.Violations)),
+    41          Files:      recordFiles(combined.Files),
+    42          Patch:      recordPatch(p),
+    43      }
+    44      for _, v := range cr.Violations {
+    45          rec.Violations = append(rec.Violations, FormatViolation(v))
+    46      }
+    47      return rec
     48  }
     49
     50  func recordFiles(files []FileCoverage) []record.File {
+    51      byPath := make(map[string]*record.Metric, len(files))
+    52      for _, f := range files {
+    53          line, seen := byPath[f.Path]
+    54          switch {
     55          case !seen || line == nil:
+    56              byPath[f.Path] = recordMetric(f.Line)
     57          case f.Line != nil:
+    58              line.Hit += f.Line.Hit
+    59              line.Total += f.Line.Total
     60          }
     61      }
+    62      out := make([]record.File, 0, len(byPath))
+    63      for _, path := range slices.Sorted(maps.Keys(byPath)) {
+    64          out = append(out, record.File{Path: path, Line: byPath[path]})
+    65      }
+    66      return out
     67  }
     68
     69  func recordMetric(m *Metric) *record.Metric {
+    70      if m == nil {
+    71          return nil
+    72      }
+    73      return &record.Metric{Hit: m.Hit, Total: m.Total}
     74  }
     75
     76  func recordPatch(p *patch.Result) *record.Patch {
+    77      if p == nil {
+    78          return nil
+    79      }
+    80      out := &record.Patch{Covered: p.Covered, Total: p.Total, Files: make([]record.PatchFile, 0, len(p.Files))}
+    81      for _, f := range p.Files {
+    82          out.Files = append(out.Files, record.PatchFile{
+    83              Path:       f.Path,
+    84              ReportPath: f.ReportPath,
+    85              Covered:    f.Covered,
+    86              Total:      f.Total,
+    87              Uncovered:  f.Uncovered,
+    88          })
+    89      }
+    90      return out
     91  }
     92
     93  func saveRecord(dir string, rec *record.Record) (string, error) {
+    94      var buf bytes.Buffer
+    95      if err := rec.Encode(&buf); errors.Is(err, record.ErrTooLarge) {
+    96          return "", errRecordTooLarge
+    97      } else if err != nil {
+    98          return "", errRecordInvalid
+    99      }
+   100      path, err := writeRecordFile(dir, buf.Bytes())
+   101      if err != nil {
+   102          return "", errRecordUnwritable
+   103      }
+   104      id := make([]byte, 6)
+   105      _, _ = rand.Read(id)
+   106      if WriteOutput("record-id", hex.EncodeToString(id)) != nil || WriteOutput("record", path) != nil {
-   107          return "", errRecordUnwritable
-   108      }
+   109      return path, nil
    110  }
    111
    112  func writeRecordFile(dir string, data []byte) (string, error) {
+   113      if dir == "" {
+   114          var err error
+   115          if dir, err = os.MkdirTemp(os.Getenv("RUNNER_TEMP"), "coverlint-record-"); err != nil {
-   116              return "", err
-   117          }
    118      }
+   119      path := filepath.Join(dir, record.FileName)
+   120      return path, os.WriteFile(path, data, 0o644)
    121  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

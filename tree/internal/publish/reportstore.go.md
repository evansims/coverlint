[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `reportstore.go`

# `internal/publish/reportstore.go`

**89.5%** of statements covered: 128 of 143. 28 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go) at `bd42826`

## Uncovered lines

[100-101](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L100-L101), [126-127](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L126-L127), [130-131](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L130-L131), [135-136](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L135-L136), [144-145](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L144-L145), [149-150](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L149-L150), [156-157](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L156-L157), [160-161](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L160-L161), [176](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L176), [212-213](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L212-L213), [221](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L221), [229-230](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L229-L230), [234-235](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L234-L235), [252-253](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L252-L253), [259-260](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/reportstore.go#L259-L260)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package publish
      2
      3  import (
      4      "bytes"
      5      "errors"
      6      "io"
      7      "io/fs"
      8      "path/filepath"
      9      "slices"
     10      "strings"
     11
     12      "github.com/evansims/coverlint/internal/record"
     13      "github.com/evansims/coverlint/internal/report"
     14  )
     15
     16  func (s *store) encodeLines() []byte {
+    17      var data bytes.Buffer
+    18      if err := s.in.Lines.Encode(&data); err != nil {
+    19          s.warnings = append(s.warnings, "The line data could not be stored and was ignored: "+err.Error())
+    20          s.in.Lines = nil
+    21          return nil
+    22      }
+    23      return data.Bytes()
     24  }
     25
     26  func (s *store) recordLines(data []byte) error {
+    27      name := filepath.Join(s.branchDir, linesFile)
+    28      if data == nil {
+    29          return s.remove(name)
+    30      }
+    31      return s.write(name, data)
     32  }
     33
     34  func (s *store) recordReport(stored *Latest, h history) error {
+    35      if s.in.Source == nil {
+    36          s.warnings = append(s.warnings, notUpdatedText)
+    37          return nil
+    38      }
+    39      previous, err := s.readSnapshot()
+    40      if err != nil {
+    41          return err
+    42      }
+    43      changes, err := s.root.ReadFile(filepath.Join(s.branchDir, changesFile))
+    44      if err != nil && !errors.Is(err, fs.ErrNotExist) {
+    45          return err
+    46      }
+    47      in := report.Input{
+    48          Site:     report.Site{Repo: s.in.Repo, ServerURL: s.in.ServerURL, Branch: s.in.Branch},
+    49          SHA:      s.in.SHA,
+    50          At:       s.in.At,
+    51          Record:   s.in.Record,
+    52          Lines:    s.in.Lines,
+    53          Status:   reportStatus(s.in.Record),
+    54          Points:   historyPoints(h.lines()),
+    55          PR:       s.in.MergedPR,
+    56          Previous: previous,
+    57          Changes:  changes,
+    58          Source:   s.in.Source,
+    59      }
+    60      if stored != nil && stored.SHA != s.in.SHA {
+    61          score := stored.Record.Score
+    62          in.Before = &score
+    63      }
+    64      in.Comparable = previous != nil && stored != nil && previous.SHA == stored.SHA
+    65      result, err := report.Build(in, reportSink{s})
+    66      if errors.Is(err, report.ErrSource) {
+    67          s.warnings = append(s.warnings, notUpdatedText)
+    68          return s.remove(filepath.Join(s.branchDir, reportFile))
+    69      }
+    70      if err != nil {
+    71          return err
+    72      }
+    73      s.warnings = append(s.warnings, result.Warnings...)
+    74      if err := s.write(filepath.Join(s.branchDir, reportFile), result.Snapshot); err != nil {
+    75          return err
+    76      }
+    77      if err := s.write(filepath.Join(s.branchDir, changesFile), result.Changes); err != nil {
+    78          return err
+    79      }
+    80      return s.removeStale(result.Paths)
     81  }
     82
     83  func reportStatus(rec *record.Record) []string {
+    84      var status []string
+    85      if !rec.Passed {
+    86          status = append(status, failingAlert(rec))
+    87      }
+    88      if sentence := minimumSentence(rec); sentence != "" {
+    89          status = append(status, sentence)
+    90      }
+    91      return status
     92  }
     93
     94  func (s *store) readSnapshot() (*report.Snapshot, error) {
+    95      f, err := s.root.Open(filepath.Join(s.branchDir, reportFile))
+    96      if errors.Is(err, fs.ErrNotExist) {
+    97          return nil, nil
+    98      }
+    99      if err != nil {
-   100          return nil, err
-   101      }
+   102      defer func() { _ = f.Close() }()
+   103      data, err := io.ReadAll(io.LimitReader(f, report.MaxSnapshotBytes+1))
+   104      if err != nil {
+   105          return nil, err
+   106      }
+   107      snapshot, err := report.DecodeSnapshot(data)
+   108      if err != nil {
+   109          s.warnings = append(s.warnings, rebuiltText)
+   110          return nil, nil
+   111      }
+   112      return snapshot, nil
    113  }
    114
    115  func (s *store) removeStale(keep []string) error {
+   116      kept := make(map[string]bool, len(keep))
+   117      for _, p := range keep {
+   118          kept[p] = true
+   119      }
+   120      for _, top := range reportDirs {
+   121          info, err := s.root.Lstat(top)
+   122          if errors.Is(err, fs.ErrNotExist) {
+   123              continue
    124          }
+   125          if err != nil {
-   126              return err
-   127          }
+   128          if !info.IsDir() {
+   129              if err := s.remove(top); err != nil {
-   130                  return err
-   131              }
+   132              continue
    133          }
+   134          if err := s.removeStaleIn(top, kept); err != nil {
-   135              return err
-   136          }
    137      }
+   138      return nil
    139  }
    140
    141  func (s *store) removeStaleIn(dir string, kept map[string]bool) error {
+   142      f, err := s.root.Open(filepath.FromSlash(dir))
+   143      if err != nil {
-   144          return err
-   145      }
+   146      entries, err := f.ReadDir(-1)
+   147      _ = f.Close()
+   148      if err != nil {
-   149          return err
-   150      }
+   151      for _, e := range entries {
+   152          name := dir + "/" + e.Name()
+   153          switch {
    154          case e.IsDir():
+   155              if err := s.removeStaleIn(name, kept); err != nil {
-   156                  return err
-   157              }
    158          case !kept[name]:
+   159              if err := s.remove(filepath.FromSlash(name)); err != nil {
-   160                  return err
-   161              }
    162          }
    163      }
+   164      if s.root.Remove(filepath.FromSlash(dir)) == nil {
+   165          s.changed = true
+   166      }
+   167      return nil
    168  }
    169
    170  func (s *store) remove(name string) error {
+   171      err := s.root.Remove(name)
+   172      switch {
    173      case err == nil:
+   174          s.changed = true
    175      case !errors.Is(err, fs.ErrNotExist):
-   176          return err
    177      }
+   178      return nil
    179  }
    180
    181  type reportSink struct {
    182      s *store
    183  }
    184
    185  var errNotReportPage = errors.New("the report tried to write outside its own pages")
    186
    187  func reportPage(name string) bool {
+   188      switch name {
    189      case report.HomePage, report.FilesPage, report.ChangesPage:
+   190          return true
    191      }
+   192      parts := strings.Split(name, "/")
+   193      if len(parts) < 2 || !slices.Contains(reportDirs, parts[0]) {
+   194          return false
+   195      }
+   196      for _, part := range parts[1:] {
+   197          if part == "" || part == "." || part == ".." {
+   198              return false
+   199          }
    200      }
+   201      return true
    202  }
    203
    204  func (k reportSink) Exists(name string) bool {
+   205      if !reportPage(name) {
+   206          return false
+   207      }
+   208      parts := strings.Split(name, "/")
+   209      for i := range parts {
+   210          info, err := k.s.root.Lstat(filepath.Join(parts[:i+1]...))
+   211          if err != nil {
-   212              return false
-   213          }
+   214          if i < len(parts)-1 && !info.IsDir() {
+   215              return false
+   216          }
+   217          if i == len(parts)-1 {
+   218              return info.Mode().IsRegular()
+   219          }
    220      }
-   221      return false
    222  }
    223
    224  func (k reportSink) Write(name string, data []byte) error {
+   225      if !reportPage(name) {
+   226          return errNotReportPage
+   227      }
+   228      if err := k.clearWay(name); err != nil {
-   229          return err
-   230      }
+   231      path := filepath.FromSlash(name)
+   232      if dir := filepath.Dir(path); dir != "." {
+   233          if err := k.s.root.MkdirAll(dir, 0o755); err != nil {
-   234              return err
-   235          }
    236      }
+   237      return k.s.write(path, data)
    238  }
    239
    240  func (k reportSink) clearWay(name string) error {
+   241      parts := strings.Split(name, "/")
+   242      if !slices.Contains(reportDirs, parts[0]) {
+   243          return nil
+   244      }
+   245      for i := range parts {
+   246          path := filepath.Join(parts[:i+1]...)
+   247          info, err := k.s.root.Lstat(path)
+   248          if errors.Is(err, fs.ErrNotExist) {
+   249              return nil
+   250          }
+   251          if err != nil {
-   252              return err
-   253          }
+   254          last := i == len(parts)-1
+   255          if (!last && info.IsDir()) || (last && info.Mode().IsRegular()) {
+   256              continue
    257          }
+   258          if err := k.s.root.RemoveAll(path); err != nil {
-   259              return err
-   260          }
+   261          k.s.changed = true
+   262          return nil
    263      }
+   264      return nil
    265  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

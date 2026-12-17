[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `repopaths.go`

# `internal/coverage/repopaths.go`

**96.8%** of statements covered: 60 of 62. 4 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/repopaths.go) at `2ce9a81`

## Uncovered lines

[101-102](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/repopaths.go#L101-L102), [106-107](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/repopaths.go#L106-L107)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | added | 96.8% | [#62 feat\(sarif\): name files by their repository path](https://github.com/evansims/coverlint/pull/62) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "cmp"
      5      "io"
      6      "maps"
      7      "os"
      8      "path"
      9      "path/filepath"
     10      "slices"
     11      "strings"
     12
     13      "github.com/evansims/coverlint/internal/record"
     14      "github.com/evansims/coverlint/internal/repopath"
     15  )
     16
     17  func sarifRepoPaths(inp *Input, combined *CoverageResult) (func(string) (string, bool), bool) {
+    18      tree, ok := readTree(inp.TreePath)
+    19      if !ok {
+    20          return nil, false
+    21      }
+    22      reportPaths := slices.Concat(slices.Collect(maps.Keys(combined.FileDetails)), slices.Collect(maps.Keys(combined.BlockDetails)))
+    23      slices.Sort(reportPaths)
+    24      reportPaths = slices.Compact(reportPaths)
+    25      kinds := map[string]string{}
+    26      if data := buildLines(inp, combined); data != nil {
+    27          for _, f := range data.Files {
+    28              kinds[f.Path] = f.Kind
+    29          }
     30      }
+    31      entries := make([]repopath.Entry, len(reportPaths))
+    32      for i, p := range reportPaths {
+    33          entries[i] = repopath.Entry{ReportPath: p, Kind: kinds[p]}
+    34      }
+    35      mapped := repopath.MapPathsShared(entries, lineDataDir(inp.WorkDir), tree, treeModules(tree))
+    36      byReport := make(map[string]string, len(reportPaths))
+    37      for i, p := range reportPaths {
+    38          if mapped[i] != "" {
+    39              byReport[p] = mapped[i]
+    40          }
     41      }
+    42      return func(reportPath string) (string, bool) {
+    43          p, ok := byReport[reportPath]
+    44          return p, ok
+    45      }, true
     46  }
     47
     48  func readTree(treePath string) ([]string, bool) {
+    49      if treePath == "" {
+    50          return nil, false
+    51      }
+    52      data, err := os.ReadFile(treePath)
+    53      if err != nil {
+    54          return nil, false
+    55      }
+    56      var tree []string
+    57      for p := range strings.SplitSeq(string(data), "\x00") {
+    58          if record.CheckRepoPath(p) == nil {
+    59              tree = append(tree, p)
+    60          }
     61      }
+    62      return tree, true
     63  }
     64
     65  func treeModules(tree []string) []repopath.Module {
+    66      var gomods []string
+    67      for _, p := range tree {
+    68          if path.Base(p) == "go.mod" {
+    69              gomods = append(gomods, p)
+    70          }
     71      }
+    72      slices.SortFunc(gomods, func(a, b string) int {
+    73          return cmp.Or(cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/")), strings.Compare(a, b))
+    74      })
+    75      gomods = slices.Compact(gomods)
+    76      gomods = gomods[:min(len(gomods), repopath.MaxModules)]
+    77      var modules []repopath.Module
+    78      for _, p := range gomods {
+    79          data, ok := readModuleFile(p)
+    80          if !ok {
+    81              continue
     82          }
+    83          if module, ok := repopath.ParseModule(data); ok {
+    84              dir := path.Dir(p)
+    85              if dir == "." {
+    86                  dir = ""
+    87              }
+    88              modules = append(modules, repopath.Module{Dir: dir, Path: module})
     89          }
     90      }
+    91      return modules
     92  }
     93
     94  func readModuleFile(name string) ([]byte, bool) {
+    95      name = filepath.FromSlash(name)
+    96      if info, err := os.Lstat(name); err != nil || !info.Mode().IsRegular() || info.Size() > repopath.MaxModuleBytes {
+    97          return nil, false
+    98      }
+    99      f, err := os.Open(name)
+   100      if err != nil {
-   101          return nil, false
-   102      }
+   103      defer func() { _ = f.Close() }()
+   104      data, err := io.ReadAll(io.LimitReader(f, repopath.MaxModuleBytes+1))
+   105      if err != nil || len(data) > repopath.MaxModuleBytes {
-   106          return nil, false
-   107      }
+   108      return data, true
    109  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

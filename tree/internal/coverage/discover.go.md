[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `discover.go`

# `internal/coverage/discover.go`

**89.6%** of statements covered: 60 of 67. 12 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go) at `bd42826`

## Uncovered lines

[92-93](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go#L92-L93), [103-104](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go#L103-L104), [142-143](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go#L142-L143), [152-155](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go#L152-L155), [163-164](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/discover.go#L163-L164)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "os"
      6      "path/filepath"
      7      "strings"
      8  )
      9
     10  // defaultPaths maps coverage formats to common default output paths,
     11  // ordered by likelihood. These are the standard output locations for
     12  // the most popular coverage tools in each ecosystem.
     13  var defaultPaths = map[string][]string{
     14      "lcov": {
     15          "coverage/lcov.info",
     16          "lcov.info",
     17          "coverage.lcov",
     18      },
     19      "gocover": {
     20          "cover.out",
     21          "coverage.out",
     22          "c.out",
     23      },
     24      "cobertura": {
     25          "coverage.xml",
     26          "cobertura.xml",
     27          "cobertura-coverage.xml",
     28      },
     29      "clover": {
     30          "coverage.xml",
     31          "clover.xml",
     32      },
     33      "jacoco": {
     34          "build/reports/jacoco/test/jacocoTestReport.xml",
     35          "target/site/jacoco/jacoco.xml",
     36          "jacoco.xml",
     37      },
     38  }
     39
     40  // DiscoverReports searches for coverage report files using the default paths
     41  // for the given format. It returns all paths that exist, relative to workDir.
     42  func DiscoverReports(format, workDir string) ([]string, error) {
+    43      paths, ok := defaultPaths[format]
+    44      if !ok {
+    45          return nil, fmt.Errorf("no default paths configured for format %q", format)
+    46      }
     47
+    48      var found []string
+    49      for _, p := range paths {
+    50          full := filepath.Join(workDir, p)
+    51          if _, err := os.Stat(full); err == nil {
+    52              found = append(found, p)
+    53          }
     54      }
     55
+    56      if len(found) == 0 {
+    57          return nil, fmt.Errorf("auto-discovery: no %s coverage report found in %q (searched: %v)", format, workDir, paths)
+    58      }
     59
+    60      return found, nil
     61  }
     62
     63  // DiscoverAllReports scans all default paths across all formats and returns
     64  // any that exist on disk, deduplicated. Iterates in formatOrder to ensure
     65  // deterministic results. Used for format auto-detection.
     66  func DiscoverAllReports(workDir string) ([]string, error) {
+    67      seen := map[string]bool{}
+    68      var found []string
+    69      for _, format := range formatOrder {
+    70          for _, p := range defaultPaths[format] {
+    71              if seen[p] {
+    72                  continue
     73              }
+    74              seen[p] = true
+    75              full := filepath.Join(workDir, p)
+    76              if _, err := os.Stat(full); err == nil {
+    77                  found = append(found, p)
+    78              }
     79          }
     80      }
+    81      if len(found) == 0 {
+    82          return nil, fmt.Errorf("auto-discovery: no coverage reports found in %q", workDir)
+    83      }
+    84      return found, nil
     85  }
     86
     87  // validatePathContainment checks that a resolved path stays within workDir,
     88  // following symlinks to ensure the real filesystem path is contained.
     89  func validatePathContainment(resolvedPath, workDir string) error {
+    90      absWork, err := filepath.Abs(workDir)
+    91      if err != nil {
-    92          return fmt.Errorf("resolving working directory: %w", err)
-    93      }
     94      // Resolve symlinks in the working directory itself
+    95      absWork, err = filepath.EvalSymlinks(absWork)
+    96      if err != nil {
+    97          return fmt.Errorf("resolving working directory: %w", err)
+    98      }
     99
+   100      joined := filepath.Join(workDir, resolvedPath)
+   101      absPath, err := filepath.Abs(joined)
+   102      if err != nil {
-   103          return fmt.Errorf("resolving path: %w", err)
-   104      }
    105      // Resolve symlinks to get the real target path
+   106      absPath, err = filepath.EvalSymlinks(absPath)
+   107      if err != nil {
    108          // If the target doesn't exist, fall back to lexical check
+   109          absPath, _ = filepath.Abs(joined)
+   110      }
    111
+   112      if !strings.HasPrefix(absPath, absWork+string(filepath.Separator)) && absPath != absWork {
+   113          return fmt.Errorf("path %q escapes working directory", resolvedPath)
+   114      }
+   115      return nil
    116  }
    117
    118  // ResolvePaths expands a path input (which may contain globs and/or
    119  // comma-separated values) into a list of actual file paths relative
    120  // to workDir. Returns an error if no files match or if any path
    121  // escapes the working directory.
    122  func ResolvePaths(pathInput, workDir string) ([]string, error) {
+   123      patterns := splitList(pathInput)
+   124
+   125      seen := map[string]bool{}
+   126      var resolved []string
+   127
+   128      for _, pattern := range patterns {
+   129          fullPattern := filepath.Join(workDir, pattern)
+   130
    131          // Try glob expansion
+   132          matches, err := filepath.Glob(fullPattern)
+   133          if err != nil {
+   134              return nil, fmt.Errorf("invalid glob pattern %q: %w", pattern, err)
+   135          }
    136
+   137          if len(matches) > 0 {
+   138              for _, match := range matches {
    139                  // Convert back to relative path
+   140                  rel, err := filepath.Rel(workDir, match)
+   141                  if err != nil {
-   142                      rel = match
-   143                  }
+   144                  if !seen[rel] {
+   145                      seen[rel] = true
+   146                      resolved = append(resolved, rel)
+   147                  }
    148              }
    149          } else {
    150              // Not a glob — check if literal file exists
+   151              if _, err := os.Stat(fullPattern); err == nil {
-   152                  if !seen[pattern] {
-   153                      seen[pattern] = true
-   154                      resolved = append(resolved, pattern)
-   155                  }
    156              } else {
+   157                  return nil, fmt.Errorf("coverage file not found: %q", fullPattern)
+   158              }
    159          }
    160      }
    161
+   162      if len(resolved) == 0 {
-   163          return nil, fmt.Errorf("no coverage files found matching %q", pathInput)
-   164      }
    165
    166      // Validate all resolved paths stay within workDir
+   167      for _, p := range resolved {
+   168          if err := validatePathContainment(p, workDir); err != nil {
+   169              return nil, err
+   170          }
    171      }
    172
+   173      return resolved, nil
    174  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

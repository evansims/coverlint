[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `config.go`

# `internal/coverage/config.go`

**98.0%** of statements covered: 96 of 98. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/config.go) at `b4062a0`

## Uncovered lines

[19](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/config.go#L19), [23](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/config.go#L23)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | ▲ 0.1 | 98.0% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "math"
      6      "os"
      7      "strconv"
      8      "strings"
      9  )
     10
     11  // formatOrder defines the priority order for format auto-detection.
     12  // Most distinctive/unambiguous formats first to minimize false matches.
     13  // This must stay in sync with the parsers map in parser.go.
     14  var formatOrder = []string{"gocover", "lcov", "jacoco", "cobertura", "clover"}
     15
     16  func init() {
     17      // Enforce that formatOrder and parsers stay in sync.
+    18      if len(formatOrder) != len(parsers) {
-    19          panic("formatOrder and parsers are out of sync")
     20      }
+    21      for _, f := range formatOrder {
+    22          if _, ok := parsers[f]; !ok {
-    23              panic("formatOrder contains unknown format: " + f)
     24          }
     25      }
     26  }
     27
     28  // AnnotationConfig controls how annotations are emitted.
     29  type AnnotationConfig struct {
     30      Mode     string // "all", "none", or "limited"
     31      MaxCount int    // only used when Mode is "limited"
     32  }
     33
     34  // Input holds the parsed and validated action inputs.
     35  type Input struct {
     36      Path            string
     37      Formats         []string
     38      AutoFormat      bool
     39      WorkDir         string
     40      FailOnError     bool
     41      Suggestions     bool
     42      Annotations     AnnotationConfig
     43      Threshold       Threshold
     44      Baseline        string
     45      MinDelta        *float64
     46      SARIFMaxResults int // 0 = disabled, >0 = max SARIF results to emit
     47      MinPatch        *float64
     48      DiffPath        string
     49      Record          bool
     50      RecordDir       string
     51      ToolVersion     string
     52  }
     53
     54  // ParseInputs reads action inputs from INPUT_* environment variables and validates them.
     55  func ParseInputs() (*Input, error) {
+    56      inp := &Input{
+    57          Path:        getInput("PATH", ""),
+    58          WorkDir:     getInput("WORKING-DIRECTORY", "."),
+    59          FailOnError: getInput("FAIL-ON-ERROR", "true") == "true",
+    60          Suggestions: getInput("SUGGESTIONS", "true") == "true",
+    61          Record:      getInput("RECORD", "false") == "true",
+    62          RecordDir:   os.Getenv("COVERLINT_RECORD_DIR"),
+    63          ToolVersion: os.Getenv("COVERLINT_TOOL_VERSION"),
+    64      }
+    65      if inp.ToolVersion == "" {
+    66          inp.ToolVersion = "dev"
+    67      }
     68
+    69      formats := splitList(getInput("FORMAT", ""))
+    70      if len(formats) == 0 {
+    71          inp.AutoFormat = true
+    72          inp.Formats = formatOrder
+    73      } else {
+    74          seen := map[string]bool{}
+    75          for _, f := range formats {
+    76              if _, ok := parsers[f]; !ok {
+    77                  return nil, fmt.Errorf("input validation: format %q is not valid (valid: lcov, gocover, cobertura, clover, jacoco)", f)
+    78              }
+    79              if seen[f] {
+    80                  continue
     81              }
+    82              seen[f] = true
+    83              inp.Formats = append(inp.Formats, f)
     84          }
     85      }
     86
     87      // Parse annotations config
+    88      annotations := getInput("ANNOTATIONS", "true")
+    89      switch annotations {
     90      case "true":
+    91          inp.Annotations = AnnotationConfig{Mode: "all"}
     92      case "false":
+    93          inp.Annotations = AnnotationConfig{Mode: "none"}
     94      default:
+    95          n, err := strconv.Atoi(annotations)
+    96          if err != nil || n < 0 {
+    97              return nil, fmt.Errorf("input validation: annotations must be 'true', 'false', or a non-negative integer, got %q", annotations)
+    98          }
+    99          inp.Annotations = AnnotationConfig{Mode: "limited", MaxCount: n}
    100      }
    101
    102      // Parse min-coverage (weighted score threshold) and per-metric overrides
+   103      minCoverage, err := parseOptionalFloat(os.Getenv("INPUT_MIN-COVERAGE"))
+   104      if err != nil {
+   105          return nil, fmt.Errorf("input validation: min-coverage: %w", err)
+   106      }
+   107      line, err := parseOptionalFloat(os.Getenv("INPUT_MIN-LINE"))
+   108      if err != nil {
+   109          return nil, fmt.Errorf("input validation: min-line: %w", err)
+   110      }
+   111      branch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-BRANCH"))
+   112      if err != nil {
+   113          return nil, fmt.Errorf("input validation: min-branch: %w", err)
+   114      }
+   115      function, err := parseOptionalFloat(os.Getenv("INPUT_MIN-FUNCTION"))
+   116      if err != nil {
+   117          return nil, fmt.Errorf("input validation: min-function: %w", err)
+   118      }
    119
    120      // Parse weights (non-negative, defaults applied if not set)
+   121      weights := DefaultWeights()
+   122      if wl, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-LINE")); err != nil {
+   123          return nil, fmt.Errorf("input validation: weight-line: %w", err)
+   124      } else if wl != nil {
+   125          weights.Line = *wl
+   126      }
+   127      if wb, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-BRANCH")); err != nil {
+   128          return nil, fmt.Errorf("input validation: weight-branch: %w", err)
+   129      } else if wb != nil {
+   130          weights.Branch = *wb
+   131      }
+   132      if wf, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-FUNCTION")); err != nil {
+   133          return nil, fmt.Errorf("input validation: weight-function: %w", err)
+   134      } else if wf != nil {
+   135          weights.Function = *wf
+   136      }
    137
+   138      inp.Threshold = Threshold{
+   139          Line:        line,
+   140          Branch:      branch,
+   141          Function:    function,
+   142          MinCoverage: minCoverage,
+   143          Weights:     weights,
+   144      }
    145
    146      // Parse SARIF: "true" uses default max, a number sets a custom max, anything else disables
+   147      sarifStr := strings.TrimSpace(getInput("SARIF", "false"))
+   148      switch sarifStr {
    149      case "true":
+   150          inp.SARIFMaxResults = defaultSARIFMaxResults
    151      case "", "false":
+   152          inp.SARIFMaxResults = 0
    153      default:
+   154          sarifMax, err := strconv.Atoi(sarifStr)
+   155          if err != nil || sarifMax < 1 {
+   156              return nil, fmt.Errorf("input validation: sarif: %q must be true, false, or a positive number", sarifStr)
+   157          }
+   158          inp.SARIFMaxResults = sarifMax
    159      }
    160
    161      // Parse baseline and min-delta inputs
+   162      inp.Baseline = getInput("BASELINE", "")
+   163
+   164      minDeltaStr := strings.TrimSpace(os.Getenv("INPUT_MIN-DELTA"))
+   165      if minDeltaStr != "" {
+   166          v, err := strconv.ParseFloat(minDeltaStr, 64)
+   167          if err != nil || math.IsNaN(v) {
+   168              return nil, fmt.Errorf("input validation: min-delta: %q is not a valid number", minDeltaStr)
+   169          }
+   170          if v < -100 || v > 100 {
+   171              return nil, fmt.Errorf("input validation: min-delta: %.1f must be between -100 and 100", v)
+   172          }
+   173          inp.MinDelta = &v
    174      }
    175
+   176      minPatch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-PATCH"))
+   177      if err != nil {
+   178          return nil, fmt.Errorf("input validation: min-patch: %w", err)
+   179      }
+   180      inp.MinPatch = minPatch
+   181      inp.DiffPath = os.Getenv("COVERLINT_DIFF")
+   182
+   183      return inp, nil
    184  }
    185
    186  func parseOptionalFloat(s string) (*float64, error) {
+   187      s = strings.TrimSpace(s)
+   188      if s == "" {
+   189          return nil, nil
+   190      }
+   191      v, err := strconv.ParseFloat(s, 64)
+   192      if err != nil || math.IsNaN(v) {
+   193          return nil, fmt.Errorf("%q is not a valid number", s)
+   194      }
+   195      if v < 0 || v > 100 {
+   196          return nil, fmt.Errorf("%.1f must be between 0 and 100", v)
+   197      }
+   198      return &v, nil
    199  }
    200
    201  func getInput(name, defaultVal string) string {
+   202      val := os.Getenv("INPUT_" + name)
+   203      if val == "" {
+   204          return defaultVal
+   205      }
+   206      return val
    207  }
    208
    209  // splitList splits a string on commas and newlines, trims whitespace,
    210  // and drops empty entries. Supports both comma-separated and YAML
    211  // multiline (|) input styles.
    212  func splitList(s string) []string {
    213      // Normalize newlines to commas so a single split handles both
+   214      s = strings.ReplaceAll(s, "\n", ",")
+   215      s = strings.ReplaceAll(s, "\r", ",")
+   216      var out []string
+   217      for _, item := range strings.Split(s, ",") {
+   218          item = strings.TrimSpace(item)
+   219          if item != "" {
+   220              out = append(out, item)
+   221          }
    222      }
+   223      return out
    224  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

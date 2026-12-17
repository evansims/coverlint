[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `config.go`

# `internal/coverage/config.go`

**98.0%** of statements covered: 100 of 102. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/config.go) at `e7a829b`

## Uncovered lines

[19](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/config.go#L19), [23](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/config.go#L23)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | no change | 98.0% | [#64 feat\(action\): load the stored baseline when min-delta is set](https://github.com/evansims/coverlint/pull/64) |
| 2026-12-17 | no change | 98.0% | [#62 feat\(sarif\): name files by their repository path](https://github.com/evansims/coverlint/pull/62) |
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
     45      BaselineBranch  string
     46      BaselinePath    string
     47      BaselineStatus  string
     48      MinDelta        *float64
     49      SARIFMaxResults int // 0 = disabled, >0 = max SARIF results to emit
     50      MinPatch        *float64
     51      DiffPath        string
     52      TreePath        string
     53      Record          bool
     54      RecordDir       string
     55      ToolVersion     string
     56  }
     57
     58  // ParseInputs reads action inputs from INPUT_* environment variables and validates them.
     59  func ParseInputs() (*Input, error) {
+    60      inp := &Input{
+    61          Path:        getInput("PATH", ""),
+    62          WorkDir:     getInput("WORKING-DIRECTORY", "."),
+    63          FailOnError: getInput("FAIL-ON-ERROR", "true") == "true",
+    64          Suggestions: getInput("SUGGESTIONS", "true") == "true",
+    65          Record:      getInput("RECORD", "false") == "true",
+    66          RecordDir:   os.Getenv("COVERLINT_RECORD_DIR"),
+    67          ToolVersion: os.Getenv("COVERLINT_TOOL_VERSION"),
+    68      }
+    69      if inp.ToolVersion == "" {
+    70          inp.ToolVersion = "dev"
+    71      }
     72
+    73      formats := splitList(getInput("FORMAT", ""))
+    74      if len(formats) == 0 {
+    75          inp.AutoFormat = true
+    76          inp.Formats = formatOrder
+    77      } else {
+    78          seen := map[string]bool{}
+    79          for _, f := range formats {
+    80              if _, ok := parsers[f]; !ok {
+    81                  return nil, fmt.Errorf("input validation: format %q is not valid (valid: lcov, gocover, cobertura, clover, jacoco)", f)
+    82              }
+    83              if seen[f] {
+    84                  continue
     85              }
+    86              seen[f] = true
+    87              inp.Formats = append(inp.Formats, f)
     88          }
     89      }
     90
     91      // Parse annotations config
+    92      annotations := getInput("ANNOTATIONS", "true")
+    93      switch annotations {
     94      case "true":
+    95          inp.Annotations = AnnotationConfig{Mode: "all"}
     96      case "false":
+    97          inp.Annotations = AnnotationConfig{Mode: "none"}
     98      default:
+    99          n, err := strconv.Atoi(annotations)
+   100          if err != nil || n < 0 {
+   101              return nil, fmt.Errorf("input validation: annotations must be 'true', 'false', or a non-negative integer, got %q", annotations)
+   102          }
+   103          inp.Annotations = AnnotationConfig{Mode: "limited", MaxCount: n}
    104      }
    105
    106      // Parse min-coverage (weighted score threshold) and per-metric overrides
+   107      minCoverage, err := parseOptionalFloat(os.Getenv("INPUT_MIN-COVERAGE"))
+   108      if err != nil {
+   109          return nil, fmt.Errorf("input validation: min-coverage: %w", err)
+   110      }
+   111      line, err := parseOptionalFloat(os.Getenv("INPUT_MIN-LINE"))
+   112      if err != nil {
+   113          return nil, fmt.Errorf("input validation: min-line: %w", err)
+   114      }
+   115      branch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-BRANCH"))
+   116      if err != nil {
+   117          return nil, fmt.Errorf("input validation: min-branch: %w", err)
+   118      }
+   119      function, err := parseOptionalFloat(os.Getenv("INPUT_MIN-FUNCTION"))
+   120      if err != nil {
+   121          return nil, fmt.Errorf("input validation: min-function: %w", err)
+   122      }
    123
    124      // Parse weights (non-negative, defaults applied if not set)
+   125      weights := DefaultWeights()
+   126      if wl, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-LINE")); err != nil {
+   127          return nil, fmt.Errorf("input validation: weight-line: %w", err)
+   128      } else if wl != nil {
+   129          weights.Line = *wl
+   130      }
+   131      if wb, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-BRANCH")); err != nil {
+   132          return nil, fmt.Errorf("input validation: weight-branch: %w", err)
+   133      } else if wb != nil {
+   134          weights.Branch = *wb
+   135      }
+   136      if wf, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-FUNCTION")); err != nil {
+   137          return nil, fmt.Errorf("input validation: weight-function: %w", err)
+   138      } else if wf != nil {
+   139          weights.Function = *wf
+   140      }
    141
+   142      inp.Threshold = Threshold{
+   143          Line:        line,
+   144          Branch:      branch,
+   145          Function:    function,
+   146          MinCoverage: minCoverage,
+   147          Weights:     weights,
+   148      }
    149
    150      // Parse SARIF: "true" uses default max, a number sets a custom max, anything else disables
+   151      sarifStr := strings.TrimSpace(getInput("SARIF", "false"))
+   152      switch sarifStr {
    153      case "true":
+   154          inp.SARIFMaxResults = defaultSARIFMaxResults
    155      case "", "false":
+   156          inp.SARIFMaxResults = 0
    157      default:
+   158          sarifMax, err := strconv.Atoi(sarifStr)
+   159          if err != nil || sarifMax < 1 {
+   160              return nil, fmt.Errorf("input validation: sarif: %q must be true, false, or a positive number", sarifStr)
+   161          }
+   162          inp.SARIFMaxResults = sarifMax
    163      }
    164
    165      // Parse baseline and min-delta inputs
+   166      inp.Baseline = getInput("BASELINE", "")
+   167      inp.BaselineBranch = getInput("BASELINE-BRANCH", "coverlint")
+   168      inp.BaselinePath = os.Getenv("COVERLINT_BASELINE_FILE")
+   169      inp.BaselineStatus = os.Getenv("COVERLINT_BASELINE_STATUS")
+   170
+   171      minDeltaStr := strings.TrimSpace(os.Getenv("INPUT_MIN-DELTA"))
+   172      if minDeltaStr != "" {
+   173          v, err := strconv.ParseFloat(minDeltaStr, 64)
+   174          if err != nil || math.IsNaN(v) {
+   175              return nil, fmt.Errorf("input validation: min-delta: %q is not a valid number", minDeltaStr)
+   176          }
+   177          if v < -100 || v > 100 {
+   178              return nil, fmt.Errorf("input validation: min-delta: %.1f must be between -100 and 100", v)
+   179          }
+   180          inp.MinDelta = &v
    181      }
    182
+   183      minPatch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-PATCH"))
+   184      if err != nil {
+   185          return nil, fmt.Errorf("input validation: min-patch: %w", err)
+   186      }
+   187      inp.MinPatch = minPatch
+   188      inp.DiffPath = os.Getenv("COVERLINT_DIFF")
+   189      inp.TreePath = os.Getenv("COVERLINT_TREE")
+   190
+   191      return inp, nil
    192  }
    193
    194  func parseOptionalFloat(s string) (*float64, error) {
+   195      s = strings.TrimSpace(s)
+   196      if s == "" {
+   197          return nil, nil
+   198      }
+   199      v, err := strconv.ParseFloat(s, 64)
+   200      if err != nil || math.IsNaN(v) {
+   201          return nil, fmt.Errorf("%q is not a valid number", s)
+   202      }
+   203      if v < 0 || v > 100 {
+   204          return nil, fmt.Errorf("%.1f must be between 0 and 100", v)
+   205      }
+   206      return &v, nil
    207  }
    208
    209  func getInput(name, defaultVal string) string {
+   210      val := os.Getenv("INPUT_" + name)
+   211      if val == "" {
+   212          return defaultVal
+   213      }
+   214      return val
    215  }
    216
    217  // splitList splits a string on commas and newlines, trims whitespace,
    218  // and drops empty entries. Supports both comma-separated and YAML
    219  // multiline (|) input styles.
    220  func splitList(s string) []string {
    221      // Normalize newlines to commas so a single split handles both
+   222      s = strings.ReplaceAll(s, "\n", ",")
+   223      s = strings.ReplaceAll(s, "\r", ",")
+   224      var out []string
+   225      for _, item := range strings.Split(s, ",") {
+   226          item = strings.TrimSpace(item)
+   227          if item != "" {
+   228              out = append(out, item)
+   229          }
    230      }
+   231      return out
    232  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

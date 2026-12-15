[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `config.go`

# `internal/coverage/config.go`

**97.9%** of statements covered: 92 of 94. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/config.go) at `bd42826`

## Uncovered lines

[18](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/config.go#L18), [22](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/config.go#L22)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "os"
      6      "strconv"
      7      "strings"
      8  )
      9
     10  // formatOrder defines the priority order for format auto-detection.
     11  // Most distinctive/unambiguous formats first to minimize false matches.
     12  // This must stay in sync with the parsers map in parser.go.
     13  var formatOrder = []string{"gocover", "lcov", "jacoco", "cobertura", "clover"}
     14
     15  func init() {
     16      // Enforce that formatOrder and parsers stay in sync.
+    17      if len(formatOrder) != len(parsers) {
-    18          panic("formatOrder and parsers are out of sync")
     19      }
+    20      for _, f := range formatOrder {
+    21          if _, ok := parsers[f]; !ok {
-    22              panic("formatOrder contains unknown format: " + f)
     23          }
     24      }
     25  }
     26
     27  // AnnotationConfig controls how annotations are emitted.
     28  type AnnotationConfig struct {
     29      Mode     string // "all", "none", or "limited"
     30      MaxCount int    // only used when Mode is "limited"
     31  }
     32
     33  // Input holds the parsed and validated action inputs.
     34  type Input struct {
     35      Path        string
     36      Formats     []string
     37      AutoFormat  bool
     38      WorkDir     string
     39      FailOnError bool
     40      Suggestions bool
     41      Annotations AnnotationConfig
     42      Threshold   Threshold
     43      Baseline    string
     44      MinDelta    *float64
     45      SARIFMaxResults int // 0 = disabled, >0 = max SARIF results to emit
     46      MinPatch    *float64
     47      DiffPath    string
     48      Record      bool
     49      RecordDir   string
     50      ToolVersion string
     51  }
     52
     53  // ParseInputs reads action inputs from INPUT_* environment variables and validates them.
     54  func ParseInputs() (*Input, error) {
+    55      inp := &Input{
+    56          Path:        getInput("PATH", ""),
+    57          WorkDir:     getInput("WORKING-DIRECTORY", "."),
+    58          FailOnError: getInput("FAIL-ON-ERROR", "true") == "true",
+    59          Suggestions: getInput("SUGGESTIONS", "true") == "true",
+    60          Record:      getInput("RECORD", "false") == "true",
+    61          RecordDir:   os.Getenv("COVERLINT_RECORD_DIR"),
+    62          ToolVersion: os.Getenv("COVERLINT_TOOL_VERSION"),
+    63      }
+    64      if inp.ToolVersion == "" {
+    65          inp.ToolVersion = "dev"
+    66      }
     67
+    68      formats := splitList(getInput("FORMAT", ""))
+    69      if len(formats) == 0 {
+    70          inp.AutoFormat = true
+    71          inp.Formats = formatOrder
+    72      } else {
+    73          for _, f := range formats {
+    74              if _, ok := parsers[f]; !ok {
+    75                  return nil, fmt.Errorf("input validation: format %q is not valid (valid: lcov, gocover, cobertura, clover, jacoco)", f)
+    76              }
+    77              inp.Formats = append(inp.Formats, f)
     78          }
     79      }
     80
     81      // Parse annotations config
+    82      annotations := getInput("ANNOTATIONS", "true")
+    83      switch annotations {
     84      case "true":
+    85          inp.Annotations = AnnotationConfig{Mode: "all"}
     86      case "false":
+    87          inp.Annotations = AnnotationConfig{Mode: "none"}
     88      default:
+    89          n, err := strconv.Atoi(annotations)
+    90          if err != nil || n < 0 {
+    91              return nil, fmt.Errorf("input validation: annotations must be 'true', 'false', or a non-negative integer, got %q", annotations)
+    92          }
+    93          inp.Annotations = AnnotationConfig{Mode: "limited", MaxCount: n}
     94      }
     95
     96      // Parse min-coverage (weighted score threshold) and per-metric overrides
+    97      minCoverage, err := parseOptionalFloat(os.Getenv("INPUT_MIN-COVERAGE"))
+    98      if err != nil {
+    99          return nil, fmt.Errorf("input validation: min-coverage: %w", err)
+   100      }
+   101      line, err := parseOptionalFloat(os.Getenv("INPUT_MIN-LINE"))
+   102      if err != nil {
+   103          return nil, fmt.Errorf("input validation: min-line: %w", err)
+   104      }
+   105      branch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-BRANCH"))
+   106      if err != nil {
+   107          return nil, fmt.Errorf("input validation: min-branch: %w", err)
+   108      }
+   109      function, err := parseOptionalFloat(os.Getenv("INPUT_MIN-FUNCTION"))
+   110      if err != nil {
+   111          return nil, fmt.Errorf("input validation: min-function: %w", err)
+   112      }
    113
    114      // Parse weights (non-negative, defaults applied if not set)
+   115      weights := DefaultWeights()
+   116      if wl, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-LINE")); err != nil {
+   117          return nil, fmt.Errorf("input validation: weight-line: %w", err)
+   118      } else if wl != nil {
+   119          weights.Line = *wl
+   120      }
+   121      if wb, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-BRANCH")); err != nil {
+   122          return nil, fmt.Errorf("input validation: weight-branch: %w", err)
+   123      } else if wb != nil {
+   124          weights.Branch = *wb
+   125      }
+   126      if wf, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-FUNCTION")); err != nil {
+   127          return nil, fmt.Errorf("input validation: weight-function: %w", err)
+   128      } else if wf != nil {
+   129          weights.Function = *wf
+   130      }
    131
+   132      inp.Threshold = Threshold{
+   133          Line:        line,
+   134          Branch:      branch,
+   135          Function:    function,
+   136          MinCoverage: minCoverage,
+   137          Weights:     weights,
+   138      }
    139
    140      // Parse SARIF: "true" uses default max, a number sets a custom max, anything else disables
+   141      sarifStr := strings.TrimSpace(getInput("SARIF", "false"))
+   142      switch sarifStr {
    143      case "true":
+   144          inp.SARIFMaxResults = defaultSARIFMaxResults
    145      case "", "false":
+   146          inp.SARIFMaxResults = 0
    147      default:
+   148          sarifMax, err := strconv.Atoi(sarifStr)
+   149          if err != nil || sarifMax < 1 {
+   150              return nil, fmt.Errorf("input validation: sarif: %q must be true, false, or a positive number", sarifStr)
+   151          }
+   152          inp.SARIFMaxResults = sarifMax
    153      }
    154
    155      // Parse baseline and min-delta inputs
+   156      inp.Baseline = getInput("BASELINE", "")
+   157
+   158      minDeltaStr := strings.TrimSpace(os.Getenv("INPUT_MIN-DELTA"))
+   159      if minDeltaStr != "" {
+   160          v, err := strconv.ParseFloat(minDeltaStr, 64)
+   161          if err != nil {
+   162              return nil, fmt.Errorf("input validation: min-delta: %q is not a valid number", minDeltaStr)
+   163          }
+   164          if v < -100 || v > 100 {
+   165              return nil, fmt.Errorf("input validation: min-delta: %.1f must be between -100 and 100", v)
+   166          }
+   167          inp.MinDelta = &v
    168      }
    169
+   170      minPatch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-PATCH"))
+   171      if err != nil {
+   172          return nil, fmt.Errorf("input validation: min-patch: %w", err)
+   173      }
+   174      inp.MinPatch = minPatch
+   175      inp.DiffPath = os.Getenv("COVERLINT_DIFF")
+   176
+   177      return inp, nil
    178  }
    179
    180  func parseOptionalFloat(s string) (*float64, error) {
+   181      s = strings.TrimSpace(s)
+   182      if s == "" {
+   183          return nil, nil
+   184      }
+   185      v, err := strconv.ParseFloat(s, 64)
+   186      if err != nil {
+   187          return nil, fmt.Errorf("%q is not a valid number", s)
+   188      }
+   189      if v < 0 || v > 100 {
+   190          return nil, fmt.Errorf("%.1f must be between 0 and 100", v)
+   191      }
+   192      return &v, nil
    193  }
    194
    195  func getInput(name, defaultVal string) string {
+   196      val := os.Getenv("INPUT_" + name)
+   197      if val == "" {
+   198          return defaultVal
+   199      }
+   200      return val
    201  }
    202
    203  // splitList splits a string on commas and newlines, trims whitespace,
    204  // and drops empty entries. Supports both comma-separated and YAML
    205  // multiline (|) input styles.
    206  func splitList(s string) []string {
    207      // Normalize newlines to commas so a single split handles both
+   208      s = strings.ReplaceAll(s, "\n", ",")
+   209      s = strings.ReplaceAll(s, "\r", ",")
+   210      var out []string
+   211      for _, item := range strings.Split(s, ",") {
+   212          item = strings.TrimSpace(item)
+   213          if item != "" {
+   214              out = append(out, item)
+   215          }
    216      }
+   217      return out
    218  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

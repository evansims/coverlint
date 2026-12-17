[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `config.go`

# `internal/coverage/config.go`

**98.0%** of statements covered: 97 of 99. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/config.go) at `2ce9a81`

## Uncovered lines

[19](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/config.go#L19), [23](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/config.go#L23)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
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
     45      MinDelta        *float64
     46      SARIFMaxResults int // 0 = disabled, >0 = max SARIF results to emit
     47      MinPatch        *float64
     48      DiffPath        string
     49      TreePath        string
     50      Record          bool
     51      RecordDir       string
     52      ToolVersion     string
     53  }
     54
     55  // ParseInputs reads action inputs from INPUT_* environment variables and validates them.
     56  func ParseInputs() (*Input, error) {
+    57      inp := &Input{
+    58          Path:        getInput("PATH", ""),
+    59          WorkDir:     getInput("WORKING-DIRECTORY", "."),
+    60          FailOnError: getInput("FAIL-ON-ERROR", "true") == "true",
+    61          Suggestions: getInput("SUGGESTIONS", "true") == "true",
+    62          Record:      getInput("RECORD", "false") == "true",
+    63          RecordDir:   os.Getenv("COVERLINT_RECORD_DIR"),
+    64          ToolVersion: os.Getenv("COVERLINT_TOOL_VERSION"),
+    65      }
+    66      if inp.ToolVersion == "" {
+    67          inp.ToolVersion = "dev"
+    68      }
     69
+    70      formats := splitList(getInput("FORMAT", ""))
+    71      if len(formats) == 0 {
+    72          inp.AutoFormat = true
+    73          inp.Formats = formatOrder
+    74      } else {
+    75          seen := map[string]bool{}
+    76          for _, f := range formats {
+    77              if _, ok := parsers[f]; !ok {
+    78                  return nil, fmt.Errorf("input validation: format %q is not valid (valid: lcov, gocover, cobertura, clover, jacoco)", f)
+    79              }
+    80              if seen[f] {
+    81                  continue
     82              }
+    83              seen[f] = true
+    84              inp.Formats = append(inp.Formats, f)
     85          }
     86      }
     87
     88      // Parse annotations config
+    89      annotations := getInput("ANNOTATIONS", "true")
+    90      switch annotations {
     91      case "true":
+    92          inp.Annotations = AnnotationConfig{Mode: "all"}
     93      case "false":
+    94          inp.Annotations = AnnotationConfig{Mode: "none"}
     95      default:
+    96          n, err := strconv.Atoi(annotations)
+    97          if err != nil || n < 0 {
+    98              return nil, fmt.Errorf("input validation: annotations must be 'true', 'false', or a non-negative integer, got %q", annotations)
+    99          }
+   100          inp.Annotations = AnnotationConfig{Mode: "limited", MaxCount: n}
    101      }
    102
    103      // Parse min-coverage (weighted score threshold) and per-metric overrides
+   104      minCoverage, err := parseOptionalFloat(os.Getenv("INPUT_MIN-COVERAGE"))
+   105      if err != nil {
+   106          return nil, fmt.Errorf("input validation: min-coverage: %w", err)
+   107      }
+   108      line, err := parseOptionalFloat(os.Getenv("INPUT_MIN-LINE"))
+   109      if err != nil {
+   110          return nil, fmt.Errorf("input validation: min-line: %w", err)
+   111      }
+   112      branch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-BRANCH"))
+   113      if err != nil {
+   114          return nil, fmt.Errorf("input validation: min-branch: %w", err)
+   115      }
+   116      function, err := parseOptionalFloat(os.Getenv("INPUT_MIN-FUNCTION"))
+   117      if err != nil {
+   118          return nil, fmt.Errorf("input validation: min-function: %w", err)
+   119      }
    120
    121      // Parse weights (non-negative, defaults applied if not set)
+   122      weights := DefaultWeights()
+   123      if wl, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-LINE")); err != nil {
+   124          return nil, fmt.Errorf("input validation: weight-line: %w", err)
+   125      } else if wl != nil {
+   126          weights.Line = *wl
+   127      }
+   128      if wb, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-BRANCH")); err != nil {
+   129          return nil, fmt.Errorf("input validation: weight-branch: %w", err)
+   130      } else if wb != nil {
+   131          weights.Branch = *wb
+   132      }
+   133      if wf, err := parseOptionalFloat(os.Getenv("INPUT_WEIGHT-FUNCTION")); err != nil {
+   134          return nil, fmt.Errorf("input validation: weight-function: %w", err)
+   135      } else if wf != nil {
+   136          weights.Function = *wf
+   137      }
    138
+   139      inp.Threshold = Threshold{
+   140          Line:        line,
+   141          Branch:      branch,
+   142          Function:    function,
+   143          MinCoverage: minCoverage,
+   144          Weights:     weights,
+   145      }
    146
    147      // Parse SARIF: "true" uses default max, a number sets a custom max, anything else disables
+   148      sarifStr := strings.TrimSpace(getInput("SARIF", "false"))
+   149      switch sarifStr {
    150      case "true":
+   151          inp.SARIFMaxResults = defaultSARIFMaxResults
    152      case "", "false":
+   153          inp.SARIFMaxResults = 0
    154      default:
+   155          sarifMax, err := strconv.Atoi(sarifStr)
+   156          if err != nil || sarifMax < 1 {
+   157              return nil, fmt.Errorf("input validation: sarif: %q must be true, false, or a positive number", sarifStr)
+   158          }
+   159          inp.SARIFMaxResults = sarifMax
    160      }
    161
    162      // Parse baseline and min-delta inputs
+   163      inp.Baseline = getInput("BASELINE", "")
+   164
+   165      minDeltaStr := strings.TrimSpace(os.Getenv("INPUT_MIN-DELTA"))
+   166      if minDeltaStr != "" {
+   167          v, err := strconv.ParseFloat(minDeltaStr, 64)
+   168          if err != nil || math.IsNaN(v) {
+   169              return nil, fmt.Errorf("input validation: min-delta: %q is not a valid number", minDeltaStr)
+   170          }
+   171          if v < -100 || v > 100 {
+   172              return nil, fmt.Errorf("input validation: min-delta: %.1f must be between -100 and 100", v)
+   173          }
+   174          inp.MinDelta = &v
    175      }
    176
+   177      minPatch, err := parseOptionalFloat(os.Getenv("INPUT_MIN-PATCH"))
+   178      if err != nil {
+   179          return nil, fmt.Errorf("input validation: min-patch: %w", err)
+   180      }
+   181      inp.MinPatch = minPatch
+   182      inp.DiffPath = os.Getenv("COVERLINT_DIFF")
+   183      inp.TreePath = os.Getenv("COVERLINT_TREE")
+   184
+   185      return inp, nil
    186  }
    187
    188  func parseOptionalFloat(s string) (*float64, error) {
+   189      s = strings.TrimSpace(s)
+   190      if s == "" {
+   191          return nil, nil
+   192      }
+   193      v, err := strconv.ParseFloat(s, 64)
+   194      if err != nil || math.IsNaN(v) {
+   195          return nil, fmt.Errorf("%q is not a valid number", s)
+   196      }
+   197      if v < 0 || v > 100 {
+   198          return nil, fmt.Errorf("%.1f must be between 0 and 100", v)
+   199      }
+   200      return &v, nil
    201  }
    202
    203  func getInput(name, defaultVal string) string {
+   204      val := os.Getenv("INPUT_" + name)
+   205      if val == "" {
+   206          return defaultVal
+   207      }
+   208      return val
    209  }
    210
    211  // splitList splits a string on commas and newlines, trims whitespace,
    212  // and drops empty entries. Supports both comma-separated and YAML
    213  // multiline (|) input styles.
    214  func splitList(s string) []string {
    215      // Normalize newlines to commas so a single split handles both
+   216      s = strings.ReplaceAll(s, "\n", ",")
+   217      s = strings.ReplaceAll(s, "\r", ",")
+   218      var out []string
+   219      for _, item := range strings.Split(s, ",") {
+   220          item = strings.TrimSpace(item)
+   221          if item != "" {
+   222              out = append(out, item)
+   223          }
    224      }
+   225      return out
    226  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

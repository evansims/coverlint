[evansims/coverlint](../../../README.md) / [internal](../README.md) / [record](README.md) / `record.go`

# `internal/record/record.go`

**98.6%** of statements covered: 139 of 141. 4 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/record/record.go) at `bd42826`

## Uncovered lines

[96-97](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/record/record.go#L96-L97), [129-130](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/record/record.go#L129-L130)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package record
      2
      3  import (
      4      "bytes"
      5      "encoding/json"
      6      "errors"
      7      "fmt"
      8      "io"
      9      "math"
     10      "regexp"
     11      "strings"
     12      "unicode"
     13      "unicode/utf8"
     14
     15      "github.com/evansims/coverlint/internal/strictjson"
     16  )
     17
     18  const (
     19      Schema            = 1
     20      FileName          = "coverlint-record.json"
     21      MaxBytes          = 4 << 20
     22      MaxFiles          = 20000
     23      MaxPatchFiles     = 3000
     24      MaxRanges         = 2000
     25      MaxViolations     = 32
     26      MaxPathBytes      = 1024
     27      MaxViolationBytes = 512
     28  )
     29
     30  type Metric struct {
     31      Hit   int64 `json:"hit"`
     32      Total int64 `json:"total"`
     33  }
     34
     35  type Thresholds struct {
     36      MinCoverage *float64 `json:"min_coverage,omitempty"`
     37      MinLine     *float64 `json:"min_line,omitempty"`
     38      MinBranch   *float64 `json:"min_branch,omitempty"`
     39      MinFunction *float64 `json:"min_function,omitempty"`
     40      MinPatch    *float64 `json:"min_patch,omitempty"`
     41      MinDelta    *float64 `json:"min_delta,omitempty"`
     42  }
     43
     44  type File struct {
     45      Path string  `json:"path"`
     46      Line *Metric `json:"line"`
     47  }
     48
     49  type PatchFile struct {
     50      Path       string   `json:"path"`
     51      ReportPath string   `json:"report_path"`
     52      Covered    int      `json:"covered"`
     53      Total      int      `json:"total"`
     54      Uncovered  [][2]int `json:"uncovered"`
     55  }
     56
     57  type Patch struct {
     58      Covered int         `json:"covered"`
     59      Total   int         `json:"total"`
     60      Files   []PatchFile `json:"files"`
     61  }
     62
     63  type Record struct {
     64      Schema     int        `json:"schema"`
     65      Tool       string     `json:"tool"`
     66      Passed     bool       `json:"passed"`
     67      Score      float64    `json:"score"`
     68      Line       *Metric    `json:"line"`
     69      Branch     *Metric    `json:"branch"`
     70      Function   *Metric    `json:"function"`
     71      Thresholds Thresholds `json:"thresholds"`
     72      Violations []string   `json:"violations"`
     73      Files      []File     `json:"files"`
     74      Patch      *Patch     `json:"patch"`
     75  }
     76
     77  var ErrTooLarge = fmt.Errorf("record: larger than %d bytes", MaxBytes)
     78
     79  var strict = strictjson.Decoder{Prefix: "record", MaxBytes: MaxBytes, TooLarge: ErrTooLarge}
     80
     81  var toolPattern = regexp.MustCompile(`^(dev|v\d+\.\d+\.\d+)$`)
     82
     83  func (r *Record) Validate() error {
+    84      if err := r.validate(); err != nil {
+    85          return fmt.Errorf("record: %w", err)
+    86      }
+    87      return nil
     88  }
     89
     90  func (r *Record) Encode(w io.Writer) error {
+    91      if err := r.Validate(); err != nil {
+    92          return err
+    93      }
+    94      var buf bytes.Buffer
+    95      if err := json.NewEncoder(&buf).Encode(r); err != nil {
-    96          return fmt.Errorf("record: %w", err)
-    97      }
+    98      if buf.Len() > MaxBytes {
+    99          return fmt.Errorf("%w once encoded", ErrTooLarge)
+   100      }
+   101      _, err := buf.WriteTo(w)
+   102      return err
    103  }
    104
    105  func Decode(r io.Reader) (*Record, error) {
+   106      var rec Record
+   107      data, err := strict.Decode(r, &rec)
+   108      if err != nil {
+   109          return nil, err
+   110      }
+   111      if err := checkPairs(data); err != nil {
+   112          return nil, err
+   113      }
+   114      if err := rec.Validate(); err != nil {
+   115          return nil, err
+   116      }
+   117      return &rec, nil
    118  }
    119
    120  func checkPairs(data []byte) error {
+   121      var shape struct {
+   122          Patch *struct {
+   123              Files []struct {
+   124                  Uncovered [][]json.RawMessage `json:"uncovered"`
+   125              } `json:"files"`
+   126          } `json:"patch"`
+   127      }
+   128      if err := json.Unmarshal(data, &shape); err != nil {
-   129          return strict.Error(err)
-   130      }
+   131      if shape.Patch == nil {
+   132          return nil
+   133      }
+   134      for i, f := range shape.Patch.Files {
+   135          for j, pair := range f.Uncovered {
+   136              if len(pair) != 2 {
+   137                  return fmt.Errorf("record: patch.files[%d]: uncovered[%d] is not a pair of line numbers", i, j)
+   138              }
    139          }
    140      }
+   141      return nil
    142  }
    143
    144  func (r *Record) validate() error {
+   145      if r.Schema != Schema {
+   146          return fmt.Errorf("schema %d is not %d", r.Schema, Schema)
+   147      }
+   148      if !toolPattern.MatchString(r.Tool) {
+   149          return errors.New("tool is not dev or a vX.Y.Z version")
+   150      }
+   151      if !within(r.Score, 0, 100) {
+   152          return fmt.Errorf("score %v is outside 0 to 100", r.Score)
+   153      }
+   154      metrics := []struct {
+   155          name   string
+   156          metric *Metric
+   157      }{{"line", r.Line}, {"branch", r.Branch}, {"function", r.Function}}
+   158      for _, m := range metrics {
+   159          if err := checkMetric(m.metric); err != nil {
+   160              return fmt.Errorf("%s %w", m.name, err)
+   161          }
    162      }
+   163      if err := r.Thresholds.validate(); err != nil {
+   164          return err
+   165      }
+   166      if err := checkViolations(r.Violations); err != nil {
+   167          return err
+   168      }
+   169      if err := checkFiles(r.Files); err != nil {
+   170          return err
+   171      }
+   172      if r.Patch != nil {
+   173          return r.Patch.validate()
+   174      }
+   175      return nil
    176  }
    177
    178  func (t Thresholds) validate() error {
+   179      thresholds := []struct {
+   180          name  string
+   181          value *float64
+   182          low   float64
+   183      }{
+   184          {"min_coverage", t.MinCoverage, 0},
+   185          {"min_line", t.MinLine, 0},
+   186          {"min_branch", t.MinBranch, 0},
+   187          {"min_function", t.MinFunction, 0},
+   188          {"min_patch", t.MinPatch, 0},
+   189          {"min_delta", t.MinDelta, -100},
+   190      }
+   191      for _, th := range thresholds {
+   192          if th.value != nil && !within(*th.value, th.low, 100) {
+   193              return fmt.Errorf("thresholds.%s %v is outside %v to 100", th.name, *th.value, th.low)
+   194          }
    195      }
+   196      return nil
    197  }
    198
    199  func checkViolations(violations []string) error {
+   200      if len(violations) > MaxViolations {
+   201          return fmt.Errorf("violations has more than %d entries", MaxViolations)
+   202      }
+   203      for i, v := range violations {
+   204          if err := checkText(v, MaxViolationBytes); err != nil {
+   205              return fmt.Errorf("violations[%d] %w", i, err)
+   206          }
    207      }
+   208      return nil
    209  }
    210
    211  func checkFiles(files []File) error {
+   212      if len(files) > MaxFiles {
+   213          return fmt.Errorf("files has more than %d entries", MaxFiles)
+   214      }
+   215      seen := make(map[string]bool, len(files))
+   216      for i, f := range files {
+   217          if err := CheckPath(f.Path); err != nil {
+   218              return fmt.Errorf("files[%d].path %w", i, err)
+   219          }
+   220          if seen[f.Path] {
+   221              return fmt.Errorf("files[%d].path is a duplicate", i)
+   222          }
+   223          seen[f.Path] = true
+   224          if err := checkMetric(f.Line); err != nil {
+   225              return fmt.Errorf("files[%d].line %w", i, err)
+   226          }
    227      }
+   228      return nil
    229  }
    230
    231  func (p *Patch) validate() error {
+   232      if len(p.Files) > MaxPatchFiles {
+   233          return fmt.Errorf("patch has more than %d files", MaxPatchFiles)
+   234      }
+   235      if err := checkCounts(p.Covered, p.Total); err != nil {
+   236          return fmt.Errorf("patch %w", err)
+   237      }
+   238      seen := make(map[string]bool, len(p.Files))
+   239      covered, total := 0, 0
+   240      for i, f := range p.Files {
+   241          if err := f.validate(); err != nil {
+   242              return fmt.Errorf("patch.files[%d]: %w", i, err)
+   243          }
+   244          if seen[f.Path] {
+   245              return fmt.Errorf("patch.files[%d]: path is a duplicate", i)
+   246          }
+   247          seen[f.Path] = true
+   248          if f.Total > math.MaxInt-total {
+   249              return errors.New("patch.total overflows")
+   250          }
+   251          covered += f.Covered
+   252          total += f.Total
    253      }
+   254      if p.Covered != covered {
+   255          return fmt.Errorf("patch.covered is %d but its files sum to %d", p.Covered, covered)
+   256      }
+   257      if p.Total != total {
+   258          return fmt.Errorf("patch.total is %d but its files sum to %d", p.Total, total)
+   259      }
+   260      return nil
    261  }
    262
    263  func (f PatchFile) validate() error {
+   264      if err := CheckRepoPath(f.Path); err != nil {
+   265          return fmt.Errorf("path %w", err)
+   266      }
+   267      if err := CheckPath(f.ReportPath); err != nil {
+   268          return fmt.Errorf("report_path %w", err)
+   269      }
+   270      if err := checkCounts(f.Covered, f.Total); err != nil {
+   271          return err
+   272      }
+   273      return checkRanges(f.Uncovered, f.Total-f.Covered)
    274  }
    275
    276  func checkRanges(ranges [][2]int, want int) error {
+   277      if len(ranges) > MaxRanges {
+   278          return fmt.Errorf("uncovered has more than %d ranges", MaxRanges)
+   279      }
+   280      prev, lines := 0, 0
+   281      for i, rg := range ranges {
+   282          start, end := rg[0], rg[1]
+   283          switch {
    284          case start < 1:
+   285              return fmt.Errorf("uncovered[%d] starts below line 1", i)
    286          case end < start:
+   287              return fmt.Errorf("uncovered[%d] ends before it starts", i)
    288          case start <= prev:
+   289              return fmt.Errorf("uncovered[%d] is out of order or overlaps the range before it", i)
    290          }
+   291          lines += end - start + 1
+   292          prev = end
    293      }
+   294      if lines != want {
+   295          return fmt.Errorf("uncovered spans %d lines, want %d", lines, want)
+   296      }
+   297      return nil
    298  }
    299
    300  func CheckPath(path string) error {
+   301      return checkText(path, MaxPathBytes)
+   302  }
    303
    304  func CheckRepoPath(path string) error {
+   305      if err := CheckPath(path); err != nil {
+   306          return err
+   307      }
+   308      if strings.HasPrefix(path, "/") {
+   309          return errors.New("is absolute")
+   310      }
+   311      if strings.Contains(path, `\`) {
+   312          return errors.New("contains a backslash")
+   313      }
+   314      for segment := range strings.SplitSeq(path, "/") {
+   315          if segment == "" || segment == "." || segment == ".." {
+   316              return errors.New("has an empty, . or .. segment")
+   317          }
    318      }
+   319      return nil
    320  }
    321
    322  func checkText(s string, limit int) error {
+   323      switch {
    324      case s == "":
+   325          return errors.New("is empty")
    326      case len(s) > limit:
+   327          return fmt.Errorf("is longer than %d bytes", limit)
    328      case !utf8.ValidString(s):
+   329          return errors.New("is not valid UTF-8")
    330      case strings.ContainsFunc(s, unicode.IsControl):
+   331          return errors.New("contains a control character")
    332      }
+   333      return nil
    334  }
    335
    336  func checkMetric(m *Metric) error {
+   337      if m == nil {
+   338          return nil
+   339      }
+   340      return checkCounts(m.Hit, m.Total)
    341  }
    342
    343  func checkCounts[T int | int64](hit, total T) error {
+   344      if hit < 0 || total < 0 {
+   345          return errors.New("has a negative count")
+   346      }
+   347      if hit > total {
+   348          return errors.New("covers more than its total")
+   349      }
+   350      return nil
    351  }
    352
    353  func within(v, low, high float64) bool {
+   354      return v >= low && v <= high
+   355  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [lines](README.md) / `lines.go`

# `internal/lines/lines.go`

**97.9%** of statements covered: 95 of 97. 3 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/lines/lines.go) at `bd42826`

## Uncovered lines

[56-57](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/lines/lines.go#L56-L57), [212](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/lines/lines.go#L212)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package lines
      2
      3  import (
      4      "bytes"
      5      "encoding/json"
      6      "errors"
      7      "fmt"
      8      "io"
      9      "sort"
     10
     11      "github.com/evansims/coverlint/internal/record"
     12      "github.com/evansims/coverlint/internal/strictjson"
     13  )
     14
     15  const (
     16      FileName       = "coverlint-lines.json"
     17      Schema         = 1
     18      MaxBytes       = 32 << 20
     19      MaxFiles       = record.MaxFiles
     20      MaxRunsPerFile = 200_000
     21      MaxRuns        = 5_000_000
     22      MaxLine        = 10_000_000
     23      KindGo         = "go"
     24      KindLines      = "lines"
     25  )
     26
     27  var ErrTooLarge = errors.New("the line data is larger than 32 MiB")
     28
     29  var errRun = errors.New("lines: a run is not three numbers")
     30
     31  var strict = strictjson.Decoder{Prefix: "lines", MaxBytes: MaxBytes, TooLarge: ErrTooLarge}
     32
     33  type Data struct {
     34      Schema           int    `json:"schema"`
     35      WorkingDirectory string `json:"working_directory,omitempty"`
     36      Files            []File `json:"files"`
     37  }
     38
     39  type File struct {
     40      Path   string     `json:"path"`
     41      Kind   string     `json:"kind"`
     42      Counts bool       `json:"counts"`
     43      Lines  [][3]int64 `json:"lines"`
     44  }
     45
     46  func (d *Data) Encode(w io.Writer) error {
+    47      if err := d.Validate(); err != nil {
+    48          return err
+    49      }
+    50      out := *d
+    51      if out.Files == nil {
+    52          out.Files = []File{}
+    53      }
+    54      var buf bytes.Buffer
+    55      if err := json.NewEncoder(&buf).Encode(&out); err != nil {
-    56          return fmt.Errorf("lines: %w", err)
-    57      }
+    58      if buf.Len() > MaxBytes {
+    59          return fmt.Errorf("lines: %w once encoded", ErrTooLarge)
+    60      }
+    61      _, err := buf.WriteTo(w)
+    62      return err
     63  }
     64
     65  func Decode(r io.Reader) (*Data, error) {
+    66      var d Data
+    67      data, err := strict.Decode(r, &d)
+    68      if err != nil {
+    69          return nil, err
+    70      }
+    71      if err := checkShape(data); err != nil {
+    72          return nil, err
+    73      }
+    74      if err := d.Validate(); err != nil {
+    75          return nil, err
+    76      }
+    77      return &d, nil
     78  }
     79
     80  func (d *Data) Validate() error {
+    81      if err := d.validate(); err != nil {
+    82          return fmt.Errorf("lines: %w", err)
+    83      }
+    84      return nil
     85  }
     86
     87  func (f File) At(line int64) (count int64, ok bool) {
+    88      i := sort.Search(len(f.Lines), func(i int) bool { return f.Lines[i][1] >= line })
+    89      if i < len(f.Lines) && f.Lines[i][0] <= line {
+    90          return f.Lines[i][2], true
+    91      }
+    92      return 0, false
     93  }
     94
     95  func (f File) End() int64 {
+    96      if len(f.Lines) == 0 {
+    97          return 0
+    98      }
+    99      return f.Lines[len(f.Lines)-1][1]
    100  }
    101
    102  func (f File) Uncovered() [][2]int64 {
+   103      var ranges [][2]int64
+   104      for _, run := range f.Lines {
+   105          if run[2] != 0 {
+   106              continue
    107          }
+   108          if n := len(ranges); n > 0 && ranges[n-1][1]+1 == run[0] {
+   109              ranges[n-1][1] = run[1]
+   110              continue
    111          }
+   112          ranges = append(ranges, [2]int64{run[0], run[1]})
    113      }
+   114      return ranges
    115  }
    116
    117  func (f File) UncoveredLines() int64 {
+   118      var lines int64
+   119      for _, run := range f.Lines {
+   120          if run[2] == 0 {
+   121              lines += run[1] - run[0] + 1
+   122          }
    123      }
+   124      return lines
    125  }
    126
    127  func (d *Data) validate() error {
+   128      if d.Schema != Schema {
+   129          return fmt.Errorf("schema %d is not %d", d.Schema, Schema)
+   130      }
+   131      if d.WorkingDirectory != "" {
+   132          if err := record.CheckRepoPath(d.WorkingDirectory); err != nil {
+   133              return fmt.Errorf("working_directory %w", err)
+   134          }
    135      }
+   136      if len(d.Files) > MaxFiles {
+   137          return fmt.Errorf("files has more than %d entries", MaxFiles)
+   138      }
+   139      seen := make(map[string]bool, len(d.Files))
+   140      runs := 0
+   141      for i, f := range d.Files {
+   142          if seen[f.Path] {
+   143              return fmt.Errorf("files[%d].path is a duplicate", i)
+   144          }
+   145          seen[f.Path] = true
+   146          runs += len(f.Lines)
+   147          if runs > MaxRuns {
+   148              return fmt.Errorf("the files have more than %d runs in all", MaxRuns)
+   149          }
+   150          if err := f.validate(); err != nil {
+   151              return fmt.Errorf("files[%d].%w", i, err)
+   152          }
    153      }
+   154      return nil
    155  }
    156
    157  func (f File) validate() error {
+   158      if err := record.CheckPath(f.Path); err != nil {
+   159          return fmt.Errorf("path %w", err)
+   160      }
+   161      if f.Kind != KindGo && f.Kind != KindLines {
+   162          return fmt.Errorf("kind is not %s or %s", KindGo, KindLines)
+   163      }
+   164      if len(f.Lines) == 0 {
+   165          return errors.New("lines has no runs")
+   166      }
+   167      if len(f.Lines) > MaxRunsPerFile {
+   168          return fmt.Errorf("lines has more than %d runs", MaxRunsPerFile)
+   169      }
+   170      var prev int64
+   171      for i, run := range f.Lines {
+   172          start, end, count := run[0], run[1], run[2]
+   173          switch {
    174          case start < 1:
+   175              return fmt.Errorf("lines[%d] starts below line 1", i)
    176          case end < start:
+   177              return fmt.Errorf("lines[%d] ends before it starts", i)
    178          case end > MaxLine:
+   179              return fmt.Errorf("lines[%d] ends above line %d", i, MaxLine)
    180          case start <= prev:
+   181              return fmt.Errorf("lines[%d] is out of order or overlaps the run before it", i)
    182          case count < 0:
+   183              return fmt.Errorf("lines[%d] has a negative count", i)
    184          case count > 1 && !f.Counts:
+   185              return fmt.Errorf("lines[%d] has a count above 1 in a file without counts", i)
    186          }
+   187          prev = end
    188      }
+   189      return nil
    190  }
    191
    192  type arity struct{}
    193
    194  func (*arity) UnmarshalJSON(b []byte) error {
+   195      var elems []json.RawMessage
+   196      if err := json.Unmarshal(b, &elems); err != nil || len(elems) != 3 {
+   197          return errRun
+   198      }
+   199      return nil
    200  }
    201
    202  func checkShape(data []byte) error {
+   203      var shape struct {
+   204          Files *[]struct {
+   205              Lines []arity `json:"lines"`
+   206          } `json:"files"`
+   207      }
+   208      if err := json.Unmarshal(data, &shape); err != nil {
+   209          if errors.Is(err, errRun) {
+   210              return errRun
+   211          }
-   212          return strict.Error(err)
    213      }
+   214      if shape.Files == nil {
+   215          return errors.New("lines: files is missing")
+   216      }
+   217      return nil
    218  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

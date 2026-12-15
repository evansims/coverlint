[evansims/coverlint](../../../README.md) / [internal](../README.md) / [report](README.md) / `state.go`

# `internal/report/state.go`

**99.5%** of statements covered: 184 of 185. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/state.go) at `bd42826`

## Uncovered lines

[143-144](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/state.go#L143-L144)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package report
      2
      3  import (
      4      "bytes"
      5      "cmp"
      6      "encoding/json"
      7      "errors"
      8      "fmt"
      9      "regexp"
     10      "slices"
     11      "strconv"
     12      "strings"
     13      "time"
     14      "unicode"
     15
     16      "github.com/evansims/coverlint/internal/record"
     17      "github.com/evansims/coverlint/internal/strictjson"
     18  )
     19
     20  const (
     21      SnapshotSchema   = 1
     22      MaxSnapshotBytes = 64 << 20
     23      MaxChangeFiles   = 2000
     24      maxTitleRunes    = 200
     25      unmatchedPrefix  = "\x00"
     26  )
     27
     28  type Snapshot struct {
     29      Schema int            `json:"schema"`
     30      SHA    string         `json:"sha"`
     31      At     string         `json:"at"`
     32      Files  []SnapshotFile `json:"files"`
     33  }
     34
     35  type SnapshotFile struct {
     36      Path       *string    `json:"path"`
     37      ReportPath string     `json:"report_path"`
     38      Kind       string     `json:"kind,omitempty"`
     39      Line       *[2]int64  `json:"line"`
     40      Page       *PageState `json:"page,omitempty"`
     41  }
     42
     43  type PageState struct {
     44      SHA    string `json:"sha"`
     45      Inputs string `json:"inputs"`
     46  }
     47
     48  type PullRequest struct {
     49      Number int    `json:"number"`
     50      Title  string `json:"title"`
     51  }
     52
     53  type Change struct {
     54      SHA     string       `json:"sha"`
     55      At      string       `json:"at"`
     56      PR      *PullRequest `json:"pr,omitempty"`
     57      Score   [2]*float64  `json:"score"`
     58      Files   []FileChange `json:"files"`
     59      More    int          `json:"more,omitempty"`
     60      Up      int          `json:"up,omitempty"`
     61      Down    int          `json:"down,omitempty"`
     62      Added   int          `json:"added,omitempty"`
     63      Removed int          `json:"removed,omitempty"`
     64  }
     65
     66  type FileChange struct {
     67      Path      string    `json:"path"`
     68      Unmatched bool      `json:"unmatched,omitempty"`
     69      Was       *[2]int64 `json:"was"`
     70      Now       *[2]int64 `json:"now"`
     71  }
     72
     73  type ChangeInput struct {
     74      SHA      string
     75      At       time.Time
     76      PR       *PullRequest
     77      Before   *float64
     78      After    float64
     79      Previous *Snapshot
     80      Current  []SnapshotFile
     81      Rerun    *Change
     82  }
     83
     84  var errSnapshotTooLarge = fmt.Errorf("report: larger than %d bytes", MaxSnapshotBytes)
     85
     86  var snapshotDecoder = strictjson.Decoder{Prefix: "report", MaxBytes: MaxSnapshotBytes, TooLarge: errSnapshotTooLarge}
     87
     88  var commitPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
     89
     90  func (f SnapshotFile) ID() string {
+    91      if f.Path != nil {
+    92          return *f.Path
+    93      }
+    94      return unmatchedPrefix + f.ReportPath
     95  }
     96
     97  func (s *Snapshot) Encode() []byte {
+    98      files := slices.Clone(s.Files)
+    99      slices.SortStableFunc(files, func(a, b SnapshotFile) int {
+   100          return strings.Compare(a.ID(), b.ID())
+   101      })
+   102      head, _ := json.Marshal(struct {
+   103          Schema int    `json:"schema"`
+   104          SHA    string `json:"sha"`
+   105          At     string `json:"at"`
+   106      }{SnapshotSchema, s.SHA, s.At})
+   107      var buf bytes.Buffer
+   108      buf.Write(head[:len(head)-1])
+   109      buf.WriteString(`,"files":[` + "\n")
+   110      for i, f := range files {
+   111          line, _ := json.Marshal(f)
+   112          buf.Write(line)
+   113          if i < len(files)-1 {
+   114              buf.WriteByte(',')
+   115          }
+   116          buf.WriteByte('\n')
    117      }
+   118      buf.WriteString("]}\n")
+   119      return buf.Bytes()
    120  }
    121
    122  func DecodeSnapshot(data []byte) (*Snapshot, error) {
+   123      var s Snapshot
+   124      if _, err := snapshotDecoder.Decode(bytes.NewReader(data), &s); err != nil {
+   125          return nil, err
+   126      }
+   127      if err := checkLinePairs(data); err != nil {
+   128          return nil, err
+   129      }
+   130      if err := s.validate(); err != nil {
+   131          return nil, fmt.Errorf("report: %w", err)
+   132      }
+   133      return &s, nil
    134  }
    135
    136  func checkLinePairs(data []byte) error {
+   137      var shape struct {
+   138          Files []struct {
+   139              Line *[]json.RawMessage `json:"line"`
+   140          } `json:"files"`
+   141      }
+   142      if err := json.Unmarshal(data, &shape); err != nil {
-   143          return snapshotDecoder.Error(err)
-   144      }
+   145      for i, f := range shape.Files {
+   146          if f.Line != nil && len(*f.Line) != 2 {
+   147              return fmt.Errorf("report: files[%d]: line is not a pair of counts", i)
+   148          }
    149      }
+   150      return nil
    151  }
    152
    153  func (s *Snapshot) validate() error {
+   154      if s.Schema != SnapshotSchema {
+   155          return fmt.Errorf("schema is not %d", SnapshotSchema)
+   156      }
+   157      if !commitPattern.MatchString(s.SHA) {
+   158          return errors.New("sha is not a commit id")
+   159      }
+   160      if _, err := time.Parse(time.RFC3339, s.At); err != nil {
+   161          return errors.New("at is not an RFC 3339 time")
+   162      }
+   163      seen := make(map[string]struct{}, len(s.Files))
+   164      for i, f := range s.Files {
+   165          if err := f.validate(); err != nil {
+   166              return fmt.Errorf("files[%d]: %w", i, err)
+   167          }
+   168          id := f.ID()
+   169          if _, dup := seen[id]; dup {
+   170              return fmt.Errorf("files[%d]: is the same file as an earlier entry", i)
+   171          }
+   172          seen[id] = struct{}{}
    173      }
+   174      return nil
    175  }
    176
    177  func (f SnapshotFile) validate() error {
+   178      if f.Path == nil && f.ReportPath == "" {
+   179          return errors.New("has neither a path nor a report path")
+   180      }
+   181      if f.Path != nil {
+   182          if err := record.CheckRepoPath(*f.Path); err != nil {
+   183              return fmt.Errorf("path %w", err)
+   184          }
    185      }
+   186      if f.ReportPath != "" {
+   187          if err := record.CheckPath(f.ReportPath); err != nil {
+   188              return fmt.Errorf("report_path %w", err)
+   189          }
    190      }
+   191      switch f.Kind {
+   192      case "", "go", "lines":
    193      default:
+   194          return errors.New("kind is not go or lines")
    195      }
+   196      if f.Line != nil && (f.Line[0] < 0 || f.Line[0] > f.Line[1]) {
+   197          return errors.New("line has a negative count or covers more than its total")
+   198      }
+   199      if f.Page != nil && !commitPattern.MatchString(f.Page.SHA) {
+   200          return errors.New("page sha is not a commit id")
+   201      }
+   202      return nil
    203  }
    204
    205  func NewPullRequest(number int, title string) *PullRequest {
+   206      if number < 1 {
+   207          return nil
+   208      }
+   209      var b strings.Builder
+   210      runes := 0
+   211      for _, r := range title {
+   212          if runes == maxTitleRunes {
+   213              b.WriteString("…")
+   214              break
    215          }
+   216          if unicode.IsControl(r) {
+   217              r = ' '
+   218          }
+   219          b.WriteRune(r)
+   220          runes++
    221      }
+   222      return &PullRequest{Number: number, Title: b.String()}
    223  }
    224
    225  func NewChange(in ChangeInput) Change {
+   226      c := Change{
+   227          SHA:   in.SHA,
+   228          At:    in.At.UTC().Format(time.RFC3339),
+   229          PR:    in.PR,
+   230          Score: [2]*float64{copyOf(in.Before), copyOf(&in.After)},
+   231          Files: []FileChange{},
+   232      }
+   233      if in.Rerun != nil {
+   234          if _, err := time.Parse(time.RFC3339, in.Rerun.At); err == nil {
+   235              c.At = in.Rerun.At
+   236          }
+   237          c.Score[0] = copyOf(in.Rerun.Score[0])
+   238          if c.PR == nil {
+   239              c.PR = copyOf(in.Rerun.PR)
+   240          }
+   241          if in.Rerun.More > 0 {
+   242              for _, f := range in.Rerun.Files {
+   243                  f.Was, f.Now = copyOf(f.Was), copyOf(f.Now)
+   244                  c.Files = append(c.Files, f)
+   245              }
+   246              c.More, c.Up, c.Down, c.Added, c.Removed = in.Rerun.More, in.Rerun.Up, in.Rerun.Down, in.Rerun.Added, in.Rerun.Removed
+   247              return c
    248          }
    249      }
+   250      now := make(map[string]*[2]int64, len(in.Current))
+   251      for _, f := range in.Current {
+   252          now[f.ID()] = f.Line
+   253      }
+   254      was := map[string]FileChange{}
+   255      if in.Previous != nil {
+   256          for _, f := range in.Previous.Files {
+   257              was[f.ID()] = fileChange(f, f.Line)
+   258          }
+   259          for _, f := range in.Current {
+   260              if _, ok := was[f.ID()]; !ok {
+   261                  was[f.ID()] = fileChange(f, nil)
+   262              }
    263          }
    264      }
+   265      if in.Rerun != nil {
+   266          for _, f := range in.Rerun.Files {
+   267              was[changeID(f)] = FileChange{Path: f.Path, Unmatched: f.Unmatched, Was: f.Was}
+   268          }
    269      }
+   270      for id, f := range was {
+   271          if samePair(f.Was, now[id]) {
+   272              continue
    273          }
+   274          f.Was, f.Now = copyOf(f.Was), copyOf(now[id])
+   275          c.tally(f)
+   276          c.Files = append(c.Files, f)
    277      }
+   278      slices.SortFunc(c.Files, func(a, b FileChange) int {
+   279          return cmp.Or(
+   280              cmp.Compare(movement(b), movement(a)),
+   281              strings.Compare(a.Path, b.Path),
+   282              cmp.Compare(boolRank(a.Unmatched), boolRank(b.Unmatched)),
+   283          )
+   284      })
+   285      if len(c.Files) > MaxChangeFiles {
+   286          c.More = len(c.Files) - MaxChangeFiles
+   287          c.Files = c.Files[:MaxChangeFiles:MaxChangeFiles]
+   288      }
+   289      return c
    290  }
    291
    292  func fileChange(f SnapshotFile, was *[2]int64) FileChange {
+   293      if f.Path != nil {
+   294          return FileChange{Path: *f.Path, Was: was}
+   295      }
+   296      return FileChange{Path: f.ReportPath, Unmatched: true, Was: was}
    297  }
    298
    299  func changeID(f FileChange) string {
+   300      if f.Unmatched {
+   301          return unmatchedPrefix + f.Path
+   302      }
+   303      return f.Path
    304  }
    305
    306  func (c *Change) tally(f FileChange) {
+   307      switch {
    308      case f.Was == nil:
+   309          c.Added++
    310      case f.Now == nil:
+   311          c.Removed++
+   312      case f.Was[1] == 0 || f.Now[1] == 0:
    313      case tenths(*f.Now) > tenths(*f.Was):
+   314          c.Up++
    315      case tenths(*f.Now) < tenths(*f.Was):
+   316          c.Down++
    317      }
    318  }
    319
    320  func tenths(p [2]int64) int64 {
+   321      return roundTenths(float64(p[0]) * 100 / float64(p[1]))
+   322  }
    323
    324  func roundTenths(percent float64) int64 {
+   325      text := strconv.FormatFloat(percent, 'f', 1, 64)
+   326      n, _ := strconv.ParseInt(strings.Replace(text, ".", "", 1), 10, 64)
+   327      return n
+   328  }
    329
    330  func movement(f FileChange) int64 {
+   331      d := uncovered(f.Now) - uncovered(f.Was)
+   332      if d < 0 {
+   333          return -d
+   334      }
+   335      return d
    336  }
    337
    338  func uncovered(p *[2]int64) int64 {
+   339      if p == nil {
+   340          return 0
+   341      }
+   342      return p[1] - p[0]
    343  }
    344
    345  func boolRank(b bool) int {
+   346      if b {
+   347          return 1
+   348      }
+   349      return 0
    350  }
    351
    352  func samePair(a, b *[2]int64) bool {
+   353      if a == nil || b == nil {
+   354          return a == b
+   355      }
+   356      return *a == *b
    357  }
    358
    359  func copyOf[T any](p *T) *T {
+   360      if p == nil {
+   361          return nil
+   362      }
+   363      v := *p
+   364      return &v
    365  }
    366
    367  func AppendChange(stored []byte, c Change) ([]byte, error) {
+   368      line, err := json.Marshal(c)
+   369      if err != nil {
+   370          return nil, fmt.Errorf("report: %w", err)
+   371      }
+   372      line = append(line, '\n')
+   373      lines := slices.Collect(bytes.Lines(stored))
+   374      replace := -1
+   375      for i, l := range lines {
+   376          if sha, ok := changeSHA(l); ok && sha == c.SHA {
+   377              replace = i
+   378          }
    379      }
+   380      if replace < 0 {
+   381          out := slices.Clone(stored)
+   382          if len(out) > 0 && out[len(out)-1] != '\n' {
+   383              out = append(out, '\n')
+   384          }
+   385          return append(out, line...), nil
    386      }
+   387      out := make([]byte, 0, len(stored))
+   388      for i, l := range lines {
+   389          if i == replace {
+   390              l = line
+   391          }
+   392          out = append(out, l...)
    393      }
+   394      return out, nil
    395  }
    396
    397  func changeSHA(line []byte) (string, bool) {
+   398      var v struct {
+   399          SHA string `json:"sha"`
+   400      }
+   401      if err := json.Unmarshal(line, &v); err != nil || v.SHA == "" {
+   402          return "", false
+   403      }
+   404      return v.SHA, true
    405  }
    406
    407  func DecodeChanges(stored []byte) []Change {
+   408      var changes []Change
+   409      for line := range bytes.Lines(stored) {
+   410          var c Change
+   411          if err := json.Unmarshal(line, &c); err != nil || c.SHA == "" {
+   412              continue
    413          }
+   414          for i := range c.Files {
+   415              c.Files[i].Was = possiblePair(c.Files[i].Was)
+   416              c.Files[i].Now = possiblePair(c.Files[i].Now)
+   417          }
+   418          for _, n := range []*int{&c.More, &c.Up, &c.Down, &c.Added, &c.Removed} {
+   419              *n = max(*n, 0)
+   420          }
+   421          changes = append(changes, c)
    422      }
+   423      return changes
    424  }
    425
    426  func possiblePair(p *[2]int64) *[2]int64 {
+   427      if p == nil || p[0] < 0 || p[0] > p[1] {
+   428          return nil
+   429      }
+   430      return p
    431  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

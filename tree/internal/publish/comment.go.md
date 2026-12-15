[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `comment.go`

# `internal/publish/comment.go`

**99.6%** of statements covered: 227 of 228. 1 line not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/publish/comment.go) at `b4062a0`

## Uncovered lines

[280](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/publish/comment.go#L280)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package publish
      2
      3  import (
      4      "crypto/sha256"
      5      "encoding/hex"
      6      "fmt"
      7      "html"
      8      "net/url"
      9      "slices"
     10      "strconv"
     11      "strings"
     12
     13      "github.com/evansims/coverlint/internal/chart"
     14      "github.com/evansims/coverlint/internal/coverage"
     15      "github.com/evansims/coverlint/internal/md"
     16      "github.com/evansims/coverlint/internal/record"
     17      "github.com/evansims/coverlint/internal/report"
     18  )
     19
     20  const (
     21      Marker          = "<!-- coverlint -->"
     22      MaxCommentBytes = 60000
     23      lineAnchors     = true
     24      summaryCharts   = true
     25      maxTableRows    = 25
     26      maxDetailRows   = 200
     27      maxLinkedRanges = 8
     28      shortSHABytes   = 7
     29  )
     30
     31  type CommentInput struct {
     32      Record     *record.Record
     33      Base       *Latest
     34      History    []HistoryLine
     35      BaseBranch string
     36      HeadSHA    string
     37      PR         int
     38      Repo       string
     39      ServerURL  string
     40      RunID      int64
     41      DataSHA    string
     42      Charts     bool
     43      ReportURL  string
     44  }
     45
     46  type PushSummaryInput struct {
     47      Record    *record.Record
     48      History   []HistoryLine
     49      Branch    string
     50      ReportURL string
     51  }
     52
     53  func RenderComment(in CommentInput) string {
+    54      return renderComment(in, lineAnchors)
+    55  }
     56
     57  func pullRequestSummary(in CommentInput, charts bool) string {
+    58      in.Charts = in.Charts && charts
+    59      return strings.TrimPrefix(RenderComment(in), Marker+"\n")
+    60  }
     61
     62  func RenderPushSummary(in PushSummaryInput) string {
+    63      rec := in.Record
+    64      head := "### Coverage on " + md.Code(in.Branch) + ": " + percentText(rec.Score)
+    65      if points := trendPoints(in.History); len(points) >= 2 {
+    66          values := make([]float64, len(points))
+    67          for i, p := range points {
+    68              values[i] = p.Value
+    69          }
+    70          floor := chart.Floor(values...)
+    71          if rec.Thresholds.MinCoverage != nil {
+    72              floor = chart.Floor(append(values, *rec.Thresholds.MinCoverage)...)
+    73          }
+    74          head += fmt.Sprintf("\nLast %d commits: %s", len(points), chart.Sparkline(values, floor))
     75      }
+    76      blocks := []string{head}
+    77      if !rec.Passed {
+    78          blocks = append(blocks, failingAlert(rec))
+    79      }
+    80      blocks = append(blocks, minimumSentence(rec))
+    81      if in.ReportURL != "" {
+    82          blocks = append(blocks, reportLink(in.ReportURL))
+    83      }
+    84      return joinBlocks(blocks)
     85  }
     86
     87  func reportLink(target string) string {
+    88      return "[Coverage report](" + target + ")"
+    89  }
     90
     91  func reportURL(serverURL, repo, branch string) string {
+    92      return serverURL + "/" + escapeSegments(repo) + "/blob/" + escapeSegments(branch) + "/" + report.HomePage
+    93  }
     94
     95  func escapeSegments(p string) string {
+    96      segments := strings.Split(p, "/")
+    97      for i, segment := range segments {
+    98          segments[i] = url.PathEscape(segment)
+    99      }
+   100      return strings.Join(segments, "/")
    101  }
    102
    103  type comment struct {
    104      in         CommentInput
    105      base       *record.Record
    106      anchors    bool
    107      tableRows  int
    108      detailRows int
    109  }
    110
    111  func renderComment(in CommentInput, anchors bool) string {
+   112      c := comment{in: in, anchors: anchors, tableRows: maxTableRows, detailRows: maxDetailRows}
+   113      if in.Base != nil {
+   114          c.base = in.Base.Record
+   115      }
+   116      out := c.render()
+   117      for len(out) > MaxCommentBytes && (c.detailRows > 0 || c.tableRows > 0) {
+   118          if c.detailRows > 0 {
+   119              c.detailRows /= 2
+   120          } else {
+   121              c.tableRows /= 2
+   122          }
+   123          out = c.render()
    124      }
+   125      return out
    126  }
    127
    128  func (c *comment) render() string {
+   129      var blocks []string
+   130      if state := Assess(c.in.Record, c.in.Base); state == Clean {
+   131          blocks = append(blocks, c.cleanLine())
+   132      } else {
+   133          blocks = append(blocks, c.headline(), c.alert(state), c.status(), c.picture())
+   134          blocks = append(blocks, c.changedFiles()...)
+   135      }
+   136      blocks = append(blocks, c.details(), c.footer())
+   137      return Marker + "\n" + joinBlocks(blocks)
    138  }
    139
    140  func (c *comment) headline() string {
+   141      h := "### Coverage " + percentText(c.in.Record.Score)
+   142      if c.base != nil {
+   143          h += " " + c.comparison()
+   144      }
+   145      return h
    146  }
    147
    148  func (c *comment) comparison() string {
+   149      from := " from " + md.Code(c.in.BaseBranch)
+   150      if change := changeText(c.in.Record.Score, c.base.Score); change != "" {
+   151          return change + from
+   152      }
+   153      return "· no change" + from
    154  }
    155
    156  func (c *comment) cleanLine() string {
+   157      rec := c.in.Record
+   158      segments := []string{"**Coverage " + percentText(rec.Score) + "**"}
+   159      if c.base != nil {
+   160          segments[0] += " " + c.comparison()
+   161      }
+   162      switch {
+   163      case rec.Patch == nil:
    164      case rec.Patch.Total == 0:
+   165          segments = append(segments, "no measurable changed lines")
    166      case rec.Patch.Total == 1:
+   167          segments = append(segments, "1 changed line covered")
    168      default:
+   169          segments = append(segments, fmt.Sprintf("all %d changed lines covered", rec.Patch.Total))
    170      }
+   171      return joinNonEmpty(append(segments, minimumPhrase(rec)), " · ")
    172  }
    173
    174  func (c *comment) alert(state State) string {
+   175      rec := c.in.Record
+   176      switch {
    177      case state == Failing:
+   178          return failingAlert(rec)
    179      case rec.Patch != nil && rec.Patch.Covered < rec.Patch.Total:
+   180          return "> [!WARNING]\n> " + uncoveredSentence(rec.Patch)
    181      }
+   182      return "> [!WARNING]\n> Coverage is down " + tenthsText(tenths(c.base.Score)-tenths(rec.Score)) + " from " + md.Code(c.in.BaseBranch) + "."
    183  }
    184
    185  func uncoveredSentence(p *record.Patch) string {
+   186      missing := p.Total - p.Covered
+   187      switch {
    188      case p.Total == 1:
+   189          return "The changed line is not covered by tests."
    190      case missing == 1:
+   191          return fmt.Sprintf("1 of %d changed lines is not covered by tests.", p.Total)
    192      }
+   193      return fmt.Sprintf("%d of %d changed lines are not covered by tests.", missing, p.Total)
    194  }
    195
    196  func moreFilesText(n int) string {
+   197      if n == 1 {
+   198          return "1 more file"
+   199      }
+   200      return strconv.Itoa(n) + " more files"
    201  }
    202
    203  func failingAlert(rec *record.Record) string {
+   204      if len(rec.Violations) == 0 {
+   205          return "> [!CAUTION]\n> Coverage checks failed."
+   206      }
+   207      lines := make([]string, len(rec.Violations))
+   208      for i, v := range rec.Violations {
+   209          lines[i] = "> " + md.Code(v)
+   210      }
+   211      return "> [!CAUTION]\n" + strings.Join(lines, "\n>\n")
    212  }
    213
    214  func minimumPhrase(rec *record.Record) string {
+   215      minimum := rec.Thresholds.MinCoverage
+   216      switch {
    217      case minimum == nil:
+   218          return ""
    219      case coverage.BelowMinimum(rec.Score, *minimum):
+   220          return "below the " + percentText(*minimum) + " minimum"
    221      }
+   222      return "passes the " + percentText(*minimum) + " minimum"
    223  }
    224
    225  func minimumSentence(rec *record.Record) string {
+   226      phrase := minimumPhrase(rec)
+   227      if phrase == "" {
+   228          return ""
+   229      }
+   230      return strings.ToUpper(phrase[:1]) + phrase[1:] + "."
    231  }
    232
    233  func (c *comment) status() string {
+   234      sentences := []string{minimumSentence(c.in.Record)}
+   235      if c.base != nil {
+   236          sentences = append(sentences, md.Code(c.in.BaseBranch)+" was "+percentText(c.base.Score)+" at "+md.Code(shortSHA(c.in.Base.SHA))+".")
+   237      }
+   238      return joinNonEmpty(sentences, " ")
    239  }
    240
    241  func (c *comment) picture() string {
+   242      in := c.in
+   243      if !in.Charts || in.DataSHA == "" {
+   244          return ""
+   245      }
+   246      spec := trendSpec(in.BaseBranch, in.History, in.Record)
+   247      if len(spec.Points) < 2 {
+   248          return ""
+   249      }
+   250      images := in.ServerURL + "/" + in.Repo + "/blob/" + in.DataSHA + "/pulls/" + strconv.Itoa(in.PR) + "/"
+   251      return "<picture>\n" +
+   252          "  <source media=\"(prefers-color-scheme: dark)\" srcset=\"" + html.EscapeString(images+darkChart) + "?raw=true\">\n" +
+   253          "  <img alt=\"" + html.EscapeString(chart.AltText(spec)) + "\" src=\"" + html.EscapeString(images+lightChart) + "?raw=true\">\n" +
+   254          "</picture>"
    255  }
    256
    257  type changedRow struct {
    258      file     record.PatchFile
    259      coverage *float64
    260  }
    261
    262  func (c *comment) changedFiles() []string {
+   263      rec := c.in.Record
+   264      if rec.Patch == nil {
+   265          return nil
+   266      }
+   267      head := fileCoverage(rec.Files)
+   268      var rows []changedRow
+   269      for _, f := range rec.Patch.Files {
+   270          if f.Total > 0 {
+   271              rows = append(rows, changedRow{file: f, coverage: head[f.ReportPath]})
+   272          }
    273      }
+   274      if len(rows) == 0 {
+   275          return nil
+   276      }
+   277      slices.SortStableFunc(rows, func(a, b changedRow) int {
+   278          switch {
    279          case a.coverage == nil && b.coverage != nil:
-   280              return 1
    281          case a.coverage != nil && b.coverage == nil:
+   282              return -1
    283          case a.coverage != nil && tenths(*a.coverage) != tenths(*b.coverage):
+   284              return int(tenths(*a.coverage) - tenths(*b.coverage))
    285          }
+   286          return strings.Compare(a.file.Path, b.file.Path)
    287      })
+   288      var base map[string]*float64
+   289      header := "| File | Coverage | Changed lines not covered |\n| --- | ---: | --- |"
+   290      if c.base != nil {
+   291          base = fileCoverage(c.base.Files)
+   292          header = "| File | Coverage | Change | Changed lines not covered |\n| --- | ---: | ---: | --- |"
+   293      }
+   294      shown := rows[:min(len(rows), c.tableRows)]
+   295      var blocks []string
+   296      if len(shown) > 0 {
+   297          lines := []string{header}
+   298          for _, r := range shown {
+   299              cells := []string{md.Code(r.file.Path), coverageText(r.coverage)}
+   300              if c.base != nil {
+   301                  cells = append(cells, changeCell(r.coverage, base, r.file.ReportPath))
+   302              }
+   303              cells = append(cells, c.ranges(r.file))
+   304              lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
    305          }
+   306          blocks = append(blocks, strings.Join(lines, "\n"))
    307      }
+   308      if more := len(rows) - len(shown); more > 0 {
+   309          blocks = append(blocks, "…and "+moreFilesText(more))
+   310      }
+   311      return blocks
    312  }
    313
    314  func (c *comment) ranges(f record.PatchFile) string {
+   315      if len(f.Uncovered) == 0 {
+   316          return "none"
+   317      }
+   318      sum := sha256.Sum256([]byte(f.Path))
+   319      diff := c.in.ServerURL + "/" + c.in.Repo + "/pull/" + strconv.Itoa(c.in.PR) + "/files#diff-" + hex.EncodeToString(sum[:])
+   320      shown := f.Uncovered[:min(len(f.Uncovered), maxLinkedRanges)]
+   321      links := make([]string, 0, len(shown)+1)
+   322      for _, r := range shown {
+   323          text, anchor := strconv.Itoa(r[0]), fmt.Sprintf("R%d", r[0])
+   324          if r[1] != r[0] {
+   325              text += fmt.Sprintf("–%d", r[1])
+   326              anchor += fmt.Sprintf("-R%d", r[1])
+   327          }
+   328          if !c.anchors {
+   329              anchor = ""
+   330          }
+   331          links = append(links, "["+text+"]("+diff+anchor+")")
    332      }
+   333      if more := len(f.Uncovered) - len(shown); more > 0 {
+   334          links = append(links, fmt.Sprintf("+%d more", more))
+   335      }
+   336      return strings.Join(links, ", ")
    337  }
    338
    339  func (c *comment) details() string {
+   340      files := slices.Clone(c.in.Record.Files)
+   341      if len(files) == 0 {
+   342          return ""
+   343      }
+   344      slices.SortFunc(files, func(a, b record.File) int { return strings.Compare(a.Path, b.Path) })
+   345      prefix := commonDirectory(files)
+   346      var base map[string]*float64
+   347      summary := "1 file"
+   348      if len(files) > 1 {
+   349          summary = fmt.Sprintf("All %d files", len(files))
+   350      }
+   351      lines := []string{"<details><summary>" + summary + "</summary>", ""}
+   352      header := "| File | Coverage |\n| --- | ---: |"
+   353      if c.base != nil {
+   354          base = fileCoverage(c.base.Files)
+   355          header = "| File | Coverage | Change |\n| --- | ---: | ---: |"
+   356      }
+   357      shown := files[:min(len(files), c.detailRows)]
+   358      if len(shown) > 0 {
+   359          lines = append(lines, header)
+   360          for _, f := range shown {
+   361              pct := percent(f.Line)
+   362              cells := []string{md.Code(strings.TrimPrefix(f.Path, prefix)), coverageText(pct)}
+   363              if c.base != nil {
+   364                  cells = append(cells, changeCell(pct, base, f.Path))
+   365              }
+   366              lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
    367          }
+   368          lines = append(lines, "")
    369      }
+   370      if more := len(files) - len(shown); more > 0 {
+   371          lines = append(lines, "…and "+moreFilesText(more)+" not shown", "")
+   372      }
+   373      return strings.Join(append(lines, "</details>"), "\n")
    374  }
    375
    376  func commonDirectory(files []record.File) string {
+   377      if len(files) < 2 {
+   378          return ""
+   379      }
+   380      common := directories(files[0].Path)
+   381      for _, f := range files[1:] {
+   382          dirs := directories(f.Path)
+   383          n := 0
+   384          for n < len(common) && n < len(dirs) && common[n] == dirs[n] {
+   385              n++
+   386          }
+   387          common = common[:n]
    388      }
+   389      if len(common) == 0 {
+   390          return ""
+   391      }
+   392      return strings.Join(common, "/") + "/"
    393  }
    394
    395  func directories(path string) []string {
+   396      parts := strings.Split(path, "/")
+   397      return parts[:len(parts)-1]
+   398  }
    399
    400  func (c *comment) footer() string {
+   401      run := "[Workflow run](" + c.in.ServerURL + "/" + c.in.Repo + "/actions/runs/" + strconv.FormatInt(c.in.RunID, 10) + ")"
+   402      if c.in.ReportURL != "" {
+   403          run += " · " + reportLink(c.in.ReportURL)
+   404      }
+   405      head := md.Code(shortSHA(c.in.HeadSHA))
+   406      if c.base == nil {
+   407          return "<sub>" + head + " · " + run + " · Coverlint</sub>"
+   408      }
+   409      return "<sub>Compared " + md.Code(shortSHA(c.in.Base.SHA)) + " (" + md.Code(c.in.BaseBranch) + ") with " + head + " · " + run + " · Coverlint</sub>"
    410  }
    411
    412  func fileCoverage(files []record.File) map[string]*float64 {
+   413      byPath := make(map[string]*float64, len(files))
+   414      for _, f := range files {
+   415          byPath[f.Path] = percent(f.Line)
+   416      }
+   417      return byPath
    418  }
    419
    420  func coverageText(v *float64) string {
+   421      if v == nil {
+   422          return ""
+   423      }
+   424      return percentText(*v)
    425  }
    426
    427  func changeCell(head *float64, base map[string]*float64, path string) string {
+   428      old, found := base[path]
+   429      switch {
    430      case head == nil:
+   431          return ""
    432      case !found:
+   433          return "new file"
    434      case old == nil:
+   435          return ""
    436      }
+   437      return changeText(*head, *old)
    438  }
    439
    440  func changeText(head, base float64) string {
+   441      d := tenths(head) - tenths(base)
+   442      switch {
    443      case d < 0:
+   444          return "▼ " + tenthsText(-d)
    445      case d > 0:
+   446          return "▲ " + tenthsText(d)
    447      }
+   448      return ""
    449  }
    450
    451  func tenthsText(n int64) string {
+   452      return fmt.Sprintf("%d.%d", n/10, n%10)
+   453  }
    454
    455  func percentText(v float64) string {
+   456      return strconv.FormatFloat(v, 'f', 1, 64) + "%"
+   457  }
    458
    459  func shortSHA(sha string) string {
+   460      return sha[:min(len(sha), shortSHABytes)]
+   461  }
    462
    463  func joinBlocks(blocks []string) string {
+   464      return joinNonEmpty(blocks, "\n\n") + "\n"
+   465  }
    466
    467  func joinNonEmpty(parts []string, sep string) string {
+   468      var kept []string
+   469      for _, p := range parts {
+   470          if p != "" {
+   471              kept = append(kept, p)
+   472          }
    473      }
+   474      return strings.Join(kept, sep)
    475  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

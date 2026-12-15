[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `comment.go`

# `internal/publish/comment.go`

**99.6%** of statements covered: 227 of 228. 1 line not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/comment.go) at `bd42826`

## Uncovered lines

[279](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/comment.go#L279)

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
     14      "github.com/evansims/coverlint/internal/md"
     15      "github.com/evansims/coverlint/internal/record"
     16      "github.com/evansims/coverlint/internal/report"
     17  )
     18
     19  const (
     20      Marker          = "<!-- coverlint -->"
     21      MaxCommentBytes = 60000
     22      lineAnchors     = true
     23      summaryCharts   = true
     24      maxTableRows    = 25
     25      maxDetailRows   = 200
     26      maxLinkedRanges = 8
     27      shortSHABytes   = 7
     28  )
     29
     30  type CommentInput struct {
     31      Record     *record.Record
     32      Base       *Latest
     33      History    []HistoryLine
     34      BaseBranch string
     35      HeadSHA    string
     36      PR         int
     37      Repo       string
     38      ServerURL  string
     39      RunID      int64
     40      DataSHA    string
     41      Charts     bool
     42      ReportURL  string
     43  }
     44
     45  type PushSummaryInput struct {
     46      Record    *record.Record
     47      History   []HistoryLine
     48      Branch    string
     49      ReportURL string
     50  }
     51
     52  func RenderComment(in CommentInput) string {
+    53      return renderComment(in, lineAnchors)
+    54  }
     55
     56  func pullRequestSummary(in CommentInput, charts bool) string {
+    57      in.Charts = in.Charts && charts
+    58      return strings.TrimPrefix(RenderComment(in), Marker+"\n")
+    59  }
     60
     61  func RenderPushSummary(in PushSummaryInput) string {
+    62      rec := in.Record
+    63      head := "### Coverage on " + md.Code(in.Branch) + ": " + percentText(rec.Score)
+    64      if points := trendPoints(in.History); len(points) >= 2 {
+    65          values := make([]float64, len(points))
+    66          for i, p := range points {
+    67              values[i] = p.Value
+    68          }
+    69          floor := chart.Floor(values...)
+    70          if rec.Thresholds.MinCoverage != nil {
+    71              floor = chart.Floor(append(values, *rec.Thresholds.MinCoverage)...)
+    72          }
+    73          head += fmt.Sprintf("\nLast %d commits: %s", len(points), chart.Sparkline(values, floor))
     74      }
+    75      blocks := []string{head}
+    76      if !rec.Passed {
+    77          blocks = append(blocks, failingAlert(rec))
+    78      }
+    79      blocks = append(blocks, minimumSentence(rec))
+    80      if in.ReportURL != "" {
+    81          blocks = append(blocks, reportLink(in.ReportURL))
+    82      }
+    83      return joinBlocks(blocks)
     84  }
     85
     86  func reportLink(target string) string {
+    87      return "[Coverage report](" + target + ")"
+    88  }
     89
     90  func reportURL(serverURL, repo, branch string) string {
+    91      return serverURL + "/" + escapeSegments(repo) + "/blob/" + escapeSegments(branch) + "/" + report.HomePage
+    92  }
     93
     94  func escapeSegments(p string) string {
+    95      segments := strings.Split(p, "/")
+    96      for i, segment := range segments {
+    97          segments[i] = url.PathEscape(segment)
+    98      }
+    99      return strings.Join(segments, "/")
    100  }
    101
    102  type comment struct {
    103      in         CommentInput
    104      base       *record.Record
    105      anchors    bool
    106      tableRows  int
    107      detailRows int
    108  }
    109
    110  func renderComment(in CommentInput, anchors bool) string {
+   111      c := comment{in: in, anchors: anchors, tableRows: maxTableRows, detailRows: maxDetailRows}
+   112      if in.Base != nil {
+   113          c.base = in.Base.Record
+   114      }
+   115      out := c.render()
+   116      for len(out) > MaxCommentBytes && (c.detailRows > 0 || c.tableRows > 0) {
+   117          if c.detailRows > 0 {
+   118              c.detailRows /= 2
+   119          } else {
+   120              c.tableRows /= 2
+   121          }
+   122          out = c.render()
    123      }
+   124      return out
    125  }
    126
    127  func (c *comment) render() string {
+   128      var blocks []string
+   129      if state := Assess(c.in.Record, c.in.Base); state == Clean {
+   130          blocks = append(blocks, c.cleanLine())
+   131      } else {
+   132          blocks = append(blocks, c.headline(), c.alert(state), c.status(), c.picture())
+   133          blocks = append(blocks, c.changedFiles()...)
+   134      }
+   135      blocks = append(blocks, c.details(), c.footer())
+   136      return Marker + "\n" + joinBlocks(blocks)
    137  }
    138
    139  func (c *comment) headline() string {
+   140      h := "### Coverage " + percentText(c.in.Record.Score)
+   141      if c.base != nil {
+   142          h += " " + c.comparison()
+   143      }
+   144      return h
    145  }
    146
    147  func (c *comment) comparison() string {
+   148      from := " from " + md.Code(c.in.BaseBranch)
+   149      if change := changeText(c.in.Record.Score, c.base.Score); change != "" {
+   150          return change + from
+   151      }
+   152      return "· no change" + from
    153  }
    154
    155  func (c *comment) cleanLine() string {
+   156      rec := c.in.Record
+   157      segments := []string{"**Coverage " + percentText(rec.Score) + "**"}
+   158      if c.base != nil {
+   159          segments[0] += " " + c.comparison()
+   160      }
+   161      switch {
+   162      case rec.Patch == nil:
    163      case rec.Patch.Total == 0:
+   164          segments = append(segments, "no measurable changed lines")
    165      case rec.Patch.Total == 1:
+   166          segments = append(segments, "1 changed line covered")
    167      default:
+   168          segments = append(segments, fmt.Sprintf("all %d changed lines covered", rec.Patch.Total))
    169      }
+   170      return joinNonEmpty(append(segments, minimumPhrase(rec)), " · ")
    171  }
    172
    173  func (c *comment) alert(state State) string {
+   174      rec := c.in.Record
+   175      switch {
    176      case state == Failing:
+   177          return failingAlert(rec)
    178      case rec.Patch != nil && rec.Patch.Covered < rec.Patch.Total:
+   179          return "> [!WARNING]\n> " + uncoveredSentence(rec.Patch)
    180      }
+   181      return "> [!WARNING]\n> Coverage is down " + tenthsText(tenths(c.base.Score)-tenths(rec.Score)) + " from " + md.Code(c.in.BaseBranch) + "."
    182  }
    183
    184  func uncoveredSentence(p *record.Patch) string {
+   185      missing := p.Total - p.Covered
+   186      switch {
    187      case p.Total == 1:
+   188          return "The changed line is not covered by tests."
    189      case missing == 1:
+   190          return fmt.Sprintf("1 of %d changed lines is not covered by tests.", p.Total)
    191      }
+   192      return fmt.Sprintf("%d of %d changed lines are not covered by tests.", missing, p.Total)
    193  }
    194
    195  func moreFilesText(n int) string {
+   196      if n == 1 {
+   197          return "1 more file"
+   198      }
+   199      return strconv.Itoa(n) + " more files"
    200  }
    201
    202  func failingAlert(rec *record.Record) string {
+   203      if len(rec.Violations) == 0 {
+   204          return "> [!CAUTION]\n> Coverage checks failed."
+   205      }
+   206      lines := make([]string, len(rec.Violations))
+   207      for i, v := range rec.Violations {
+   208          lines[i] = "> " + md.Code(v)
+   209      }
+   210      return "> [!CAUTION]\n" + strings.Join(lines, "\n>\n")
    211  }
    212
    213  func minimumPhrase(rec *record.Record) string {
+   214      minimum := rec.Thresholds.MinCoverage
+   215      switch {
    216      case minimum == nil:
+   217          return ""
    218      case rec.Score < *minimum:
+   219          return "below the " + percentText(*minimum) + " minimum"
    220      }
+   221      return "passes the " + percentText(*minimum) + " minimum"
    222  }
    223
    224  func minimumSentence(rec *record.Record) string {
+   225      phrase := minimumPhrase(rec)
+   226      if phrase == "" {
+   227          return ""
+   228      }
+   229      return strings.ToUpper(phrase[:1]) + phrase[1:] + "."
    230  }
    231
    232  func (c *comment) status() string {
+   233      sentences := []string{minimumSentence(c.in.Record)}
+   234      if c.base != nil {
+   235          sentences = append(sentences, md.Code(c.in.BaseBranch)+" was "+percentText(c.base.Score)+" at "+md.Code(shortSHA(c.in.Base.SHA))+".")
+   236      }
+   237      return joinNonEmpty(sentences, " ")
    238  }
    239
    240  func (c *comment) picture() string {
+   241      in := c.in
+   242      if !in.Charts || in.DataSHA == "" {
+   243          return ""
+   244      }
+   245      spec := trendSpec(in.BaseBranch, in.History, in.Record)
+   246      if len(spec.Points) < 2 {
+   247          return ""
+   248      }
+   249      images := in.ServerURL + "/" + in.Repo + "/blob/" + in.DataSHA + "/pulls/" + strconv.Itoa(in.PR) + "/"
+   250      return "<picture>\n" +
+   251          "  <source media=\"(prefers-color-scheme: dark)\" srcset=\"" + html.EscapeString(images+darkChart) + "?raw=true\">\n" +
+   252          "  <img alt=\"" + html.EscapeString(chart.AltText(spec)) + "\" src=\"" + html.EscapeString(images+lightChart) + "?raw=true\">\n" +
+   253          "</picture>"
    254  }
    255
    256  type changedRow struct {
    257      file     record.PatchFile
    258      coverage *float64
    259  }
    260
    261  func (c *comment) changedFiles() []string {
+   262      rec := c.in.Record
+   263      if rec.Patch == nil {
+   264          return nil
+   265      }
+   266      head := fileCoverage(rec.Files)
+   267      var rows []changedRow
+   268      for _, f := range rec.Patch.Files {
+   269          if f.Total > 0 {
+   270              rows = append(rows, changedRow{file: f, coverage: head[f.ReportPath]})
+   271          }
    272      }
+   273      if len(rows) == 0 {
+   274          return nil
+   275      }
+   276      slices.SortStableFunc(rows, func(a, b changedRow) int {
+   277          switch {
    278          case a.coverage == nil && b.coverage != nil:
-   279              return 1
    280          case a.coverage != nil && b.coverage == nil:
+   281              return -1
    282          case a.coverage != nil && tenths(*a.coverage) != tenths(*b.coverage):
+   283              return int(tenths(*a.coverage) - tenths(*b.coverage))
    284          }
+   285          return strings.Compare(a.file.Path, b.file.Path)
    286      })
+   287      var base map[string]*float64
+   288      header := "| File | Coverage | Changed lines not covered |\n| --- | ---: | --- |"
+   289      if c.base != nil {
+   290          base = fileCoverage(c.base.Files)
+   291          header = "| File | Coverage | Change | Changed lines not covered |\n| --- | ---: | ---: | --- |"
+   292      }
+   293      shown := rows[:min(len(rows), c.tableRows)]
+   294      var blocks []string
+   295      if len(shown) > 0 {
+   296          lines := []string{header}
+   297          for _, r := range shown {
+   298              cells := []string{md.Code(r.file.Path), coverageText(r.coverage)}
+   299              if c.base != nil {
+   300                  cells = append(cells, changeCell(r.coverage, base, r.file.ReportPath))
+   301              }
+   302              cells = append(cells, c.ranges(r.file))
+   303              lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
    304          }
+   305          blocks = append(blocks, strings.Join(lines, "\n"))
    306      }
+   307      if more := len(rows) - len(shown); more > 0 {
+   308          blocks = append(blocks, "…and "+moreFilesText(more))
+   309      }
+   310      return blocks
    311  }
    312
    313  func (c *comment) ranges(f record.PatchFile) string {
+   314      if len(f.Uncovered) == 0 {
+   315          return "none"
+   316      }
+   317      sum := sha256.Sum256([]byte(f.Path))
+   318      diff := c.in.ServerURL + "/" + c.in.Repo + "/pull/" + strconv.Itoa(c.in.PR) + "/files#diff-" + hex.EncodeToString(sum[:])
+   319      shown := f.Uncovered[:min(len(f.Uncovered), maxLinkedRanges)]
+   320      links := make([]string, 0, len(shown)+1)
+   321      for _, r := range shown {
+   322          text, anchor := strconv.Itoa(r[0]), fmt.Sprintf("R%d", r[0])
+   323          if r[1] != r[0] {
+   324              text += fmt.Sprintf("–%d", r[1])
+   325              anchor += fmt.Sprintf("-R%d", r[1])
+   326          }
+   327          if !c.anchors {
+   328              anchor = ""
+   329          }
+   330          links = append(links, "["+text+"]("+diff+anchor+")")
    331      }
+   332      if more := len(f.Uncovered) - len(shown); more > 0 {
+   333          links = append(links, fmt.Sprintf("+%d more", more))
+   334      }
+   335      return strings.Join(links, ", ")
    336  }
    337
    338  func (c *comment) details() string {
+   339      files := slices.Clone(c.in.Record.Files)
+   340      if len(files) == 0 {
+   341          return ""
+   342      }
+   343      slices.SortFunc(files, func(a, b record.File) int { return strings.Compare(a.Path, b.Path) })
+   344      prefix := commonDirectory(files)
+   345      var base map[string]*float64
+   346      summary := "1 file"
+   347      if len(files) > 1 {
+   348          summary = fmt.Sprintf("All %d files", len(files))
+   349      }
+   350      lines := []string{"<details><summary>" + summary + "</summary>", ""}
+   351      header := "| File | Coverage |\n| --- | ---: |"
+   352      if c.base != nil {
+   353          base = fileCoverage(c.base.Files)
+   354          header = "| File | Coverage | Change |\n| --- | ---: | ---: |"
+   355      }
+   356      shown := files[:min(len(files), c.detailRows)]
+   357      if len(shown) > 0 {
+   358          lines = append(lines, header)
+   359          for _, f := range shown {
+   360              pct := percent(f.Line)
+   361              cells := []string{md.Code(strings.TrimPrefix(f.Path, prefix)), coverageText(pct)}
+   362              if c.base != nil {
+   363                  cells = append(cells, changeCell(pct, base, f.Path))
+   364              }
+   365              lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
    366          }
+   367          lines = append(lines, "")
    368      }
+   369      if more := len(files) - len(shown); more > 0 {
+   370          lines = append(lines, "…and "+moreFilesText(more)+" not shown", "")
+   371      }
+   372      return strings.Join(append(lines, "</details>"), "\n")
    373  }
    374
    375  func commonDirectory(files []record.File) string {
+   376      if len(files) < 2 {
+   377          return ""
+   378      }
+   379      common := directories(files[0].Path)
+   380      for _, f := range files[1:] {
+   381          dirs := directories(f.Path)
+   382          n := 0
+   383          for n < len(common) && n < len(dirs) && common[n] == dirs[n] {
+   384              n++
+   385          }
+   386          common = common[:n]
    387      }
+   388      if len(common) == 0 {
+   389          return ""
+   390      }
+   391      return strings.Join(common, "/") + "/"
    392  }
    393
    394  func directories(path string) []string {
+   395      parts := strings.Split(path, "/")
+   396      return parts[:len(parts)-1]
+   397  }
    398
    399  func (c *comment) footer() string {
+   400      run := "[Workflow run](" + c.in.ServerURL + "/" + c.in.Repo + "/actions/runs/" + strconv.FormatInt(c.in.RunID, 10) + ")"
+   401      if c.in.ReportURL != "" {
+   402          run += " · " + reportLink(c.in.ReportURL)
+   403      }
+   404      head := md.Code(shortSHA(c.in.HeadSHA))
+   405      if c.base == nil {
+   406          return "<sub>" + head + " · " + run + " · Coverlint</sub>"
+   407      }
+   408      return "<sub>Compared " + md.Code(shortSHA(c.in.Base.SHA)) + " (" + md.Code(c.in.BaseBranch) + ") with " + head + " · " + run + " · Coverlint</sub>"
    409  }
    410
    411  func fileCoverage(files []record.File) map[string]*float64 {
+   412      byPath := make(map[string]*float64, len(files))
+   413      for _, f := range files {
+   414          byPath[f.Path] = percent(f.Line)
+   415      }
+   416      return byPath
    417  }
    418
    419  func coverageText(v *float64) string {
+   420      if v == nil {
+   421          return ""
+   422      }
+   423      return percentText(*v)
    424  }
    425
    426  func changeCell(head *float64, base map[string]*float64, path string) string {
+   427      old, found := base[path]
+   428      switch {
    429      case head == nil:
+   430          return ""
    431      case !found:
+   432          return "new file"
    433      case old == nil:
+   434          return ""
    435      }
+   436      return changeText(*head, *old)
    437  }
    438
    439  func changeText(head, base float64) string {
+   440      d := tenths(head) - tenths(base)
+   441      switch {
    442      case d < 0:
+   443          return "▼ " + tenthsText(-d)
    444      case d > 0:
+   445          return "▲ " + tenthsText(d)
    446      }
+   447      return ""
    448  }
    449
    450  func tenthsText(n int64) string {
+   451      return fmt.Sprintf("%d.%d", n/10, n%10)
+   452  }
    453
    454  func percentText(v float64) string {
+   455      return strconv.FormatFloat(v, 'f', 1, 64) + "%"
+   456  }
    457
    458  func shortSHA(sha string) string {
+   459      return sha[:min(len(sha), shortSHABytes)]
+   460  }
    461
    462  func joinBlocks(blocks []string) string {
+   463      return joinNonEmpty(blocks, "\n\n") + "\n"
+   464  }
    465
    466  func joinNonEmpty(parts []string, sep string) string {
+   467      var kept []string
+   468      for _, p := range parts {
+   469          if p != "" {
+   470              kept = append(kept, p)
+   471          }
    472      }
+   473      return strings.Join(kept, sep)
    474  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

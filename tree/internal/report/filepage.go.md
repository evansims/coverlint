[evansims/coverlint](../../../README.md) / [internal](../README.md) / [report](README.md) / `filepage.go`

# `internal/report/filepage.go`

**100.0%** of statements covered: 173 of 173.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/filepage.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package report
      2
      3  import (
      4      "bytes"
      5      "fmt"
      6      "net/url"
      7      "strconv"
      8      "strings"
      9      "time"
     10      "unicode"
     11      "unicode/utf8"
     12
     13      "github.com/evansims/coverlint/internal/lines"
     14      "github.com/evansims/coverlint/internal/md"
     15  )
     16
     17  const (
     18      MaxSourceLines = 10000
     19      MaxPageBytes   = 400_000
     20      MaxLineRunes   = 1000
     21      MaxRangeLinks  = 200
     22      HistoryRows    = 20
     23      TabWidth       = 4
     24  )
     25
     26  const (
     27      shortSHALen      = 7
     28      lfsPointerPrefix = "version https://git-lfs.github.com/spec/v1"
     29      legendGo         = "Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements."
     30      legendLines      = "Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines are not executable."
     31      legendCounts     = " The column after the line number is how many times the line ran."
     32      pastEndText      = "The line data does not fit this file, so the report was probably not made from this commit. No lines are marked."
     33      emptyText        = "This file is empty."
     34      tooManyLinesText = "This file has more than 10,000 lines, so its source is not shown."
     35      tooLargeText     = "This file's page would be too large, so its source is not shown."
     36      notTextText      = "This file is not text, so its source is not shown."
     37      lfsText          = "This file is stored with Git LFS, so its source is not shown."
     38      noTotalsText     = "No totals were reported for this file."
     39      historyHeader    = "## History\n\n| Date | Change | Coverage | Pull request |\n| :--- | ---: | ---: | :--- |"
     40  )
     41
     42  var byteOrderMark = []byte("\xef\xbb\xbf")
     43
     44  type Site struct {
     45      Repo      string
     46      ServerURL string
     47      Branch    string
     48  }
     49
     50  type HistoryRow struct {
     51      At  string
     52      SHA string
     53      PR  *PullRequest
     54      Was *[2]int64
     55      Now *[2]int64
     56  }
     57
     58  type FilePage struct {
     59      Site     Site
     60      Path     string
     61      PagePath string
     62      SHA      string
     63      Kind     string
     64      Line     *[2]int64
     65      Lines    *lines.File
     66      Source   []byte
     67      Skipped  string
     68      History  []HistoryRow
     69  }
     70
     71  func RenderFile(p FilePage) []byte {
+    72      src, note := sourceLines(p)
+    73      fits := p.Lines == nil || src == nil || int64(len(src)) >= p.Lines.End()
+    74      head := []string{
+    75          breadcrumb(p.Site, p.PagePath, p.Path),
+    76          "# " + md.Span(p.Path),
+    77          headline(p),
+    78          "[View on GitHub](" + blobURL(p.Site, p.SHA, p.Path) + ") at " + md.Span(shortSHA(p.SHA)),
+    79          uncoveredSection(p, fits),
+    80          historySection(p.Site, p.History),
+    81      }
+    82      page := joinBlocks(append(head, sourceSection(p, src, note, fits), pageFooter))
+    83      if len(page) > MaxPageBytes && p.Lines != nil && note == "" && len(src) > 0 {
+    84          page = joinBlocks(append(head, "## Source\n\n"+tooLargeText, pageFooter))
+    85      }
+    86      return []byte(page)
     87  }
     88
     89  func DirPage(dir string) string {
+    90      if dir == "" {
+    91          return HomePage
+    92      }
+    93      return "tree/" + dir + "/README.md"
     94  }
     95
     96  func relLink(fromPage, toPage string) string {
+    97      from := strings.Split(fromPage, "/")
+    98      from = from[:len(from)-1]
+    99      to := strings.Split(toPage, "/")
+   100      i := 0
+   101      for i < len(from) && i < len(to)-1 && from[i] == to[i] {
+   102          i++
+   103      }
+   104      segments := make([]string, 0, len(from)-i+len(to)-i)
+   105      for range from[i:] {
+   106          segments = append(segments, "..")
+   107      }
+   108      for _, s := range to[i:] {
+   109          segments = append(segments, escapeSegment(s))
+   110      }
+   111      return strings.Join(segments, "/")
    112  }
    113
    114  func blobURL(s Site, sha, path string) string {
+   115      segments := strings.Split(path, "/")
+   116      for i, seg := range segments {
+   117          segments[i] = escapeSegment(seg)
+   118      }
+   119      return s.ServerURL + "/" + s.Repo + "/blob/" + sha + "/" + strings.Join(segments, "/")
    120  }
    121
    122  var segmentSafe = strings.NewReplacer("&", "%26", ":", "%3A")
    123
    124  func escapeSegment(s string) string {
+   125      return segmentSafe.Replace(url.PathEscape(s))
+   126  }
    127
    128  func breadcrumb(s Site, page, path string) string {
+   129      dirs := strings.Split(path, "/")
+   130      name := dirs[len(dirs)-1]
+   131      dirs = dirs[:len(dirs)-1]
+   132      parts := []string{"[" + md.Text(s.Repo) + "](" + relLink(page, DirPage("")) + ")"}
+   133      for i, dir := range dirs {
+   134          parts = append(parts, "["+md.Text(dir)+"]("+relLink(page, DirPage(strings.Join(dirs[:i+1], "/")))+")")
+   135      }
+   136      return strings.Join(append(parts, md.Span(name)), " / ")
    137  }
    138
    139  func headline(p FilePage) string {
+   140      pct, ok := percentTenths(p.Line)
+   141      if !ok {
+   142          return noTotalsText
+   143      }
+   144      text := "**" + percentText(pct) + "**"
+   145      tally := countText(p.Line[0]) + " of " + countText(p.Line[1]) + "."
+   146      switch {
    147      case p.Lines != nil && p.Kind == lines.KindGo:
+   148          text += " of statements covered: " + tally
+   149          switch n := p.Lines.UncoveredLines(); n {
+   150          case 0:
    151          case 1:
+   152              text += " 1 line not covered."
    153          default:
+   154              text += " " + countText(n) + " lines not covered."
    155          }
+   156          return text
    157      case p.Lines != nil && p.Kind == lines.KindLines:
+   158          return text + " of lines covered: " + tally
    159      }
+   160      return text + " covered: " + tally
    161  }
    162
    163  func uncoveredSection(p FilePage, fits bool) string {
+   164      if p.Lines == nil {
+   165          return ""
+   166      }
+   167      if !fits {
+   168          return pastEndText
+   169      }
+   170      ranges := p.Lines.Uncovered()
+   171      if len(ranges) == 0 {
+   172          return "## Uncovered lines\n\nNone."
+   173      }
+   174      base := blobURL(p.Site, p.SHA, p.Path)
+   175      links := make([]string, 0, min(len(ranges), MaxRangeLinks))
+   176      for _, r := range ranges[:min(len(ranges), MaxRangeLinks)] {
+   177          label, anchor := strconv.FormatInt(r[0], 10), "#L"+strconv.FormatInt(r[0], 10)
+   178          if r[1] != r[0] {
+   179              label += "-" + strconv.FormatInt(r[1], 10)
+   180              anchor += "-L" + strconv.FormatInt(r[1], 10)
+   181          }
+   182          links = append(links, "["+label+"]("+base+anchor+")")
    183      }
+   184      text := strings.Join(links, ", ")
+   185      if more := len(ranges) - len(links); more > 0 {
+   186          text += " and " + countText(int64(more)) + " more"
+   187      }
+   188      return "## Uncovered lines\n\n" + text
    189  }
    190
    191  func historySection(s Site, rows []HistoryRow) string {
+   192      if len(rows) == 0 {
+   193          return ""
+   194      }
+   195      out := []string{historyHeader}
+   196      for _, r := range rows[:min(len(rows), HistoryRows)] {
+   197          out = append(out, historyRow(s, r))
+   198      }
+   199      return strings.Join(out, "\n")
    200  }
    201
    202  func historyDate(at string) string {
+   203      if _, err := time.Parse(time.RFC3339, at); err != nil {
+   204          return ""
+   205      }
+   206      return at[:10]
    207  }
    208
    209  func historyRow(s Site, r HistoryRow) string {
+   210      date := historyDate(r.At)
+   211      coverage := ""
+   212      if now, ok := percentTenths(r.Now); ok {
+   213          coverage = percentText(now)
+   214      }
+   215      pr, ok := pullLink(s, r.PR)
+   216      if !ok {
+   217          pr = "direct push " + commitLink(s, r.SHA, md.Code)
+   218      }
+   219      return "| " + date + " | " + movementText(r.Was, r.Now) + " | " + coverage + " | " + pr + " |"
    220  }
    221
    222  func sourceLines(p FilePage) ([]string, string) {
+   223      if p.Source == nil {
+   224          return nil, p.Skipped
+   225      }
+   226      b := bytes.TrimPrefix(p.Source, byteOrderMark)
+   227      switch {
    228      case bytes.HasPrefix(b, []byte(lfsPointerPrefix)):
+   229          return nil, lfsText
    230      case !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0:
+   231          return nil, notTextText
    232      case len(b) == 0:
+   233          return []string{}, ""
    234      }
+   235      text := string(b)
+   236      terminated := strings.HasSuffix(text, "\n")
+   237      src := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
+   238      for i := range src {
+   239          if terminated || i < len(src)-1 {
+   240              src[i] = strings.TrimSuffix(src[i], "\r")
+   241          }
    242      }
+   243      if len(src) > MaxSourceLines {
+   244          return src, tooManyLinesText
+   245      }
+   246      return src, ""
    247  }
    248
    249  func sourceSection(p FilePage, src []string, note string, fits bool) string {
+   250      switch {
    251      case p.Lines == nil:
+   252          return ""
    253      case note != "":
+   254          return "## Source\n\n" + note
    255      case src == nil:
+   256          return ""
    257      case len(src) == 0:
+   258          return "## Source\n\n" + emptyText
    259      case !fits:
+   260          return "## Source\n\n" + sourceBlock(nil, src)
    261      }
+   262      legend := legendLines
+   263      if p.Kind == lines.KindGo {
+   264          legend = legendGo
+   265      }
+   266      if p.Lines.Counts {
+   267          legend += legendCounts
+   268      }
+   269      return "## Source\n\n" + legend + "\n\n" + sourceBlock(p.Lines, src)
    270  }
    271
    272  func sourceBlock(f *lines.File, src []string) string {
+   273      var b strings.Builder
+   274      b.WriteString("```diff\n")
+   275      for i, text := range src {
+   276          n := int64(i + 1)
+   277          sign, count := " ", ""
+   278          if f != nil {
+   279              if c, ok := f.At(n); ok && c > 0 {
+   280                  sign, count = "+", strconv.FormatInt(c, 10)+"x"
+   281              } else if ok {
+   282                  sign = "-"
+   283              }
    284          }
+   285          line := fmt.Sprintf("%s %5d", sign, n)
+   286          if f != nil && f.Counts {
+   287              line += fmt.Sprintf(" %6s", count)
+   288          }
+   289          b.WriteString(strings.TrimRight(line+"  "+sourceText(text), " "))
+   290          b.WriteByte('\n')
    291      }
+   292      b.WriteString("```")
+   293      return b.String()
    294  }
    295
    296  func sourceText(s string) string {
+   297      var b strings.Builder
+   298      col := 0
+   299      for _, r := range s {
+   300          if col >= MaxLineRunes {
+   301              return b.String() + "…"
+   302          }
+   303          switch {
    304          case r == '\t':
+   305              b.WriteByte(' ')
+   306              col++
+   307              for col%TabWidth != 0 {
+   308                  b.WriteByte(' ')
+   309                  col++
+   310              }
    311          case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029':
+   312              b.WriteRune(utf8.RuneError)
+   313              col++
    314          default:
+   315              b.WriteRune(r)
+   316              col++
    317          }
    318      }
+   319      return b.String()
    320  }
    321
    322  func movementText(was, now *[2]int64) string {
+   323      before, beforeOK := percentTenths(was)
+   324      after, afterOK := percentTenths(now)
+   325      switch {
    326      case was == nil:
+   327          return "added"
    328      case now == nil:
+   329          return "removed"
    330      case beforeOK && afterOK:
+   331          return changeText(after - before)
    332      }
+   333      return ""
    334  }
    335
    336  func percentTenths(v *[2]int64) (int64, bool) {
+   337      if v == nil || v[1] <= 0 {
+   338          return 0, false
+   339      }
+   340      return tenths(*v), true
    341  }
    342
    343  func percentText(n int64) string {
+   344      return tenthsText(n) + "%"
+   345  }
    346
    347  func tenthsText(n int64) string {
+   348      return strconv.FormatFloat(float64(n)/10, 'f', 1, 64)
+   349  }
    350
    351  func changeText(d int64) string {
+   352      switch {
    353      case d > 0:
+   354          return "▲ " + tenthsText(d)
    355      case d < 0:
+   356          return "▼ " + tenthsText(-d)
    357      }
+   358      return "no change"
    359  }
    360
    361  func countText(n int64) string {
+   362      digits := strconv.FormatInt(n, 10)
+   363      var b strings.Builder
+   364      for i, d := range digits {
+   365          if i > 0 && (len(digits)-i)%3 == 0 {
+   366              b.WriteByte(',')
+   367          }
+   368          b.WriteRune(d)
    369      }
+   370      return b.String()
    371  }
    372
    373  func shortSHA(sha string) string {
+   374      return sha[:min(len(sha), shortSHALen)]
+   375  }
    376
    377  func joinBlocks(blocks []string) string {
+   378      kept := make([]string, 0, len(blocks))
+   379      for _, b := range blocks {
+   380          if b != "" {
+   381              kept = append(kept, b)
+   382          }
    383      }
+   384      return strings.Join(kept, "\n\n") + "\n"
    385  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

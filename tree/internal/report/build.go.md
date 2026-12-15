[evansims/coverlint](../../../README.md) / [internal](../README.md) / [report](README.md) / `build.go`

# `internal/report/build.go`

**99.7%** of statements covered: 322 of 323. 1 line not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/build.go) at `bd42826`

## Uncovered lines

[558](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/build.go#L558)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package report
      2
      3  import (
      4      "cmp"
      5      "crypto/sha256"
      6      "encoding/binary"
      7      "encoding/hex"
      8      "errors"
      9      "fmt"
     10      "hash"
     11      "maps"
     12      "path"
     13      "slices"
     14      "strings"
     15      "time"
     16
     17      "github.com/evansims/coverlint/internal/chart"
     18      "github.com/evansims/coverlint/internal/lines"
     19      "github.com/evansims/coverlint/internal/record"
     20      "github.com/evansims/coverlint/internal/source"
     21  )
     22
     23  const (
     24      pageFormat     = 1
     25      maxModules     = 500
     26      maxModuleBytes = 1 << 20
     27      largeBlobText  = "This file is larger than 400,000 bytes, so its source is not shown."
     28  )
     29
     30  var ErrSource = errors.New("report: the pushed commit could not be read")
     31
     32  var (
     33      errUnasked   = errors.New("the repository sent an object that was not asked for")
     34      errShortRead = errors.New("the repository stopped before sending every object asked for")
     35  )
     36
     37  type Source interface {
     38      Files() ([]source.Entry, error)
     39      Read(oids []string, visit func(oid string, data []byte) error) error
     40  }
     41
     42  type Sink interface {
     43      Exists(path string) bool
     44      Write(path string, data []byte) error
     45  }
     46
     47  type Input struct {
     48      Site       Site
     49      SHA        string
     50      At         time.Time
     51      Record     *record.Record
     52      Lines      *lines.Data
     53      Status     []string
     54      Points     []chart.Point
     55      PR         *PullRequest
     56      Before     *float64
     57      Previous   *Snapshot
     58      Comparable bool
     59      Changes    []byte
     60      Source     Source
     61  }
     62
     63  type Result struct {
     64      Snapshot []byte
     65      Changes  []byte
     66      Paths    []string
     67      Warnings []string
     68  }
     69
     70  type plannedPage struct {
     71      file    *SnapshotFile
     72      path    string
     73      page    string
     74      entry   source.Entry
     75      lines   *lines.File
     76      read    bool
     77      skipped string
     78      history []HistoryRow
     79      write   bool
     80  }
     81
     82  type dirSummary struct {
     83      row  Row
     84      rows []Row
     85  }
     86
     87  type builder struct {
     88      in        Input
     89      out       Sink
     90      lines     map[string]*lines.File
     91      files     []SnapshotFile
     92      changes   []Change
     93      pagePaths map[string]string
     94      pages     []*plannedPage
     95      paths     []string
     96  }
     97
     98  func Build(in Input, out Sink) (Result, error) {
+    99      entries, err := in.Source.Files()
+   100      if err != nil {
+   101          return Result{}, sourceError(err)
+   102      }
+   103      tree := treeEntries(entries)
+   104      modules, warnings, err := readModules(in.Source, tree)
+   105      if err != nil {
+   106          return Result{}, err
+   107      }
+   108      b := &builder{in: in, out: out, lines: lineFiles(in.Lines)}
+   109      b.mapFiles(tree, modules)
+   110      changes, err := b.recordChange()
+   111      if err != nil {
+   112          return Result{}, err
+   113      }
+   114      if n := b.planPages(tree); n == 1 {
+   115          warnings = append(warnings, "1 file has a name too long for a page, so it is listed without one")
+   116      } else if n > 1 {
+   117          warnings = append(warnings, fmt.Sprintf("%d files have names too long for a page, so they are listed without one", n))
+   118      }
+   119      if err := b.writeFilePages(); err != nil {
+   120          return Result{}, err
+   121      }
+   122      if err := b.writeIndexes(); err != nil {
+   123          return Result{}, err
+   124      }
+   125      snapshot := Snapshot{SHA: in.SHA, At: in.At.UTC().Format(time.RFC3339), Files: b.files}
+   126      slices.Sort(b.paths)
+   127      return Result{Snapshot: snapshot.Encode(), Changes: changes, Paths: b.paths, Warnings: warnings}, nil
    128  }
    129
    130  func sourceError(err error) error {
+   131      return fmt.Errorf("%w: %w", ErrSource, err)
+   132  }
    133
    134  func treeEntries(entries []source.Entry) []source.Entry {
+   135      sorted := slices.Clone(entries)
+   136      slices.SortStableFunc(sorted, func(a, b source.Entry) int { return strings.Compare(a.Path, b.Path) })
+   137      sorted = slices.CompactFunc(sorted, func(a, b source.Entry) bool { return a.Path == b.Path })
+   138      return slices.DeleteFunc(sorted, func(e source.Entry) bool { return record.CheckRepoPath(e.Path) != nil })
    139  }
    140
    141  func readModules(src Source, tree []source.Entry) ([]Module, []string, error) {
+   142      var gomods []source.Entry
+   143      for _, e := range tree {
+   144          if path.Base(e.Path) == "go.mod" {
+   145              gomods = append(gomods, e)
+   146          }
    147      }
+   148      slices.SortStableFunc(gomods, func(a, b source.Entry) int {
+   149          return cmp.Or(cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")), strings.Compare(a.Path, b.Path))
+   150      })
+   151      var warnings []string
+   152      if len(gomods) > maxModules {
+   153          warnings = append(warnings, fmt.Sprintf("The pushed commit has %d go.mod files, so only the %d nearest the root were read to match Go files to the repository", len(gomods), maxModules))
+   154          gomods = gomods[:maxModules]
+   155      }
+   156      kept := len(gomods)
+   157      gomods = slices.DeleteFunc(gomods, func(e source.Entry) bool { return e.Size > maxModuleBytes })
+   158      switch skipped := kept - len(gomods); {
    159      case skipped == 1:
+   160          warnings = append(warnings, "1 go.mod file is larger than 1 MiB and was not read, so its Go files may not be matched")
    161      case skipped > 1:
+   162          warnings = append(warnings, fmt.Sprintf("%d go.mod files are larger than 1 MiB and were not read, so their Go files may not be matched", skipped))
    163      }
+   164      if len(gomods) == 0 {
+   165          return nil, warnings, nil
+   166      }
+   167      oids := make([]string, len(gomods))
+   168      for i, e := range gomods {
+   169          oids[i] = e.OID
+   170      }
+   171      var modules []Module
+   172      next := 0
+   173      err := src.Read(oids, func(oid string, data []byte) error {
+   174          if next >= len(gomods) || oid != gomods[next].OID {
+   175              return errUnasked
+   176          }
+   177          e := gomods[next]
+   178          next++
+   179          if module, ok := ParseModule(data); ok {
+   180              dir := path.Dir(e.Path)
+   181              if dir == "." {
+   182                  dir = ""
+   183              }
+   184              modules = append(modules, Module{Dir: dir, Path: module})
    185          }
+   186          return nil
    187      })
+   188      if err == nil && next < len(gomods) {
+   189          err = errShortRead
+   190      }
+   191      if err != nil {
+   192          return nil, nil, sourceError(err)
+   193      }
+   194      return modules, warnings, nil
    195  }
    196
    197  func lineFiles(data *lines.Data) map[string]*lines.File {
+   198      if data == nil {
+   199          return map[string]*lines.File{}
+   200      }
+   201      byPath := make(map[string]*lines.File, len(data.Files))
+   202      for i := range data.Files {
+   203          byPath[data.Files[i].Path] = &data.Files[i]
+   204      }
+   205      return byPath
    206  }
    207
    208  func (b *builder) mapFiles(tree []source.Entry, modules []Module) {
+   209      files := b.in.Record.Files
+   210      entries := make([]Entry, len(files))
+   211      for i, f := range files {
+   212          entries[i] = Entry{ReportPath: f.Path}
+   213          if lf, ok := b.lines[f.Path]; ok {
+   214              entries[i].Kind = lf.Kind
+   215          }
    216      }
+   217      paths := make([]string, len(tree))
+   218      for i, e := range tree {
+   219          paths[i] = e.Path
+   220      }
+   221      workDir := ""
+   222      if b.in.Lines != nil {
+   223          workDir = b.in.Lines.WorkingDirectory
+   224      }
+   225      mapped := MapPaths(entries, workDir, paths, modules)
+   226      b.files = make([]SnapshotFile, len(files))
+   227      for i, f := range files {
+   228          b.files[i] = SnapshotFile{ReportPath: f.Path, Kind: entries[i].Kind}
+   229          if mapped[i] != "" {
+   230              b.files[i].Path = &mapped[i]
+   231          }
+   232          if f.Line != nil {
+   233              b.files[i].Line = &[2]int64{f.Line.Hit, f.Line.Total}
+   234          }
    235      }
    236  }
    237
    238  func (b *builder) recordChange() ([]byte, error) {
+   239      var rerun *Change
+   240      stored := DecodeChanges(b.in.Changes)
+   241      for i := range stored {
+   242          if stored[i].SHA == b.in.SHA {
+   243              rerun = &stored[i]
+   244          }
    245      }
+   246      var previous *Snapshot
+   247      if b.in.Comparable || rerun != nil {
+   248          previous = b.in.Previous
+   249      }
+   250      c := NewChange(ChangeInput{
+   251          SHA: b.in.SHA, At: b.in.At, PR: b.in.PR, Before: b.in.Before, After: b.in.Record.Score,
+   252          Previous: previous, Current: b.files, Rerun: rerun,
+   253      })
+   254      changes, err := AppendChange(b.in.Changes, c)
+   255      if err != nil {
+   256          return nil, err
+   257      }
+   258      b.changes = DecodeChanges(changes)
+   259      slices.Reverse(b.changes)
+   260      return changes, nil
    261  }
    262
    263  func (b *builder) planPages(tree []source.Entry) int {
+   264      blobs := make(map[string]source.Entry, len(tree))
+   265      for _, e := range tree {
+   266          blobs[e.Path] = e
+   267      }
+   268      var matched []string
+   269      for _, f := range b.files {
+   270          if f.Path != nil {
+   271              matched = append(matched, *f.Path)
+   272          }
    273      }
+   274      b.pagePaths = PagePaths(matched)
+   275      history := b.histories()
+   276      previous := map[string]PageState{}
+   277      if b.in.Previous != nil {
+   278          for _, f := range b.in.Previous.Files {
+   279              if f.Page != nil {
+   280                  previous[f.ID()] = *f.Page
+   281              }
    282          }
    283      }
+   284      pageless := 0
+   285      for i := range b.files {
+   286          f := &b.files[i]
+   287          if f.Path == nil {
+   288              continue
    289          }
+   290          page, ok := b.pagePaths[*f.Path]
+   291          if !ok {
+   292              pageless++
+   293              continue
    294          }
+   295          p := &plannedPage{file: f, path: *f.Path, page: page, entry: blobs[*f.Path], lines: b.lines[f.ReportPath], history: history[*f.Path]}
+   296          if p.lines != nil {
+   297              p.read = p.entry.Size <= MaxPageBytes
+   298              if !p.read {
+   299                  p.skipped = largeBlobText
+   300              }
    301          }
+   302          b.pages = append(b.pages, p)
    303      }
+   304      slices.SortFunc(b.pages, func(x, y *plannedPage) int { return strings.Compare(x.page, y.page) })
+   305      for _, p := range b.pages {
+   306          b.paths = append(b.paths, p.page)
+   307          inputs := pageInputs(b.in.Site, p)
+   308          if old, ok := previous[p.path]; ok && old.Inputs == inputs && b.out.Exists(p.page) {
+   309              p.file.Page = &PageState{SHA: old.SHA, Inputs: old.Inputs}
+   310              continue
    311          }
+   312          p.file.Page = &PageState{SHA: b.in.SHA, Inputs: inputs}
+   313          p.write = true
    314      }
+   315      return pageless
    316  }
    317
    318  func (b *builder) histories() map[string][]HistoryRow {
+   319      rows := map[string][]HistoryRow{}
+   320      for _, c := range b.changes {
+   321          for _, f := range c.Files {
+   322              if _, ok := b.pagePaths[f.Path]; !ok || f.Unmatched || len(rows[f.Path]) >= HistoryRows {
+   323                  continue
    324              }
+   325              rows[f.Path] = append(rows[f.Path], HistoryRow{At: c.At, SHA: c.SHA, PR: c.PR, Was: f.Was, Now: f.Now})
    326          }
    327      }
+   328      return rows
    329  }
    330
    331  type digest struct {
    332      h   hash.Hash
    333      buf []byte
    334  }
    335
    336  func (d *digest) number(n int64) {
+   337      d.buf = binary.BigEndian.AppendUint64(d.buf[:0], uint64(n))
+   338      d.h.Write(d.buf)
+   339  }
    340
    341  func (d *digest) text(s string) {
+   342      d.number(int64(len(s)))
+   343      d.h.Write([]byte(s))
+   344  }
    345
    346  func (d *digest) flag(v bool) {
+   347      d.number(int64(boolRank(v)))
+   348  }
    349
    350  func (d *digest) pair(p *[2]int64) {
+   351      d.flag(p != nil)
+   352      if p != nil {
+   353          d.number(p[0])
+   354          d.number(p[1])
+   355      }
    356  }
    357
    358  func pageInputs(s Site, p *plannedPage) string {
+   359      d := digest{h: sha256.New()}
+   360      d.number(pageFormat)
+   361      d.text(s.Repo)
+   362      d.text(s.ServerURL)
+   363      d.text(p.page)
+   364      d.text(p.entry.OID)
+   365      d.text(p.file.Kind)
+   366      d.pair(p.file.Line)
+   367      d.flag(p.lines != nil)
+   368      if p.lines != nil {
+   369          d.text(p.lines.Kind)
+   370          d.flag(p.lines.Counts)
+   371          d.number(int64(len(p.lines.Lines)))
+   372          for _, run := range p.lines.Lines {
+   373              d.number(run[0])
+   374              d.number(run[1])
+   375              d.number(run[2])
+   376          }
    377      }
+   378      d.flag(p.read)
+   379      d.text(p.skipped)
+   380      d.number(int64(len(p.history)))
+   381      for _, r := range p.history {
+   382          d.text(historyDate(r.At))
+   383          d.text(r.SHA)
+   384          d.flag(r.PR != nil)
+   385          if r.PR != nil {
+   386              d.number(int64(r.PR.Number))
+   387              d.text(r.PR.Title)
+   388          }
+   389          d.pair(r.Was)
+   390          d.pair(r.Now)
    391      }
+   392      return hex.EncodeToString(d.h.Sum(nil))
    393  }
    394
    395  func (b *builder) renderFile(p *plannedPage, src []byte) []byte {
+   396      return RenderFile(FilePage{
+   397          Site: b.in.Site, Path: p.path, PagePath: p.page, SHA: b.in.SHA,
+   398          Kind: p.file.Kind, Line: p.file.Line, Lines: p.lines,
+   399          Source: src, Skipped: p.skipped, History: p.history,
+   400      })
+   401  }
    402
    403  func (b *builder) writeFilePages() error {
+   404      var reads []*plannedPage
+   405      for _, p := range b.pages {
+   406          switch {
+   407          case !p.write:
    408          case p.read:
+   409              reads = append(reads, p)
    410          default:
+   411              if err := b.out.Write(p.page, b.renderFile(p, nil)); err != nil {
+   412                  return err
+   413              }
    414          }
    415      }
+   416      if len(reads) == 0 {
+   417          return nil
+   418      }
+   419      oids := make([]string, len(reads))
+   420      for i, p := range reads {
+   421          oids[i] = p.entry.OID
+   422      }
+   423      next := 0
+   424      var writeErr error
+   425      err := b.in.Source.Read(oids, func(oid string, data []byte) error {
+   426          if next >= len(reads) || oid != reads[next].entry.OID {
+   427              return errUnasked
+   428          }
+   429          p := reads[next]
+   430          next++
+   431          if data == nil {
+   432              data = []byte{}
+   433          }
+   434          writeErr = b.out.Write(p.page, b.renderFile(p, data))
+   435          return writeErr
    436      })
+   437      switch {
    438      case writeErr != nil:
+   439          return writeErr
    440      case err != nil:
+   441          return sourceError(err)
    442      case next < len(reads):
+   443          return sourceError(errShortRead)
    444      }
+   445      return nil
    446  }
    447
    448  func (b *builder) writeIndexes() error {
+   449      top, dirs := b.directories()
+   450      for _, d := range dirs {
+   451          if !segmentsFit(d.row.Path) {
+   452              continue
    453          }
+   454          page := DirPage(d.row.Path)
+   455          b.paths = append(b.paths, page)
+   456          if err := b.out.Write(page, RenderDirectory(b.in.Site, d.row.Path, d.rows)); err != nil {
+   457              return err
+   458          }
    459      }
+   460      listed, unmatched := b.listRows()
+   461      if err := b.out.Write(FilesPage, RenderFiles(b.in.Site, listed, unmatched)); err != nil {
+   462          return err
+   463      }
+   464      if err := b.out.Write(ChangesPage, RenderChanges(b.in.Site, b.changes, b.pagePaths)); err != nil {
+   465          return err
+   466      }
+   467      charts, err := b.writeCharts()
+   468      if err != nil {
+   469          return err
+   470      }
+   471      worst := slices.DeleteFunc(slices.Clone(listed), func(r Row) bool { return r.Total-r.Hit <= 0 })
+   472      slices.SortStableFunc(worst, byUncovered)
+   473      names := make([]string, len(unmatched))
+   474      for i, r := range unmatched {
+   475          names[i] = r.Path
+   476      }
+   477      home := Home{
+   478          Site: b.in.Site, SHA: b.in.SHA, At: b.in.At, Score: b.in.Record.Score,
+   479          Metrics: b.metrics(), Status: b.in.Status, Charts: charts,
+   480          Top: top, Worst: worst[:min(len(worst), HomeFiles)], FileCount: len(b.files),
+   481          Changes: b.changes, Unmatched: names, Pages: b.pagePaths,
+   482      }
+   483      return b.out.Write(HomePage, RenderHome(home))
    484  }
    485
    486  func (b *builder) fileRow(f SnapshotFile) Row {
+   487      r := Row{Name: path.Base(*f.Path), Path: *f.Path, Page: b.pagePaths[*f.Path], Kind: f.Kind}
+   488      if f.Line != nil {
+   489          r.Hit, r.Total = f.Line[0], f.Line[1]
+   490      }
+   491      return r
    492  }
    493
    494  func (b *builder) directories() ([]Row, []*dirSummary) {
+   495      byPath := map[string]*dirSummary{}
+   496      var top []Row
+   497      for _, f := range b.files {
+   498          if f.Path == nil {
+   499              continue
    500          }
+   501          row := b.fileRow(f)
+   502          parent := path.Dir(row.Path)
+   503          if parent == "." {
+   504              top = append(top, row)
+   505              continue
    506          }
+   507          for d := parent; d != "."; d = path.Dir(d) {
+   508              s, ok := byPath[d]
+   509              if !ok {
+   510                  s = &dirSummary{row: Row{Name: path.Base(d), Path: d, Dir: true}}
+   511                  byPath[d] = s
+   512              }
+   513              s.row.Hit += row.Hit
+   514              s.row.Total += row.Total
+   515              if row.Kind == lines.KindGo {
+   516                  s.row.Kind = lines.KindGo
+   517              }
    518          }
+   519          byPath[parent].rows = append(byPath[parent].rows, row)
    520      }
+   521      dirs := slices.SortedFunc(maps.Values(byPath), func(x, y *dirSummary) int { return strings.Compare(x.row.Path, y.row.Path) })
+   522      for _, d := range dirs {
+   523          if parent := path.Dir(d.row.Path); parent != "." {
+   524              byPath[parent].rows = append(byPath[parent].rows, d.row)
+   525          } else {
+   526              top = append(top, d.row)
+   527          }
    528      }
+   529      slices.SortStableFunc(top, byKindAndName)
+   530      return top, dirs
    531  }
    532
    533  func (b *builder) listRows() ([]Row, []Row) {
+   534      var listed, unmatched []Row
+   535      for _, f := range b.files {
+   536          r := Row{Name: f.ReportPath, Path: f.ReportPath, Kind: f.Kind}
+   537          if f.Line != nil {
+   538              r.Hit, r.Total = f.Line[0], f.Line[1]
+   539          }
+   540          if f.Path == nil {
+   541              unmatched = append(unmatched, r)
+   542              continue
    543          }
+   544          r.Name, r.Path, r.Page = *f.Path, *f.Path, b.pagePaths[*f.Path]
+   545          listed = append(listed, r)
    546      }
+   547      return listed, unmatched
    548  }
    549
    550  func (b *builder) writeCharts() ([]Chart, error) {
+   551      points := slices.Clone(b.in.Points)
+   552      slices.SortStableFunc(points, func(x, y chart.Point) int { return x.At.Compare(y.At) })
+   553      var charts []Chart
+   554      for _, r := range Ranges(points, b.in.At) {
+   555          trend := chart.Trend{Branch: b.in.Site.Branch, Caption: strings.ToLower(r.Label), Points: r.Points, Min: b.in.Record.Thresholds.MinCoverage}
+   556          light := chart.RenderTrend(trend, chart.Light)
+   557          if light == nil {
-   558              continue
    559          }
+   560          c := Chart{Label: r.Label, Alt: chart.TrendAltText(trend), Light: "charts/trend-" + r.Name + "-light.svg", Dark: "charts/trend-" + r.Name + "-dark.svg"}
+   561          if err := b.out.Write(c.Light, light); err != nil {
+   562              return nil, err
+   563          }
+   564          if err := b.out.Write(c.Dark, chart.RenderTrend(trend, chart.Dark)); err != nil {
+   565              return nil, err
+   566          }
+   567          b.paths = append(b.paths, c.Light, c.Dark)
+   568          charts = append(charts, c)
    569      }
+   570      return charts, nil
    571  }
    572
    573  func (b *builder) metrics() [][3]string {
+   574      first, measured := "Statements", false
+   575      for _, f := range b.files {
+   576          if f.Kind != "" {
+   577              measured = true
+   578              if f.Kind != lines.KindGo {
+   579                  first = "Lines"
+   580              }
    581          }
    582      }
+   583      if !measured {
+   584          first = "Lines"
+   585      }
+   586      rec := b.in.Record
+   587      var out [][3]string
+   588      for _, m := range []struct {
+   589          name   string
+   590          metric *record.Metric
+   591      }{{first, rec.Line}, {"Branches", rec.Branch}, {"Functions", rec.Function}} {
+   592          if m.metric != nil {
+   593              out = append(out, [3]string{m.name, countText(m.metric.Hit), countText(m.metric.Total)})
+   594          }
    595      }
+   596      return out
    597  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

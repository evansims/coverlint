[evansims/coverlint](../../../README.md) / [internal](../README.md) / [report](README.md) / `build.go`

# `internal/report/build.go`

**99.7%** of statements covered: 322 of 323. 1 line not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/report/build.go) at `2ce9a81`

## Uncovered lines

[557](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/report/build.go#L557)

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
     20      "github.com/evansims/coverlint/internal/repopath"
     21      "github.com/evansims/coverlint/internal/source"
     22  )
     23
     24  const (
     25      pageFormat    = 1
     26      largeBlobText = "This file is larger than 400,000 bytes, so its source is not shown."
     27  )
     28
     29  var ErrSource = errors.New("report: the pushed commit could not be read")
     30
     31  var (
     32      errUnasked   = errors.New("the repository sent an object that was not asked for")
     33      errShortRead = errors.New("the repository stopped before sending every object asked for")
     34  )
     35
     36  type Source interface {
     37      Files() ([]source.Entry, error)
     38      Read(oids []string, visit func(oid string, data []byte) error) error
     39  }
     40
     41  type Sink interface {
     42      Exists(path string) bool
     43      Write(path string, data []byte) error
     44  }
     45
     46  type Input struct {
     47      Site       Site
     48      SHA        string
     49      At         time.Time
     50      Record     *record.Record
     51      Lines      *lines.Data
     52      Status     []string
     53      Points     []chart.Point
     54      PR         *PullRequest
     55      Before     *float64
     56      Previous   *Snapshot
     57      Comparable bool
     58      Changes    []byte
     59      Source     Source
     60  }
     61
     62  type Result struct {
     63      Snapshot []byte
     64      Changes  []byte
     65      Paths    []string
     66      Warnings []string
     67  }
     68
     69  type plannedPage struct {
     70      file    *SnapshotFile
     71      path    string
     72      page    string
     73      entry   source.Entry
     74      lines   *lines.File
     75      read    bool
     76      skipped string
     77      history []HistoryRow
     78      write   bool
     79  }
     80
     81  type dirSummary struct {
     82      row  Row
     83      rows []Row
     84  }
     85
     86  type builder struct {
     87      in        Input
     88      out       Sink
     89      lines     map[string]*lines.File
     90      files     []SnapshotFile
     91      changes   []Change
     92      pagePaths map[string]string
     93      pages     []*plannedPage
     94      paths     []string
     95  }
     96
     97  func Build(in Input, out Sink) (Result, error) {
+    98      entries, err := in.Source.Files()
+    99      if err != nil {
+   100          return Result{}, sourceError(err)
+   101      }
+   102      tree := treeEntries(entries)
+   103      modules, warnings, err := readModules(in.Source, tree)
+   104      if err != nil {
+   105          return Result{}, err
+   106      }
+   107      b := &builder{in: in, out: out, lines: lineFiles(in.Lines)}
+   108      b.mapFiles(tree, modules)
+   109      changes, err := b.recordChange()
+   110      if err != nil {
+   111          return Result{}, err
+   112      }
+   113      if n := b.planPages(tree); n == 1 {
+   114          warnings = append(warnings, "1 file has a name too long for a page, so it is listed without one")
+   115      } else if n > 1 {
+   116          warnings = append(warnings, fmt.Sprintf("%d files have names too long for a page, so they are listed without one", n))
+   117      }
+   118      if err := b.writeFilePages(); err != nil {
+   119          return Result{}, err
+   120      }
+   121      if err := b.writeIndexes(); err != nil {
+   122          return Result{}, err
+   123      }
+   124      snapshot := Snapshot{SHA: in.SHA, At: in.At.UTC().Format(time.RFC3339), Files: b.files}
+   125      slices.Sort(b.paths)
+   126      return Result{Snapshot: snapshot.Encode(), Changes: changes, Paths: b.paths, Warnings: warnings}, nil
    127  }
    128
    129  func sourceError(err error) error {
+   130      return fmt.Errorf("%w: %w", ErrSource, err)
+   131  }
    132
    133  func treeEntries(entries []source.Entry) []source.Entry {
+   134      sorted := slices.Clone(entries)
+   135      slices.SortStableFunc(sorted, func(a, b source.Entry) int { return strings.Compare(a.Path, b.Path) })
+   136      sorted = slices.CompactFunc(sorted, func(a, b source.Entry) bool { return a.Path == b.Path })
+   137      return slices.DeleteFunc(sorted, func(e source.Entry) bool { return record.CheckRepoPath(e.Path) != nil })
    138  }
    139
    140  func readModules(src Source, tree []source.Entry) ([]repopath.Module, []string, error) {
+   141      var gomods []source.Entry
+   142      for _, e := range tree {
+   143          if path.Base(e.Path) == "go.mod" {
+   144              gomods = append(gomods, e)
+   145          }
    146      }
+   147      slices.SortStableFunc(gomods, func(a, b source.Entry) int {
+   148          return cmp.Or(cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")), strings.Compare(a.Path, b.Path))
+   149      })
+   150      var warnings []string
+   151      if len(gomods) > repopath.MaxModules {
+   152          warnings = append(warnings, fmt.Sprintf("The pushed commit has %d go.mod files, so only the %d nearest the root were read to match Go files to the repository", len(gomods), repopath.MaxModules))
+   153          gomods = gomods[:repopath.MaxModules]
+   154      }
+   155      kept := len(gomods)
+   156      gomods = slices.DeleteFunc(gomods, func(e source.Entry) bool { return e.Size > repopath.MaxModuleBytes })
+   157      switch skipped := kept - len(gomods); {
    158      case skipped == 1:
+   159          warnings = append(warnings, "1 go.mod file is larger than 1 MiB and was not read, so its Go files may not be matched")
    160      case skipped > 1:
+   161          warnings = append(warnings, fmt.Sprintf("%d go.mod files are larger than 1 MiB and were not read, so their Go files may not be matched", skipped))
    162      }
+   163      if len(gomods) == 0 {
+   164          return nil, warnings, nil
+   165      }
+   166      oids := make([]string, len(gomods))
+   167      for i, e := range gomods {
+   168          oids[i] = e.OID
+   169      }
+   170      var modules []repopath.Module
+   171      next := 0
+   172      err := src.Read(oids, func(oid string, data []byte) error {
+   173          if next >= len(gomods) || oid != gomods[next].OID {
+   174              return errUnasked
+   175          }
+   176          e := gomods[next]
+   177          next++
+   178          if module, ok := repopath.ParseModule(data); ok {
+   179              dir := path.Dir(e.Path)
+   180              if dir == "." {
+   181                  dir = ""
+   182              }
+   183              modules = append(modules, repopath.Module{Dir: dir, Path: module})
    184          }
+   185          return nil
    186      })
+   187      if err == nil && next < len(gomods) {
+   188          err = errShortRead
+   189      }
+   190      if err != nil {
+   191          return nil, nil, sourceError(err)
+   192      }
+   193      return modules, warnings, nil
    194  }
    195
    196  func lineFiles(data *lines.Data) map[string]*lines.File {
+   197      if data == nil {
+   198          return map[string]*lines.File{}
+   199      }
+   200      byPath := make(map[string]*lines.File, len(data.Files))
+   201      for i := range data.Files {
+   202          byPath[data.Files[i].Path] = &data.Files[i]
+   203      }
+   204      return byPath
    205  }
    206
    207  func (b *builder) mapFiles(tree []source.Entry, modules []repopath.Module) {
+   208      files := b.in.Record.Files
+   209      entries := make([]repopath.Entry, len(files))
+   210      for i, f := range files {
+   211          entries[i] = repopath.Entry{ReportPath: f.Path}
+   212          if lf, ok := b.lines[f.Path]; ok {
+   213              entries[i].Kind = lf.Kind
+   214          }
    215      }
+   216      paths := make([]string, len(tree))
+   217      for i, e := range tree {
+   218          paths[i] = e.Path
+   219      }
+   220      workDir := ""
+   221      if b.in.Lines != nil {
+   222          workDir = b.in.Lines.WorkingDirectory
+   223      }
+   224      mapped := repopath.MapPaths(entries, workDir, paths, modules)
+   225      b.files = make([]SnapshotFile, len(files))
+   226      for i, f := range files {
+   227          b.files[i] = SnapshotFile{ReportPath: f.Path, Kind: entries[i].Kind}
+   228          if mapped[i] != "" {
+   229              b.files[i].Path = &mapped[i]
+   230          }
+   231          if f.Line != nil {
+   232              b.files[i].Line = &[2]int64{f.Line.Hit, f.Line.Total}
+   233          }
    234      }
    235  }
    236
    237  func (b *builder) recordChange() ([]byte, error) {
+   238      var rerun *Change
+   239      stored := DecodeChanges(b.in.Changes)
+   240      for i := range stored {
+   241          if stored[i].SHA == b.in.SHA {
+   242              rerun = &stored[i]
+   243          }
    244      }
+   245      var previous *Snapshot
+   246      if b.in.Comparable || rerun != nil {
+   247          previous = b.in.Previous
+   248      }
+   249      c := NewChange(ChangeInput{
+   250          SHA: b.in.SHA, At: b.in.At, PR: b.in.PR, Before: b.in.Before, After: b.in.Record.Score,
+   251          Previous: previous, Current: b.files, Rerun: rerun,
+   252      })
+   253      changes, err := AppendChange(b.in.Changes, c)
+   254      if err != nil {
+   255          return nil, err
+   256      }
+   257      b.changes = DecodeChanges(changes)
+   258      slices.Reverse(b.changes)
+   259      return changes, nil
    260  }
    261
    262  func (b *builder) planPages(tree []source.Entry) int {
+   263      blobs := make(map[string]source.Entry, len(tree))
+   264      for _, e := range tree {
+   265          blobs[e.Path] = e
+   266      }
+   267      var matched []string
+   268      for _, f := range b.files {
+   269          if f.Path != nil {
+   270              matched = append(matched, *f.Path)
+   271          }
    272      }
+   273      b.pagePaths = PagePaths(matched)
+   274      history := b.histories()
+   275      previous := map[string]PageState{}
+   276      if b.in.Previous != nil {
+   277          for _, f := range b.in.Previous.Files {
+   278              if f.Page != nil {
+   279                  previous[f.ID()] = *f.Page
+   280              }
    281          }
    282      }
+   283      pageless := 0
+   284      for i := range b.files {
+   285          f := &b.files[i]
+   286          if f.Path == nil {
+   287              continue
    288          }
+   289          page, ok := b.pagePaths[*f.Path]
+   290          if !ok {
+   291              pageless++
+   292              continue
    293          }
+   294          p := &plannedPage{file: f, path: *f.Path, page: page, entry: blobs[*f.Path], lines: b.lines[f.ReportPath], history: history[*f.Path]}
+   295          if p.lines != nil {
+   296              p.read = p.entry.Size <= MaxPageBytes
+   297              if !p.read {
+   298                  p.skipped = largeBlobText
+   299              }
    300          }
+   301          b.pages = append(b.pages, p)
    302      }
+   303      slices.SortFunc(b.pages, func(x, y *plannedPage) int { return strings.Compare(x.page, y.page) })
+   304      for _, p := range b.pages {
+   305          b.paths = append(b.paths, p.page)
+   306          inputs := pageInputs(b.in.Site, p)
+   307          if old, ok := previous[p.path]; ok && old.Inputs == inputs && b.out.Exists(p.page) {
+   308              p.file.Page = &PageState{SHA: old.SHA, Inputs: old.Inputs}
+   309              continue
    310          }
+   311          p.file.Page = &PageState{SHA: b.in.SHA, Inputs: inputs}
+   312          p.write = true
    313      }
+   314      return pageless
    315  }
    316
    317  func (b *builder) histories() map[string][]HistoryRow {
+   318      rows := map[string][]HistoryRow{}
+   319      for _, c := range b.changes {
+   320          for _, f := range c.Files {
+   321              if _, ok := b.pagePaths[f.Path]; !ok || f.Unmatched || len(rows[f.Path]) >= HistoryRows {
+   322                  continue
    323              }
+   324              rows[f.Path] = append(rows[f.Path], HistoryRow{At: c.At, SHA: c.SHA, PR: c.PR, Was: f.Was, Now: f.Now})
    325          }
    326      }
+   327      return rows
    328  }
    329
    330  type digest struct {
    331      h   hash.Hash
    332      buf []byte
    333  }
    334
    335  func (d *digest) number(n int64) {
+   336      d.buf = binary.BigEndian.AppendUint64(d.buf[:0], uint64(n))
+   337      d.h.Write(d.buf)
+   338  }
    339
    340  func (d *digest) text(s string) {
+   341      d.number(int64(len(s)))
+   342      d.h.Write([]byte(s))
+   343  }
    344
    345  func (d *digest) flag(v bool) {
+   346      d.number(int64(boolRank(v)))
+   347  }
    348
    349  func (d *digest) pair(p *[2]int64) {
+   350      d.flag(p != nil)
+   351      if p != nil {
+   352          d.number(p[0])
+   353          d.number(p[1])
+   354      }
    355  }
    356
    357  func pageInputs(s Site, p *plannedPage) string {
+   358      d := digest{h: sha256.New()}
+   359      d.number(pageFormat)
+   360      d.text(s.Repo)
+   361      d.text(s.ServerURL)
+   362      d.text(p.page)
+   363      d.text(p.entry.OID)
+   364      d.text(p.file.Kind)
+   365      d.pair(p.file.Line)
+   366      d.flag(p.lines != nil)
+   367      if p.lines != nil {
+   368          d.text(p.lines.Kind)
+   369          d.flag(p.lines.Counts)
+   370          d.number(int64(len(p.lines.Lines)))
+   371          for _, run := range p.lines.Lines {
+   372              d.number(run[0])
+   373              d.number(run[1])
+   374              d.number(run[2])
+   375          }
    376      }
+   377      d.flag(p.read)
+   378      d.text(p.skipped)
+   379      d.number(int64(len(p.history)))
+   380      for _, r := range p.history {
+   381          d.text(historyDate(r.At))
+   382          d.text(r.SHA)
+   383          d.flag(r.PR != nil)
+   384          if r.PR != nil {
+   385              d.number(int64(r.PR.Number))
+   386              d.text(r.PR.Title)
+   387          }
+   388          d.pair(r.Was)
+   389          d.pair(r.Now)
    390      }
+   391      return hex.EncodeToString(d.h.Sum(nil))
    392  }
    393
    394  func (b *builder) renderFile(p *plannedPage, src []byte) []byte {
+   395      return RenderFile(FilePage{
+   396          Site: b.in.Site, Path: p.path, PagePath: p.page, SHA: b.in.SHA,
+   397          Kind: p.file.Kind, Line: p.file.Line, Lines: p.lines,
+   398          Source: src, Skipped: p.skipped, History: p.history,
+   399      })
+   400  }
    401
    402  func (b *builder) writeFilePages() error {
+   403      var reads []*plannedPage
+   404      for _, p := range b.pages {
+   405          switch {
+   406          case !p.write:
    407          case p.read:
+   408              reads = append(reads, p)
    409          default:
+   410              if err := b.out.Write(p.page, b.renderFile(p, nil)); err != nil {
+   411                  return err
+   412              }
    413          }
    414      }
+   415      if len(reads) == 0 {
+   416          return nil
+   417      }
+   418      oids := make([]string, len(reads))
+   419      for i, p := range reads {
+   420          oids[i] = p.entry.OID
+   421      }
+   422      next := 0
+   423      var writeErr error
+   424      err := b.in.Source.Read(oids, func(oid string, data []byte) error {
+   425          if next >= len(reads) || oid != reads[next].entry.OID {
+   426              return errUnasked
+   427          }
+   428          p := reads[next]
+   429          next++
+   430          if data == nil {
+   431              data = []byte{}
+   432          }
+   433          writeErr = b.out.Write(p.page, b.renderFile(p, data))
+   434          return writeErr
    435      })
+   436      switch {
    437      case writeErr != nil:
+   438          return writeErr
    439      case err != nil:
+   440          return sourceError(err)
    441      case next < len(reads):
+   442          return sourceError(errShortRead)
    443      }
+   444      return nil
    445  }
    446
    447  func (b *builder) writeIndexes() error {
+   448      top, dirs := b.directories()
+   449      for _, d := range dirs {
+   450          if !segmentsFit(d.row.Path) {
+   451              continue
    452          }
+   453          page := DirPage(d.row.Path)
+   454          b.paths = append(b.paths, page)
+   455          if err := b.out.Write(page, RenderDirectory(b.in.Site, d.row.Path, d.rows)); err != nil {
+   456              return err
+   457          }
    458      }
+   459      listed, unmatched := b.listRows()
+   460      if err := b.out.Write(FilesPage, RenderFiles(b.in.Site, listed, unmatched)); err != nil {
+   461          return err
+   462      }
+   463      if err := b.out.Write(ChangesPage, RenderChanges(b.in.Site, b.changes, b.pagePaths)); err != nil {
+   464          return err
+   465      }
+   466      charts, err := b.writeCharts()
+   467      if err != nil {
+   468          return err
+   469      }
+   470      worst := slices.DeleteFunc(slices.Clone(listed), func(r Row) bool { return r.Total-r.Hit <= 0 })
+   471      slices.SortStableFunc(worst, byUncovered)
+   472      names := make([]string, len(unmatched))
+   473      for i, r := range unmatched {
+   474          names[i] = r.Path
+   475      }
+   476      home := Home{
+   477          Site: b.in.Site, SHA: b.in.SHA, At: b.in.At, Score: b.in.Record.Score,
+   478          Metrics: b.metrics(), Status: b.in.Status, Charts: charts,
+   479          Top: top, Worst: worst[:min(len(worst), HomeFiles)], FileCount: len(b.files),
+   480          Changes: b.changes, Unmatched: names, Pages: b.pagePaths,
+   481      }
+   482      return b.out.Write(HomePage, RenderHome(home))
    483  }
    484
    485  func (b *builder) fileRow(f SnapshotFile) Row {
+   486      r := Row{Name: path.Base(*f.Path), Path: *f.Path, Page: b.pagePaths[*f.Path], Kind: f.Kind}
+   487      if f.Line != nil {
+   488          r.Hit, r.Total = f.Line[0], f.Line[1]
+   489      }
+   490      return r
    491  }
    492
    493  func (b *builder) directories() ([]Row, []*dirSummary) {
+   494      byPath := map[string]*dirSummary{}
+   495      var top []Row
+   496      for _, f := range b.files {
+   497          if f.Path == nil {
+   498              continue
    499          }
+   500          row := b.fileRow(f)
+   501          parent := path.Dir(row.Path)
+   502          if parent == "." {
+   503              top = append(top, row)
+   504              continue
    505          }
+   506          for d := parent; d != "."; d = path.Dir(d) {
+   507              s, ok := byPath[d]
+   508              if !ok {
+   509                  s = &dirSummary{row: Row{Name: path.Base(d), Path: d, Dir: true}}
+   510                  byPath[d] = s
+   511              }
+   512              s.row.Hit += row.Hit
+   513              s.row.Total += row.Total
+   514              if row.Kind == lines.KindGo {
+   515                  s.row.Kind = lines.KindGo
+   516              }
    517          }
+   518          byPath[parent].rows = append(byPath[parent].rows, row)
    519      }
+   520      dirs := slices.SortedFunc(maps.Values(byPath), func(x, y *dirSummary) int { return strings.Compare(x.row.Path, y.row.Path) })
+   521      for _, d := range dirs {
+   522          if parent := path.Dir(d.row.Path); parent != "." {
+   523              byPath[parent].rows = append(byPath[parent].rows, d.row)
+   524          } else {
+   525              top = append(top, d.row)
+   526          }
    527      }
+   528      slices.SortStableFunc(top, byKindAndName)
+   529      return top, dirs
    530  }
    531
    532  func (b *builder) listRows() ([]Row, []Row) {
+   533      var listed, unmatched []Row
+   534      for _, f := range b.files {
+   535          r := Row{Name: f.ReportPath, Path: f.ReportPath, Kind: f.Kind}
+   536          if f.Line != nil {
+   537              r.Hit, r.Total = f.Line[0], f.Line[1]
+   538          }
+   539          if f.Path == nil {
+   540              unmatched = append(unmatched, r)
+   541              continue
    542          }
+   543          r.Name, r.Path, r.Page = *f.Path, *f.Path, b.pagePaths[*f.Path]
+   544          listed = append(listed, r)
    545      }
+   546      return listed, unmatched
    547  }
    548
    549  func (b *builder) writeCharts() ([]Chart, error) {
+   550      points := slices.Clone(b.in.Points)
+   551      slices.SortStableFunc(points, func(x, y chart.Point) int { return x.At.Compare(y.At) })
+   552      var charts []Chart
+   553      for _, r := range Ranges(points, b.in.At) {
+   554          trend := chart.Trend{Branch: b.in.Site.Branch, Caption: strings.ToLower(r.Label), Points: r.Points, Min: b.in.Record.Thresholds.MinCoverage}
+   555          light := chart.RenderTrend(trend, chart.Light)
+   556          if light == nil {
-   557              continue
    558          }
+   559          c := Chart{Label: r.Label, Alt: chart.TrendAltText(trend), Light: "charts/trend-" + r.Name + "-light.svg", Dark: "charts/trend-" + r.Name + "-dark.svg"}
+   560          if err := b.out.Write(c.Light, light); err != nil {
+   561              return nil, err
+   562          }
+   563          if err := b.out.Write(c.Dark, chart.RenderTrend(trend, chart.Dark)); err != nil {
+   564              return nil, err
+   565          }
+   566          b.paths = append(b.paths, c.Light, c.Dark)
+   567          charts = append(charts, c)
    568      }
+   569      return charts, nil
    570  }
    571
    572  func (b *builder) metrics() [][3]string {
+   573      first, measured := "Statements", false
+   574      for _, f := range b.files {
+   575          if f.Kind != "" {
+   576              measured = true
+   577              if f.Kind != lines.KindGo {
+   578                  first = "Lines"
+   579              }
    580          }
    581      }
+   582      if !measured {
+   583          first = "Lines"
+   584      }
+   585      rec := b.in.Record
+   586      var out [][3]string
+   587      for _, m := range []struct {
+   588          name   string
+   589          metric *record.Metric
+   590      }{{first, rec.Line}, {"Branches", rec.Branch}, {"Functions", rec.Function}} {
+   591          if m.metric != nil {
+   592              out = append(out, [3]string{m.name, countText(m.metric.Hit), countText(m.metric.Total)})
+   593          }
    594      }
+   595      return out
    596  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

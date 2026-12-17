package report

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/evansims/coverlint/internal/chart"
	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/repopath"
	"github.com/evansims/coverlint/internal/source"
)

const (
	pageFormat    = 1
	largeBlobText = "This file is larger than 400,000 bytes, so its source is not shown."
)

var ErrSource = errors.New("report: the pushed commit could not be read")

var (
	errUnasked   = errors.New("the repository sent an object that was not asked for")
	errShortRead = errors.New("the repository stopped before sending every object asked for")
)

type Source interface {
	Files() ([]source.Entry, error)
	Read(oids []string, visit func(oid string, data []byte) error) error
}

type Sink interface {
	Exists(path string) bool
	Write(path string, data []byte) error
}

type Input struct {
	Site       Site
	SHA        string
	At         time.Time
	Record     *record.Record
	Lines      *lines.Data
	Status     []string
	Points     []chart.Point
	PR         *PullRequest
	Before     *float64
	Previous   *Snapshot
	Comparable bool
	Changes    []byte
	Source     Source
}

type Result struct {
	Snapshot []byte
	Changes  []byte
	Paths    []string
	Warnings []string
}

type plannedPage struct {
	file    *SnapshotFile
	path    string
	page    string
	entry   source.Entry
	lines   *lines.File
	read    bool
	skipped string
	history []HistoryRow
	write   bool
}

type dirSummary struct {
	row  Row
	rows []Row
}

type builder struct {
	in        Input
	out       Sink
	lines     map[string]*lines.File
	files     []SnapshotFile
	changes   []Change
	pagePaths map[string]string
	pages     []*plannedPage
	paths     []string
}

func Build(in Input, out Sink) (Result, error) {
	entries, err := in.Source.Files()
	if err != nil {
		return Result{}, sourceError(err)
	}
	tree := treeEntries(entries)
	modules, warnings, err := readModules(in.Source, tree)
	if err != nil {
		return Result{}, err
	}
	b := &builder{in: in, out: out, lines: lineFiles(in.Lines)}
	b.mapFiles(tree, modules)
	changes, err := b.recordChange()
	if err != nil {
		return Result{}, err
	}
	if n := b.planPages(tree); n == 1 {
		warnings = append(warnings, "1 file has a name too long for a page, so it is listed without one")
	} else if n > 1 {
		warnings = append(warnings, fmt.Sprintf("%d files have names too long for a page, so they are listed without one", n))
	}
	if err := b.writeFilePages(); err != nil {
		return Result{}, err
	}
	if err := b.writeIndexes(); err != nil {
		return Result{}, err
	}
	snapshot := Snapshot{SHA: in.SHA, At: in.At.UTC().Format(time.RFC3339), Files: b.files}
	slices.Sort(b.paths)
	return Result{Snapshot: snapshot.Encode(), Changes: changes, Paths: b.paths, Warnings: warnings}, nil
}

func sourceError(err error) error {
	return fmt.Errorf("%w: %w", ErrSource, err)
}

func treeEntries(entries []source.Entry) []source.Entry {
	sorted := slices.Clone(entries)
	slices.SortStableFunc(sorted, func(a, b source.Entry) int { return strings.Compare(a.Path, b.Path) })
	sorted = slices.CompactFunc(sorted, func(a, b source.Entry) bool { return a.Path == b.Path })
	return slices.DeleteFunc(sorted, func(e source.Entry) bool { return record.CheckRepoPath(e.Path) != nil })
}

func readModules(src Source, tree []source.Entry) ([]repopath.Module, []string, error) {
	var gomods []source.Entry
	for _, e := range tree {
		if path.Base(e.Path) == "go.mod" {
			gomods = append(gomods, e)
		}
	}
	slices.SortStableFunc(gomods, func(a, b source.Entry) int {
		return cmp.Or(cmp.Compare(strings.Count(a.Path, "/"), strings.Count(b.Path, "/")), strings.Compare(a.Path, b.Path))
	})
	var warnings []string
	if len(gomods) > repopath.MaxModules {
		warnings = append(warnings, fmt.Sprintf("The pushed commit has %d go.mod files, so only the %d nearest the root were read to match Go files to the repository", len(gomods), repopath.MaxModules))
		gomods = gomods[:repopath.MaxModules]
	}
	kept := len(gomods)
	gomods = slices.DeleteFunc(gomods, func(e source.Entry) bool { return e.Size > repopath.MaxModuleBytes })
	switch skipped := kept - len(gomods); {
	case skipped == 1:
		warnings = append(warnings, "1 go.mod file is larger than 1 MiB and was not read, so its Go files may not be matched")
	case skipped > 1:
		warnings = append(warnings, fmt.Sprintf("%d go.mod files are larger than 1 MiB and were not read, so their Go files may not be matched", skipped))
	}
	if len(gomods) == 0 {
		return nil, warnings, nil
	}
	oids := make([]string, len(gomods))
	for i, e := range gomods {
		oids[i] = e.OID
	}
	var modules []repopath.Module
	next := 0
	err := src.Read(oids, func(oid string, data []byte) error {
		if next >= len(gomods) || oid != gomods[next].OID {
			return errUnasked
		}
		e := gomods[next]
		next++
		if module, ok := repopath.ParseModule(data); ok {
			dir := path.Dir(e.Path)
			if dir == "." {
				dir = ""
			}
			modules = append(modules, repopath.Module{Dir: dir, Path: module})
		}
		return nil
	})
	if err == nil && next < len(gomods) {
		err = errShortRead
	}
	if err != nil {
		return nil, nil, sourceError(err)
	}
	return modules, warnings, nil
}

func lineFiles(data *lines.Data) map[string]*lines.File {
	if data == nil {
		return map[string]*lines.File{}
	}
	byPath := make(map[string]*lines.File, len(data.Files))
	for i := range data.Files {
		byPath[data.Files[i].Path] = &data.Files[i]
	}
	return byPath
}

func (b *builder) mapFiles(tree []source.Entry, modules []repopath.Module) {
	files := b.in.Record.Files
	entries := make([]repopath.Entry, len(files))
	for i, f := range files {
		entries[i] = repopath.Entry{ReportPath: f.Path}
		if lf, ok := b.lines[f.Path]; ok {
			entries[i].Kind = lf.Kind
		}
	}
	paths := make([]string, len(tree))
	for i, e := range tree {
		paths[i] = e.Path
	}
	workDir := ""
	if b.in.Lines != nil {
		workDir = b.in.Lines.WorkingDirectory
	}
	mapped := repopath.MapPaths(entries, workDir, paths, modules)
	b.files = make([]SnapshotFile, len(files))
	for i, f := range files {
		b.files[i] = SnapshotFile{ReportPath: f.Path, Kind: entries[i].Kind}
		if mapped[i] != "" {
			b.files[i].Path = &mapped[i]
		}
		if f.Line != nil {
			b.files[i].Line = &[2]int64{f.Line.Hit, f.Line.Total}
		}
	}
}

func (b *builder) recordChange() ([]byte, error) {
	var rerun *Change
	stored := DecodeChanges(b.in.Changes)
	for i := range stored {
		if stored[i].SHA == b.in.SHA {
			rerun = &stored[i]
		}
	}
	var previous *Snapshot
	if b.in.Comparable || rerun != nil {
		previous = b.in.Previous
	}
	c := NewChange(ChangeInput{
		SHA: b.in.SHA, At: b.in.At, PR: b.in.PR, Before: b.in.Before, After: b.in.Record.Score,
		Previous: previous, Current: b.files, Rerun: rerun,
	})
	changes, err := AppendChange(b.in.Changes, c)
	if err != nil {
		return nil, err
	}
	b.changes = DecodeChanges(changes)
	slices.Reverse(b.changes)
	return changes, nil
}

func (b *builder) planPages(tree []source.Entry) int {
	blobs := make(map[string]source.Entry, len(tree))
	for _, e := range tree {
		blobs[e.Path] = e
	}
	var matched []string
	for _, f := range b.files {
		if f.Path != nil {
			matched = append(matched, *f.Path)
		}
	}
	b.pagePaths = PagePaths(matched)
	history := b.histories()
	previous := map[string]PageState{}
	if b.in.Previous != nil {
		for _, f := range b.in.Previous.Files {
			if f.Page != nil {
				previous[f.ID()] = *f.Page
			}
		}
	}
	pageless := 0
	for i := range b.files {
		f := &b.files[i]
		if f.Path == nil {
			continue
		}
		page, ok := b.pagePaths[*f.Path]
		if !ok {
			pageless++
			continue
		}
		p := &plannedPage{file: f, path: *f.Path, page: page, entry: blobs[*f.Path], lines: b.lines[f.ReportPath], history: history[*f.Path]}
		if p.lines != nil {
			p.read = p.entry.Size <= MaxPageBytes
			if !p.read {
				p.skipped = largeBlobText
			}
		}
		b.pages = append(b.pages, p)
	}
	slices.SortFunc(b.pages, func(x, y *plannedPage) int { return strings.Compare(x.page, y.page) })
	for _, p := range b.pages {
		b.paths = append(b.paths, p.page)
		inputs := pageInputs(b.in.Site, p)
		if old, ok := previous[p.path]; ok && old.Inputs == inputs && b.out.Exists(p.page) {
			p.file.Page = &PageState{SHA: old.SHA, Inputs: old.Inputs}
			continue
		}
		p.file.Page = &PageState{SHA: b.in.SHA, Inputs: inputs}
		p.write = true
	}
	return pageless
}

func (b *builder) histories() map[string][]HistoryRow {
	rows := map[string][]HistoryRow{}
	for _, c := range b.changes {
		for _, f := range c.Files {
			if _, ok := b.pagePaths[f.Path]; !ok || f.Unmatched || len(rows[f.Path]) >= HistoryRows {
				continue
			}
			rows[f.Path] = append(rows[f.Path], HistoryRow{At: c.At, SHA: c.SHA, PR: c.PR, Was: f.Was, Now: f.Now})
		}
	}
	return rows
}

type digest struct {
	h   hash.Hash
	buf []byte
}

func (d *digest) number(n int64) {
	d.buf = binary.BigEndian.AppendUint64(d.buf[:0], uint64(n))
	d.h.Write(d.buf)
}

func (d *digest) text(s string) {
	d.number(int64(len(s)))
	d.h.Write([]byte(s))
}

func (d *digest) flag(v bool) {
	d.number(int64(boolRank(v)))
}

func (d *digest) pair(p *[2]int64) {
	d.flag(p != nil)
	if p != nil {
		d.number(p[0])
		d.number(p[1])
	}
}

func pageInputs(s Site, p *plannedPage) string {
	d := digest{h: sha256.New()}
	d.number(pageFormat)
	d.text(s.Repo)
	d.text(s.ServerURL)
	d.text(p.page)
	d.text(p.entry.OID)
	d.text(p.file.Kind)
	d.pair(p.file.Line)
	d.flag(p.lines != nil)
	if p.lines != nil {
		d.text(p.lines.Kind)
		d.flag(p.lines.Counts)
		d.number(int64(len(p.lines.Lines)))
		for _, run := range p.lines.Lines {
			d.number(run[0])
			d.number(run[1])
			d.number(run[2])
		}
	}
	d.flag(p.read)
	d.text(p.skipped)
	d.number(int64(len(p.history)))
	for _, r := range p.history {
		d.text(historyDate(r.At))
		d.text(r.SHA)
		d.flag(r.PR != nil)
		if r.PR != nil {
			d.number(int64(r.PR.Number))
			d.text(r.PR.Title)
		}
		d.pair(r.Was)
		d.pair(r.Now)
	}
	return hex.EncodeToString(d.h.Sum(nil))
}

func (b *builder) renderFile(p *plannedPage, src []byte) []byte {
	return RenderFile(FilePage{
		Site: b.in.Site, Path: p.path, PagePath: p.page, SHA: b.in.SHA,
		Kind: p.file.Kind, Line: p.file.Line, Lines: p.lines,
		Source: src, Skipped: p.skipped, History: p.history,
	})
}

func (b *builder) writeFilePages() error {
	var reads []*plannedPage
	for _, p := range b.pages {
		switch {
		case !p.write:
		case p.read:
			reads = append(reads, p)
		default:
			if err := b.out.Write(p.page, b.renderFile(p, nil)); err != nil {
				return err
			}
		}
	}
	if len(reads) == 0 {
		return nil
	}
	oids := make([]string, len(reads))
	for i, p := range reads {
		oids[i] = p.entry.OID
	}
	next := 0
	var writeErr error
	err := b.in.Source.Read(oids, func(oid string, data []byte) error {
		if next >= len(reads) || oid != reads[next].entry.OID {
			return errUnasked
		}
		p := reads[next]
		next++
		if data == nil {
			data = []byte{}
		}
		writeErr = b.out.Write(p.page, b.renderFile(p, data))
		return writeErr
	})
	switch {
	case writeErr != nil:
		return writeErr
	case err != nil:
		return sourceError(err)
	case next < len(reads):
		return sourceError(errShortRead)
	}
	return nil
}

func (b *builder) writeIndexes() error {
	top, dirs := b.directories()
	for _, d := range dirs {
		if !segmentsFit(d.row.Path) {
			continue
		}
		page := DirPage(d.row.Path)
		b.paths = append(b.paths, page)
		if err := b.out.Write(page, RenderDirectory(b.in.Site, d.row.Path, d.rows)); err != nil {
			return err
		}
	}
	listed, unmatched := b.listRows()
	if err := b.out.Write(FilesPage, RenderFiles(b.in.Site, listed, unmatched)); err != nil {
		return err
	}
	if err := b.out.Write(ChangesPage, RenderChanges(b.in.Site, b.changes, b.pagePaths)); err != nil {
		return err
	}
	charts, err := b.writeCharts()
	if err != nil {
		return err
	}
	worst := slices.DeleteFunc(slices.Clone(listed), func(r Row) bool { return r.Total-r.Hit <= 0 })
	slices.SortStableFunc(worst, byUncovered)
	names := make([]string, len(unmatched))
	for i, r := range unmatched {
		names[i] = r.Path
	}
	home := Home{
		Site: b.in.Site, SHA: b.in.SHA, At: b.in.At, Score: b.in.Record.Score,
		Metrics: b.metrics(), Status: b.in.Status, Charts: charts,
		Top: top, Worst: worst[:min(len(worst), HomeFiles)], FileCount: len(b.files),
		Changes: b.changes, Unmatched: names, Pages: b.pagePaths,
	}
	return b.out.Write(HomePage, RenderHome(home))
}

func (b *builder) fileRow(f SnapshotFile) Row {
	r := Row{Name: path.Base(*f.Path), Path: *f.Path, Page: b.pagePaths[*f.Path], Kind: f.Kind}
	if f.Line != nil {
		r.Hit, r.Total = f.Line[0], f.Line[1]
	}
	return r
}

func (b *builder) directories() ([]Row, []*dirSummary) {
	byPath := map[string]*dirSummary{}
	var top []Row
	for _, f := range b.files {
		if f.Path == nil {
			continue
		}
		row := b.fileRow(f)
		parent := path.Dir(row.Path)
		if parent == "." {
			top = append(top, row)
			continue
		}
		for d := parent; d != "."; d = path.Dir(d) {
			s, ok := byPath[d]
			if !ok {
				s = &dirSummary{row: Row{Name: path.Base(d), Path: d, Dir: true}}
				byPath[d] = s
			}
			s.row.Hit += row.Hit
			s.row.Total += row.Total
			if row.Kind == lines.KindGo {
				s.row.Kind = lines.KindGo
			}
		}
		byPath[parent].rows = append(byPath[parent].rows, row)
	}
	dirs := slices.SortedFunc(maps.Values(byPath), func(x, y *dirSummary) int { return strings.Compare(x.row.Path, y.row.Path) })
	for _, d := range dirs {
		if parent := path.Dir(d.row.Path); parent != "." {
			byPath[parent].rows = append(byPath[parent].rows, d.row)
		} else {
			top = append(top, d.row)
		}
	}
	slices.SortStableFunc(top, byKindAndName)
	return top, dirs
}

func (b *builder) listRows() ([]Row, []Row) {
	var listed, unmatched []Row
	for _, f := range b.files {
		r := Row{Name: f.ReportPath, Path: f.ReportPath, Kind: f.Kind}
		if f.Line != nil {
			r.Hit, r.Total = f.Line[0], f.Line[1]
		}
		if f.Path == nil {
			unmatched = append(unmatched, r)
			continue
		}
		r.Name, r.Path, r.Page = *f.Path, *f.Path, b.pagePaths[*f.Path]
		listed = append(listed, r)
	}
	return listed, unmatched
}

func (b *builder) writeCharts() ([]Chart, error) {
	points := slices.Clone(b.in.Points)
	slices.SortStableFunc(points, func(x, y chart.Point) int { return x.At.Compare(y.At) })
	var charts []Chart
	for _, r := range Ranges(points, b.in.At) {
		trend := chart.Trend{Branch: b.in.Site.Branch, Caption: strings.ToLower(r.Label), Points: r.Points, Min: b.in.Record.Thresholds.MinCoverage}
		light := chart.RenderTrend(trend, chart.Light)
		if light == nil {
			continue
		}
		c := Chart{Label: r.Label, Alt: chart.TrendAltText(trend), Light: "charts/trend-" + r.Name + "-light.svg", Dark: "charts/trend-" + r.Name + "-dark.svg"}
		if err := b.out.Write(c.Light, light); err != nil {
			return nil, err
		}
		if err := b.out.Write(c.Dark, chart.RenderTrend(trend, chart.Dark)); err != nil {
			return nil, err
		}
		b.paths = append(b.paths, c.Light, c.Dark)
		charts = append(charts, c)
	}
	return charts, nil
}

func (b *builder) metrics() [][3]string {
	first, measured := "Statements", false
	for _, f := range b.files {
		if f.Kind != "" {
			measured = true
			if f.Kind != lines.KindGo {
				first = "Lines"
			}
		}
	}
	if !measured {
		first = "Lines"
	}
	rec := b.in.Record
	var out [][3]string
	for _, m := range []struct {
		name   string
		metric *record.Metric
	}{{first, rec.Line}, {"Branches", rec.Branch}, {"Functions", rec.Function}} {
		if m.metric != nil {
			out = append(out, [3]string{m.name, countText(m.metric.Hit), countText(m.metric.Total)})
		}
	}
	return out
}

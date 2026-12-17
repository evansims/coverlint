package report

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evansims/coverlint/internal/chart"
	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/repopath"
	"github.com/evansims/coverlint/internal/source"
)

const (
	buildSHA1 = "1111111111111111111111111111111111111111"
	buildSHA2 = "2222222222222222222222222222222222222222"
	buildSHA3 = "3333333333333333333333333333333333333333"
	oneSource = "package a\n\nfunc One() {}\nvar x = 1\n"
)

var (
	buildSite = Site{Repo: "evansims/coverlint", ServerURL: "https://github.com", Branch: "main"}
	buildAt   = time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
)

var _ Source = (*source.Repo)(nil)

type fault struct {
	call int
	at   int
	kind string
}

type memSource struct {
	entries  []source.Entry
	blobs    map[string][]byte
	calls    [][]string
	filesErr error
	fault    *fault
}

func (s *memSource) Files() ([]source.Entry, error) {
	if s.filesErr != nil {
		return nil, s.filesErr
	}
	return slices.Clone(s.entries), nil
}

func (s *memSource) Read(oids []string, visit func(string, []byte) error) error {
	call := len(s.calls)
	s.calls = append(s.calls, slices.Clone(oids))
	for i, oid := range oids {
		if f := s.fault; f != nil && f.call == call && f.at == i {
			switch f.kind {
			case "fail":
				return errors.New("git cat-file stopped before answering")
			case "stop":
				return nil
			case "wrong":
				oid = strings.Repeat("e", 40)
			}
		}
		data, ok := s.blobs[oid]
		if !ok && oid != strings.Repeat("e", 40) {
			return fmt.Errorf("no object %s", oid)
		}
		if len(data) == 0 {
			data = nil
		}
		if err := visit(oid, slices.Clone(data)); err != nil {
			return err
		}
	}
	return nil
}

func (s *memSource) asked() []string {
	var all []string
	for _, c := range s.calls {
		all = append(all, c...)
	}
	return all
}

type memSink struct {
	files  map[string][]byte
	writes []string
	failOn string
	err    error
}

func newSink() *memSink {
	return &memSink{files: map[string][]byte{}}
}

func (s *memSink) Exists(path string) bool {
	_, ok := s.files[path]
	return ok
}

func (s *memSink) Write(path string, data []byte) error {
	if path == s.failOn {
		return s.err
	}
	if old, ok := s.files[path]; ok && bytes.Equal(old, data) {
		return nil
	}
	s.files[path] = bytes.Clone(data)
	s.writes = append(s.writes, path)
	return nil
}

func (s *memSink) wrote(prefix string) []string {
	var out []string
	for _, w := range s.writes {
		if strings.HasPrefix(w, prefix) {
			out = append(out, w)
		}
	}
	return out
}

func (s *memSink) page(path string) string {
	return string(s.files[path])
}

type world struct {
	tree     map[string]string
	files    []record.File
	lines    []lines.File
	noLines  bool
	score    float64
	branch   *record.Metric
	function *record.Metric
	minimum  *float64
}

func metric(hit, total int64) *record.Metric {
	return &record.Metric{Hit: hit, Total: total}
}

func baseWorld() *world {
	return &world{
		tree: map[string]string{
			"go.mod":     "module example.com/m\n",
			"README.md":  "# m\n",
			"a/one.go":   oneSource,
			"a/two.go":   "package a\n",
			"b/three.go": "package b\nvar y = 2\n",
		},
		files: []record.File{
			{Path: "example.com/m/a/one.go", Line: metric(3, 4)},
			{Path: "example.com/m/a/two.go", Line: metric(1, 2)},
			{Path: "example.com/m/b/three.go", Line: metric(2, 2)},
			{Path: "example.com/m/c/gone.go", Line: metric(0, 5)},
		},
		lines: []lines.File{
			{Path: "example.com/m/a/one.go", Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 1}, {2, 2, 0}, {3, 4, 1}}},
			{Path: "example.com/m/b/three.go", Kind: lines.KindGo, Lines: [][3]int64{{1, 2, 1}}},
		},
		score: 60,
	}
}

func oidOf(content string) string {
	return fmt.Sprintf("%x", sha1.Sum([]byte(content)))
}

func (w *world) source() *memSource {
	src := &memSource{blobs: map[string][]byte{}}
	for p, content := range w.tree {
		src.entries = append(src.entries, source.Entry{Path: p, OID: oidOf(content), Size: int64(len(content))})
		src.blobs[oidOf(content)] = []byte(content)
	}
	slices.SortFunc(src.entries, func(a, b source.Entry) int { return strings.Compare(a.Path, b.Path) })
	return src
}

func (w *world) input(t *testing.T, sha string, at time.Time) (Input, *memSource) {
	t.Helper()
	var hit, total int64
	for _, f := range w.files {
		if f.Line != nil {
			hit += f.Line.Hit
			total += f.Line.Total
		}
	}
	rec := &record.Record{
		Schema: record.Schema, Tool: "dev", Score: w.score, Line: metric(hit, total),
		Branch: w.branch, Function: w.function,
		Thresholds: record.Thresholds{MinCoverage: w.minimum},
		Violations: []string{}, Files: slices.Clone(w.files),
	}
	if err := rec.Validate(); err != nil {
		t.Fatalf("fixture record: %v", err)
	}
	var data *lines.Data
	if !w.noLines {
		data = &lines.Data{Schema: lines.Schema, Files: slices.Clone(w.lines)}
		if err := data.Validate(); err != nil {
			t.Fatalf("fixture line data: %v", err)
		}
	}
	src := w.source()
	return Input{
		Site: buildSite, SHA: sha, At: at, Record: rec, Lines: data,
		Status: []string{"Passes every minimum."}, Source: src,
	}, src
}

func (w *world) next(t *testing.T, sha string, at time.Time, prev Result, before float64) (Input, *memSource) {
	t.Helper()
	in, src := w.input(t, sha, at)
	snap, err := DecodeSnapshot(prev.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	in.Previous, in.Comparable, in.Changes, in.Before = snap, true, prev.Changes, &before
	return in, src
}

func mustBuild(t *testing.T, in Input, sink *memSink) Result {
	t.Helper()
	res, err := Build(in, sink)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err := DecodeSnapshot(res.Snapshot); err != nil {
		t.Fatalf("DecodeSnapshot rejects the built snapshot: %v\n%s", err, res.Snapshot)
	}
	return res
}

func snapshotOf(t *testing.T, res Result) map[string]SnapshotFile {
	t.Helper()
	snap, err := DecodeSnapshot(res.Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]SnapshotFile{}
	for _, f := range snap.Files {
		files[f.ID()] = f
	}
	return files
}

func pageOf(t *testing.T, res Result, path string) string {
	t.Helper()
	f, ok := snapshotOf(t, res)[path]
	if !ok || f.Page == nil {
		t.Fatalf("snapshot has no page for %s", path)
	}
	return f.Page.SHA
}

func TestBuildFirst(t *testing.T) {
	w := baseWorld()
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	res := mustBuild(t, in, sink)

	wantWrites := []string{
		"tree/a/two.go.md", "tree/a/one.go.md", "tree/b/three.go.md",
		"tree/a/README.md", "tree/b/README.md", FilesPage, ChangesPage, HomePage,
	}
	if !slices.Equal(sink.writes, wantWrites) {
		t.Errorf("writes = %q, want %q", sink.writes, wantWrites)
	}
	wantPaths := []string{"tree/a/README.md", "tree/a/one.go.md", "tree/a/two.go.md", "tree/b/README.md", "tree/b/three.go.md"}
	if !slices.Equal(res.Paths, wantPaths) {
		t.Errorf("Paths = %q, want %q", res.Paths, wantPaths)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("Warnings = %q", res.Warnings)
	}
	wantCalls := [][]string{{oidOf(w.tree["go.mod"])}, {oidOf(oneSource), oidOf(w.tree["b/three.go"])}}
	if !slices.EqualFunc(src.calls, wantCalls, slices.Equal) {
		t.Errorf("Read calls = %q, want %q", src.calls, wantCalls)
	}

	files := snapshotOf(t, res)
	if len(files) != 4 {
		t.Fatalf("snapshot has %d files, want 4", len(files))
	}
	for path, kind := range map[string]string{"a/one.go": "go", "a/two.go": "", "b/three.go": "go"} {
		f := files[path]
		if f.Page == nil || f.Page.SHA != buildSHA1 || len(f.Page.Inputs) != 64 || f.Kind != kind {
			t.Errorf("%s = %+v, page %+v", path, f, f.Page)
		}
	}
	if f := files["a/one.go"]; *f.Line != [2]int64{3, 4} || f.ReportPath != "example.com/m/a/one.go" {
		t.Errorf("a/one.go = %+v", f)
	}
	gone, ok := files[unmatchedPrefix+"example.com/m/c/gone.go"]
	if !ok || gone.Path != nil || gone.Page != nil || *gone.Line != [2]int64{0, 5} {
		t.Errorf("unmatched file = %+v", gone)
	}
	if !strings.Contains(string(res.Snapshot), `"path":null`) {
		t.Errorf("snapshot has no null path:\n%s", res.Snapshot)
	}

	changes := DecodeChanges(res.Changes)
	if len(changes) != 1 || changes[0].SHA != buildSHA1 || len(changes[0].Files) != 0 || changes[0].Score[0] != nil || *changes[0].Score[1] != 60 {
		t.Errorf("changes = %s", res.Changes)
	}

	if page := sink.page("tree/a/one.go.md"); !strings.Contains(page, "```diff\n+     1  package a\n-     2\n") {
		t.Errorf("one.go page has no coloured source:\n%s", page)
	}
	if page := sink.page("tree/a/two.go.md"); strings.Contains(page, "## Source") || !strings.Contains(page, "**50.0%** covered: 1 of 2.") {
		t.Errorf("two.go page:\n%s", page)
	}
	dir := sink.page("tree/a/README.md")
	for _, want := range []string{"**66.7%** covered: 4 of 6.", "| [one.go](one.go.md) | 75.0% |", "| [two.go](two.go.md) | 50.0% |", goNote} {
		if !strings.Contains(dir, want) {
			t.Errorf("directory page does not contain %q:\n%s", want, dir)
		}
	}
	home := sink.page(HomePage)
	for _, want := range []string{
		"**60.0%** coverage on `main`",
		"Statements: 6 of 13\n",
		"Passes every minimum.",
		"| [a/](tree/a/README.md) | 66.7% |",
		"| [b/](tree/b/README.md) | 100.0% |",
		"1 file in the coverage report matches no file in the repository",
		"`example.com/m/c/gone.go`",
		"[All 4 files](files.md)",
		"recorded 2026-12-14T10:00:00Z",
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home does not contain %q:\n%s", want, home)
		}
	}
	list := sink.page(FilesPage)
	for _, want := range []string{"\n# All 4 files\n", "| [a/one.go](tree/a/one.go.md) |", "## Not matched", "| `example.com/m/c/gone.go` |"} {
		if !strings.Contains(list, want) {
			t.Errorf("files.md does not contain %q:\n%s", want, list)
		}
	}
	if strings.Contains(home, "](tree/example.com") || strings.Contains(list, "](tree/example.com") {
		t.Error("an unmatched file is linked")
	}
	if _, ok := sink.files["tree/README.md.md"]; ok || strings.Contains(list, "go.mod") || strings.Contains(home, "go.mod") {
		t.Error("a tree file the record does not mention got a row")
	}
}

func TestBuildUnchangedPush(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	in2, src := w.next(t, buildSHA2, buildAt.Add(24*time.Hour), first, 60)
	sink.writes = nil
	res := mustBuild(t, in2, sink)
	if want := []string{ChangesPage, HomePage}; !slices.Equal(sink.writes, want) {
		t.Errorf("writes = %q, want %q", sink.writes, want)
	}
	if want := [][]string{{oidOf(w.tree["go.mod"])}}; !slices.EqualFunc(src.calls, want, slices.Equal) {
		t.Errorf("Read calls = %q, want only go.mod", src.calls)
	}
	for _, p := range []string{"a/one.go", "a/two.go", "b/three.go"} {
		if got := pageOf(t, res, p); got != buildSHA1 {
			t.Errorf("%s page sha = %s, want the first push", p, got)
		}
	}
	if !slices.Equal(res.Paths, first.Paths) {
		t.Errorf("Paths = %q, want %q", res.Paths, first.Paths)
	}
	if snapshotOf(t, res)["a/one.go"].Page.Inputs != snapshotOf(t, first)["a/one.go"].Page.Inputs {
		t.Error("the digest changed with the commit or the time")
	}
	if changes := DecodeChanges(res.Changes); len(changes) != 2 || changes[1].SHA != buildSHA2 || len(changes[1].Files) != 0 {
		t.Errorf("changes = %s", res.Changes)
	}
}

func oneFileChanged(w *world) {
	w.tree["a/one.go"] = oneSource + "var z = 3\n"
	w.files[0].Line = metric(4, 5)
	w.lines[0].Lines = [][3]int64{{1, 1, 1}, {2, 2, 0}, {3, 5, 1}}
	w.score = 65
}

func TestBuildOneFileChanged(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	oneFileChanged(w)
	in2, src := w.next(t, buildSHA2, buildAt.Add(24*time.Hour), first, 60)
	sink.writes = nil
	res := mustBuild(t, in2, sink)
	if got, want := sink.wrote("tree/"), []string{"tree/a/one.go.md", "tree/a/README.md"}; !slices.Equal(got, want) {
		t.Errorf("tree writes = %q, want %q", got, want)
	}
	if want := []string{oidOf(w.tree["go.mod"]), oidOf(w.tree["a/one.go"])}; !slices.Equal(src.asked(), want) {
		t.Errorf("asked for %q, want %q", src.asked(), want)
	}
	if got := pageOf(t, res, "a/one.go"); got != buildSHA2 {
		t.Errorf("changed page sha = %s", got)
	}
	if got := pageOf(t, res, "b/three.go"); got != buildSHA1 {
		t.Errorf("unchanged page sha = %s", got)
	}
	page := sink.page("tree/a/one.go.md")
	row := "| 2026-12-15 | ▲ 5.0 | 80.0% | direct push [`2222222`](https://github.com/evansims/coverlint/commit/" + buildSHA2 + ") |"
	if !strings.Contains(page, historyHeader+"\n"+row+"\n\n") {
		t.Errorf("page has no single history row %q:\n%s", row, page)
	}
	if !strings.Contains(page, "/blob/"+buildSHA2+"/a/one.go") {
		t.Errorf("page does not link the new commit:\n%s", page)
	}
}

func TestBuildCountsChanged(t *testing.T) {
	w := baseWorld()
	w.lines[0].Counts = true
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	w.lines[0].Lines = [][3]int64{{1, 1, 7}, {2, 2, 0}, {3, 4, 1}}
	in2, src := w.next(t, buildSHA2, buildAt.Add(time.Hour), first, 60)
	sink.writes = nil
	res := mustBuild(t, in2, sink)
	if got, want := sink.wrote("tree/"), []string{"tree/a/one.go.md"}; !slices.Equal(got, want) {
		t.Errorf("tree writes = %q, want %q", got, want)
	}
	if want := []string{oidOf(w.tree["go.mod"]), oidOf(oneSource)}; !slices.Equal(src.asked(), want) {
		t.Errorf("asked for %q, want %q", src.asked(), want)
	}
	if got := pageOf(t, res, "a/one.go"); got != buildSHA2 {
		t.Errorf("page sha = %s", got)
	}
	if !strings.Contains(sink.page("tree/a/one.go.md"), "+     1     7x  package a") {
		t.Errorf("page does not show the new count:\n%s", sink.page("tree/a/one.go.md"))
	}
}

func TestBuildMissingPage(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	delete(sink.files, "tree/b/three.go.md")
	in2, src := w.next(t, buildSHA2, buildAt.Add(time.Hour), first, 60)
	sink.writes = nil
	res := mustBuild(t, in2, sink)
	if got, want := sink.wrote("tree/"), []string{"tree/b/three.go.md"}; !slices.Equal(got, want) {
		t.Errorf("tree writes = %q, want %q", got, want)
	}
	if want := []string{oidOf(w.tree["go.mod"]), oidOf(w.tree["b/three.go"])}; !slices.Equal(src.asked(), want) {
		t.Errorf("asked for %q, want %q", src.asked(), want)
	}
	if pageOf(t, res, "b/three.go") != buildSHA2 || pageOf(t, res, "a/one.go") != buildSHA1 {
		t.Errorf("page shas = %s", res.Snapshot)
	}
	if snapshotOf(t, res)["b/three.go"].Page.Inputs != snapshotOf(t, first)["b/three.go"].Page.Inputs {
		t.Error("a rewritten page with the same inputs has a different digest")
	}
}

func TestBuildRenamed(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	w.files[2].Line = metric(1, 2)
	w.lines[1].Lines = [][3]int64{{1, 1, 1}, {2, 2, 0}}
	in2, _ := w.next(t, buildSHA2, buildAt.Add(time.Hour), first, 60)
	second := mustBuild(t, in2, sink)
	if !strings.Contains(sink.page("tree/b/three.go.md"), "2222222") {
		t.Fatalf("old path has no history row:\n%s", sink.page("tree/b/three.go.md"))
	}

	w.tree["c/three.go"] = w.tree["b/three.go"]
	delete(w.tree, "b/three.go")
	w.files[2].Path = "example.com/m/c/three.go"
	w.lines[1].Path = "example.com/m/c/three.go"
	in3, _ := w.next(t, buildSHA3, buildAt.Add(2*time.Hour), second, 60)
	res := mustBuild(t, in3, sink)
	for _, gone := range []string{"tree/b/three.go.md", "tree/b/README.md"} {
		if slices.Contains(res.Paths, gone) {
			t.Errorf("Paths keeps %s: %q", gone, res.Paths)
		}
	}
	for _, kept := range []string{"tree/c/three.go.md", "tree/c/README.md", "tree/a/one.go.md"} {
		if !slices.Contains(res.Paths, kept) {
			t.Errorf("Paths lacks %s: %q", kept, res.Paths)
		}
	}
	page := sink.page("tree/c/three.go.md")
	if strings.Contains(page, "2222222") || strings.Count(page, "| added |") != 1 || strings.Count(page, "\n| 2026-") != 1 {
		t.Errorf("renamed page history:\n%s", page)
	}
	changes := DecodeChanges(res.Changes)
	last := changes[len(changes)-1]
	if last.Added != 1 || last.Removed != 1 {
		t.Errorf("rename change = %+v", last)
	}
}

func TestBuildNoLines(t *testing.T) {
	w := baseWorld()
	w.noLines = true
	w.branch, w.function = metric(1, 2), metric(3, 4)
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	res := mustBuild(t, in, sink)
	if want := []string{oidOf(w.tree["go.mod"])}; !slices.Equal(src.asked(), want) {
		t.Errorf("asked for %q, want only go.mod", src.asked())
	}
	for _, p := range []string{"tree/a/one.go.md", "tree/a/two.go.md", "tree/b/three.go.md"} {
		if page := sink.page(p); page == "" || strings.Contains(page, "## Source") || strings.Contains(page, "```") {
			t.Errorf("%s:\n%s", p, page)
		}
	}
	for id, f := range snapshotOf(t, res) {
		if f.Kind != "" || (f.Path != nil) != (f.Page != nil) {
			t.Errorf("%q = %+v", id, f)
		}
	}
	if home := sink.page(HomePage); !strings.Contains(home, "Lines: 6 of 13 · Branches: 1 of 2 · Functions: 3 of 4\n") {
		t.Errorf("home metrics:\n%s", home)
	}
}

func TestBuildMetricNames(t *testing.T) {
	w := baseWorld()
	w.lines[1].Kind = lines.KindLines
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	mustBuild(t, in, sink)
	if home := sink.page(HomePage); !strings.Contains(home, "Lines: 6 of 13\n") {
		t.Errorf("home metrics with a lines file:\n%s", home)
	}
}

func TestBuildLargeBlob(t *testing.T) {
	w := baseWorld()
	w.tree["a/one.go"] = oneSource + strings.Repeat("/", MaxPageBytes)
	three := "package b\nvar y = 2\n"
	w.tree["b/three.go"] = three + strings.Repeat("x", MaxPageBytes-len(three))
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	mustBuild(t, in, sink)
	if slices.Contains(src.asked(), oidOf(w.tree["a/one.go"])) {
		t.Error("a blob over MaxPageBytes was read")
	}
	if !slices.Contains(src.asked(), oidOf(w.tree["b/three.go"])) {
		t.Error("a blob of exactly MaxPageBytes was not read")
	}
	if page := sink.page("tree/a/one.go.md"); !strings.Contains(page, "## Source\n\n"+largeBlobText+"\n") {
		t.Errorf("large page:\n%s", page)
	}
}

func TestBuildEmptyBlob(t *testing.T) {
	w := baseWorld()
	w.tree["b/three.go"] = ""
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	mustBuild(t, in, sink)
	if page := sink.page("tree/b/three.go.md"); !strings.Contains(page, "## Source\n\n"+emptyText) {
		t.Errorf("empty file page:\n%s", page)
	}
}

func TestBuildNotComparable(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)

	oneFileChanged(w)
	in2, _ := w.next(t, buildSHA2, buildAt.Add(time.Hour), first, 60)
	in2.Comparable = false
	sink.writes = nil
	res := mustBuild(t, in2, sink)
	changes := DecodeChanges(res.Changes)
	last := changes[len(changes)-1]
	if len(changes) != 2 || last.SHA != buildSHA2 || len(last.Files) != 0 || *last.Score[0] != 60 || *last.Score[1] != 65 {
		t.Errorf("changes = %s", res.Changes)
	}
	if got, want := sink.wrote("tree/"), []string{"tree/a/one.go.md", "tree/a/README.md"}; !slices.Equal(got, want) {
		t.Errorf("tree writes = %q, want %q", got, want)
	}
	if pageOf(t, res, "b/three.go") != buildSHA1 || pageOf(t, res, "a/two.go") != buildSHA1 {
		t.Errorf("matching pages were not reused: %s", res.Snapshot)
	}
	if strings.Contains(sink.page("tree/a/one.go.md"), "## History") {
		t.Error("a push that is not comparable added a history row")
	}
}

func TestBuildRerun(t *testing.T) {
	w := baseWorld()
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	first := mustBuild(t, in, sink)
	oneFileChanged(w)
	in2, _ := w.next(t, buildSHA2, buildAt.Add(time.Hour), first, 60)
	second := mustBuild(t, in2, sink)

	in3, src := w.next(t, buildSHA2, buildAt.Add(2*time.Hour), second, 0)
	in3.Comparable, in3.Before = false, nil
	sink.writes = nil
	res := mustBuild(t, in3, sink)
	changes := DecodeChanges(res.Changes)
	if len(changes) != 2 || changes[0].SHA != buildSHA1 || changes[1].SHA != buildSHA2 {
		t.Fatalf("changes = %s", res.Changes)
	}
	last := changes[1]
	want := []FileChange{{Path: "a/one.go", Was: pair(3, 4), Now: pair(4, 5)}}
	if *last.Score[0] != 60 || !reflect.DeepEqual(last.Files, want) {
		t.Errorf("re-run line = %s", res.Changes)
	}
	if got := sink.wrote("tree/"); len(got) != 0 {
		t.Errorf("a re-run of the same data rewrote %q", got)
	}
	if want := []string{oidOf(w.tree["go.mod"])}; !slices.Equal(src.asked(), want) {
		t.Errorf("a re-run of the same data asked for %q, want only go.mod", src.asked())
	}
	if last.At != "2026-12-14T11:00:00Z" {
		t.Errorf("re-run line at = %s, want the first run's time", last.At)
	}
	if pageOf(t, res, "a/one.go") != buildSHA2 || pageOf(t, res, "b/three.go") != buildSHA1 {
		t.Errorf("page shas after a re-run: %s", res.Snapshot)
	}
}

func TestBuildSourceError(t *testing.T) {
	sinkErr := errors.New("disk full")
	cases := []struct {
		name    string
		setup   func(*Input, *memSource, *memSink)
		source  bool
		written []string
	}{
		{"files", func(_ *Input, s *memSource, _ *memSink) {
			s.filesErr = errors.New("git ls-tree could not list the commit's files")
		}, true, nil},
		{"go.mod read", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 0, at: 0, kind: "fail"} }, true, nil},
		{"go.mod wrong object", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 0, at: 0, kind: "wrong"} }, true, nil},
		{"go.mod short", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 0, at: 0, kind: "stop"} }, true, nil},
		{"page read", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 1, at: 1, kind: "fail"} }, true, []string{"tree/a/two.go.md", "tree/a/one.go.md"}},
		{"page wrong object", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 1, at: 1, kind: "wrong"} }, true, []string{"tree/a/two.go.md", "tree/a/one.go.md"}},
		{"page short", func(_ *Input, s *memSource, _ *memSink) { s.fault = &fault{call: 1, at: 1, kind: "stop"} }, true, []string{"tree/a/two.go.md", "tree/a/one.go.md"}},
		{"sink on a read page", func(_ *Input, _ *memSource, k *memSink) { k.failOn = "tree/b/three.go.md" }, false, []string{"tree/a/two.go.md", "tree/a/one.go.md"}},
		{"sink on a page", func(_ *Input, _ *memSource, k *memSink) { k.failOn = "tree/a/two.go.md" }, false, nil},
		{"sink on a directory", func(_ *Input, _ *memSource, k *memSink) { k.failOn = "tree/b/README.md" }, false, nil},
		{"sink on files.md", func(_ *Input, _ *memSource, k *memSink) { k.failOn = FilesPage }, false, nil},
		{"sink on changes.md", func(_ *Input, _ *memSource, k *memSink) { k.failOn = ChangesPage }, false, nil},
		{"sink on the home page", func(_ *Input, _ *memSource, k *memSink) { k.failOn = HomePage }, false, nil},
		{"sink on a light chart", func(_ *Input, _ *memSource, k *memSink) { k.failOn = "charts/trend-3-months-light.svg" }, false, nil},
		{"sink on a dark chart", func(_ *Input, _ *memSource, k *memSink) { k.failOn = "charts/trend-3-months-dark.svg" }, false, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := baseWorld()
			in, src := w.input(t, buildSHA1, buildAt)
			in.Points = []chart.Point{{At: buildAt.Add(-2 * time.Hour), Value: 50}, {At: buildAt.Add(-time.Hour), Value: 60}}
			sink := newSink()
			sink.err = sinkErr
			tc.setup(&in, src, sink)
			_, err := Build(in, sink)
			if err == nil {
				t.Fatal("Build succeeded")
			}
			if errors.Is(err, ErrSource) != tc.source {
				t.Errorf("errors.Is(%v, ErrSource) = %v", err, !tc.source)
			}
			if !tc.source && !errors.Is(err, sinkErr) {
				t.Errorf("error %v is not the sink's", err)
			}
			if strings.Contains(err.Error(), "package") {
				t.Errorf("error carries file content: %v", err)
			}
			if tc.written != nil && !slices.Equal(sink.writes, tc.written) {
				t.Errorf("writes = %q, want %q", sink.writes, tc.written)
			}
			if tc.source && tc.written == nil && len(sink.writes) != 0 {
				t.Errorf("writes = %q, want none", sink.writes)
			}
		})
	}
}

func TestBuildUnencodableChange(t *testing.T) {
	in, _ := baseWorld().input(t, buildSHA1, buildAt)
	in.Before = num(math.NaN())
	sink := newSink()
	if _, err := Build(in, sink); err == nil || errors.Is(err, ErrSource) || len(sink.writes) != 0 {
		t.Errorf("Build with a NaN score before = %v, writes %q", err, sink.writes)
	}
}

func TestBuildCharts(t *testing.T) {
	w := baseWorld()
	w.minimum = num(50)
	in, _ := w.input(t, buildSHA1, buildAt)
	day := 24 * time.Hour
	in.Points = []chart.Point{
		{At: buildAt.Add(-5 * day), Value: 60},
		{At: buildAt.Add(-200 * day), Value: 40},
		{At: buildAt.Add(-10 * day), Value: 55},
		{At: buildAt.Add(-150 * day), Value: 45},
	}
	given := slices.Clone(in.Points)
	sink := newSink()
	res := mustBuild(t, in, sink)
	if !slices.Equal(in.Points, given) {
		t.Error("Build reordered the caller's points")
	}
	want := []string{
		"charts/trend-3-months-dark.svg", "charts/trend-3-months-light.svg",
		"charts/trend-30-pushes-dark.svg", "charts/trend-30-pushes-light.svg",
	}
	charts := slices.DeleteFunc(slices.Clone(res.Paths), func(p string) bool { return !strings.HasPrefix(p, "charts/") })
	if !slices.Equal(charts, want) {
		t.Errorf("chart paths = %q, want %q", charts, want)
	}
	if got := sink.wrote("charts/"); len(got) != 4 {
		t.Errorf("chart writes = %q", got)
	}
	light := sink.page("charts/trend-3-months-light.svg")
	if !strings.HasPrefix(light, "<svg") || light == sink.page("charts/trend-3-months-dark.svg") {
		t.Errorf("light and dark charts are not two SVGs")
	}
	trend := chart.Trend{Branch: "main", Caption: "last 3 months", Points: []chart.Point{given[2], given[0]}, Min: w.minimum}
	if light != string(chart.RenderTrend(trend, chart.Light)) {
		t.Error("the 3-month chart is not drawn from the sorted points of its range")
	}
	home := sink.page(HomePage)
	for _, want := range []string{
		`srcset="charts/trend-3-months-dark.svg"`, `src="charts/trend-3-months-light.svg"`,
		`srcset="charts/trend-30-pushes-dark.svg"`, `src="charts/trend-30-pushes-light.svg"`,
		"<details><summary>Last 30 pushes</summary>",
		`alt="` + attr(chart.TrendAltText(trend)) + `"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home does not contain %q:\n%s", want, home)
		}
	}
	if strings.Index(home, "trend-3-months") > strings.Index(home, "trend-30-pushes") {
		t.Error("the 3-month chart is not first")
	}
}

func TestBuildDeterministic(t *testing.T) {
	run := func() (Result, *memSink) {
		w := baseWorld()
		in, _ := w.input(t, buildSHA1, buildAt)
		in.Points = []chart.Point{{At: buildAt.Add(-time.Hour), Value: 1}, {At: buildAt.Add(-2 * time.Hour), Value: 2}, {At: buildAt.Add(-time.Hour), Value: 3}}
		sink := newSink()
		return mustBuild(t, in, sink), sink
	}
	a, sinkA := run()
	for range 5 {
		b, sinkB := run()
		if !slices.Equal(sinkA.writes, sinkB.writes) {
			t.Fatalf("write order differs: %q, %q", sinkA.writes, sinkB.writes)
		}
		for p, data := range sinkA.files {
			if !bytes.Equal(data, sinkB.files[p]) {
				t.Errorf("%s differs between runs", p)
			}
		}
		if !bytes.Equal(a.Snapshot, b.Snapshot) || !bytes.Equal(a.Changes, b.Changes) || !slices.Equal(a.Paths, b.Paths) {
			t.Error("results differ between runs")
		}
	}
}

func TestBuildModules(t *testing.T) {
	w := &world{tree: map[string]string{
		"go.mod":      "module example.com/root\n",
		"main.go":     "package main\n",
		"sub/go.mod":  "module example.com/sub\n",
		"sub/x.go":    "package sub\n",
		"big/go.mod":  "module example.com/big\n//" + strings.Repeat("x", 1<<20),
		"big/y.go":    "package big\n",
		"big2/go.mod": "module example.com/big2\n//" + strings.Repeat("y", 1<<20),
	}, score: 50}
	for i := range repopath.MaxModules + 1 {
		w.tree[fmt.Sprintf("a/m%03d/go.mod", i)] = fmt.Sprintf("module example.com/a%d\n", i)
	}
	for _, p := range []string{"example.com/root/main.go", "example.com/sub/x.go", "example.com/big/y.go"} {
		w.files = append(w.files, record.File{Path: p, Line: metric(1, 1)})
		w.lines = append(w.lines, lines.File{Path: p, Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 1}}})
	}
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	res := mustBuild(t, in, sink)
	modules := src.calls[0]
	if len(modules) != repopath.MaxModules-2 || modules[0] != oidOf(w.tree["go.mod"]) || modules[1] != oidOf(w.tree["sub/go.mod"]) {
		t.Errorf("go.mod read call has %d objects, starting %q", len(modules), modules[:2])
	}
	for _, p := range []string{"big/go.mod", "big2/go.mod", "a/m496/go.mod", "a/m500/go.mod"} {
		if slices.Contains(src.asked(), oidOf(w.tree[p])) {
			t.Errorf("read %s, which is over 1 MiB or past the 500 nearest the root", p)
		}
	}
	if !slices.Contains(modules, oidOf(w.tree["a/m495/go.mod"])) {
		t.Error("did not read a/m495/go.mod")
	}
	want := []string{
		"The pushed commit has 505 go.mod files, so only the 500 nearest the root were read to match Go files to the repository",
		"2 go.mod files are larger than 1 MiB and were not read, so their Go files may not be matched",
	}
	if !slices.Equal(res.Warnings, want) {
		t.Errorf("Warnings = %q, want %q", res.Warnings, want)
	}
	files := snapshotOf(t, res)
	for _, p := range []string{"main.go", "sub/x.go"} {
		if _, ok := files[p]; !ok {
			t.Errorf("%s is not matched: %s", p, res.Snapshot)
		}
	}
	if home := sink.page(HomePage); !strings.Contains(home, "| [main.go](tree/main.go.md) | 100.0% |") {
		t.Errorf("home does not list the root file:\n%s", home)
	}
}

func TestBuildLargeModule(t *testing.T) {
	w := baseWorld()
	w.tree["huge/go.mod"] = "module example.com/huge\n//" + strings.Repeat("x", 1<<20)
	in, src := w.input(t, buildSHA1, buildAt)
	res := mustBuild(t, in, newSink())
	want := []string{"1 go.mod file is larger than 1 MiB and was not read, so its Go files may not be matched"}
	if !slices.Equal(res.Warnings, want) || slices.Contains(src.asked(), oidOf(w.tree["huge/go.mod"])) {
		t.Errorf("Warnings = %q, asked %q", res.Warnings, src.asked())
	}
}

func TestBuildLongNames(t *testing.T) {
	long := strings.Repeat("l", MaxPageName-len(".go.md")+1) + ".go"
	for n, want := range map[int]string{
		1: "1 file has a name too long for a page, so it is listed without one",
		2: "2 files have names too long for a page, so they are listed without one",
	} {
		w := baseWorld()
		var paths []string
		for i := range n {
			p := "a/" + strings.Repeat("m", i) + long
			paths = append(paths, p)
			w.tree[p] = "package a\n"
			w.files = append(w.files, record.File{Path: "example.com/m/" + p, Line: metric(0, 4)})
			w.lines = append(w.lines, lines.File{Path: "example.com/m/" + p, Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 0}}})
		}
		in, src := w.input(t, buildSHA1, buildAt)
		sink := newSink()
		res := mustBuild(t, in, sink)
		if !slices.Equal(res.Warnings, []string{want}) {
			t.Errorf("Warnings = %q, want %q", res.Warnings, want)
		}
		if got := sink.wrote("tree/a/"); len(got) != 3 {
			t.Errorf("tree/a writes = %q", got)
		}
		if slices.Contains(src.asked(), oidOf("package a\n")) {
			t.Error("read the blob of a file with no page")
		}
		for _, p := range paths {
			if f, ok := snapshotOf(t, res)[p]; !ok || f.Page != nil {
				t.Errorf("%s = %+v", p, f)
			}
			if dir := sink.page("tree/a/README.md"); !strings.Contains(dir, "| `"+path.Base(p)+"` | 0.0% |") {
				t.Errorf("directory page does not list %s unlinked:\n%s", p, dir)
			}
			if list := sink.page(FilesPage); !strings.Contains(list, "| `"+p+"` | 0.0% |") {
				t.Errorf("files.md does not list %s unlinked:\n%s", p, list)
			}
		}
		if dir := sink.page("tree/a/README.md"); !strings.Contains(dir, fmt.Sprintf("covered: 4 of %d.", 6+4*n)) {
			t.Errorf("directory totals leave out the files with no page:\n%s", dir)
		}
		if len(res.Paths) != 5 {
			t.Errorf("Paths = %q", res.Paths)
		}
	}
}

func TestBuildMostUncovered(t *testing.T) {
	w := baseWorld()
	w.tree["a/aa.go"] = "package a\n\n"
	w.files[1].Line = metric(0, 2)
	w.files = append(w.files, record.File{Path: "example.com/m/a/aa.go", Line: metric(1, 2)})
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	mustBuild(t, in, sink)
	want := "## Most uncovered\n\n| File | Coverage | Bar | Covered | Total | Uncovered |\n| :--- | ---: | :--- | ---: | ---: | ---: |\n" +
		"| [a/two.go](tree/a/two.go.md) | 0.0% | ░░░░░░░░░░ | 0 | 2 | 2 |\n" +
		"| [a/aa.go](tree/a/aa.go.md) | 50.0% | █████░░░░░ | 1 | 2 | 1 |\n" +
		"| [a/one.go](tree/a/one.go.md) | 75.0% | ███████░░░ | 3 | 4 | 1 |\n\n" +
		goNote + "\n\n[All 5 files](files.md)\n\n"
	if home := sink.page(HomePage); !strings.Contains(home, want) {
		t.Errorf("home does not contain %q:\n%s", want, home)
	}

	w = baseWorld()
	for i := range w.files {
		w.files[i].Line = metric(w.files[i].Line.Total, w.files[i].Line.Total)
	}
	w.lines[0].Lines = [][3]int64{{1, 1, 1}, {3, 4, 1}}
	in, _ = w.input(t, buildSHA1, buildAt)
	sink = newSink()
	mustBuild(t, in, sink)
	if home := sink.page(HomePage); strings.Contains(home, "## Most uncovered") || !strings.Contains(home, "\n[All 4 files](files.md)\n") {
		t.Errorf("home with nothing uncovered has a Most uncovered section or no file list link:\n%s", home)
	}
}

func TestBuildSharedBlob(t *testing.T) {
	content := "package p\nvar v = 1\n"
	w := &world{tree: map[string]string{"x/a.go": content, "y/b.go": content}, score: 50}
	for _, p := range []string{"x/a.go", "y/b.go"} {
		w.files = append(w.files, record.File{Path: p, Line: metric(1, 1)})
		w.lines = append(w.lines, lines.File{Path: p, Kind: lines.KindGo, Lines: [][3]int64{{2, 2, 1}}})
	}
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	mustBuild(t, in, sink)
	if want := [][]string{{oidOf(content), oidOf(content)}}; !slices.EqualFunc(src.calls, want, slices.Equal) {
		t.Errorf("Read calls = %q, want %q", src.calls, want)
	}
	for _, p := range []string{"tree/x/a.go.md", "tree/y/b.go.md"} {
		if !strings.Contains(sink.page(p), "+     2  var v = 1\n") {
			t.Errorf("%s:\n%s", p, sink.page(p))
		}
	}
}

func TestBuildDirectories(t *testing.T) {
	w := &world{tree: map[string]string{
		"x/y/z.go": "package y\n",
		"x/w.txt":  "w\n",
		"x/n.go":   "package x\n",
	}, score: 50}
	w.files = []record.File{
		{Path: "x/y/z.go", Line: metric(1, 2)},
		{Path: "x/w.txt", Line: metric(3, 4)},
		{Path: "x/n.go"},
	}
	w.lines = []lines.File{
		{Path: "x/y/z.go", Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 1}}},
		{Path: "x/w.txt", Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 1}}},
	}
	in, _ := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	res := mustBuild(t, in, sink)
	if want := []string{"tree/x/README.md", "tree/x/n.go.md", "tree/x/w.txt.md", "tree/x/y/README.md", "tree/x/y/z.go.md"}; !slices.Equal(res.Paths, want) {
		t.Errorf("Paths = %q, want %q", res.Paths, want)
	}
	x := sink.page("tree/x/README.md")
	for _, want := range []string{"**66.7%** covered: 4 of 6.", "| [y/](y/README.md) | 50.0% |", "| [w.txt](w.txt.md) | 75.0% |", "| [n.go](n.go.md) | n/a |", goNote} {
		if !strings.Contains(x, want) {
			t.Errorf("x page does not contain %q:\n%s", want, x)
		}
	}
	if strings.Index(x, "[y/]") > strings.Index(x, "[w.txt]") {
		t.Errorf("subdirectories are not first:\n%s", x)
	}
	if home := sink.page(HomePage); !strings.Contains(home, "| [x/](tree/x/README.md) | 66.7% |") || strings.Contains(home, "tree/x/y/README.md") {
		t.Errorf("home top rows:\n%s", home)
	}
	if f := snapshotOf(t, res)["x/n.go"]; f.Line != nil || f.Page == nil {
		t.Errorf("x/n.go = %+v", f)
	}
}

func TestBuildManyFiles(t *testing.T) {
	w := &world{tree: map[string]string{"go.mod": "module example.com/big\n"}, score: 50}
	for i := range record.MaxFiles {
		p := fmt.Sprintf("pkg/d%03d/f%05d.go", i%100, i)
		w.tree[p] = fmt.Sprintf("package d%03d\n// %d\n", i%100, i)
		w.files = append(w.files, record.File{Path: "example.com/big/" + p, Line: metric(int64(i%3), 2)})
		if i%100 == 0 {
			w.lines = append(w.lines, lines.File{Path: "example.com/big/" + p, Kind: lines.KindGo, Lines: [][3]int64{{1, 2, 1}}})
		}
	}
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()
	start := time.Now()
	res, err := Build(in, sink)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	in2, _ := w.next(t, buildSHA2, buildAt.Add(time.Hour), res, 50)
	sink.writes = nil
	start = time.Now()
	res2, err := Build(in2, sink)
	elapsed += time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeSnapshot(res2.Snapshot); err != nil {
		t.Fatalf("DecodeSnapshot rejects the second snapshot: %v", err)
	}
	if elapsed > 30*time.Second {
		t.Errorf("two builds of %d files took %v", len(w.files), elapsed)
	}
	if len(src.calls) != 2 || len(src.calls[1]) != 200 {
		t.Errorf("Read calls: %d, page reads %d", len(src.calls), len(src.calls[len(src.calls)-1]))
	}
	if got := sink.wrote("tree/"); len(got) != 0 {
		t.Errorf("an unchanged second build wrote %d tree pages", len(got))
	}
}

var filePageGoldens = map[int]string{
	1: "b10ce2a2eeabfb10d46fe188fb6801f7613399340ae0801d85b84d5300d742e1",
}

func TestFilePageFormat(t *testing.T) {
	names, err := filepath.Glob(filepath.Join("testdata", "pages", "file-*.md"))
	if err != nil || len(names) == 0 {
		t.Fatalf("no file page golden files: %v", err)
	}
	slices.Sort(names)
	h := sha256.New()
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(h, "%d:%s\n%d:", len(filepath.Base(name)), filepath.Base(name), len(data)); err != nil {
			t.Fatal(err)
		}
		h.Write(data)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != filePageGoldens[pageFormat] {
		t.Errorf("the file page changed: raise pageFormat and update this hash (%d: %q)", pageFormat, got)
	}
}

func TestPageInputs(t *testing.T) {
	base := func() *plannedPage {
		return &plannedPage{
			file:    &SnapshotFile{Kind: lines.KindGo, Line: pair(1, 2)},
			page:    "tree/a.go.md",
			entry:   source.Entry{Path: "a.go", OID: oidOf("a")},
			lines:   &lines.File{Path: "a.go", Kind: lines.KindGo, Lines: [][3]int64{{1, 2, 1}}},
			read:    true,
			history: []HistoryRow{{At: "2026-12-14T10:00:00Z", SHA: buildSHA1, PR: &PullRequest{Number: 3, Title: "t"}, Was: pair(0, 2), Now: pair(1, 2)}},
		}
	}
	mutations := map[string]func(*Site, *plannedPage){
		"repo":        func(s *Site, _ *plannedPage) { s.Repo = "evansims/other" },
		"split":       func(s *Site, _ *plannedPage) { s.Repo, s.ServerURL = buildSite.Repo+"h", "ttps://github.com" },
		"server":      func(s *Site, _ *plannedPage) { s.ServerURL = "https://ghe.example" },
		"page":        func(_ *Site, p *plannedPage) { p.page = "tree/a.go~.md" },
		"blob":        func(_ *Site, p *plannedPage) { p.entry.OID = oidOf("b") },
		"kind":        func(_ *Site, p *plannedPage) { p.file.Kind = "" },
		"no totals":   func(_ *Site, p *plannedPage) { p.file.Line = nil },
		"totals":      func(_ *Site, p *plannedPage) { p.file.Line = pair(2, 2) },
		"no lines":    func(_ *Site, p *plannedPage) { p.lines = nil },
		"counts":      func(_ *Site, p *plannedPage) { p.lines.Counts = true },
		"run":         func(_ *Site, p *plannedPage) { p.lines.Lines = [][3]int64{{1, 2, 0}} },
		"more runs":   func(_ *Site, p *plannedPage) { p.lines.Lines = [][3]int64{{1, 1, 1}, {2, 2, 1}} },
		"not read":    func(_ *Site, p *plannedPage) { p.read, p.skipped = false, largeBlobText },
		"no history":  func(_ *Site, p *plannedPage) { p.history = nil },
		"history at":  func(_ *Site, p *plannedPage) { p.history[0].At = "2026-12-15T10:00:00Z" },
		"history sha": func(_ *Site, p *plannedPage) { p.history[0].SHA = buildSHA2 },
		"history pr":  func(_ *Site, p *plannedPage) { p.history[0].PR = nil },
		"pr title":    func(_ *Site, p *plannedPage) { p.history[0].PR = &PullRequest{Number: 3, Title: "u"} },
		"pr number":   func(_ *Site, p *plannedPage) { p.history[0].PR = &PullRequest{Number: 4, Title: "t"} },
		"was":         func(_ *Site, p *plannedPage) { p.history[0].Was = nil },
		"now":         func(_ *Site, p *plannedPage) { p.history[0].Now = pair(2, 2) },
	}
	want := pageInputs(buildSite, base())
	if want != pageInputs(buildSite, base()) || len(want) != 64 {
		t.Fatalf("pageInputs = %q is not stable", want)
	}
	sameDay := base()
	sameDay.history[0].At = "2026-12-14T23:59:59Z"
	if pageInputs(buildSite, sameDay) != want {
		t.Error("a history row's time of day changes the digest, though the page shows only the date")
	}
	other := base()
	other.entry.Path, other.lines.Path = "elsewhere.go", "elsewhere.go"
	if pageInputs(buildSite, other) != want {
		t.Error("the digest covers the line data's path")
	}
	seen := map[string]string{}
	for name, mutate := range mutations {
		site, p := buildSite, base()
		mutate(&site, p)
		got := pageInputs(site, p)
		if got == want {
			t.Errorf("%s does not change the digest", name)
		}
		if prior, dup := seen[got]; dup {
			t.Errorf("%s and %s hash alike", name, prior)
		}
		seen[got] = name
	}
}

func TestBuildLongDirectoryNames(t *testing.T) {
	long := strings.Repeat("d", MaxPageName+1)
	w := baseWorld()
	paths := []string{"a/" + long + "/x.go", "a/" + long + "/sub/y.go"}
	for _, p := range paths {
		w.tree[p] = "package x\n"
		w.files = append(w.files, record.File{Path: "example.com/m/" + p, Line: metric(1, 4)})
		w.lines = append(w.lines, lines.File{Path: "example.com/m/" + p, Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 0}}})
	}
	in, src := w.input(t, buildSHA1, buildAt)
	sink := newSink()

	res := mustBuild(t, in, sink)

	if want := []string{"2 files have names too long for a page, so they are listed without one"}; !slices.Equal(res.Warnings, want) {
		t.Errorf("Warnings = %q, want %q", res.Warnings, want)
	}
	for _, p := range append(slices.Clone(res.Paths), sink.writes...) {
		if strings.Contains(p, long) {
			t.Errorf("wrote or kept %s", p)
		}
	}
	if slices.Contains(src.asked(), oidOf("package x\n")) {
		t.Error("read the blob of a file with no page")
	}
	dir := sink.page("tree/a/README.md")
	if !strings.Contains(dir, "| `"+long+"/` | 25.0% |") || !strings.Contains(dir, "covered: 6 of 14.") {
		t.Errorf("tree/a/README.md does not list the long directory unlinked with its totals:\n%s", dir)
	}
	list := sink.page(FilesPage)
	for _, p := range paths {
		if !strings.Contains(list, "| `"+p+"` | 25.0% |") {
			t.Errorf("files.md does not list %s unlinked:\n%s", p, list)
		}
		if f, ok := snapshotOf(t, res)[p]; !ok || f.Page != nil {
			t.Errorf("%s = %+v", p, f)
		}
	}
}

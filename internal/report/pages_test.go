package report

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

var reportSite = Site{Repo: "evansims/coverlint", ServerURL: "https://github.com", Branch: "main"}

const (
	hostileTitle = "](http://e) <img src=x> | **b** www.e.example"
	hostileFile  = "a|b``c].go"
	commitURL    = "https://github.com/evansims/coverlint/commit/" + pageSHA
)

var longName = strings.Repeat("n", MaxPageName-len(".md"))

func TestHomeFilesLink(t *testing.T) {
	h := homePage()
	h.Worst = nil
	page := string(RenderHome(h))
	if strings.Contains(page, "## Most uncovered") || !strings.Contains(page, "\n[All 33 files](files.md)\n") {
		t.Errorf("home with no uncovered files:\n%s", page)
	}
	h.FileCount = 0
	if page := string(RenderHome(h)); strings.Contains(page, "(files.md)") {
		t.Errorf("home with no files links the file list:\n%s", page)
	}
}

func TestPagePaths(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  map[string]string
	}{
		{"plain", []string{"a/b.go", "main.go"}, map[string]string{"a/b.go": "tree/a/b.go.md", "main.go": "tree/main.go.md"}},
		{"directory page", []string{"docs/README", "docs/x.go"}, map[string]string{"docs/README": "tree/docs/README~.md", "docs/x.go": "tree/docs/x.go.md"}},
		{"directory page in another case", []string{"docs/readme", "docs/x.go"}, map[string]string{"docs/readme": "tree/docs/readme~.md", "docs/x.go": "tree/docs/x.go.md"}},
		{"directory", []string{"a", "a.md/x.go"}, map[string]string{"a": "tree/a~.md", "a.md/x.go": "tree/a.md/x.go.md"}},
		{"parent directory", []string{"a", "A.md/b/x.go"}, map[string]string{"a": "tree/a~.md", "A.md/b/x.go": "tree/A.md/b/x.go.md"}},
		{"case", []string{"foo.go", "Foo.go"}, map[string]string{"Foo.go": "tree/Foo.go.md", "foo.go": "tree/foo.go~.md"}},
		{"renamed name taken", []string{"a", "a~", "a.md/x.go"}, map[string]string{"a": "tree/a~~.md", "a~": "tree/a~.md", "a.md/x.go": "tree/a.md/x.go.md"}},
		{"three of a kind", []string{"x.go", "X.go", "X.GO"}, map[string]string{"X.GO": "tree/X.GO.md", "X.go": "tree/X.go~.md", "x.go": "tree/x.go~~.md"}},
		{"repeated path", []string{"a.go", "a.go"}, map[string]string{"a.go": "tree/a.go.md"}},
		{"name too long", []string{"a/" + longName, "a/" + longName + "x", "b.go"}, map[string]string{"a/" + longName: "tree/a/" + longName + ".md", "b.go": "tree/b.go.md"}},
		{"renamed name too long", []string{"d/N" + longName[1:], "d/" + longName}, map[string]string{"d/N" + longName[1:]: "tree/d/N" + longName[1:] + ".md"}},
		{"directory name too long", []string{"a/" + strings.Repeat("d", MaxPageName+1) + "/x.go", strings.Repeat("e", MaxPageName+1) + "/f/y.go", "b.go"}, map[string]string{"b.go": "tree/b.go.md"}},
		{"directory name at the limit", []string{strings.Repeat("d", MaxPageName) + "/x.go"}, map[string]string{strings.Repeat("d", MaxPageName) + "/x.go": "tree/" + strings.Repeat("d", MaxPageName) + "/x.go.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PagePaths(tt.files)
			if !maps.Equal(got, tt.want) {
				t.Errorf("PagePaths(%q) = %v, want %v", tt.files, got, tt.want)
			}
			reversed := slices.Clone(tt.files)
			slices.Reverse(reversed)
			if again := PagePaths(reversed); !maps.Equal(again, got) {
				t.Errorf("PagePaths depends on input order: %v and %v", got, again)
			}
		})
	}
	if got := DirPage("a/b"); got != "tree/a/b/README.md" {
		t.Errorf("DirPage(%q) = %q", "a/b", got)
	}
	if got := DirPage(""); got != HomePage {
		t.Errorf("DirPage(%q) = %q", "", got)
	}
}

func TestBar(t *testing.T) {
	tests := []struct {
		tenths int64
		filled int
	}{
		{1000, 10},
		{980, 9},
		{896, 8},
		{99, 0},
		{0, 0},
		{1200, 10},
		{-5, 0},
	}
	for _, tt := range tests {
		got := bar(tt.tenths)
		if n := strings.Count(got, "█"); n != tt.filled || strings.Count(got, "░") != 10-tt.filled {
			t.Errorf("bar(%d) = %q, want %d filled of 10", tt.tenths, got, tt.filled)
		}
	}
}

func fileRow(path string, hit, total int64, kind string) Row {
	return Row{Name: path[strings.LastIndexByte(path, '/')+1:], Path: path, Page: "tree/" + path + ".md", Kind: kind, Hit: hit, Total: total}
}

func listRow(path string, hit, total int64, kind string) Row {
	r := fileRow(path, hit, total, kind)
	r.Name = path
	return r
}

func dirRow(path string, hit, total int64, kind string) Row {
	return Row{Name: path[strings.LastIndexByte(path, '/')+1:], Path: path, Kind: kind, Hit: hit, Total: total, Dir: true}
}

func worstRows() []Row {
	return []Row{
		listRow("internal/publish/store.go", 317, 339, "go"),
		listRow("internal/coverage/output.go", 135, 143, "go"),
		listRow("internal/coverage/coverage.go", 220, 227, "go"),
		listRow("internal/coverage/discover.go", 60, 67, "go"),
		listRow("internal/coverage/sarif.go", 89, 92, "go"),
		listRow("internal/coverage/config.go", 92, 94, "go"),
		listRow("internal/coverage/record.go", 41, 43, "go"),
		listRow("internal/record/record.go", 156, 158, "go"),
		listRow("cmd/coverlint/main.go", 9, 10, "go"),
		listRow("internal/patch/diff.go", 97, 98, "go"),
	}
}

func rowPaths(rows []Row) []string {
	paths := make([]string, len(rows))
	for i, r := range rows {
		paths[i] = r.Path
	}
	return paths
}

func homeChanges() []Change {
	return []Change{
		{
			SHA: pageSHA, At: "2026-12-14T22:55:01Z", PR: &PullRequest{Number: 55, Title: "chore(release): refuse to release from a branch other than main"},
			Score: [2]*float64{num(98.01), num(98.04)}, Up: 2, Down: 1,
			Files: []FileChange{
				{Path: "internal/publish/store.go", Was: pair(310, 339), Now: pair(317, 339)},
				{Path: "internal/coverage/output.go", Was: pair(136, 143), Now: pair(135, 143)},
				{Path: "internal/coverage/sarif.go", Was: pair(88, 92), Now: pair(89, 92)},
			},
		},
		{SHA: pageSHA2, At: "2026-12-14T22:36:00Z", PR: &PullRequest{Number: 54, Title: "chore(release): bring the v1.5.0 changelog and SHA pins to main"}, Score: [2]*float64{num(98.0), num(98.01)}, Files: []FileChange{}},
		{
			SHA: pageSHA3, At: "2026-12-14T17:44:10Z", Score: [2]*float64{num(97.62), num(98.0)}, Added: 1,
			Files: []FileChange{{Path: "internal/coverage/record.go", Now: pair(41, 43)}},
		},
		{
			SHA: pageSHA, At: "2026-12-14T17:17:00Z", PR: &PullRequest{Number: 52, Title: "fix: match a longer report path only under the report's common root"},
			Score: [2]*float64{num(98.1), num(97.62)}, Down: 1, Removed: 1,
			Files: []FileChange{
				{Path: "internal/coverage/discover.go", Was: pair(64, 67), Now: pair(60, 67)},
				{Path: "internal/coverage/legacy.go", Was: pair(4, 4)},
			},
		},
		{SHA: pageSHA2, At: "2026-12-14T08:02:00Z", Score: [2]*float64{nil, num(98.1)}, Added: 33, Files: []FileChange{}},
		{SHA: pageSHA3, At: "2026-12-13T08:00:00Z", Score: [2]*float64{nil, num(97)}, Files: []FileChange{}},
	}
}

func homePage() Home {
	worst := worstRows()
	return Home{
		Site:    reportSite,
		SHA:     pageSHA,
		At:      time.Date(2026, 12, 14, 22, 55, 1, 0, time.UTC),
		Score:   98.04,
		Metrics: [][3]string{{"Statements", "2,750", "2,806"}, {"Branches", "410", "455"}},
		Status:  []string{"Passes the 90.0% minimum for statements."},
		Charts: []Chart{
			{Label: "Last 3 months", Alt: "Line chart of coverage on main over the last 3 months, from 97.0% to 98.0%.", Light: "charts/trend-light.svg", Dark: "charts/trend-dark.svg"},
			{Label: "All time", Alt: "Line chart of coverage on main since the first record, from 97.0% to 98.0%.", Light: "charts/all-light.svg", Dark: "charts/all-dark.svg"},
		},
		Top: []Row{
			dirRow("cmd", 9, 10, "go"),
			dirRow("internal", 2741, 2796, "go"),
			fileRow("install.sh", 4, 5, "lines"),
		},
		Worst:     worst,
		FileCount: 33,
		Changes:   homeChanges(),
		Pages:     PagePaths(rowPaths(worst)),
	}
}

func failingHome() Home {
	h := homePage()
	h.Score = 85.04
	h.Metrics = h.Metrics[:1]
	h.Status = []string{"> [!CAUTION]\n> Coverage is 85.0%, below the 90.0% minimum for statements."}
	h.Charts = nil
	h.Changes = h.Changes[:2]
	h.Unmatched = []string{"vendor/gen/b.go", "github.com/other/mod/a.go", "build/out.js"}
	return h
}

func directoryRows() []Row {
	return []Row{
		fileRow("internal/publish/store.go", 317, 339, "go"),
		dirRow("internal/publish/testdata", 0, 0, "lines"),
		fileRow("internal/publish/publish.sh", 40, 52, "lines"),
		dirRow("internal/publish/branch", 761, 784, "go"),
		fileRow("internal/publish/doc.go", 0, 0, "go"),
		dirRow("internal/publish/assets", 13, 13, "lines"),
		fileRow("internal/publish/comment.go", 216, 217, "go"),
	}
}

func allRows() []Row {
	return []Row{
		listRow("internal/md/md.go", 13, 13, "go"),
		listRow("internal/coverage/output.go", 135, 143, "go"),
		listRow("internal/doc.go", 0, 0, "go"),
		listRow("web/app.ts", 3, 10, "lines"),
		listRow("internal/coverage/discover.go", 60, 67, "go"),
		listRow("internal/publish/store.go", 317, 339, "go"),
		listRow("internal/coverage/coverage.go", 220, 227, "go"),
	}
}

func unmatchedRows() []Row {
	return []Row{
		{Name: "vendor/gen/b.go", Path: "vendor/gen/b.go", Kind: "go", Hit: 1, Total: 4},
		{Name: "build/www.example.js", Path: "build/www.example.js", Kind: "lines", Hit: 0, Total: 9},
	}
}

func changesRows() []Change {
	head := homeChanges()
	rows := append(head[:3:3],
		Change{SHA: "not-a-sha", At: "yesterday", PR: &PullRequest{Number: 0, Title: "ignored"}, Score: [2]*float64{num(98), nil}, Up: -4, Down: -1, More: -7},
		Change{
			SHA: strings.ToUpper(pageSHA), At: "2026-12-14T19:30:00+02:00", PR: &PullRequest{Number: 53}, Score: [2]*float64{num(97.61), num(97.64)},
			Up: 1, Down: 2, Added: 1, Removed: 1, More: 2000,
			Files: []FileChange{
				{Path: "internal/coverage/config.go", Was: pair(90, 94), Now: pair(92, 94)},
				{Path: "internal/gone.go", Was: pair(1, 2), Now: pair(0, 2)},
				{Path: "vendor/gen/b.go", Unmatched: true, Was: pair(1, 4), Now: pair(0, 4)},
				{Path: "internal/coverage/record.go", Was: pair(40, 43), Now: pair(41, 43)},
			},
		},
		head[3],
		Change{SHA: pageSHA2, At: "2026-12-14T15:00:00Z", Score: [2]*float64{num(97.6), num(97.6)}, Files: []FileChange{
			{Path: "internal/empty.go", Was: pair(0, 0), Now: pair(0, 0)},
			{Path: "internal/record/record.go", Was: pair(156, 158), Now: pair(156, 158)},
		}},
	)
	return append(rows, head[4:]...)
}

func changePages() map[string]string {
	return PagePaths(append(rowPaths(worstRows()), "internal/empty.go", "vendor/gen/b.go"))
}

func TestRenderPagesGolden(t *testing.T) {
	tests := []struct {
		name string
		page func() []byte
	}{
		{"home", func() []byte { return RenderHome(homePage()) }},
		{"home-failing", func() []byte { return RenderHome(failingHome()) }},
		{"directory", func() []byte { return RenderDirectory(reportSite, "internal/publish", directoryRows()) }},
		{"files", func() []byte { return RenderFiles(reportSite, allRows(), unmatchedRows()) }},
		{"changes", func() []byte { return RenderChanges(reportSite, changesRows(), changePages()) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goldenPage(t, tt.name, tt.page())
		})
	}
}

func TestRenderKeepsInputOrder(t *testing.T) {
	rows, unmatched := allRows(), unmatchedRows()
	RenderFiles(reportSite, rows, unmatched)
	if !slices.Equal(rows, allRows()) || !slices.Equal(unmatched, unmatchedRows()) {
		t.Error("RenderFiles reordered its input")
	}
	dir := directoryRows()
	RenderDirectory(reportSite, "internal/publish", dir)
	if !slices.Equal(dir, directoryRows()) {
		t.Error("RenderDirectory reordered its input")
	}
	h := failingHome()
	RenderHome(h)
	if !slices.Equal(h.Unmatched, failingHome().Unmatched) {
		t.Error("RenderHome reordered its input")
	}
}

func countPrefixed(page, prefix string) int {
	n := 0
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

func TestRowCaps(t *testing.T) {
	files := make([]Row, MaxFileRows+1)
	for i := range files {
		files[i] = listRow(fmt.Sprintf("f/%05d.go", i), int64(i%7), 10, "go")
	}
	files[7].Hit = 10
	page := string(RenderFiles(reportSite, files, nil))
	if n := countPrefixed(page, "| [f/"); n != MaxFileRows {
		t.Errorf("files page has %d rows, want %d", n, MaxFileRows)
	}
	if !strings.Contains(page, "\n\nShowing the 3,000 files with the most uncovered of 3,001.\n\n") {
		t.Error("files page does not say how many files it shows")
	}
	if strings.Contains(page, "| [f/00007.go]") {
		t.Error("files page shows the file with the fewest uncovered lines")
	}
	if page := string(RenderFiles(reportSite, files[:MaxFileRows], nil)); strings.Contains(page, "Showing") {
		t.Error("files page with exactly 3,000 files says it leaves some out")
	}

	unmatched := make([]Row, 150)
	for i := range unmatched {
		unmatched[i] = Row{Name: fmt.Sprintf("gen/%03d.go", i), Path: fmt.Sprintf("gen/%03d.go", i), Hit: 1, Total: 2}
	}
	page = string(RenderFiles(reportSite, files[:1], unmatched))
	if n := countPrefixed(page, "| `gen/"); n != MaxUnmatched {
		t.Errorf("files page lists %d unmatched files, want %d", n, MaxUnmatched)
	}
	if !strings.Contains(page, "\n\nShowing 100 of 150 entries.\n\n") {
		t.Error("files page does not say how many unmatched files it shows")
	}

	many := make([]Change, MaxChangeRows+1)
	for i := range many {
		many[i] = Change{SHA: pageSHA, At: "2026-12-14T22:55:01Z", Score: [2]*float64{num(97), num(98)}}
	}
	page = string(RenderChanges(reportSite, many, nil))
	if n := countPrefixed(page, "| 2026-12-14 22:55 |"); n != MaxChangeRows {
		t.Errorf("changes page has %d rows, want %d", n, MaxChangeRows)
	}
	if !strings.Contains(page, "\n\nOlder pushes are not shown.\n\n") {
		t.Error("changes page does not say older pushes are left out")
	}
	if page := string(RenderChanges(reportSite, many[:MaxChangeRows], nil)); strings.Contains(page, "Older pushes") {
		t.Error("changes page with exactly 1,000 rows says older pushes are left out")
	}

	h := homePage()
	h.Unmatched = make([]string, 150)
	for i := range h.Unmatched {
		h.Unmatched[i] = fmt.Sprintf("gen/%03d.go", 149-i)
	}
	page = string(RenderHome(h))
	if n := strings.Count(page, "`gen/"); n != MaxUnmatched {
		t.Errorf("home lists %d unmatched paths, want %d", n, MaxUnmatched)
	}
	if !strings.Contains(page, ", `gen/099.go` and 50 more\n") {
		t.Error("home does not say how many unmatched paths it leaves out")
	}
	if n := countPrefixed(page, "| 2026-"); n != HomeChanges {
		t.Errorf("home shows %d changes, want %d", n, HomeChanges)
	}
}

func TestDirectoryCap(t *testing.T) {
	rows := make([]Row, 3214)
	for i := range rows {
		rows[i] = fileRow(fmt.Sprintf("d/%05d.go", i), 1, 2, "go")
	}
	page := string(RenderDirectory(reportSite, "d", rows))
	if n := countPrefixed(page, "| [0"); n != MaxFileRows {
		t.Errorf("directory page has %d rows, want %d", n, MaxFileRows)
	}
	if !strings.Contains(page, "\n\nShowing 3,000 of 3,214 entries.\n\n") {
		t.Error("directory page does not say how many entries it shows")
	}
	if !strings.Contains(page, "\n\n**50.0%** covered: 3,214 of 6,428.\n\n") {
		t.Error("directory headline does not sum every row")
	}
	if strings.Contains(string(RenderDirectory(reportSite, "d", []Row{fileRow("d/a.go", 0, 0, "go")})), "covered:") {
		t.Error("a directory with no totals has a headline")
	}
}

func TestHomeDirectoryCap(t *testing.T) {
	h := homePage()
	h.Top = make([]Row, 3214)
	for i := range h.Top {
		h.Top[i] = fileRow(fmt.Sprintf("%05d.go", i), 1, 2, "go")
	}
	page := string(RenderHome(h))
	if n := countPrefixed(page, "| [0"); n != MaxFileRows {
		t.Errorf("home has %d top rows, want %d", n, MaxFileRows)
	}
	showing := strings.Index(page, "\n\nShowing 3,000 of 3,214 entries.\n\n")
	if showing < 0 || showing > strings.Index(page, "## Most uncovered") {
		t.Errorf("home does not say how many top rows it shows before the next section:\n%s", page[len(page)-3000:])
	}
	h.Top = h.Top[:MaxFileRows]
	if strings.Contains(string(RenderHome(h)), "Showing") {
		t.Error("home with exactly 3,000 top rows says it leaves some out")
	}
}

func TestGoNoteOnce(t *testing.T) {
	h := homePage()
	home := string(RenderHome(h))
	if strings.Count(home, goNote) != 1 || strings.Index(home, goNote) < strings.Index(home, "## Most uncovered") {
		t.Errorf("home with Go rows in both tables does not show the note once after the last:\n%s", home)
	}
	h.Worst = []Row{listRow("web/app.ts", 3, 10, "lines")}
	home = string(RenderHome(h))
	if strings.Count(home, goNote) != 1 || !strings.Contains(home, "| 4 | 5 | 1 |\n\n"+goNote+"\n\n## Most uncovered") {
		t.Errorf("home with Go rows only in the first table does not show the note once after it:\n%s", home)
	}
	h.Top = []Row{fileRow("install.sh", 4, 5, "lines")}
	if home := string(RenderHome(h)); strings.Contains(home, goNote) {
		t.Errorf("home with no Go rows shows the note:\n%s", home)
	}
	files := string(RenderFiles(reportSite, allRows(), unmatchedRows()))
	if strings.Count(files, goNote) != 1 || strings.Index(files, goNote) < strings.Index(files, "## Not matched") {
		t.Errorf("files page with Go rows in both tables does not show the note once after the last:\n%s", files)
	}
	files = string(RenderFiles(reportSite, allRows(), unmatchedRows()[1:]))
	if strings.Count(files, goNote) != 1 || strings.Index(files, goNote) > strings.Index(files, "## Not matched") {
		t.Errorf("files page with Go rows only in the first table does not show the note once after it:\n%s", files)
	}
}

func TestFilesHeadingCountsUnmatched(t *testing.T) {
	if page := string(RenderFiles(reportSite, allRows(), unmatchedRows())); !strings.Contains(page, "\n# All 9 files\n") {
		t.Errorf("files heading does not count the unmatched files:\n%s", page)
	}
	if page := string(RenderFiles(reportSite, nil, unmatchedRows()[:1])); !strings.Contains(page, "\n# 1 file\n") {
		t.Errorf("files heading with one unmatched file:\n%s", page)
	}
}

func backticks(s string) int {
	n := 0
	for n < len(s) && s[n] == '`' {
		n++
	}
	return n
}

func closingRun(s string, run int) int {
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		n := backticks(s[i:])
		if n == run {
			return i
		}
		i += n
	}
	return -1
}

func outsideCode(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == '\\' && i+1 < len(line):
			i += 2
		case c == '`':
			run := backticks(line[i:])
			end := closingRun(line[i+run:], run)
			if end < 0 {
				b.WriteString(line[i : i+run])
				i += run
				continue
			}
			i += run + end + run
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

func cellCount(line string) int {
	n := 0
	for i := range len(line) {
		if line[i] == '|' && (i == 0 || line[i-1] != '\\') {
			n++
		}
	}
	return n - 1
}

func checkTables(t *testing.T, name, page string) {
	t.Helper()
	columns := 0
	for _, line := range strings.Split(page, "\n") {
		if !strings.HasPrefix(line, "|") {
			columns = 0
			continue
		}
		if columns == 0 {
			columns = cellCount(line)
		}
		if n := cellCount(line); n != columns {
			t.Errorf("%s: row has %d cells, want %d: %s", name, n, columns, line)
		}
		rest := outsideCode(line)
		if strings.Contains(rest, "<") {
			t.Errorf("%s: row has an unescaped < outside code spans: %s", name, line)
		}
		if links := strings.Count(rest, "]("); strings.Count(rest, "]") != links || strings.Count(rest, "[") != links {
			t.Errorf("%s: row has a stray bracket outside code spans: %s", name, line)
		}
	}
}

func TestHostileText(t *testing.T) {
	hostile := Change{
		SHA: pageSHA, At: "2026-12-14T22:55:01Z", PR: &PullRequest{Number: 9, Title: hostileTitle},
		Score: [2]*float64{num(97), num(98)}, Up: 1, Down: 1,
		Files: []FileChange{
			{Path: hostileFile, Was: pair(1, 4), Now: pair(2, 4)},
			{Path: "x/" + hostileFile, Was: pair(2, 4), Now: pair(1, 4)},
		},
	}
	pages := PagePaths([]string{hostileFile})
	h := homePage()
	h.Changes = []Change{hostile}
	h.Pages = pages
	h.Worst = []Row{listRow(hostileFile, 1, 4, "go")}
	h.Top = []Row{dirRow("www.e.example|<b>", 1, 2, "go")}
	h.Metrics = [][3]string{{"<b>|", "1", "[2]"}}
	h.Unmatched = []string{hostileFile, "</details><script>"}
	h.Charts = append(h.Charts, Chart{Label: "</summary><script>", Alt: "\"><script>alert(1)</script>\n\nnext", Light: "a\" onerror=\"x", Dark: "b&c"})
	home := string(RenderHome(h))
	changes := string(RenderChanges(reportSite, []Change{hostile}, pages))
	files := string(RenderFiles(reportSite, []Row{listRow(hostileFile, 1, 4, "go")}, []Row{{Name: hostileFile, Path: hostileFile, Hit: 1, Total: 2}}))
	for name, page := range map[string]string{"home": home, "changes": changes, "files": files} {
		checkTables(t, name, page)
		for _, raw := range []string{"](http://e)", "<img src=x", "<b>", "<script>alert"} {
			if strings.Contains(page, raw) {
				t.Errorf("%s: page holds %q unescaped", name, raw)
			}
		}
	}
	for name, page := range map[string]string{"home": home, "changes": changes} {
		if !strings.Contains(page, "[#9 \\]\\(http://e\\) &lt;img src=x&gt; \\| \\*\\*b\\*\\* www.e.example](https://github.com/evansims/coverlint/pull/9)") {
			t.Errorf("%s: the pull request title is not escaped link text", name)
		}
		if !strings.Contains(page, "[a\\|b\\`\\`c\\].go](tree/a%7Cb%60%60c%5D.go.md) ▲ 25.0") {
			t.Errorf("%s: the linked mover is not escaped link text", name)
		}
		if !strings.Contains(page, "```x/a\\|b``c].go``` ▼ 25.0") {
			t.Errorf("%s: the unlinked mover is not a code span", name)
		}
	}
	if !strings.Contains(files, "| ```a\\|b``c].go``` | 50.0% |") {
		t.Error("files: the unmatched row is not a code span")
	}
	if !strings.Contains(home, "\n`</details><script>`, ```a|b``c].go```\n") {
		t.Error("home: unmatched paths are not code spans")
	}
	if !strings.Contains(home, "\n&lt;b&gt;\\|: 1 of \\[2\\]\n") {
		t.Error("home: metrics are not escaped")
	}
	for _, want := range []string{
		"<details><summary>&lt;/summary&gt;&lt;script&gt;</summary>\n",
		"<img alt=\"&#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;  next\" src=\"a&#34; onerror=&#34;x\">\n",
		"srcset=\"b&amp;c\">\n",
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home: chart text is not escaped, want %q", want)
		}
	}
}

func TestChangeCells(t *testing.T) {
	direct := "direct push [`9bf3a4c`](" + commitURL + ")"
	tests := []struct {
		name   string
		change Change
		want   string
	}{
		{"bad sha", Change{SHA: "abc", At: "2026-12-14T22:55:01Z", Score: [2]*float64{nil, num(50)}}, "| 2026-12-14 22:55 | direct push unknown | 50.0% | first record |  |"},
		{"no score after", Change{SHA: pageSHA, At: "nope", PR: &PullRequest{Number: 4, Title: "t"}, Score: [2]*float64{num(50), nil}}, "|  | [#4 t](https://github.com/evansims/coverlint/pull/4) |  |  |  |"},
		{"rounded change", Change{SHA: pageSHA, At: "2026-12-14T00:00:00-05:00", Score: [2]*float64{num(81.25), num(81.34)}}, "| 2026-12-14 05:00 | " + direct + " | 81.3% | ▲ 0.1 |  |"},
		{"negative pull request", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", PR: &PullRequest{Number: -3, Title: "x"}, Score: [2]*float64{num(81.3), num(81.3)}, Up: -1, More: -5}, "| 2026-12-14 00:00 | " + direct + " | 81.3% | no change |  |"},
		{"more past the largest count", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(1), num(1)}, More: math.MaxInt, Files: make([]FileChange, 4)}, "| 2026-12-14 00:00 | " + direct + " | 1.0% | no change | ` ` added, ` ` added, ` ` added and 9,223,372,036,854,775,807 more |"},
		{"score after above 100", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(50), num(1e300)}}, "| 2026-12-14 00:00 | " + direct + " |  |  |  |"},
		{"score after below 0", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(50), num(-5)}}, "| 2026-12-14 00:00 | " + direct + " |  |  |  |"},
		{"score before above 100", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(1e300), num(50)}}, "| 2026-12-14 00:00 | " + direct + " | 50.0% | first record |  |"},
		{"score before below 0", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(-5), num(50)}}, "| 2026-12-14 00:00 | " + direct + " | 50.0% | first record |  |"},
		{"scores at the bounds", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(0), num(100)}}, "| 2026-12-14 00:00 | " + direct + " | 100.0% | ▲ 100.0 |  |"},
		{"more only", Change{SHA: pageSHA, At: "2026-12-14T00:00:00Z", Score: [2]*float64{num(1), num(0.96)}, Up: 1200, More: 4}, "| 2026-12-14 00:00 | " + direct + " | 1.0% | no change | 1,200 up and 4 more |"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := string(RenderChanges(reportSite, []Change{tt.change}, nil))
			if !strings.Contains(page, "\n"+tt.want+"\n") {
				t.Errorf("row is not %q:\n%s", tt.want, page)
			}
			h := homePage()
			h.Changes = []Change{tt.change}
			if home := string(RenderHome(h)); !strings.Contains(home, "\n"+tt.want+"\n") {
				t.Errorf("home row is not %q:\n%s", tt.want, home)
			}
		})
	}
}

func TestPagesEndWithFooter(t *testing.T) {
	pages := map[string][]byte{
		"file":      RenderFile(goPage()),
		"directory": RenderDirectory(reportSite, "internal/publish", directoryRows()),
		"files":     RenderFiles(reportSite, allRows(), nil),
		"changes":   RenderChanges(reportSite, homeChanges(), nil),
	}
	for name, page := range pages {
		if !strings.HasSuffix(string(page), "\n\n"+pageFooter+"\n") {
			t.Errorf("%s page does not end with the footer:\n%s", name, page)
		}
	}
}

func TestDirectoryRowNameTooLong(t *testing.T) {
	long := strings.Repeat("d", MaxPageName+1)
	fits := strings.Repeat("f", MaxPageName)
	table := coverageTable(HomePage, "Directory", []Row{
		{Name: long, Path: "a/" + long, Dir: true, Hit: 1, Total: 2},
		{Name: "b", Path: long + "/b", Dir: true, Hit: 1, Total: 2},
		{Name: fits, Path: "a/" + fits, Dir: true, Hit: 1, Total: 2},
	}, true)
	for _, want := range []string{"| `" + long + "/` | 50.0% |", "| `b/` | 50.0% |", "| [" + fits + "/](tree/a/" + fits + "/README.md) | 50.0% |"} {
		if !strings.Contains(table, want) {
			t.Errorf("table does not contain %q:\n%s", want, table)
		}
	}
}

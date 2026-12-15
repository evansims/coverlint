package report

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/evansims/coverlint/internal/lines"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden files in testdata")

const (
	pageSHA  = "9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552"
	pageSHA2 = "37a4e2611111111111111111111111111111111a"
	pageSHA3 = "7622c8c022222222222222222222222222222222"
)

var pageSite = Site{Repo: "evansims/coverlint", ServerURL: "https://github.com", Branch: "coverlint"}

const goSource = "package store\n" +
	"\n" +
	"func Pick(a, b int) int {\n" +
	"\tif a > b {\n" +
	"\t\treturn a\n" +
	"\t}\n" +
	"\tfor a < b {\n" +
	"\t\ta++\n" +
	"\t}\n" +
	"\treturn a\n" +
	"}\n" +
	"var zero = Pick(0, 0)\n"

func goldenPage(t *testing.T, name string, got []byte) {
	t.Helper()
	file := filepath.Join("testdata", "pages", name+".md")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs from %s:\n%s", name, file, got)
	}
}

func goPage() FilePage {
	return FilePage{
		Site:     pageSite,
		Path:     "internal/store/pick.go",
		PagePath: "tree/internal/store/pick.go.md",
		SHA:      pageSHA,
		Kind:     lines.KindGo,
		Line:     pair(5, 7),
		Lines: &lines.File{Path: "internal/store/pick.go", Kind: lines.KindGo, Counts: true, Lines: [][3]int64{
			{3, 4, 1234},
			{5, 6, 0},
			{7, 7, 4},
			{8, 9, 0},
			{10, 10, 4},
			{12, 12, 1},
		}},
		Source: []byte(goSource),
		History: []HistoryRow{
			{At: "2026-12-14T10:00:00Z", SHA: pageSHA, PR: &PullRequest{Number: 55, Title: "Speed up the store"}, Was: pair(5, 8), Now: pair(5, 7)},
			{At: "2026-12-10T09:30:00Z", SHA: pageSHA2, Was: pair(5, 8), Now: pair(5, 8)},
			{At: "2026-12-01T08:00:00Z", SHA: pageSHA3, PR: &PullRequest{Number: 47, Title: "Add the store"}, Now: pair(5, 8)},
		},
	}
}

func TestRenderFileGolden(t *testing.T) {
	tests := []struct {
		name string
		page func() FilePage
	}{
		{"file-go", goPage},
		{"file-go-set", func() FilePage {
			p := goPage()
			p.Lines.Counts = false
			for i := range p.Lines.Lines {
				p.Lines.Lines[i][2] = min(p.Lines.Lines[i][2], 1)
			}
			p.History = nil
			return p
		}},
		{"file-lines", func() FilePage {
			return FilePage{
				Site:     pageSite,
				Path:     "web/app.ts",
				PagePath: "tree/web/app.ts.md",
				SHA:      pageSHA,
				Kind:     lines.KindLines,
				Line:     pair(3, 3),
				Lines:    &lines.File{Path: "web/app.ts", Kind: lines.KindLines, Counts: true, Lines: [][3]int64{{1, 1, 2}, {3, 4, 2750}}},
				Source:   []byte("export function add(a, b) {\n\treturn a + b;\n}\nadd(1, 2);\n"),
			}
		}},
		{"file-no-line-data", func() FilePage {
			p := goPage()
			p.Lines = nil
			p.Source = nil
			p.History = p.History[:1]
			return p
		}},
		{"file-skipped", func() FilePage {
			p := goPage()
			p.Source = nil
			p.Skipped = "This file is larger than the report shows."
			p.History = nil
			return p
		}},
		{"file-past-end", func() FilePage {
			p := goPage()
			p.Source = []byte("package store\n\nvar x = 1\n")
			p.History = nil
			return p
		}},
		{"file-endings", func() FilePage {
			return FilePage{
				Site:     pageSite,
				Path:     "notes.txt",
				PagePath: "tree/notes.txt.md",
				SHA:      pageSHA,
				Kind:     lines.KindLines,
				Line:     pair(2, 3),
				Lines:    &lines.File{Path: "notes.txt", Kind: lines.KindLines, Lines: [][3]int64{{1, 2, 1}, {3, 3, 0}}},
				Source:   []byte("\xef\xbb\xbfa\r\nb\r\nc"),
			}
		}},
		{"file-empty", func() FilePage {
			p := goPage()
			p.Source = []byte{}
			p.History = nil
			return p
		}},
		{"file-hostile", hostilePage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			goldenPage(t, tt.name, RenderFile(tt.page()))
		})
	}
}

var hostileLines = []string{
	"```",
	"~~~",
	"</pre><script>alert(1)</script>",
	"# heading",
	"[x](http://e)",
	"\x1b[31m",
	"left \u202e right",
	strings.Repeat("y", 5000),
	"\tindented",
	"a\tb\tc",
	"```diff",
}

func hostilePage() FilePage {
	n := int64(len(hostileLines))
	return FilePage{
		Site:     pageSite,
		Path:     "x](javascript:alert(1))/`tick`|<b>.go",
		PagePath: "tree/x](javascript:alert(1))/`tick`|<b>.go.md",
		SHA:      pageSHA,
		Kind:     lines.KindGo,
		Line:     pair(1, 2),
		Lines:    &lines.File{Kind: lines.KindGo, Counts: true, Lines: [][3]int64{{1, 2, 3}, {3, n, 0}}},
		Source:   []byte(strings.Join(hostileLines, "\n") + "\n"),
		History: []HistoryRow{
			{At: "2026-12-14T10:00:00Z", SHA: pageSHA, PR: &PullRequest{Number: 9, Title: "</details> | [x](javascript:alert(1)) `y` <!-- \u202e"}, Was: pair(1, 3), Now: pair(1, 2)},
		},
	}
}

var gutterPattern = regexp.MustCompile(`^[+ -] [ 0-9]{4}[0-9]`)

func TestHostileSource(t *testing.T) {
	page := string(RenderFile(hostilePage()))
	all := strings.Split(page, "\n")
	var fences []int
	for i, line := range all {
		if strings.HasPrefix(line, "```") {
			fences = append(fences, i)
		}
	}
	if len(fences) != 2 {
		t.Fatalf("fence lines at %v, want exactly two:\n%s", fences, page)
	}
	body := all[fences[0]+1 : fences[1]]
	if len(body) != len(hostileLines) {
		t.Fatalf("block has %d lines, want %d", len(body), len(hostileLines))
	}
	for _, line := range body {
		if !gutterPattern.MatchString(line) {
			t.Errorf("line %q does not start with a sign and a line number", line)
		}
	}
	if strings.ContainsRune(page, 0x1b) {
		t.Error("page holds an escape byte")
	}
	if strings.ContainsRune(page, '\u202e') {
		t.Error("page holds U+202E")
	}
	if !strings.Contains(page, "  "+strings.Repeat("y", MaxLineRunes)+"…\n") || strings.Contains(page, strings.Repeat("y", MaxLineRunes+1)) {
		t.Error("the long line is not cut to 1,000 characters and a marker")
	}
	if !strings.Contains(page, "-    10         a   b   c\n") {
		t.Error("tabs are not expanded to the next multiple of 4")
	}
}

func repeatLines(n int, line string) []byte {
	return []byte(strings.Repeat(line+"\n", n))
}

func TestSourceLimits(t *testing.T) {
	data := &lines.File{Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 0}, {3, 3, 1}}}
	tests := []struct {
		name   string
		source []byte
		want   string
	}{
		{"too many lines", repeatLines(MaxSourceLines+1, "x"), "This file has more than 10,000 lines, so its source is not shown."},
		{"page too large", repeatLines(3000, strings.Repeat("z", 150)), "This file's page would be too large, so its source is not shown."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := string(RenderFile(FilePage{Site: pageSite, Path: "big.txt", PagePath: "tree/big.txt.md", SHA: pageSHA, Kind: lines.KindLines, Line: pair(1, 2), Lines: data, Source: tt.source}))
			if strings.Contains(page, "```") {
				t.Error("page has a source block")
			}
			if !strings.Contains(page, "## Source\n\n"+tt.want+"\n") {
				t.Errorf("page does not say %q:\n%s", tt.want, page)
			}
			if !strings.Contains(page, "/blob/"+pageSHA+"/big.txt#L1)") {
				t.Error("the uncovered ranges are not listed")
			}
			if len(page) > MaxPageBytes {
				t.Errorf("page is %d bytes", len(page))
			}
		})
	}
	page := string(RenderFile(FilePage{Site: pageSite, Path: "big.txt", PagePath: "tree/big.txt.md", SHA: pageSHA, Kind: lines.KindLines, Line: pair(1, 2), Lines: data, Source: repeatLines(MaxSourceLines, "x")}))
	if !strings.Contains(page, "```diff\n") || !strings.Contains(page, "  10000  x\n") {
		t.Error("a file of exactly 10,000 lines has no source block")
	}
}

func TestNotText(t *testing.T) {
	data := &lines.File{Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 1}}}
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"invalid utf-8", "ok\n\xff\xfe\n", "This file is not text, so its source is not shown."},
		{"nul byte", "a\x00b\n", "This file is not text, so its source is not shown."},
		{"git lfs", "version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 12345\n", "This file is stored with Git LFS, so its source is not shown."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := string(RenderFile(FilePage{Site: pageSite, Path: "a.bin", PagePath: "tree/a.bin.md", SHA: pageSHA, Kind: lines.KindLines, Line: pair(1, 1), Lines: data, Source: []byte(tt.source)}))
			if strings.Contains(page, "```") {
				t.Error("page has a source block")
			}
			if !strings.Contains(page, "## Source\n\n"+tt.want+"\n") {
				t.Errorf("page does not say %q:\n%s", tt.want, page)
			}
			if strings.Contains(page, "does not fit") {
				t.Error("page says the line data does not fit")
			}
		})
	}
}

func TestRangeLinkCap(t *testing.T) {
	var runs [][3]int64
	for i := int64(1); i <= 250; i++ {
		runs = append(runs, [3]int64{2*i - 1, 2*i - 1, 0}, [3]int64{2 * i, 2 * i, 1})
	}
	page := string(RenderFile(FilePage{Site: pageSite, Path: "a.go", PagePath: "tree/a.go.md", SHA: pageSHA, Kind: lines.KindGo, Line: pair(250, 500), Lines: &lines.File{Kind: lines.KindGo, Lines: runs}}))
	if got := strings.Count(page, "#L"); got != MaxRangeLinks {
		t.Errorf("page has %d range links, want %d", got, MaxRangeLinks)
	}
	if !strings.Contains(page, "#L399) and 50 more\n") {
		t.Errorf("page does not say how many ranges it leaves out:\n%s", page)
	}
}

func TestLinks(t *testing.T) {
	if got, want := blobURL(pageSite, pageSHA, "dir with space/#1 (a)?.go"), "https://github.com/evansims/coverlint/blob/"+pageSHA+"/dir%20with%20space/%231%20%28a%29%3F.go"; got != want {
		t.Errorf("blobURL = %q, want %q", got, want)
	}
	page := string(RenderFile(FilePage{
		Site: pageSite, Path: "a/b/c.go", PagePath: "tree/a/b/c.go.md", SHA: pageSHA, Kind: lines.KindGo, Line: pair(1, 4),
		Lines: &lines.File{Kind: lines.KindGo, Lines: [][3]int64{{133, 133, 0}, {150, 150, 1}, {199, 200, 0}}},
	}))
	for _, want := range []string{
		"[133](https://github.com/evansims/coverlint/blob/" + pageSHA + "/a/b/c.go#L133)",
		"[199-200](https://github.com/evansims/coverlint/blob/" + pageSHA + "/a/b/c.go#L199-L200)",
		"[evansims/coverlint](../../../README.md) / [a](../README.md) / [b](README.md) / `c.go`\n",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page does not contain %q:\n%s", want, page)
		}
	}
	rel := []struct{ from, to, want string }{
		{"tree/a/b/c.go.md", "README.md", "../../../README.md"},
		{"tree/a/b/c.go.md", "tree/a/README.md", "../README.md"},
		{"tree/a/b/c.go.md", "tree/a/b/README.md", "README.md"},
		{"README.md", "tree/a b/x#.go.md", "tree/a%20b/x%23.go.md"},
		{"tree/a/x.go.md", "tree/b/javascript:alert(1).go.md", "../b/javascript%3Aalert%281%29.go.md"},
		{"tree/a.go.md", "tree/&lt;.go.md", "%26lt%3B.go.md"},
	}
	for _, tt := range rel {
		if got := relLink(tt.from, tt.to); got != tt.want {
			t.Errorf("relLink(%q, %q) = %q, want %q", tt.from, tt.to, got, tt.want)
		}
	}
	for dir, want := range map[string]string{"": "README.md", "a": "tree/a/README.md", "a/b": "tree/a/b/README.md"} {
		if got := DirPage(dir); got != want {
			t.Errorf("DirPage(%q) = %q, want %q", dir, got, want)
		}
	}
}

func TestHeadline(t *testing.T) {
	uncovered := func(n int64) *lines.File {
		if n == 0 {
			return &lines.File{Kind: lines.KindGo, Lines: [][3]int64{{1, 1, 1}}}
		}
		return &lines.File{Kind: lines.KindGo, Lines: [][3]int64{{1, n, 0}}}
	}
	tests := []struct {
		name string
		kind string
		line *[2]int64
		data *lines.File
		want string
	}{
		{"go", lines.KindGo, pair(317, 339), uncovered(42), "**93.5%** of statements covered: 317 of 339. 42 lines not covered."},
		{"go one line", lines.KindGo, pair(317, 339), uncovered(1), "**93.5%** of statements covered: 317 of 339. 1 line not covered."},
		{"go none uncovered", lines.KindGo, pair(339, 339), uncovered(0), "**100.0%** of statements covered: 339 of 339."},
		{"go thousands", lines.KindGo, pair(2750, 3000), uncovered(1200), "**91.7%** of statements covered: 2,750 of 3,000. 1,200 lines not covered."},
		{"lines", lines.KindLines, pair(317, 339), &lines.File{Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 0}}}, "**93.5%** of lines covered: 317 of 339."},
		{"go without line data", lines.KindGo, pair(317, 339), nil, "**93.5%** covered: 317 of 339."},
		{"no kind", "", pair(1234567, 2000000), nil, "**61.7%** covered: 1,234,567 of 2,000,000."},
		{"tie rounds as the comment does", lines.KindLines, pair(13, 16), &lines.File{Kind: lines.KindLines, Lines: [][3]int64{{1, 1, 0}}}, "**81.2%** of lines covered: 13 of 16."},
		{"no totals", lines.KindGo, nil, uncovered(3), "No totals were reported for this file."},
		{"zero total", lines.KindLines, pair(0, 0), nil, "No totals were reported for this file."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := string(RenderFile(FilePage{Site: pageSite, Path: "a.go", PagePath: "tree/a.go.md", SHA: pageSHA, Kind: tt.kind, Line: tt.line, Lines: tt.data}))
			if !strings.Contains(page, "\n\n"+tt.want+"\n\n") {
				t.Errorf("page does not hold the headline %q:\n%s", tt.want, page)
			}
		})
	}
}

func TestHistoryRows(t *testing.T) {
	rows := []HistoryRow{
		{At: "2026-12-14T10:00:00Z", SHA: pageSHA, Was: pair(9, 10), Now: pair(83, 100)},
		{At: "not a time", SHA: "abc", PR: &PullRequest{Number: 0, Title: "ignored"}, Was: pair(1, 3), Now: pair(1, 3)},
		{At: "2026-12-12T10:00:00+02:00", SHA: strings.Repeat("A", 40), PR: &PullRequest{Number: -4, Title: "ignored"}, Was: pair(1, 2)},
		{At: "2026-12-11T10:00:00Z", SHA: strings.Repeat("b", 64), PR: &PullRequest{Number: 3}, Was: pair(0, 0), Now: pair(1, 2)},
		{At: "2026-12-09T10:00:00Z", SHA: pageSHA, Was: pair(13, 16), Now: pair(813, 1000)},
		{At: "2026-12-08T10:00:00Z", SHA: pageSHA, Was: pair(1, 2), Now: pair(13, 16)},
	}
	for range 30 {
		rows = append(rows, HistoryRow{At: "2026-01-01T00:00:00Z", SHA: pageSHA, Was: pair(1, 2), Now: pair(1, 2)})
	}
	page := string(RenderFile(FilePage{Site: pageSite, Path: "a.go", PagePath: "tree/a.go.md", SHA: pageSHA, Line: pair(1, 2), History: rows}))
	for _, want := range []string{
		"| 2026-12-14 | ▼ 7.0 | 83.0% | direct push [`9bf3a4c`](https://github.com/evansims/coverlint/commit/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552) |\n",
		"|  | no change | 33.3% | direct push unknown |\n",
		"| 2026-12-12 | removed |  | direct push unknown |\n",
		"| 2026-12-11 |  | 50.0% | [#3](https://github.com/evansims/coverlint/pull/3) |\n",
		"| 2026-12-09 | ▲ 0.1 | 81.3% | direct push [`9bf3a4c`](https://github.com/evansims/coverlint/commit/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552) |\n",
		"| 2026-12-08 | ▲ 31.2 | 81.2% | direct push [`9bf3a4c`](https://github.com/evansims/coverlint/commit/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552) |\n",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page does not contain %q:\n%s", want, page)
		}
	}
	if got := strings.Count(page, "\n| "); got != HistoryRows+2 {
		t.Errorf("history table has %d lines, want %d", got, HistoryRows+2)
	}
	if strings.Contains(page, "ignored") {
		t.Error("a pull request numbered below 1 is shown")
	}
	if strings.Contains(string(RenderFile(FilePage{Site: pageSite, Path: "a.go", PagePath: "tree/a.go.md", SHA: pageSHA})), "## History") {
		t.Error("a page with no history rows has a History section")
	}
}

func TestBareNameInBreadcrumb(t *testing.T) {
	page := string(RenderFile(FilePage{Site: pageSite, Path: "a/www.example.rs", PagePath: "tree/a/www.example.rs.md", SHA: pageSHA, Line: pair(1, 2)}))
	if want := "[evansims/coverlint](../../README.md) / [a](README.md) / `www.example.rs`\n"; !strings.HasPrefix(page, want) {
		t.Errorf("breadcrumb is not %q:\n%s", want, page)
	}
}

func TestSourceText(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"a\u2028b\u2029c", "a\ufffdb\ufffdc"},
		{"a\x1bb\u202ec\rd", "a\ufffdb\ufffdc\ufffdd"},
		{"x\ty", "x   y"},
		{strings.Repeat("y", MaxLineRunes), strings.Repeat("y", MaxLineRunes)},
		{strings.Repeat("y", MaxLineRunes+1), strings.Repeat("y", MaxLineRunes) + "…"},
		{strings.Repeat("y", MaxLineRunes-1) + "\tz", strings.Repeat("y", MaxLineRunes-1) + " …"},
	}
	for _, tt := range tests {
		if got := sourceText(tt.in); got != tt.want {
			t.Errorf("sourceText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

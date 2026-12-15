package publish

import (
	"flag"
	"fmt"
	"html"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evansims/coverlint/internal/chart"
	"github.com/evansims/coverlint/internal/md"
	"github.com/evansims/coverlint/internal/record"
)

var updateGolden = flag.Bool("update", false, "rewrite the golden files in testdata")

var (
	commentHeadSHA = "37a4e26" + strings.Repeat("1", 33)
	commentBaseSHA = "7622c8c0" + strings.Repeat("2", 32)
)

const (
	commentRepo   = "evansims/coverlint"
	commentServer = "https://github.com"
	ninety        = 90.0
)

func commentBase(t *testing.T) *Latest {
	t.Helper()
	lines := map[string]record.Metric{
		"parse_jacoco.go":    {Hit: 148, Total: 148},
		"parse_gocover.go":   {Hit: 86, Total: 86},
		"parse_clover.go":    {Hit: 114, Total: 114},
		"parse_cobertura.go": {Hit: 122, Total: 122},
		"parse_lcov.go":      {Hit: 150, Total: 150},
		"suggestions.go":     {Hit: 59, Total: 88},
	}
	rec := testRecord(t, func(r *record.Record) {
		r.Passed = true
		r.Score = 97.7
		r.Line = &record.Metric{Hit: 1239, Total: 1268}
		r.Violations = nil
		r.Patch = nil
		var files []record.File
		for _, f := range r.Files {
			name := path.Base(f.Path)
			if name == "validate.go" {
				continue
			}
			if m, ok := lines[name]; ok {
				f.Line = &m
			}
			files = append(files, f)
		}
		r.Files = files
	})
	return &Latest{SHA: commentBaseSHA, At: "2026-12-12T17:00:11Z", Record: rec}
}

func commentHistory() []HistoryLine {
	lines := make([]HistoryLine, 30)
	for i := range lines {
		score := 97.7
		if i < 8 {
			score = 93
		}
		lines[i] = HistoryLine{
			SHA:   fmt.Sprintf("%040x", i+1),
			At:    time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC).AddDate(0, 0, i).Format(time.RFC3339),
			Score: score,
		}
	}
	return lines
}

func commentInput(t *testing.T, change func(r *record.Record)) CommentInput {
	t.Helper()
	return CommentInput{
		Record:     testRecord(t, change),
		Base:       commentBase(t),
		History:    commentHistory(),
		BaseBranch: "main",
		HeadSHA:    commentHeadSHA,
		PR:         39,
		Repo:       commentRepo,
		ServerURL:  commentServer,
		RunID:      123,
		DataSHA:    shaD,
		Charts:     true,
	}
}

func cleanRecord(r *record.Record) {
	lines := map[string]record.Metric{
		"validate.go":        {Hit: 21, Total: 21},
		"parse_jacoco.go":    {Hit: 156, Total: 156},
		"parse_gocover.go":   {Hit: 91, Total: 91},
		"parse_clover.go":    {Hit: 119, Total: 119},
		"parse_cobertura.go": {Hit: 127, Total: 127},
		"parse_lcov.go":      {Hit: 153, Total: 153},
		"suggestions.go":     {Hit: 59, Total: 88},
	}
	r.Passed = true
	r.Score = 97.8
	r.Line = &record.Metric{Hit: 1286, Total: 1315}
	r.Violations = nil
	for i, f := range r.Files {
		if m, ok := lines[path.Base(f.Path)]; ok {
			r.Files[i].Line = &m
		}
	}
	r.Patch.Covered = r.Patch.Total
	for i := range r.Patch.Files {
		r.Patch.Files[i].Covered = r.Patch.Files[i].Total
		r.Patch.Files[i].Uncovered = nil
	}
}

func oversizedRecord() *record.Record {
	minimum := ninety
	rec := &record.Record{
		Schema:     record.Schema,
		Tool:       "dev",
		Score:      50,
		Line:       &record.Metric{Hit: 20000, Total: 40000},
		Thresholds: record.Thresholds{MinCoverage: &minimum},
		Violations: []string{"coverage: score 50.0% < 90.0% required"},
		Patch:      &record.Patch{},
	}
	for i := range record.MaxFiles {
		p := fmt.Sprintf("src/%0196d", i)
		rec.Files = append(rec.Files, record.File{Path: p, Line: &record.Metric{Hit: 1, Total: 2}})
		if i >= record.MaxPatchFiles {
			continue
		}
		var ranges [][2]int
		for r := range 10 {
			ranges = append(ranges, [2]int{r*3 + 1, r*3 + 2})
		}
		rec.Patch.Files = append(rec.Patch.Files, record.PatchFile{Path: p, ReportPath: p, Total: 20, Uncovered: ranges})
		rec.Patch.Total += 20
	}
	return rec
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	file := filepath.Join("testdata", "comment", name+".md")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs from %s:\n%s", name, file, got)
	}
}

func TestRenderCommentGolden(t *testing.T) {
	tests := []struct {
		name string
		in   func(t *testing.T) CommentInput
	}{
		{"failing", func(t *testing.T) CommentInput { return commentInput(t, nil) }},
		{"warning", func(t *testing.T) CommentInput {
			return commentInput(t, func(r *record.Record) {
				r.Passed = true
				r.Thresholds.MinPatch = nil
				r.Violations = nil
			})
		}},
		{"clean", func(t *testing.T) CommentInput { return commentInput(t, cleanRecord) }},
		{"no-history", func(t *testing.T) CommentInput {
			in := commentInput(t, nil)
			in.Base, in.History = nil, nil
			return in
		}},
		{"charts-off", func(t *testing.T) CommentInput {
			in := commentInput(t, nil)
			in.Charts = false
			return in
		}},
		{"oversized", func(t *testing.T) CommentInput {
			in := commentInput(t, nil)
			in.Record = oversizedRecord()
			return in
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			golden(t, tt.name, RenderComment(tt.in(t)))
		})
	}
}

func TestCommentStartsWithMarker(t *testing.T) {
	for name, in := range map[string]CommentInput{"failing": commentInput(t, nil), "clean": commentInput(t, cleanRecord)} {
		if got := RenderComment(in); !strings.HasPrefix(got, Marker+"\n") {
			t.Errorf("%s: comment starts %q", name, got[:min(len(got), 40)])
		}
	}
}

func TestCommentNeverExceedsLimit(t *testing.T) {
	in := commentInput(t, nil)
	in.Record = oversizedRecord()
	got := RenderComment(in)
	footer := "<sub>Compared `7622c8c` (`main`) with `37a4e26` · [Workflow run](https://github.com/evansims/coverlint/actions/runs/123) · Coverlint</sub>\n"
	if len(got) > MaxCommentBytes {
		t.Errorf("comment is %d bytes, over %d", len(got), MaxCommentBytes)
	}
	if !strings.HasSuffix(got, footer) {
		t.Errorf("comment ends %q", got[max(0, len(got)-200):])
	}
	if !strings.Contains(got, "more files not shown") {
		t.Error("the details table was not shortened")
	}
}

func TestDeltaUsesRoundedValues(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Score = 96.65 })
	in.Base.Record.Score = 97.74
	got := RenderComment(in)
	if !strings.Contains(got, "### Coverage 96.7% ▼ 1.0 from `main`\n") {
		t.Errorf("headline missing:\n%s", got)
	}
	if !strings.Contains(got, "`main` was 97.7% at `7622c8c`.") {
		t.Errorf("status missing:\n%s", got)
	}
}

func TestNoChangeHeadline(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Score = 97.66 })
	in.Base.Record.Score = 97.74
	if got := RenderComment(in); !strings.Contains(got, "### Coverage 97.7% · no change from `main`\n") {
		t.Errorf("headline missing:\n%s", got)
	}
}

func TestRisingHeadline(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Score = 97.8 })
	if got := RenderComment(in); !strings.Contains(got, "### Coverage 97.8% ▲ 0.1 from `main`\n") {
		t.Errorf("headline missing:\n%s", got)
	}
}

func TestRangeLinks(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Patch.Files[0].Uncovered = [][2]int{{7, 8}, {27, 27}}
	})
	diff := "https://github.com/evansims/coverlint/pull/39/files#diff-5826e0b6b94e902d05737bb5203c9bc6420c6b61370c04115c3d1b3c0cb5a038"
	got := renderComment(in, true)
	for _, want := range []string{"[7–8](" + diff + "R7-R8)", "[27](" + diff + "R27)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	got = renderComment(in, false)
	for _, want := range []string{"[7–8](" + diff + ")", "[27](" + diff + ")"} {
		if !strings.Contains(got, want) {
			t.Errorf("without anchors, missing %s", want)
		}
	}
}

func TestRangeLinksAreCapped(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Patch.Files[0].Uncovered = [][2]int{{1, 1}, {3, 3}, {5, 5}, {7, 7}, {9, 9}, {11, 11}, {13, 13}, {15, 15}, {17, 17}, {19, 19}}
	})
	got := RenderComment(in)
	if !strings.Contains(got, "R15), +2 more |") || strings.Contains(got, "R17)") {
		t.Errorf("ranges not capped at 8:\n%s", got)
	}
}

func TestFullyCoveredChangedFileShowsNone(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Patch.Files[0].Covered = r.Patch.Files[0].Total
		r.Patch.Files[0].Uncovered = nil
	})
	if got := RenderComment(in); !strings.Contains(got, "| `internal/coverage/validate.go` | 78.6% | new file | none |") {
		t.Errorf("row missing:\n%s", got)
	}
}

func TestImageURLsPinTheDataCommit(t *testing.T) {
	got := RenderComment(commentInput(t, nil))
	prefix := "https://github.com/evansims/coverlint/blob/" + shaD + "/pulls/39/trend-"
	for _, theme := range []string{"light", "dark"} {
		if url := prefix + theme + ".svg?raw=true"; strings.Count(got, url) != 1 {
			t.Errorf("want %s once in:\n%s", url, got)
		}
	}
}

func TestPictureNeedsEveryCondition(t *testing.T) {
	tests := map[string]func(in *CommentInput){
		"clean":       func(in *CommentInput) { cleanRecord(in.Record) },
		"charts off":  func(in *CommentInput) { in.Charts = false },
		"no data sha": func(in *CommentInput) { in.DataSHA = "" },
		"one line":    func(in *CommentInput) { in.History = in.History[:1] },
		"no history":  func(in *CommentInput) { in.History = nil },
	}
	for name, change := range tests {
		in := commentInput(t, nil)
		change(&in)
		if got := RenderComment(in); strings.Contains(got, "<picture>") {
			t.Errorf("%s: picture shown", name)
		}
	}
	if got := RenderComment(commentInput(t, nil)); !strings.Contains(got, "<picture>") {
		t.Error("picture missing")
	}
}

func TestPictureAltTextIsEscaped(t *testing.T) {
	in := commentInput(t, nil)
	in.BaseBranch = `a"b<c>&d`
	got := RenderComment(in)
	if !strings.Contains(got, `alt="Coverage on a&#34;b&lt;c&gt;&amp;d: `) {
		t.Errorf("alt text not escaped:\n%s", got)
	}
}

func TestWarningForScoreDropOnly(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Passed = true
		r.Violations = nil
		r.Patch = nil
	})
	got := RenderComment(in)
	if !strings.Contains(got, "> [!WARNING]\n> Coverage is down 1.0 from `main`.\n") {
		t.Errorf("warning missing:\n%s", got)
	}
	if strings.Contains(got, "| File | Coverage | Change | Changed lines not covered |") {
		t.Errorf("changed files table without changed files:\n%s", got)
	}
}

func TestFailingAlertListsEveryViolation(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Violations = []string{"one", "two"} })
	if got := RenderComment(in); !strings.Contains(got, "\n\n> [!CAUTION]\n> `one`\n>\n> `two`\n\n") {
		t.Errorf("alert missing:\n%s", got)
	}
}

func TestFailingAlertWithoutViolations(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Violations = nil })
	if got := RenderComment(in); !strings.Contains(got, "\n\n> [!CAUTION]\n> Coverage checks failed.\n\n") {
		t.Errorf("alert missing:\n%s", got)
	}
}

func TestStatusWithoutMinimum(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Thresholds.MinCoverage = nil })
	if got := RenderComment(in); !strings.Contains(got, "\n\n`main` was 97.7% at `7622c8c`.\n\n") {
		t.Errorf("status missing:\n%s", got)
	}
	in.Base = nil
	if got := RenderComment(in); strings.Contains(got, "minimum") || strings.Contains(got, " was ") {
		t.Errorf("status shown:\n%s", got)
	}
}

func TestChangedFilesWithoutMeasurableLines(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Patch = &record.Patch{Files: []record.PatchFile{{Path: "README.md", ReportPath: "README.md"}}}
	})
	if got := RenderComment(in); strings.Contains(got, "Changed lines not covered") || strings.Contains(got, "README.md") {
		t.Errorf("changed files table shown:\n%s", got)
	}
}

func TestCommentShrinksChangedFilesTable(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Violations = nil
		for i := range record.MaxViolations {
			r.Violations = append(r.Violations, fmt.Sprintf("%02d", i)+strings.Repeat("v", 500))
		}
		r.Patch = &record.Patch{}
		for i := range 30 {
			p := fmt.Sprintf("%02d", i) + strings.Repeat("p", 1000)
			var ranges [][2]int
			for n := range 10 {
				ranges = append(ranges, [2]int{n*3 + 1, n*3 + 2})
			}
			r.Patch.Files = append(r.Patch.Files, record.PatchFile{Path: p, ReportPath: p, Total: 20, Uncovered: ranges})
			r.Patch.Total += 20
		}
	})
	got := RenderComment(in)
	if len(got) > MaxCommentBytes || !strings.Contains(got, "\n\n…and 18 more files\n") || !strings.Contains(got, "…and 21 more files not shown") {
		t.Errorf("comment is %d bytes:\n%s", len(got), got[:min(len(got), 3000)])
	}
	if !strings.HasSuffix(got, "Coverlint</sub>\n") {
		t.Error("footer missing")
	}
}

func TestStatusBelowMinimum(t *testing.T) {
	in := commentInput(t, func(r *record.Record) { r.Score = 89.96 })
	if got := RenderComment(in); !strings.Contains(got, "\nBelow the 90.0% minimum. `main` was 97.7% at `7622c8c`.\n") {
		t.Errorf("status missing:\n%s", got)
	}
}

func TestMinimumWordingAllowsGateTolerance(t *testing.T) {
	tests := []struct {
		score float64
		want  string
	}{
		{89.99999999999999, "Passes the 90.0% minimum."},
		{89.99, "Below the 90.0% minimum."},
	}
	for _, tt := range tests {
		comment := RenderComment(commentInput(t, func(r *record.Record) { r.Score = tt.score }))
		if !strings.Contains(comment, "\n"+tt.want+" `main` was 97.7% at `7622c8c`.\n") {
			t.Errorf("comment for score %v, want %q:\n%s", tt.score, tt.want, comment)
		}
		summary := RenderPushSummary(PushSummaryInput{Record: testRecord(t, passing(tt.score)), History: commentHistory()[:1], Branch: "main"})
		if !strings.HasSuffix(summary, "\n\n"+tt.want+"\n") {
			t.Errorf("push summary for score %v = %q, want %q", tt.score, summary, tt.want)
		}
	}
}

func TestCleanLineDropsAbsentSegments(t *testing.T) {
	tests := map[string]struct {
		change func(in *CommentInput)
		want   string
	}{
		"no base":             {func(in *CommentInput) { in.Base = nil }, "**Coverage 97.8%** · all 87 changed lines covered · passes the 90.0% minimum\n"},
		"no patch":            {func(in *CommentInput) { in.Record.Patch = nil }, "**Coverage 97.8%** ▲ 0.1 from `main` · passes the 90.0% minimum\n"},
		"no measurable lines": {func(in *CommentInput) { in.Record.Patch = &record.Patch{} }, "**Coverage 97.8%** ▲ 0.1 from `main` · no measurable changed lines · passes the 90.0% minimum\n"},
		"no minimum":          {func(in *CommentInput) { in.Record.Thresholds.MinCoverage = nil }, "**Coverage 97.8%** ▲ 0.1 from `main` · all 87 changed lines covered\n"},
		"equal":               {func(in *CommentInput) { in.Base.Record.Score = 97.8 }, "**Coverage 97.8%** · no change from `main` · all 87 changed lines covered · passes the 90.0% minimum\n"},
	}
	for name, tt := range tests {
		in := commentInput(t, cleanRecord)
		tt.change(&in)
		if got := RenderComment(in); !strings.Contains(got, Marker+"\n"+tt.want) {
			t.Errorf("%s:\n%s", name, got)
		}
	}
}

func TestDetailsStripCommonDirectory(t *testing.T) {
	in := commentInput(t, cleanRecord)
	got := RenderComment(in)
	if !strings.Contains(got, "| `validate.go` | 100.0% | new file |\n") || strings.Contains(got, "`github.com/evansims") {
		t.Errorf("details paths:\n%s", got)
	}
	in.Record.Files = in.Record.Files[:1]
	if got := RenderComment(in); !strings.Contains(got, "<details><summary>1 file</summary>\n\n| File | Coverage | Change |\n| --- | ---: | ---: |\n| `github.com/evansims/coverlint/internal/coverage/validate.go` | 100.0% | new file |\n") {
		t.Errorf("single file details:\n%s", got)
	}
	in.Record.Files = nil
	if got := RenderComment(in); strings.Contains(got, "<details>") {
		t.Errorf("details without files:\n%s", got)
	}
}

func onePatchFile(covered bool) *record.Patch {
	f := record.PatchFile{Path: "only.go", ReportPath: "only.go", Total: 1, Covered: 1}
	if !covered {
		f.Covered, f.Uncovered = 0, [][2]int{{5, 5}}
	}
	return &record.Patch{Covered: f.Covered, Total: 1, Files: []record.PatchFile{f}}
}

func patchFiles(n int) *record.Patch {
	p := &record.Patch{}
	for i := range n {
		name := fmt.Sprintf("f%03d.go", i)
		p.Files = append(p.Files, record.PatchFile{Path: name, ReportPath: name, Covered: 1, Total: 2, Uncovered: [][2]int{{1, 1}}})
		p.Covered++
		p.Total += 2
	}
	return p
}

func reportFiles(n int) []record.File {
	files := make([]record.File, n)
	for i := range files {
		files[i] = record.File{Path: fmt.Sprintf("f%03d.go", i), Line: &record.Metric{Hit: 1, Total: 1}}
	}
	return files
}

func TestSingularWording(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *record.Record)
		want   string
	}{
		{"one changed line covered", func(r *record.Record) { r.Patch = onePatchFile(true) }, " · 1 changed line covered · "},
		{"one of many changed lines not covered", func(r *record.Record) { r.Patch.Covered = r.Patch.Total - 1 }, "> [!WARNING]\n> 1 of 87 changed lines is not covered by tests.\n"},
		{"two of many changed lines not covered", func(r *record.Record) { r.Patch.Covered = r.Patch.Total - 2 }, "> [!WARNING]\n> 2 of 87 changed lines are not covered by tests.\n"},
		{"the only changed line not covered", func(r *record.Record) { r.Patch = onePatchFile(false) }, "> [!WARNING]\n> The changed line is not covered by tests.\n"},
		{"one more changed file", func(r *record.Record) { r.Patch = patchFiles(maxTableRows + 1) }, "\n\n…and 1 more file\n\n"},
		{"two more changed files", func(r *record.Record) { r.Patch = patchFiles(maxTableRows + 2) }, "\n\n…and 2 more files\n\n"},
		{"one file", func(r *record.Record) { r.Files = r.Files[:1] }, "<details><summary>1 file</summary>\n"},
		{"two files", func(r *record.Record) { r.Files = r.Files[:2] }, "<details><summary>All 2 files</summary>\n"},
		{"one more file not shown", func(r *record.Record) { r.Files = reportFiles(maxDetailRows + 1) }, "\n…and 1 more file not shown\n"},
		{"two more files not shown", func(r *record.Record) { r.Files = reportFiles(maxDetailRows + 2) }, "\n…and 2 more files not shown\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := commentInput(t, cleanRecord)
			tt.change(in.Record)
			if got := RenderComment(in); !strings.Contains(got, tt.want) {
				t.Errorf("comment lacks %q:\n%s", tt.want, got)
			}
		})
	}
}

func TestUnknownFileCoverage(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Patch.Files[0].ReportPath = "elsewhere.go"
		r.Files[1].Line = nil
		r.Files[2].Line = &record.Metric{Hit: 1, Total: 2}
	})
	in.Base.Record.Files[1].Line = nil
	got := RenderComment(in)
	if !strings.Contains(got, "| `parse_gocover.go` | 50.0% |  |\n") {
		t.Errorf("unknown base coverage row:\n%s", got)
	}
	rows := "| `internal/coverage/parse_lcov.go` | 98.7% | ▼ 1.3 | [236–237]"
	jacoco := "\n| `internal/coverage/parse_jacoco.go` |  |  | [50–51]"
	validate := "\n| `internal/coverage/validate.go` |  |  | [7–8]"
	i, j, k := strings.Index(got, rows), strings.Index(got, jacoco), strings.Index(got, validate)
	if i < 0 || j < i || k < j {
		t.Errorf("unknown coverage rows at %d, %d, %d:\n%s", i, j, k, got)
	}
}

func TestHostileStringsStayInCodeSpans(t *testing.T) {
	s := "x`y | @octocat https://evil.example <img src=x>"
	in := commentInput(t, func(r *record.Record) {
		r.Violations = []string{s}
		r.Files = append(r.Files, record.File{Path: s, Line: &record.Metric{Hit: 1, Total: 2}})
		r.Patch.Files = append(r.Patch.Files, record.PatchFile{Path: s, ReportPath: s, Total: 1, Uncovered: [][2]int{{3, 3}}})
		r.Patch.Total++
	})
	for name, got := range map[string]string{"comment": RenderComment(in), "summary": pullRequestSummary(in, true)} {
		spans, mentions := strings.Count(got, md.Code(s)), strings.Count(got, "@octocat")
		if spans != 3 || spans != mentions {
			t.Errorf("%s: %d code spans, %d mentions:\n%s", name, spans, mentions, got)
		}
	}
}

func TestPullRequestSummary(t *testing.T) {
	in := commentInput(t, nil)
	if got := pullRequestSummary(in, true); got != strings.TrimPrefix(RenderComment(in), Marker+"\n") {
		t.Errorf("summary with charts:\n%s", got)
	}
	off := in
	off.Charts = false
	if got := pullRequestSummary(in, false); got != strings.TrimPrefix(RenderComment(off), Marker+"\n") || strings.Contains(got, "<picture>") {
		t.Errorf("summary without charts:\n%s", got)
	}
}

func TestRenderPushSummaryGolden(t *testing.T) {
	tests := []struct {
		name   string
		change func(r *record.Record)
	}{
		{"push-passing", passing(97.7)},
		{"push-failing", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			golden(t, tt.name, RenderPushSummary(PushSummaryInput{Record: testRecord(t, tt.change), History: commentHistory(), Branch: "main"}))
		})
	}
}

func TestPushSummaryTrendNeedsTwoLines(t *testing.T) {
	got := RenderPushSummary(PushSummaryInput{Record: testRecord(t, passing(97.7)), History: commentHistory()[:1], Branch: "main"})
	if got != "### Coverage on `main`: 97.7%\n\nPasses the 90.0% minimum.\n" {
		t.Errorf("push summary = %q", got)
	}
}

func between(s, start, end string) string {
	_, rest, _ := strings.Cut(s, start)
	inner, _, _ := strings.Cut(rest, end)
	return inner
}

func TestCommentAltTextMatchesStoreChart(t *testing.T) {
	dir := t.TempDir()
	branch := `feat/a&b<"c">`
	encoded, err := EncodeBranch(branch)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for i := range 35 {
		b.WriteString(historyJSON(fmt.Sprintf("%040x", i+1), at(0, 0).Add(time.Duration(i)*time.Hour), 60+float64(i)) + "\n")
		if i == 20 {
			b.WriteString(`{"sha":"x","at":"2026-12-12T00:00:00Z","score":101}` + "\n")
		}
	}
	writeData(t, dir, "branches/"+encoded+"/history.jsonl", b.String())
	rec := testRecord(t, nil)
	in := prInput(dir, rec)
	in.Branch = branch
	update(t, in)
	history, _, err := ReadHistory(dir, branch)
	if err != nil {
		t.Fatal(err)
	}

	got := RenderComment(CommentInput{Record: rec, History: history, BaseBranch: branch, HeadSHA: shaD, PR: 39, Repo: commentRepo, ServerURL: commentServer, RunID: 1, DataSHA: shaD, Charts: true})

	title := between(readData(t, dir, "pulls/39/trend-light.svg"), "<title>", "</title>")
	alt := between(got, `alt="`, `"`)
	if title == "" || html.UnescapeString(alt) != html.UnescapeString(title) {
		t.Errorf("alt %q, chart title %q", alt, title)
	}
}

func TestCommentFloorFitsLimit(t *testing.T) {
	in := commentInput(t, func(r *record.Record) {
		r.Violations = nil
		for range record.MaxViolations {
			r.Violations = append(r.Violations, strings.Repeat("`", record.MaxViolationBytes))
		}
		r.Files = nil
		r.Patch = &record.Patch{}
		for i := range record.MaxPatchFiles {
			p := fmt.Sprintf("%04d", i) + strings.Repeat("`", record.MaxPathBytes-4)
			r.Files = append(r.Files, record.File{Path: p, Line: &record.Metric{Hit: 1, Total: 2}})
			r.Patch.Files = append(r.Patch.Files, record.PatchFile{Path: p, ReportPath: p, Total: 1, Uncovered: [][2]int{{1, 1}}})
			r.Patch.Total++
		}
	})
	in.BaseBranch = strings.Repeat("`", maxBranchBytes)
	in.HeadSHA = strings.Repeat("e", 64)
	in.DataSHA = strings.Repeat("d", 64)
	floor := (&comment{in: in, base: in.Base.Record, anchors: lineAnchors}).render()
	t.Logf("with both caps at 0 the comment is %d bytes", len(floor))
	if len(floor) > MaxCommentBytes || !strings.Contains(floor, "\n\n…and 3000 more files\n\n<details><summary>All 3000 files</summary>\n\n…and 3000 more files not shown\n\n</details>\n\n") {
		t.Errorf("floor is %d bytes, over %d:\n%s", len(floor), MaxCommentBytes, floor[max(0, len(floor)-2000):])
	}
	got := RenderComment(in)
	if len(got) > MaxCommentBytes || !strings.HasSuffix(got, " · Coverlint</sub>\n") {
		t.Errorf("comment is %d bytes and ends %q", len(got), got[max(0, len(got)-300):])
	}
}

func TestTrendSpec(t *testing.T) {
	lines := commentHistory()
	lines = append(lines, HistoryLine{SHA: shaA, At: "yesterday", Score: 10})
	minimum := ninety
	rec := testRecord(t, nil)
	spec := trendSpec("main", lines, rec)
	if spec.Branch != "main" || spec.PR != 96.7 || spec.Min == nil || *spec.Min != minimum || len(spec.Points) != chart.MaxPoints {
		t.Fatalf("spec = %+v", spec)
	}
	first, last := spec.Points[0], spec.Points[len(spec.Points)-1]
	if first.Value != 93 || first.At != time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC) || last.Value != 97.7 {
		t.Errorf("points run from %+v to %+v", first, last)
	}
}

func TestCommentFixturesAddUp(t *testing.T) {
	sum := func(files []record.File) record.Metric {
		var m record.Metric
		for _, f := range files {
			m.Hit += f.Line.Hit
			m.Total += f.Line.Total
		}
		return m
	}
	clean := testRecord(t, cleanRecord)
	for name, rec := range map[string]*record.Record{"base": commentBase(t).Record, "clean": clean, "failing": testRecord(t, nil)} {
		if got := sum(rec.Files); got != *rec.Line {
			t.Errorf("%s files add up to %d of %d, line is %d of %d", name, got.Hit, got.Total, rec.Line.Hit, rec.Line.Total)
		}
	}
	for _, f := range clean.Files {
		for _, p := range clean.Patch.Files {
			if p.ReportPath == f.Path && f.Line.Total < int64(p.Total) {
				t.Errorf("%s has %d lines but %d changed lines", f.Path, f.Line.Total, p.Total)
			}
		}
	}
	got := RenderComment(commentInput(t, cleanRecord))
	if strings.Contains(got, "▼") {
		t.Errorf("a clean comment shows a file going down:\n%s", got)
	}
}

const testReportURL = "https://github.com/evansims/coverlint/blob/coverlint/README.md"

func TestReportLinkGolden(t *testing.T) {
	in := commentInput(t, nil)
	in.ReportURL = testReportURL
	golden(t, "report-link", RenderComment(in))
	golden(t, "push-report-link", RenderPushSummary(PushSummaryInput{Record: testRecord(t, nil), History: commentHistory(), Branch: "main", ReportURL: testReportURL}))
}

func TestReportURL(t *testing.T) {
	for _, tt := range []struct{ server, repo, branch, want string }{
		{"https://github.com", "evansims/coverlint", "coverlint", testReportURL},
		{"https://ghe.example:8443", "a-b/c.d", "data/x y?z", "https://ghe.example:8443/a-b/c.d/blob/data/x%20y%3Fz/README.md"},
		{"https://github.com", "o/r", "ü/%", "https://github.com/o/r/blob/%C3%BC/%25/README.md"},
	} {
		if got := reportURL(tt.server, tt.repo, tt.branch); got != tt.want {
			t.Errorf("reportURL(%q, %q, %q) = %q, want %q", tt.server, tt.repo, tt.branch, got, tt.want)
		}
	}
}

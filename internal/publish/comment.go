package publish

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/evansims/coverlint/internal/chart"
	"github.com/evansims/coverlint/internal/coverage"
	"github.com/evansims/coverlint/internal/md"
	"github.com/evansims/coverlint/internal/record"
)

const (
	Marker          = "<!-- coverlint -->"
	MaxCommentBytes = 60000
	lineAnchors     = true
	summaryCharts   = true
	maxTableRows    = 25
	maxDetailRows   = 200
	maxLinkedRanges = 8
	shortSHABytes   = 7
)

type CommentInput struct {
	Record     *record.Record
	Base       *Latest
	History    []HistoryLine
	BaseBranch string
	HeadSHA    string
	PR         int
	Repo       string
	ServerURL  string
	RunID      int64
	DataSHA    string
	Charts     bool
}

type PushSummaryInput struct {
	Record  *record.Record
	History []HistoryLine
	Branch  string
}

func RenderComment(in CommentInput) string {
	return renderComment(in, lineAnchors)
}

func pullRequestSummary(in CommentInput, charts bool) string {
	in.Charts = in.Charts && charts
	return strings.TrimPrefix(RenderComment(in), Marker+"\n")
}

func RenderPushSummary(in PushSummaryInput) string {
	rec := in.Record
	head := "### Coverage on " + md.Code(in.Branch) + ": " + percentText(rec.Score)
	if points := historyPoints(in.History); len(points) >= 2 {
		values := make([]float64, len(points))
		for i, p := range points {
			values[i] = p.Value
		}
		floor := chart.Floor(values...)
		if rec.Thresholds.MinCoverage != nil {
			floor = chart.Floor(append(values, *rec.Thresholds.MinCoverage)...)
		}
		head += fmt.Sprintf("\nLast %d commits: %s", len(points), chart.Sparkline(values, floor))
	}
	blocks := []string{head}
	if !rec.Passed {
		blocks = append(blocks, failingAlert(rec))
	}
	return joinBlocks(append(blocks, minimumSentence(rec)))
}

type comment struct {
	in         CommentInput
	base       *record.Record
	anchors    bool
	tableRows  int
	detailRows int
}

func renderComment(in CommentInput, anchors bool) string {
	c := comment{in: in, anchors: anchors, tableRows: maxTableRows, detailRows: maxDetailRows}
	if in.Base != nil {
		c.base = in.Base.Record
	}
	out := c.render()
	for len(out) > MaxCommentBytes && (c.detailRows > 0 || c.tableRows > 0) {
		if c.detailRows > 0 {
			c.detailRows /= 2
		} else {
			c.tableRows /= 2
		}
		out = c.render()
	}
	return out
}

func (c *comment) render() string {
	var blocks []string
	if state := Assess(c.in.Record, c.in.Base); state == Clean {
		blocks = append(blocks, c.cleanLine())
	} else {
		blocks = append(blocks, c.headline(), c.alert(state), c.status(), c.picture())
		blocks = append(blocks, c.changedFiles()...)
	}
	blocks = append(blocks, c.details(), c.footer())
	return Marker + "\n" + joinBlocks(blocks)
}

func (c *comment) headline() string {
	h := "### Coverage " + percentText(c.in.Record.Score)
	if c.base != nil {
		h += " " + c.comparison()
	}
	return h
}

func (c *comment) comparison() string {
	from := " from " + md.Code(c.in.BaseBranch)
	if change := changeText(c.in.Record.Score, c.base.Score); change != "" {
		return change + from
	}
	return "· no change" + from
}

func (c *comment) cleanLine() string {
	rec := c.in.Record
	segments := []string{"**Coverage " + percentText(rec.Score) + "**"}
	if c.base != nil {
		segments[0] += " " + c.comparison()
	}
	switch {
	case rec.Patch == nil:
	case rec.Patch.Total == 0:
		segments = append(segments, "no measurable changed lines")
	default:
		segments = append(segments, fmt.Sprintf("all %d changed lines covered", rec.Patch.Total))
	}
	return joinNonEmpty(append(segments, minimumPhrase(rec)), " · ")
}

func (c *comment) alert(state State) string {
	rec := c.in.Record
	switch {
	case state == Failing:
		return failingAlert(rec)
	case rec.Patch != nil && rec.Patch.Covered < rec.Patch.Total:
		return fmt.Sprintf("> [!WARNING]\n> %d of %d changed lines are not covered by tests.", rec.Patch.Total-rec.Patch.Covered, rec.Patch.Total)
	}
	return "> [!WARNING]\n> Coverage is down " + tenthsText(tenths(c.base.Score)-tenths(rec.Score)) + " from " + md.Code(c.in.BaseBranch) + "."
}

func failingAlert(rec *record.Record) string {
	if len(rec.Violations) == 0 {
		return "> [!CAUTION]\n> Coverage checks failed."
	}
	lines := make([]string, len(rec.Violations))
	for i, v := range rec.Violations {
		lines[i] = "> " + md.Code(v)
	}
	return "> [!CAUTION]\n" + strings.Join(lines, "\n>\n")
}

func minimumPhrase(rec *record.Record) string {
	minimum := rec.Thresholds.MinCoverage
	switch {
	case minimum == nil:
		return ""
	case rec.Score < *minimum:
		return "below the " + percentText(*minimum) + " minimum"
	}
	return "passes the " + percentText(*minimum) + " minimum"
}

func minimumSentence(rec *record.Record) string {
	phrase := minimumPhrase(rec)
	if phrase == "" {
		return ""
	}
	return strings.ToUpper(phrase[:1]) + phrase[1:] + "."
}

func (c *comment) status() string {
	sentences := []string{minimumSentence(c.in.Record)}
	if c.base != nil {
		sentences = append(sentences, md.Code(c.in.BaseBranch)+" was "+percentText(c.base.Score)+" at "+md.Code(shortSHA(c.in.Base.SHA))+".")
	}
	return joinNonEmpty(sentences, " ")
}

func (c *comment) picture() string {
	in := c.in
	if !in.Charts || in.DataSHA == "" || len(in.History) < 2 {
		return ""
	}
	spec := chart.Spec{
		Branch: in.BaseBranch,
		Points: historyPoints(in.History),
		PR:     in.Record.Score,
		Min:    in.Record.Thresholds.MinCoverage,
	}
	images := in.ServerURL + "/" + in.Repo + "/blob/" + in.DataSHA + "/pulls/" + strconv.Itoa(in.PR) + "/"
	return "<picture>\n" +
		"  <source media=\"(prefers-color-scheme: dark)\" srcset=\"" + html.EscapeString(images+darkChart) + "?raw=true\">\n" +
		"  <img alt=\"" + html.EscapeString(chart.AltText(spec)) + "\" src=\"" + html.EscapeString(images+lightChart) + "?raw=true\">\n" +
		"</picture>"
}

func historyPoints(lines []HistoryLine) []chart.Point {
	lines = lines[max(0, len(lines)-chart.MaxPoints):]
	points := make([]chart.Point, len(lines))
	for i, l := range lines {
		at, _ := time.Parse(time.RFC3339, l.At)
		points[i] = chart.Point{At: at, Value: l.Score}
	}
	return points
}

type changedRow struct {
	file     record.PatchFile
	coverage *float64
}

func (c *comment) changedFiles() []string {
	rec := c.in.Record
	if rec.Patch == nil {
		return nil
	}
	head := fileCoverage(rec.Files)
	var rows []changedRow
	for _, f := range rec.Patch.Files {
		if f.Total > 0 {
			rows = append(rows, changedRow{file: f, coverage: head[f.ReportPath]})
		}
	}
	if len(rows) == 0 {
		return nil
	}
	slices.SortStableFunc(rows, func(a, b changedRow) int {
		switch {
		case a.coverage == nil && b.coverage != nil:
			return 1
		case a.coverage != nil && b.coverage == nil:
			return -1
		case a.coverage != nil && tenths(*a.coverage) != tenths(*b.coverage):
			return int(tenths(*a.coverage) - tenths(*b.coverage))
		}
		return strings.Compare(a.file.Path, b.file.Path)
	})
	var base map[string]*float64
	header := "| File | Coverage | Changed lines not covered |\n| --- | ---: | --- |"
	if c.base != nil {
		base = fileCoverage(c.base.Files)
		header = "| File | Coverage | Change | Changed lines not covered |\n| --- | ---: | ---: | --- |"
	}
	shown := rows[:min(len(rows), c.tableRows)]
	var blocks []string
	if len(shown) > 0 {
		lines := []string{header}
		for _, r := range shown {
			cells := []string{md.Code(r.file.Path), coverageText(r.coverage)}
			if c.base != nil {
				cells = append(cells, changeCell(r.coverage, base, r.file.ReportPath))
			}
			cells = append(cells, c.ranges(r.file))
			lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	if more := len(rows) - len(shown); more > 0 {
		blocks = append(blocks, fmt.Sprintf("…and %d more files", more))
	}
	return blocks
}

func (c *comment) ranges(f record.PatchFile) string {
	if len(f.Uncovered) == 0 {
		return "none"
	}
	sum := sha256.Sum256([]byte(f.Path))
	diff := c.in.ServerURL + "/" + c.in.Repo + "/pull/" + strconv.Itoa(c.in.PR) + "/files#diff-" + hex.EncodeToString(sum[:])
	shown := f.Uncovered[:min(len(f.Uncovered), maxLinkedRanges)]
	links := make([]string, 0, len(shown)+1)
	for _, r := range shown {
		text, anchor := strconv.Itoa(r[0]), fmt.Sprintf("R%d", r[0])
		if r[1] != r[0] {
			text += fmt.Sprintf("–%d", r[1])
			anchor += fmt.Sprintf("-R%d", r[1])
		}
		if !c.anchors {
			anchor = ""
		}
		links = append(links, "["+text+"]("+diff+anchor+")")
	}
	if more := len(f.Uncovered) - len(shown); more > 0 {
		links = append(links, fmt.Sprintf("+%d more", more))
	}
	return strings.Join(links, ", ")
}

func (c *comment) details() string {
	files := slices.Clone(c.in.Record.Files)
	if len(files) == 0 {
		return ""
	}
	slices.SortFunc(files, func(a, b record.File) int { return strings.Compare(a.Path, b.Path) })
	prefix := commonDirectory(files)
	var base map[string]*float64
	lines := []string{fmt.Sprintf("<details><summary>All %d files</summary>", len(files)), ""}
	header := "| File | Coverage |\n| --- | ---: |"
	if c.base != nil {
		base = fileCoverage(c.base.Files)
		header = "| File | Coverage | Change |\n| --- | ---: | ---: |"
	}
	shown := files[:min(len(files), c.detailRows)]
	if len(shown) > 0 {
		lines = append(lines, header)
		for _, f := range shown {
			pct := lineCoverage(f.Line)
			cells := []string{md.Code(strings.TrimPrefix(f.Path, prefix)), coverageText(pct)}
			if c.base != nil {
				cells = append(cells, changeCell(pct, base, f.Path))
			}
			lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		}
		lines = append(lines, "")
	}
	if more := len(files) - len(shown); more > 0 {
		lines = append(lines, fmt.Sprintf("…and %d more files not shown", more), "")
	}
	return strings.Join(append(lines, "</details>"), "\n")
}

func commonDirectory(files []record.File) string {
	if len(files) < 2 {
		return ""
	}
	common := directories(files[0].Path)
	for _, f := range files[1:] {
		dirs := directories(f.Path)
		n := 0
		for n < len(common) && n < len(dirs) && common[n] == dirs[n] {
			n++
		}
		common = common[:n]
	}
	if len(common) == 0 {
		return ""
	}
	return strings.Join(common, "/") + "/"
}

func directories(path string) []string {
	parts := strings.Split(path, "/")
	return parts[:len(parts)-1]
}

func (c *comment) footer() string {
	run := "[Workflow run](" + c.in.ServerURL + "/" + c.in.Repo + "/actions/runs/" + strconv.FormatInt(c.in.RunID, 10) + ")"
	head := md.Code(shortSHA(c.in.HeadSHA))
	if c.base == nil {
		return "<sub>" + head + " · " + run + " · Coverlint</sub>"
	}
	return "<sub>Compared " + md.Code(shortSHA(c.in.Base.SHA)) + " (" + md.Code(c.in.BaseBranch) + ") with " + head + " · " + run + " · Coverlint</sub>"
}

func fileCoverage(files []record.File) map[string]*float64 {
	byPath := make(map[string]*float64, len(files))
	for _, f := range files {
		byPath[f.Path] = lineCoverage(f.Line)
	}
	return byPath
}

func lineCoverage(m *record.Metric) *float64 {
	if m == nil {
		return nil
	}
	pct := (&coverage.Metric{Hit: m.Hit, Total: m.Total}).Pct()
	return &pct
}

func coverageText(v *float64) string {
	if v == nil {
		return ""
	}
	return percentText(*v)
}

func changeCell(head *float64, base map[string]*float64, path string) string {
	old, found := base[path]
	switch {
	case head == nil:
		return ""
	case !found:
		return "new file"
	case old == nil:
		return ""
	}
	return changeText(*head, *old)
}

func changeText(head, base float64) string {
	d := tenths(head) - tenths(base)
	switch {
	case d < 0:
		return "▼ " + tenthsText(-d)
	case d > 0:
		return "▲ " + tenthsText(d)
	}
	return ""
}

func tenthsText(n int64) string {
	return fmt.Sprintf("%d.%d", n/10, n%10)
}

func percentText(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + "%"
}

func shortSHA(sha string) string {
	return sha[:min(len(sha), shortSHABytes)]
}

func joinBlocks(blocks []string) string {
	return joinNonEmpty(blocks, "\n\n") + "\n"
}

func joinNonEmpty(parts []string, sep string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, sep)
}

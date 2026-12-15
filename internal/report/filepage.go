package report

import (
	"bytes"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/md"
)

const (
	MaxSourceLines = 10000
	MaxPageBytes   = 400_000
	MaxLineRunes   = 1000
	MaxRangeLinks  = 200
	HistoryRows    = 20
	TabWidth       = 4
)

const (
	shortSHALen      = 7
	lfsPointerPrefix = "version https://git-lfs.github.com/spec/v1"
	legendGo         = "Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements."
	legendLines      = "Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines are not executable."
	legendCounts     = " The column after the line number is how many times the line ran."
	pastEndText      = "The line data does not fit this file, so the report was probably not made from this commit. No lines are marked."
	emptyText        = "This file is empty."
	tooManyLinesText = "This file has more than 10,000 lines, so its source is not shown."
	tooLargeText     = "This file's page would be too large, so its source is not shown."
	notTextText      = "This file is not text, so its source is not shown."
	lfsText          = "This file is stored with Git LFS, so its source is not shown."
	noTotalsText     = "No totals were reported for this file."
	historyHeader    = "## History\n\n| Date | Change | Coverage | Pull request |\n| :--- | ---: | ---: | :--- |"
)

var byteOrderMark = []byte("\xef\xbb\xbf")

type Site struct {
	Repo      string
	ServerURL string
	Branch    string
}

type HistoryRow struct {
	At  string
	SHA string
	PR  *PullRequest
	Was *[2]int64
	Now *[2]int64
}

type FilePage struct {
	Site     Site
	Path     string
	PagePath string
	SHA      string
	Kind     string
	Line     *[2]int64
	Lines    *lines.File
	Source   []byte
	Skipped  string
	History  []HistoryRow
}

func RenderFile(p FilePage) []byte {
	src, note := sourceLines(p)
	fits := p.Lines == nil || src == nil || int64(len(src)) >= p.Lines.End()
	head := []string{
		breadcrumb(p),
		"# " + md.Code(p.Path),
		headline(p),
		"[View on GitHub](" + blobURL(p.Site, p.SHA, p.Path) + ") at " + md.Code(shortSHA(p.SHA)),
		uncoveredSection(p, fits),
		historySection(p.Site, p.History),
	}
	page := joinBlocks(append(head, sourceSection(p, src, note, fits)))
	if len(page) > MaxPageBytes && p.Lines != nil && note == "" && len(src) > 0 {
		page = joinBlocks(append(head, "## Source\n\n"+tooLargeText))
	}
	return []byte(page)
}

func DirPage(dir string) string {
	if dir == "" {
		return "README.md"
	}
	return "tree/" + dir + "/README.md"
}

func relLink(fromPage, toPage string) string {
	from := strings.Split(fromPage, "/")
	from = from[:len(from)-1]
	to := strings.Split(toPage, "/")
	i := 0
	for i < len(from) && i < len(to)-1 && from[i] == to[i] {
		i++
	}
	segments := make([]string, 0, len(from)-i+len(to)-i)
	for range from[i:] {
		segments = append(segments, "..")
	}
	for _, s := range to[i:] {
		segments = append(segments, escapeSegment(s))
	}
	return strings.Join(segments, "/")
}

func blobURL(s Site, sha, path string) string {
	segments := strings.Split(path, "/")
	for i, seg := range segments {
		segments[i] = escapeSegment(seg)
	}
	return s.ServerURL + "/" + s.Repo + "/blob/" + sha + "/" + strings.Join(segments, "/")
}

var segmentSafe = strings.NewReplacer("&", "%26", ":", "%3A")

func escapeSegment(s string) string {
	return segmentSafe.Replace(url.PathEscape(s))
}

func breadcrumb(p FilePage) string {
	dirs := strings.Split(p.Path, "/")
	name := dirs[len(dirs)-1]
	dirs = dirs[:len(dirs)-1]
	parts := []string{"[" + md.Text(p.Site.Repo) + "](" + relLink(p.PagePath, DirPage("")) + ")"}
	for i, dir := range dirs {
		parts = append(parts, "["+md.Text(dir)+"]("+relLink(p.PagePath, DirPage(strings.Join(dirs[:i+1], "/")))+")")
	}
	return strings.Join(append(parts, md.Text(name)), " / ")
}

func headline(p FilePage) string {
	tenths, ok := percentTenths(p.Line)
	if !ok {
		return noTotalsText
	}
	share := "**" + percentText(tenths) + "**"
	tally := countText(p.Line[0]) + " of " + countText(p.Line[1]) + "."
	switch {
	case p.Lines != nil && p.Kind == lines.KindGo:
		text := share + " of statements covered: " + tally
		switch n := p.Lines.UncoveredLines(); n {
		case 0:
		case 1:
			text += " 1 line not covered."
		default:
			text += " " + countText(n) + " lines not covered."
		}
		return text
	case p.Lines != nil && p.Kind == lines.KindLines:
		return share + " of lines covered: " + tally
	}
	return share + " covered: " + tally
}

func uncoveredSection(p FilePage, fits bool) string {
	if p.Lines == nil {
		return ""
	}
	if !fits {
		return pastEndText
	}
	ranges := p.Lines.Uncovered()
	if len(ranges) == 0 {
		return "## Uncovered lines\n\nNone."
	}
	base := blobURL(p.Site, p.SHA, p.Path)
	links := make([]string, 0, min(len(ranges), MaxRangeLinks))
	for _, r := range ranges[:min(len(ranges), MaxRangeLinks)] {
		label, anchor := strconv.FormatInt(r[0], 10), "#L"+strconv.FormatInt(r[0], 10)
		if r[1] != r[0] {
			label += "-" + strconv.FormatInt(r[1], 10)
			anchor += "-L" + strconv.FormatInt(r[1], 10)
		}
		links = append(links, "["+label+"]("+base+anchor+")")
	}
	text := strings.Join(links, ", ")
	if more := len(ranges) - len(links); more > 0 {
		text += " and " + countText(int64(more)) + " more"
	}
	return "## Uncovered lines\n\n" + text
}

func historySection(s Site, rows []HistoryRow) string {
	if len(rows) == 0 {
		return ""
	}
	out := []string{historyHeader}
	for _, r := range rows[:min(len(rows), HistoryRows)] {
		out = append(out, historyRow(s, r))
	}
	return strings.Join(out, "\n")
}

func historyRow(s Site, r HistoryRow) string {
	date := ""
	if _, err := time.Parse(time.RFC3339, r.At); err == nil {
		date = r.At[:10]
	}
	was, wasOK := percentTenths(r.Was)
	now, nowOK := percentTenths(r.Now)
	change, coverage := "", ""
	switch {
	case r.Was == nil:
		change = "added"
	case r.Now == nil:
		change = "removed"
	case wasOK && nowOK:
		change = changeText(now - was)
	}
	if nowOK {
		coverage = percentText(now)
	}
	pr := "direct push"
	if r.PR != nil && r.PR.Number >= 1 {
		n := strconv.Itoa(r.PR.Number)
		label := "#" + n
		if title := md.Text(r.PR.Title); title != "" {
			label += " " + title
		}
		pr = "[" + label + "](" + s.ServerURL + "/" + s.Repo + "/pull/" + n + ")"
	}
	sha := "unknown"
	if commitPattern.MatchString(r.SHA) {
		sha = md.Code(shortSHA(r.SHA))
	}
	return "| " + date + " | " + change + " | " + coverage + " | " + pr + " " + sha + " |"
}

func sourceLines(p FilePage) ([]string, string) {
	if p.Source == nil {
		return nil, p.Skipped
	}
	b := bytes.TrimPrefix(p.Source, byteOrderMark)
	switch {
	case bytes.HasPrefix(b, []byte(lfsPointerPrefix)):
		return nil, lfsText
	case !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0:
		return nil, notTextText
	case len(b) == 0:
		return []string{}, ""
	}
	text := string(b)
	terminated := strings.HasSuffix(text, "\n")
	src := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i := range src {
		if terminated || i < len(src)-1 {
			src[i] = strings.TrimSuffix(src[i], "\r")
		}
	}
	if len(src) > MaxSourceLines {
		return src, tooManyLinesText
	}
	return src, ""
}

func sourceSection(p FilePage, src []string, note string, fits bool) string {
	switch {
	case p.Lines == nil:
		return ""
	case note != "":
		return "## Source\n\n" + note
	case src == nil:
		return ""
	case len(src) == 0:
		return "## Source\n\n" + emptyText
	case !fits:
		return "## Source\n\n" + sourceBlock(nil, src)
	}
	legend := legendLines
	if p.Kind == lines.KindGo {
		legend = legendGo
	}
	if p.Lines.Counts {
		legend += legendCounts
	}
	return "## Source\n\n" + legend + "\n\n" + sourceBlock(p.Lines, src)
}

func sourceBlock(f *lines.File, src []string) string {
	var b strings.Builder
	b.WriteString("```diff\n")
	for i, text := range src {
		n := int64(i + 1)
		sign, count := " ", ""
		if f != nil {
			if c, ok := f.At(n); ok && c > 0 {
				sign, count = "+", strconv.FormatInt(c, 10)+"x"
			} else if ok {
				sign = "-"
			}
		}
		line := fmt.Sprintf("%s %5d", sign, n)
		if f != nil && f.Counts {
			line += fmt.Sprintf(" %6s", count)
		}
		b.WriteString(strings.TrimRight(line+"  "+sourceText(text), " "))
		b.WriteByte('\n')
	}
	b.WriteString("```")
	return b.String()
}

func sourceText(s string) string {
	var b strings.Builder
	col := 0
	for _, r := range s {
		if col == MaxLineRunes {
			return b.String() + "…"
		}
		switch {
		case r == '\t':
			b.WriteByte(' ')
			col++
			for col%TabWidth != 0 {
				b.WriteByte(' ')
				col++
			}
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r):
			b.WriteRune(utf8.RuneError)
			col++
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

func percentTenths(v *[2]int64) (int64, bool) {
	if v == nil || v[1] <= 0 {
		return 0, false
	}
	return int64(math.Round(float64(v[0]) * 1000 / float64(v[1]))), true
}

func percentText(tenths int64) string {
	return tenthsText(tenths) + "%"
}

func tenthsText(n int64) string {
	return strconv.FormatFloat(float64(n)/10, 'f', 1, 64)
}

func changeText(d int64) string {
	switch {
	case d > 0:
		return "▲ " + tenthsText(d)
	case d < 0:
		return "▼ " + tenthsText(-d)
	}
	return "no change"
}

func countText(n int64) string {
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(d)
	}
	return b.String()
}

func shortSHA(sha string) string {
	return sha[:min(len(sha), shortSHALen)]
}

func joinBlocks(blocks []string) string {
	kept := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if b != "" {
			kept = append(kept, b)
		}
	}
	return strings.Join(kept, "\n\n") + "\n"
}

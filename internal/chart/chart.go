package chart

import (
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type Theme int

const (
	Light Theme = iota
	Dark
)

type Point struct {
	At    time.Time
	Value float64
}

type Spec struct {
	Branch string
	Points []Point
	PR     float64
	Min    *float64
}

const (
	MaxPoints    = 30
	titleRunes   = 40
	keyRunes     = 8
	sparkBlocks  = "▁▂▃▄▅▆▇█"
	fontFamily   = "-apple-system,BlinkMacSystemFont,'Segoe UI',system-ui,sans-serif"
	plotLeft     = 40.0
	plotRight    = 630.0
	lastBranchX  = 606.6
	plotTop      = 50.0
	plotBottom   = 188.2
	areaBase     = 202.0
	gridLabelX   = 32.0
	minLabelX    = 46.0
	keyDotX      = 650.0
	keyLabelX    = 659.0
	keySpacing   = 26.0
	dateY        = 219.0
	titleY       = 13.0
	captionY     = 31.0
	textBaseline = 4.0
)

type palette struct {
	surface, text, muted, grid, axis, branch, pr string
}

var (
	lightPalette = palette{surface: "#ffffff", text: "#1f2328", muted: "#59636e", grid: "#e7e7e7", axis: "#c2c2c2", branch: "#257de0", pr: "#f47230"}
	darkPalette  = palette{surface: "#0d1117", text: "#f0f6fc", muted: "#9198a1", grid: "#21262d", axis: "#3d444d", branch: "#338ced", pr: "#e76624"}
)

func (t Theme) palette() palette {
	if t == Dark {
		return darkPalette
	}
	return lightPalette
}

func Floor(values ...float64) float64 {
	lowest := 100.0
	for _, v := range values {
		lowest = math.Min(lowest, v)
	}
	return math.Max(0, math.Min(90, math.Floor(lowest/10)*10))
}

func Sparkline(values []float64, floor float64) string {
	blocks := []rune(sparkBlocks)
	var b strings.Builder
	for _, v := range values {
		i := int(math.Floor((v - floor) / (100 - floor) * 8))
		b.WriteRune(blocks[max(0, min(len(blocks)-1, i))])
	}
	return b.String()
}

func AltText(s Spec) string {
	values := branchValues(s)
	if len(values) == 0 {
		return fmt.Sprintf("Coverage on %s. This pull request: %s.", s.Branch, percent(s.PR))
	}
	return fmt.Sprintf("Coverage on %s: %s now %s. This pull request: %s.",
		s.Branch, Sparkline(values, specFloor(s)), percent(values[len(values)-1]), percent(s.PR))
}

func Render(s Spec, t Theme) []byte {
	n := len(s.Points)
	if n < 2 || n > MaxPoints {
		return nil
	}
	p := t.palette()
	floor := specFloor(s)
	y := func(v float64) float64 {
		return plotTop + float64((100-v)/(100-floor)*(plotBottom-plotTop))
	}
	branch := escape(titleName(s.Branch))

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="766" height="226" viewBox="0 0 766 226" role="img" font-family="%s">`, fontFamily)
	fmt.Fprintf(&b, `<title>%s</title>`, escape(AltText(s)))
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="13" font-weight="600" fill="%s">Coverage on %s and in this PR</text>`, num(0), num(titleY), p.text, branch)
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" fill="%s">last %d commits on %s</text>`, num(0), num(captionY), p.muted, n, branch)

	for _, v := range []float64{floor, (floor + 100) / 2, 100} {
		fmt.Fprintf(&b, `<line x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1"/>`, num(plotLeft), num(plotRight), num(y(v)), num(y(v)), p.grid)
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="11" fill="%s" text-anchor="end">%s%%</text>`, num(gridLabelX), num(y(v)+textBaseline), p.muted, level(v))
	}
	if s.Min != nil {
		my := y(*s.Min)
		fmt.Fprintf(&b, `<line x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1"/>`, num(plotLeft), num(plotRight), num(my), num(my), p.axis)
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="11" fill="%s">%s%% minimum</text>`, num(minLabelX), num(my-6), p.muted, level(*s.Min))
	}

	xs := make([]float64, n)
	var line strings.Builder
	for i, pt := range s.Points {
		xs[i] = plotLeft + float64(float64(i)*(lastBranchX-plotLeft)/float64(n-1))
		if i == 0 {
			line.WriteString("M")
		} else {
			line.WriteString(" L")
		}
		fmt.Fprintf(&line, "%s %s", num(xs[i]), num(y(pt.Value)))
	}
	lastX, lastY, prY := xs[n-1], y(s.Points[n-1].Value), y(s.PR)
	fmt.Fprintf(&b, `<path d="%s L%s %s L%s %s Z" fill="%s" fill-opacity="0.1"/>`, line.String(), num(lastX), num(areaBase), num(plotLeft), num(areaBase), p.branch)
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`, line.String(), p.branch)
	fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="2" stroke-linecap="round"/>`, num(lastX), num(lastY), num(plotRight), num(prY), p.pr)
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4.5" fill="%s" stroke="%s" stroke-width="2"/>`, num(lastX), num(lastY), p.branch, p.surface)
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4.5" fill="%s" stroke="%s" stroke-width="2"/>`, num(plotRight), num(prY), p.pr, p.surface)

	branchKey, prKey := keyCentres(lastY, prY)
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4" fill="%s"/>`, num(keyDotX), num(branchKey), p.branch)
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" fill="%s">%s <tspan font-weight="600">%s</tspan></text>`, num(keyLabelX), num(branchKey+textBaseline), p.text, escape(keyName(s.Branch)), percent(s.Points[n-1].Value))
	fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4" fill="%s"/>`, num(keyDotX), num(prKey), p.pr)
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" fill="%s">this PR <tspan font-weight="600">%s</tspan></text>`, num(keyLabelX), num(prKey+textBaseline), p.text, percent(s.PR))

	ticks := []struct {
		i      int
		anchor string
	}{{0, "start"}, {n / 2, "middle"}, {n - 1, "end"}}
	drawn := ""
	for _, tick := range ticks {
		if tick.anchor == "middle" && tick.i == n-1 {
			continue
		}
		label := s.Points[tick.i].At.UTC().Format("Jan 2")
		if label == drawn {
			continue
		}
		drawn = label
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="11" fill="%s" text-anchor="%s">%s</text>`, num(xs[tick.i]), num(dateY), p.muted, tick.anchor, label)
	}
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

func keyCentres(branchY, prY float64) (float64, float64) {
	if math.Abs(branchY-prY) >= keySpacing {
		return branchY, prY
	}
	mid := (branchY + prY) / 2
	if branchY <= prY {
		return mid - keySpacing/2, mid + keySpacing/2
	}
	return mid + keySpacing/2, mid - keySpacing/2
}

func branchValues(s Spec) []float64 {
	values := make([]float64, len(s.Points))
	for i, p := range s.Points {
		values[i] = p.Value
	}
	return values
}

func specFloor(s Spec) float64 {
	values := append(branchValues(s), s.PR)
	if s.Min != nil {
		values = append(values, *s.Min)
	}
	return Floor(values...)
}

func titleName(branch string) string {
	return cut(branch, titleRunes, titleRunes)
}

func keyName(branch string) string {
	return cut(branch, keyRunes, keyRunes-1)
}

func cut(s string, limit, keep int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:keep]) + "…"
}

func escape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func num(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func percent(v float64) string {
	return num(v) + "%"
}

func level(v float64) string {
	if v == math.Trunc(v) {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return num(v)
}

package chart

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"time"
)

const (
	MaxTrendPoints = 60
	dayLabelSpan   = 92 * 24 * time.Hour
	canvasWidth    = 766.0
	trendRight     = canvasWidth - (plotLeft - gridLabelX)
)

type Trend struct {
	Branch  string
	Caption string
	Points  []Point
	Min     *float64
}

func TrendAltText(s Trend) string {
	values := pointValues(s.Points)
	if len(values) == 0 {
		return fmt.Sprintf("Coverage on %s, %s.", s.Branch, s.Caption)
	}
	return fmt.Sprintf("Coverage on %s, %s: %s now %s.",
		s.Branch, s.Caption, Sparkline(values, trendFloor(s)), percent(values[len(values)-1]))
}

func RenderTrend(s Trend, t Theme) []byte {
	n := len(s.Points)
	if n < 2 || n > MaxTrendPoints {
		return nil
	}
	p := t.palette()
	floor := trendFloor(s)
	y := plotY(floor)

	var b strings.Builder
	openChart(&b, p, TrendAltText(s), "Coverage on "+escape(titleName(s.Branch)), escape(s.Caption))
	writeGrid(&b, p, floor, trendRight, s.Min)

	xs, line := branchLine(s.Points, trendRight, y)
	lastX, lastY := xs[n-1], y(s.Points[n-1].Value)
	writeArea(&b, p, line, lastX)
	writeDot(&b, lastX, lastY, p.branch, p.surface)

	layout := "Jan 2"
	if s.Points[n-1].At.Sub(s.Points[0].At) > dayLabelSpan {
		layout = "Jan 2006"
	}
	writeDates(&b, p, s.Points, xs, layout)
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

func Thin(points []Point, n int) []Point {
	if n < 1 {
		return nil
	}
	if len(points) <= n {
		return slices.Clone(points)
	}
	first := points[0].At
	total := points[len(points)-1].At.Sub(first)
	if total <= 0 {
		return slices.Clone(points[len(points)-n:])
	}
	span := func(at time.Time) uint64 {
		elapsed := min(max(at.Sub(first), 0), total)
		hi, lo := bits.Mul64(uint64(elapsed), uint64(n))
		q, _ := bits.Div64(hi, lo, uint64(total))
		return min(q, uint64(n-1))
	}
	kept := make([]Point, 0, n)
	for i, p := range points {
		if i == len(points)-1 || span(points[i+1].At) != span(p.At) {
			kept = append(kept, p)
		}
	}
	return kept
}

func trendFloor(s Trend) float64 {
	values := pointValues(s.Points)
	if s.Min != nil {
		values = append(values, *s.Min)
	}
	return Floor(values...)
}

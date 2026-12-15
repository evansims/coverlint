package chart

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func spread(start time.Time, span time.Duration, values ...float64) []Point {
	points := make([]Point, len(values))
	for i, v := range values {
		points[i] = Point{At: start.Add(span * time.Duration(i) / time.Duration(len(values)-1)), Value: v}
	}
	return points
}

func threeWeeks() []Point {
	return spread(time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC), 21*24*time.Hour,
		94.1, 94.6, 93.8, 95.2, 95.9, 95.4, 96.3, 96.8, 96.1, 97.4, 97.9, 98.2)
}

func fourteenMonths() []Point {
	values := make([]float64, 60)
	for i := range values {
		values[i] = 72 + float64(i)*0.3 + float64(i%5)*0.6
	}
	return spread(time.Date(2025, 10, 15, 12, 0, 0, 0, time.UTC), 427*24*time.Hour, values...)
}

func TestThin(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	even := make([]Point, 600)
	for i := range even {
		even[i] = Point{At: start.Add(time.Duration(i) * 144 * time.Minute), Value: float64(i)}
	}
	got := Thin(even, 60)
	if len(got) != 60 {
		t.Fatalf("Thin(600 points, 60) gave %d points, want 60", len(got))
	}
	for j, p := range got {
		if want := even[10*j+9]; p != want {
			t.Errorf("span %d kept point %v, want %v", j, p, want)
		}
	}
	if got[59] != even[599] {
		t.Errorf("Thin did not end with the final point: %v", got[59])
	}

	few := even[:40]
	got = Thin(few, 60)
	if len(got) != 40 {
		t.Fatalf("Thin(40 points, 60) gave %d points, want 40", len(got))
	}
	for i := range few {
		if got[i] != few[i] {
			t.Errorf("point %d = %v, want %v", i, got[i], few[i])
		}
	}

	same := make([]Point, 100)
	for i := range same {
		same[i] = Point{At: start, Value: float64(i)}
	}
	got = Thin(same, 60)
	if len(got) != 60 || got[0] != same[40] || got[59] != same[99] {
		t.Errorf("Thin(100 points at one time, 60) = %d points from %v to %v, want the last 60", len(got), got[0], got[len(got)-1])
	}
}

func TestThinLeavesInputAlone(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	points := []Point{{At: start, Value: 1}, {At: start.Add(time.Hour), Value: 2}}
	got := Thin(points, 5)
	got[0].Value = 9
	if points[0].Value != 1 {
		t.Error("Thin returned its input slice")
	}
	if got := Thin(points, 0); got != nil {
		t.Errorf("Thin with n of 0 = %v, want nil", got)
	}
}

func TestThinLongRange(t *testing.T) {
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	points := make([]Point, 3000)
	for i := range points {
		points[i] = Point{At: start.Add(time.Duration(i) * 72 * time.Hour), Value: float64(i)}
	}
	got := Thin(points, 60)
	if len(got) != 60 || got[59] != points[2999] {
		t.Fatalf("Thin over 24 years gave %d points ending %v", len(got), got[len(got)-1])
	}
	for i := 1; i < len(got); i++ {
		if !got[i].At.After(got[i-1].At) {
			t.Fatalf("point %d is not after point %d", i, i-1)
		}
	}
}

func trendCases() []struct {
	name  string
	trend Trend
	theme Theme
} {
	return []struct {
		name  string
		trend Trend
		theme Theme
	}{
		{"trend-light", Trend{Branch: "main", Caption: "last 3 months", Points: threeWeeks(), Min: minimum(90)}, Light},
		{"trend-dark", Trend{Branch: "main", Caption: "last 3 months", Points: threeWeeks(), Min: minimum(90)}, Dark},
		{"trend-no-min-light", Trend{Branch: "main", Caption: "last 3 months", Points: threeWeeks()}, Light},
		{"trend-long-light", Trend{Branch: "main", Caption: "all time", Points: fourteenMonths()}, Light},
	}
}

func TestRenderTrendGolden(t *testing.T) {
	for _, tc := range trendCases() {
		t.Run(tc.name, func(t *testing.T) {
			got := RenderTrend(tc.trend, tc.theme)
			parseXML(t, got)
			path := filepath.Join("testdata", tc.name+".svg")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("RenderTrend differs from %s; run go test ./internal/chart -run TestRenderTrendGolden -update", path)
			}
			if !bytes.Equal(got, RenderTrend(tc.trend, tc.theme)) {
				t.Error("two RenderTrend calls returned different bytes")
			}
		})
	}
}

func TestRenderTrendBounds(t *testing.T) {
	if MaxTrendPoints != 60 {
		t.Errorf("MaxTrendPoints = %d, want 60", MaxTrendPoints)
	}
	for _, n := range []int{0, 1, MaxTrendPoints + 1} {
		if got := RenderTrend(Trend{Branch: "main", Caption: "all time", Points: series(make([]float64, n)...)}, Light); got != nil {
			t.Errorf("RenderTrend with %d points = %d bytes, want nil", n, len(got))
		}
	}
	for _, n := range []int{2, MaxTrendPoints} {
		if got := RenderTrend(Trend{Branch: "main", Caption: "all time", Points: series(make([]float64, n)...)}, Light); got == nil {
			t.Errorf("RenderTrend with %d points = nil", n)
		}
	}
}

func TestTrendAltText(t *testing.T) {
	s := Trend{Branch: "main", Caption: "last 3 months", Points: series(80, 85, 90, 98)}
	want := "Coverage on main, last 3 months: ▁▃▅█ now 98.0%."
	if got := TrendAltText(s); got != want {
		t.Errorf("TrendAltText = %q, want %q", got, want)
	}
	want = "Coverage on main, last 3 months."
	if got := TrendAltText(Trend{Branch: "main", Caption: "last 3 months"}); got != want {
		t.Errorf("TrendAltText without points = %q, want %q", got, want)
	}
}

func TestRenderTrendEscapesText(t *testing.T) {
	s := Trend{Branch: "<b>&\"x", Caption: "<i>last & \"best\"</i>", Points: series(90, 95)}
	got := RenderTrend(s, Dark)
	parseXML(t, got)
	for _, want := range []string{"Coverage on &lt;b&gt;&amp;&#34;x</text>", "&lt;i&gt;last &amp; &#34;best&#34;&lt;/i&gt;</text>"} {
		if !bytes.Contains(got, []byte(want)) {
			t.Errorf("escaped text %q missing from output:\n%s", want, got)
		}
	}
	for _, raw := range []string{"<b>", "<i>"} {
		if bytes.Contains(got, []byte(raw)) {
			t.Errorf("raw %q reached the output:\n%s", raw, got)
		}
	}
}

func TestRenderTrendLongBranch(t *testing.T) {
	branch := strings.Repeat("a", 60)
	got := string(RenderTrend(Trend{Branch: branch, Caption: "all time", Points: series(90, 95)}, Light))
	want := ">Coverage on " + strings.Repeat("a", 40) + "…</text>"
	if !strings.Contains(got, want) {
		t.Errorf("title %q missing from output:\n%s", want, got)
	}
}

func TestRenderTrendDateLabels(t *testing.T) {
	at := func(month time.Month, day int) Point {
		return Point{At: time.Date(2026, month, day, 12, 0, 0, 0, time.UTC), Value: 90}
	}
	tests := []struct {
		name   string
		points []Point
		want   []string
	}{
		{"92 days", []Point{at(1, 1), at(2, 10), at(4, 3)}, []string{"start Jan 1", "middle Feb 10", "end Apr 3"}},
		{"93 days", []Point{at(1, 1), at(2, 10), at(4, 4)}, []string{"start Jan 2026", "middle Feb 2026", "end Apr 2026"}},
		{"first and middle in one month", []Point{at(1, 2), at(1, 20), at(4, 20)}, []string{"start Jan 2026", "end Apr 2026"}},
		{"middle and last in one month", []Point{at(1, 2), at(4, 2), at(4, 20)}, []string{"start Jan 2026", "middle Apr 2026"}},
		{"same day", []Point{at(3, 5), at(3, 5), at(3, 5)}, []string{"start Mar 5"}},
	}
	label := regexp.MustCompile(`<text x="[^"]*" y="` + num(dateY) + `" font-size="11" fill="[^"]*" text-anchor="(\w+)">([^<]*)</text>`)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderTrend(Trend{Branch: "main", Caption: "all time", Points: tt.points}, Light)
			var labels []string
			for _, m := range label.FindAllSubmatch(got, -1) {
				labels = append(labels, string(m[1])+" "+string(m[2]))
			}
			if strings.Join(labels, ", ") != strings.Join(tt.want, ", ") {
				t.Errorf("%d date labels %q, want %d %q", len(labels), labels, len(tt.want), tt.want)
			}
		})
	}
}

func TestRenderTrendHasNoPullRequestOrKey(t *testing.T) {
	got := string(RenderTrend(Trend{Branch: "main", Caption: "all time", Points: threeWeeks(), Min: minimum(90)}, Light))
	for _, absent := range []string{lightPalette.pr, "this PR", "in this PR", `r="4"`} {
		if strings.Contains(got, absent) {
			t.Errorf("trend chart contains %q:\n%s", absent, got)
		}
	}
	if n := strings.Count(got, "<circle"); n != 1 {
		t.Errorf("trend chart has %d circles, want the end dot alone", n)
	}
}

func TestRenderTrendUsesFullWidth(t *testing.T) {
	got := string(RenderTrend(Trend{Branch: "main", Caption: "last 3 months", Points: threeWeeks(), Min: minimum(90)}, Light))
	dot := regexp.MustCompile(`<circle cx="([0-9.]+)" cy="[0-9.]+" r="4.5" fill="[^"]*" stroke="[^"]*" stroke-width="2"/>`).FindStringSubmatch(got)
	if dot == nil {
		t.Fatalf("end dot missing from output:\n%s", got)
	}
	cx, err := strconv.ParseFloat(dot[1], 64)
	if err != nil {
		t.Fatal(err)
	}
	if margin := canvasWidth - cx; margin < 4.5+1 || margin > 10 {
		t.Errorf("end dot at x=%v leaves %v of the %v-wide canvas, want between 5.5 and 10", cx, margin, canvasWidth)
	}
	edge := num(cx)
	for _, want := range []string{
		`x2="` + edge + `" y1="50.0"`,
		`x2="` + edge + `" y1="188.2" y2="188.2" stroke="` + lightPalette.axis + `"`,
		" L" + edge + " " + num(areaBase) + " L",
		`<text x="` + edge + `" y="` + num(dateY) + `" font-size="11" fill="` + lightPalette.muted + `" text-anchor="end">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%q missing: the grid, minimum, area and last date do not reach x=%s:\n%s", want, edge, got)
		}
	}
}

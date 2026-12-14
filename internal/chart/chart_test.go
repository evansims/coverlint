package chart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite golden files")

func series(values ...float64) []Point {
	start := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	points := make([]Point, len(values))
	for i, v := range values {
		points[i] = Point{At: start.AddDate(0, 0, i), Value: v}
	}
	return points
}

func sameDay(values ...float64) []Point {
	start := time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC)
	points := make([]Point, len(values))
	for i, v := range values {
		points[i] = Point{At: start.Add(time.Duration(i) * 3 * time.Hour), Value: v}
	}
	return points
}

func minimum(v float64) *float64 {
	return &v
}

func fullValues() []float64 {
	values := make([]float64, 30)
	for i := range values {
		values[i] = 97.7
		if i < 8 {
			values[i] = 93.4
		}
	}
	return values
}

func lowValues() []float64 {
	values := make([]float64, 20)
	for i := range values {
		values[i] = 25 + float64(i)*2
	}
	return values
}

func TestFloor(t *testing.T) {
	tests := []struct {
		in   []float64
		want float64
	}{
		{[]float64{97.7, 96.7, 90}, 90},
		{[]float64{80.2}, 80},
		{[]float64{63}, 60},
		{[]float64{25}, 20},
		{[]float64{100}, 90},
		{[]float64{4}, 0},
	}
	for _, tt := range tests {
		if got := Floor(tt.in...); got != tt.want {
			t.Errorf("Floor(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestSparkline(t *testing.T) {
	if got := Sparkline([]float64{90, 95, 100}, 90); got != "▁▅█" {
		t.Errorf("Sparkline = %q, want %q", got, "▁▅█")
	}
}

func TestAltText(t *testing.T) {
	s := Spec{Branch: "main", Points: series(93.4, 97.7), PR: 96.7}
	want := "Coverage on main: ▃▇ now 97.7%. This pull request: 96.7%."
	if got := AltText(s); got != want {
		t.Errorf("AltText = %q, want %q", got, want)
	}
}

func goldenCases() map[string]Spec {
	return map[string]Spec{
		"full":        {Branch: "main", Points: series(fullValues()...), PR: 96.7, Min: minimum(90)},
		"no-min":      {Branch: "main", Points: series(fullValues()...), PR: 96.7},
		"two-points":  {Branch: "main", Points: series(80.2, 83.5), PR: 84.0},
		"low":         {Branch: "main", Points: series(lowValues()...), PR: 60, Min: minimum(50)},
		"long-branch": {Branch: "release/<2026-12>&hotfix-for-coverage-ui", Points: series(fullValues()...), PR: 100.0, Min: minimum(90)},
		"same-day":    {Branch: "main", Points: sameDay(93.4, 95.1, 94.8, 97.7, 97.7), PR: 96.7, Min: minimum(90)},
	}
}

func TestRenderGolden(t *testing.T) {
	themes := map[string]Theme{"light": Light, "dark": Dark}
	for name, spec := range goldenCases() {
		for themeName, theme := range themes {
			t.Run(name+"-"+themeName, func(t *testing.T) {
				got := Render(spec, theme)
				path := filepath.Join("testdata", name+"-"+themeName+".svg")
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
					t.Errorf("Render differs from %s; run go test ./internal/chart -run TestRenderGolden -update", path)
				}
			})
		}
	}
}

func TestRenderDeterministic(t *testing.T) {
	spec := goldenCases()["full"]
	if !bytes.Equal(Render(spec, Dark), Render(spec, Dark)) {
		t.Error("two Render calls returned different bytes")
	}
}

func parseXML(t *testing.T, data []byte) {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := d.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("output is not well-formed XML: %v", err)
		}
	}
}

func TestRenderEscapesBranch(t *testing.T) {
	spec := Spec{Branch: "<b>&\"x", Points: series(90, 95), PR: 96}
	got := Render(spec, Light)
	parseXML(t, got)
	if !bytes.Contains(got, []byte("&lt;b&gt;&amp;")) {
		t.Errorf("escaped branch missing from output:\n%s", got)
	}
	if bytes.Contains(got, []byte("<b>")) {
		t.Errorf("raw branch reached the output:\n%s", got)
	}
}

func TestRenderLongBranch(t *testing.T) {
	branch := strings.Repeat("a", 60) + strings.Repeat("b", 40)
	got := string(Render(Spec{Branch: branch, Points: series(90, 95), PR: 96}, Light))
	want := ">Coverage on " + strings.Repeat("a", 40) + "… and in this PR</text>"
	if !strings.Contains(got, want) {
		t.Errorf("title %q missing from output:\n%s", want, got)
	}
}

func TestAltTextWithoutPoints(t *testing.T) {
	want := "Coverage on main. This pull request: 96.7%."
	if got := AltText(Spec{Branch: "main", PR: 96.7}); got != want {
		t.Errorf("AltText = %q, want %q", got, want)
	}
}

func TestRenderKeyCentresMatchAcrossArchitectures(t *testing.T) {
	got := string(Render(Spec{Branch: "main", Points: series(92.4, 92.4), PR: 92.6}, Light))
	for _, want := range []string{`cy="166.7" r="4"`, `cy="140.7" r="4"`} {
		if !strings.Contains(got, want) {
			t.Errorf("key centre %s missing from output:\n%s", want, got)
		}
	}
}

func TestKeyName(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"main", "main"},
		{"develop", "develop"},
		{"feature1", "feature1"},
		{"feature12", "feature…"},
		{"ブランチ名前です", "ブランチ名前です"},
		{"ブランチ名前ですよ", "ブランチ名前で…"},
	}
	for _, tt := range tests {
		if got := keyName(tt.in); got != tt.want {
			t.Errorf("keyName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestKeyCentres(t *testing.T) {
	tests := []struct {
		branch, pr, wantBranch, wantPR float64
	}{
		{60, 120, 60, 120},
		{100, 90, 108, 82},
		{90, 100, 82, 108},
		{90, 90, 77, 103},
	}
	for _, tt := range tests {
		gotBranch, gotPR := keyCentres(tt.branch, tt.pr)
		if gotBranch != tt.wantBranch || gotPR != tt.wantPR {
			t.Errorf("keyCentres(%v, %v) = %v, %v, want %v, %v", tt.branch, tt.pr, gotBranch, gotPR, tt.wantBranch, tt.wantPR)
		}
	}
}

func TestRenderFractionalMinimum(t *testing.T) {
	got := string(Render(Spec{Branch: "main", Points: series(90, 95), PR: 96, Min: minimum(92.5)}, Light))
	if !strings.Contains(got, ">92.5% minimum</text>") {
		t.Errorf("fractional minimum label missing from output:\n%s", got)
	}
}

func TestRenderDateLabels(t *testing.T) {
	at := func(day, hour int) Point {
		return Point{At: time.Date(2026, 12, day, hour, 0, 0, 0, time.UTC), Value: 90}
	}
	tests := []struct {
		name   string
		points []Point
		want   []string
	}{
		{"all on one day", []Point{at(14, 1), at(14, 9), at(14, 17)}, []string{"start Dec 14"}},
		{"first and middle on one day", []Point{at(13, 1), at(13, 9), at(14, 17)}, []string{"start Dec 13", "end Dec 14"}},
		{"middle and last on one day", []Point{at(13, 1), at(14, 9), at(14, 17)}, []string{"start Dec 13", "middle Dec 14"}},
		{"three days", []Point{at(12, 1), at(13, 9), at(14, 17)}, []string{"start Dec 12", "middle Dec 13", "end Dec 14"}},
	}
	label := regexp.MustCompile(`<text x="[^"]*" y="` + num(dateY) + `" font-size="11" fill="[^"]*" text-anchor="(\w+)">([^<]*)</text>`)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(Spec{Branch: "main", Points: tt.points, PR: 90}, Light)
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

func TestRenderNeedsTwoToThirtyPoints(t *testing.T) {
	if MaxPoints != 30 {
		t.Errorf("MaxPoints = %d, want 30", MaxPoints)
	}
	for _, n := range []int{0, 1, MaxPoints + 1} {
		if got := Render(Spec{Branch: "main", Points: series(make([]float64, n)...), PR: 90}, Light); got != nil {
			t.Errorf("Render with %d points = %d bytes, want nil", n, len(got))
		}
	}
	for _, n := range []int{2, MaxPoints} {
		if got := Render(Spec{Branch: "main", Points: series(make([]float64, n)...), PR: 90}, Light); got == nil {
			t.Errorf("Render with %d points = nil", n)
		}
	}
}

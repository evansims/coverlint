package report

import (
	"slices"
	"testing"
	"time"

	"github.com/evansims/coverlint/internal/chart"
)

var rangesNow = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func daysAgo(days ...float64) []chart.Point {
	points := make([]chart.Point, len(days))
	for i, d := range days {
		points[i] = chart.Point{At: rangesNow.Add(-time.Duration(d * float64(24*time.Hour))), Value: 90 + float64(i%10)}
	}
	slices.SortFunc(points, func(a, b chart.Point) int { return a.At.Compare(b.At) })
	return points
}

func every(from, step float64, count int) []float64 {
	days := make([]float64, count)
	for i := range days {
		days[i] = from + step*float64(i)
	}
	return days
}

func rangeNames(ranges []Range) []string {
	names := make([]string, len(ranges))
	for i, r := range ranges {
		names[i] = r.Name
	}
	return names
}

func TestRanges(t *testing.T) {
	tests := []struct {
		name   string
		points []chart.Point
		want   []string
		sizes  []int
	}{
		{"five pushes in the last week", daysAgo(every(0.5, 1.3, 5)...), []string{"3-months"}, []int{5}},
		{"100 pushes in the last month", daysAgo(every(0.1, 0.29, 100)...), []string{"3-months"}, []int{60}},
		{"40 pushes over 2 years, 3 recent", daysAgo(append([]float64{1, 10, 20}, every(100, 17, 37)...)...), []string{"3-months", "30-pushes", "all"}, []int{3, 30, 40}},
		{"one recent push and 10 older", daysAgo(append([]float64{5}, every(120, 30, 10)...)...), []string{"30-pushes"}, []int{11}},
		{"a single push", daysAgo(3), nil, nil},
		{"no pushes", nil, nil, nil},
		{"a year of daily pushes", daysAgo(every(0.5, 1, 365)...), []string{"3-months", "12-months"}, []int{60, 60}},
		{"three years of daily pushes", daysAgo(every(0.5, 1, 1100)...), []string{"3-months", "12-months", "all"}, []int{60, 60, 60}},
		{"three years of pushes every 5 days", daysAgo(every(0.5, 5, 220)...), []string{"3-months", "30-pushes", "12-months", "all"}, []int{19, 30, 60, 60}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Ranges(tt.points, rangesNow)
			if !slices.Equal(rangeNames(got), tt.want) {
				t.Fatalf("Ranges = %q, want %q", rangeNames(got), tt.want)
			}
			for i, r := range got {
				if len(r.Points) != tt.sizes[i] {
					t.Errorf("%s has %d points, want %d", r.Name, len(r.Points), tt.sizes[i])
				}
				if len(r.Points) > chart.MaxTrendPoints {
					t.Errorf("%s has %d points, more than %d", r.Name, len(r.Points), chart.MaxTrendPoints)
				}
				if last := tt.points[len(tt.points)-1]; r.Points[len(r.Points)-1] != last {
					t.Errorf("%s ends at %v, want the latest push %v", r.Name, r.Points[len(r.Points)-1], last)
				}
			}
		})
	}
}

func TestRangesLabels(t *testing.T) {
	got := Ranges(daysAgo(every(0.5, 5, 220)...), rangesNow)
	want := []struct{ name, label string }{
		{"3-months", "Last 3 months"},
		{"30-pushes", "Last 30 pushes"},
		{"12-months", "Last 12 months"},
		{"all", "All time"},
	}
	if len(got) != len(want) {
		t.Fatalf("Ranges gave %d ranges, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Label != w.label {
			t.Errorf("range %d = %q %q, want %q %q", i, got[i].Name, got[i].Label, w.name, w.label)
		}
	}
}

func TestRangesCutoffs(t *testing.T) {
	points := []chart.Point{
		{At: rangesNow.AddDate(-1, 0, 0), Value: 80},
		{At: rangesNow.AddDate(-1, 0, 0).Add(time.Second), Value: 81},
		{At: rangesNow.AddDate(0, -3, 0), Value: 82},
		{At: rangesNow.AddDate(0, -3, 0).Add(time.Second), Value: 83},
		{At: rangesNow.Add(time.Hour), Value: 84},
	}
	got := Ranges(points, rangesNow)
	want := []struct {
		name   string
		values []float64
	}{
		{"3-months", []float64{83, 84}},
		{"30-pushes", []float64{80, 81, 82, 83, 84}},
	}
	if len(got) != len(want) {
		t.Fatalf("Ranges = %q, want 3-months and 30-pushes", rangeNames(got))
	}
	for i, w := range want {
		var values []float64
		for _, p := range got[i].Points {
			values = append(values, p.Value)
		}
		if got[i].Name != w.name || !slices.Equal(values, w.values) {
			t.Errorf("range %d = %s %v, want %s %v", i, got[i].Name, values, w.name, w.values)
		}
	}
}

func TestRangesTwelveMonthsAfterThreeMonths(t *testing.T) {
	got := Ranges(daysAgo(10, 200, 300), rangesNow)
	if want := []string{"30-pushes"}; !slices.Equal(rangeNames(got), want) {
		t.Errorf("Ranges = %q, want %q", rangeNames(got), want)
	}
	got = Ranges(daysAgo(append(every(0.5, 1, 30), 200, 300)...), rangesNow)
	if want := []string{"3-months", "12-months"}; !slices.Equal(rangeNames(got), want) {
		t.Errorf("Ranges = %q, want %q", rangeNames(got), want)
	}
}

func TestRangesComparesStartTimes(t *testing.T) {
	at := rangesNow.AddDate(0, -6, 0)
	points := make([]chart.Point, 40)
	for i := range points {
		points[i] = chart.Point{At: at, Value: float64(i)}
	}
	got := Ranges(points, rangesNow)
	if want := []string{"30-pushes"}; !slices.Equal(rangeNames(got), want) {
		t.Errorf("Ranges = %q, want %q", rangeNames(got), want)
	}
}

func TestRangesLeavesInputAlone(t *testing.T) {
	points := daysAgo(every(0.5, 1, 40)...)
	before := slices.Clone(points)
	for _, r := range Ranges(points, rangesNow) {
		for i := range r.Points {
			r.Points[i].Value = -1
		}
	}
	if !slices.Equal(points, before) {
		t.Error("changing a range's points changed the input")
	}
}

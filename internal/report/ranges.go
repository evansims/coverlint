package report

import (
	"slices"
	"sort"
	"time"

	"github.com/evansims/coverlint/internal/chart"
)

const recentPushes = 30

type Range struct {
	Name   string
	Label  string
	Points []chart.Point
}

func Ranges(points []chart.Point, now time.Time) []Range {
	since := func(cutoff time.Time) int {
		return sort.Search(len(points), func(i int) bool { return points[i].At.After(cutoff) })
	}
	candidates := []struct {
		name, label string
		from        int
		thin        bool
	}{
		{"3-months", "Last 3 months", since(now.AddDate(0, -3, 0)), true},
		{"30-pushes", "Last 30 pushes", max(0, len(points)-recentPushes), false},
		{"12-months", "Last 12 months", since(now.AddDate(-1, 0, 0)), true},
		{"all", "All time", 0, true},
	}
	var ranges []Range
	var earliest time.Time
	for _, c := range candidates {
		if len(points)-c.from < 2 {
			continue
		}
		start := points[c.from].At
		if len(ranges) > 0 && !start.Before(earliest) {
			continue
		}
		earliest = start
		drawn := slices.Clone(points[c.from:])
		if c.thin {
			drawn = chart.Thin(drawn, chart.MaxTrendPoints)
		}
		ranges = append(ranges, Range{Name: c.name, Label: c.label, Points: drawn})
	}
	return ranges
}

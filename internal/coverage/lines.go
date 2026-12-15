package coverage

import (
	"bytes"
	"cmp"
	"container/heap"
	"errors"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
)

var (
	errLinesTooLarge   = errors.New("line coverage skipped: the line data would be larger than 32 MiB")
	errLinesInvalid    = errors.New("line coverage skipped: the report has values the line data cannot hold")
	errLinesUnwritable = errors.New("line coverage skipped: the line data file could not be written")
)

var buildLineData = buildLines

func buildLines(inp *Input, combined *CoverageResult) *lines.Data {
	var files []lines.File
	for name, detail := range combined.FileDetails {
		if _, both := combined.BlockDetails[name]; both {
			continue
		}
		if runs := lineRuns(detail.Lines, !detail.NoCounts); len(runs) > 0 {
			files = append(files, lines.File{Path: name, Kind: lines.KindLines, Counts: !detail.NoCounts, Lines: runs})
		}
	}
	for name, blocks := range combined.BlockDetails {
		if _, both := combined.FileDetails[name]; both {
			continue
		}
		if runs := blockRuns(blocks, !combined.GoSetMode); len(runs) > 0 {
			files = append(files, lines.File{Path: name, Kind: lines.KindGo, Counts: !combined.GoSetMode, Lines: runs})
		}
	}
	if len(files) == 0 {
		return nil
	}
	slices.SortFunc(files, func(a, b lines.File) int { return strings.Compare(a.Path, b.Path) })
	return &lines.Data{Schema: lines.Schema, WorkingDirectory: lineDataDir(inp.WorkDir), Files: files}
}

func lineDataDir(dir string) string {
	if filepath.IsAbs(dir) || filepath.VolumeName(dir) != "" {
		return ""
	}
	dir = path.Clean(filepath.ToSlash(dir))
	if record.CheckRepoPath(dir) != nil {
		return ""
	}
	return dir
}

func lineRuns(counts map[int]int64, keepCounts bool) [][3]int64 {
	var runs [][3]int64
	for _, line := range slices.Sorted(maps.Keys(counts)) {
		if line < 1 || line > lines.MaxLine {
			continue
		}
		runs = appendRun(runs, int64(line), int64(line), runCount(counts[line], keepCounts))
	}
	return runs
}

type span struct {
	start, end, count int64
}

type spanHeap []span

func (h spanHeap) Len() int           { return len(h) }
func (h spanHeap) Less(i, j int) bool { return h[i].count > h[j].count }
func (h spanHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *spanHeap) Push(x any)        { *h = append(*h, x.(span)) }
func (h *spanHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

func blockRuns(blocks map[string]*BlockEntry, keepCounts bool) [][3]int64 {
	spans := make([]span, 0, len(blocks))
	bounds := make([]int64, 0, 2*len(blocks))
	for key, block := range blocks {
		start, end, err := parseBlockRange(key)
		if err != nil {
			continue
		}
		s := span{
			start: max(int64(start), 1),
			end:   min(int64(end), lines.MaxLine),
			count: runCount(block.Count, keepCounts),
		}
		if s.end < s.start {
			continue
		}
		spans = append(spans, s)
		bounds = append(bounds, s.start, s.end+1)
	}
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.start, b.start) })
	slices.Sort(bounds)
	bounds = slices.Compact(bounds)

	var runs [][3]int64
	active := &spanHeap{}
	next := 0
	for i := 0; i+1 < len(bounds); i++ {
		at := bounds[i]
		for ; next < len(spans) && spans[next].start <= at; next++ {
			heap.Push(active, spans[next])
		}
		for active.Len() > 0 && (*active)[0].end < at {
			heap.Pop(active)
		}
		if active.Len() > 0 {
			runs = appendRun(runs, at, bounds[i+1]-1, (*active)[0].count)
		}
	}
	return runs
}

func runCount(count int64, keepCounts bool) int64 {
	if !keepCounts {
		count = min(count, 1)
	}
	return max(count, 0)
}

func appendRun(runs [][3]int64, start, end, count int64) [][3]int64 {
	if n := len(runs); n > 0 && runs[n-1][1]+1 == start && runs[n-1][2] == count {
		runs[n-1][1] = end
		return runs
	}
	return append(runs, [3]int64{start, end, count})
}

func saveLines(recordPath string, data *lines.Data) error {
	var buf bytes.Buffer
	if err := data.Encode(&buf); errors.Is(err, lines.ErrTooLarge) {
		return errLinesTooLarge
	} else if err != nil {
		return errLinesInvalid
	}
	linesPath := filepath.Join(filepath.Dir(recordPath), lines.FileName)
	if os.WriteFile(linesPath, buf.Bytes(), 0o644) != nil || WriteOutput("lines", linesPath) != nil {
		return errLinesUnwritable
	}
	return nil
}

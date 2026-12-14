package patch

import (
	"math"
	"slices"
	"strings"
)

type Block struct {
	Start, End int
	Count      int64
}

type FileCoverage struct {
	Path   string
	Lines  map[int]int64
	Blocks []Block
}

type FileResult struct {
	Path       string   `json:"path"`
	ReportPath string   `json:"report_path"`
	Covered    int      `json:"covered"`
	Total      int      `json:"total"`
	Uncovered  [][2]int `json:"uncovered"`
}

type Result struct {
	Covered   int          `json:"covered"`
	Total     int          `json:"total"`
	Percent   float64      `json:"percent"`
	Files     []FileResult `json:"files"`
	Ambiguous []string     `json:"ambiguous,omitempty"`
}

type lineState int8

const (
	noData lineState = iota
	notCovered
	covered
)

type claim struct {
	diff  int
	score int
}

type scored struct {
	file      int
	candidate []string
}

type candidate struct {
	path  []string
	reach int
}

type entryKind int

const (
	relativeEntry entryKind = iota
	goProfileEntry
	absoluteEntry
)

func Compute(diff []FileDiff, files []FileCoverage, workDir string) Result {
	matches, ambiguous := match(diff, files, workDir)
	result := Result{Files: []FileResult{}, Ambiguous: ambiguous}
	for i, d := range diff {
		f, ok := matches[i]
		if !ok {
			continue
		}
		file := classify(d, &files[f])
		if file.Total == 0 {
			continue
		}
		result.Covered += file.Covered
		result.Total += file.Total
		result.Files = append(result.Files, file)
	}
	slices.SortFunc(result.Files, func(a, b FileResult) int { return strings.Compare(a.Path, b.Path) })
	result.Percent = percent(result.Covered, result.Total)
	return result
}

func percent(covered, total int) float64 {
	if total == 0 {
		return 100
	}
	return math.Round(float64(covered)*1000/float64(total)) / 10
}

func classify(d FileDiff, file *FileCoverage) FileResult {
	lines := slices.Compact(slices.Sorted(slices.Values(d.Added)))
	states := make([]lineState, len(lines))
	for i, n := range lines {
		if count, ok := file.Lines[n]; ok {
			states[i] = notCovered
			if count > 0 {
				states[i] = covered
			}
		}
	}
	for _, b := range file.Blocks {
		i, _ := slices.BinarySearch(lines, b.Start)
		for ; i < len(lines) && lines[i] <= b.End; i++ {
			if b.Count > 0 {
				states[i] = covered
			} else if states[i] == noData {
				states[i] = notCovered
			}
		}
	}
	result := FileResult{Path: d.Path, ReportPath: file.Path, Uncovered: [][2]int{}}
	for i, state := range states {
		switch state {
		case covered:
			result.Covered++
		case notCovered:
			result.Uncovered = appendToRuns(result.Uncovered, lines[i])
		}
		if state != noData {
			result.Total++
		}
	}
	return result
}

func appendToRuns(runs [][2]int, n int) [][2]int {
	if last := len(runs) - 1; last >= 0 && runs[last][1]+1 == n {
		runs[last][1] = n
		return runs
	}
	return append(runs, [2]int{n, n})
}

func match(diff []FileDiff, files []FileCoverage, workDir string) (map[int]int, []string) {
	base := segments(workDir)
	owns := make([][]string, len(files))
	var roots [3][]string
	var seen [3]bool
	for i, f := range files {
		owns[i] = segments(f.Path)
		if len(owns[i]) == 0 {
			continue
		}
		k, dir := kindOf(f), owns[i][:len(owns[i])-1]
		if !seen[k] {
			roots[k], seen[k] = dir, true
		}
		roots[k] = roots[k][:commonPrefix(roots[k], dir)]
	}
	candidates := make([][]candidate, len(files))
	byName := make(map[string][]int)
	for i, f := range files {
		own := owns[i]
		if len(own) == 0 {
			continue
		}
		k := kindOf(f)
		reach := len(roots[k])
		if k != relativeEntry && reach == 0 {
			reach = len(own)
		}
		candidates[i] = []candidate{{path: own, reach: reach}}
		if len(base) > 0 && !isAbsolute(f.Path) {
			candidates[i] = append(candidates[i], candidate{path: append(slices.Clip(base), own...), reach: len(base) + reach})
		}
		name := own[len(own)-1]
		byName[name] = append(byName[name], i)
	}

	ambiguous := make(map[int]bool)
	claims := make(map[int][]claim)
	for i, d := range diff {
		changed := segments(d.Path)
		if len(changed) == 0 {
			continue
		}
		best := 0
		var top []scored
		for _, f := range byName[changed[len(changed)-1]] {
			score, candidate := entryScore(changed, candidates[f])
			switch {
			case score > best:
				best, top = score, []scored{{file: f, candidate: candidate}}
			case score == best && score > 0:
				top = append(top, scored{file: f, candidate: candidate})
			}
		}
		if len(top) == 0 {
			continue
		}
		if f, ok := breakTie(changed, top); ok {
			claims[f] = append(claims[f], claim{diff: i, score: best})
		} else {
			ambiguous[i] = true
		}
	}

	matches := make(map[int]int)
	for f, fileClaims := range claims {
		top := slices.MaxFunc(fileClaims, func(a, b claim) int { return a.score - b.score }).score
		var winners []int
		for _, c := range fileClaims {
			if c.score == top {
				winners = append(winners, c.diff)
			}
		}
		if len(winners) == 1 {
			matches[winners[0]] = f
			continue
		}
		for _, i := range winners {
			ambiguous[i] = true
		}
	}

	var paths []string
	for i := range ambiguous {
		paths = append(paths, diff[i].Path)
	}
	slices.Sort(paths)
	return matches, slices.Compact(paths)
}

func kindOf(f FileCoverage) entryKind {
	switch {
	case len(f.Blocks) > 0:
		return goProfileEntry
	case isAbsolute(f.Path):
		return absoluteEntry
	default:
		return relativeEntry
	}
}

func entryScore(changed []string, candidates []candidate) (int, []string) {
	best, bestCandidate := 0, []string(nil)
	for _, c := range candidates {
		if score := suffixScore(changed, c); score > best {
			best, bestCandidate = score, c.path
		}
	}
	return best, bestCandidate
}

func breakTie(changed []string, tied []scored) (int, bool) {
	if len(tied) == 1 {
		return tied[0].file, true
	}
	leading := make([][]string, len(tied))
	for i, t := range tied {
		leading[i] = t.candidate[:max(0, len(t.candidate)-len(changed))]
	}
	common := len(leading[0])
	for _, l := range leading[1:] {
		common = min(common, commonPrefix(leading[0], l))
	}
	winner := -1
	for i, t := range tied {
		if len(leading[i]) == common {
			if winner >= 0 {
				return 0, false
			}
			winner = t.file
		}
	}
	return winner, winner >= 0
}

func commonPrefix(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func suffixScore(changed []string, c candidate) int {
	a, b := c.path, changed
	if len(a) > len(b) {
		if len(a)-len(b) > c.reach {
			return 0
		}
		a, b = b, a
	}
	if slices.Equal(a, b[len(b)-len(a):]) {
		return len(a)
	}
	return 0
}

func segments(path string) []string {
	path = strings.TrimPrefix(strings.ReplaceAll(path, `\`, "/"), driveLetter(path))
	var out []string
	for _, segment := range strings.Split(path, "/") {
		if segment != "" && segment != "." {
			out = append(out, segment)
		}
	}
	return out
}

func isAbsolute(path string) bool {
	return driveLetter(path) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
}

func driveLetter(path string) string {
	if len(path) >= 2 && path[1] == ':' && ('a' <= path[0]|0x20 && path[0]|0x20 <= 'z') {
		return path[:2]
	}
	return ""
}

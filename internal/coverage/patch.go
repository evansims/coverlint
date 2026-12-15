package coverage

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/evansims/coverlint/internal/md"
	"github.com/evansims/coverlint/internal/patch"
)

const (
	maxPatchRows        = 50
	maxPatchRanges      = 12
	maxPatchAnnotations = 10
)

func computePatch(inp *Input, combined *CoverageResult) (*patch.Result, error) {
	if inp.DiffPath == "" {
		return nil, nil
	}
	f, err := os.Open(inp.DiffPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	diff, err := patch.ParseDiff(f)
	if err != nil {
		return nil, err
	}
	result := patch.Compute(diff, reportFiles(combined), inp.WorkDir)
	return &result, nil
}

func reportFiles(combined *CoverageResult) []patch.FileCoverage {
	byPath := make(map[string]*patch.FileCoverage)
	entry := func(path string) *patch.FileCoverage {
		if byPath[path] == nil {
			byPath[path] = &patch.FileCoverage{Path: path}
		}
		return byPath[path]
	}
	for path, detail := range combined.FileDetails {
		entry(path).Lines = detail.Lines
	}
	for path, blocks := range combined.BlockDetails {
		file := entry(path)
		for key, block := range blocks {
			start, end, err := parseBlockRange(key)
			if err != nil {
				continue
			}
			file.Blocks = append(file.Blocks, patch.Block{Start: start, End: end, Count: block.Count})
		}
	}
	files := make([]patch.FileCoverage, 0, len(byPath))
	for _, path := range slices.Sorted(maps.Keys(byPath)) {
		files = append(files, *byPath[path])
	}
	return files
}

func patchViolation(result *patch.Result, minPatch *float64) (Violation, bool) {
	if minPatch == nil || result.Total == 0 {
		return Violation{}, false
	}
	actual := float64(result.Covered) * 100 / float64(result.Total)
	if !belowMinimum(actual, *minPatch) {
		return Violation{}, false
	}
	return Violation{
		Entry:    "coverage",
		Metric:   "patch",
		Actual:   actual,
		Required: *minPatch,
		Detail:   fmt.Sprintf("%d of %d not covered", result.Total-result.Covered, result.Total),
	}, true
}

func emitPatchAnnotations(annotator *Annotator, result *patch.Result) {
	emitted := 0
	for _, file := range result.Files {
		for _, lines := range file.Uncovered {
			if emitted == maxPatchAnnotations {
				return
			}
			message := fmt.Sprintf("Changed line %d is not covered by tests", lines[0])
			if lines[0] != lines[1] {
				message = fmt.Sprintf("Changed lines %d-%d are not covered by tests", lines[0], lines[1])
			}
			annotator.EmitFile("warning", file.Path, lines[0], lines[1], message)
			emitted++
		}
	}
}

func patchSummary(result *patch.Result, minPatch *float64) string {
	var sb strings.Builder
	sb.WriteString("### Changed lines\n\n")
	if result.Total == 0 {
		sb.WriteString("No measurable changed lines.\n\n")
	} else {
		fmt.Fprintf(&sb, "**%.1f%%** of changed lines are covered (%d of %d).", result.Percent, result.Covered, result.Total)
		if minPatch != nil {
			fmt.Fprintf(&sb, " Minimum: %.1f%%.", *minPatch)
		}
		sb.WriteString("\n\n")
	}
	writeUncoveredTable(&sb, result.Files)
	if len(result.Ambiguous) > 0 {
		paths := make([]string, len(result.Ambiguous))
		for i, path := range result.Ambiguous {
			paths[i] = md.Code(path)
		}
		fmt.Fprintf(&sb, "Skipped, matched by more than one report entry: %s\n\n", strings.Join(paths, ", "))
	}
	return sb.String()
}

func writeUncoveredTable(sb *strings.Builder, files []patch.FileResult) {
	var rows []patch.FileResult
	for _, file := range files {
		if len(file.Uncovered) > 0 {
			rows = append(rows, file)
		}
	}
	if len(rows) == 0 {
		return
	}
	sb.WriteString("| File | Covered | Lines not covered |\n")
	sb.WriteString("|------|---------|-------------------|\n")
	for _, file := range rows[:min(len(rows), maxPatchRows)] {
		fmt.Fprintf(sb, "| %s | %d of %d | %s |\n", md.Code(file.Path), file.Covered, file.Total, formatRanges(file.Uncovered))
	}
	sb.WriteString("\n")
	if more := len(rows) - maxPatchRows; more > 0 {
		if more == 1 {
			sb.WriteString("…and 1 more file\n\n")
		} else {
			fmt.Fprintf(sb, "…and %d more files\n\n", more)
		}
	}
}

func formatRanges(ranges [][2]int) string {
	shown := ranges[:min(len(ranges), maxPatchRanges)]
	parts := make([]string, 0, len(shown)+1)
	for _, lines := range shown {
		if lines[0] == lines[1] {
			parts = append(parts, strconv.Itoa(lines[0]))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", lines[0], lines[1]))
		}
	}
	if more := len(ranges) - len(shown); more > 0 {
		parts = append(parts, fmt.Sprintf("+%d more", more))
	}
	return strings.Join(parts, ", ")
}

package coverage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxCoverageFileSize is the maximum allowed size for a coverage report file (50 MB).
const maxCoverageFileSize = 50 * 1024 * 1024

// readCoverageFile reads a coverage file with size validation.
// Uses a single file handle to avoid TOCTOU between size check and read.
func readCoverageFile(path string) (data []byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("closing coverage file %q: %w", path, cerr)
		}
	}()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
	}
	if info.Size() > maxCoverageFileSize {
		return nil, fmt.Errorf("coverage file %q exceeds maximum size of %d bytes (%d bytes)", path, maxCoverageFileSize, info.Size())
	}

	data, err = io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
	}
	return data, nil
}

// formatResult pairs a format name with its parsed coverage results.
type formatResult struct {
	Format  string
	Results []*CoverageResult
}

var stdout io.Writer = os.Stdout

// Run is the main entry point for the coverage action.
func Run() error {
	inp, err := ParseInputs()
	if err != nil {
		return &ConfigError{Message: err.Error(), Cause: err}
	}

	annotator := NewAnnotator(inp.Annotations, stdout)

	// Parse coverage files grouped by format
	var perFormat []formatResult

	if strings.TrimSpace(inp.Path) == "" && inp.AutoFormat {
		// Both format and path auto-discovered
		discovered, err := DiscoverAllReports(inp.WorkDir)
		if err != nil {
			return &ConfigError{Message: err.Error(), Cause: err}
		}
		annotator.Emit("notice", fmt.Sprintf("auto-discovered %d report(s): %s",
			len(discovered), strings.Join(discovered, ", ")))

		perFormat, err = parseWithFormats(discovered, inp.Formats, inp.WorkDir)
		if err != nil {
			return &ConfigError{Message: err.Error(), Cause: err}
		}

		var detectedFormats []string
		for _, fr := range perFormat {
			detectedFormats = append(detectedFormats, fr.Format)
		}
		annotator.Emit("notice", fmt.Sprintf("auto-detected format(s): %s",
			strings.Join(detectedFormats, ", ")))
	} else if strings.TrimSpace(inp.Path) == "" {
		// Explicit formats, auto-discover paths per format
		for _, format := range inp.Formats {
			results, err := discoverAndParse(format, inp.WorkDir, annotator)
			if err != nil {
				return &ConfigError{Message: err.Error(), Cause: err}
			}
			perFormat = append(perFormat, formatResult{Format: format, Results: results})
		}
	} else {
		// Explicit paths: resolve once, then route each file to matching parser
		resolved, err := ResolvePaths(inp.Path, inp.WorkDir)
		if err != nil {
			return &ConfigError{Message: err.Error(), Cause: err}
		}
		perFormat, err = parseWithFormats(resolved, inp.Formats, inp.WorkDir)
		if err != nil {
			return &ConfigError{Message: err.Error(), Cause: err}
		}
	}

	if len(perFormat) == 0 {
		return &ConfigError{Message: "no coverage reports were parsed"}
	}

	// Build per-format merged results and entry results
	multiFormat := len(perFormat) > 1
	var allParsed []*CoverageResult
	var entryResults []EntryResult

	for _, fr := range perFormat {
		allParsed = append(allParsed, fr.Results...)

		if multiFormat {
			entry := buildEntryResult(fr.Format, MergeResults(fr.Results), inp.Threshold.Weights)
			entry.Passed = true // per-format rows don't show pass/fail
			entryResults = append(entryResults, entry)
		}
	}

	// Merge all results for the combined/total result
	combined := MergeResults(allParsed)
	if len(allParsed) > 1 {
		annotator.Emit("notice", fmt.Sprintf("merged %d coverage reports", len(allParsed)))
	}
	cr := CheckThresholds(combined, &inp.Threshold)
	hasThresholds := inp.Threshold.MinCoverage != nil || inp.Threshold.Line != nil || inp.Threshold.Branch != nil || inp.Threshold.Function != nil

	// Single-format: label the row with the format name; multi-format: "Total"
	var totalLabel string
	if multiFormat {
		totalLabel = "Total"
	} else {
		totalLabel = perFormat[0].Format
	}
	totalEntry := buildEntryResult(totalLabel, combined, inp.Threshold.Weights)

	// Collect actual format names for messages
	var formatNames []string
	for _, fr := range perFormat {
		formatNames = append(formatNames, fr.Format)
	}

	for _, s := range cr.Skipped {
		annotator.Emit("notice", fmt.Sprintf("%s: %s threshold configured but not reported by %s format, so it was skipped",
			s.Entry, s.Metric, strings.Join(formatNames, ", ")))
	}

	// Emit annotations
	for _, v := range cr.Violations {
		annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(v))
	}

	patchResult, patchErr := computePatch(inp, combined)
	var patchFailure *Violation
	if patchResult != nil {
		if v, failed := patchViolation(patchResult, inp.MinPatch); failed {
			patchFailure = &v
		}
	}

	if cr.Passed && patchFailure == nil {
		var parts []string
		if totalEntry.Score != nil {
			parts = append(parts, fmt.Sprintf("score %.1f%%", *totalEntry.Score))
		}
		if totalEntry.Line != nil {
			parts = append(parts, fmt.Sprintf("line %.1f%%", *totalEntry.Line))
		}
		if totalEntry.Branch != nil {
			parts = append(parts, fmt.Sprintf("branch %.1f%%", *totalEntry.Branch))
		}
		if totalEntry.Function != nil {
			parts = append(parts, fmt.Sprintf("function %.1f%%", *totalEntry.Function))
		}
		if hasThresholds && len(parts) > 0 {
			msg := fmt.Sprintf("coverage: %s (all minimums met)", strings.Join(parts, ", "))
			annotator.Emit("notice", msg)
		} else if len(parts) > 0 {
			annotator.Emit("notice", fmt.Sprintf("coverage: %s", strings.Join(parts, ", ")))
		}
	}

	// Baseline comparison (before writing outputs so cr.Passed reflects delta violations)
	if prev, warning := resolveBaseline(inp); warning != "" {
		annotator.Emit("warning", warning)
	} else if prev != nil {
		deltaViolations := CompareBaseline(prev, cr.Score, inp.MinDelta)
		if len(deltaViolations) > 0 {
			cr.Violations = append(cr.Violations, deltaViolations...)
			cr.Passed = false
			for _, v := range deltaViolations {
				annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(v))
			}
		}
	}

	if patchErr != nil {
		annotator.Emit("warning", fmt.Sprintf("changed-line coverage skipped: %v", patchErr))
	}
	var sections []string
	if patchResult != nil {
		if patchFailure != nil {
			cr.Violations = append(cr.Violations, *patchFailure)
			cr.Passed = false
			annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(*patchFailure))
		}
		emitPatchAnnotations(annotator, patchResult)
		sections = append(sections, patchSummary(patchResult, inp.MinPatch))
	}

	totalEntry.Passed = cr.Passed

	var resultsForOutput []EntryResult
	var totalForSummary *EntryResult
	if multiFormat {
		resultsForOutput = entryResults
		totalForSummary = &totalEntry
	} else {
		resultsForOutput = []EntryResult{totalEntry}
	}

	// Compute suggestions if enabled
	var suggestions []Suggestion
	if inp.Suggestions && len(combined.Files) > 0 {
		suggestions = RankSuggestions(combined.Files)
	}

	// Generate SARIF report if configured
	var sarifJSON string
	if inp.SARIFMaxResults > 0 {
		repoPath, ok := sarifRepoPaths(inp, combined)
		if !ok {
			annotator.Emit("warning", "SARIF uses the paths in the coverage report, because the repository's file list could not be read")
		}
		sarifDoc, leftOut := GenerateSARIF(combined.FileDetails, combined.BlockDetails, inp.SARIFMaxResults, inp.ToolVersion, repoPath)
		if leftOut == 1 {
			annotator.Emit("notice", "SARIF left out 1 file that matches no single file in the repository")
		} else if leftOut > 1 {
			annotator.Emit("notice", fmt.Sprintf("SARIF left out %d files that match no single file in the repository", leftOut))
		}
		sarifBytes, merr := json.MarshalIndent(sarifDoc, "", "  ")
		if merr != nil {
			annotator.Emit("warning", fmt.Sprintf("failed to marshal SARIF: %v", merr))
		} else {
			sarifJSON = string(sarifBytes)
			annotator.Emit("notice", "SARIF output generated")
		}
	}

	// Write job summary and outputs
	// For multi-format, include per-format rows + total footer
	allResults := resultsForOutput
	if totalForSummary != nil {
		allResults = append(allResults, *totalForSummary)
	}

	if err := WriteJobSummary(allResults, totalForSummary != nil, suggestions, sections...); err != nil {
		annotator.Emit("warning", fmt.Sprintf("failed to write job summary: %v", err))
	}

	// Always generate baseline output
	var baselineOutput *BaselineData
	bd := GenerateBaseline(allResults)
	baselineOutput = &bd

	if err := WriteOutputs(cr.Passed, allResults, baselineOutput, sarifJSON); err != nil {
		annotator.Emit("warning", fmt.Sprintf("failed to write outputs: %v", err))
	}

	if patchResult != nil {
		patchJSON, perr := json.Marshal(patchResult)
		if perr == nil {
			perr = WriteOutput("patch", string(patchJSON))
		}
		if perr != nil {
			annotator.Emit("warning", fmt.Sprintf("failed to write patch output: %v", perr))
		}
	}

	if inp.Record {
		recordPath, err := saveRecord(inp.RecordDir, buildRecord(inp, cr, combined, patchResult))
		if err != nil {
			annotator.Emit("warning", err.Error())
		} else if data := buildLineData(inp, combined); data != nil {
			if err := saveLines(recordPath, data); err != nil {
				annotator.Emit("warning", err.Error())
			}
		}
	}

	if !cr.Passed && inp.FailOnError {
		return &ThresholdError{Message: "coverage below threshold"}
	}

	return nil
}

func resolveBaseline(inp *Input) (*BaselineData, string) {
	source := inp.Baseline
	switch {
	case source != "":
	case inp.BaselinePath != "":
		data, err := readBaselineFile(inp.BaselinePath)
		if err != nil {
			return nil, fmt.Sprintf("failed to load baseline: %v", err)
		}
		source = data
	case inp.MinDelta == nil:
		return nil, ""
	default:
		return nil, noBaselineWarning(inp)
	}
	prev, err := LoadBaseline(source)
	if err != nil {
		return nil, fmt.Sprintf("failed to load baseline: %v", err)
	}
	return prev, ""
}

func noBaselineWarning(inp *Input) string {
	switch inp.BaselineStatus {
	case "missing":
		return fmt.Sprintf("min-delta is set but no coverage-baseline.json was found on branch %s, so the delta comparison was skipped. The publish action stores one after a push to the default branch passes; if it has, check that the token can read this repository.", inp.BaselineBranch)
	case "error":
		return fmt.Sprintf("min-delta is set but the stored baseline could not be read from branch %s, so the delta comparison was skipped. The token needs contents: read.", inp.BaselineBranch)
	}
	return "min-delta is set but no baseline was provided, so the delta comparison was skipped"
}

func readBaselineFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBaselineSize+1))
	return string(data), err
}

func violationLevel(failOnError bool) string {
	if failOnError {
		return "error"
	}
	return "warning"
}

// parseWithFormats tries each parser in order against each file and groups
// results by which parser succeeded. Used when paths are known but format
// may need to be auto-detected (or when multiple formats are configured
// with explicit paths).
func parseWithFormats(paths []string, formats []string, workDir string) ([]formatResult, error) {
	type namedParser struct {
		name   string
		parser parserFunc
	}
	var nps []namedParser
	for _, f := range formats {
		p, err := getParser(f)
		if err != nil {
			return nil, err
		}
		nps = append(nps, namedParser{name: f, parser: p})
	}

	results := map[string][]*CoverageResult{}
	for _, p := range paths {
		fullPath := filepath.Join(workDir, p)
		data, err := readCoverageFile(fullPath)
		if err != nil {
			return nil, err
		}

		matched := false
		var failures []string
		for _, np := range nps {
			result, err := np.parser(data)
			if err == nil {
				results[np.name] = append(results[np.name], result)
				matched = true
				break
			}
			failures = append(failures, parserFailure(np.name, err))
		}
		if !matched {
			if len(failures) == 1 {
				return nil, fmt.Errorf("parsing %q: %s", p, failures[0])
			}
			return nil, fmt.Errorf("parsing %q: no configured parser succeeded (%s)", p, strings.Join(failures, "; "))
		}
	}

	// Preserve format order from input
	var out []formatResult
	for _, f := range formats {
		if r, ok := results[f]; ok {
			out = append(out, formatResult{Format: f, Results: r})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no coverage reports could be parsed")
	}
	return out, nil
}

const maxParserFailureLength = 300

func parserFailure(format string, err error) string {
	reason := err.Error()
	if !strings.HasPrefix(reason, format+": ") {
		reason = format + ": " + reason
	}
	if len(reason) > maxParserFailureLength {
		reason = strings.ToValidUTF8(reason[:maxParserFailureLength], "") + "..."
	}
	return reason
}

// buildEntryResult creates an EntryResult from a CoverageResult.
func buildEntryResult(name string, r *CoverageResult, w Weights) EntryResult {
	entry := EntryResult{Name: name}
	if r.Line != nil {
		pct := r.Line.Pct()
		entry.Line = &pct
	}
	if r.Branch != nil {
		pct := r.Branch.Pct()
		entry.Branch = &pct
	}
	if r.Function != nil {
		pct := r.Function.Pct()
		entry.Function = &pct
	}
	score := CoverageScore(entry.Line, entry.Branch, entry.Function, w)
	entry.Score = &score
	return entry
}

// discoverAndParse auto-discovers and parses coverage files for a single format.
func discoverAndParse(format, workDir string, annotator *Annotator) ([]*CoverageResult, error) {
	parser, err := getParser(format)
	if err != nil {
		return nil, err
	}

	discovered, err := DiscoverReports(format, workDir)
	if err != nil {
		return nil, err
	}
	annotator.Emit("notice", fmt.Sprintf("auto-discovered %d %s report(s): %s",
		len(discovered), format, strings.Join(discovered, ", ")))

	var results []*CoverageResult
	for _, p := range discovered {
		fullPath := filepath.Join(workDir, p)
		data, err := readCoverageFile(fullPath)
		if err != nil {
			return nil, err
		}

		result, err := parser(data)
		if err != nil {
			return nil, fmt.Errorf("parsing %q: %w", p, err)
		}
		results = append(results, result)
	}

	return results, nil
}

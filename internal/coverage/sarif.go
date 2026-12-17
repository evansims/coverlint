package coverage

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// sanitizeSARIFPath normalizes a file path for use in SARIF artifact URIs.
// Strips path traversal sequences, ensures the path is relative, and caps length.
func sanitizeSARIFPath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	parts := strings.Split(p, "/")
	var clean []string
	for _, part := range parts {
		if part == ".." || part == "" {
			continue
		}
		clean = append(clean, part)
	}
	p = strings.Join(clean, "/")
	if len(p) > 1024 {
		p = p[:1024]
	}
	if p == "" {
		p = "unknown"
	}
	return p
}

// defaultSARIFMaxResults is the default cap when SARIF is enabled with "true".
const defaultSARIFMaxResults = 500

// SARIFDocument represents a SARIF 2.1.0 log file.
type SARIFDocument struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []SARIFRun `json:"runs"`
}

// SARIFRun represents a single analysis run.
type SARIFRun struct {
	Tool    SARIFTool     `json:"tool"`
	Results []SARIFResult `json:"results"`
}

// SARIFTool describes the analysis tool.
type SARIFTool struct {
	Driver SARIFDriver `json:"driver"`
}

// SARIFDriver describes the tool driver (name, version, rules).
type SARIFDriver struct {
	Name    string      `json:"name"`
	Version string      `json:"version"`
	Rules   []SARIFRule `json:"rules"`
}

// SARIFRule defines a reportable rule.
type SARIFRule struct {
	ID               string          `json:"id"`
	ShortDescription SARIFMessage    `json:"shortDescription"`
	DefaultConfig    SARIFRuleConfig `json:"defaultConfiguration"`
}

// SARIFRuleConfig holds the default severity level for a rule.
type SARIFRuleConfig struct {
	Level string `json:"level"`
}

// SARIFResult represents a single finding.
type SARIFResult struct {
	RuleID    string          `json:"ruleId"`
	Message   SARIFMessage    `json:"message"`
	Locations []SARIFLocation `json:"locations"`
}

// SARIFMessage holds a human-readable message.
type SARIFMessage struct {
	Text string `json:"text"`
}

// SARIFLocation describes where a result was found.
type SARIFLocation struct {
	PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
}

// SARIFPhysicalLocation identifies a file and optional region.
type SARIFPhysicalLocation struct {
	ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
	Region           *SARIFRegion          `json:"region,omitempty"`
}

// SARIFArtifactLocation identifies an artifact by URI.
type SARIFArtifactLocation struct {
	URI string `json:"uri"`
}

// SARIFRegion identifies a region within a file.
type SARIFRegion struct {
	StartLine int `json:"startLine"`
	EndLine   int `json:"endLine,omitempty"`
}

// GenerateSARIF creates a SARIF 2.1.0 document from coverage data.
// It emits one result per uncovered line in fileDetails and one result per uncovered block in blockDetails,
// named by repoPath when it is set and left out when repoPath does not map the file.
// Results are sorted by path, then start line, then line results before block results, and then capped at maxResults.
func GenerateSARIF(fileDetails map[string]*FileLineDetail, blockDetails map[string]map[string]*BlockEntry, maxResults int, toolVersion string, repoPath func(reportPath string) (string, bool)) (SARIFDocument, int) {
	rules := []SARIFRule{
		{
			ID:               "coverage/uncovered-line",
			ShortDescription: SARIFMessage{Text: "Line not covered by tests"},
			DefaultConfig:    SARIFRuleConfig{Level: "note"},
		},
		{
			ID:               "coverage/uncovered-block",
			ShortDescription: SARIFMessage{Text: "Block not covered by tests"},
			DefaultConfig:    SARIFRuleConfig{Level: "note"},
		},
	}

	results := []SARIFResult{}
	uris := &artifactURIs{repoPath: repoPath, seen: map[string]string{}}

	if fileDetails != nil {
		results = append(results, generateLineResults(fileDetails, uris)...)
	}
	if blockDetails != nil {
		results = append(results, generateBlockResults(blockDetails, uris)...)
	}
	results = uniqueResults(results)

	sort.SliceStable(results, func(i, j int) bool {
		a := results[i].Locations[0].PhysicalLocation
		b := results[j].Locations[0].PhysicalLocation
		if a.ArtifactLocation.URI != b.ArtifactLocation.URI {
			return a.ArtifactLocation.URI < b.ArtifactLocation.URI
		}
		if a.Region.StartLine != b.Region.StartLine {
			return a.Region.StartLine < b.Region.StartLine
		}
		return results[i].RuleID == "coverage/uncovered-line" && results[j].RuleID != "coverage/uncovered-line"
	})

	// Cap results
	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}

	return SARIFDocument{
		Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
		Version: "2.1.0",
		Runs: []SARIFRun{
			{
				Tool: SARIFTool{
					Driver: SARIFDriver{
						Name:    "coverlint",
						Version: toolVersion,
						Rules:   rules,
					},
				},
				Results: results,
			},
		},
	}, uris.leftOut
}

func uniqueResults(results []SARIFResult) []SARIFResult {
	type place struct {
		ruleID     string
		uri        string
		start, end int
	}
	seen := make(map[place]bool, len(results))
	return slices.DeleteFunc(results, func(r SARIFResult) bool {
		loc := r.Locations[0].PhysicalLocation
		p := place{r.RuleID, loc.ArtifactLocation.URI, loc.Region.StartLine, loc.Region.EndLine}
		if seen[p] {
			return true
		}
		seen[p] = true
		return false
	})
}

type artifactURIs struct {
	repoPath func(string) (string, bool)
	seen     map[string]string
	leftOut  int
}

func (a *artifactURIs) uri(reportPath string) (string, bool) {
	uri, seen := a.seen[reportPath]
	if !seen {
		uri = a.resolve(reportPath)
		a.seen[reportPath] = uri
		if uri == "" {
			a.leftOut++
		}
	}
	return uri, uri != ""
}

func (a *artifactURIs) resolve(reportPath string) string {
	if a.repoPath == nil {
		return sanitizeSARIFPath(reportPath)
	}
	mapped, ok := a.repoPath(reportPath)
	if !ok {
		return ""
	}
	return sanitizeSARIFPath(mapped)
}

// generateLineResults produces SARIF results for uncovered lines from line-based formats.
func generateLineResults(fileDetails map[string]*FileLineDetail, uris *artifactURIs) []SARIFResult {
	// Collect all file paths and sort for deterministic order
	paths := make([]string, 0, len(fileDetails))
	for p := range fileDetails {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var results []SARIFResult
	for _, path := range paths {
		detail := fileDetails[path]
		if detail.Lines == nil {
			continue
		}

		// Collect uncovered line numbers and sort
		var uncovered []int
		for line, count := range detail.Lines {
			if count == 0 {
				uncovered = append(uncovered, line)
			}
		}
		sort.Ints(uncovered)
		if len(uncovered) == 0 {
			continue
		}

		safeURI, ok := uris.uri(path)
		if !ok {
			continue
		}
		for _, line := range uncovered {
			results = append(results, SARIFResult{
				RuleID:  "coverage/uncovered-line",
				Message: SARIFMessage{Text: fmt.Sprintf("Line %d is not covered by tests", line)},
				Locations: []SARIFLocation{
					{
						PhysicalLocation: SARIFPhysicalLocation{
							ArtifactLocation: SARIFArtifactLocation{URI: safeURI},
							Region:           &SARIFRegion{StartLine: line},
						},
					},
				},
			})
		}
	}

	return results
}

// generateBlockResults produces SARIF results for uncovered blocks from gocover format.
func generateBlockResults(blockDetails map[string]map[string]*BlockEntry, uris *artifactURIs) []SARIFResult {
	// Collect all file paths and sort for deterministic order
	paths := make([]string, 0, len(blockDetails))
	for p := range blockDetails {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	type blockResult struct {
		path      string
		startLine int
		endLine   int
		key       string
	}

	var uncovered []blockResult
	for _, path := range paths {
		blocks := blockDetails[path]
		// Collect and sort block keys for this file
		keys := make([]string, 0, len(blocks))
		for k := range blocks {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, key := range keys {
			entry := blocks[key]
			if entry.Count == 0 {
				start, end, err := parseBlockRange(key)
				if err != nil {
					continue
				}
				uncovered = append(uncovered, blockResult{
					path:      path,
					startLine: start,
					endLine:   end,
					key:       key,
				})
			}
		}
	}

	// Sort by path, then by start line
	sort.Slice(uncovered, func(i, j int) bool {
		if uncovered[i].path != uncovered[j].path {
			return uncovered[i].path < uncovered[j].path
		}
		return uncovered[i].startLine < uncovered[j].startLine
	})

	results := make([]SARIFResult, 0, len(uncovered))
	for _, u := range uncovered {
		uri, ok := uris.uri(u.path)
		if !ok {
			continue
		}
		region := &SARIFRegion{StartLine: u.startLine}
		if u.endLine != u.startLine {
			region.EndLine = u.endLine
		}
		results = append(results, SARIFResult{
			RuleID:  "coverage/uncovered-block",
			Message: SARIFMessage{Text: blockMessage(u.startLine, u.endLine)},
			Locations: []SARIFLocation{
				{
					PhysicalLocation: SARIFPhysicalLocation{
						ArtifactLocation: SARIFArtifactLocation{URI: uri},
						Region:           region,
					},
				},
			},
		})
	}

	return results
}

// blockMessage returns a human-readable message for an uncovered block.
// Uses singular "line" when startLine == endLine, plural "lines" otherwise.
func blockMessage(startLine, endLine int) string {
	if startLine == endLine {
		return fmt.Sprintf("Block at line %d is not covered by tests", startLine)
	}
	return fmt.Sprintf("Block at lines %d-%d is not covered by tests", startLine, endLine)
}

// parseBlockRange parses a gocover block key like "file.go:5.1,10.1" and returns
// startLine=5 and endLine=10.
func parseBlockRange(key string) (startLine, endLine int, err error) {
	rangeStr := key
	if lastColon := strings.LastIndex(key, ":"); lastColon >= 0 {
		rangeStr = key[lastColon+1:]
	}

	parts := strings.SplitN(rangeStr, ",", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("no comma in range %q", rangeStr)
	}

	startParts := strings.SplitN(parts[0], ".", 2)
	if len(startParts) < 1 {
		return 0, 0, fmt.Errorf("invalid start in range %q", rangeStr)
	}
	startLine, err = strconv.Atoi(startParts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parsing start line in %q: %w", rangeStr, err)
	}

	endParts := strings.SplitN(parts[1], ".", 2)
	if len(endParts) < 1 {
		return 0, 0, fmt.Errorf("invalid end in range %q", rangeStr)
	}
	endLine, err = strconv.Atoi(endParts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parsing end line in %q: %w", rangeStr, err)
	}

	return startLine, endLine, nil
}

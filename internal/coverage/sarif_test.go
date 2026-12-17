package coverage

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestGenerateSARIF_WithLineDetails(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"src/main.go": {
			Lines: map[int]int64{
				1:  1,
				2:  1,
				3:  0, // uncovered
				4:  1,
				5:  0, // uncovered
				6:  1,
				7:  1,
				8:  1,
				9:  1,
				10: 1,
			},
		},
	}

	doc, _ := GenerateSARIF(fileDetails, nil, defaultSARIFMaxResults, "dev", nil)

	if doc.Version != "2.1.0" {
		t.Errorf("version = %q, want %q", doc.Version, "2.1.0")
	}
	if doc.Schema != "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json" {
		t.Errorf("unexpected schema: %s", doc.Schema)
	}
	if len(doc.Runs) != 1 {
		t.Fatalf("expected 1 run, got %d", len(doc.Runs))
	}

	run := doc.Runs[0]
	if run.Tool.Driver.Name != "coverlint" {
		t.Errorf("driver name = %q, want %q", run.Tool.Driver.Name, "coverlint")
	}
	if len(run.Tool.Driver.Rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(run.Tool.Driver.Rules))
	}

	// Should have 2 uncovered lines (lines 3 and 5)
	if len(run.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(run.Results))
	}

	// Results should be sorted by path and line
	r0 := run.Results[0]
	if r0.RuleID != "coverage/uncovered-line" {
		t.Errorf("result[0] ruleId = %q, want %q", r0.RuleID, "coverage/uncovered-line")
	}
	loc0 := r0.Locations[0].PhysicalLocation
	if loc0.ArtifactLocation.URI != "src/main.go" {
		t.Errorf("result[0] uri = %q, want %q", loc0.ArtifactLocation.URI, "src/main.go")
	}
	if loc0.Region == nil || loc0.Region.StartLine != 3 {
		t.Errorf("result[0] startLine = %v, want 3", loc0.Region)
	}

	r1 := run.Results[1]
	loc1 := r1.Locations[0].PhysicalLocation
	if loc1.Region == nil || loc1.Region.StartLine != 5 {
		t.Errorf("result[1] startLine = %v, want 5", loc1.Region)
	}
}

func TestGenerateSARIF_WithBlockDetails(t *testing.T) {
	blockDetails := map[string]map[string]*BlockEntry{
		"pkg/handler.go": {
			"pkg/handler.go:5.1,10.1":  {Stmts: 3, Count: 0}, // uncovered
			"pkg/handler.go:15.1,20.1": {Stmts: 2, Count: 5}, // covered
			"pkg/handler.go:25.1,30.1": {Stmts: 4, Count: 0}, // uncovered
		},
	}

	doc, _ := GenerateSARIF(nil, blockDetails, defaultSARIFMaxResults, "dev", nil)

	if len(doc.Runs) != 1 {
		t.Fatalf("expected 1 run, got %d", len(doc.Runs))
	}

	run := doc.Runs[0]
	// Should have 2 uncovered blocks
	if len(run.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(run.Results))
	}

	// Results should be sorted
	r0 := run.Results[0]
	if r0.RuleID != "coverage/uncovered-block" {
		t.Errorf("result[0] ruleId = %q, want %q", r0.RuleID, "coverage/uncovered-block")
	}
	loc0 := r0.Locations[0].PhysicalLocation
	if loc0.Region == nil || loc0.Region.StartLine != 5 || loc0.Region.EndLine != 10 {
		t.Errorf("result[0] region = %v, want startLine=5, endLine=10", loc0.Region)
	}

	r1 := run.Results[1]
	loc1 := r1.Locations[0].PhysicalLocation
	if loc1.Region == nil || loc1.Region.StartLine != 25 || loc1.Region.EndLine != 30 {
		t.Errorf("result[1] region = %v, want startLine=25, endLine=30", loc1.Region)
	}
}

func TestGenerateSARIF_Empty(t *testing.T) {
	doc, _ := GenerateSARIF(nil, nil, defaultSARIFMaxResults, "dev", nil)

	if len(doc.Runs) != 1 {
		t.Fatalf("expected 1 run, got %d", len(doc.Runs))
	}
	if len(doc.Runs[0].Results) != 0 {
		t.Errorf("expected 0 results, got %d", len(doc.Runs[0].Results))
	}
}

func TestGenerateSARIFFullyCoveredWritesEmptyResults(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{"a.go": {Lines: map[int]int64{1: 1, 2: 3}}}

	doc, _ := GenerateSARIF(fileDetails, nil, defaultSARIFMaxResults, "dev", nil)
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"results": []`) {
		t.Errorf("document = %s, want it to contain an empty results array", data)
	}
}

func TestGenerateSARIF_ResultsCapped(t *testing.T) {
	// Create file details with more uncovered lines than the cap
	maxResults := 100
	lines := make(map[int]int64)
	for i := 1; i <= maxResults+50; i++ {
		lines[i] = 0 // all uncovered
	}
	fileDetails := map[string]*FileLineDetail{
		"big.go": {Lines: lines},
	}

	doc, _ := GenerateSARIF(fileDetails, nil, maxResults, "dev", nil)

	if len(doc.Runs[0].Results) != maxResults {
		t.Errorf("results = %d, want %d (capped)", len(doc.Runs[0].Results), maxResults)
	}
}

func TestGenerateSARIF_MultipleFiles(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"a.go": {Lines: map[int]int64{1: 0}},
		"b.go": {Lines: map[int]int64{1: 1, 2: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, nil, defaultSARIFMaxResults, "dev", nil)

	// Should have 2 results (one from a.go line 1, one from b.go line 2)
	if len(doc.Runs[0].Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(doc.Runs[0].Results))
	}

	// Should be sorted: a.go before b.go
	if doc.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI != "a.go" {
		t.Error("results should be sorted by path, expected a.go first")
	}
}

func TestParseBlockRange(t *testing.T) {
	tests := []struct {
		key       string
		wantStart int
		wantEnd   int
		wantErr   bool
	}{
		{"file.go:5.1,10.1", 5, 10, false},
		{"pkg/handler.go:15.3,20.8", 15, 20, false},
		{"a.go:1.1,1.1", 1, 1, false},
		{"14.40,16.2", 14, 16, false},
		{"invalid", 0, 0, true},
		{"file.go:bad", 0, 0, true},
		{"file.go:5.1", 0, 0, true},        // missing comma
		{"file.go:abc.1,10.1", 0, 0, true}, // non-numeric start
		{"file.go:5.1,abc.1", 0, 0, true},  // non-numeric end
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			start, end, err := parseBlockRange(tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseBlockRange(%q) error = %v, wantErr %v", tt.key, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if start != tt.wantStart || end != tt.wantEnd {
					t.Errorf("parseBlockRange(%q) = (%d, %d), want (%d, %d)", tt.key, start, end, tt.wantStart, tt.wantEnd)
				}
			}
		})
	}
}

func TestSanitizeSARIFPath(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"src/main.go", "src/main.go"},
		{"../../../etc/passwd", "etc/passwd"},
		{"src/../../../etc/passwd", "src/etc/passwd"},
		{"/absolute/path.go", "absolute/path.go"},
		{"", "unknown"},
		{"a/b/../c", "a/b/c"}, // .. stripped but other parts kept
		{"src\\windows\\path.go", "src/windows/path.go"}, // backslash normalized
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeSARIFPath(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeSARIFPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSanitizeSARIFPathLength(t *testing.T) {
	// Paths longer than 1024 chars should be truncated
	long := make([]byte, 2000)
	for i := range long {
		long[i] = 'a'
	}
	got := sanitizeSARIFPath(string(long))
	if len(got) != 1024 {
		t.Errorf("len = %d, want 1024", len(got))
	}
}

func TestBlockMessage(t *testing.T) {
	tests := []struct {
		start int
		end   int
		want  string
	}{
		{5, 5, "Block at line 5 is not covered by tests"},
		{5, 10, "Block at lines 5-10 is not covered by tests"},
		{1, 1, "Block at line 1 is not covered by tests"},
	}
	for _, tt := range tests {
		got := blockMessage(tt.start, tt.end)
		if got != tt.want {
			t.Errorf("blockMessage(%d, %d) = %q, want %q", tt.start, tt.end, got, tt.want)
		}
	}
}

func TestGenerateSARIF_BlockSameLine(t *testing.T) {
	// Block where startLine == endLine should NOT set EndLine
	blockDetails := map[string]map[string]*BlockEntry{
		"pkg/handler.go": {
			"pkg/handler.go:5.1,5.10": {Stmts: 1, Count: 0}, // same line
		},
	}

	doc, _ := GenerateSARIF(nil, blockDetails, defaultSARIFMaxResults, "dev", nil)

	if len(doc.Runs[0].Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(doc.Runs[0].Results))
	}

	region := doc.Runs[0].Results[0].Locations[0].PhysicalLocation.Region
	if region.StartLine != 5 {
		t.Errorf("startLine = %d, want 5", region.StartLine)
	}
	if region.EndLine != 0 {
		t.Errorf("endLine = %d, want 0 (omitted for same line)", region.EndLine)
	}
}

func TestGenerateSARIF_FileWithNilLines(t *testing.T) {
	// File detail with nil Lines map should be skipped
	fileDetails := map[string]*FileLineDetail{
		"empty.go": {Lines: nil},
		"real.go":  {Lines: map[int]int64{1: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, nil, defaultSARIFMaxResults, "dev", nil)

	// Only real.go should produce a result
	if len(doc.Runs[0].Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(doc.Runs[0].Results))
	}
	uri := doc.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI
	if uri != "real.go" {
		t.Errorf("expected real.go, got %s", uri)
	}
}

func TestGenerateSARIF_BlockMultipleFiles(t *testing.T) {
	blockDetails := map[string]map[string]*BlockEntry{
		"b.go": {
			"b.go:10.1,20.1": {Stmts: 3, Count: 0},
		},
		"a.go": {
			"a.go:5.1,15.1": {Stmts: 2, Count: 0},
		},
	}

	doc, _ := GenerateSARIF(nil, blockDetails, defaultSARIFMaxResults, "dev", nil)

	if len(doc.Runs[0].Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(doc.Runs[0].Results))
	}
	// Should be sorted: a.go before b.go
	firstURI := doc.Runs[0].Results[0].Locations[0].PhysicalLocation.ArtifactLocation.URI
	if firstURI != "a.go" {
		t.Errorf("expected a.go first (sorted), got %s", firstURI)
	}
}

func TestGenerateSARIF_ResultMessage(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"main.go": {Lines: map[int]int64{10: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, nil, defaultSARIFMaxResults, "dev", nil)

	if len(doc.Runs[0].Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(doc.Runs[0].Results))
	}

	msg := doc.Runs[0].Results[0].Message.Text
	expected := fmt.Sprintf("Line %d is not covered by tests", 10)
	if msg != expected {
		t.Errorf("message = %q, want %q", msg, expected)
	}
}

func sarifURIs(doc SARIFDocument) []string {
	uris := make([]string, 0, len(doc.Runs[0].Results))
	for _, r := range doc.Runs[0].Results {
		uris = append(uris, r.Locations[0].PhysicalLocation.ArtifactLocation.URI)
	}
	return uris
}

func sarifPlaces(doc SARIFDocument) []string {
	places := make([]string, 0, len(doc.Runs[0].Results))
	for _, r := range doc.Runs[0].Results {
		loc := r.Locations[0].PhysicalLocation
		place := fmt.Sprintf("%s %s:%d", r.RuleID, loc.ArtifactLocation.URI, loc.Region.StartLine)
		if loc.Region.EndLine != 0 {
			place += fmt.Sprintf("-%d", loc.Region.EndLine)
		}
		places = append(places, place)
	}
	return places
}

func TestGenerateSARIFKeepsOneResultForEachPlace(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"src/a.ts":   {Lines: map[int]int64{1: 0, 2: 0}},
		"./src/a.ts": {Lines: map[int]int64{2: 0, 3: 0}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"m/pkg/a.go": {"m/pkg/a.go:4.1,6.1": {Stmts: 2, Count: 0}},
		"pkg/a.go": {
			"pkg/a.go:4.1,6.1":   {Stmts: 2, Count: 0},
			"pkg/a.go:9.1,12.1":  {Stmts: 3, Count: 0},
			"pkg/a.go:14.1,14.9": {Stmts: 1, Count: 1},
		},
	}
	repoPath := func(p string) (string, bool) {
		return strings.TrimPrefix(strings.TrimPrefix(p, "./"), "m/"), true
	}

	doc, leftOut := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", repoPath)

	want := []string{
		"coverage/uncovered-block pkg/a.go:4-6",
		"coverage/uncovered-block pkg/a.go:9-12",
		"coverage/uncovered-line src/a.ts:1",
		"coverage/uncovered-line src/a.ts:2",
		"coverage/uncovered-line src/a.ts:3",
	}
	if got := sarifPlaces(doc); !slices.Equal(got, want) {
		t.Errorf("results = %q, want %q", got, want)
	}
	if leftOut != 0 {
		t.Errorf("left out = %d, want 0", leftOut)
	}
}

func TestGenerateSARIFMixedLinesAndBlocks(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"src/a.ts": {Lines: map[int]int64{3: 0, 4: 1}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"example.com/m/b.go": {
			"example.com/m/b.go:5.1,7.1": {Stmts: 2, Count: 0},
		},
	}

	doc, _ := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", nil)

	results := doc.Runs[0].Results
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	block := results[0]
	blockLoc := block.Locations[0].PhysicalLocation
	if block.RuleID != "coverage/uncovered-block" || blockLoc.ArtifactLocation.URI != "example.com/m/b.go" || blockLoc.Region == nil || blockLoc.Region.StartLine != 5 || blockLoc.Region.EndLine != 7 {
		t.Errorf("result[0] = %s at %s %v, want coverage/uncovered-block at example.com/m/b.go lines 5-7", block.RuleID, blockLoc.ArtifactLocation.URI, blockLoc.Region)
	}

	line := results[1]
	lineLoc := line.Locations[0].PhysicalLocation
	if line.RuleID != "coverage/uncovered-line" || lineLoc.ArtifactLocation.URI != "src/a.ts" || lineLoc.Region == nil || lineLoc.Region.StartLine != 3 {
		t.Errorf("result[1] = %s at %s %v, want coverage/uncovered-line at src/a.ts line 3", line.RuleID, lineLoc.ArtifactLocation.URI, lineLoc.Region)
	}
}

func TestGenerateSARIFMixedOrder(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"b/x.ts": {Lines: map[int]int64{1: 0}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"a/y.go": {"a/y.go:1.1,2.1": {Stmts: 1, Count: 0}},
		"c/z.go": {"c/z.go:1.1,2.1": {Stmts: 1, Count: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", nil)
	got := fmt.Sprint(sarifURIs(doc))
	if want := "[a/y.go b/x.ts c/z.go]"; got != want {
		t.Errorf("uris = %s, want %s", got, want)
	}

	doc, _ = GenerateSARIF(fileDetails, blockDetails, 2, "dev", nil)
	got = fmt.Sprint(sarifURIs(doc))
	if want := "[a/y.go b/x.ts]"; got != want {
		t.Errorf("capped uris = %s, want %s", got, want)
	}
}

func TestGenerateSARIFSamePathInBoth(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"pkg/a.go": {Lines: map[int]int64{4: 0}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"pkg/a.go": {"pkg/a.go:4.1,6.1": {Stmts: 2, Count: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", nil)

	results := doc.Runs[0].Results
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if got := fmt.Sprint(sarifURIs(doc)); got != "[pkg/a.go pkg/a.go]" {
		t.Errorf("uris = %s, want [pkg/a.go pkg/a.go]", got)
	}
	if results[0].RuleID != "coverage/uncovered-line" || results[1].RuleID != "coverage/uncovered-block" {
		t.Errorf("rules = %s, %s, want coverage/uncovered-line then coverage/uncovered-block", results[0].RuleID, results[1].RuleID)
	}
}

func TestGenerateSARIFOrdersKindsByStartLine(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"pkg/a.go": {Lines: map[int]int64{5: 0}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"pkg/a.go": {"pkg/a.go:2.1,3.1": {Stmts: 1, Count: 0}},
	}

	doc, _ := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", nil)
	results := doc.Runs[0].Results
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	first, second := results[0].Locations[0].PhysicalLocation.Region, results[1].Locations[0].PhysicalLocation.Region
	if results[0].RuleID != "coverage/uncovered-block" || first.StartLine != 2 || results[1].RuleID != "coverage/uncovered-line" || second.StartLine != 5 {
		t.Errorf("results = %s at %d, %s at %d, want coverage/uncovered-block at 2 then coverage/uncovered-line at 5", results[0].RuleID, first.StartLine, results[1].RuleID, second.StartLine)
	}
}

func TestGenerateSARIFToolVersion(t *testing.T) {
	doc, _ := GenerateSARIF(nil, nil, defaultSARIFMaxResults, "1.6.0", nil)

	if got := doc.Runs[0].Tool.Driver.Version; got != "1.6.0" {
		t.Errorf("driver version = %q, want %q", got, "1.6.0")
	}
}

func TestGenerateSARIFNamesRepositoryPaths(t *testing.T) {
	blockDetails := map[string]map[string]*BlockEntry{
		"github.com/acme/app/internal/x/x.go": {"github.com/acme/app/internal/x/x.go:3.10,5.2": {Stmts: 1, Count: 0}},
	}
	repoPath := func(p string) (string, bool) {
		if p == "github.com/acme/app/internal/x/x.go" {
			return "internal/x/x.go", true
		}
		return "", false
	}

	doc, leftOut := GenerateSARIF(nil, blockDetails, defaultSARIFMaxResults, "dev", repoPath)

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"uri": "internal/x/x.go"`) {
		t.Errorf("document = %s, want the uri internal/x/x.go", data)
	}
	if leftOut != 0 {
		t.Errorf("left out = %d, want 0", leftOut)
	}
}

func TestGenerateSARIFLeavesOutFilesOutsideTheRepository(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"a/gen.ts": {Lines: map[int]int64{1: 0, 2: 0, 3: 0}},
		"src/b.ts": {Lines: map[int]int64{1: 0, 2: 0, 3: 0}},
	}
	repoPath := func(p string) (string, bool) { return p, p == "src/b.ts" }

	doc, leftOut := GenerateSARIF(fileDetails, nil, 2, "dev", repoPath)

	if leftOut != 1 {
		t.Errorf("left out = %d, want 1", leftOut)
	}
	if got, want := fmt.Sprint(sarifURIs(doc)), "[src/b.ts src/b.ts]"; got != want {
		t.Errorf("uris = %s, want %s", got, want)
	}
}

func TestGenerateSARIFMapsAPathInLinesAndBlocksOnce(t *testing.T) {
	fileDetails := map[string]*FileLineDetail{
		"pkg/a.go": {Lines: map[int]int64{4: 0}},
	}
	blockDetails := map[string]map[string]*BlockEntry{
		"pkg/a.go": {"pkg/a.go:4.1,6.1": {Stmts: 2, Count: 0}},
	}

	t.Run("mapped", func(t *testing.T) {
		calls := 0
		repoPath := func(p string) (string, bool) {
			calls++
			return "mod/" + p, true
		}
		doc, leftOut := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", repoPath)
		if calls != 1 {
			t.Errorf("mapper called %d times, want 1", calls)
		}
		if got, want := fmt.Sprint(sarifURIs(doc)), "[mod/pkg/a.go mod/pkg/a.go]"; got != want {
			t.Errorf("uris = %s, want %s", got, want)
		}
		if leftOut != 0 {
			t.Errorf("left out = %d, want 0", leftOut)
		}
	})

	t.Run("unmapped", func(t *testing.T) {
		repoPath := func(string) (string, bool) { return "", false }
		doc, leftOut := GenerateSARIF(fileDetails, blockDetails, defaultSARIFMaxResults, "dev", repoPath)
		if leftOut != 1 {
			t.Errorf("left out = %d, want 1", leftOut)
		}
		if len(doc.Runs[0].Results) != 0 {
			t.Errorf("results = %d, want 0", len(doc.Runs[0].Results))
		}
	})
}

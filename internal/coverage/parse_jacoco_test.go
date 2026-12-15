package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseJacoco(t *testing.T) {
	tests := []struct {
		name         string
		fixture      string
		wantLine     *Metric
		wantBranch   *Metric
		wantFunction *Metric
		wantErr      bool
	}{
		{
			name:         "basic coverage",
			fixture:      "jacoco/basic.xml",
			wantLine:     &Metric{Hit: 170, Total: 178},
			wantBranch:   &Metric{Hit: 35, Total: 40},
			wantFunction: &Metric{Hit: 32, Total: 35},
		},
		{
			name:         "with sourcefiles and line detail",
			fixture:      "jacoco/with_sourcefiles.xml",
			wantLine:     &Metric{Hit: 4, Total: 6},
			wantBranch:   &Metric{Hit: 3, Total: 5},
			wantFunction: &Metric{Hit: 3, Total: 4},
		},
		{
			name:    "no counters errors",
			fixture: "jacoco/no_counters.xml",
			wantErr: true,
		},
		{
			name:    "no LINE counter errors",
			fixture: "jacoco/no_line_counter.xml",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", tt.fixture))
			if err != nil {
				t.Fatal(err)
			}
			result, err := parseJacoco(data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseJacoco() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			assertMetric(t, "line", result.Line, tt.wantLine)
			assertMetric(t, "branch", result.Branch, tt.wantBranch)
			assertMetric(t, "function", result.Function, tt.wantFunction)
		})
	}
}

func TestParseJacocoFileDetails(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "jacoco", "with_sourcefiles.xml"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := parseJacoco(data)
	if err != nil {
		t.Fatal(err)
	}

	// Verify FileDetails are populated from sourcefile line elements
	if len(result.FileDetails) != 2 {
		t.Fatalf("expected 2 file details, got %d", len(result.FileDetails))
	}

	fooDetail := result.FileDetails["com/example/Foo.java"]
	if fooDetail == nil {
		t.Fatal("expected detail for com/example/Foo.java")
	}

	// Line 10: ci=5 (covered), so should be > 0
	if fooDetail.Lines[10] != 5 {
		t.Errorf("line 10 count = %d, want 5", fooDetail.Lines[10])
	}
	// Line 11: ci=0 (uncovered)
	if fooDetail.Lines[11] != 0 {
		t.Errorf("line 11 count = %d, want 0", fooDetail.Lines[11])
	}

	// Line 10 has branches (cb=2, mb=0), should have branch entries
	if len(fooDetail.Branches) == 0 {
		t.Error("expected branch entries for Foo.java")
	}

	// Verify methods tracked from sourcefile-level METHOD counter
	if len(fooDetail.Functions) == 0 {
		t.Error("expected function entries for Foo.java")
	}

	// Verify Files (per-file summaries for suggestions)
	if len(result.Files) != 2 {
		t.Fatalf("expected 2 files for suggestions, got %d", len(result.Files))
	}

	// Find Foo.java in files
	var fooFile *FileCoverage
	for i := range result.Files {
		if result.Files[i].Path == "com/example/Foo.java" {
			fooFile = &result.Files[i]
			break
		}
	}
	if fooFile == nil {
		t.Fatal("expected Foo.java in files")
	}
	if fooFile.Line == nil {
		t.Fatal("expected line metric for Foo.java")
	}
	if fooFile.Branch == nil {
		t.Fatal("expected branch metric for Foo.java")
	}
	if fooFile.Function == nil {
		t.Fatal("expected function metric for Foo.java")
	}
}

func TestParseJacocoBarFileNoBranches(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "jacoco", "with_sourcefiles.xml"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := parseJacoco(data)
	if err != nil {
		t.Fatal(err)
	}

	// Bar.java has no branches in its lines — find it in Files
	var barFile *FileCoverage
	for i := range result.Files {
		if result.Files[i].Path == "com/example/Bar.java" {
			barFile = &result.Files[i]
			break
		}
	}
	if barFile == nil {
		t.Fatal("expected Bar.java in files")
	}
	if barFile.Branch != nil {
		t.Error("expected nil branch metric for Bar.java (no branches)")
	}
}

func TestParseJacocoNoCounts(t *testing.T) {
	tests := []struct {
		fixture string
		parse   parserFunc
		want    bool
	}{
		{"jacoco/with_sourcefiles.xml", parseJacoco, true},
		{"lcov/basic.info", parseLcov, false},
		{"cobertura/basic.xml", parseCobertura, false},
		{"clover/with_lines.xml", parseClover, false},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", tt.fixture))
			if err != nil {
				t.Fatal(err)
			}
			result, err := tt.parse(data)
			if err != nil {
				t.Fatalf("parse error = %v", err)
			}
			if len(result.FileDetails) == 0 {
				t.Fatal("no file details")
			}
			for path, detail := range result.FileDetails {
				if detail.NoCounts != tt.want {
					t.Errorf("%s NoCounts = %v, want %v", path, detail.NoCounts, tt.want)
				}
			}
		})
	}
}

func TestParseJacocoInvalidXML(t *testing.T) {
	_, err := parseJacoco([]byte("not xml at all"))
	if err == nil {
		t.Fatal("expected error for invalid XML")
	}
	if !strings.Contains(err.Error(), "parsing jacoco XML") {
		t.Errorf("error should mention parsing: %v", err)
	}
}

func TestParseJacocoRejectsEntities(t *testing.T) {
	data := []byte(`<?xml version="1.0"?><!DOCTYPE report [<!ENTITY a "x">]><report/>`)
	_, err := parseJacoco(data)
	if err == nil {
		t.Fatal("expected error for XML with ENTITY")
	}
	if !strings.Contains(err.Error(), "ENTITY") {
		t.Errorf("error should mention ENTITY: %v", err)
	}
}

func TestParseJacocoZeroBranch(t *testing.T) {
	// Report with zero branches should not set Branch metric
	data := []byte(`<?xml version="1.0"?>
<report name="NoBranch">
  <counter type="LINE" missed="10" covered="90"/>
  <counter type="BRANCH" missed="0" covered="0"/>
  <counter type="METHOD" missed="2" covered="8"/>
</report>`)
	result, err := parseJacoco(data)
	if err != nil {
		t.Fatal(err)
	}
	if result.Branch != nil {
		t.Error("expected nil Branch when total is 0")
	}
}

func TestParseJacocoAmplificationCap(t *testing.T) {
	// Verify that extremely large counter values don't cause OOM via expansion loops.
	// With cb=999999999, the old code would try to create ~1B map entries.
	// The cap should fall back to aggregate entries instead.
	data := []byte(`<?xml version="1.0"?>
<report name="Amplified">
  <package name="com/example">
    <sourcefile name="Huge.java">
      <line nr="1" mi="0" ci="1" mb="0" cb="999999999"/>
      <counter type="LINE" missed="0" covered="1"/>
      <counter type="BRANCH" missed="0" covered="999999999"/>
      <counter type="METHOD" missed="0" covered="999999999"/>
    </sourcefile>
    <counter type="LINE" missed="0" covered="1"/>
    <counter type="BRANCH" missed="0" covered="999999999"/>
    <counter type="METHOD" missed="0" covered="999999999"/>
  </package>
  <counter type="LINE" missed="0" covered="1"/>
  <counter type="BRANCH" missed="0" covered="999999999"/>
  <counter type="METHOD" missed="0" covered="999999999"/>
</report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("parseJacoco() should not error on large counters: %v", err)
	}

	// Verify it parsed without creating billions of entries
	detail := result.FileDetails["com/example/Huge.java"]
	if detail == nil {
		t.Fatal("expected file detail for Huge.java")
	}

	// With the cap, branches should use aggregate entries, not individual expansion
	if len(detail.Branches) > int(maxJacocoCounterExpansion) {
		t.Errorf("branch entries = %d, should be capped (not expanded to %d)", len(detail.Branches), 999999999)
	}
}

func TestParseJacocoMissedBranchExpansionCap(t *testing.T) {
	// Verify missed branches also use aggregate when exceeding cap
	data := []byte(`<?xml version="1.0"?>
<report name="MissedBranch">
  <package name="com/example">
    <sourcefile name="Missed.java">
      <line nr="1" mi="0" ci="1" mb="999999999" cb="0"/>
      <counter type="LINE" missed="0" covered="1"/>
      <counter type="BRANCH" missed="999999999" covered="0"/>
      <counter type="METHOD" missed="0" covered="1"/>
    </sourcefile>
  </package>
  <counter type="LINE" missed="0" covered="1"/>
  <counter type="BRANCH" missed="999999999" covered="0"/>
  <counter type="METHOD" missed="0" covered="1"/>
</report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/Missed.java"]
	if detail == nil {
		t.Fatal("expected file detail")
	}
	// Should use aggregate entries, not expand billions
	if len(detail.Branches) > int(maxJacocoCounterExpansion) {
		t.Errorf("branch entries = %d, should be capped", len(detail.Branches))
	}
}

func TestParseJacocoMissedMethodExpansionCap(t *testing.T) {
	// Verify missed methods also use aggregate when exceeding cap
	data := []byte(`<?xml version="1.0"?>
<report name="MissedMethod">
  <package name="com/example">
    <sourcefile name="Methods.java">
      <line nr="1" mi="0" ci="1" mb="0" cb="0"/>
      <counter type="LINE" missed="0" covered="1"/>
      <counter type="METHOD" missed="999999999" covered="0"/>
    </sourcefile>
  </package>
  <counter type="LINE" missed="0" covered="1"/>
  <counter type="METHOD" missed="999999999" covered="0"/>
</report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/Methods.java"]
	if detail == nil {
		t.Fatal("expected file detail")
	}
	if len(detail.Functions) > int(maxJacocoCounterExpansion) {
		t.Errorf("function entries = %d, should be capped", len(detail.Functions))
	}
}

func TestParseJacocoNormalMethodExpansion(t *testing.T) {
	// Small method counts should expand normally
	data := []byte(`<?xml version="1.0"?>
<report name="NormalMethod">
  <package name="com/example">
    <sourcefile name="Small.java">
      <line nr="1" mi="0" ci="1" mb="0" cb="0"/>
      <counter type="LINE" missed="0" covered="1"/>
      <counter type="METHOD" missed="2" covered="3"/>
    </sourcefile>
  </package>
  <counter type="LINE" missed="0" covered="1"/>
  <counter type="METHOD" missed="2" covered="3"/>
</report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/Small.java"]
	if detail == nil {
		t.Fatal("expected file detail")
	}
	// 3 covered + 2 missed = 5 individual entries
	if len(detail.Functions) != 5 {
		t.Errorf("function entries = %d, want 5", len(detail.Functions))
	}
}

func TestParseJacocoZeroMethod(t *testing.T) {
	// Report with zero methods should not set Function metric
	data := []byte(`<?xml version="1.0"?>
<report name="NoMethod">
  <counter type="LINE" missed="10" covered="90"/>
  <counter type="METHOD" missed="0" covered="0"/>
</report>`)
	result, err := parseJacoco(data)
	if err != nil {
		t.Fatal(err)
	}
	if result.Function != nil {
		t.Error("expected nil Function when total is 0")
	}
}

func TestParseJacocoRejectsNegativeLineCounts(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{"missed branches", `<line nr="7" mi="0" ci="1" mb="-299999" cb="300000"/>`},
		{"covered branches", `<line nr="7" mi="0" ci="1" mb="300000" cb="-299999"/>`},
		{"missed instructions", `<line nr="7" mi="-1" ci="1" mb="0" cb="0"/>`},
		{"covered instructions", `<line nr="7" mi="0" ci="-1" mb="0" cb="0"/>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := []byte(`<report><counter type="LINE" missed="0" covered="1"/><package name="com/example"><sourcefile name="A.java">` + tt.line + `</sourcefile></package></report>`)

			_, err := parseJacoco(data)
			if err == nil {
				t.Fatal("expected an error")
			}
			want := `jacoco: invalid counts on line 7 of "com/example/A.java"`
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to contain %q", err, want)
			}
		})
	}
}

func TestParseJacocoCapsBranchExpansionPerSourceFile(t *testing.T) {
	var lines strings.Builder
	for nr := 1; nr <= 50; nr++ {
		fmt.Fprintf(&lines, `<line nr="%d" mi="0" ci="1" mb="0" cb="4000"/>`, nr)
	}
	data := []byte(`<report><counter type="LINE" missed="0" covered="50"/><package name="com/example"><sourcefile name="Wide.java">` + lines.String() + `</sourcefile></package></report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/Wide.java"]
	if detail == nil {
		t.Fatal("expected file details for Wide.java")
	}
	if limit := maxJacocoCounterExpansion + 2*len(detail.Lines); len(detail.Branches) > limit {
		t.Errorf("expanded %d branch entries, want at most %d", len(detail.Branches), limit)
	}
	if _, ok := detail.Branches["1:0"]; !ok {
		t.Error("expected the first line's branches to be expanded individually")
	}
	if got := detail.Branches["50:covered"]; got != 4000 {
		t.Errorf("aggregate entry for line 50 = %d, want 4000", got)
	}
}

func TestParseJacocoMethodCounterOverflowDoesNotBypassCap(t *testing.T) {
	data := []byte(`<report><counter type="LINE" missed="0" covered="1"/><package name="com/example"><sourcefile name="A.java"><line nr="1" mi="0" ci="1" mb="0" cb="0"/><counter type="METHOD" missed="1" covered="9223372036854775807"/></sourcefile></package></report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/A.java"]
	if detail == nil {
		t.Fatal("expected file details for A.java")
	}
	if len(detail.Functions) != 2 {
		t.Errorf("got %d function entries, want the two aggregate entries", len(detail.Functions))
	}
}

func TestParseJacocoAggregatesLineWhoseBranchCountsOverflow(t *testing.T) {
	data := []byte(`<report><counter type="LINE" missed="0" covered="1"/><package name="com/example"><sourcefile name="A.java"><line nr="3" mi="0" ci="1" mb="1" cb="9223372036854775807"/></sourcefile></package></report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	detail := result.FileDetails["com/example/A.java"]
	if detail == nil {
		t.Fatal("expected file details for A.java")
	}
	if len(detail.Branches) != 2 {
		t.Fatalf("got %d branch entries, want the two aggregate entries", len(detail.Branches))
	}
	if got := detail.Branches["3:covered"]; got != 9223372036854775807 {
		t.Errorf("aggregate covered entry = %d, want 9223372036854775807", got)
	}
}

func TestParseJacocoCapsExpansionAcrossTheReport(t *testing.T) {
	var files strings.Builder
	for n := 1; n <= 60; n++ {
		fmt.Fprintf(&files, `<sourcefile name="Branches%d.java"><line nr="1" mi="0" ci="1" mb="0" cb="10000"/></sourcefile>`, n)
		fmt.Fprintf(&files, `<sourcefile name="Methods%d.java"><line nr="1" mi="0" ci="1" mb="0" cb="0"/><counter type="METHOD" missed="0" covered="10000"/></sourcefile>`, n)
	}
	data := []byte(`<report><counter type="LINE" missed="0" covered="120"/><package name="com/example">` + files.String() + `</package></report>`)

	result, err := parseJacoco(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.FileDetails) != 120 {
		t.Fatalf("got details for %d files, want 120", len(result.FileDetails))
	}

	var entries int
	for _, detail := range result.FileDetails {
		entries += len(detail.Branches) + len(detail.Functions)
	}
	if limit := maxJacocoReportExpansion + 4*len(result.FileDetails); entries > limit {
		t.Errorf("expanded %d entries across the report, want at most %d", entries, limit)
	}
	if _, ok := result.FileDetails["com/example/Branches1.java"].Branches["1:0"]; !ok {
		t.Error("expected the first file's branches to be expanded individually")
	}
	if got := result.FileDetails["com/example/Branches60.java"].Branches["1:covered"]; got != 10000 {
		t.Errorf("aggregate branch entry for the last file = %d, want 10000", got)
	}
	if got := len(result.FileDetails["com/example/Methods60.java"].Functions); got != 1 {
		t.Errorf("last file has %d function entries, want the one aggregate entry", got)
	}
}

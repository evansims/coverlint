package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseCobertura(t *testing.T) {
	tests := []struct {
		name         string
		fixture      string
		wantLine     *Metric
		wantBranch   *Metric
		wantFunction *Metric
		wantErr      bool
	}{
		{
			name:         "basic coverage with methods",
			fixture:      "cobertura/basic.xml",
			wantLine:     &Metric{Hit: 170, Total: 200},
			wantBranch:   &Metric{Hit: 35, Total: 50},
			wantFunction: &Metric{Hit: 2, Total: 3},
		},
		{
			name:       "no branches or methods",
			fixture:    "cobertura/no_branches.xml",
			wantLine:   &Metric{Hit: 90, Total: 100},
			wantBranch: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", tt.fixture))
			if err != nil {
				t.Fatal(err)
			}
			result, err := parseCobertura(data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseCobertura() error = %v, wantErr %v", err, tt.wantErr)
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

func TestParseCoberturaFileDetails(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "cobertura", "basic.xml"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := parseCobertura(data)
	if err != nil {
		t.Fatal(err)
	}

	if result.FileDetails == nil {
		t.Fatal("expected FileDetails to be populated")
	}
	if len(result.FileDetails) == 0 {
		t.Fatal("expected at least one file in FileDetails")
	}

	// Verify Files for suggestions
	if len(result.Files) == 0 {
		t.Fatal("expected at least one FileCoverage")
	}
}

func TestParseCoberturaNoLines(t *testing.T) {
	data := []byte(`<?xml version="1.0"?>
<coverage lines-valid="0" lines-covered="0" branches-valid="0" branches-covered="0">
  <packages/>
</coverage>`)
	_, err := parseCobertura(data)
	if err == nil {
		t.Fatal("expected error for no line data")
	}
	if !strings.Contains(err.Error(), "no line data") {
		t.Errorf("error should mention no line data: %v", err)
	}
}

func TestParseCoberturaInvalidXML(t *testing.T) {
	_, err := parseCobertura([]byte("not xml"))
	if err == nil {
		t.Fatal("expected error for invalid XML")
	}
	if !strings.Contains(err.Error(), "parsing cobertura XML") {
		t.Errorf("error should mention parsing: %v", err)
	}
}

func TestParseCoberturaRejectsEntities(t *testing.T) {
	data := []byte(`<?xml version="1.0"?><!DOCTYPE coverage [<!ENTITY a "x">]><coverage/>`)
	_, err := parseCobertura(data)
	if err == nil {
		t.Fatal("expected error for XML with ENTITY")
	}
}

func TestParseCoberturaMethodTracking(t *testing.T) {
	data := []byte(`<?xml version="1.0"?>
<coverage lines-valid="10" lines-covered="8" branches-valid="0" branches-covered="0">
  <packages>
    <package>
      <classes>
        <class filename="src/math.py">
          <methods>
            <method name="add">
              <lines>
                <line number="1" hits="5"/>
                <line number="2" hits="3"/>
              </lines>
            </method>
            <method name="subtract">
              <lines>
                <line number="5" hits="0"/>
                <line number="6" hits="0"/>
              </lines>
            </method>
          </methods>
          <lines>
            <line number="1" hits="5"/>
            <line number="2" hits="3"/>
            <line number="5" hits="0"/>
            <line number="6" hits="0"/>
          </lines>
        </class>
      </classes>
    </package>
  </packages>
</coverage>`)

	result, err := parseCobertura(data)
	if err != nil {
		t.Fatal(err)
	}

	// add: covered (has hits > 0), subtract: uncovered
	assertMetric(t, "function", result.Function, &Metric{Hit: 1, Total: 2})

	// Verify file details have function tracking
	detail := result.FileDetails["src/math.py"]
	if detail == nil {
		t.Fatal("expected detail for src/math.py")
	}
	if len(detail.Functions) != 2 {
		t.Errorf("expected 2 functions, got %d", len(detail.Functions))
	}
}

func TestParseCoberturaMultipleClassesSameFile(t *testing.T) {
	data := []byte(`<?xml version="1.0"?>
<coverage lines-valid="10" lines-covered="7" branches-valid="0" branches-covered="0">
  <packages>
    <package>
      <classes>
        <class filename="src/utils.py">
          <methods/>
          <lines>
            <line number="1" hits="3"/>
            <line number="2" hits="0"/>
          </lines>
        </class>
        <class filename="src/utils.py">
          <methods/>
          <lines>
            <line number="2" hits="5"/>
            <line number="3" hits="1"/>
          </lines>
        </class>
      </classes>
    </package>
  </packages>
</coverage>`)

	result, err := parseCobertura(data)
	if err != nil {
		t.Fatal(err)
	}

	detail := result.FileDetails["src/utils.py"]
	if detail == nil {
		t.Fatal("expected detail for src/utils.py")
	}

	// Line 2 should take max(0, 5) = 5
	if detail.Lines[2] != 5 {
		t.Errorf("line 2 count = %d, want 5 (max of both classes)", detail.Lines[2])
	}
}

func coberturaBranchReport(classes ...string) []byte {
	return []byte(`<?xml version="1.0"?><coverage lines-valid="1" lines-covered="1" branches-valid="2" branches-covered="1"><packages><package><classes>` + strings.Join(classes, "") + `</classes></package></packages></coverage>`)
}

func coberturaBranchLine(number int, conditionCoverage string) string {
	return fmt.Sprintf(`<line number="%d" hits="3" branch="true" condition-coverage="%s"/>`, number, conditionCoverage)
}

func coberturaBranchClass(filename string, methodLines, classLines string) string {
	return fmt.Sprintf(`<class filename="%s"><methods><method name="run"><lines>%s</lines></method></methods><lines>%s</lines></class>`, filename, methodLines, classLines)
}

func branchHits(branches map[string]int64) (hit, total int) {
	for _, count := range branches {
		total++
		if count > 0 {
			hit++
		}
	}
	return hit, total
}

func TestParseCoberturaConditionCoverage(t *testing.T) {
	line := coberturaBranchLine(5, "50% (1/2)")
	tests := []struct {
		name  string
		class string
	}{
		{name: "class line", class: coberturaBranchClass("foo.go", "", line)},
		{name: "same line under a method and the class", class: coberturaBranchClass("foo.go", line, line)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseCobertura(coberturaBranchReport(tt.class))
			if err != nil {
				t.Fatal(err)
			}
			detail := result.FileDetails["foo.go"]
			if detail == nil {
				t.Fatal("expected detail for foo.go")
			}
			if hit, total := branchHits(detail.Branches); hit != 1 || total != 2 {
				t.Errorf("branches = %d of %d, want 1 of 2: %v", hit, total, detail.Branches)
			}
			for key := range detail.Branches {
				if !strings.HasPrefix(key, "5:") {
					t.Errorf("branch key %q is not a slot of line 5", key)
				}
			}
			assertMetric(t, "branch", result.Branch, &Metric{Hit: 1, Total: 2})
		})
	}
}

func TestParseCoberturaBranchFromRootAttributes(t *testing.T) {
	result, err := parseCobertura(coberturaBranchReport(coberturaBranchClass("foo.go", "", coberturaBranchLine(5, "100% (4/4)"))))
	if err != nil {
		t.Fatal(err)
	}
	assertMetric(t, "branch", result.Branch, &Metric{Hit: 1, Total: 2})
}

func TestParseCoberturaIgnoresMalformedConditionCoverage(t *testing.T) {
	for _, value := range []string{"abc", "50%", "(3/2)", "(1/0)", "(-1/2)", "(1/-2)", "(1/)", "(/2)", "(2)", "50% (1/2", ""} {
		t.Run(value, func(t *testing.T) {
			class := coberturaBranchClass("foo.go", "", coberturaBranchLine(5, value)+coberturaBranchLine(6, "50% (1/2)"))
			result, err := parseCobertura(coberturaBranchReport(class))
			if err != nil {
				t.Fatalf("parseCobertura() error = %v, want the line ignored", err)
			}
			detail := result.FileDetails["foo.go"]
			if hit, total := branchHits(detail.Branches); hit != 1 || total != 2 {
				t.Errorf("branches = %d of %d, want line 6's 1 of 2: %v", hit, total, detail.Branches)
			}
			for key := range detail.Branches {
				if !strings.HasPrefix(key, "6:") {
					t.Errorf("branch key %q is not a slot of line 6", key)
				}
			}
		})
	}
}

func TestParseCoberturaConditionCoverageIgnoresBranchAttribute(t *testing.T) {
	class := coberturaBranchClass("foo.go", "", `<line number="5" hits="3" branch="yes" condition-coverage="50% (1/2)"/>`)
	result, err := parseCobertura(coberturaBranchReport(class))
	if err != nil {
		t.Fatalf("parseCobertura() error = %v, want branch=\"yes\" read as 1.6.0 read it", err)
	}
	if hit, total := branchHits(result.FileDetails["foo.go"].Branches); hit != 1 || total != 2 {
		t.Errorf("branches = %d of %d, want 1 of 2", hit, total)
	}
}

func TestParseCoberturaBranchBudgetPerFile(t *testing.T) {
	tests := []struct {
		name      string
		class     string
		wantSlots int
	}{
		{
			name:      "one line at the budget",
			class:     coberturaBranchClass("foo.go", "", coberturaBranchLine(5, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion))),
			wantSlots: maxJacocoCounterExpansion,
		},
		{
			name:  "one line past the budget",
			class: coberturaBranchClass("foo.go", "", coberturaBranchLine(5, "0% (1/100000000)")),
		},
		{
			name:  "two lines past the budget together",
			class: coberturaBranchClass("foo.go", "", coberturaBranchLine(5, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion/2+1))+coberturaBranchLine(6, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion/2))),
		},
		{
			name:      "a line repeated counts once",
			class:     coberturaBranchClass("foo.go", coberturaBranchLine(5, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion)), coberturaBranchLine(5, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion))),
			wantSlots: maxJacocoCounterExpansion,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			other := coberturaBranchClass("bar.go", "", coberturaBranchLine(1, "50% (1/2)"))
			result, err := parseCobertura(coberturaBranchReport(tt.class, other))
			if err != nil {
				t.Fatal(err)
			}
			var slots int
			for _, detail := range result.FileDetails {
				slots += len(detail.Branches)
			}
			want := tt.wantSlots
			if want > 0 {
				want += 2
			}
			if slots != want {
				t.Errorf("report holds %d branch slots, want %d", slots, want)
			}
			assertMetric(t, "branch", result.Branch, &Metric{Hit: 1, Total: 2})
		})
	}
}

func TestParseCoberturaBranchBudgetPerReport(t *testing.T) {
	perFile := maxJacocoReportExpansion / maxJacocoCounterExpansion
	line := coberturaBranchLine(5, fmt.Sprintf("0%% (1/%d)", maxJacocoCounterExpansion))
	classes := make([]string, perFile+1)
	for i := range classes {
		classes[i] = coberturaBranchClass(fmt.Sprintf("f%d.go", i), "", line)
	}
	result, err := parseCobertura(coberturaBranchReport(classes...))
	if err != nil {
		t.Fatal(err)
	}
	for path, detail := range result.FileDetails {
		if len(detail.Branches) != 0 {
			t.Fatalf("file %q holds %d branch slots in a report past its budget, want none", path, len(detail.Branches))
		}
	}
	assertMetric(t, "branch", result.Branch, &Metric{Hit: 1, Total: 2})
}

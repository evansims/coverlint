package coverage

import (
	"strings"
	"testing"
)

func TestParsersRejectImpossibleCounts(t *testing.T) {
	tests := []struct {
		name   string
		parse  parserFunc
		report string
		want   string
	}{
		{
			name:   "lcov summary covers more lines than it found",
			parse:  parseLcov,
			report: "SF:a.js\nLF:1\nLH:7\nend_of_record\n",
			want:   `lcov: invalid line counts for "a.js": 7 covered of 1 total`,
		},
		{
			name:   "lcov summary has negative line counts",
			parse:  parseLcov,
			report: "SF:a.js\nLF:-4\nLH:-4\nend_of_record\n",
			want:   `lcov: invalid line counts for "a.js": -4 covered of -4 total`,
		},
		{
			name:   "lcov summary covers more branches than it found",
			parse:  parseLcov,
			report: "SF:a.js\nLF:2\nLH:1\nBRF:1\nBRH:3\nend_of_record\n",
			want:   `lcov: invalid branch counts for "a.js": 3 covered of 1 total`,
		},
		{
			name:   "lcov summary covers more functions than it found",
			parse:  parseLcov,
			report: "SF:a.js\nLF:2\nLH:1\nFNF:1\nFNH:2\nend_of_record\n",
			want:   `lcov: invalid function counts for "a.js": 2 covered of 1 total`,
		},
		{
			name:   "gocover block has a negative statement count",
			parse:  parseGocover,
			report: "mode: set\nf.go:1.1,2.2 5 1\nf.go:3.1,4.2 -3 0\n",
			want:   "gocover: negative statement count -3",
		},
		{
			name:   "gocover statement total overflows",
			parse:  parseGocover,
			report: "mode: set\nf.go:1.1,2.2 9223372036854775807 1\nf.go:3.1,4.2 9223372036854775807 1\n",
			want:   "gocover: invalid line counts",
		},
		{
			name:   "cobertura covers more lines than are valid",
			parse:  parseCobertura,
			report: `<coverage lines-covered="10" lines-valid="1"></coverage>`,
			want:   "cobertura: invalid line counts: 10 covered of 1 total",
		},
		{
			name:   "cobertura has negative line counts",
			parse:  parseCobertura,
			report: `<coverage lines-covered="-1" lines-valid="-1"></coverage>`,
			want:   "cobertura: invalid line counts: -1 covered of -1 total",
		},
		{
			name:   "cobertura covers more branches than are valid",
			parse:  parseCobertura,
			report: `<coverage lines-covered="1" lines-valid="2" branches-covered="5" branches-valid="1"></coverage>`,
			want:   "cobertura: invalid branch counts: 5 covered of 1 total",
		},
		{
			name:   "cobertura covers branches when none are valid",
			parse:  parseCobertura,
			report: `<coverage lines-covered="1" lines-valid="2" branches-covered="5" branches-valid="0"></coverage>`,
			want:   "cobertura: invalid branch counts: 5 covered of 0 total",
		},
		{
			name:   "clover project covers more statements than it has",
			parse:  parseClover,
			report: `<coverage><project><metrics statements="1" coveredstatements="2"/></project></coverage>`,
			want:   "clover: invalid line counts: 2 covered of 1 total",
		},
		{
			name:   "clover project covers more conditionals than it has",
			parse:  parseClover,
			report: `<coverage><project><metrics statements="2" coveredstatements="1" conditionals="1" coveredconditionals="4"/></project></coverage>`,
			want:   "clover: invalid branch counts: 4 covered of 1 total",
		},
		{
			name:   "clover project covers more methods than it has",
			parse:  parseClover,
			report: `<coverage><project><metrics statements="2" coveredstatements="1" methods="1" coveredmethods="3"/></project></coverage>`,
			want:   "clover: invalid function counts: 3 covered of 1 total",
		},
		{
			name:   "clover project has negative conditional counts",
			parse:  parseClover,
			report: `<coverage><project><metrics statements="2" coveredstatements="1" conditionals="-2" coveredconditionals="-2"/></project></coverage>`,
			want:   "clover: invalid branch counts: -2 covered of -2 total",
		},
		{
			name:   "clover file covers more statements than it has",
			parse:  parseClover,
			report: `<coverage><project><metrics statements="2" coveredstatements="1"/><file name="a.js"><metrics statements="1" coveredstatements="5"/></file></project></coverage>`,
			want:   `clover: invalid line counts for "a.js": 5 covered of 1 total`,
		},
		{
			name:   "jacoco report counter is negative",
			parse:  parseJacoco,
			report: `<report><counter type="LINE" missed="-5" covered="10"/></report>`,
			want:   `jacoco: invalid "LINE" counter: -5 missed, 10 covered`,
		},
		{
			name:   "jacoco source file counter is negative",
			parse:  parseJacoco,
			report: `<report><counter type="LINE" missed="0" covered="1"/><package name="p"><sourcefile name="A.java"><line nr="1" ci="1"/><counter type="METHOD" missed="-299999" covered="300000"/></sourcefile></package></report>`,
			want:   `jacoco: invalid "METHOD" counter: -299999 missed, 300000 covered`,
		},
		{
			name:   "lcov summary totals overflow",
			parse:  parseLcov,
			report: "SF:a\nLF:4611686018427387904\nLH:4611686018427387904\nend_of_record\nSF:b\nLF:4611686018427387904\nLH:4611686018427387904\nend_of_record\nSF:c\nLF:4611686018427387904\nend_of_record\nSF:d\nLF:4611686018427387904\nend_of_record\nSF:e\nLF:4611686018427387904\nend_of_record\n",
			want:   "lcov: invalid line counts: -9223372036854775808 covered of 4611686018427387904 total",
		},
		{
			name:   "jacoco source file counter total overflows",
			parse:  parseJacoco,
			report: `<report><counter type="LINE" missed="0" covered="1"/><package name="p"><sourcefile name="A.java"><line nr="1" ci="1"/><counter type="LINE" missed="9223372036854775807" covered="1"/></sourcefile></package></report>`,
			want:   `jacoco: invalid line counts for "p/A.java": 1 covered of -9223372036854775808 total`,
		},
		{
			name:   "jacoco counter total overflows",
			parse:  parseJacoco,
			report: `<report><counter type="LINE" missed="9223372036854775807" covered="1"/></report>`,
			want:   "jacoco: invalid line counts: 1 covered of -9223372036854775808 total",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.parse([]byte(tt.report))
			if err == nil {
				t.Fatalf("expected an error, got line metric %+v", result.Line)
			}
			if result != nil {
				t.Errorf("expected no result alongside the error, got %+v", result)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestParsersAcceptFullCoverage(t *testing.T) {
	tests := []struct {
		name   string
		parse  parserFunc
		report string
	}{
		{"lcov summary", parseLcov, "SF:a.js\nLF:4\nLH:4\nBRF:2\nBRH:2\nFNF:1\nFNH:1\nend_of_record\n"},
		{"gocover", parseGocover, "mode: set\nf.go:1.1,2.2 3 1\n"},
		{"cobertura", parseCobertura, `<coverage lines-covered="4" lines-valid="4" branches-covered="2" branches-valid="2"></coverage>`},
		{"clover", parseClover, `<coverage><project><metrics statements="4" coveredstatements="4" conditionals="2" coveredconditionals="2" methods="1" coveredmethods="1"/></project></coverage>`},
		{"jacoco", parseJacoco, `<report><counter type="LINE" missed="0" covered="4"/><counter type="BRANCH" missed="0" covered="2"/></report>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.parse([]byte(tt.report))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Line == nil || result.Line.Pct() != 100 {
				t.Errorf("line metric = %+v, want 100%%", result.Line)
			}
		})
	}
}

package coverage

import "testing"

func floatPtr(f float64) *float64 { return &f }

func TestCheckThresholds(t *testing.T) {
	tests := []struct {
		name           string
		result         CoverageResult
		threshold      Threshold
		wantPassed     bool
		wantViolations int
		wantSkipped    int
	}{
		{
			name: "all pass",
			result: CoverageResult{
				Line: &Metric{Hit: 85, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(80)},
			wantPassed:     true,
			wantViolations: 0,
		},
		{
			name: "line fails",
			result: CoverageResult{
				Line: &Metric{Hit: 70, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(80)},
			wantPassed:     false,
			wantViolations: 1,
		},
		{
			name: "multiple failures",
			result: CoverageResult{
				Line:     &Metric{Hit: 70, Total: 100},
				Branch:   &Metric{Hit: 50, Total: 100},
				Function: &Metric{Hit: 60, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(80), Branch: floatPtr(70), Function: floatPtr(80)},
			wantPassed:     false,
			wantViolations: 3,
		},
		{
			name: "metric nil but threshold set reports skipped",
			result: CoverageResult{
				Line: &Metric{Hit: 90, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(80), Branch: floatPtr(70)},
			wantPassed:     true,
			wantViolations: 0,
			wantSkipped:    1,
		},
		{
			name: "line a rounding error below min-line passes",
			result: CoverageResult{
				Line: &Metric{Hit: 90, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(90.00000000000001)},
			wantPassed:     true,
			wantViolations: 0,
		},
		{
			name: "line 0.01 below min-line fails",
			result: CoverageResult{
				Line: &Metric{Hit: 90, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(90.01)},
			wantPassed:     false,
			wantViolations: 1,
		},
		{
			name: "exactly at threshold passes",
			result: CoverageResult{
				Line: &Metric{Hit: 80, Total: 100},
			},
			threshold:      Threshold{Line: floatPtr(80)},
			wantPassed:     true,
			wantViolations: 0,
		},
		{
			name: "multiple skipped thresholds",
			result: CoverageResult{
				Line: &Metric{Hit: 90, Total: 100},
				// Branch and Function nil — e.g. gocover format
			},
			threshold:      Threshold{Line: floatPtr(80), Branch: floatPtr(70), Function: floatPtr(80)},
			wantPassed:     true,
			wantViolations: 0,
			wantSkipped:    2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cr := CheckThresholds(&tt.result, &tt.threshold)
			if cr.Passed != tt.wantPassed {
				t.Errorf("passed = %v, want %v", cr.Passed, tt.wantPassed)
			}
			if len(cr.Violations) != tt.wantViolations {
				t.Errorf("got %d violations, want %d: %+v", len(cr.Violations), tt.wantViolations, cr.Violations)
			}
			if len(cr.Skipped) != tt.wantSkipped {
				t.Errorf("got %d skipped, want %d: %+v", len(cr.Skipped), tt.wantSkipped, cr.Skipped)
			}
		})
	}
}

func TestBelowMinimum(t *testing.T) {
	tests := []struct {
		actual  float64
		minimum float64
		want    bool
	}{
		{89.99999999999999, 90, false},
		{89.99, 90, true},
		{90, 90, false},
		{-8.881784197001252e-16, 0, false},
		{-0.01, 0, true},
	}
	for _, tt := range tests {
		if got := belowMinimum(tt.actual, tt.minimum); got != tt.want {
			t.Errorf("belowMinimum(%v, %v) = %v, want %v", tt.actual, tt.minimum, got, tt.want)
		}
	}
}

func TestCheckThresholdsWeightedScore(t *testing.T) {
	tests := []struct {
		name           string
		result         CoverageResult
		threshold      Threshold
		wantPassed     bool
		wantViolations int
	}{
		{
			name: "score a rounding error below min-coverage passes",
			result: CoverageResult{
				Line:   &Metric{Hit: 90, Total: 100},
				Branch: &Metric{Hit: 90, Total: 100},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(90),
				Weights:     Weights{Line: 0.1, Branch: 0.2},
			},
			wantPassed:     true,
			wantViolations: 0,
		},
		{
			name: "score of 89.99 fails min-coverage 90",
			result: CoverageResult{
				Line: &Metric{Hit: 8999, Total: 10000},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(90),
				Weights:     DefaultWeights(),
			},
			wantPassed:     false,
			wantViolations: 1,
		},
		{
			name: "score passes min-coverage",
			result: CoverageResult{
				Line:   &Metric{Hit: 90, Total: 100},
				Branch: &Metric{Hit: 80, Total: 100},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(80),
				Weights:     DefaultWeights(),
			},
			wantPassed:     true,
			wantViolations: 0,
		},
		{
			name: "score fails min-coverage",
			result: CoverageResult{
				Line:   &Metric{Hit: 60, Total: 100},
				Branch: &Metric{Hit: 40, Total: 100},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(80),
				Weights:     DefaultWeights(),
			},
			wantPassed:     false,
			wantViolations: 1,
		},
		{
			name: "score passes but individual metric fails",
			result: CoverageResult{
				Line:     &Metric{Hit: 95, Total: 100},
				Branch:   &Metric{Hit: 40, Total: 100}, // below branch floor
				Function: &Metric{Hit: 95, Total: 100},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(70),
				Branch:      floatPtr(60), // hard floor
				Weights:     DefaultWeights(),
			},
			wantPassed:     false,
			wantViolations: 1, // branch floor violation only
		},
		{
			name: "both score and individual fail",
			result: CoverageResult{
				Line:   &Metric{Hit: 50, Total: 100},
				Branch: &Metric{Hit: 30, Total: 100},
			},
			threshold: Threshold{
				MinCoverage: floatPtr(80),
				Line:        floatPtr(70),
				Weights:     DefaultWeights(),
			},
			wantPassed:     false,
			wantViolations: 2, // line floor + score
		},
		{
			name: "no min-coverage set only checks individual",
			result: CoverageResult{
				Line: &Metric{Hit: 90, Total: 100},
			},
			threshold: Threshold{
				Line:    floatPtr(80),
				Weights: DefaultWeights(),
			},
			wantPassed:     true,
			wantViolations: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cr := CheckThresholds(&tt.result, &tt.threshold)
			if cr.Passed != tt.wantPassed {
				t.Errorf("passed = %v, want %v", cr.Passed, tt.wantPassed)
			}
			if len(cr.Violations) != tt.wantViolations {
				t.Errorf("got %d violations, want %d: %+v", len(cr.Violations), tt.wantViolations, cr.Violations)
			}
		})
	}
}

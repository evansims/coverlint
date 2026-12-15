package coverage

import "fmt"

const gateTolerance = 1e-9

func BelowMinimum(actual, minimum float64) bool {
	return actual < minimum-gateTolerance
}

// CheckResult holds the outcome of threshold checking for a single entry.
type CheckResult struct {
	Passed     bool
	Violations []Violation
	Skipped    []SkippedThreshold
	Score      float64 // weighted coverage score
}

func CheckThresholds(result *CoverageResult, threshold *Threshold) CheckResult {
	var cr CheckResult

	// Check individual per-metric thresholds (min-line, min-branch, min-function)
	checkMetric(&cr, "coverage", "line", result.Line, threshold.Line)
	checkMetric(&cr, "coverage", "branch", result.Branch, threshold.Branch)
	checkMetric(&cr, "coverage", "function", result.Function, threshold.Function)

	// Compute weighted coverage score from available metrics
	var linePct, branchPct, fnPct *float64
	if result.Line != nil {
		p := result.Line.Pct()
		linePct = &p
	}
	if result.Branch != nil {
		p := result.Branch.Pct()
		branchPct = &p
	}
	if result.Function != nil {
		p := result.Function.Pct()
		fnPct = &p
	}
	cr.Score = CoverageScore(linePct, branchPct, fnPct, threshold.Weights)

	// Check min-coverage against the weighted score
	if threshold.MinCoverage != nil {
		if BelowMinimum(cr.Score, *threshold.MinCoverage) {
			cr.Violations = append(cr.Violations, Violation{
				Entry:    "coverage",
				Metric:   "score",
				Actual:   cr.Score,
				Required: *threshold.MinCoverage,
			})
		}
	}

	cr.Passed = len(cr.Violations) == 0
	return cr
}

func checkMetric(cr *CheckResult, entry, metric string, m *Metric, threshold *float64) {
	if threshold == nil {
		return
	}
	if m == nil {
		cr.Skipped = append(cr.Skipped, SkippedThreshold{Entry: entry, Metric: metric})
		return
	}

	pct := m.Pct()
	if BelowMinimum(pct, *threshold) {
		cr.Violations = append(cr.Violations, Violation{
			Entry:    entry,
			Metric:   metric,
			Actual:   pct,
			Required: *threshold,
		})
	}
}

func FormatViolation(v Violation) string {
	if v.Metric == "delta" {
		return fmt.Sprintf("%s: score changed by %.1f points, minimum allowed change is %.1f", v.Entry, v.Actual, v.Required)
	}
	if v.Metric == "patch" {
		return fmt.Sprintf("%s: changed lines %.1f%% < %.1f%% required (%s)", v.Entry, v.Actual, v.Required, v.Detail)
	}
	return fmt.Sprintf("%s: %s coverage %.1f%% < %.1f%% required",
		v.Entry, v.Metric, v.Actual, v.Required)
}

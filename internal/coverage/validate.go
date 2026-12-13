package coverage

import "fmt"

func validateResult(format string, result *CoverageResult) error {
	if err := validateMetrics(format, "", result.Line, result.Branch, result.Function); err != nil {
		return err
	}
	for _, file := range result.Files {
		if err := validateMetrics(format, fileScope(file.Path), file.Line, file.Branch, file.Function); err != nil {
			return err
		}
	}
	return nil
}

func validateMetrics(format, scope string, line, branch, function *Metric) error {
	metrics := []struct {
		name   string
		metric *Metric
	}{{"line", line}, {"branch", branch}, {"function", function}}
	for _, m := range metrics {
		if m.metric == nil {
			continue
		}
		if m.metric.Hit < 0 || m.metric.Total < 0 || m.metric.Hit > m.metric.Total {
			return fmt.Errorf("%s: invalid %s counts%s: %d covered of %d total", format, m.name, scope, m.metric.Hit, m.metric.Total)
		}
	}
	return nil
}

func fileScope(path string) string {
	return fmt.Sprintf(" for %q", path)
}

package main

import "testing"

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  map[string]string
		want int
	}{
		{"no arguments runs the coverage check", nil, nil, 0},
		{"an argument other than publish runs the coverage check", []string{"extra"}, nil, 0},
		{"a first argument other than publish runs the coverage check", []string{"publishing", "publish"}, nil, 0},
		{"publish runs the publish command", []string{"publish"}, nil, 2},
		{"a missed threshold exits 1", []string{"extra"}, map[string]string{"INPUT_MIN-COVERAGE": "99"}, 1},
		{"a missing report exits 2", nil, map[string]string{"INPUT_PATH": "testdata/lcov/missing.info"}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY", "COVERLINT_DIFF", "COVERLINT_RECORD_DIR", "INPUT_MIN-COVERAGE", "INPUT_MIN-PATCH", "INPUT_RECORD", "INPUT_BASELINE"} {
				t.Setenv(name, "")
			}
			t.Chdir("../..")
			t.Setenv("INPUT_ANNOTATIONS", "false")
			t.Setenv("INPUT_FORMAT", "lcov")
			t.Setenv("INPUT_PATH", "testdata/lcov/basic.info")
			for name, value := range tt.env {
				t.Setenv(name, value)
			}
			if got := run(tt.args); got != tt.want {
				t.Errorf("run(%q) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}

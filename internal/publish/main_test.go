package publish

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	stdout = io.Discard
	os.Exit(m.Run())
}

func captureStdout(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	stdout = &buf
	t.Cleanup(func() { stdout = io.Discard })
	return &buf
}

func eventEnv(t *testing.T, payload []byte) string {
	t.Helper()
	dir := t.TempDir()
	eventPath := filepath.Join(dir, "event.json")
	if err := os.WriteFile(eventPath, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	outputPath := filepath.Join(dir, "output")
	if err := os.WriteFile(outputPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_EVENT_PATH", eventPath)
	t.Setenv("GITHUB_REPOSITORY", testRepo)
	t.Setenv("GITHUB_OUTPUT", outputPath)
	return outputPath
}

func readOutputs(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		name, delimiter, ok := strings.Cut(lines[i], "<<")
		if !ok {
			t.Fatalf("output line %q is not in the multiline form", lines[i])
		}
		if _, dup := outputs[name]; dup {
			t.Fatalf("output %q written twice", name)
		}
		var value []string
		for i++; i < len(lines) && lines[i] != delimiter; i++ {
			value = append(value, lines[i])
		}
		if i == len(lines) {
			t.Fatalf("output %q has no closing delimiter", name)
		}
		outputs[name] = strings.Join(value, "\n")
	}
	return outputs
}

func TestMainEvent(t *testing.T) {
	outputPath := eventEnv(t, fixture(t, "push"))
	out := captureStdout(t)

	if code := Main([]string{"event"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	want := map[string]string{
		"proceed":           "true",
		"reason":            "",
		"kind":              "push",
		"run-id":            "49150539234",
		"run-attempt":       "1",
		"head-sha":          "ac9d2d63572308d32ebe820ac9ad96447a4743ff",
		"head-branch":       "main",
		"head-ref-path":     "heads/main",
		"head-owner":        "evansims",
		"default-branch":    "main",
		"is-default-branch": "true",
		"private":           "false",
		"at":                "2026-12-13T19:01:50Z",
		"charts-default":    "true",
	}
	got := readOutputs(t, outputPath)
	for name, value := range want {
		if got[name] != value {
			t.Errorf("output %s = %q, want %q", name, got[name], value)
		}
	}
	if len(got) != len(want) {
		t.Errorf("outputs = %v, want exactly %d", got, len(want))
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out)
	}
}

func TestMainEventEscapesBranchPath(t *testing.T) {
	outputPath := eventEnv(t, mutated(t, "push", func(_, run map[string]any) { run["head_branch"] = "feat/a b" }))

	if code := Main([]string{"event"}); code != 0 {
		t.Fatalf("Main = %d", code)
	}
	got := readOutputs(t, outputPath)
	if got["head-ref-path"] != "heads/feat/a%20b" || got["head-branch"] != "feat/a b" || got["is-default-branch"] != "false" {
		t.Errorf("outputs = %v", got)
	}
}

func TestMainEventForkBranchNamedLikeDefault(t *testing.T) {
	outputPath := eventEnv(t, mutated(t, "fork_pull_request", func(_, run map[string]any) { run["head_branch"] = "main" }))

	if code := Main([]string{"event"}); code != 0 {
		t.Fatalf("Main = %d", code)
	}
	got := readOutputs(t, outputPath)
	if got["kind"] != "pull_request" || got["head-owner"] != "someone" || got["is-default-branch"] != "false" {
		t.Errorf("outputs = %v", got)
	}
}

func TestMainEventPrivate(t *testing.T) {
	outputPath := eventEnv(t, mutated(t, "push", func(payload, _ map[string]any) {
		payload["repository"].(map[string]any)["private"] = true
	}))

	if code := Main([]string{"event"}); code != 0 {
		t.Fatalf("Main = %d", code)
	}
	got := readOutputs(t, outputPath)
	wantCharts := "false"
	if chartsRenderInPrivateRepos {
		wantCharts = "true"
	}
	if got["private"] != "true" || got["charts-default"] != wantCharts {
		t.Errorf("outputs = %v", got)
	}
}

func TestMainEventSkip(t *testing.T) {
	outputPath := eventEnv(t, fixture(t, "cancelled"))
	out := captureStdout(t)

	if code := Main([]string{"event"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	got := readOutputs(t, outputPath)
	if got["proceed"] != "false" || !strings.Contains(got["reason"], "cancelled") {
		t.Errorf("outputs = %v", got)
	}
	if _, ok := got["head-sha"]; ok || len(got) != 2 {
		t.Errorf("outputs = %v, want only proceed and reason", got)
	}
	if !strings.HasPrefix(out.String(), "::notice::") || !strings.Contains(out.String(), "cancelled") {
		t.Errorf("stdout = %q", out)
	}
}

func TestMainEventErrors(t *testing.T) {
	tests := map[string]func(t *testing.T){
		"no event path": func(t *testing.T) {
			eventEnv(t, fixture(t, "push"))
			t.Setenv("GITHUB_EVENT_PATH", "")
		},
		"no repository": func(t *testing.T) {
			eventEnv(t, fixture(t, "push"))
			t.Setenv("GITHUB_REPOSITORY", "")
		},
		"missing event file": func(t *testing.T) {
			eventEnv(t, fixture(t, "push"))
			t.Setenv("GITHUB_EVENT_PATH", filepath.Join(t.TempDir(), "absent.json"))
		},
		"not workflow_run": func(t *testing.T) {
			eventEnv(t, fixture(t, "not_workflow_run"))
		},
		"unwritable output": func(t *testing.T) {
			eventEnv(t, fixture(t, "push"))
			t.Setenv("GITHUB_OUTPUT", t.TempDir())
		},
		"unwritable output on skip": func(t *testing.T) {
			eventEnv(t, fixture(t, "cancelled"))
			t.Setenv("GITHUB_OUTPUT", t.TempDir())
		},
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			setup(t)
			out := captureStdout(t)
			if code := Main([]string{"event"}); code != 2 {
				t.Fatalf("Main = %d, want 2", code)
			}
			if !strings.HasPrefix(out.String(), "::error::") {
				t.Errorf("stdout = %q, want an ::error:: line", out)
			}
		})
	}
}

func TestMainUnknown(t *testing.T) {
	if code := Main([]string{"nope"}); code != 2 {
		t.Errorf("Main(nope) = %d, want 2", code)
	}
	for _, args := range [][]string{nil, {"comment"}, {"event", "extra"}, {"nope\n::warning::x"}} {
		out := captureStdout(t)
		if code := Main(args); code != 2 {
			t.Errorf("Main(%q) = %d, want 2", args, code)
		}
		if !strings.HasPrefix(out.String(), "::error::") || strings.Count(out.String(), "\n") != 1 || strings.Contains(out.String(), "\n::warning::") {
			t.Errorf("Main(%q) stdout = %q", args, out)
		}
	}
}

func dataEnv(t *testing.T, kind string) (dataDir, outDir, outputPath string) {
	t.Helper()
	dir := t.TempDir()
	dataDir = filepath.Join(dir, "data")
	outDir = filepath.Join(dir, "out")
	for _, d := range []string{dataDir, outDir} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	recordData, err := os.ReadFile(filepath.Join("..", "record", "testdata", "valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	recordPath := filepath.Join(dir, "coverlint-record.json")
	if err := os.WriteFile(recordPath, recordData, 0o600); err != nil {
		t.Fatal(err)
	}
	outputPath = filepath.Join(dir, "output")
	if err := os.WriteFile(outputPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_OUTPUT", outputPath)
	t.Setenv("COVERLINT_RECORD", recordPath)
	t.Setenv("COVERLINT_DATA_DIR", dataDir)
	t.Setenv("COVERLINT_OUT_DIR", outDir)
	t.Setenv("COVERLINT_KIND", kind)
	t.Setenv("COVERLINT_BRANCH", "main")
	t.Setenv("COVERLINT_DEFAULT_BRANCH", "main")
	t.Setenv("COVERLINT_SHA", "ac9d2d63572308d32ebe820ac9ad96447a4743ff")
	t.Setenv("COVERLINT_AT", "2026-12-13T19:01:50Z")
	t.Setenv("COVERLINT_PR", "")
	t.Setenv("COVERLINT_OPEN_PRS_FILE", "")
	t.Setenv("COVERLINT_CHARTS", "true")
	return dataDir, outDir, outputPath
}

func TestMainDataPush(t *testing.T) {
	dataDir, outDir, outputPath := dataEnv(t, "push")
	if err := os.MkdirAll(filepath.Join(dataDir, "branches", "main"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "branches", "main", "history.jsonl"), []byte("::error::x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"39", "41"} {
		if err := os.MkdirAll(filepath.Join(dataDir, "pulls", n), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dataDir, "pulls", n, "trend-light.svg"), []byte("<svg/>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	openPRs := filepath.Join(outDir, "open-prs")
	if err := os.WriteFile(openPRs, []byte("41\n\n  \r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("COVERLINT_OPEN_PRS_FILE", openPRs)
	out := captureStdout(t)

	if code := Main([]string{"data"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	if got := readOutputs(t, outputPath); got["changed"] != "true" || len(got) != 1 {
		t.Errorf("outputs = %v", got)
	}
	message, err := os.ReadFile(filepath.Join(outDir, "commit-message.txt"))
	if err != nil || string(message) != "Record coverage for main at ac9d2d6\n" {
		t.Errorf("commit-message.txt = %q, %v", message, err)
	}
	if out.String() != "::warning::Coverage history line 1 is malformed; it was kept as it is and left out of charts and comparisons\n" {
		t.Errorf("stdout = %q", out)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "pulls", "39")); !os.IsNotExist(err) {
		t.Errorf("pulls/39 was not pruned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "pulls", "41", "trend-light.svg")); err != nil {
		t.Errorf("pulls/41: %v", err)
	}
}

func TestMainDataPullRequest(t *testing.T) {
	_, outDir, outputPath := dataEnv(t, "pull_request")
	t.Setenv("COVERLINT_PR", "39")
	t.Setenv("COVERLINT_CHARTS", "false")

	if code := Main([]string{"data"}); code != 0 {
		t.Fatalf("Main = %d", code)
	}
	if got := readOutputs(t, outputPath); got["changed"] != "false" {
		t.Errorf("outputs = %v", got)
	}
	message, err := os.ReadFile(filepath.Join(outDir, "commit-message.txt"))
	if err != nil || string(message) != "Update coverage chart for #39\n" {
		t.Errorf("commit-message.txt = %q, %v", message, err)
	}
}

func TestMainDataSanitisesBranchWarning(t *testing.T) {
	dataEnv(t, "push")
	name := "x::warning::" + strings.Repeat("y", 200)
	t.Setenv("COVERLINT_BRANCH", name)
	t.Setenv("COVERLINT_DEFAULT_BRANCH", name)
	out := captureStdout(t)

	if code := Main([]string{"data"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	if !strings.HasPrefix(out.String(), "::warning::") || strings.Count(out.String(), "::") != 2 || strings.Count(out.String(), "\n") != 1 || !strings.Contains(out.String(), "too long to record") {
		t.Errorf("stdout = %q", out)
	}
}

func TestMainDataErrors(t *testing.T) {
	tests := map[string]func(t *testing.T){
		"extra argument":     nil,
		"no record":          func(t *testing.T) { t.Setenv("COVERLINT_RECORD", "") },
		"missing record":     func(t *testing.T) { t.Setenv("COVERLINT_RECORD", filepath.Join(t.TempDir(), "absent.json")) },
		"invalid record":     func(t *testing.T) { t.Setenv("COVERLINT_RECORD", writeTemp(t, "{}")) },
		"no data dir":        func(t *testing.T) { t.Setenv("COVERLINT_DATA_DIR", "") },
		"no out dir":         func(t *testing.T) { t.Setenv("COVERLINT_OUT_DIR", "") },
		"missing out dir":    func(t *testing.T) { t.Setenv("COVERLINT_OUT_DIR", filepath.Join(t.TempDir(), "absent")) },
		"bad kind":           func(t *testing.T) { t.Setenv("COVERLINT_KIND", "schedule") },
		"bad sha":            func(t *testing.T) { t.Setenv("COVERLINT_SHA", "ac9d2d6") },
		"no at":              func(t *testing.T) { t.Setenv("COVERLINT_AT", "") },
		"bad at":             func(t *testing.T) { t.Setenv("COVERLINT_AT", "yesterday") },
		"bad pr":             func(t *testing.T) { t.Setenv("COVERLINT_PR", "39abc") },
		"signed pr":          func(t *testing.T) { t.Setenv("COVERLINT_PR", "+39") },
		"zero pr":            func(t *testing.T) { t.Setenv("COVERLINT_PR", "0") },
		"leading zero pr":    func(t *testing.T) { t.Setenv("COVERLINT_PR", "039") },
		"huge pr":            func(t *testing.T) { t.Setenv("COVERLINT_PR", "99999999999999999999") },
		"pull request no pr": func(t *testing.T) { t.Setenv("COVERLINT_KIND", "pull_request") },
		"no charts":          func(t *testing.T) { t.Setenv("COVERLINT_CHARTS", "") },
		"bad charts":         func(t *testing.T) { t.Setenv("COVERLINT_CHARTS", "yes") },
		"missing open prs":   func(t *testing.T) { t.Setenv("COVERLINT_OPEN_PRS_FILE", filepath.Join(t.TempDir(), "absent")) },
		"bad open prs":       func(t *testing.T) { t.Setenv("COVERLINT_OPEN_PRS_FILE", writeTemp(t, "41\n41 42\n")) },
		"unwritable output":  func(t *testing.T) { t.Setenv("GITHUB_OUTPUT", t.TempDir()) },
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			dataEnv(t, "push")
			args := []string{"data"}
			if setup == nil {
				args = append(args, "extra")
			} else {
				setup(t)
			}
			out := captureStdout(t)
			if code := Main(args); code != 2 {
				t.Fatalf("Main = %d, want 2", code)
			}
			if !strings.HasPrefix(out.String(), "::error::") || strings.Count(out.String(), "\n") != 1 {
				t.Errorf("stdout = %q, want one ::error:: line", out)
			}
		})
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

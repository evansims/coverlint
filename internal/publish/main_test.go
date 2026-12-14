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
	for _, args := range [][]string{nil, {"data"}, {"comment"}, {"event", "extra"}, {"nope\n::warning::x"}} {
		out := captureStdout(t)
		if code := Main(args); code != 2 {
			t.Errorf("Main(%q) = %d, want 2", args, code)
		}
		if !strings.HasPrefix(out.String(), "::error::") || strings.Count(out.String(), "\n") != 1 || strings.Contains(out.String(), "\n::warning::") {
			t.Errorf("Main(%q) stdout = %q", args, out)
		}
	}
}

package publish

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/evansims/coverlint/internal/report"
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
	for _, name := range []string{"COVERLINT_REPORT", "COVERLINT_LINES", "COVERLINT_SOURCE_DIR", "COVERLINT_MERGED_PR_FILE", "COVERLINT_DATA_BRANCH", "COVERLINT_BRANCHES_FILE"} {
		t.Setenv(name, "")
	}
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

func commentEnv(t *testing.T, kind string) (dataDir, outDir string) {
	t.Helper()
	dataDir, outDir, _ = dataEnv(t, kind)
	if kind == "pull_request" {
		t.Setenv("COVERLINT_PR", "39")
	}
	t.Setenv("COVERLINT_DATA_SHA", shaD)
	t.Setenv("COVERLINT_RUN_ID", "49150539234")
	t.Setenv("GITHUB_REPOSITORY", testRepo)
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	baseHistory(t, dataDir, 97.7, 97.8)
	return dataDir, outDir
}

func readOut(t *testing.T, outDir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(outDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMainCommentPullRequest(t *testing.T) {
	dataDir, outDir := commentEnv(t, "pull_request")
	out := captureStdout(t)

	if code := Main([]string{"comment"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	base, err := ReadLatest(dataDir, "main")
	if err != nil {
		t.Fatal(err)
	}
	history, _, err := ReadHistory(dataDir, "main")
	if err != nil {
		t.Fatal(err)
	}
	want := RenderComment(CommentInput{
		Record:     testRecord(t, nil),
		Base:       base,
		History:    history,
		BaseBranch: "main",
		HeadSHA:    "ac9d2d63572308d32ebe820ac9ad96447a4743ff",
		PR:         39,
		Repo:       testRepo,
		ServerURL:  "https://github.com",
		RunID:      49150539234,
		DataSHA:    shaD,
		Charts:     true,
	})
	comment := readOut(t, outDir, "comment.md")
	if comment != want || !strings.Contains(comment, "<picture>") || !strings.Contains(comment, "/actions/runs/49150539234)") {
		t.Errorf("comment.md =\n%s\nwant\n%s", comment, want)
	}
	if summary := readOut(t, outDir, "summary.md"); summary != strings.TrimPrefix(want, Marker+"\n") {
		t.Errorf("summary.md =\n%s", summary)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q", out)
	}
}

func TestMainCommentWithoutBaseData(t *testing.T) {
	tests := map[string]func(t *testing.T, dataDir string){
		"unreadable latest": func(t *testing.T, dataDir string) {
			writeData(t, dataDir, "branches/main/latest.json", "{")
		},
		"branch too long to record": func(t *testing.T, _ string) {
			t.Setenv("COVERLINT_BRANCH", strings.Repeat("ü", 100))
		},
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			dataDir, outDir := commentEnv(t, "pull_request")
			setup(t, dataDir)
			if code := Main([]string{"comment"}); code != 0 {
				t.Fatalf("Main = %d", code)
			}
			if comment := readOut(t, outDir, "comment.md"); strings.Contains(comment, "Compared") || !strings.HasPrefix(comment, Marker+"\n### Coverage 96.7%\n") {
				t.Errorf("comment.md =\n%s", comment)
			}
		})
	}
}

func TestMainCommentPush(t *testing.T) {
	dataDir, outDir := commentEnv(t, "push")
	t.Setenv("COVERLINT_DATA_SHA", "")

	if code := Main([]string{"comment"}); code != 0 {
		t.Fatalf("Main = %d", code)
	}
	history, _, err := ReadHistory(dataDir, "main")
	if err != nil {
		t.Fatal(err)
	}
	want := RenderPushSummary(PushSummaryInput{Record: testRecord(t, nil), History: history, Branch: "main"})
	if summary := readOut(t, outDir, "summary.md"); summary != want {
		t.Errorf("summary.md =\n%s\nwant\n%s", summary, want)
	}
	if _, err := os.Stat(filepath.Join(outDir, "comment.md")); !os.IsNotExist(err) {
		t.Errorf("comment.md written for a push: %v", err)
	}
}

func TestMainCommentErrors(t *testing.T) {
	tests := map[string]func(t *testing.T){
		"extra argument":       nil,
		"invalid record":       func(t *testing.T) { t.Setenv("COVERLINT_RECORD", writeTemp(t, "{}")) },
		"bad sha":              func(t *testing.T) { t.Setenv("COVERLINT_SHA", "ac9d2d6") },
		"no pr":                func(t *testing.T) { t.Setenv("COVERLINT_PR", "") },
		"no out dir":           func(t *testing.T) { t.Setenv("COVERLINT_OUT_DIR", "") },
		"missing out dir":      func(t *testing.T) { t.Setenv("COVERLINT_OUT_DIR", filepath.Join(t.TempDir(), "absent")) },
		"missing data dir":     func(t *testing.T) { t.Setenv("COVERLINT_DATA_DIR", filepath.Join(t.TempDir(), "absent")) },
		"short data sha":       func(t *testing.T) { t.Setenv("COVERLINT_DATA_SHA", "ddddddd") },
		"upper data sha":       func(t *testing.T) { t.Setenv("COVERLINT_DATA_SHA", strings.Repeat("D", 40)) },
		"no run id":            func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "") },
		"zero run id":          func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "0") },
		"signed run id":        func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "+123") },
		"leading zero run id":  func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "0123") },
		"huge run id":          func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "99999999999999999999") },
		"text run id":          func(t *testing.T) { t.Setenv("COVERLINT_RUN_ID", "12a") },
		"no repository":        func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "") },
		"repository path":      func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "a/b/c") },
		"repository dot dot":   func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "a/..") },
		"repository markdown":  func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "a/b)[x](y") },
		"no server url":        func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "") },
		"http server url":      func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "http://github.com") },
		"server url user":      func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://user@github.com") },
		"server url path":      func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://github.com/") },
		"server url query":     func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://github.com?x=1") },
		"server url fragment":  func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://github.com#x") },
		"server url no host":   func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://") },
		"server url bad host":  func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://git<hub>.com") },
		"history is directory": func(t *testing.T) { t.Setenv("COVERLINT_BRANCH", "dir") },
		"latest is directory":  func(t *testing.T) { t.Setenv("COVERLINT_BRANCH", "latest") },
		"unwritable summary":   func(*testing.T) {},
	}
	wants := map[string]string{
		"extra argument":       "coverlint publish comment takes no arguments",
		"invalid record":       "record: schema 0 is not 1",
		"bad sha":              "the commit is not a 40 or 64 character hex SHA",
		"no pr":                "the pull request number is not a positive integer",
		"no out dir":           "COVERLINT_OUT_DIR is not set",
		"missing out dir":      "writing comment.md: ",
		"missing data dir":     "reading the coverage history: ",
		"short data sha":       "COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA",
		"upper data sha":       "COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA",
		"no run id":            "COVERLINT_RUN_ID is not a workflow run id",
		"zero run id":          "COVERLINT_RUN_ID is not a workflow run id",
		"signed run id":        "COVERLINT_RUN_ID is not a workflow run id",
		"leading zero run id":  "COVERLINT_RUN_ID is not a workflow run id",
		"huge run id":          "COVERLINT_RUN_ID is not a workflow run id",
		"text run id":          "COVERLINT_RUN_ID is not a workflow run id",
		"no repository":        "GITHUB_REPOSITORY is not an owner/name repository",
		"repository path":      "GITHUB_REPOSITORY is not an owner/name repository",
		"repository dot dot":   "GITHUB_REPOSITORY is not an owner/name repository",
		"repository markdown":  "GITHUB_REPOSITORY is not an owner/name repository",
		"no server url":        "GITHUB_SERVER_URL is not an https URL with only a host",
		"http server url":      "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url user":      "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url path":      "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url query":     "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url fragment":  "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url no host":   "GITHUB_SERVER_URL is not an https URL with only a host",
		"server url bad host":  "GITHUB_SERVER_URL is not an https URL with only a host",
		"history is directory": "reading the coverage history: ",
		"latest is directory":  "reading the latest record: ",
		"unwritable summary":   "writing summary.md: ",
	}
	if len(wants) != len(tests) {
		t.Fatalf("%d cases, %d wanted messages", len(tests), len(wants))
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			dataDir, outDir := commentEnv(t, "pull_request")
			if err := os.MkdirAll(filepath.Join(dataDir, "branches", "dir", "history.jsonl"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dataDir, "branches", "latest", "latest.json"), 0o755); err != nil {
				t.Fatal(err)
			}
			if name == "unwritable summary" {
				if err := os.Mkdir(filepath.Join(outDir, "summary.md"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			args := []string{"comment"}
			if setup == nil {
				args = append(args, "extra")
			} else {
				setup(t)
			}
			out := captureStdout(t)
			if code := Main(args); code != 2 {
				t.Fatalf("Main = %d, want 2", code)
			}
			if !strings.HasPrefix(out.String(), "::error::"+wants[name]) || strings.Count(out.String(), "\n") != 1 {
				t.Errorf("stdout = %q, want one ::error:: line starting %q", out, wants[name])
			}
		})
	}
}

func TestMainCommentPushErrors(t *testing.T) {
	wants := map[string]string{
		"history is directory": "reading the coverage history: ",
		"unwritable summary":   "writing summary.md: ",
		"unwritable comment":   "writing comment.md: ",
	}
	tests := map[string]func(t *testing.T, outDir string){
		"history is directory": func(t *testing.T, _ string) { t.Setenv("COVERLINT_BRANCH", "dir") },
		"unwritable summary": func(t *testing.T, outDir string) {
			if err := os.Mkdir(filepath.Join(outDir, "summary.md"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"unwritable comment": nil,
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			kind := "push"
			if setup == nil {
				kind = "pull_request"
			}
			dataDir, outDir := commentEnv(t, kind)
			if err := os.MkdirAll(filepath.Join(dataDir, "branches", "dir", "history.jsonl"), 0o755); err != nil {
				t.Fatal(err)
			}
			if setup == nil {
				if err := os.Mkdir(filepath.Join(outDir, "comment.md"), 0o755); err != nil {
					t.Fatal(err)
				}
			} else {
				setup(t, outDir)
			}
			out := captureStdout(t)
			if code := Main([]string{"comment"}); code != 2 {
				t.Fatalf("Main = %d, want 2", code)
			}
			if !strings.HasPrefix(out.String(), "::error::"+wants[name]) {
				t.Errorf("stdout = %q, want it to start %q", out, wants[name])
			}
		})
	}
}

func reportEnv(t *testing.T, kind string) (dataDir, outDir string) {
	t.Helper()
	dataDir, outDir, _ = dataEnv(t, kind)
	t.Setenv("COVERLINT_REPORT", "true")
	t.Setenv("GITHUB_REPOSITORY", testRepo)
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("COVERLINT_DATA_BRANCH", "coverlint")
	return dataDir, outDir
}

const (
	linesIgnored  = "The line data could not be read and was ignored: "
	mergedIgnored = "The merged pull request could not be read, so the report shows a direct push"
	validLines    = "{\"schema\":1,\"files\":[{\"path\":\"src/a.js\",\"kind\":\"lines\",\"counts\":false,\"lines\":[[1,2,1]]}]}"
)

func reportInputs(t *testing.T) DataInput {
	t.Helper()
	in, err := dataInputFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	reportInputsFromEnv(&in)
	return in
}

func TestReportInputsFromEnv(t *testing.T) {
	reportEnv(t, "push")
	t.Setenv("COVERLINT_LINES", writeTemp(t, validLines))
	t.Setenv("COVERLINT_SOURCE_DIR", t.TempDir())
	t.Setenv("COVERLINT_MERGED_PR_FILE", writeTemp(t, "{\"number\": 55, \"title\": \"Add\\u0007 a thing\"}"))

	in := reportInputs(t)

	if !in.Report || in.Repo != testRepo || in.ServerURL != "https://github.com" || len(in.Warnings) != 0 {
		t.Errorf("input = %+v", in)
	}
	if in.Lines == nil || len(in.Lines.Files) != 1 || in.Lines.Files[0].Path != "src/a.js" {
		t.Errorf("lines = %+v", in.Lines)
	}
	if in.Source == nil {
		t.Error("source is nil")
	}
	if in.MergedPR == nil || *in.MergedPR != *report.NewPullRequest(55, "Add\a a thing") {
		t.Errorf("merged pull request = %+v", in.MergedPR)
	}
}

func TestReportInputsLineData(t *testing.T) {
	tests := map[string]struct {
		path func(t *testing.T) string
		want string
	}{
		"not json":   {func(t *testing.T) string { return writeTemp(t, "{") }, linesIgnored + "lines: not valid JSON"},
		"bad schema": {func(t *testing.T) string { return writeTemp(t, "{\"schema\":2,\"files\":[]}") }, linesIgnored + "lines: schema 2 is not 1"},
		"missing":    {func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent.json") }, linesIgnored + "open "},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			reportEnv(t, "push")
			t.Setenv("COVERLINT_LINES", tt.path(t))
			in := reportInputs(t)
			if in.Lines != nil || len(in.Warnings) != 1 || !strings.HasPrefix(in.Warnings[0], tt.want) {
				t.Errorf("lines %+v, warnings %q", in.Lines, in.Warnings)
			}
		})
	}
}

func TestReportInputsSourceDirectory(t *testing.T) {
	for name, dir := range map[string]func(t *testing.T) string{
		"absent":  func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent") },
		"a file":  func(t *testing.T) string { return writeTemp(t, "") },
		"not set": func(*testing.T) string { return "" },
	} {
		t.Run(name, func(t *testing.T) {
			reportEnv(t, "push")
			t.Setenv("COVERLINT_SOURCE_DIR", dir(t))
			in := reportInputs(t)
			if in.Source != nil || len(in.Warnings) != 0 {
				t.Errorf("source %v, warnings %q", in.Source, in.Warnings)
			}
		})
	}
}

func TestReportInputsMergedPullRequest(t *testing.T) {
	bad := map[string]string{
		"not json":      "{",
		"empty":         "",
		"array":         "[]",
		"no title":      "{\"number\": 55}",
		"no number":     "{\"title\": \"x\"}",
		"extra key":     "{\"number\": 55, \"title\": \"x\", \"body\": \"y\"}",
		"zero":          "{\"number\": 0, \"title\": \"x\"}",
		"negative":      "{\"number\": -3, \"title\": \"x\"}",
		"fraction":      "{\"number\": 5.5, \"title\": \"x\"}",
		"string number": "{\"number\": \"55\", \"title\": \"x\"}",
		"null title":    "{\"number\": 55, \"title\": null}",
		"null number":   "{\"number\": null, \"title\": \"x\"}",
		"trailing data": "{\"number\": 55, \"title\": \"x\"} {}",
		"huge number":   "{\"number\": 99999999999999999999, \"title\": \"x\"}",
		"over 64 KiB":   "{\"number\": 55, \"title\": \"" + strings.Repeat("x", 64<<10) + "\"}",
		"invalid utf-8": "{\"number\": 55, \"title\": \"\xff\"}",
	}
	for name, content := range bad {
		t.Run(name, func(t *testing.T) {
			reportEnv(t, "push")
			t.Setenv("COVERLINT_MERGED_PR_FILE", writeTemp(t, content))
			in := reportInputs(t)
			if in.MergedPR != nil || !reflect.DeepEqual(in.Warnings, []string{mergedIgnored}) {
				t.Errorf("merged pull request %+v, warnings %q", in.MergedPR, in.Warnings)
			}
		})
	}
	t.Run("missing", func(t *testing.T) {
		reportEnv(t, "push")
		t.Setenv("COVERLINT_MERGED_PR_FILE", filepath.Join(t.TempDir(), "absent"))
		if in := reportInputs(t); in.MergedPR != nil || !reflect.DeepEqual(in.Warnings, []string{mergedIgnored}) {
			t.Errorf("merged pull request %+v, warnings %q", in.MergedPR, in.Warnings)
		}
	})
	t.Run("just under 64 KiB", func(t *testing.T) {
		reportEnv(t, "push")
		prefix := "{\"number\": 55, \"title\": \""
		t.Setenv("COVERLINT_MERGED_PR_FILE", writeTemp(t, prefix+strings.Repeat("x", 64<<10-len(prefix)-2)+"\"}"))
		if in := reportInputs(t); in.MergedPR == nil || len(in.Warnings) != 0 {
			t.Errorf("merged pull request %+v, warnings %q", in.MergedPR, in.Warnings)
		}
	})
}

func TestReportInputsReadOnlyWhenNeeded(t *testing.T) {
	garbage := func(t *testing.T) {
		t.Setenv("COVERLINT_LINES", writeTemp(t, "{"))
		t.Setenv("COVERLINT_SOURCE_DIR", t.TempDir())
		t.Setenv("COVERLINT_MERGED_PR_FILE", writeTemp(t, "{"))
	}
	t.Run("report unset", func(t *testing.T) {
		dataEnv(t, "push")
		garbage(t)
		t.Setenv("GITHUB_REPOSITORY", "a/b)[x](y")
		t.Setenv("GITHUB_SERVER_URL", "http://x")
		in := reportInputs(t)
		if in.Report || in.Lines != nil || in.Source != nil || in.MergedPR != nil || in.Repo != "" || in.ServerURL != "" || len(in.Warnings) != 0 {
			t.Errorf("input = %+v", in)
		}
	})
	t.Run("report false", func(t *testing.T) {
		dataEnv(t, "push")
		garbage(t)
		t.Setenv("COVERLINT_REPORT", "false")
		if in := reportInputs(t); in.Report || in.Lines != nil || in.Source != nil || len(in.Warnings) != 0 {
			t.Errorf("input = %+v", in)
		}
	})
	t.Run("pull request", func(t *testing.T) {
		reportEnv(t, "pull_request")
		t.Setenv("COVERLINT_PR", "39")
		garbage(t)
		if in := reportInputs(t); in.Lines != nil || in.Source != nil || in.MergedPR != nil || len(in.Warnings) != 0 {
			t.Errorf("input = %+v", in)
		}
	})
	t.Run("other branch", func(t *testing.T) {
		reportEnv(t, "push")
		garbage(t)
		t.Setenv("COVERLINT_BRANCH", "feature/x")
		in := reportInputs(t)
		if in.Source != nil || in.MergedPR != nil || len(in.Warnings) != 1 || !strings.HasPrefix(in.Warnings[0], linesIgnored) {
			t.Errorf("source %v, merged %+v, warnings %q", in.Source, in.MergedPR, in.Warnings)
		}
	})
	t.Run("comment", func(t *testing.T) {
		reportEnv(t, "push")
		garbage(t)
		in, err := dataInputFromEnv()
		if err != nil || in.Lines != nil || in.Source != nil || in.MergedPR != nil || len(in.Warnings) != 0 {
			t.Errorf("input = %+v, %v", in, err)
		}
	})
}

func TestMainCommentReadsNoReportInputs(t *testing.T) {
	_, outDir := commentEnv(t, "push")
	t.Setenv("COVERLINT_REPORT", "true")
	t.Setenv("COVERLINT_DATA_BRANCH", "coverlint")
	dir := t.TempDir()
	var fifos []string
	for _, name := range []string{"lines.json", "merged.json"} {
		path := filepath.Join(dir, name)
		if err := exec.Command("mkfifo", path).Run(); err != nil {
			t.Skipf("mkfifo: %v", err)
		}
		fifos = append(fifos, path)
	}
	t.Setenv("COVERLINT_LINES", fifos[0])
	t.Setenv("COVERLINT_MERGED_PR_FILE", fifos[1])
	t.Setenv("COVERLINT_SOURCE_DIR", writeTemp(t, "not a directory"))
	out := captureStdout(t)
	done := make(chan int, 1)

	go func() { done <- Main([]string{"comment"}) }()

	select {
	case code := <-done:
		if code != 0 || out.Len() != 0 {
			t.Errorf("Main = %d, stdout %q", code, out)
		}
	case <-time.After(10 * time.Second):
		for {
			for _, path := range fifos {
				if f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
					_ = f.Close()
				}
			}
			select {
			case <-done:
				t.Fatal("publish comment opened a report input")
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	if _, err := os.Stat(filepath.Join(outDir, "summary.md")); err != nil {
		t.Error(err)
	}
}

func TestMainDataReport(t *testing.T) {
	dataDir, _ := reportEnv(t, "push")
	t.Setenv("COVERLINT_LINES", writeTemp(t, "{"))
	t.Setenv("COVERLINT_SOURCE_DIR", filepath.Join(t.TempDir(), "absent"))
	out := captureStdout(t)

	if code := Main([]string{"data"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	want := "::warning::" + linesIgnored + "lines: not valid JSON\n::warning::The coverage report was not updated: the pushed commit could not be read\n"
	if out.String() != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "branches", "main", "history.jsonl")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "branches", "main", "lines.json")); !os.IsNotExist(err) {
		t.Errorf("lines.json: %v", err)
	}
}

func TestMainDataReportOffIgnoresReportInputs(t *testing.T) {
	dataDir, _, _ := dataEnv(t, "push")
	t.Setenv("COVERLINT_LINES", writeTemp(t, "{"))
	t.Setenv("COVERLINT_SOURCE_DIR", filepath.Join(t.TempDir(), "absent"))
	t.Setenv("COVERLINT_MERGED_PR_FILE", writeTemp(t, "{"))
	t.Setenv("GITHUB_REPOSITORY", "")
	t.Setenv("GITHUB_SERVER_URL", "")
	out := captureStdout(t)

	if code := Main([]string{"data"}); code != 0 || out.Len() != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "branches", "main", "lines.json")); !os.IsNotExist(err) {
		t.Errorf("lines.json: %v", err)
	}
}

func TestMainDataReportErrors(t *testing.T) {
	tests := map[string]struct {
		set  func(t *testing.T)
		want string
	}{
		"bad report":      {func(t *testing.T) { t.Setenv("COVERLINT_REPORT", "yes") }, "COVERLINT_REPORT is not true or false"},
		"no repository":   {func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "") }, "GITHUB_REPOSITORY is not an owner/name repository"},
		"repository path": {func(t *testing.T) { t.Setenv("GITHUB_REPOSITORY", "a/b/c") }, "GITHUB_REPOSITORY is not an owner/name repository"},
		"no server url":   {func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "") }, "GITHUB_SERVER_URL is not an https URL with only a host"},
		"server url path": {func(t *testing.T) { t.Setenv("GITHUB_SERVER_URL", "https://github.com/x") }, "GITHUB_SERVER_URL is not an https URL with only a host"},
	}
	for _, command := range []string{"data", "comment"} {
		for name, tt := range tests {
			t.Run(command+" "+name, func(t *testing.T) {
				reportEnv(t, "push")
				t.Setenv("COVERLINT_RUN_ID", "1")
				tt.set(t)
				out := captureStdout(t)
				if code := Main([]string{command}); code != 2 {
					t.Fatalf("Main = %d, want 2", code)
				}
				if out.String() != "::error::"+tt.want+"\n" {
					t.Errorf("stdout = %q, want %q", out, tt.want)
				}
			})
		}
	}
}

func TestMainCommentReportLink(t *testing.T) {
	const link = "[Coverage report](https://github.com/evansims/coverlint/blob/coverlint/README.md)"
	tests := map[string]struct {
		kind   string
		report string
		files  bool
		branch string
		want   string
		linked bool
	}{
		"push":           {"push", "true", true, "coverlint", link, true},
		"pull request":   {"pull_request", "true", true, "coverlint", link, true},
		"no file list":   {"push", "true", false, "coverlint", link, false},
		"report off":     {"push", "", true, "coverlint", link, false},
		"encoded branch": {"push", "true", true, "data/a b#c", "[Coverage report](https://github.com/evansims/coverlint/blob/data/a%20b%23c/README.md)", true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dataDir, outDir := commentEnv(t, tt.kind)
			t.Setenv("COVERLINT_REPORT", tt.report)
			t.Setenv("COVERLINT_DATA_BRANCH", tt.branch)
			t.Setenv("COVERLINT_LINES", writeTemp(t, "{"))
			if tt.files {
				writeData(t, dataDir, "files.md", "# files\n")
			}
			out := captureStdout(t)
			if code := Main([]string{"comment"}); code != 0 || out.Len() != 0 {
				t.Fatalf("Main = %d, stdout %q", code, out)
			}
			summary := readOut(t, outDir, "summary.md")
			if tt.kind == "push" {
				if got := strings.HasSuffix(summary, "\n\n"+tt.want+"\n"); got != tt.linked {
					t.Errorf("summary.md =\n%s", summary)
				}
				return
			}
			comment := readOut(t, outDir, "comment.md")
			if got := strings.Contains(comment, " · "+tt.want+" · Coverlint</sub>\n"); got != tt.linked {
				t.Errorf("comment.md =\n%s", comment)
			}
		})
	}
}

func TestMainCommentDataBranchErrors(t *testing.T) {
	for name, tt := range map[string]struct{ branch, want string }{
		"no data branch":  {"", "COVERLINT_DATA_BRANCH is not set"},
		"bad data branch": {"a//b", "COVERLINT_DATA_BRANCH is not a valid branch name"},
		"control":         {"a\x01b", "COVERLINT_DATA_BRANCH is not a valid branch name"},
	} {
		t.Run(name, func(t *testing.T) {
			commentEnv(t, "push")
			t.Setenv("COVERLINT_REPORT", "true")
			t.Setenv("COVERLINT_DATA_BRANCH", tt.branch)
			out := captureStdout(t)
			if code := Main([]string{"comment"}); code != 2 || out.String() != "::error::"+tt.want+"\n" {
				t.Errorf("Main = %d, stdout %q", code, out)
			}
		})
	}
	t.Run("report off", func(t *testing.T) {
		commentEnv(t, "push")
		t.Setenv("COVERLINT_DATA_BRANCH", "")
		if code := Main([]string{"comment"}); code != 0 {
			t.Errorf("Main = %d", code)
		}
	})
}

func TestMainDataBranches(t *testing.T) {
	warning := func(cause string) string {
		return "::warning::The branch list could not be read (" + cause + "), so coverage data of deleted branches was kept\n"
	}
	cases := map[string]struct {
		file   func(t *testing.T) string
		pruned bool
		want   string
	}{
		"listed":       {file: func(t *testing.T) string { return writeTemp(t, "main\nfeature/x\n\n") }, pruned: true, want: "::notice::Removed the coverage data of 1 deleted branch\n"},
		"missing file": {file: func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent") }, want: warning("the file is missing")},
		"bad name":     {file: func(t *testing.T) string { return writeTemp(t, "main\na//b\n") }, want: warning("line 2 is not a valid branch name")},
		"unreadable":   {file: func(t *testing.T) string { return t.TempDir() }, want: warning("the file could not be read")},
		"unset":        {file: func(t *testing.T) string { return "" }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dataDir, _, _ := dataEnv(t, "push")
			gone := filepath.Join(dataDir, "branches", "gone", "history.jsonl")
			if err := os.MkdirAll(filepath.Dir(gone), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(gone, []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("COVERLINT_BRANCHES_FILE", tc.file(t))
			out := captureStdout(t)

			if code := Main([]string{"data"}); code != 0 {
				t.Fatalf("Main = %d, stdout %q", code, out)
			}
			_, err := os.Lstat(filepath.Dir(gone))
			if tc.pruned && !os.IsNotExist(err) {
				t.Errorf("branches/gone was not removed: %v", err)
			}
			if !tc.pruned {
				if _, err := os.Lstat(gone); err != nil {
					t.Errorf("branches/gone/history.jsonl: %v", err)
				}
			}
			if out.String() != tc.want {
				t.Errorf("stdout = %q, want %q", out, tc.want)
			}
		})
	}
}

func TestMainDataNoticesFollowWarnings(t *testing.T) {
	dataDir, _, _ := dataEnv(t, "push")
	for _, name := range []string{"branches/gone/history.jsonl", "branches/gone/latest.json/x", "branches/other/history.jsonl"} {
		path := filepath.Join(dataDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("COVERLINT_BRANCHES_FILE", writeTemp(t, "main\n"))
	out := captureStdout(t)

	if code := Main([]string{"data"}); code != 0 {
		t.Fatalf("Main = %d, stdout %q", code, out)
	}
	want := "::warning::Coverage data of a deleted branch could not be removed, so it was kept\n::notice::Removed the coverage data of 1 deleted branch\n"
	if out.String() != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

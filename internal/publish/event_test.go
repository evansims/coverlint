package publish

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

const testRepo = "evansims/coverlint"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "events", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mutated(t *testing.T, name string, change func(payload, run map[string]any)) []byte {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(fixture(t, name), &payload); err != nil {
		t.Fatal(err)
	}
	run, _ := payload["workflow_run"].(map[string]any)
	change(payload, run)
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestReadEvent(t *testing.T) {
	tests := []struct {
		fixture string
		check   func(t *testing.T, ev Event)
	}{
		{"push", func(t *testing.T, ev Event) {
			want := time.Date(2026, 12, 13, 19, 1, 50, 0, time.UTC)
			if !ev.Proceed || ev.Kind != "push" || ev.HeadBranch != "main" || !ev.At.Equal(want) {
				t.Errorf("got %+v", ev)
			}
			if ev.Repo != testRepo || ev.RunID != 49150539234 || ev.RunAttempt != 1 || ev.HeadSHA != "ac9d2d63572308d32ebe820ac9ad96447a4743ff" {
				t.Errorf("identity = %+v", ev)
			}
			if ev.HeadOwner != "evansims" || ev.DefaultBranch != "main" || ev.Private || ev.At.Location() != time.UTC {
				t.Errorf("repository = %+v", ev)
			}
		}},
		{"pull_request", func(t *testing.T, ev Event) {
			if !ev.Proceed || ev.Kind != "pull_request" || ev.HeadOwner != "evansims" {
				t.Errorf("got %+v", ev)
			}
		}},
		{"fork_pull_request", func(t *testing.T, ev Event) {
			if !ev.Proceed || ev.Kind != "pull_request" || ev.HeadOwner != "someone" || ev.RunAttempt != 2 {
				t.Errorf("got %+v", ev)
			}
		}},
		{"dependabot_pull_request", func(t *testing.T, ev Event) {
			if !ev.Proceed || !strings.HasPrefix(ev.HeadBranch, "dependabot/") {
				t.Errorf("got %+v", ev)
			}
		}},
		{"tag_push", func(t *testing.T, ev Event) {
			if !ev.Proceed || ev.Kind != "push" || ev.HeadBranch != "v1.4.3" {
				t.Errorf("got %+v", ev)
			}
		}},
		{"cancelled", skipped("cancelled")},
		{"skipped", skipped("skipped")},
		{"schedule", skipped("only push and pull_request runs are published")},
		{"deleted_fork", skipped("head repository no longer exists")},
		{"fork_push", skipped("another repository")},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			ev, err := ReadEvent(bytes.NewReader(fixture(t, tt.fixture)), testRepo)
			if err != nil {
				t.Fatalf("ReadEvent: %v", err)
			}
			tt.check(t, ev)
		})
	}
}

func skipped(reason string) func(t *testing.T, ev Event) {
	return func(t *testing.T, ev Event) {
		if ev.Proceed || !strings.Contains(ev.Reason, reason) {
			t.Errorf("got %+v, want a skip containing %q", ev, reason)
		}
		if ev.HeadBranch != "" || ev.HeadOwner != "" || ev.HeadSHA != "" {
			t.Errorf("a skipped event carries head fields: %+v", ev)
		}
	}
}

func TestReadEventNotWorkflowRun(t *testing.T) {
	_, err := ReadEvent(bytes.NewReader(fixture(t, "not_workflow_run")), testRepo)
	if err == nil || !strings.Contains(err.Error(), "must run from a workflow triggered by workflow_run") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadEventAcceptsLimits(t *testing.T) {
	tests := map[string]func(payload, run map[string]any){
		"sha256 commit":   func(_, run map[string]any) { run["head_sha"] = strings.Repeat("ab", 32) },
		"255-byte branch": func(_, run map[string]any) { run["head_branch"] = strings.Repeat("b", 255) },
		"bot owner": func(_, run map[string]any) {
			run["head_repository"].(map[string]any)["owner"] = map[string]any{"login": "renovate[bot]"}
		},
		"non-ASCII branch": func(_, run map[string]any) { run["head_branch"] = "feat/caf\u00e9" },
		"managed-user owner": func(_, run map[string]any) {
			run["head_repository"].(map[string]any)["owner"] = map[string]any{"login": "octo_corp"}
		},
		"dotted branch segment": func(_, run map[string]any) { run["head_branch"] = "release/v1.2/.hidden..x" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			ev, err := ReadEvent(bytes.NewReader(mutated(t, "push", change)), testRepo)
			if err != nil || !ev.Proceed {
				t.Fatalf("ReadEvent = %+v, %v", ev, err)
			}
		})
	}
}

func TestReadEventManagedUserNamespace(t *testing.T) {
	data := mutated(t, "push", func(payload, run map[string]any) {
		payload["repository"].(map[string]any)["full_name"] = "octo_corp/coverlint"
		run["head_repository"] = map[string]any{"full_name": "octo_corp/coverlint", "owner": map[string]any{"login": "octo_corp"}}
	})
	ev, err := ReadEvent(bytes.NewReader(data), "octo_corp/coverlint")
	if err != nil || !ev.Proceed || ev.HeadOwner != "octo_corp" {
		t.Fatalf("ReadEvent = %+v, %v", ev, err)
	}
}

func TestReadEventUnsupportedTriggerReasonIsFixed(t *testing.T) {
	for _, event := range []string{"schedule", "x\n::error::injected"} {
		data := mutated(t, "push", func(_, run map[string]any) { run["event"] = event })
		ev, err := ReadEvent(bytes.NewReader(data), testRepo)
		if err != nil {
			t.Fatalf("ReadEvent(%q): %v", event, err)
		}
		if ev.Proceed || ev.Reason != "only push and pull_request runs are published, nothing to publish for this trigger" {
			t.Errorf("event %q: got %+v", event, ev)
		}
	}
}

func TestReadEventRejects(t *testing.T) {
	owner := func(login any) func(_, run map[string]any) {
		return func(_, run map[string]any) {
			run["head_repository"].(map[string]any)["owner"] = map[string]any{"login": login}
		}
	}
	tests := map[string]func(payload, run map[string]any){
		"short sha":            func(_, run map[string]any) { run["head_sha"] = "ac9d2d6" },
		"41-character sha":     func(_, run map[string]any) { run["head_sha"] = strings.Repeat("a", 41) },
		"non-hex sha":          func(_, run map[string]any) { run["head_sha"] = strings.Repeat("g", 40) },
		"upper-case sha":       func(_, run map[string]any) { run["head_sha"] = strings.Repeat("A", 40) },
		"missing sha":          func(_, run map[string]any) { delete(run, "head_sha") },
		"run id 0":             func(_, run map[string]any) { run["id"] = 0 },
		"negative run id":      func(_, run map[string]any) { run["id"] = -4 },
		"run attempt 0":        func(_, run map[string]any) { run["run_attempt"] = 0 },
		"unparseable time":     func(_, run map[string]any) { run["created_at"] = "yesterday" },
		"missing time":         func(_, run map[string]any) { delete(run, "created_at") },
		"empty branch":         func(_, run map[string]any) { run["head_branch"] = "" },
		"null branch":          func(_, run map[string]any) { run["head_branch"] = nil },
		"256-byte branch":      func(_, run map[string]any) { run["head_branch"] = strings.Repeat("b", 256) },
		"newline in branch":    func(_, run map[string]any) { run["head_branch"] = "main\n::error::x" },
		"escape in branch":     func(_, run map[string]any) { run["head_branch"] = "main\x1b[31m" },
		"delete in branch":     func(_, run map[string]any) { run["head_branch"] = "main\x7f" },
		"C1 control in branch": func(_, run map[string]any) { run["head_branch"] = "main\u0085" },
		"empty segment":        func(_, run map[string]any) { run["head_branch"] = "a//b" },
		"leading slash":        func(_, run map[string]any) { run["head_branch"] = "/a" },
		"trailing slash":       func(_, run map[string]any) { run["head_branch"] = "a/" },
		"dot branch":           func(_, run map[string]any) { run["head_branch"] = "." },
		"dot-dot branch":       func(_, run map[string]any) { run["head_branch"] = ".." },
		"dot-dot segment":      func(_, run map[string]any) { run["head_branch"] = "a/../b" },
		"dot segment":          func(_, run map[string]any) { run["head_branch"] = "a/./b" },
		"dot-dot default branch": func(payload, _ map[string]any) {
			payload["repository"].(map[string]any)["default_branch"] = "../main"
		},
		"owner with slash":     owner("evil/owner"),
		"owner with space":     owner("evil owner"),
		"empty owner":          owner(""),
		"owner with other tag": owner("someone[app]"),
		"owner with newline":   owner("someone\n"),
		"missing owner":        func(_, run map[string]any) { delete(run["head_repository"].(map[string]any), "owner") },
		"other repository": func(payload, _ map[string]any) {
			payload["repository"].(map[string]any)["full_name"] = "someone/coverlint"
		},
		"missing repository":     func(payload, _ map[string]any) { delete(payload, "repository") },
		"empty default branch":   func(payload, _ map[string]any) { payload["repository"].(map[string]any)["default_branch"] = "" },
		"control default branch": func(payload, _ map[string]any) { payload["repository"].(map[string]any)["default_branch"] = "ma\tin" },
		"null workflow_run":      func(payload, _ map[string]any) { payload["workflow_run"] = nil },
		"wrong type":             func(_, run map[string]any) { run["id"] = "49150539234" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			ev, err := ReadEvent(bytes.NewReader(mutated(t, "push", change)), testRepo)
			if err == nil {
				t.Fatalf("ReadEvent = %+v, want an error", ev)
			}
		})
	}
}

func TestReadEventRejectsInput(t *testing.T) {
	if _, err := ReadEvent(strings.NewReader("{"), testRepo); err == nil {
		t.Error("truncated JSON: want an error")
	}
	if _, err := ReadEvent(iotest.ErrReader(os.ErrClosed), testRepo); err == nil {
		t.Error("failing reader: want an error")
	}
	if _, err := ReadEvent(bytes.NewReader(fixture(t, "push")), ""); err == nil {
		t.Error("empty repo: want an error")
	}
}

func TestReadEventErrorsOmitPayloadText(t *testing.T) {
	data := mutated(t, "push", func(_, run map[string]any) { run["head_branch"] = "secret-branch\n" })
	_, err := ReadEvent(bytes.NewReader(data), testRepo)
	if err == nil || strings.Contains(err.Error(), "secret-branch") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadEventSkipChecksRepositoryFirst(t *testing.T) {
	data := mutated(t, "cancelled", func(payload, _ map[string]any) {
		payload["repository"].(map[string]any)["full_name"] = "someone/coverlint"
	})
	if _, err := ReadEvent(bytes.NewReader(data), testRepo); err == nil {
		t.Fatal("want an error for another repository's event")
	}
}

func TestHeadRefPath(t *testing.T) {
	tests := map[string]string{
		"main":                                  "heads/main",
		"feat/a b":                              "heads/feat/a%20b",
		"dependabot/github_actions/actions-abc": "heads/dependabot/github_actions/actions-abc",
		"fix/50%#?":                             "heads/fix/50%25%23%3F",
	}
	for branch, want := range tests {
		if got := headRefPath(branch); got != want {
			t.Errorf("headRefPath(%q) = %q, want %q", branch, got, want)
		}
	}
}

func TestChartsDefault(t *testing.T) {
	if !chartsDefault(false) {
		t.Error("public repository: want charts on")
	}
	if chartsDefault(true) != chartsRenderInPrivateRepos {
		t.Error("private repository: want chartsRenderInPrivateRepos")
	}
}

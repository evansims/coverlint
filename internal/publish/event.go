package publish

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const chartsRenderInPrivateRepos = true

const maxBranchBytes = 255

var (
	shaPattern   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	loginPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+(\[bot\])?$`)
)

type Event struct {
	Proceed       bool
	Reason        string
	Kind          string
	Repo          string
	RunID         int64
	RunAttempt    int
	HeadSHA       string
	HeadBranch    string
	HeadOwner     string
	DefaultBranch string
	Private       bool
	At            time.Time
}

type eventPayload struct {
	WorkflowRun *struct {
		ID             int64  `json:"id"`
		RunAttempt     int    `json:"run_attempt"`
		Event          string `json:"event"`
		Conclusion     string `json:"conclusion"`
		HeadSHA        string `json:"head_sha"`
		HeadBranch     string `json:"head_branch"`
		CreatedAt      string `json:"created_at"`
		HeadRepository *struct {
			FullName string `json:"full_name"`
			Owner    struct {
				Login string `json:"login"`
			} `json:"owner"`
		} `json:"head_repository"`
	} `json:"workflow_run"`
	Repository struct {
		FullName      string `json:"full_name"`
		DefaultBranch string `json:"default_branch"`
		Private       bool   `json:"private"`
	} `json:"repository"`
}

func ReadEvent(r io.Reader, repo string) (Event, error) {
	var payload eventPayload
	if err := json.NewDecoder(r).Decode(&payload); err != nil {
		return Event{}, errors.New("the event payload is not valid JSON or has a field of the wrong type")
	}
	run := payload.WorkflowRun
	if run == nil {
		return Event{}, errors.New("coverlint publish must run from a workflow triggered by workflow_run")
	}
	if repo == "" || payload.Repository.FullName != repo {
		return Event{}, fmt.Errorf("the event is not for the repository %q", repo)
	}

	skip := func(reason string) (Event, error) {
		return Event{Reason: reason, Repo: repo}, nil
	}
	if run.Event != "push" && run.Event != "pull_request" {
		return skip("only push and pull_request runs are published, nothing to publish for this trigger")
	}
	if run.Conclusion == "cancelled" || run.Conclusion == "skipped" {
		return skip(fmt.Sprintf("the triggering run was %s, nothing to publish", run.Conclusion))
	}
	if run.HeadRepository == nil {
		return skip("the triggering run's head repository no longer exists, nothing to publish")
	}
	if run.Event == "push" && run.HeadRepository.FullName != repo {
		return skip("the triggering push came from another repository, nothing to publish")
	}

	if run.ID <= 0 {
		return Event{}, errors.New("the event has no workflow run id")
	}
	if run.RunAttempt <= 0 {
		return Event{}, errors.New("the event has no workflow run attempt")
	}
	if !shaPattern.MatchString(run.HeadSHA) {
		return Event{}, errors.New("the event's head commit is not a 40 or 64 character hex SHA")
	}
	if !validBranch(run.HeadBranch) {
		return Event{}, errors.New("the event's head branch is empty, longer than 255 bytes, has a control character or has an empty, . or .. segment")
	}
	if !validBranch(payload.Repository.DefaultBranch) {
		return Event{}, errors.New("the event's default branch is empty, longer than 255 bytes, has a control character or has an empty, . or .. segment")
	}
	login := run.HeadRepository.Owner.Login
	if !loginPattern.MatchString(login) {
		return Event{}, errors.New("the event's head repository owner is not a valid login")
	}
	at, err := time.Parse(time.RFC3339, run.CreatedAt)
	if err != nil {
		return Event{}, errors.New("the event's workflow run creation time is not RFC 3339")
	}

	return Event{
		Proceed:       true,
		Kind:          run.Event,
		Repo:          repo,
		RunID:         run.ID,
		RunAttempt:    run.RunAttempt,
		HeadSHA:       run.HeadSHA,
		HeadBranch:    run.HeadBranch,
		HeadOwner:     login,
		DefaultBranch: payload.Repository.DefaultBranch,
		Private:       payload.Repository.Private,
		At:            at.UTC(),
	}, nil
}

func validBranch(name string) bool {
	if name == "" || len(name) > maxBranchBytes {
		return false
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return false
	}
	for segment := range strings.SplitSeq(name, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func headRefPath(branch string) string {
	segments := strings.Split(branch, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return "heads/" + strings.Join(segments, "/")
}

func chartsDefault(private bool) bool {
	return !private || chartsRenderInPrivateRepos
}

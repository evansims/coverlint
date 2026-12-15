[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `event.go`

# `internal/publish/event.go`

**100.0%** of statements covered: 45 of 45.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/event.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package publish
      2
      3  import (
      4      "encoding/json"
      5      "errors"
      6      "fmt"
      7      "io"
      8      "regexp"
      9      "strings"
     10      "time"
     11      "unicode"
     12  )
     13
     14  const chartsRenderInPrivateRepos = true
     15
     16  const maxBranchBytes = 255
     17
     18  var (
     19      shaPattern   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
     20      loginPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+(\[bot\])?$`)
     21  )
     22
     23  type Event struct {
     24      Proceed       bool
     25      Reason        string
     26      Kind          string
     27      Repo          string
     28      RunID         int64
     29      RunAttempt    int
     30      HeadSHA       string
     31      HeadBranch    string
     32      HeadOwner     string
     33      DefaultBranch string
     34      Private       bool
     35      At            time.Time
     36  }
     37
     38  type eventPayload struct {
     39      WorkflowRun *struct {
     40          ID             int64  `json:"id"`
     41          RunAttempt     int    `json:"run_attempt"`
     42          Event          string `json:"event"`
     43          Conclusion     string `json:"conclusion"`
     44          HeadSHA        string `json:"head_sha"`
     45          HeadBranch     string `json:"head_branch"`
     46          CreatedAt      string `json:"created_at"`
     47          HeadRepository *struct {
     48              FullName string `json:"full_name"`
     49              Owner    struct {
     50                  Login string `json:"login"`
     51              } `json:"owner"`
     52          } `json:"head_repository"`
     53      } `json:"workflow_run"`
     54      Repository struct {
     55          FullName      string `json:"full_name"`
     56          DefaultBranch string `json:"default_branch"`
     57          Private       bool   `json:"private"`
     58      } `json:"repository"`
     59  }
     60
     61  func ReadEvent(r io.Reader, repo string) (Event, error) {
+    62      var payload eventPayload
+    63      if err := json.NewDecoder(r).Decode(&payload); err != nil {
+    64          return Event{}, errors.New("the event payload is not valid JSON or has a field of the wrong type")
+    65      }
+    66      run := payload.WorkflowRun
+    67      if run == nil {
+    68          return Event{}, errors.New("coverlint publish must run from a workflow triggered by workflow_run")
+    69      }
+    70      if repo == "" || payload.Repository.FullName != repo {
+    71          return Event{}, fmt.Errorf("the event is not for the repository %q", repo)
+    72      }
     73
+    74      skip := func(reason string) (Event, error) {
+    75          return Event{Reason: reason, Repo: repo}, nil
+    76      }
+    77      if run.Event != "push" && run.Event != "pull_request" {
+    78          return skip("only push and pull_request runs are published, nothing to publish for this trigger")
+    79      }
+    80      if run.Conclusion == "cancelled" || run.Conclusion == "skipped" {
+    81          return skip(fmt.Sprintf("the triggering run was %s, nothing to publish", run.Conclusion))
+    82      }
+    83      if run.HeadRepository == nil {
+    84          return skip("the triggering run's head repository no longer exists, nothing to publish")
+    85      }
+    86      if run.Event == "push" && run.HeadRepository.FullName != repo {
+    87          return skip("the triggering push came from another repository, nothing to publish")
+    88      }
     89
+    90      if run.ID <= 0 {
+    91          return Event{}, errors.New("the event has no workflow run id")
+    92      }
+    93      if run.RunAttempt <= 0 {
+    94          return Event{}, errors.New("the event has no workflow run attempt")
+    95      }
+    96      if !shaPattern.MatchString(run.HeadSHA) {
+    97          return Event{}, errors.New("the event's head commit is not a 40 or 64 character hex SHA")
+    98      }
+    99      if !validBranch(run.HeadBranch) {
+   100          return Event{}, errors.New("the event's head branch is empty, longer than 255 bytes, has a control character or has an empty, . or .. segment")
+   101      }
+   102      if !validBranch(payload.Repository.DefaultBranch) {
+   103          return Event{}, errors.New("the event's default branch is empty, longer than 255 bytes, has a control character or has an empty, . or .. segment")
+   104      }
+   105      login := run.HeadRepository.Owner.Login
+   106      if !loginPattern.MatchString(login) {
+   107          return Event{}, errors.New("the event's head repository owner is not a valid login")
+   108      }
+   109      at, err := time.Parse(time.RFC3339, run.CreatedAt)
+   110      if err != nil {
+   111          return Event{}, errors.New("the event's workflow run creation time is not RFC 3339")
+   112      }
    113
+   114      return Event{
+   115          Proceed:       true,
+   116          Kind:          run.Event,
+   117          Repo:          repo,
+   118          RunID:         run.ID,
+   119          RunAttempt:    run.RunAttempt,
+   120          HeadSHA:       run.HeadSHA,
+   121          HeadBranch:    run.HeadBranch,
+   122          HeadOwner:     login,
+   123          DefaultBranch: payload.Repository.DefaultBranch,
+   124          Private:       payload.Repository.Private,
+   125          At:            at.UTC(),
+   126      }, nil
    127  }
    128
    129  func validBranch(name string) bool {
+   130      if name == "" || len(name) > maxBranchBytes {
+   131          return false
+   132      }
+   133      if strings.ContainsFunc(name, unicode.IsControl) {
+   134          return false
+   135      }
+   136      for segment := range strings.SplitSeq(name, "/") {
+   137          if segment == "" || segment == "." || segment == ".." {
+   138              return false
+   139          }
    140      }
+   141      return true
    142  }
    143
    144  func headRefPath(branch string) string {
+   145      return "heads/" + escapeSegments(branch)
+   146  }
    147
    148  func chartsDefault(private bool) bool {
+   149      return !private || chartsRenderInPrivateRepos
+   150  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `main.go`

# `internal/publish/main.go`

**99.5%** of statements covered: 221 of 222. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/9966883cfd367d7ac7e7225e395199b87b2f2e1b/internal/publish/main.go) at `9966883`

## Uncovered lines

[350-351](https://github.com/evansims/coverlint/blob/9966883cfd367d7ac7e7225e395199b87b2f2e1b/internal/publish/main.go#L350-L351)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | no change | 99.5% | [#58 feat\(publish\): branch badges and pruning of deleted branches](https://github.com/evansims/coverlint/pull/58) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package publish
      2
      3  import (
      4      "errors"
      5      "fmt"
      6      "io"
      7      "os"
      8      "path/filepath"
      9      "regexp"
     10      "strconv"
     11      "strings"
     12      "time"
     13
     14      "github.com/evansims/coverlint/internal/coverage"
     15      "github.com/evansims/coverlint/internal/lines"
     16      "github.com/evansims/coverlint/internal/record"
     17      "github.com/evansims/coverlint/internal/report"
     18      "github.com/evansims/coverlint/internal/source"
     19      "github.com/evansims/coverlint/internal/strictjson"
     20  )
     21
     22  const maxMergedPRBytes = 64 << 10
     23
     24  var mergedPRDecoder = strictjson.Decoder{Prefix: "merged pull request", MaxBytes: maxMergedPRBytes}
     25
     26  var stdout io.Writer = os.Stdout
     27
     28  var (
     29      repoPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+/[A-Za-z0-9._-]+$`)
     30      hostPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)*(?::[0-9]{1,5})?$`)
     31  )
     32
     33  func Main(args []string) int {
+    34      var err error
+    35      switch {
     36      case len(args) == 0:
+    37          err = errors.New("coverlint publish needs a command")
     38      case args[0] == "event":
+    39          err = runEvent(args[1:])
     40      case args[0] == "data":
+    41          err = runData(args[1:])
     42      case args[0] == "comment":
+    43          err = runComment(args[1:])
     44      default:
+    45          err = fmt.Errorf("unknown publish command %q", args[0])
     46      }
+    47      if err != nil {
+    48          emit("error", err.Error())
+    49          return 2
+    50      }
+    51      return 0
     52  }
     53
     54  func emit(level, message string) {
+    55      coverage.NewAnnotator(coverage.AnnotationConfig{Mode: "all"}, stdout).Emit(level, message)
+    56  }
     57
     58  func runEvent(args []string) error {
+    59      if len(args) > 0 {
+    60          return errors.New("coverlint publish event takes no arguments")
+    61      }
+    62      path := os.Getenv("GITHUB_EVENT_PATH")
+    63      if path == "" {
+    64          return errors.New("GITHUB_EVENT_PATH is not set")
+    65      }
+    66      repo := os.Getenv("GITHUB_REPOSITORY")
+    67      if repo == "" {
+    68          return errors.New("GITHUB_REPOSITORY is not set")
+    69      }
+    70      f, err := os.Open(path)
+    71      if err != nil {
+    72          return fmt.Errorf("opening the event payload: %w", err)
+    73      }
+    74      defer func() { _ = f.Close() }()
     75
+    76      ev, err := ReadEvent(f, repo)
+    77      if err != nil {
+    78          return err
+    79      }
+    80      if err := writeEventOutputs(ev); err != nil {
+    81          return err
+    82      }
+    83      if !ev.Proceed {
+    84          emit("notice", ev.Reason)
+    85      }
+    86      return nil
     87  }
     88
     89  func writeEventOutputs(ev Event) error {
+    90      outputs := [][2]string{
+    91          {"proceed", strconv.FormatBool(ev.Proceed)},
+    92          {"reason", ev.Reason},
+    93      }
+    94      if ev.Proceed {
+    95          outputs = append(outputs,
+    96              [2]string{"kind", ev.Kind},
+    97              [2]string{"run-id", strconv.FormatInt(ev.RunID, 10)},
+    98              [2]string{"run-attempt", strconv.Itoa(ev.RunAttempt)},
+    99              [2]string{"head-sha", ev.HeadSHA},
+   100              [2]string{"head-branch", ev.HeadBranch},
+   101              [2]string{"head-ref-path", headRefPath(ev.HeadBranch)},
+   102              [2]string{"head-owner", ev.HeadOwner},
+   103              [2]string{"default-branch", ev.DefaultBranch},
+   104              [2]string{"is-default-branch", strconv.FormatBool(ev.Kind == "push" && ev.HeadBranch == ev.DefaultBranch)},
+   105              [2]string{"private", strconv.FormatBool(ev.Private)},
+   106              [2]string{"at", ev.At.UTC().Format(time.RFC3339)},
+   107              [2]string{"charts-default", strconv.FormatBool(chartsDefault(ev.Private))},
+   108          )
+   109      }
+   110      for _, output := range outputs {
+   111          if err := coverage.WriteOutput(output[0], output[1]); err != nil {
+   112              return err
+   113          }
    114      }
+   115      return nil
    116  }
    117
    118  func runData(args []string) error {
+   119      if len(args) > 0 {
+   120          return errors.New("coverlint publish data takes no arguments")
+   121      }
+   122      in, err := dataInputFromEnv()
+   123      if err != nil {
+   124          return err
+   125      }
+   126      reportInputsFromEnv(&in)
+   127      outDir := os.Getenv("COVERLINT_OUT_DIR")
+   128      if outDir == "" {
+   129          return errors.New("COVERLINT_OUT_DIR is not set")
+   130      }
+   131      result, err := UpdateData(in)
+   132      if err != nil {
+   133          return err
+   134      }
+   135      for _, warning := range result.Warnings {
+   136          emit("warning", warning)
+   137      }
+   138      if err := os.WriteFile(filepath.Join(outDir, "commit-message.txt"), []byte(result.Message+"\n"), 0o600); err != nil {
+   139          return fmt.Errorf("writing the commit message: %w", err)
+   140      }
+   141      return coverage.WriteOutput("changed", strconv.FormatBool(result.Changed))
    142  }
    143
    144  func dataInputFromEnv() (DataInput, error) {
+   145      in := DataInput{
+   146          Dir:           os.Getenv("COVERLINT_DATA_DIR"),
+   147          Kind:          os.Getenv("COVERLINT_KIND"),
+   148          Branch:        os.Getenv("COVERLINT_BRANCH"),
+   149          DefaultBranch: os.Getenv("COVERLINT_DEFAULT_BRANCH"),
+   150          SHA:           os.Getenv("COVERLINT_SHA"),
+   151      }
+   152      if in.Dir == "" {
+   153          return in, errors.New("COVERLINT_DATA_DIR is not set")
+   154      }
+   155      at, err := time.Parse(time.RFC3339, os.Getenv("COVERLINT_AT"))
+   156      if err != nil {
+   157          return in, errors.New("COVERLINT_AT is not an RFC 3339 time")
+   158      }
+   159      in.At = at
+   160      if pr := os.Getenv("COVERLINT_PR"); pr != "" {
+   161          n, ok := parsePRNumber(pr)
+   162          if !ok {
+   163              return in, errors.New("COVERLINT_PR is not a pull request number")
+   164          }
+   165          in.PR = n
    166      }
+   167      switch os.Getenv("COVERLINT_CHARTS") {
    168      case "true":
+   169          in.Charts = true
+   170      case "false":
    171      default:
+   172          return in, errors.New("COVERLINT_CHARTS is not true or false")
    173      }
+   174      if path := os.Getenv("COVERLINT_OPEN_PRS_FILE"); path != "" {
+   175          if in.OpenPRs, err = readOpenPRs(path); err != nil {
+   176              return in, err
+   177          }
+   178          in.OpenPRsKnown = true
    179      }
+   180      if path := os.Getenv("COVERLINT_BRANCHES_FILE"); path != "" {
+   181          if branches, err := readBranches(path); err != nil {
+   182              in.Warnings = append(in.Warnings, "The branch list could not be read, so coverage data of deleted branches was kept")
+   183          } else {
+   184              in.Branches, in.BranchesKnown = branches, true
+   185          }
    186      }
+   187      switch os.Getenv("COVERLINT_REPORT") {
    188      case "true":
+   189          in.Report = true
+   190          in.Repo, in.ServerURL = os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_SERVER_URL")
+   191          if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   192              return in, err
+   193          }
+   194      case "false", "":
    195      default:
+   196          return in, errors.New("COVERLINT_REPORT is not true or false")
    197      }
+   198      in.Record, err = readRecord(os.Getenv("COVERLINT_RECORD"))
+   199      return in, err
    200  }
    201
    202  func reportInputsFromEnv(in *DataInput) {
+   203      if !in.Report || in.Kind != "push" {
+   204          return
+   205      }
+   206      if path := os.Getenv("COVERLINT_LINES"); path != "" {
+   207          data, err := readLines(path)
+   208          if err != nil {
+   209              in.Warnings = append(in.Warnings, "The line data could not be read and was ignored: "+err.Error())
+   210          } else {
+   211              in.Lines = data
+   212          }
    213      }
+   214      if in.Branch != in.DefaultBranch {
+   215          return
+   216      }
+   217      if dir := os.Getenv("COVERLINT_SOURCE_DIR"); dir != "" {
+   218          if repo, err := source.Open(dir, in.SHA); err == nil {
+   219              in.Source = repo
+   220          }
    221      }
+   222      if path := os.Getenv("COVERLINT_MERGED_PR_FILE"); path != "" {
+   223          if in.MergedPR = readMergedPR(path); in.MergedPR == nil {
+   224              in.Warnings = append(in.Warnings, "The merged pull request could not be read, so the report shows a direct push")
+   225          }
    226      }
    227  }
    228
    229  func readLines(path string) (*lines.Data, error) {
+   230      f, err := os.Open(path)
+   231      if err != nil {
+   232          return nil, err
+   233      }
+   234      defer func() { _ = f.Close() }()
+   235      return lines.Decode(f)
    236  }
    237
    238  func readMergedPR(path string) *report.PullRequest {
+   239      f, err := os.Open(path)
+   240      if err != nil {
+   241          return nil
+   242      }
+   243      defer func() { _ = f.Close() }()
+   244      var merged struct {
+   245          Number *int    `json:"number"`
+   246          Title  *string `json:"title"`
+   247      }
+   248      if _, err := mergedPRDecoder.Decode(f, &merged); err != nil || merged.Number == nil || merged.Title == nil {
+   249          return nil
+   250      }
+   251      return report.NewPullRequest(*merged.Number, *merged.Title)
    252  }
    253
    254  func runComment(args []string) error {
+   255      if len(args) > 0 {
+   256          return errors.New("coverlint publish comment takes no arguments")
+   257      }
+   258      data, err := dataInputFromEnv()
+   259      if err != nil {
+   260          return err
+   261      }
+   262      if err := data.validate(); err != nil {
+   263          return err
+   264      }
+   265      in, err := commentInputFromEnv(data)
+   266      if err != nil {
+   267          return err
+   268      }
+   269      outDir := os.Getenv("COVERLINT_OUT_DIR")
+   270      if outDir == "" {
+   271          return errors.New("COVERLINT_OUT_DIR is not set")
+   272      }
+   273      if in.History, err = readBranchHistory(data.Dir, data.Branch); err != nil {
+   274          return err
+   275      }
+   276      if in.ReportURL != "" && !reportPublished(data.Dir) {
+   277          in.ReportURL = ""
+   278      }
+   279      if data.Kind == "push" {
+   280          summary := RenderPushSummary(PushSummaryInput{Record: in.Record, History: in.History, Branch: in.BaseBranch, ReportURL: in.ReportURL})
+   281          return writeOut(outDir, "summary.md", summary)
+   282      }
+   283      if in.Base, err = readBranchLatest(data.Dir, data.Branch); err != nil {
+   284          return err
+   285      }
+   286      if err := writeOut(outDir, "comment.md", RenderComment(in)); err != nil {
+   287          return err
+   288      }
+   289      return writeOut(outDir, "summary.md", pullRequestSummary(in, summaryCharts))
    290  }
    291
    292  func commentInputFromEnv(data DataInput) (CommentInput, error) {
+   293      in := CommentInput{
+   294          Record:     data.Record,
+   295          BaseBranch: data.Branch,
+   296          HeadSHA:    data.SHA,
+   297          PR:         data.PR,
+   298          Repo:       os.Getenv("GITHUB_REPOSITORY"),
+   299          ServerURL:  os.Getenv("GITHUB_SERVER_URL"),
+   300          DataSHA:    os.Getenv("COVERLINT_DATA_SHA"),
+   301          Charts:     data.Charts,
+   302      }
+   303      if in.DataSHA != "" && !shaPattern.MatchString(in.DataSHA) {
+   304          return in, errors.New("COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA")
+   305      }
+   306      runID, ok := parsePositive(os.Getenv("COVERLINT_RUN_ID"), 64)
+   307      if !ok {
+   308          return in, errors.New("COVERLINT_RUN_ID is not a workflow run id")
+   309      }
+   310      in.RunID = runID
+   311      if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   312          return in, err
+   313      }
+   314      if data.Report {
+   315          branch := os.Getenv("COVERLINT_DATA_BRANCH")
+   316          switch {
    317          case branch == "":
+   318              return in, errors.New("COVERLINT_DATA_BRANCH is not set")
    319          case !validBranch(branch):
+   320              return in, errors.New("COVERLINT_DATA_BRANCH is not a valid branch name")
    321          }
+   322          in.ReportURL = reportURL(in.ServerURL, in.Repo, branch)
    323      }
+   324      return in, nil
    325  }
    326
    327  func checkSite(repo, serverURL string) error {
+   328      if !validRepo(repo) {
+   329          return errors.New("GITHUB_REPOSITORY is not an owner/name repository")
+   330      }
+   331      if !validServerURL(serverURL) {
+   332          return errors.New("GITHUB_SERVER_URL is not an https URL with only a host")
+   333      }
+   334      return nil
    335  }
    336
    337  func validRepo(repo string) bool {
+   338      _, name, _ := strings.Cut(repo, "/")
+   339      return repoPattern.MatchString(repo) && name != "." && name != ".."
+   340  }
    341
    342  func validServerURL(serverURL string) bool {
+   343      host, ok := strings.CutPrefix(serverURL, "https://")
+   344      return ok && hostPattern.MatchString(host)
+   345  }
    346
    347  func reportPublished(dir string) bool {
+   348      root, err := os.OpenRoot(dir)
+   349      if err != nil {
-   350          return false
-   351      }
+   352      defer func() { _ = root.Close() }()
+   353      info, err := root.Lstat(report.FilesPage)
+   354      return err == nil && info.Mode().IsRegular()
    355  }
    356
    357  func readBranchHistory(dir, branch string) ([]HistoryLine, error) {
+   358      lines, _, err := ReadHistory(dir, branch)
+   359      if errors.Is(err, errBranchTooLong) {
+   360          return nil, nil
+   361      }
+   362      if err != nil {
+   363          return nil, fmt.Errorf("reading the coverage history: %w", err)
+   364      }
+   365      return lines, nil
    366  }
    367
    368  func readBranchLatest(dir, branch string) (*Latest, error) {
+   369      latest, err := ReadLatest(dir, branch)
+   370      if errors.Is(err, errBranchTooLong) || errors.Is(err, errInvalidLatest) {
+   371          return nil, nil
+   372      }
+   373      if err != nil {
+   374          return nil, fmt.Errorf("reading the latest record: %w", err)
+   375      }
+   376      return latest, nil
    377  }
    378
    379  func writeOut(dir, name, content string) error {
+   380      if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
+   381          return fmt.Errorf("writing %s: %w", name, err)
+   382      }
+   383      return nil
    384  }
    385
    386  func readOpenPRs(path string) ([]int, error) {
+   387      data, err := os.ReadFile(path)
+   388      if err != nil {
+   389          return nil, fmt.Errorf("reading the open pull requests: %w", err)
+   390      }
+   391      var open []int
+   392      for i, line := range strings.Split(string(data), "\n") {
+   393          line = strings.TrimSpace(line)
+   394          if line == "" {
+   395              continue
    396          }
+   397          n, ok := parsePRNumber(line)
+   398          if !ok {
+   399              return nil, fmt.Errorf("line %d of COVERLINT_OPEN_PRS_FILE is not a pull request number", i+1)
+   400          }
+   401          open = append(open, n)
    402      }
+   403      return open, nil
    404  }
    405
    406  func readBranches(path string) ([]string, error) {
+   407      data, err := os.ReadFile(path)
+   408      if err != nil {
+   409          return nil, fmt.Errorf("reading the branch list: %w", err)
+   410      }
+   411      var branches []string
+   412      for i, line := range strings.Split(string(data), "\n") {
+   413          if line == "" {
+   414              continue
    415          }
+   416          if !validBranch(line) {
+   417              return nil, fmt.Errorf("line %d of COVERLINT_BRANCHES_FILE is not a valid branch name", i+1)
+   418          }
+   419          branches = append(branches, line)
    420      }
+   421      return branches, nil
    422  }
    423
    424  func readRecord(path string) (*record.Record, error) {
+   425      if path == "" {
+   426          return nil, errors.New("COVERLINT_RECORD is not set")
+   427      }
+   428      f, err := os.Open(path)
+   429      if err != nil {
+   430          return nil, fmt.Errorf("opening the record: %w", err)
+   431      }
+   432      defer func() { _ = f.Close() }()
+   433      return record.Decode(f)
    434  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

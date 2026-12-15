[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `main.go`

# `internal/publish/main.go`

**99.6%** of statements covered: 230 of 231. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/publish/main.go) at `b4062a0`

## Uncovered lines

[354-355](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/publish/main.go#L354-L355)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | ▲ 0.1 | 99.6% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |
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
      7      "io/fs"
      8      "os"
      9      "path/filepath"
     10      "regexp"
     11      "strconv"
     12      "strings"
     13      "time"
     14
     15      "github.com/evansims/coverlint/internal/coverage"
     16      "github.com/evansims/coverlint/internal/lines"
     17      "github.com/evansims/coverlint/internal/record"
     18      "github.com/evansims/coverlint/internal/report"
     19      "github.com/evansims/coverlint/internal/source"
     20      "github.com/evansims/coverlint/internal/strictjson"
     21  )
     22
     23  const maxMergedPRBytes = 64 << 10
     24
     25  var mergedPRDecoder = strictjson.Decoder{Prefix: "merged pull request", MaxBytes: maxMergedPRBytes}
     26
     27  var stdout io.Writer = os.Stdout
     28
     29  var (
     30      repoPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+/[A-Za-z0-9._-]+$`)
     31      hostPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)*(?::[0-9]{1,5})?$`)
     32  )
     33
     34  func Main(args []string) int {
+    35      var err error
+    36      switch {
     37      case len(args) == 0:
+    38          err = errors.New("coverlint publish needs a command")
     39      case args[0] == "event":
+    40          err = runEvent(args[1:])
     41      case args[0] == "data":
+    42          err = runData(args[1:])
     43      case args[0] == "comment":
+    44          err = runComment(args[1:])
     45      default:
+    46          err = fmt.Errorf("unknown publish command %q", args[0])
     47      }
+    48      if err != nil {
+    49          emit("error", err.Error())
+    50          return 2
+    51      }
+    52      return 0
     53  }
     54
     55  func emit(level, message string) {
+    56      coverage.NewAnnotator(coverage.AnnotationConfig{Mode: "all"}, stdout).Emit(level, message)
+    57  }
     58
     59  func runEvent(args []string) error {
+    60      if len(args) > 0 {
+    61          return errors.New("coverlint publish event takes no arguments")
+    62      }
+    63      path := os.Getenv("GITHUB_EVENT_PATH")
+    64      if path == "" {
+    65          return errors.New("GITHUB_EVENT_PATH is not set")
+    66      }
+    67      repo := os.Getenv("GITHUB_REPOSITORY")
+    68      if repo == "" {
+    69          return errors.New("GITHUB_REPOSITORY is not set")
+    70      }
+    71      f, err := os.Open(path)
+    72      if err != nil {
+    73          return fmt.Errorf("opening the event payload: %w", err)
+    74      }
+    75      defer func() { _ = f.Close() }()
     76
+    77      ev, err := ReadEvent(f, repo)
+    78      if err != nil {
+    79          return err
+    80      }
+    81      if err := writeEventOutputs(ev); err != nil {
+    82          return err
+    83      }
+    84      if !ev.Proceed {
+    85          emit("notice", ev.Reason)
+    86      }
+    87      return nil
     88  }
     89
     90  func writeEventOutputs(ev Event) error {
+    91      outputs := [][2]string{
+    92          {"proceed", strconv.FormatBool(ev.Proceed)},
+    93          {"reason", ev.Reason},
+    94      }
+    95      if ev.Proceed {
+    96          outputs = append(outputs,
+    97              [2]string{"kind", ev.Kind},
+    98              [2]string{"run-id", strconv.FormatInt(ev.RunID, 10)},
+    99              [2]string{"run-attempt", strconv.Itoa(ev.RunAttempt)},
+   100              [2]string{"head-sha", ev.HeadSHA},
+   101              [2]string{"head-branch", ev.HeadBranch},
+   102              [2]string{"head-ref-path", headRefPath(ev.HeadBranch)},
+   103              [2]string{"head-owner", ev.HeadOwner},
+   104              [2]string{"default-branch", ev.DefaultBranch},
+   105              [2]string{"is-default-branch", strconv.FormatBool(ev.Kind == "push" && ev.HeadBranch == ev.DefaultBranch)},
+   106              [2]string{"private", strconv.FormatBool(ev.Private)},
+   107              [2]string{"at", ev.At.UTC().Format(time.RFC3339)},
+   108              [2]string{"charts-default", strconv.FormatBool(chartsDefault(ev.Private))},
+   109          )
+   110      }
+   111      for _, output := range outputs {
+   112          if err := coverage.WriteOutput(output[0], output[1]); err != nil {
+   113              return err
+   114          }
    115      }
+   116      return nil
    117  }
    118
    119  func runData(args []string) error {
+   120      if len(args) > 0 {
+   121          return errors.New("coverlint publish data takes no arguments")
+   122      }
+   123      in, err := dataInputFromEnv()
+   124      if err != nil {
+   125          return err
+   126      }
+   127      reportInputsFromEnv(&in)
+   128      outDir := os.Getenv("COVERLINT_OUT_DIR")
+   129      if outDir == "" {
+   130          return errors.New("COVERLINT_OUT_DIR is not set")
+   131      }
+   132      result, err := UpdateData(in)
+   133      if err != nil {
+   134          return err
+   135      }
+   136      for _, warning := range result.Warnings {
+   137          emit("warning", warning)
+   138      }
+   139      for _, notice := range result.Notices {
+   140          emit("notice", notice)
+   141      }
+   142      if err := os.WriteFile(filepath.Join(outDir, "commit-message.txt"), []byte(result.Message+"\n"), 0o600); err != nil {
+   143          return fmt.Errorf("writing the commit message: %w", err)
+   144      }
+   145      return coverage.WriteOutput("changed", strconv.FormatBool(result.Changed))
    146  }
    147
    148  func dataInputFromEnv() (DataInput, error) {
+   149      in := DataInput{
+   150          Dir:           os.Getenv("COVERLINT_DATA_DIR"),
+   151          Kind:          os.Getenv("COVERLINT_KIND"),
+   152          Branch:        os.Getenv("COVERLINT_BRANCH"),
+   153          DefaultBranch: os.Getenv("COVERLINT_DEFAULT_BRANCH"),
+   154          SHA:           os.Getenv("COVERLINT_SHA"),
+   155      }
+   156      if in.Dir == "" {
+   157          return in, errors.New("COVERLINT_DATA_DIR is not set")
+   158      }
+   159      at, err := time.Parse(time.RFC3339, os.Getenv("COVERLINT_AT"))
+   160      if err != nil {
+   161          return in, errors.New("COVERLINT_AT is not an RFC 3339 time")
+   162      }
+   163      in.At = at
+   164      if pr := os.Getenv("COVERLINT_PR"); pr != "" {
+   165          n, ok := parsePRNumber(pr)
+   166          if !ok {
+   167              return in, errors.New("COVERLINT_PR is not a pull request number")
+   168          }
+   169          in.PR = n
    170      }
+   171      switch os.Getenv("COVERLINT_CHARTS") {
    172      case "true":
+   173          in.Charts = true
+   174      case "false":
    175      default:
+   176          return in, errors.New("COVERLINT_CHARTS is not true or false")
    177      }
+   178      if path := os.Getenv("COVERLINT_OPEN_PRS_FILE"); path != "" {
+   179          if in.OpenPRs, err = readOpenPRs(path); err != nil {
+   180              return in, err
+   181          }
+   182          in.OpenPRsKnown = true
    183      }
+   184      if path := os.Getenv("COVERLINT_BRANCHES_FILE"); path != "" {
+   185          if branches, err := readBranches(path); err != nil {
+   186              in.Warnings = append(in.Warnings, branchListWarning(err))
+   187          } else {
+   188              in.Branches, in.BranchesKnown = branches, true
+   189          }
    190      }
+   191      switch os.Getenv("COVERLINT_REPORT") {
    192      case "true":
+   193          in.Report = true
+   194          in.Repo, in.ServerURL = os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_SERVER_URL")
+   195          if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   196              return in, err
+   197          }
+   198      case "false", "":
    199      default:
+   200          return in, errors.New("COVERLINT_REPORT is not true or false")
    201      }
+   202      in.Record, err = readRecord(os.Getenv("COVERLINT_RECORD"))
+   203      return in, err
    204  }
    205
    206  func reportInputsFromEnv(in *DataInput) {
+   207      if !in.Report || in.Kind != "push" {
+   208          return
+   209      }
+   210      if path := os.Getenv("COVERLINT_LINES"); path != "" {
+   211          data, err := readLines(path)
+   212          if err != nil {
+   213              in.Warnings = append(in.Warnings, "The line data could not be read and was ignored: "+err.Error())
+   214          } else {
+   215              in.Lines = data
+   216          }
    217      }
+   218      if in.Branch != in.DefaultBranch {
+   219          return
+   220      }
+   221      if dir := os.Getenv("COVERLINT_SOURCE_DIR"); dir != "" {
+   222          if repo, err := source.Open(dir, in.SHA); err == nil {
+   223              in.Source = repo
+   224          }
    225      }
+   226      if path := os.Getenv("COVERLINT_MERGED_PR_FILE"); path != "" {
+   227          if in.MergedPR = readMergedPR(path); in.MergedPR == nil {
+   228              in.Warnings = append(in.Warnings, "The merged pull request could not be read, so the report shows a direct push")
+   229          }
    230      }
    231  }
    232
    233  func readLines(path string) (*lines.Data, error) {
+   234      f, err := os.Open(path)
+   235      if err != nil {
+   236          return nil, err
+   237      }
+   238      defer func() { _ = f.Close() }()
+   239      return lines.Decode(f)
    240  }
    241
    242  func readMergedPR(path string) *report.PullRequest {
+   243      f, err := os.Open(path)
+   244      if err != nil {
+   245          return nil
+   246      }
+   247      defer func() { _ = f.Close() }()
+   248      var merged struct {
+   249          Number *int    `json:"number"`
+   250          Title  *string `json:"title"`
+   251      }
+   252      if _, err := mergedPRDecoder.Decode(f, &merged); err != nil || merged.Number == nil || merged.Title == nil {
+   253          return nil
+   254      }
+   255      return report.NewPullRequest(*merged.Number, *merged.Title)
    256  }
    257
    258  func runComment(args []string) error {
+   259      if len(args) > 0 {
+   260          return errors.New("coverlint publish comment takes no arguments")
+   261      }
+   262      data, err := dataInputFromEnv()
+   263      if err != nil {
+   264          return err
+   265      }
+   266      if err := data.validate(); err != nil {
+   267          return err
+   268      }
+   269      in, err := commentInputFromEnv(data)
+   270      if err != nil {
+   271          return err
+   272      }
+   273      outDir := os.Getenv("COVERLINT_OUT_DIR")
+   274      if outDir == "" {
+   275          return errors.New("COVERLINT_OUT_DIR is not set")
+   276      }
+   277      if in.History, err = readBranchHistory(data.Dir, data.Branch); err != nil {
+   278          return err
+   279      }
+   280      if in.ReportURL != "" && !reportPublished(data.Dir) {
+   281          in.ReportURL = ""
+   282      }
+   283      if data.Kind == "push" {
+   284          summary := RenderPushSummary(PushSummaryInput{Record: in.Record, History: in.History, Branch: in.BaseBranch, ReportURL: in.ReportURL})
+   285          return writeOut(outDir, "summary.md", summary)
+   286      }
+   287      if in.Base, err = readBranchLatest(data.Dir, data.Branch); err != nil {
+   288          return err
+   289      }
+   290      if err := writeOut(outDir, "comment.md", RenderComment(in)); err != nil {
+   291          return err
+   292      }
+   293      return writeOut(outDir, "summary.md", pullRequestSummary(in, summaryCharts))
    294  }
    295
    296  func commentInputFromEnv(data DataInput) (CommentInput, error) {
+   297      in := CommentInput{
+   298          Record:     data.Record,
+   299          BaseBranch: data.Branch,
+   300          HeadSHA:    data.SHA,
+   301          PR:         data.PR,
+   302          Repo:       os.Getenv("GITHUB_REPOSITORY"),
+   303          ServerURL:  os.Getenv("GITHUB_SERVER_URL"),
+   304          DataSHA:    os.Getenv("COVERLINT_DATA_SHA"),
+   305          Charts:     data.Charts,
+   306      }
+   307      if in.DataSHA != "" && !shaPattern.MatchString(in.DataSHA) {
+   308          return in, errors.New("COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA")
+   309      }
+   310      runID, ok := parsePositive(os.Getenv("COVERLINT_RUN_ID"), 64)
+   311      if !ok {
+   312          return in, errors.New("COVERLINT_RUN_ID is not a workflow run id")
+   313      }
+   314      in.RunID = runID
+   315      if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   316          return in, err
+   317      }
+   318      if data.Report {
+   319          branch := os.Getenv("COVERLINT_DATA_BRANCH")
+   320          switch {
    321          case branch == "":
+   322              return in, errors.New("COVERLINT_DATA_BRANCH is not set")
    323          case !validBranch(branch):
+   324              return in, errors.New("COVERLINT_DATA_BRANCH is not a valid branch name")
    325          }
+   326          in.ReportURL = reportURL(in.ServerURL, in.Repo, branch)
    327      }
+   328      return in, nil
    329  }
    330
    331  func checkSite(repo, serverURL string) error {
+   332      if !validRepo(repo) {
+   333          return errors.New("GITHUB_REPOSITORY is not an owner/name repository")
+   334      }
+   335      if !validServerURL(serverURL) {
+   336          return errors.New("GITHUB_SERVER_URL is not an https URL with only a host")
+   337      }
+   338      return nil
    339  }
    340
    341  func validRepo(repo string) bool {
+   342      _, name, _ := strings.Cut(repo, "/")
+   343      return repoPattern.MatchString(repo) && name != "." && name != ".."
+   344  }
    345
    346  func validServerURL(serverURL string) bool {
+   347      host, ok := strings.CutPrefix(serverURL, "https://")
+   348      return ok && hostPattern.MatchString(host)
+   349  }
    350
    351  func reportPublished(dir string) bool {
+   352      root, err := os.OpenRoot(dir)
+   353      if err != nil {
-   354          return false
-   355      }
+   356      defer func() { _ = root.Close() }()
+   357      info, err := root.Lstat(report.FilesPage)
+   358      return err == nil && info.Mode().IsRegular()
    359  }
    360
    361  func readBranchHistory(dir, branch string) ([]HistoryLine, error) {
+   362      lines, _, err := ReadHistory(dir, branch)
+   363      if errors.Is(err, errBranchTooLong) {
+   364          return nil, nil
+   365      }
+   366      if err != nil {
+   367          return nil, fmt.Errorf("reading the coverage history: %w", err)
+   368      }
+   369      return lines, nil
    370  }
    371
    372  func readBranchLatest(dir, branch string) (*Latest, error) {
+   373      latest, err := ReadLatest(dir, branch)
+   374      if errors.Is(err, errBranchTooLong) || errors.Is(err, errInvalidLatest) {
+   375          return nil, nil
+   376      }
+   377      if err != nil {
+   378          return nil, fmt.Errorf("reading the latest record: %w", err)
+   379      }
+   380      return latest, nil
    381  }
    382
    383  func writeOut(dir, name, content string) error {
+   384      if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
+   385          return fmt.Errorf("writing %s: %w", name, err)
+   386      }
+   387      return nil
    388  }
    389
    390  func readOpenPRs(path string) ([]int, error) {
+   391      data, err := os.ReadFile(path)
+   392      if err != nil {
+   393          return nil, fmt.Errorf("reading the open pull requests: %w", err)
+   394      }
+   395      var open []int
+   396      for i, line := range strings.Split(string(data), "\n") {
+   397          line = strings.TrimSpace(line)
+   398          if line == "" {
+   399              continue
    400          }
+   401          n, ok := parsePRNumber(line)
+   402          if !ok {
+   403              return nil, fmt.Errorf("line %d of COVERLINT_OPEN_PRS_FILE is not a pull request number", i+1)
+   404          }
+   405          open = append(open, n)
    406      }
+   407      return open, nil
    408  }
    409
    410  func readBranches(path string) ([]string, error) {
+   411      data, err := os.ReadFile(path)
+   412      if err != nil {
+   413          return nil, fmt.Errorf("reading the branch list: %w", err)
+   414      }
+   415      var branches []string
+   416      for i, line := range strings.Split(string(data), "\n") {
+   417          if line == "" {
+   418              continue
    419          }
+   420          if !validBranch(line) {
+   421              return nil, invalidBranchLine(i + 1)
+   422          }
+   423          branches = append(branches, line)
    424      }
+   425      return branches, nil
    426  }
    427
    428  type invalidBranchLine int
    429
    430  func (n invalidBranchLine) Error() string {
+   431      return fmt.Sprintf("line %d is not a valid branch name", int(n))
+   432  }
    433
    434  func branchListWarning(err error) string {
+   435      cause := "the file could not be read"
+   436      var line invalidBranchLine
+   437      switch {
    438      case errors.As(err, &line):
+   439          cause = line.Error()
    440      case errors.Is(err, fs.ErrNotExist):
+   441          cause = "the file is missing"
    442      }
+   443      return "The branch list could not be read (" + cause + "), so coverage data of deleted branches was kept"
    444  }
    445
    446  func readRecord(path string) (*record.Record, error) {
+   447      if path == "" {
+   448          return nil, errors.New("COVERLINT_RECORD is not set")
+   449      }
+   450      f, err := os.Open(path)
+   451      if err != nil {
+   452          return nil, fmt.Errorf("opening the record: %w", err)
+   453      }
+   454      defer func() { _ = f.Close() }()
+   455      return record.Decode(f)
    456  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

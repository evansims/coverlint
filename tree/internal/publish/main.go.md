[evansims/coverlint](../../../README.md) / [internal](../README.md) / [publish](README.md) / `main.go`

# `internal/publish/main.go`

**99.5%** of statements covered: 206 of 207. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/main.go) at `bd42826`

## Uncovered lines

[343-344](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/publish/main.go#L343-L344)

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
+   180      switch os.Getenv("COVERLINT_REPORT") {
    181      case "true":
+   182          in.Report = true
+   183          in.Repo, in.ServerURL = os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_SERVER_URL")
+   184          if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   185              return in, err
+   186          }
+   187      case "false", "":
    188      default:
+   189          return in, errors.New("COVERLINT_REPORT is not true or false")
    190      }
+   191      in.Record, err = readRecord(os.Getenv("COVERLINT_RECORD"))
+   192      return in, err
    193  }
    194
    195  func reportInputsFromEnv(in *DataInput) {
+   196      if !in.Report || in.Kind != "push" {
+   197          return
+   198      }
+   199      if path := os.Getenv("COVERLINT_LINES"); path != "" {
+   200          data, err := readLines(path)
+   201          if err != nil {
+   202              in.Warnings = append(in.Warnings, "The line data could not be read and was ignored: "+err.Error())
+   203          } else {
+   204              in.Lines = data
+   205          }
    206      }
+   207      if in.Branch != in.DefaultBranch {
+   208          return
+   209      }
+   210      if dir := os.Getenv("COVERLINT_SOURCE_DIR"); dir != "" {
+   211          if repo, err := source.Open(dir, in.SHA); err == nil {
+   212              in.Source = repo
+   213          }
    214      }
+   215      if path := os.Getenv("COVERLINT_MERGED_PR_FILE"); path != "" {
+   216          if in.MergedPR = readMergedPR(path); in.MergedPR == nil {
+   217              in.Warnings = append(in.Warnings, "The merged pull request could not be read, so the report shows a direct push")
+   218          }
    219      }
    220  }
    221
    222  func readLines(path string) (*lines.Data, error) {
+   223      f, err := os.Open(path)
+   224      if err != nil {
+   225          return nil, err
+   226      }
+   227      defer func() { _ = f.Close() }()
+   228      return lines.Decode(f)
    229  }
    230
    231  func readMergedPR(path string) *report.PullRequest {
+   232      f, err := os.Open(path)
+   233      if err != nil {
+   234          return nil
+   235      }
+   236      defer func() { _ = f.Close() }()
+   237      var merged struct {
+   238          Number *int    `json:"number"`
+   239          Title  *string `json:"title"`
+   240      }
+   241      if _, err := mergedPRDecoder.Decode(f, &merged); err != nil || merged.Number == nil || merged.Title == nil {
+   242          return nil
+   243      }
+   244      return report.NewPullRequest(*merged.Number, *merged.Title)
    245  }
    246
    247  func runComment(args []string) error {
+   248      if len(args) > 0 {
+   249          return errors.New("coverlint publish comment takes no arguments")
+   250      }
+   251      data, err := dataInputFromEnv()
+   252      if err != nil {
+   253          return err
+   254      }
+   255      if err := data.validate(); err != nil {
+   256          return err
+   257      }
+   258      in, err := commentInputFromEnv(data)
+   259      if err != nil {
+   260          return err
+   261      }
+   262      outDir := os.Getenv("COVERLINT_OUT_DIR")
+   263      if outDir == "" {
+   264          return errors.New("COVERLINT_OUT_DIR is not set")
+   265      }
+   266      if in.History, err = readBranchHistory(data.Dir, data.Branch); err != nil {
+   267          return err
+   268      }
+   269      if in.ReportURL != "" && !reportPublished(data.Dir) {
+   270          in.ReportURL = ""
+   271      }
+   272      if data.Kind == "push" {
+   273          summary := RenderPushSummary(PushSummaryInput{Record: in.Record, History: in.History, Branch: in.BaseBranch, ReportURL: in.ReportURL})
+   274          return writeOut(outDir, "summary.md", summary)
+   275      }
+   276      if in.Base, err = readBranchLatest(data.Dir, data.Branch); err != nil {
+   277          return err
+   278      }
+   279      if err := writeOut(outDir, "comment.md", RenderComment(in)); err != nil {
+   280          return err
+   281      }
+   282      return writeOut(outDir, "summary.md", pullRequestSummary(in, summaryCharts))
    283  }
    284
    285  func commentInputFromEnv(data DataInput) (CommentInput, error) {
+   286      in := CommentInput{
+   287          Record:     data.Record,
+   288          BaseBranch: data.Branch,
+   289          HeadSHA:    data.SHA,
+   290          PR:         data.PR,
+   291          Repo:       os.Getenv("GITHUB_REPOSITORY"),
+   292          ServerURL:  os.Getenv("GITHUB_SERVER_URL"),
+   293          DataSHA:    os.Getenv("COVERLINT_DATA_SHA"),
+   294          Charts:     data.Charts,
+   295      }
+   296      if in.DataSHA != "" && !shaPattern.MatchString(in.DataSHA) {
+   297          return in, errors.New("COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA")
+   298      }
+   299      runID, ok := parsePositive(os.Getenv("COVERLINT_RUN_ID"), 64)
+   300      if !ok {
+   301          return in, errors.New("COVERLINT_RUN_ID is not a workflow run id")
+   302      }
+   303      in.RunID = runID
+   304      if err := checkSite(in.Repo, in.ServerURL); err != nil {
+   305          return in, err
+   306      }
+   307      if data.Report {
+   308          branch := os.Getenv("COVERLINT_DATA_BRANCH")
+   309          switch {
    310          case branch == "":
+   311              return in, errors.New("COVERLINT_DATA_BRANCH is not set")
    312          case !validBranch(branch):
+   313              return in, errors.New("COVERLINT_DATA_BRANCH is not a valid branch name")
    314          }
+   315          in.ReportURL = reportURL(in.ServerURL, in.Repo, branch)
    316      }
+   317      return in, nil
    318  }
    319
    320  func checkSite(repo, serverURL string) error {
+   321      if !validRepo(repo) {
+   322          return errors.New("GITHUB_REPOSITORY is not an owner/name repository")
+   323      }
+   324      if !validServerURL(serverURL) {
+   325          return errors.New("GITHUB_SERVER_URL is not an https URL with only a host")
+   326      }
+   327      return nil
    328  }
    329
    330  func validRepo(repo string) bool {
+   331      _, name, _ := strings.Cut(repo, "/")
+   332      return repoPattern.MatchString(repo) && name != "." && name != ".."
+   333  }
    334
    335  func validServerURL(serverURL string) bool {
+   336      host, ok := strings.CutPrefix(serverURL, "https://")
+   337      return ok && hostPattern.MatchString(host)
+   338  }
    339
    340  func reportPublished(dir string) bool {
+   341      root, err := os.OpenRoot(dir)
+   342      if err != nil {
-   343          return false
-   344      }
+   345      defer func() { _ = root.Close() }()
+   346      info, err := root.Lstat(report.FilesPage)
+   347      return err == nil && info.Mode().IsRegular()
    348  }
    349
    350  func readBranchHistory(dir, branch string) ([]HistoryLine, error) {
+   351      lines, _, err := ReadHistory(dir, branch)
+   352      if errors.Is(err, errBranchTooLong) {
+   353          return nil, nil
+   354      }
+   355      if err != nil {
+   356          return nil, fmt.Errorf("reading the coverage history: %w", err)
+   357      }
+   358      return lines, nil
    359  }
    360
    361  func readBranchLatest(dir, branch string) (*Latest, error) {
+   362      latest, err := ReadLatest(dir, branch)
+   363      if errors.Is(err, errBranchTooLong) || errors.Is(err, errInvalidLatest) {
+   364          return nil, nil
+   365      }
+   366      if err != nil {
+   367          return nil, fmt.Errorf("reading the latest record: %w", err)
+   368      }
+   369      return latest, nil
    370  }
    371
    372  func writeOut(dir, name, content string) error {
+   373      if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
+   374          return fmt.Errorf("writing %s: %w", name, err)
+   375      }
+   376      return nil
    377  }
    378
    379  func readOpenPRs(path string) ([]int, error) {
+   380      data, err := os.ReadFile(path)
+   381      if err != nil {
+   382          return nil, fmt.Errorf("reading the open pull requests: %w", err)
+   383      }
+   384      var open []int
+   385      for i, line := range strings.Split(string(data), "\n") {
+   386          line = strings.TrimSpace(line)
+   387          if line == "" {
+   388              continue
    389          }
+   390          n, ok := parsePRNumber(line)
+   391          if !ok {
+   392              return nil, fmt.Errorf("line %d of COVERLINT_OPEN_PRS_FILE is not a pull request number", i+1)
+   393          }
+   394          open = append(open, n)
    395      }
+   396      return open, nil
    397  }
    398
    399  func readRecord(path string) (*record.Record, error) {
+   400      if path == "" {
+   401          return nil, errors.New("COVERLINT_RECORD is not set")
+   402      }
+   403      f, err := os.Open(path)
+   404      if err != nil {
+   405          return nil, fmt.Errorf("opening the record: %w", err)
+   406      }
+   407      defer func() { _ = f.Close() }()
+   408      return record.Decode(f)
    409  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

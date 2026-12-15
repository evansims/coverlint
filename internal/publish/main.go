package publish

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/evansims/coverlint/internal/coverage"
	"github.com/evansims/coverlint/internal/lines"
	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/report"
	"github.com/evansims/coverlint/internal/source"
	"github.com/evansims/coverlint/internal/strictjson"
)

const maxMergedPRBytes = 64 << 10

var mergedPRDecoder = strictjson.Decoder{Prefix: "merged pull request", MaxBytes: maxMergedPRBytes}

var stdout io.Writer = os.Stdout

var (
	repoPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+/[A-Za-z0-9._-]+$`)
	hostPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)*(?::[0-9]{1,5})?$`)
)

func Main(args []string) int {
	var err error
	switch {
	case len(args) == 0:
		err = errors.New("coverlint publish needs a command")
	case args[0] == "event":
		err = runEvent(args[1:])
	case args[0] == "data":
		err = runData(args[1:])
	case args[0] == "comment":
		err = runComment(args[1:])
	default:
		err = fmt.Errorf("unknown publish command %q", args[0])
	}
	if err != nil {
		emit("error", err.Error())
		return 2
	}
	return 0
}

func emit(level, message string) {
	coverage.NewAnnotator(coverage.AnnotationConfig{Mode: "all"}, stdout).Emit(level, message)
}

func runEvent(args []string) error {
	if len(args) > 0 {
		return errors.New("coverlint publish event takes no arguments")
	}
	path := os.Getenv("GITHUB_EVENT_PATH")
	if path == "" {
		return errors.New("GITHUB_EVENT_PATH is not set")
	}
	repo := os.Getenv("GITHUB_REPOSITORY")
	if repo == "" {
		return errors.New("GITHUB_REPOSITORY is not set")
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening the event payload: %w", err)
	}
	defer func() { _ = f.Close() }()

	ev, err := ReadEvent(f, repo)
	if err != nil {
		return err
	}
	if err := writeEventOutputs(ev); err != nil {
		return err
	}
	if !ev.Proceed {
		emit("notice", ev.Reason)
	}
	return nil
}

func writeEventOutputs(ev Event) error {
	outputs := [][2]string{
		{"proceed", strconv.FormatBool(ev.Proceed)},
		{"reason", ev.Reason},
	}
	if ev.Proceed {
		outputs = append(outputs,
			[2]string{"kind", ev.Kind},
			[2]string{"run-id", strconv.FormatInt(ev.RunID, 10)},
			[2]string{"run-attempt", strconv.Itoa(ev.RunAttempt)},
			[2]string{"head-sha", ev.HeadSHA},
			[2]string{"head-branch", ev.HeadBranch},
			[2]string{"head-ref-path", headRefPath(ev.HeadBranch)},
			[2]string{"head-owner", ev.HeadOwner},
			[2]string{"default-branch", ev.DefaultBranch},
			[2]string{"is-default-branch", strconv.FormatBool(ev.Kind == "push" && ev.HeadBranch == ev.DefaultBranch)},
			[2]string{"private", strconv.FormatBool(ev.Private)},
			[2]string{"at", ev.At.UTC().Format(time.RFC3339)},
			[2]string{"charts-default", strconv.FormatBool(chartsDefault(ev.Private))},
		)
	}
	for _, output := range outputs {
		if err := coverage.WriteOutput(output[0], output[1]); err != nil {
			return err
		}
	}
	return nil
}

func runData(args []string) error {
	if len(args) > 0 {
		return errors.New("coverlint publish data takes no arguments")
	}
	in, err := dataInputFromEnv()
	if err != nil {
		return err
	}
	reportInputsFromEnv(&in)
	outDir := os.Getenv("COVERLINT_OUT_DIR")
	if outDir == "" {
		return errors.New("COVERLINT_OUT_DIR is not set")
	}
	result, err := UpdateData(in)
	if err != nil {
		return err
	}
	for _, warning := range result.Warnings {
		emit("warning", warning)
	}
	for _, notice := range result.Notices {
		emit("notice", notice)
	}
	if err := os.WriteFile(filepath.Join(outDir, "commit-message.txt"), []byte(result.Message+"\n"), 0o600); err != nil {
		return fmt.Errorf("writing the commit message: %w", err)
	}
	return coverage.WriteOutput("changed", strconv.FormatBool(result.Changed))
}

func dataInputFromEnv() (DataInput, error) {
	in := DataInput{
		Dir:           os.Getenv("COVERLINT_DATA_DIR"),
		Kind:          os.Getenv("COVERLINT_KIND"),
		Branch:        os.Getenv("COVERLINT_BRANCH"),
		DefaultBranch: os.Getenv("COVERLINT_DEFAULT_BRANCH"),
		SHA:           os.Getenv("COVERLINT_SHA"),
	}
	if in.Dir == "" {
		return in, errors.New("COVERLINT_DATA_DIR is not set")
	}
	at, err := time.Parse(time.RFC3339, os.Getenv("COVERLINT_AT"))
	if err != nil {
		return in, errors.New("COVERLINT_AT is not an RFC 3339 time")
	}
	in.At = at
	if pr := os.Getenv("COVERLINT_PR"); pr != "" {
		n, ok := parsePRNumber(pr)
		if !ok {
			return in, errors.New("COVERLINT_PR is not a pull request number")
		}
		in.PR = n
	}
	switch os.Getenv("COVERLINT_CHARTS") {
	case "true":
		in.Charts = true
	case "false":
	default:
		return in, errors.New("COVERLINT_CHARTS is not true or false")
	}
	if path := os.Getenv("COVERLINT_OPEN_PRS_FILE"); path != "" {
		if in.OpenPRs, err = readOpenPRs(path); err != nil {
			return in, err
		}
		in.OpenPRsKnown = true
	}
	if path := os.Getenv("COVERLINT_BRANCHES_FILE"); path != "" {
		if branches, err := readBranches(path); err != nil {
			in.Warnings = append(in.Warnings, branchListWarning(err))
		} else {
			in.Branches, in.BranchesKnown = branches, true
		}
	}
	switch os.Getenv("COVERLINT_REPORT") {
	case "true":
		in.Report = true
		in.Repo, in.ServerURL = os.Getenv("GITHUB_REPOSITORY"), os.Getenv("GITHUB_SERVER_URL")
		if err := checkSite(in.Repo, in.ServerURL); err != nil {
			return in, err
		}
	case "false", "":
	default:
		return in, errors.New("COVERLINT_REPORT is not true or false")
	}
	in.Record, err = readRecord(os.Getenv("COVERLINT_RECORD"))
	return in, err
}

func reportInputsFromEnv(in *DataInput) {
	if !in.Report || in.Kind != "push" {
		return
	}
	if path := os.Getenv("COVERLINT_LINES"); path != "" {
		data, err := readLines(path)
		if err != nil {
			in.Warnings = append(in.Warnings, "The line data could not be read and was ignored: "+err.Error())
		} else {
			in.Lines = data
		}
	}
	if in.Branch != in.DefaultBranch {
		return
	}
	if dir := os.Getenv("COVERLINT_SOURCE_DIR"); dir != "" {
		if repo, err := source.Open(dir, in.SHA); err == nil {
			in.Source = repo
		}
	}
	if path := os.Getenv("COVERLINT_MERGED_PR_FILE"); path != "" {
		if in.MergedPR = readMergedPR(path); in.MergedPR == nil {
			in.Warnings = append(in.Warnings, "The merged pull request could not be read, so the report shows a direct push")
		}
	}
}

func readLines(path string) (*lines.Data, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return lines.Decode(f)
}

func readMergedPR(path string) *report.PullRequest {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	var merged struct {
		Number *int    `json:"number"`
		Title  *string `json:"title"`
	}
	if _, err := mergedPRDecoder.Decode(f, &merged); err != nil || merged.Number == nil || merged.Title == nil {
		return nil
	}
	return report.NewPullRequest(*merged.Number, *merged.Title)
}

func runComment(args []string) error {
	if len(args) > 0 {
		return errors.New("coverlint publish comment takes no arguments")
	}
	data, err := dataInputFromEnv()
	if err != nil {
		return err
	}
	if err := data.validate(); err != nil {
		return err
	}
	in, err := commentInputFromEnv(data)
	if err != nil {
		return err
	}
	outDir := os.Getenv("COVERLINT_OUT_DIR")
	if outDir == "" {
		return errors.New("COVERLINT_OUT_DIR is not set")
	}
	if in.History, err = readBranchHistory(data.Dir, data.Branch); err != nil {
		return err
	}
	if in.ReportURL != "" && !reportPublished(data.Dir) {
		in.ReportURL = ""
	}
	if data.Kind == "push" {
		summary := RenderPushSummary(PushSummaryInput{Record: in.Record, History: in.History, Branch: in.BaseBranch, ReportURL: in.ReportURL})
		return writeOut(outDir, "summary.md", summary)
	}
	if in.Base, err = readBranchLatest(data.Dir, data.Branch); err != nil {
		return err
	}
	if err := writeOut(outDir, "comment.md", RenderComment(in)); err != nil {
		return err
	}
	return writeOut(outDir, "summary.md", pullRequestSummary(in, summaryCharts))
}

func commentInputFromEnv(data DataInput) (CommentInput, error) {
	in := CommentInput{
		Record:     data.Record,
		BaseBranch: data.Branch,
		HeadSHA:    data.SHA,
		PR:         data.PR,
		Repo:       os.Getenv("GITHUB_REPOSITORY"),
		ServerURL:  os.Getenv("GITHUB_SERVER_URL"),
		DataSHA:    os.Getenv("COVERLINT_DATA_SHA"),
		Charts:     data.Charts,
	}
	if in.DataSHA != "" && !shaPattern.MatchString(in.DataSHA) {
		return in, errors.New("COVERLINT_DATA_SHA is not a 40 or 64 character hex SHA")
	}
	runID, ok := parsePositive(os.Getenv("COVERLINT_RUN_ID"), 64)
	if !ok {
		return in, errors.New("COVERLINT_RUN_ID is not a workflow run id")
	}
	in.RunID = runID
	if err := checkSite(in.Repo, in.ServerURL); err != nil {
		return in, err
	}
	if data.Report {
		branch := os.Getenv("COVERLINT_DATA_BRANCH")
		switch {
		case branch == "":
			return in, errors.New("COVERLINT_DATA_BRANCH is not set")
		case !validBranch(branch):
			return in, errors.New("COVERLINT_DATA_BRANCH is not a valid branch name")
		}
		in.ReportURL = reportURL(in.ServerURL, in.Repo, branch)
	}
	return in, nil
}

func checkSite(repo, serverURL string) error {
	if !validRepo(repo) {
		return errors.New("GITHUB_REPOSITORY is not an owner/name repository")
	}
	if !validServerURL(serverURL) {
		return errors.New("GITHUB_SERVER_URL is not an https URL with only a host")
	}
	return nil
}

func validRepo(repo string) bool {
	_, name, _ := strings.Cut(repo, "/")
	return repoPattern.MatchString(repo) && name != "." && name != ".."
}

func validServerURL(serverURL string) bool {
	host, ok := strings.CutPrefix(serverURL, "https://")
	return ok && hostPattern.MatchString(host)
}

func reportPublished(dir string) bool {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(report.FilesPage)
	return err == nil && info.Mode().IsRegular()
}

func readBranchHistory(dir, branch string) ([]HistoryLine, error) {
	lines, _, err := ReadHistory(dir, branch)
	if errors.Is(err, errBranchTooLong) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the coverage history: %w", err)
	}
	return lines, nil
}

func readBranchLatest(dir, branch string) (*Latest, error) {
	latest, err := ReadLatest(dir, branch)
	if errors.Is(err, errBranchTooLong) || errors.Is(err, errInvalidLatest) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the latest record: %w", err)
	}
	return latest, nil
}

func writeOut(dir, name, content string) error {
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return nil
}

func readOpenPRs(path string) ([]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the open pull requests: %w", err)
	}
	var open []int
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, ok := parsePRNumber(line)
		if !ok {
			return nil, fmt.Errorf("line %d of COVERLINT_OPEN_PRS_FILE is not a pull request number", i+1)
		}
		open = append(open, n)
	}
	return open, nil
}

func readBranches(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the branch list: %w", err)
	}
	var branches []string
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		if !validBranch(line) {
			return nil, invalidBranchLine(i + 1)
		}
		branches = append(branches, line)
	}
	return branches, nil
}

type invalidBranchLine int

func (n invalidBranchLine) Error() string {
	return fmt.Sprintf("line %d is not a valid branch name", int(n))
}

func branchListWarning(err error) string {
	cause := "the file could not be read"
	var line invalidBranchLine
	switch {
	case errors.As(err, &line):
		cause = line.Error()
	case errors.Is(err, fs.ErrNotExist):
		cause = "the file is missing"
	}
	return "The branch list could not be read (" + cause + "), so coverage data of deleted branches was kept"
}

func readRecord(path string) (*record.Record, error) {
	if path == "" {
		return nil, errors.New("COVERLINT_RECORD is not set")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening the record: %w", err)
	}
	defer func() { _ = f.Close() }()
	return record.Decode(f)
}

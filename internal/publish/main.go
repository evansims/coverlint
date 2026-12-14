package publish

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/evansims/coverlint/internal/coverage"
	"github.com/evansims/coverlint/internal/record"
)

var stdout io.Writer = os.Stdout

func Main(args []string) int {
	var err error
	switch {
	case len(args) == 0:
		err = errors.New("coverlint publish needs a command")
	case args[0] == "event":
		err = runEvent(args[1:])
	case args[0] == "data":
		err = runData(args[1:])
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
	in.Record, err = readRecord(os.Getenv("COVERLINT_RECORD"))
	return in, err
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

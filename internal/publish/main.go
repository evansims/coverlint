package publish

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/evansims/coverlint/internal/coverage"
)

var stdout io.Writer = os.Stdout

func Main(args []string) int {
	var err error
	switch {
	case len(args) == 0:
		err = errors.New("coverlint publish needs a command")
	case args[0] == "event":
		err = runEvent(args[1:])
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

package main

import (
	"errors"
	"os"

	"github.com/evansims/coverlint/internal/coverage"
	"github.com/evansims/coverlint/internal/publish"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "publish" {
		return publish.Main(args[1:])
	}

	if err := coverage.Run(); err != nil {
		coverage.EmitAnnotation("error", err.Error())

		var thresholdErr *coverage.ThresholdError
		if errors.As(err, &thresholdErr) {
			return 1
		}
		return 2
	}
	return 0
}

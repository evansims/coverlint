package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/evansims/coverlint/internal/coverage"
	"github.com/evansims/coverlint/internal/publish"
)

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] == "publish" {
			os.Exit(publish.Main(os.Args[2:]))
		}
		coverage.EmitAnnotation("error", fmt.Sprintf("unknown command %q", os.Args[1]))
		os.Exit(2)
	}

	if err := coverage.Run(); err != nil {
		coverage.EmitAnnotation("error", err.Error())

		var thresholdErr *coverage.ThresholdError
		if errors.As(err, &thresholdErr) {
			os.Exit(1)
		}
		os.Exit(2)
	}
}

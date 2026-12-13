package coverage

import (
	"io"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	stdout = io.Discard
	os.Exit(m.Run())
}

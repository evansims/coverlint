package patch

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func FuzzParseDiff(f *testing.F) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "testdata", "diff", "*"))
	if err != nil {
		f.Fatal(err)
	}
	if len(paths) == 0 {
		f.Fatal("no seed diffs in testdata/diff")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		files, err := ParseDiff(bytes.NewReader(data))
		if err != nil {
			if files != nil {
				t.Fatalf("returned files alongside error %q", err)
			}
			return
		}
		for _, file := range files {
			if file.Path == "" {
				t.Fatal("returned a file with an empty path")
			}
			if len(file.Added) == 0 {
				t.Fatalf("file %q has no added lines", file.Path)
			}
			if file.Added[0] < 1 {
				t.Fatalf("file %q starts at line %d", file.Path, file.Added[0])
			}
			for i := 1; i < len(file.Added); i++ {
				if file.Added[i] <= file.Added[i-1] {
					t.Fatalf("file %q lines are not strictly ascending: %v", file.Path, file.Added)
				}
			}
		}
	})
}

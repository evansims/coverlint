package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evansims/coverlint/internal/repopath"
)

func TestTreeModules(t *testing.T) {
	t.Run("reads regular go.mod files that fit", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFiles(t, dir, map[string]string{
			"go.mod":     "module github.com/acme/app\n",
			"big/go.mod": "module github.com/acme/big\n" + strings.Repeat(" ", repopath.MaxModuleBytes),
			"bad/go.mod": "not a module file\n",
			"svc/go.mod": "module github.com/acme/svc\n",
		})
		if err := os.MkdirAll(filepath.Join(dir, "link"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, "svc", "go.mod"), filepath.Join(dir, "link", "go.mod")); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)

		got := treeModules([]string{"svc/go.mod", "missing/go.mod", "link/go.mod", "big/go.mod", "bad/go.mod", "go.mod", "svc/go.mod"})

		if want := "[{ github.com/acme/app} {svc github.com/acme/svc}]"; fmt.Sprint(got) != want {
			t.Errorf("modules = %v, want %s", got, want)
		}
	})

	t.Run("reads only the go.mod files nearest the root", func(t *testing.T) {
		dir := t.TempDir()
		writeTestFiles(t, dir, map[string]string{"a/b/go.mod": "module github.com/acme/deep\n"})
		t.Chdir(dir)
		tree := []string{"a/b/go.mod"}
		for i := range repopath.MaxModules {
			tree = append(tree, fmt.Sprintf("m%03d/go.mod", i))
		}

		if got := treeModules(tree); len(got) != 0 {
			t.Errorf("modules = %v, want none", got)
		}
		if got := treeModules(tree[:repopath.MaxModules]); fmt.Sprint(got) != "[{a/b github.com/acme/deep}]" {
			t.Errorf("modules under the cap = %v, want [{a/b github.com/acme/deep}]", got)
		}
	})
}

func TestReadTreeDropsPathsOutsideTheRepository(t *testing.T) {
	treePath := filepath.Join(t.TempDir(), "tree")
	if err := os.WriteFile(treePath, []byte("a.go\x00\x00/abs.go\x00../up.go\x00b/./c.go\x00dir/d.go\x00"), 0o644); err != nil {
		t.Fatal(err)
	}

	tree, ok := readTree(treePath)

	if !ok || fmt.Sprint(tree) != "[a.go dir/d.go]" {
		t.Errorf("readTree = %v, %v, want [a.go dir/d.go], true", tree, ok)
	}
}

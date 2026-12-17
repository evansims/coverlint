package repopath

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/evansims/coverlint/internal/lines"
)

func TestParseModule(t *testing.T) {
	for _, tc := range []struct {
		name  string
		gomod string
	}{
		{"plain", "module example.com/m\n\ngo 1.27\n"},
		{"trailing comment", "module example.com/m // the module\n"},
		{"quoted", "module \"example.com/m\"\n"},
		{"block", "module (\n\texample.com/m\n)\n"},
		{"preamble", "\ufeff\n\n// a comment\n  // another\n\nmodule example.com/m\r\n"},
		{"after other blocks", "require (\n\tmodule v0.0.0\n)\nreplace (\n\tmodule => ../module\n)\nmodule example.com/m\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ParseModule([]byte(tc.gomod))
			if !ok || got != "example.com/m" {
				t.Fatalf("ParseModule = %q, %v, want example.com/m, true", got, ok)
			}
		})
	}
	for _, gomod := range []string{
		"go 1.27\n\nrequire example.com/x v1.0.0\n",
		"",
		"module\n",
		"module (\n)\n",
		"module \"unterminated\n",
		"module two tokens\n",
		"modules example.com/m\n",
	} {
		if got, ok := ParseModule([]byte(gomod)); ok {
			t.Errorf("ParseModule(%q) = %q, true, want false", gomod, got)
		}
	}
}

var mappingTree = []string{
	"go.mod",
	"main.go",
	"cmd/main.go",
	"internal/a/a.go",
	"sub/y.go",
	"x/y.go",
	"tools/gen/gen.go",
	"packages/web/src/app.js",
	"src/main/java/com/x/Foo.java",
	"lib/util.js",
	"other/util.js",
}

func withoutPath(tree []string, path string) []string {
	return slices.DeleteFunc(slices.Clone(tree), func(p string) bool { return p == path })
}

func TestMapPaths(t *testing.T) {
	rootModule := []Module{{Dir: "", Path: "example.com/mod"}}
	for _, tc := range []struct {
		name    string
		entries []Entry
		modules []Module
		workDir string
		tree    []string
		want    []string
	}{
		{
			name:    "Go module at the root",
			entries: []Entry{{"example.com/mod/internal/a/a.go", lines.KindGo}},
			modules: rootModule,
			want:    []string{"internal/a/a.go"},
		},
		{
			name:    "module path does not end in its directory",
			entries: []Entry{{"example.com/gen/v2/gen/gen.go", lines.KindGo}},
			modules: []Module{{Dir: "tools", Path: "example.com/gen/v2"}},
			want:    []string{"tools/gen/gen.go"},
		},
		{
			name:    "longest module wins",
			entries: []Entry{{"example.com/mod/x/y.go", lines.KindGo}},
			modules: []Module{{Dir: "", Path: "example.com/mod"}, {Dir: "sub", Path: "example.com/mod/x"}},
			want:    []string{"sub/y.go"},
		},
		{
			name:    "exact",
			entries: []Entry{{"lib/util.js", lines.KindLines}},
			want:    []string{"lib/util.js"},
		},
		{
			name:    "leading dot slash",
			entries: []Entry{{"./lib/util.js", lines.KindLines}},
			want:    []string{"lib/util.js"},
		},
		{
			name:    "working directory",
			entries: []Entry{{"src/app.js", lines.KindLines}},
			workDir: "packages/web",
			tree:    []string{"packages/web/src/app.js", "other/src/app.js"},
			want:    []string{"packages/web/src/app.js"},
		},
		{
			name: "absolute paths",
			entries: []Entry{
				{"/home/runner/work/r/r/internal/a/a.go", lines.KindLines},
				{"/home/runner/work/r/r/main.go", lines.KindLines},
			},
			want: []string{"internal/a/a.go", "main.go"},
		},
		{
			name: "a root file must not match a deeper one",
			entries: []Entry{
				{"/w/r/main.go", lines.KindLines},
				{"/w/r/internal/a/a.go", lines.KindLines},
			},
			tree: withoutPath(mappingTree, "main.go"),
			want: []string{"", "internal/a/a.go"},
		},
		{
			name:    "Windows path",
			entries: []Entry{{`C:\work\r\lib\util.js`, lines.KindLines}},
			want:    []string{"lib/util.js"},
		},
		{
			name:    "package path, one candidate",
			entries: []Entry{{"com/x/Foo.java", lines.KindLines}},
			want:    []string{"src/main/java/com/x/Foo.java"},
		},
		{
			name:    "package path, two candidates",
			entries: []Entry{{"util.js", lines.KindLines}},
			want:    []string{""},
		},
		{
			name:    "two entries on one tree path",
			entries: []Entry{{"lib/util.js", lines.KindLines}, {"./lib/util.js", lines.KindLines}},
			want:    []string{"", ""},
		},
		{
			name: "Go entries with no module",
			entries: []Entry{
				{"github.com/o/r/internal/a/a.go", lines.KindGo},
				{"github.com/o/r/main.go", lines.KindGo},
			},
			want: []string{"internal/a/a.go", "main.go"},
		},
		{
			name:    "no line data, module rule",
			entries: []Entry{{"example.com/mod/internal/a/a.go", ""}, {"lib/util.js", ""}},
			modules: rootModule,
			want:    []string{"internal/a/a.go", "lib/util.js"},
		},
		{
			name:    "not in the tree",
			entries: []Entry{{"gen/out.go", lines.KindLines}},
			want:    []string{""},
		},
		{
			name:    "nested module does not fall back to its parent",
			entries: []Entry{{"example.com/mod/x/y.go", lines.KindGo}},
			modules: []Module{{Dir: "root", Path: "example.com/mod"}, {Dir: "nested", Path: "example.com/mod/x"}},
			tree:    []string{"root/x/y.go", "nested/z.go"},
			want:    []string{""},
		},
		{
			name:    "lines entry ignores modules",
			entries: []Entry{{"example.com/mod/a.go", lines.KindLines}, {"example.com/mod/b.go", ""}},
			modules: []Module{{Dir: "tools", Path: "example.com/mod"}},
			tree:    []string{"tools/a.go", "tools/b.go"},
			want:    []string{"", "tools/b.go"},
		},
		{
			name: "collision across rules",
			entries: []Entry{
				{"example.com/mod/internal/a/a.go", lines.KindGo},
				{"internal/a/a.go", lines.KindLines},
			},
			modules: rootModule,
			want:    []string{"", ""},
		},
		{
			name: "dot segments and empty paths",
			entries: []Entry{
				{"lib/../lib/util.js", lines.KindLines},
				{"lib/./util.js", lines.KindLines},
				{"", lines.KindLines},
				{"./", lines.KindLines},
				{"/", lines.KindLines},
				{"..", lines.KindLines},
			},
			want: []string{"", "", "", "", "", ""},
		},
		{
			name:    "absolute entries sharing no directory drop any prefix",
			entries: []Entry{{"/a/lib/util.js", lines.KindLines}, {"/b/x/y.go", lines.KindLines}},
			want:    []string{"lib/util.js", "x/y.go"},
		},
		{
			name:    "relative entries sharing no directory drop nothing",
			entries: []Entry{{"a/lib/util.js", lines.KindLines}, {"b/x/y.go", lines.KindLines}},
			want:    []string{"", ""},
		},
		{
			name:    "one module path in two directories, one has the file",
			entries: []Entry{{"example.com/m/f.go", lines.KindGo}},
			modules: []Module{{Dir: "a", Path: "example.com/m"}, {Dir: "b", Path: "example.com/m"}},
			tree:    []string{"a/f.go"},
			want:    []string{"a/f.go"},
		},
		{
			name:    "one module path in two directories, both have the file",
			entries: []Entry{{"example.com/m/f.go", lines.KindGo}},
			modules: []Module{{Dir: "a", Path: "example.com/m"}, {Dir: "b", Path: "example.com/m"}},
			tree:    []string{"a/f.go", "b/f.go"},
			want:    []string{""},
		},
		{
			name:    "a nested module decides its files alone",
			entries: []Entry{{"example.com/mod/x/y.go", lines.KindGo}},
			modules: []Module{{Dir: "", Path: "example.com/mod"}, {Dir: "sub", Path: "example.com/mod/x"}},
			tree:    withoutPath(mappingTree, "sub/y.go"),
			want:    []string{""},
		},
		{
			name: "a module decides its files even when the class shares its path",
			entries: []Entry{
				{"example.com/gen/v2/gen/gen.go", lines.KindGo},
				{"example.com/gen/v2/main.go", lines.KindGo},
			},
			modules: []Module{{Dir: "tools", Path: "example.com/gen/v2"}},
			tree:    []string{"gen/gen.go", "tools/main.go"},
			want:    []string{"", "tools/main.go"},
		},
		{
			name:    "no line data, a module decides before the common root",
			entries: []Entry{{"example.com/mod/a/b.js", ""}},
			modules: []Module{{Dir: "tools", Path: "example.com/mod"}},
			tree:    []string{"a/b.js"},
			want:    []string{""},
		},
		{
			name:    "no line data, a module decides before the ending rule",
			entries: []Entry{{"example.com/mod/a/b.js", ""}},
			modules: []Module{{Dir: "tools", Path: "example.com/mod"}},
			tree:    []string{"vendor/example.com/mod/a/b.js"},
			want:    []string{""},
		},
		{
			name:    "working directory not applied to an absolute path",
			entries: []Entry{{"/src/app.js", lines.KindLines}},
			workDir: "packages/web",
			tree:    []string{"packages/web/src/app.js", "other/src/app.js"},
			want:    []string{""},
		},
		{
			name:    "working directory not applied to an absolute Go path",
			entries: []Entry{{"/src/app.go", lines.KindGo}},
			workDir: "packages/web",
			tree:    []string{"packages/web/src/app.go", "other/src/app.go"},
			want:    []string{""},
		},
		{
			name:    "working directory not applied to a Windows Go path",
			entries: []Entry{{`C:\src\app.go`, lines.KindGo}},
			workDir: "packages/web",
			tree:    []string{"packages/web/src/app.go", "other/src/app.go"},
			want:    []string{""},
		},
		{
			name:    "an entry its module decides still counts towards the shared root",
			entries: []Entry{{"example.com/a/x.go", lines.KindGo}, {"example.com/b/y/z.go", lines.KindGo}},
			modules: []Module{{Dir: "tools", Path: "example.com/a"}},
			tree:    []string{"y/z.go"},
			want:    []string{"", ""},
		},
		{
			name:    "a single relative entry shares its own directories",
			entries: []Entry{{"x/lib/util.js", lines.KindLines}},
			want:    []string{"lib/util.js"},
		},
		{
			name:    "a repeated tree path is one candidate",
			entries: []Entry{{"util.js", lines.KindLines}},
			tree:    []string{"lib/util.js", "lib/util.js"},
			want:    []string{"lib/util.js"},
		},
		{
			name:    "working directory with a leading dot slash and a trailing slash",
			entries: []Entry{{"src/app.js", lines.KindLines}},
			workDir: "./packages/web/",
			tree:    []string{"packages/web/src/app.js", "other/src/app.js"},
			want:    []string{"packages/web/src/app.js"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := tc.tree
			if tree == nil {
				tree = mappingTree
			}
			got := MapPaths(tc.entries, tc.workDir, tree, tc.modules)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("MapPaths = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMapPathsSharedLetsEntriesShareATreePath(t *testing.T) {
	entries := []Entry{
		{"lib/util.js", lines.KindLines},
		{"./lib/util.js", lines.KindLines},
		{"/home/runner/work/r/r/lib/util.js", lines.KindLines},
		{"util.js", lines.KindLines},
	}
	if got, want := MapPathsShared(entries, "", mappingTree, nil), []string{"lib/util.js", "lib/util.js", "lib/util.js", ""}; !slices.Equal(got, want) {
		t.Fatalf("MapPathsShared = %q, want %q", got, want)
	}
	if got, want := MapPaths(entries, "", mappingTree, nil), []string{"", "", "", ""}; !slices.Equal(got, want) {
		t.Fatalf("MapPaths = %q, want %q", got, want)
	}
}

func TestMapPathsLeavesArgumentsAndIgnoresTreeOrder(t *testing.T) {
	entries := []Entry{
		{"example.com/mod/internal/a/a.go", lines.KindGo},
		{`C:\work\r\lib\util.js`, lines.KindLines},
		{"com/x/Foo.java", lines.KindLines},
		{"util.js", lines.KindLines},
	}
	modules := []Module{{Dir: "", Path: "example.com/mod"}, {Dir: "sub", Path: "example.com/mod/x"}}
	tree := slices.Clone(mappingTree)
	entriesBefore, modulesBefore := slices.Clone(entries), slices.Clone(modules)
	want := MapPaths(entries, "", tree, modules)
	if !slices.Equal(entries, entriesBefore) || !slices.Equal(modules, modulesBefore) || !slices.Equal(tree, mappingTree) {
		t.Fatal("MapPaths modified its arguments")
	}
	reversed := slices.Clone(mappingTree)
	slices.Reverse(reversed)
	if got := MapPaths(entries, "", reversed, modules); !slices.Equal(got, want) {
		t.Fatalf("reversed tree gives %q, want %q", got, want)
	}
}

func TestMapPathsScales(t *testing.T) {
	var tree []string
	for i := range 5000 {
		tree = append(tree, fmt.Sprintf("packages/p%d/src/index.js", i))
	}
	for i := range 55000 {
		tree = append(tree, fmt.Sprintf("src/d%d/f%d.go", i/10, i))
	}
	var entries []Entry
	for i := range 5000 {
		entries = append(entries, Entry{fmt.Sprintf("p%d/src/index.js", i), lines.KindLines})
	}
	for i := range 5000 {
		entries = append(entries, Entry{fmt.Sprintf("q%d/src/index.js", i), lines.KindLines})
	}
	for i := range 10000 {
		entries = append(entries, Entry{fmt.Sprintf("/home/runner/work/r/r/src/d%d/f%d.go", i/10, i), lines.KindLines})
	}
	start := time.Now()
	got := MapPaths(entries, "", tree, nil)
	elapsed := time.Since(start)
	if elapsed > 5*time.Second {
		t.Fatalf("MapPaths took %v, want under 5s", elapsed)
	}
	for i, want := range map[int]string{
		0:     "packages/p0/src/index.js",
		4999:  "packages/p4999/src/index.js",
		5000:  "",
		9999:  "",
		10000: "src/d0/f0.go",
		19999: "src/d999/f9999.go",
	} {
		if got[i] != want {
			t.Errorf("entry %d (%s) mapped to %q, want %q", i, entries[i].ReportPath, got[i], want)
		}
	}
}

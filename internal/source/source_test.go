package source

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type fixtureFile struct {
	mode    string
	path    string
	content string
}

var fixtureFiles = []fixtureFile{
	{"100644", "go.mod", "module example.com/calc\n\ngo 1.27\n"},
	{"100644", "calc/calc.go", "package calc\n\nfunc Add(a, b int) int { return a + b }\n"},
	{"100755", "run.sh", "#!/bin/sh\necho run\n"},
	{"120000", "link", "go.mod"},
	{"100644", "dir with space/ü.txt", "ü\n"},
	{"100644", "new\nline.txt", "newline\n"},
	{"100644", "\xff.txt", "not UTF-8\n"},
	{"100644", "data.bin", "\x00\x01\xff"},
}

const submoduleCommit = "0123456789abcdef0123456789abcdef01234567"

type fixture struct {
	git   gitEnv
	dir   string
	sha   string
	blobs map[string]string
}

type gitEnv []string

func newGitEnv(t *testing.T) gitEnv {
	t.Helper()
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return append(environWithoutGit(),
		"GIT_CONFIG_GLOBAL="+global,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Fixture",
		"GIT_AUTHOR_EMAIL=fixture@example.com",
		"GIT_COMMITTER_NAME=Fixture",
		"GIT_COMMITTER_EMAIL=fixture@example.com",
	)
}

func (env gitEnv) run(t *testing.T, dir, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = strings.NewReader(stdin)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out))
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	git := newGitEnv(t)
	dir := t.TempDir()
	git.run(t, dir, "", "init", "-q")
	blobs := make(map[string]string)
	for _, f := range fixtureFiles {
		oid := git.run(t, dir, f.content, "hash-object", "-w", "--stdin")
		git.run(t, dir, "", "update-index", "--add", "--cacheinfo", f.mode+","+oid+","+f.path)
		blobs[f.path] = oid
	}
	git.run(t, dir, "", "update-index", "--add", "--cacheinfo", "160000,"+submoduleCommit+",sub")
	git.run(t, dir, "", "commit", "-q", "-m", "fixture")
	return fixture{git: git, dir: dir, sha: git.run(t, dir, "", "rev-parse", "HEAD"), blobs: blobs}
}

func (fx fixture) open(t *testing.T) *Repo {
	t.Helper()
	repo, err := Open(fx.dir, fx.sha)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return repo
}

func (fx fixture) entry(path string) Entry {
	for _, f := range fixtureFiles {
		if f.path == path {
			return Entry{Path: path, OID: fx.blobs[path], Size: int64(len(f.content))}
		}
	}
	panic("no fixture file " + strconv.Quote(path))
}

func (fx fixture) wantFiles() []Entry {
	return []Entry{
		fx.entry("calc/calc.go"),
		fx.entry("data.bin"),
		fx.entry("dir with space/ü.txt"),
		fx.entry("go.mod"),
		fx.entry("run.sh"),
	}
}

func TestFiles(t *testing.T) {
	fx := newFixture(t)
	got, err := fx.open(t).Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if want := fx.wantFiles(); !slices.Equal(got, want) {
		t.Fatalf("Files = %#v, want %#v", got, want)
	}
	tree := strings.Split(strings.TrimSuffix(fx.git.run(t, fx.dir, "", "ls-tree", "-r", "-z", "--name-only", fx.sha), "\x00"), "\x00")
	if len(tree) != len(fixtureFiles)+1 {
		t.Fatalf("fixture tree holds %d entries, want %d", len(tree), len(fixtureFiles)+1)
	}
}

func TestParseTreeEntry(t *testing.T) {
	oid := strings.Repeat("a", 40)
	for _, tc := range []struct {
		line string
		want Entry
		keep bool
		err  bool
	}{
		{line: "100644 blob " + oid + "      12\tgo.mod", want: Entry{Path: "go.mod", OID: oid, Size: 12}, keep: true},
		{line: "100755 blob " + oid + "       0\trun.sh", want: Entry{Path: "run.sh", OID: oid}, keep: true},
		{line: "160000 commit " + oid + "       -\tsub"},
		{line: "040000 tree " + oid + "       -\tdir"},
		{line: "120000 blob " + oid + "       6\tlink"},
		{line: "100644 blob " + oid + "       1\t../escape"},
		{line: "100644 blob " + oid + "       1\ttab\tname"},
		{line: "100644 blob " + oid + "       1", err: true},
		{line: "100644 blob " + oid + "\tgo.mod", err: true},
		{line: "100644 blob " + oid + "       x\tgo.mod", err: true},
		{line: "100644 blob " + oid + "      -1\tgo.mod", err: true},
		{line: "100644 blob HEAD       1\tgo.mod", err: true},
	} {
		got, keep, err := parseTreeEntry(tc.line)
		if (err != nil) != tc.err || keep != tc.keep || got != tc.want {
			t.Errorf("parseTreeEntry(%q) = %#v, %v, %v", tc.line, got, keep, err)
		}
	}
}

func TestReadBlobRejects(t *testing.T) {
	oid := strings.Repeat("a", 40)
	other := strings.Repeat("b", 40)
	for _, reply := range []string{
		"",
		oid + " blob 3\nab",
		oid + " blob 3\nabcd",
		oid + " blob x\nabc\n",
		oid + " blob -1\n\n",
		oid + " tree 3\nabc\n",
		other + " blob 3\nabc\n",
		other + " missing\n",
		oid + " missing\n",
		oid + " ambiguous\n",
	} {
		if data, err := readBlob(bufio.NewReader(strings.NewReader(reply)), oid); err == nil {
			t.Errorf("readBlob(%q) = %q, want an error", reply, data)
		}
	}
	data, err := readBlob(bufio.NewReader(strings.NewReader(oid+" blob 3\nabc\n")), oid)
	if err != nil || string(data) != "abc" {
		t.Fatalf("readBlob = %q, %v", data, err)
	}
}

func TestFilesUnknownCommit(t *testing.T) {
	fx := newFixture(t)
	repo, err := Open(fx.dir, strings.Repeat("e", 40))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := repo.Files(); err == nil {
		t.Fatal("Files on a commit the repository lacks returned no error")
	}
}

type visited struct {
	oid  string
	data string
}

func readAll(repo *Repo, oids []string) ([]visited, error) {
	var got []visited
	err := repo.Read(oids, func(oid string, data []byte) error {
		got = append(got, visited{oid, string(data)})
		return nil
	})
	return got, err
}

func TestRead(t *testing.T) {
	fx := newFixture(t)
	repo := fx.open(t)

	t.Run("order and bytes", func(t *testing.T) {
		oids := []string{fx.blobs["run.sh"], fx.blobs["data.bin"]}
		got, err := readAll(repo, oids)
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		want := []visited{{oids[0], "#!/bin/sh\necho run\n"}, {oids[1], "\x00\x01\xff"}}
		if !slices.Equal(got, want) {
			t.Fatalf("Read visited %q, want %q", got, want)
		}
	})

	t.Run("long list with repeats", func(t *testing.T) {
		var oids []string
		for range 2000 {
			oids = append(oids, fx.blobs["go.mod"], fx.blobs["calc/calc.go"])
		}
		got, err := readAll(repo, oids)
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		if len(got) != len(oids) {
			t.Fatalf("Read visited %d objects, want %d", len(got), len(oids))
		}
		for i, v := range got {
			if v.oid != oids[i] {
				t.Fatalf("visit %d got %s, want %s", i, v.oid, oids[i])
			}
		}
	})

	t.Run("empty list", func(t *testing.T) {
		got, err := readAll(repo, nil)
		if err != nil || len(got) != 0 {
			t.Fatalf("Read(nil) = %q, %v", got, err)
		}
	})

	t.Run("missing object", func(t *testing.T) {
		got, err := readAll(repo, []string{fx.blobs["go.mod"], strings.Repeat("e", 40), fx.blobs["run.sh"]})
		if err == nil {
			t.Fatal("Read of a missing object returned no error")
		}
		if len(got) != 1 {
			t.Fatalf("Read visited %d objects before the missing one, want 1", len(got))
		}
	})

	t.Run("not a blob", func(t *testing.T) {
		if _, err := readAll(repo, []string{fx.sha}); err == nil {
			t.Fatal("Read of a commit returned no error")
		}
	})

	t.Run("bad id", func(t *testing.T) {
		for _, oid := range []string{"HEAD", "--batch-all-objects", strings.ToUpper(fx.blobs["go.mod"]), fx.blobs["go.mod"][:39], fx.blobs["go.mod"] + "\n"} {
			got, err := readAll(repo, []string{fx.blobs["go.mod"], oid})
			if err == nil {
				t.Fatalf("Read(%q) returned no error", oid)
			}
			if len(got) != 0 {
				t.Fatalf("Read(%q) visited %d objects before rejecting the list", oid, len(got))
			}
		}
	})

	t.Run("visit error stops", func(t *testing.T) {
		stop := errors.New("stop")
		calls := 0
		err := repo.Read([]string{fx.blobs["go.mod"], fx.blobs["run.sh"]}, func(string, []byte) error {
			calls++
			return stop
		})
		if !errors.Is(err, stop) {
			t.Fatalf("Read = %v, want %v", err, stop)
		}
		if calls != 1 {
			t.Fatalf("visit called %d times, want 1", calls)
		}
	})
}

func TestOpenRejects(t *testing.T) {
	dir := t.TempDir()
	valid := strings.Repeat("0123456789abcdef", 4)
	for _, sha := range []string{
		"HEAD",
		"--upload-pack=x",
		valid[:39],
		strings.ToUpper(valid[:40]),
		valid[:40] + "\n",
		valid[:41],
		"",
	} {
		if _, err := Open(dir, sha); err == nil {
			t.Errorf("Open(%q) returned no error", sha)
		}
	}
	if _, err := Open(filepath.Join(dir, "absent"), valid[:40]); err == nil {
		t.Error("Open of a directory that does not exist returned no error")
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(file, valid[:40]); err == nil {
		t.Error("Open of a file returned no error")
	}
	for _, sha := range []string{valid[:40], valid} {
		if _, err := Open(dir, sha); err != nil {
			t.Errorf("Open(%q) = %v", sha, err)
		}
	}
}

func TestNoCheckout(t *testing.T) {
	fx := newFixture(t)
	dir := t.TempDir()
	fx.git.run(t, dir, "", "init", "-q")
	fx.git.run(t, dir, "", "fetch", "-q", "--depth=1", fx.dir, fx.sha)

	repo, err := Open(dir, fx.sha)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	files, err := repo.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if want := fx.wantFiles(); !slices.Equal(files, want) {
		t.Fatalf("Files = %#v, want %#v", files, want)
	}
	var oids []string
	for _, f := range files {
		oids = append(oids, f.OID)
	}
	got, err := readAll(repo, oids)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if len(got) != len(oids) {
		t.Fatalf("Read visited %d objects, want %d", len(got), len(oids))
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{".git"}) {
		t.Fatalf("working directory holds %q, want only .git", names)
	}
}

func (fx fixture) checkReads(t *testing.T) {
	t.Helper()
	repo := fx.open(t)
	files, err := repo.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if want := fx.wantFiles(); !slices.Equal(files, want) {
		t.Fatalf("Files = %#v, want %#v", files, want)
	}
	var oids []string
	var want []visited
	for _, f := range fixtureFiles {
		if f.mode != "120000" {
			oids = append(oids, fx.blobs[f.path])
			want = append(want, visited{fx.blobs[f.path], f.content})
		}
	}
	got, err := readAll(repo, oids)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Read visited %q, want %q", got, want)
	}
}

func TestIgnoresInheritedGitEnvironment(t *testing.T) {
	t.Run("another repository", func(t *testing.T) {
		fx := newFixture(t)
		other := t.TempDir()
		fx.git.run(t, other, "", "init", "-q")
		t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
		t.Setenv("GIT_WORK_TREE", other)
		t.Setenv("GIT_INDEX_FILE", filepath.Join(other, ".git", "index"))
		fx.checkReads(t)
		if _, err := os.Stat(filepath.Join(other, ".git", "index")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the other repository gained an index: %v", err)
		}
	})

	t.Run("missing paths", func(t *testing.T) {
		fx := newFixture(t)
		absent := filepath.Join(t.TempDir(), "absent")
		t.Setenv("GIT_DIR", absent)
		t.Setenv("GIT_WORK_TREE", absent)
		t.Setenv("GIT_INDEX_FILE", filepath.Join(absent, "index"))
		fx.checkReads(t)
	})
}

func TestReadIgnoresReplaceRefs(t *testing.T) {
	fx := newFixture(t)
	fx.git.run(t, fx.dir, "", "replace", fx.blobs["go.mod"], fx.blobs["run.sh"])
	got, err := readAll(fx.open(t), []string{fx.blobs["go.mod"]})
	if want := []visited{{fx.blobs["go.mod"], fixtureFiles[0].content}}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("Read = %q, %v, want %q", got, err, want)
	}
	fx.checkReads(t)
}

func TestFilesIgnoresRepositoryAbove(t *testing.T) {
	fx := newFixture(t)
	if err := os.Mkdir(filepath.Join(fx.dir, "plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(fx.dir)
	repo, err := Open("plain", fx.sha)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if files, err := repo.Files(); err == nil {
		t.Fatalf("Files in a plain directory inside another repository = %v, want an error", files)
	}
	if _, err := readAll(repo, []string{fx.blobs["go.mod"]}); err == nil {
		t.Fatal("Read in a plain directory inside another repository returned no error")
	}
}

func TestCommandEnvironment(t *testing.T) {
	t.Setenv("GIT_DIR", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", "/inherited")
	t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", t.TempDir())
	dir := t.TempDir()
	repo, err := Open(dir, strings.Repeat("a", 40))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	var got []string
	for _, kv := range repo.command("version").Env {
		if strings.HasPrefix(kv, "GIT_") {
			got = append(got, kv)
		}
	}
	want := []string{
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_CEILING_DIRECTORIES=" + filepath.Dir(dir),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("git environment = %q, want %q", got, want)
	}
}

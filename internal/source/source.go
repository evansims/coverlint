package source

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/evansims/coverlint/internal/record"
)

type Entry struct {
	Path string
	OID  string
	Size int64
}

type Repo struct {
	dir string
	sha string
}

var errMalformedEntry = errors.New("git ls-tree printed an entry that could not be parsed")

func Open(dir, sha string) (*Repo, error) {
	if !isObjectID(sha) {
		return nil, errors.New("commit SHA is not 40 or 64 lowercase hex characters")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("repository directory: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("repository directory is not a directory")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("repository directory: %w", err)
	}
	return &Repo{dir: abs, sha: sha}, nil
}

func (r *Repo) Files() ([]Entry, error) {
	var out bytes.Buffer
	cmd := r.command("ls-tree", "-r", "-z", "-l", r.sha)
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git ls-tree could not list the commit's files: %w", err)
	}
	var entries []Entry
	for line := range strings.SplitSeq(out.String(), "\x00") {
		if line == "" {
			continue
		}
		entry, keep, err := parseTreeEntry(line)
		if err != nil {
			return nil, err
		}
		if keep {
			entries = append(entries, entry)
		}
	}
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
	return entries, nil
}

func parseTreeEntry(line string) (Entry, bool, error) {
	meta, path, ok := strings.Cut(line, "\t")
	if !ok {
		return Entry{}, false, errMalformedEntry
	}
	fields := strings.Fields(meta)
	if len(fields) != 4 {
		return Entry{}, false, errMalformedEntry
	}
	mode, kind, oid, size := fields[0], fields[1], fields[2], fields[3]
	if kind != "blob" || (mode != "100644" && mode != "100755") {
		return Entry{}, false, nil
	}
	n, err := strconv.ParseInt(size, 10, 64)
	if err != nil || n < 0 || !isObjectID(oid) {
		return Entry{}, false, errMalformedEntry
	}
	if !utf8.ValidString(path) || record.CheckRepoPath(path) != nil {
		return Entry{}, false, nil
	}
	return Entry{Path: path, OID: oid, Size: n}, true, nil
}

func (r *Repo) Read(oids []string, visit func(oid string, data []byte) error) error {
	for i, oid := range oids {
		if !isObjectID(oid) {
			return fmt.Errorf("object id %d is not 40 or 64 lowercase hex characters", i)
		}
	}
	if len(oids) == 0 {
		return nil
	}
	cmd := r.command("cat-file", "--batch")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("git cat-file: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("git cat-file: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("git cat-file could not start: %w", err)
	}
	err = exchange(stdin, bufio.NewReader(stdout), oids, visit)
	_ = stdin.Close()
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return err
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("git cat-file failed after reading every object: %w", err)
	}
	return nil
}

func exchange(stdin io.Writer, replies *bufio.Reader, oids []string, visit func(oid string, data []byte) error) error {
	for _, oid := range oids {
		if _, err := io.WriteString(stdin, oid+"\n"); err != nil {
			return errors.New("git cat-file stopped accepting object ids")
		}
		data, err := readBlob(replies, oid)
		if err != nil {
			return err
		}
		if err := visit(oid, data); err != nil {
			return err
		}
	}
	return nil
}

func readBlob(replies *bufio.Reader, oid string) ([]byte, error) {
	header, err := replies.ReadString('\n')
	if err != nil {
		return nil, errors.New("git cat-file stopped before answering")
	}
	fields := strings.Fields(header)
	switch {
	case len(fields) == 2 && fields[0] == oid && fields[1] == "missing":
		return nil, fmt.Errorf("git cat-file found no object %s in the repository", oid)
	case len(fields) != 3 || fields[0] != oid:
		return nil, fmt.Errorf("git cat-file answered with a header that does not match object %s", oid)
	case fields[1] != "blob":
		return nil, fmt.Errorf("git cat-file found object %s is not a file", oid)
	}
	size, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || size < 0 {
		return nil, fmt.Errorf("git cat-file answered with an unreadable size for object %s", oid)
	}
	data := make([]byte, size+1)
	if _, err := io.ReadFull(replies, data); err != nil || data[size] != '\n' {
		return nil, fmt.Errorf("git cat-file sent a truncated object %s", oid)
	}
	return data[:size:size], nil
}

func (r *Repo) command(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(environWithoutGit(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(r.dir),
	)
	return cmd
}

func environWithoutGit() []string {
	return slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GIT_") })
}

func isObjectID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

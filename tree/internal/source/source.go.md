[evansims/coverlint](../../../README.md) / [internal](../README.md) / [source](README.md) / `source.go`

# `internal/source/source.go`

**93.2%** of statements covered: 96 of 103. 14 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go) at `bd42826`

## Uncovered lines

[46-47](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L46-L47), [65-66](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L65-L66), [110-111](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L110-L111), [114-115](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L114-L115), [117-118](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L117-L118), [127-128](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L127-L128), [135-136](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/source/source.go#L135-L136)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package source
      2
      3  import (
      4      "bufio"
      5      "bytes"
      6      "errors"
      7      "fmt"
      8      "io"
      9      "os"
     10      "os/exec"
     11      "path/filepath"
     12      "slices"
     13      "strconv"
     14      "strings"
     15      "unicode/utf8"
     16
     17      "github.com/evansims/coverlint/internal/record"
     18  )
     19
     20  type Entry struct {
     21      Path string
     22      OID  string
     23      Size int64
     24  }
     25
     26  type Repo struct {
     27      dir string
     28      sha string
     29  }
     30
     31  var errMalformedEntry = errors.New("git ls-tree printed an entry that could not be parsed")
     32
     33  func Open(dir, sha string) (*Repo, error) {
+    34      if !isObjectID(sha) {
+    35          return nil, errors.New("commit SHA is not 40 or 64 lowercase hex characters")
+    36      }
+    37      info, err := os.Stat(dir)
+    38      if err != nil {
+    39          return nil, fmt.Errorf("repository directory: %w", err)
+    40      }
+    41      if !info.IsDir() {
+    42          return nil, errors.New("repository directory is not a directory")
+    43      }
+    44      abs, err := filepath.Abs(dir)
+    45      if err != nil {
-    46          return nil, fmt.Errorf("repository directory: %w", err)
-    47      }
+    48      return &Repo{dir: abs, sha: sha}, nil
     49  }
     50
     51  func (r *Repo) Files() ([]Entry, error) {
+    52      var out bytes.Buffer
+    53      cmd := r.command("ls-tree", "-r", "-z", "-l", r.sha)
+    54      cmd.Stdout = &out
+    55      if err := cmd.Run(); err != nil {
+    56          return nil, fmt.Errorf("git ls-tree could not list the commit's files: %w", err)
+    57      }
+    58      var entries []Entry
+    59      for line := range strings.SplitSeq(out.String(), "\x00") {
+    60          if line == "" {
+    61              continue
     62          }
+    63          entry, keep, err := parseTreeEntry(line)
+    64          if err != nil {
-    65              return nil, err
-    66          }
+    67          if keep {
+    68              entries = append(entries, entry)
+    69          }
     70      }
+    71      slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
+    72      return entries, nil
     73  }
     74
     75  func parseTreeEntry(line string) (Entry, bool, error) {
+    76      meta, path, ok := strings.Cut(line, "\t")
+    77      if !ok {
+    78          return Entry{}, false, errMalformedEntry
+    79      }
+    80      fields := strings.Fields(meta)
+    81      if len(fields) != 4 {
+    82          return Entry{}, false, errMalformedEntry
+    83      }
+    84      mode, kind, oid, size := fields[0], fields[1], fields[2], fields[3]
+    85      if kind != "blob" || (mode != "100644" && mode != "100755") {
+    86          return Entry{}, false, nil
+    87      }
+    88      n, err := strconv.ParseInt(size, 10, 64)
+    89      if err != nil || n < 0 || !isObjectID(oid) {
+    90          return Entry{}, false, errMalformedEntry
+    91      }
+    92      if !utf8.ValidString(path) || record.CheckRepoPath(path) != nil {
+    93          return Entry{}, false, nil
+    94      }
+    95      return Entry{Path: path, OID: oid, Size: n}, true, nil
     96  }
     97
     98  func (r *Repo) Read(oids []string, visit func(oid string, data []byte) error) error {
+    99      for i, oid := range oids {
+   100          if !isObjectID(oid) {
+   101              return fmt.Errorf("object id %d is not 40 or 64 lowercase hex characters", i)
+   102          }
    103      }
+   104      if len(oids) == 0 {
+   105          return nil
+   106      }
+   107      cmd := r.command("cat-file", "--batch")
+   108      stdin, err := cmd.StdinPipe()
+   109      if err != nil {
-   110          return fmt.Errorf("git cat-file: %w", err)
-   111      }
+   112      stdout, err := cmd.StdoutPipe()
+   113      if err != nil {
-   114          return fmt.Errorf("git cat-file: %w", err)
-   115      }
+   116      if err := cmd.Start(); err != nil {
-   117          return fmt.Errorf("git cat-file could not start: %w", err)
-   118      }
+   119      err = exchange(stdin, bufio.NewReader(stdout), oids, visit)
+   120      _ = stdin.Close()
+   121      if err != nil {
+   122          _ = cmd.Process.Kill()
+   123          _ = cmd.Wait()
+   124          return err
+   125      }
+   126      if err := cmd.Wait(); err != nil {
-   127          return fmt.Errorf("git cat-file failed after reading every object: %w", err)
-   128      }
+   129      return nil
    130  }
    131
    132  func exchange(stdin io.Writer, replies *bufio.Reader, oids []string, visit func(oid string, data []byte) error) error {
+   133      for _, oid := range oids {
+   134          if _, err := io.WriteString(stdin, oid+"\n"); err != nil {
-   135              return errors.New("git cat-file stopped accepting object ids")
-   136          }
+   137          data, err := readBlob(replies, oid)
+   138          if err != nil {
+   139              return err
+   140          }
+   141          if err := visit(oid, data); err != nil {
+   142              return err
+   143          }
    144      }
+   145      return nil
    146  }
    147
    148  func readBlob(replies *bufio.Reader, oid string) ([]byte, error) {
+   149      header, err := replies.ReadString('\n')
+   150      if err != nil {
+   151          return nil, errors.New("git cat-file stopped before answering")
+   152      }
+   153      fields := strings.Fields(header)
+   154      switch {
    155      case len(fields) == 2 && fields[0] == oid && fields[1] == "missing":
+   156          return nil, fmt.Errorf("git cat-file found no object %s in the repository", oid)
    157      case len(fields) != 3 || fields[0] != oid:
+   158          return nil, fmt.Errorf("git cat-file answered with a header that does not match object %s", oid)
    159      case fields[1] != "blob":
+   160          return nil, fmt.Errorf("git cat-file found object %s is not a file", oid)
    161      }
+   162      size, err := strconv.ParseInt(fields[2], 10, 64)
+   163      if err != nil || size < 0 {
+   164          return nil, fmt.Errorf("git cat-file answered with an unreadable size for object %s", oid)
+   165      }
+   166      data := make([]byte, size+1)
+   167      if _, err := io.ReadFull(replies, data); err != nil || data[size] != '\n' {
+   168          return nil, fmt.Errorf("git cat-file sent a truncated object %s", oid)
+   169      }
+   170      return data[:size:size], nil
    171  }
    172
    173  func (r *Repo) command(args ...string) *exec.Cmd {
+   174      cmd := exec.Command("git", args...)
+   175      cmd.Dir = r.dir
+   176      cmd.Env = append(environWithoutGit(),
+   177          "GIT_CONFIG_NOSYSTEM=1",
+   178          "GIT_CONFIG_GLOBAL="+os.DevNull,
+   179          "GIT_TERMINAL_PROMPT=0",
+   180          "GIT_NO_LAZY_FETCH=1",
+   181          "GIT_NO_REPLACE_OBJECTS=1",
+   182          "GIT_CEILING_DIRECTORIES="+filepath.Dir(r.dir),
+   183      )
+   184      return cmd
+   185  }
    186
    187  func environWithoutGit() []string {
+   188      return slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GIT_") })
    189  }
    190
    191  func isObjectID(s string) bool {
+   192      if len(s) != 40 && len(s) != 64 {
+   193          return false
+   194      }
+   195      for i := range len(s) {
+   196          c := s[i]
+   197          if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
+   198              return false
+   199          }
    200      }
+   201      return true
    202  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

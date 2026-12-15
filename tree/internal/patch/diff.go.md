[evansims/coverlint](../../../README.md) / [internal](../README.md) / [patch](README.md) / `diff.go`

# `internal/patch/diff.go`

**99.0%** of statements covered: 97 of 98. 2 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/patch/diff.go) at `bd42826`

## Uncovered lines

[36-37](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/patch/diff.go#L36-L37)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package patch
      2
      3  import (
      4      "errors"
      5      "fmt"
      6      "io"
      7      "math"
      8      "strconv"
      9      "strings"
     10  )
     11
     12  const MaxDiffBytes = 32 << 20
     13
     14  type FileDiff struct {
     15      Path  string
     16      New   bool
     17      Added []int
     18  }
     19
     20  type diffParser struct {
     21      files     []FileDiff
     22      current   FileDiff
     23      inFile    bool
     24      hasTarget bool
     25      deleted   bool
     26      oldLeft   int
     27      newLeft   int
     28      newLine   int
     29      hunkStart int
     30      lineNo    int
     31  }
     32
     33  func ParseDiff(r io.Reader) ([]FileDiff, error) {
+    34      data, err := io.ReadAll(io.LimitReader(r, MaxDiffBytes+1))
+    35      if err != nil {
-    36          return nil, fmt.Errorf("reading diff: %w", err)
-    37      }
+    38      if len(data) > MaxDiffBytes {
+    39          return nil, fmt.Errorf("diff is too large: more than %d bytes", MaxDiffBytes)
+    40      }
+    41      var p diffParser
+    42      for rest := string(data); rest != ""; {
+    43          var line string
+    44          line, rest, _ = strings.Cut(rest, "\n")
+    45          p.lineNo++
+    46          if err := p.parseLine(strings.TrimSuffix(line, "\r")); err != nil {
+    47              return nil, err
+    48          }
     49      }
+    50      if p.inHunk() {
+    51          return nil, fmt.Errorf("diff ends inside the hunk at line %d", p.hunkStart)
+    52      }
+    53      p.finishFile()
+    54      return p.files, nil
     55  }
     56
     57  func (p *diffParser) inHunk() bool {
+    58      return p.oldLeft > 0 || p.newLeft > 0
+    59  }
     60
     61  func (p *diffParser) parseLine(line string) error {
+    62      if p.inHunk() {
+    63          return p.hunkLine(line)
+    64      }
+    65      switch {
     66      case strings.HasPrefix(line, "diff --git "):
+    67          p.finishFile()
+    68          p.inFile = true
+    69      case !p.inFile:
     70      case line == "--- /dev/null":
+    71          p.current.New = true
     72      case strings.HasPrefix(line, "+++ "):
+    73          return p.targetLine(line[len("+++ "):])
     74      case strings.HasPrefix(line, "@@"):
+    75          return p.hunkHeader(line)
     76      }
+    77      return nil
     78  }
     79
     80  func (p *diffParser) finishFile() {
+    81      if p.inFile && len(p.current.Added) > 0 {
+    82          p.files = append(p.files, p.current)
+    83      }
+    84      p.current = FileDiff{}
+    85      p.inFile, p.hasTarget, p.deleted = false, false, false
     86  }
     87
     88  func (p *diffParser) targetLine(value string) error {
+    89      p.hasTarget = true
+    90      if value == "/dev/null" {
+    91          p.deleted = true
+    92          return nil
+    93      }
+    94      path, err := targetPath(value)
+    95      if err != nil {
+    96          return fmt.Errorf("diff line %d: %w", p.lineNo, err)
+    97      }
+    98      p.current.Path = path
+    99      p.deleted = false
+   100      return nil
    101  }
    102
    103  func targetPath(value string) (string, error) {
+   104      path, _, _ := strings.Cut(value, "\t")
+   105      if strings.HasPrefix(value, `"`) {
+   106          quoted, err := strconv.QuotedPrefix(value)
+   107          if err == nil {
+   108              path, err = strconv.Unquote(quoted)
+   109          }
+   110          if err != nil {
+   111              return "", errors.New("malformed quoted path")
+   112          }
    113      }
+   114      path = strings.TrimPrefix(path, "b/")
+   115      if path == "" {
+   116          return "", errors.New("empty path")
+   117      }
+   118      return path, nil
    119  }
    120
    121  func (p *diffParser) hunkHeader(line string) error {
+   122      if !p.hasTarget {
+   123          return fmt.Errorf("diff line %d: hunk header comes before the file's +++ line", p.lineNo)
+   124      }
+   125      oldCount, newStart, newCount, ok := parseHunkHeader(line)
+   126      if !ok {
+   127          return fmt.Errorf("diff line %d: malformed hunk header", p.lineNo)
+   128      }
+   129      p.oldLeft, p.newLeft, p.newLine, p.hunkStart = oldCount, newCount, newStart, p.lineNo
+   130      return nil
    131  }
    132
    133  func parseHunkHeader(line string) (oldCount, newStart, newCount int, ok bool) {
+   134      ranges, found := strings.CutPrefix(line, "@@ -")
+   135      if found {
+   136          ranges, _, found = strings.Cut(ranges, " @@")
+   137      }
+   138      oldRange, newRange, split := strings.Cut(ranges, " +")
+   139      if !found || !split {
+   140          return 0, 0, 0, false
+   141      }
+   142      _, oldCount, oldOK := parseRange(oldRange)
+   143      newStart, newCount, newOK := parseRange(newRange)
+   144      if !oldOK || !newOK || (newCount > 0 && newStart == 0) || newCount > math.MaxInt32-newStart {
+   145          return 0, 0, 0, false
+   146      }
+   147      return oldCount, newStart, newCount, true
    148  }
    149
    150  func parseRange(text string) (start, count int, ok bool) {
+   151      startText, countText, hasCount := strings.Cut(text, ",")
+   152      start, ok = parseLineNumber(startText)
+   153      count = 1
+   154      if ok && hasCount {
+   155          count, ok = parseLineNumber(countText)
+   156      }
+   157      return start, count, ok
    158  }
    159
    160  func parseLineNumber(text string) (int, bool) {
+   161      n, err := strconv.ParseUint(text, 10, 31)
+   162      return int(n), err == nil
+   163  }
    164
    165  func (p *diffParser) hunkLine(line string) error {
+   166      kind := byte(' ')
+   167      if line != "" {
+   168          kind = line[0]
+   169      }
+   170      switch {
    171      case kind == ' ' && p.oldLeft > 0 && p.newLeft > 0:
+   172          p.oldLeft--
+   173          p.newLeft--
+   174          p.newLine++
    175      case kind == '+' && p.newLeft > 0:
+   176          if err := p.recordAdded(); err != nil {
+   177              return err
+   178          }
+   179          p.newLeft--
+   180          p.newLine++
    181      case kind == '-' && p.oldLeft > 0:
+   182          p.oldLeft--
+   183      case kind == '\\':
    184      default:
+   185          return fmt.Errorf("diff line %d: line does not fit the hunk at line %d", p.lineNo, p.hunkStart)
    186      }
+   187      return nil
    188  }
    189
    190  func (p *diffParser) recordAdded() error {
+   191      if p.deleted {
+   192          return nil
+   193      }
+   194      added := p.current.Added
+   195      if n := len(added); n > 0 && added[n-1] >= p.newLine {
+   196          return fmt.Errorf("diff line %d: hunk at line %d overlaps an earlier hunk", p.lineNo, p.hunkStart)
+   197      }
+   198      p.current.Added = append(added, p.newLine)
+   199      return nil
    200  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [repopath](README.md) / `repopath.go`

# `internal/repopath/repopath.go`

**100.0%** of statements covered: 152 of 152.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/repopath/repopath.go) at `2ce9a81`

## Uncovered lines

None.

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | added | 100.0% | [#62 feat\(sarif\): name files by their repository path](https://github.com/evansims/coverlint/pull/62) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package repopath
      2
      3  import (
      4      "strconv"
      5      "strings"
      6
      7      "github.com/evansims/coverlint/internal/lines"
      8  )
      9
     10  const (
     11      MaxModules     = 500
     12      MaxModuleBytes = 1 << 20
     13  )
     14
     15  type Module struct {
     16      Dir  string
     17      Path string
     18  }
     19
     20  type Entry struct {
     21      ReportPath string
     22      Kind       string
     23  }
     24
     25  type entryClass int
     26
     27  const (
     28      otherClass entryClass = iota
     29      goClass
     30      absoluteClass
     31  )
     32
     33  type normalised struct {
     34      path   string
     35      starts []int
     36      class  entryClass
     37  }
     38
     39  func (n normalised) dropped(j int) string {
+    40      return n.path[n.starts[j]:]
+    41  }
     42
     43  func (n normalised) segments() int {
+    44      return len(n.starts)
+    45  }
     46
     47  func ParseModule(gomod []byte) (string, bool) {
+    48      text := strings.TrimPrefix(string(gomod), "\ufeff")
+    49      inBlock, inOtherBlock := false, false
+    50      for line := range strings.Lines(text) {
+    51          line, _, _ = strings.Cut(line, "//")
+    52          line = strings.TrimSpace(line)
+    53          switch {
     54          case line == "":
+    55              continue
     56          case inBlock:
+    57              return modulePath(line)
     58          case inOtherBlock:
+    59              inOtherBlock = line != ")"
+    60              continue
     61          }
+    62          rest, ok := strings.CutPrefix(line, "module")
+    63          if !ok || rest != "" && !strings.ContainsAny(rest[:1], " \t(\"`") {
+    64              inOtherBlock = strings.HasSuffix(line, "(")
+    65              continue
     66          }
+    67          rest = strings.TrimSpace(rest)
+    68          if rest == "(" {
+    69              inBlock = true
+    70              continue
     71          }
+    72          return modulePath(rest)
     73      }
+    74      return "", false
     75  }
     76
     77  func modulePath(s string) (string, bool) {
+    78      if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, "`") {
+    79          unquoted, err := strconv.Unquote(s)
+    80          if err != nil {
+    81              return "", false
+    82          }
+    83          s = unquoted
     84      }
+    85      if fields := strings.Fields(s); len(fields) != 1 || fields[0] != s || s == ")" {
+    86          return "", false
+    87      }
+    88      return s, true
     89  }
     90
     91  type mapper struct {
     92      exact    map[string]bool
     93      byModule map[string][]string
     94      base     string
     95      roots    [3][]string
     96  }
     97
     98  func MapPaths(entries []Entry, workDir string, tree []string, modules []Module) []string {
+    99      out := MapPathsShared(entries, workDir, tree, modules)
+   100      claims := make(map[string]int, len(out))
+   101      for _, p := range out {
+   102          if p != "" {
+   103              claims[p]++
+   104          }
    105      }
+   106      for i, p := range out {
+   107          if claims[p] > 1 {
+   108              out[i] = ""
+   109          }
    110      }
+   111      return out
    112  }
    113
    114  func MapPathsShared(entries []Entry, workDir string, tree []string, modules []Module) []string {
+   115      m := mapper{exact: make(map[string]bool, len(tree)), byModule: make(map[string][]string)}
+   116      for _, p := range tree {
+   117          if p != "" {
+   118              m.exact[p] = true
+   119          }
    120      }
+   121      for _, mod := range modules {
+   122          m.byModule[mod.Path] = append(m.byModule[mod.Path], mod.Dir)
+   123      }
+   124      if n, ok := normalise(workDir); ok {
+   125          m.base = n.path
+   126      }
    127
+   128      norms := make([]normalised, len(entries))
+   129      valid := make([]bool, len(entries))
+   130      var seen [3]bool
+   131      for i, e := range entries {
+   132          norms[i], valid[i] = normalise(e.ReportPath)
+   133          if !valid[i] {
+   134              continue
    135          }
+   136          norms[i].class = classOf(e)
+   137          class := norms[i].class
+   138          dir := strings.Split(norms[i].path, "/")
+   139          dir = dir[:len(dir)-1]
+   140          if !seen[class] {
+   141              m.roots[class], seen[class] = dir, true
+   142          }
+   143          m.roots[class] = m.roots[class][:commonPrefix(m.roots[class], dir)]
    144      }
    145
+   146      out := make([]string, len(entries))
+   147      pending := make(map[string][]int)
+   148      for i, e := range entries {
+   149          if !valid[i] {
+   150              continue
    151          }
+   152          var decided bool
+   153          if out[i], decided = m.match(e, norms[i]); !decided {
+   154              pending[norms[i].path] = append(pending[norms[i].path], i)
+   155          }
    156      }
+   157      for ending, owner := range endingOwners(m.exact, pending) {
+   158          if owner != "" {
+   159              for _, i := range pending[ending] {
+   160                  out[i] = owner
+   161              }
    162          }
    163      }
+   164      return out
    165  }
    166
    167  func (m mapper) match(e Entry, n normalised) (string, bool) {
+   168      if e.Kind == lines.KindGo {
+   169          if p, owned := m.moduleMatch(n); owned {
+   170              return p, true
+   171          }
    172      }
+   173      if m.exact[n.path] {
+   174          return n.path, true
+   175      }
+   176      if m.base != "" && !isAbsolute(e.ReportPath) && m.exact[m.base+"/"+n.path] {
+   177          return m.base + "/" + n.path, true
+   178      }
+   179      if e.Kind == "" {
+   180          if p, owned := m.moduleMatch(n); owned {
+   181              return p, true
+   182          }
    183      }
+   184      p := m.commonRoot(n)
+   185      return p, p != ""
    186  }
    187
    188  func (m mapper) moduleMatch(n normalised) (string, bool) {
+   189      for k := n.segments() - 1; k >= 1; k-- {
+   190          dirs, ok := m.byModule[n.path[:n.starts[k]-1]]
+   191          if !ok {
+   192              continue
    193          }
+   194          rest, found := n.dropped(k), ""
+   195          for _, dir := range dirs {
+   196              candidate := rest
+   197              if dir != "" {
+   198                  candidate = dir + "/" + rest
+   199              }
+   200              if !m.exact[candidate] || candidate == found {
+   201                  continue
    202              }
+   203              if found != "" {
+   204                  return "", true
+   205              }
+   206              found = candidate
    207          }
+   208          return found, true
    209      }
+   210      return "", false
    211  }
    212
    213  func (m mapper) commonRoot(n normalised) string {
+   214      limit := len(m.roots[n.class])
+   215      if n.class != otherClass && limit == 0 {
+   216          limit = n.segments() - 1
+   217      }
+   218      for j := 1; j <= limit; j++ {
+   219          if p := n.dropped(j); m.exact[p] {
+   220              return p
+   221          }
    222      }
+   223      return ""
    224  }
    225
    226  func endingOwners(exact map[string]bool, pending map[string][]int) map[string]string {
+   227      owners := make(map[string]string, len(pending))
+   228      if len(pending) == 0 {
+   229          return owners
+   230      }
+   231      for p := range exact {
+   232          for i := strings.IndexByte(p, '/'); i >= 0; {
+   233              ending := p[i+1:]
+   234              if _, wanted := pending[ending]; wanted {
+   235                  if _, taken := owners[ending]; taken {
+   236                      owners[ending] = ""
+   237                  } else {
+   238                      owners[ending] = p
+   239                  }
    240              }
+   241              next := strings.IndexByte(ending, '/')
+   242              if next < 0 {
+   243                  break
    244              }
+   245              i += next + 1
    246          }
    247      }
+   248      return owners
    249  }
    250
    251  func normalise(p string) (normalised, bool) {
+   252      p = strings.ReplaceAll(p, `\`, "/")
+   253      p = strings.TrimPrefix(p, driveLetter(p))
+   254      for strings.HasPrefix(p, "./") {
+   255          p = p[2:]
+   256      }
+   257      var segs []string
+   258      for _, segment := range strings.Split(p, "/") {
+   259          switch segment {
    260          case "":
+   261              continue
    262          case ".", "..":
+   263              return normalised{}, false
    264          }
+   265          segs = append(segs, segment)
    266      }
+   267      if len(segs) == 0 {
+   268          return normalised{}, false
+   269      }
+   270      n := normalised{path: strings.Join(segs, "/"), starts: make([]int, len(segs))}
+   271      for j := 1; j < len(segs); j++ {
+   272          n.starts[j] = n.starts[j-1] + len(segs[j-1]) + 1
+   273      }
+   274      return n, true
    275  }
    276
    277  func classOf(e Entry) entryClass {
+   278      switch {
    279      case e.Kind == lines.KindGo:
+   280          return goClass
    281      case isAbsolute(e.ReportPath):
+   282          return absoluteClass
    283      default:
+   284          return otherClass
    285      }
    286  }
    287
    288  func commonPrefix(a, b []string) int {
+   289      n := 0
+   290      for n < len(a) && n < len(b) && a[n] == b[n] {
+   291          n++
+   292      }
+   293      return n
    294  }
    295
    296  func isAbsolute(path string) bool {
+   297      return driveLetter(path) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
+   298  }
    299
    300  func driveLetter(path string) string {
+   301      if len(path) >= 2 && path[1] == ':' && ('a' <= path[0]|0x20 && path[0]|0x20 <= 'z') {
+   302          return path[:2]
+   303      }
+   304      return ""
    305  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

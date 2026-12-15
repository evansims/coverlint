[evansims/coverlint](../../../README.md) / [internal](../README.md) / [report](README.md) / `mapping.go`

# `internal/report/mapping.go`

**100.0%** of statements covered: 150 of 150.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/report/mapping.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package report
      2
      3  import (
      4      "strconv"
      5      "strings"
      6
      7      "github.com/evansims/coverlint/internal/lines"
      8  )
      9
     10  type Module struct {
     11      Dir  string
     12      Path string
     13  }
     14
     15  type Entry struct {
     16      ReportPath string
     17      Kind       string
     18  }
     19
     20  type entryClass int
     21
     22  const (
     23      otherClass entryClass = iota
     24      goClass
     25      absoluteClass
     26  )
     27
     28  type normalised struct {
     29      path   string
     30      starts []int
     31      class  entryClass
     32  }
     33
     34  func (n normalised) dropped(j int) string {
+    35      return n.path[n.starts[j]:]
+    36  }
     37
     38  func (n normalised) segments() int {
+    39      return len(n.starts)
+    40  }
     41
     42  func ParseModule(gomod []byte) (string, bool) {
+    43      text := strings.TrimPrefix(string(gomod), "\ufeff")
+    44      inBlock, inOtherBlock := false, false
+    45      for line := range strings.Lines(text) {
+    46          line, _, _ = strings.Cut(line, "//")
+    47          line = strings.TrimSpace(line)
+    48          switch {
     49          case line == "":
+    50              continue
     51          case inBlock:
+    52              return modulePath(line)
     53          case inOtherBlock:
+    54              inOtherBlock = line != ")"
+    55              continue
     56          }
+    57          rest, ok := strings.CutPrefix(line, "module")
+    58          if !ok || rest != "" && !strings.ContainsAny(rest[:1], " \t(\"`") {
+    59              inOtherBlock = strings.HasSuffix(line, "(")
+    60              continue
     61          }
+    62          rest = strings.TrimSpace(rest)
+    63          if rest == "(" {
+    64              inBlock = true
+    65              continue
     66          }
+    67          return modulePath(rest)
     68      }
+    69      return "", false
     70  }
     71
     72  func modulePath(s string) (string, bool) {
+    73      if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, "`") {
+    74          unquoted, err := strconv.Unquote(s)
+    75          if err != nil {
+    76              return "", false
+    77          }
+    78          s = unquoted
     79      }
+    80      if fields := strings.Fields(s); len(fields) != 1 || fields[0] != s || s == ")" {
+    81          return "", false
+    82      }
+    83      return s, true
     84  }
     85
     86  type mapper struct {
     87      exact    map[string]bool
     88      byModule map[string][]string
     89      base     string
     90      roots    [3][]string
     91  }
     92
     93  func MapPaths(entries []Entry, workDir string, tree []string, modules []Module) []string {
+    94      m := mapper{exact: make(map[string]bool, len(tree)), byModule: make(map[string][]string)}
+    95      for _, p := range tree {
+    96          if p != "" {
+    97              m.exact[p] = true
+    98          }
     99      }
+   100      for _, mod := range modules {
+   101          m.byModule[mod.Path] = append(m.byModule[mod.Path], mod.Dir)
+   102      }
+   103      if n, ok := normalise(workDir); ok {
+   104          m.base = n.path
+   105      }
    106
+   107      norms := make([]normalised, len(entries))
+   108      valid := make([]bool, len(entries))
+   109      var seen [3]bool
+   110      for i, e := range entries {
+   111          norms[i], valid[i] = normalise(e.ReportPath)
+   112          if !valid[i] {
+   113              continue
    114          }
+   115          norms[i].class = classOf(e)
+   116          class := norms[i].class
+   117          dir := strings.Split(norms[i].path, "/")
+   118          dir = dir[:len(dir)-1]
+   119          if !seen[class] {
+   120              m.roots[class], seen[class] = dir, true
+   121          }
+   122          m.roots[class] = m.roots[class][:commonPrefix(m.roots[class], dir)]
    123      }
    124
+   125      out := make([]string, len(entries))
+   126      pending := make(map[string][]int)
+   127      for i, e := range entries {
+   128          if !valid[i] {
+   129              continue
    130          }
+   131          var decided bool
+   132          if out[i], decided = m.match(e, norms[i]); !decided {
+   133              pending[norms[i].path] = append(pending[norms[i].path], i)
+   134          }
    135      }
+   136      for ending, owner := range endingOwners(m.exact, pending) {
+   137          if owner != "" {
+   138              for _, i := range pending[ending] {
+   139                  out[i] = owner
+   140              }
    141          }
    142      }
    143
+   144      claims := make(map[string]int, len(out))
+   145      for _, p := range out {
+   146          if p != "" {
+   147              claims[p]++
+   148          }
    149      }
+   150      for i, p := range out {
+   151          if claims[p] > 1 {
+   152              out[i] = ""
+   153          }
    154      }
+   155      return out
    156  }
    157
    158  func (m mapper) match(e Entry, n normalised) (string, bool) {
+   159      if e.Kind == lines.KindGo {
+   160          if p, owned := m.moduleMatch(n); owned {
+   161              return p, true
+   162          }
    163      }
+   164      if m.exact[n.path] {
+   165          return n.path, true
+   166      }
+   167      if m.base != "" && !isAbsolute(e.ReportPath) && m.exact[m.base+"/"+n.path] {
+   168          return m.base + "/" + n.path, true
+   169      }
+   170      if e.Kind == "" {
+   171          if p, owned := m.moduleMatch(n); owned {
+   172              return p, true
+   173          }
    174      }
+   175      p := m.commonRoot(n)
+   176      return p, p != ""
    177  }
    178
    179  func (m mapper) moduleMatch(n normalised) (string, bool) {
+   180      for k := n.segments() - 1; k >= 1; k-- {
+   181          dirs, ok := m.byModule[n.path[:n.starts[k]-1]]
+   182          if !ok {
+   183              continue
    184          }
+   185          rest, found := n.dropped(k), ""
+   186          for _, dir := range dirs {
+   187              candidate := rest
+   188              if dir != "" {
+   189                  candidate = dir + "/" + rest
+   190              }
+   191              if !m.exact[candidate] || candidate == found {
+   192                  continue
    193              }
+   194              if found != "" {
+   195                  return "", true
+   196              }
+   197              found = candidate
    198          }
+   199          return found, true
    200      }
+   201      return "", false
    202  }
    203
    204  func (m mapper) commonRoot(n normalised) string {
+   205      limit := len(m.roots[n.class])
+   206      if n.class != otherClass && limit == 0 {
+   207          limit = n.segments() - 1
+   208      }
+   209      for j := 1; j <= limit; j++ {
+   210          if p := n.dropped(j); m.exact[p] {
+   211              return p
+   212          }
    213      }
+   214      return ""
    215  }
    216
    217  func endingOwners(exact map[string]bool, pending map[string][]int) map[string]string {
+   218      owners := make(map[string]string, len(pending))
+   219      if len(pending) == 0 {
+   220          return owners
+   221      }
+   222      for p := range exact {
+   223          for i := strings.IndexByte(p, '/'); i >= 0; {
+   224              ending := p[i+1:]
+   225              if _, wanted := pending[ending]; wanted {
+   226                  if _, taken := owners[ending]; taken {
+   227                      owners[ending] = ""
+   228                  } else {
+   229                      owners[ending] = p
+   230                  }
    231              }
+   232              next := strings.IndexByte(ending, '/')
+   233              if next < 0 {
+   234                  break
    235              }
+   236              i += next + 1
    237          }
    238      }
+   239      return owners
    240  }
    241
    242  func normalise(p string) (normalised, bool) {
+   243      p = strings.ReplaceAll(p, `\`, "/")
+   244      p = strings.TrimPrefix(p, driveLetter(p))
+   245      for strings.HasPrefix(p, "./") {
+   246          p = p[2:]
+   247      }
+   248      var segs []string
+   249      for _, segment := range strings.Split(p, "/") {
+   250          switch segment {
    251          case "":
+   252              continue
    253          case ".", "..":
+   254              return normalised{}, false
    255          }
+   256          segs = append(segs, segment)
    257      }
+   258      if len(segs) == 0 {
+   259          return normalised{}, false
+   260      }
+   261      n := normalised{path: strings.Join(segs, "/"), starts: make([]int, len(segs))}
+   262      for j := 1; j < len(segs); j++ {
+   263          n.starts[j] = n.starts[j-1] + len(segs[j-1]) + 1
+   264      }
+   265      return n, true
    266  }
    267
    268  func classOf(e Entry) entryClass {
+   269      switch {
    270      case e.Kind == lines.KindGo:
+   271          return goClass
    272      case isAbsolute(e.ReportPath):
+   273          return absoluteClass
    274      default:
+   275          return otherClass
    276      }
    277  }
    278
    279  func commonPrefix(a, b []string) int {
+   280      n := 0
+   281      for n < len(a) && n < len(b) && a[n] == b[n] {
+   282          n++
+   283      }
+   284      return n
    285  }
    286
    287  func isAbsolute(path string) bool {
+   288      return driveLetter(path) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
+   289  }
    290
    291  func driveLetter(path string) string {
+   292      if len(path) >= 2 && path[1] == ':' && ('a' <= path[0]|0x20 && path[0]|0x20 <= 'z') {
+   293          return path[:2]
+   294      }
+   295      return ""
    296  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

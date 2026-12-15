[evansims/coverlint](../../../README.md) / [internal](../README.md) / [patch](README.md) / `patch.go`

# `internal/patch/patch.go`

**100.0%** of statements covered: 154 of 154.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/patch/patch.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package patch
      2
      3  import (
      4      "math"
      5      "slices"
      6      "strings"
      7  )
      8
      9  type Block struct {
     10      Start, End int
     11      Count      int64
     12  }
     13
     14  type FileCoverage struct {
     15      Path   string
     16      Lines  map[int]int64
     17      Blocks []Block
     18  }
     19
     20  type FileResult struct {
     21      Path       string   `json:"path"`
     22      ReportPath string   `json:"report_path"`
     23      Covered    int      `json:"covered"`
     24      Total      int      `json:"total"`
     25      Uncovered  [][2]int `json:"uncovered"`
     26  }
     27
     28  type Result struct {
     29      Covered   int          `json:"covered"`
     30      Total     int          `json:"total"`
     31      Percent   float64      `json:"percent"`
     32      Files     []FileResult `json:"files"`
     33      Ambiguous []string     `json:"ambiguous,omitempty"`
     34  }
     35
     36  type lineState int8
     37
     38  const (
     39      noData lineState = iota
     40      notCovered
     41      covered
     42  )
     43
     44  type claim struct {
     45      diff  int
     46      score int
     47  }
     48
     49  type scored struct {
     50      file      int
     51      candidate []string
     52  }
     53
     54  type candidate struct {
     55      path  []string
     56      reach int
     57  }
     58
     59  type entryKind int
     60
     61  const (
     62      relativeEntry entryKind = iota
     63      goProfileEntry
     64      absoluteEntry
     65  )
     66
     67  func Compute(diff []FileDiff, files []FileCoverage, workDir string) Result {
+    68      matches, ambiguous := match(diff, files, workDir)
+    69      result := Result{Files: []FileResult{}, Ambiguous: ambiguous}
+    70      for i, d := range diff {
+    71          f, ok := matches[i]
+    72          if !ok {
+    73              continue
     74          }
+    75          file := classify(d, &files[f])
+    76          if file.Total == 0 {
+    77              continue
     78          }
+    79          result.Covered += file.Covered
+    80          result.Total += file.Total
+    81          result.Files = append(result.Files, file)
     82      }
+    83      slices.SortFunc(result.Files, func(a, b FileResult) int { return strings.Compare(a.Path, b.Path) })
+    84      result.Percent = percent(result.Covered, result.Total)
+    85      return result
     86  }
     87
     88  func percent(covered, total int) float64 {
+    89      if total == 0 {
+    90          return 100
+    91      }
+    92      return math.Round(float64(covered)*1000/float64(total)) / 10
     93  }
     94
     95  func classify(d FileDiff, file *FileCoverage) FileResult {
+    96      lines := slices.Compact(slices.Sorted(slices.Values(d.Added)))
+    97      states := make([]lineState, len(lines))
+    98      for i, n := range lines {
+    99          if count, ok := file.Lines[n]; ok {
+   100              states[i] = notCovered
+   101              if count > 0 {
+   102                  states[i] = covered
+   103              }
    104          }
    105      }
+   106      for _, b := range file.Blocks {
+   107          i, _ := slices.BinarySearch(lines, b.Start)
+   108          for ; i < len(lines) && lines[i] <= b.End; i++ {
+   109              if b.Count > 0 {
+   110                  states[i] = covered
+   111              } else if states[i] == noData {
+   112                  states[i] = notCovered
+   113              }
    114          }
    115      }
+   116      result := FileResult{Path: d.Path, ReportPath: file.Path, Uncovered: [][2]int{}}
+   117      for i, state := range states {
+   118          switch state {
    119          case covered:
+   120              result.Covered++
    121          case notCovered:
+   122              result.Uncovered = appendToRuns(result.Uncovered, lines[i])
    123          }
+   124          if state != noData {
+   125              result.Total++
+   126          }
    127      }
+   128      return result
    129  }
    130
    131  func appendToRuns(runs [][2]int, n int) [][2]int {
+   132      if last := len(runs) - 1; last >= 0 && runs[last][1]+1 == n {
+   133          runs[last][1] = n
+   134          return runs
+   135      }
+   136      return append(runs, [2]int{n, n})
    137  }
    138
    139  func match(diff []FileDiff, files []FileCoverage, workDir string) (map[int]int, []string) {
+   140      base := segments(workDir)
+   141      owns := make([][]string, len(files))
+   142      var roots [3][]string
+   143      var seen [3]bool
+   144      for i, f := range files {
+   145          owns[i] = segments(f.Path)
+   146          if len(owns[i]) == 0 {
+   147              continue
    148          }
+   149          k, dir := kindOf(f), owns[i][:len(owns[i])-1]
+   150          if !seen[k] {
+   151              roots[k], seen[k] = dir, true
+   152          }
+   153          roots[k] = roots[k][:commonPrefix(roots[k], dir)]
    154      }
+   155      candidates := make([][]candidate, len(files))
+   156      byName := make(map[string][]int)
+   157      for i, f := range files {
+   158          own := owns[i]
+   159          if len(own) == 0 {
+   160              continue
    161          }
+   162          k := kindOf(f)
+   163          reach := len(roots[k])
+   164          if k != relativeEntry && reach == 0 {
+   165              reach = len(own)
+   166          }
+   167          candidates[i] = []candidate{{path: own, reach: reach}}
+   168          if len(base) > 0 && !isAbsolute(f.Path) {
+   169              candidates[i] = append(candidates[i], candidate{path: append(slices.Clip(base), own...), reach: len(base) + reach})
+   170          }
+   171          name := own[len(own)-1]
+   172          byName[name] = append(byName[name], i)
    173      }
    174
+   175      ambiguous := make(map[int]bool)
+   176      claims := make(map[int][]claim)
+   177      for i, d := range diff {
+   178          changed := segments(d.Path)
+   179          if len(changed) == 0 {
+   180              continue
    181          }
+   182          best := 0
+   183          var top []scored
+   184          for _, f := range byName[changed[len(changed)-1]] {
+   185              score, candidate := entryScore(changed, candidates[f])
+   186              switch {
    187              case score > best:
+   188                  best, top = score, []scored{{file: f, candidate: candidate}}
    189              case score == best && score > 0:
+   190                  top = append(top, scored{file: f, candidate: candidate})
    191              }
    192          }
+   193          if len(top) == 0 {
+   194              continue
    195          }
+   196          if f, ok := breakTie(changed, top); ok {
+   197              claims[f] = append(claims[f], claim{diff: i, score: best})
+   198          } else {
+   199              ambiguous[i] = true
+   200          }
    201      }
    202
+   203      matches := make(map[int]int)
+   204      for f, fileClaims := range claims {
+   205          top := slices.MaxFunc(fileClaims, func(a, b claim) int { return a.score - b.score }).score
+   206          var winners []int
+   207          for _, c := range fileClaims {
+   208              if c.score == top {
+   209                  winners = append(winners, c.diff)
+   210              }
    211          }
+   212          if len(winners) == 1 {
+   213              matches[winners[0]] = f
+   214              continue
    215          }
+   216          for _, i := range winners {
+   217              ambiguous[i] = true
+   218          }
    219      }
    220
+   221      var paths []string
+   222      for i := range ambiguous {
+   223          paths = append(paths, diff[i].Path)
+   224      }
+   225      slices.Sort(paths)
+   226      return matches, slices.Compact(paths)
    227  }
    228
    229  func kindOf(f FileCoverage) entryKind {
+   230      switch {
    231      case len(f.Blocks) > 0:
+   232          return goProfileEntry
    233      case isAbsolute(f.Path):
+   234          return absoluteEntry
    235      default:
+   236          return relativeEntry
    237      }
    238  }
    239
    240  func entryScore(changed []string, candidates []candidate) (int, []string) {
+   241      best, bestCandidate := 0, []string(nil)
+   242      for _, c := range candidates {
+   243          if score := suffixScore(changed, c); score > best {
+   244              best, bestCandidate = score, c.path
+   245          }
    246      }
+   247      return best, bestCandidate
    248  }
    249
    250  func breakTie(changed []string, tied []scored) (int, bool) {
+   251      if len(tied) == 1 {
+   252          return tied[0].file, true
+   253      }
+   254      leading := make([][]string, len(tied))
+   255      for i, t := range tied {
+   256          leading[i] = t.candidate[:max(0, len(t.candidate)-len(changed))]
+   257      }
+   258      common := len(leading[0])
+   259      for _, l := range leading[1:] {
+   260          common = min(common, commonPrefix(leading[0], l))
+   261      }
+   262      winner := -1
+   263      for i, t := range tied {
+   264          if len(leading[i]) == common {
+   265              if winner >= 0 {
+   266                  return 0, false
+   267              }
+   268              winner = t.file
    269          }
    270      }
+   271      return winner, winner >= 0
    272  }
    273
    274  func commonPrefix(a, b []string) int {
+   275      n := 0
+   276      for n < len(a) && n < len(b) && a[n] == b[n] {
+   277          n++
+   278      }
+   279      return n
    280  }
    281
    282  func suffixScore(changed []string, c candidate) int {
+   283      a, b := c.path, changed
+   284      if len(a) > len(b) {
+   285          if len(a)-len(b) > c.reach {
+   286              return 0
+   287          }
+   288          a, b = b, a
    289      }
+   290      if slices.Equal(a, b[len(b)-len(a):]) {
+   291          return len(a)
+   292      }
+   293      return 0
    294  }
    295
    296  func segments(path string) []string {
+   297      path = strings.TrimPrefix(strings.ReplaceAll(path, `\`, "/"), driveLetter(path))
+   298      var out []string
+   299      for _, segment := range strings.Split(path, "/") {
+   300          if segment != "" && segment != "." {
+   301              out = append(out, segment)
+   302          }
    303      }
+   304      return out
    305  }
    306
    307  func isAbsolute(path string) bool {
+   308      return driveLetter(path) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
+   309  }
    310
    311  func driveLetter(path string) string {
+   312      if len(path) >= 2 && path[1] == ':' && ('a' <= path[0]|0x20 && path[0]|0x20 <= 'z') {
+   313          return path[:2]
+   314      }
+   315      return ""
    316  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

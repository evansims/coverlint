[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_cobertura.go`

# `internal/coverage/parse_cobertura.go`

**100.0%** of statements covered: 103 of 103.

[View on GitHub](https://github.com/evansims/coverlint/blob/3b69b1e7729546ff2a3020c0e293f885e8094a13/internal/coverage/parse_cobertura.go) at `3b69b1e`

## Uncovered lines

None.

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | no change | 100.0% | [#61 fix: merge overlapping JaCoCo and Cobertura branches](https://github.com/evansims/coverlint/pull/61) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "encoding/xml"
      5      "fmt"
      6      "strconv"
      7      "strings"
      8  )
      9
     10  type coberturaCoverage struct {
     11      XMLName         xml.Name          `xml:"coverage"`
     12      LinesCovered    int64             `xml:"lines-covered,attr"`
     13      LinesValid      int64             `xml:"lines-valid,attr"`
     14      BranchesCovered int64             `xml:"branches-covered,attr"`
     15      BranchesValid   int64             `xml:"branches-valid,attr"`
     16      Packages        []coberturaPackge `xml:"packages>package"`
     17  }
     18
     19  type coberturaPackge struct {
     20      Classes []coberturaClass `xml:"classes>class"`
     21  }
     22
     23  type coberturaClass struct {
     24      Filename string            `xml:"filename,attr"`
     25      Methods  []coberturaMethod `xml:"methods>method"`
     26      Lines    []coberturaLine   `xml:"lines>line"`
     27  }
     28
     29  type coberturaMethod struct {
     30      Name  string          `xml:"name,attr"`
     31      Lines []coberturaLine `xml:"lines>line"`
     32  }
     33
     34  type coberturaLine struct {
     35      Number            int64  `xml:"number,attr"`
     36      Hits              int64  `xml:"hits,attr"`
     37      ConditionCoverage string `xml:"condition-coverage,attr"`
     38  }
     39
     40  func coberturaConditions(conditionCoverage string) (covered, total int64, ok bool) {
+    41      open := strings.LastIndexByte(conditionCoverage, '(')
+    42      if open < 0 || !strings.HasSuffix(conditionCoverage, ")") {
+    43          return 0, 0, false
+    44      }
+    45      coveredText, totalText, found := strings.Cut(conditionCoverage[open+1:len(conditionCoverage)-1], "/")
+    46      if !found {
+    47          return 0, 0, false
+    48      }
+    49      covered, err := strconv.ParseInt(coveredText, 10, 64)
+    50      if err != nil {
+    51          return 0, 0, false
+    52      }
+    53      total, err = strconv.ParseInt(totalText, 10, 64)
+    54      if err != nil || total <= 0 || covered < 0 || covered > total {
+    55          return 0, 0, false
+    56      }
+    57      return covered, total, true
     58  }
     59
     60  type coberturaLineKey struct {
     61      file string
     62      line int
     63  }
     64
     65  type coberturaBranchSlots struct {
     66      perLine    map[coberturaLineKey]int64
     67      perFile    map[string]int64
     68      inReport   int64
     69      overBudget bool
     70  }
     71
     72  func (s *coberturaBranchSlots) record(detail *FileLineDetail, file string, line coberturaLine) {
+    73      if s.overBudget {
+    74          return
+    75      }
+    76      covered, total, ok := coberturaConditions(line.ConditionCoverage)
+    77      if !ok {
+    78          return
+    79      }
+    80      key := coberturaLineKey{file: file, line: int(line.Number)}
+    81      added := max(0, total-s.perLine[key])
+    82      budget := min(maxJacocoCounterExpansion-s.perFile[file], maxJacocoReportExpansion-s.inReport)
+    83      if added > budget {
+    84          s.overBudget = true
+    85          return
+    86      }
+    87      s.perLine[key] += added
+    88      s.perFile[file] += added
+    89      s.inReport += added
+    90      prefix := strconv.Itoa(key.line) + ":"
+    91      for i := int64(0); i < total; i++ {
+    92          var hit int64
+    93          if i < covered {
+    94              hit = 1
+    95          }
+    96          slot := prefix + strconv.FormatInt(i, 10)
+    97          if prev, exists := detail.Branches[slot]; !exists || hit > prev {
+    98              detail.Branches[slot] = hit
+    99          }
    100      }
    101  }
    102
    103  func parseCobertura(data []byte) (*CoverageResult, error) {
+   104      if err := rejectXMLEntities(data); err != nil {
+   105          return nil, err
+   106      }
    107
+   108      var cov coberturaCoverage
+   109      if err := xml.Unmarshal(data, &cov); err != nil {
+   110          return nil, fmt.Errorf("parsing cobertura XML: %w", err)
+   111      }
    112
+   113      if cov.LinesValid == 0 {
+   114          return nil, fmt.Errorf("cobertura: no line data found (is this a valid cobertura report?)")
+   115      }
    116
+   117      if err := validateMetrics("cobertura", "",
+   118          &Metric{Hit: cov.LinesCovered, Total: cov.LinesValid},
+   119          &Metric{Hit: cov.BranchesCovered, Total: cov.BranchesValid},
+   120          nil,
+   121      ); err != nil {
+   122          return nil, err
+   123      }
    124
+   125      fileDetails := map[string]*FileLineDetail{}
+   126      slots := &coberturaBranchSlots{
+   127          perLine: map[coberturaLineKey]int64{},
+   128          perFile: map[string]int64{},
+   129      }
    130
+   131      for _, pkg := range cov.Packages {
+   132          for _, cls := range pkg.Classes {
+   133              detail, ok := fileDetails[cls.Filename]
+   134              if !ok {
+   135                  detail = &FileLineDetail{
+   136                      Lines:     map[int]int64{},
+   137                      Branches:  map[string]int64{},
+   138                      Functions: map[string]int64{},
+   139                  }
+   140                  fileDetails[cls.Filename] = detail
+   141              }
    142
    143              // Track lines from class-level line elements
+   144              for _, line := range cls.Lines {
+   145                  lineNum := int(line.Number)
+   146                  if line.Hits > detail.Lines[lineNum] {
+   147                      detail.Lines[lineNum] = line.Hits
+   148                  }
+   149                  slots.record(detail, cls.Filename, line)
    150              }
    151
    152              // Track methods and their lines
+   153              for _, method := range cls.Methods {
+   154                  var methodHit bool
+   155                  for _, line := range method.Lines {
+   156                      lineNum := int(line.Number)
+   157                      if line.Hits > detail.Lines[lineNum] {
+   158                          detail.Lines[lineNum] = line.Hits
+   159                      }
+   160                      slots.record(detail, cls.Filename, line)
+   161                      if line.Hits > 0 {
+   162                          methodHit = true
+   163                      }
    164                  }
    165                  // Use class+method as key to handle same method name in different classes
+   166                  funcKey := cls.Filename + ":" + method.Name
+   167                  if methodHit {
+   168                      detail.Functions[funcKey] = 1
+   169                  } else if _, exists := detail.Functions[funcKey]; !exists {
+   170                      detail.Functions[funcKey] = 0
+   171                  }
    172              }
    173          }
    174      }
    175
+   176      if slots.overBudget {
+   177          for _, detail := range fileDetails {
+   178              detail.Branches = map[string]int64{}
+   179          }
    180      }
    181
    182      // If parsers populated line-level detail, use it for summary.
    183      // But Cobertura also provides top-level summary attributes which
    184      // may account for lines not in <class> elements (e.g., Python coverage.py
    185      // doesn't emit <method> elements). Use the top-level summary for
    186      // Line/Branch metrics, and compute Function from detail.
+   187      result := &CoverageResult{
+   188          Line:        &Metric{Hit: cov.LinesCovered, Total: cov.LinesValid},
+   189          FileDetails: fileDetails,
+   190      }
    191
+   192      if cov.BranchesValid > 0 {
+   193          result.Branch = &Metric{Hit: cov.BranchesCovered, Total: cov.BranchesValid}
+   194      }
    195
    196      // Compute function coverage from detail
+   197      var totalFuncs, coveredFuncs int64
+   198      for _, detail := range fileDetails {
+   199          for _, count := range detail.Functions {
+   200              totalFuncs++
+   201              if count > 0 {
+   202                  coveredFuncs++
+   203              }
    204          }
    205      }
+   206      if totalFuncs > 0 {
+   207          result.Function = &Metric{Hit: coveredFuncs, Total: totalFuncs}
+   208      }
    209
    210      // Compute per-file summaries for suggestions
+   211      for path, detail := range fileDetails {
+   212          fc := FileCoverage{Path: path}
+   213          if len(detail.Lines) > 0 {
+   214              var hit, total int64
+   215              for _, count := range detail.Lines {
+   216                  total++
+   217                  if count > 0 {
+   218                      hit++
+   219                  }
    220              }
+   221              fc.Line = &Metric{Hit: hit, Total: total}
    222          }
+   223          if len(detail.Functions) > 0 {
+   224              var hit, total int64
+   225              for _, count := range detail.Functions {
+   226                  total++
+   227                  if count > 0 {
+   228                      hit++
+   229                  }
    230              }
+   231              fc.Function = &Metric{Hit: hit, Total: total}
    232          }
+   233          result.Files = append(result.Files, fc)
    234      }
    235
+   236      return result, nil
    237  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

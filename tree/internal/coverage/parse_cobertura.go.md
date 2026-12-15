[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_cobertura.go`

# `internal/coverage/parse_cobertura.go`

**100.0%** of statements covered: 62 of 62.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/parse_cobertura.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "encoding/xml"
      5      "fmt"
      6  )
      7
      8  type coberturaCoverage struct {
      9      XMLName         xml.Name          `xml:"coverage"`
     10      LinesCovered    int64             `xml:"lines-covered,attr"`
     11      LinesValid      int64             `xml:"lines-valid,attr"`
     12      BranchesCovered int64             `xml:"branches-covered,attr"`
     13      BranchesValid   int64             `xml:"branches-valid,attr"`
     14      Packages        []coberturaPackge `xml:"packages>package"`
     15  }
     16
     17  type coberturaPackge struct {
     18      Classes []coberturaClass `xml:"classes>class"`
     19  }
     20
     21  type coberturaClass struct {
     22      Filename string            `xml:"filename,attr"`
     23      Methods  []coberturaMethod `xml:"methods>method"`
     24      Lines    []coberturaLine   `xml:"lines>line"`
     25  }
     26
     27  type coberturaMethod struct {
     28      Name  string          `xml:"name,attr"`
     29      Lines []coberturaLine `xml:"lines>line"`
     30  }
     31
     32  type coberturaLine struct {
     33      Number int64 `xml:"number,attr"`
     34      Hits   int64 `xml:"hits,attr"`
     35  }
     36
     37  func parseCobertura(data []byte) (*CoverageResult, error) {
+    38      if err := rejectXMLEntities(data); err != nil {
+    39          return nil, err
+    40      }
     41
+    42      var cov coberturaCoverage
+    43      if err := xml.Unmarshal(data, &cov); err != nil {
+    44          return nil, fmt.Errorf("parsing cobertura XML: %w", err)
+    45      }
     46
+    47      if cov.LinesValid == 0 {
+    48          return nil, fmt.Errorf("cobertura: no line data found (is this a valid cobertura report?)")
+    49      }
     50
+    51      if err := validateMetrics("cobertura", "",
+    52          &Metric{Hit: cov.LinesCovered, Total: cov.LinesValid},
+    53          &Metric{Hit: cov.BranchesCovered, Total: cov.BranchesValid},
+    54          nil,
+    55      ); err != nil {
+    56          return nil, err
+    57      }
     58
+    59      fileDetails := map[string]*FileLineDetail{}
+    60
+    61      for _, pkg := range cov.Packages {
+    62          for _, cls := range pkg.Classes {
+    63              detail, ok := fileDetails[cls.Filename]
+    64              if !ok {
+    65                  detail = &FileLineDetail{
+    66                      Lines:     map[int]int64{},
+    67                      Branches:  map[string]int64{},
+    68                      Functions: map[string]int64{},
+    69                  }
+    70                  fileDetails[cls.Filename] = detail
+    71              }
     72
     73              // Track lines from class-level line elements
+    74              for _, line := range cls.Lines {
+    75                  lineNum := int(line.Number)
+    76                  if line.Hits > detail.Lines[lineNum] {
+    77                      detail.Lines[lineNum] = line.Hits
+    78                  }
     79              }
     80
     81              // Track methods and their lines
+    82              for _, method := range cls.Methods {
+    83                  var methodHit bool
+    84                  for _, line := range method.Lines {
+    85                      lineNum := int(line.Number)
+    86                      if line.Hits > detail.Lines[lineNum] {
+    87                          detail.Lines[lineNum] = line.Hits
+    88                      }
+    89                      if line.Hits > 0 {
+    90                          methodHit = true
+    91                      }
     92                  }
     93                  // Use class+method as key to handle same method name in different classes
+    94                  funcKey := cls.Filename + ":" + method.Name
+    95                  if methodHit {
+    96                      detail.Functions[funcKey] = 1
+    97                  } else if _, exists := detail.Functions[funcKey]; !exists {
+    98                      detail.Functions[funcKey] = 0
+    99                  }
    100              }
    101          }
    102      }
    103
    104      // If parsers populated line-level detail, use it for summary.
    105      // But Cobertura also provides top-level summary attributes which
    106      // may account for lines not in <class> elements (e.g., Python coverage.py
    107      // doesn't emit <method> elements). Use the top-level summary for
    108      // Line/Branch metrics, and compute Function from detail.
+   109      result := &CoverageResult{
+   110          Line:        &Metric{Hit: cov.LinesCovered, Total: cov.LinesValid},
+   111          FileDetails: fileDetails,
+   112      }
    113
+   114      if cov.BranchesValid > 0 {
+   115          result.Branch = &Metric{Hit: cov.BranchesCovered, Total: cov.BranchesValid}
+   116      }
    117
    118      // Compute function coverage from detail
+   119      var totalFuncs, coveredFuncs int64
+   120      for _, detail := range fileDetails {
+   121          for _, count := range detail.Functions {
+   122              totalFuncs++
+   123              if count > 0 {
+   124                  coveredFuncs++
+   125              }
    126          }
    127      }
+   128      if totalFuncs > 0 {
+   129          result.Function = &Metric{Hit: coveredFuncs, Total: totalFuncs}
+   130      }
    131
    132      // Compute per-file summaries for suggestions
+   133      for path, detail := range fileDetails {
+   134          fc := FileCoverage{Path: path}
+   135          if len(detail.Lines) > 0 {
+   136              var hit, total int64
+   137              for _, count := range detail.Lines {
+   138                  total++
+   139                  if count > 0 {
+   140                      hit++
+   141                  }
    142              }
+   143              fc.Line = &Metric{Hit: hit, Total: total}
    144          }
+   145          if len(detail.Functions) > 0 {
+   146              var hit, total int64
+   147              for _, count := range detail.Functions {
+   148                  total++
+   149                  if count > 0 {
+   150                      hit++
+   151                  }
    152              }
+   153              fc.Function = &Metric{Hit: hit, Total: total}
    154          }
+   155          result.Files = append(result.Files, fc)
    156      }
    157
+   158      return result, nil
    159  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

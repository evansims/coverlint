[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_clover.go`

# `internal/coverage/parse_clover.go`

**100.0%** of statements covered: 61 of 61.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/parse_clover.go) at `bd42826`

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
      6      "strconv"
      7  )
      8
      9  type cloverCoverage struct {
     10      XMLName xml.Name      `xml:"coverage"`
     11      Project cloverProject `xml:"project"`
     12  }
     13
     14  type cloverProject struct {
     15      Metrics  cloverMetrics `xml:"metrics"`
     16      Packages []cloverPkg   `xml:"package"`
     17      Files    []cloverFile  `xml:"file"`
     18  }
     19
     20  type cloverPkg struct {
     21      Files []cloverFile `xml:"file"`
     22  }
     23
     24  type cloverFile struct {
     25      Name    string        `xml:"name,attr"`
     26      Path    string        `xml:"path,attr"`
     27      Metrics cloverMetrics `xml:"metrics"`
     28      Lines   []cloverLine  `xml:"line"`
     29  }
     30
     31  type cloverLine struct {
     32      Num   int    `xml:"num,attr"`
     33      Type  string `xml:"type,attr"` // "stmt", "cond", "method"
     34      Count int64  `xml:"count,attr"`
     35  }
     36
     37  type cloverMetrics struct {
     38      Statements          int64 `xml:"statements,attr"`
     39      CoveredStatements   int64 `xml:"coveredstatements,attr"`
     40      Conditionals        int64 `xml:"conditionals,attr"`
     41      CoveredConditionals int64 `xml:"coveredconditionals,attr"`
     42      Methods             int64 `xml:"methods,attr"`
     43      CoveredMethods      int64 `xml:"coveredmethods,attr"`
     44  }
     45
     46  func (m cloverMetrics) validate(scope string) error {
+    47      return validateMetrics("clover", scope,
+    48          &Metric{Hit: m.CoveredStatements, Total: m.Statements},
+    49          &Metric{Hit: m.CoveredConditionals, Total: m.Conditionals},
+    50          &Metric{Hit: m.CoveredMethods, Total: m.Methods},
+    51      )
+    52  }
     53
     54  func parseClover(data []byte) (*CoverageResult, error) {
+    55      if err := rejectXMLEntities(data); err != nil {
+    56          return nil, err
+    57      }
     58
+    59      var cov cloverCoverage
+    60      if err := xml.Unmarshal(data, &cov); err != nil {
+    61          return nil, fmt.Errorf("parsing clover XML: %w", err)
+    62      }
     63
+    64      m := cov.Project.Metrics
+    65
+    66      if m.Statements == 0 {
+    67          return nil, fmt.Errorf("clover: no statement data found (is this a valid clover report?)")
+    68      }
     69
+    70      if err := m.validate(""); err != nil {
+    71          return nil, err
+    72      }
     73
     74      // Collect all files from packages and top-level
+    75      var allFiles []cloverFile
+    76      for _, pkg := range cov.Project.Packages {
+    77          allFiles = append(allFiles, pkg.Files...)
+    78      }
+    79      allFiles = append(allFiles, cov.Project.Files...)
+    80
     81      // Build per-file detail from line elements
+    82      fileDetails := map[string]*FileLineDetail{}
+    83
+    84      for _, f := range allFiles {
+    85          name := f.Path
+    86          if name == "" {
+    87              name = f.Name
+    88          }
+    89          if name == "" {
+    90              continue
     91          }
     92
+    93          detail := &FileLineDetail{
+    94              Lines:     map[int]int64{},
+    95              Branches:  map[string]int64{},
+    96              Functions: map[string]int64{},
+    97          }
     98
+    99          hasLineData := false
+   100          for _, line := range f.Lines {
+   101              hasLineData = true
+   102              switch line.Type {
    103              case "stmt":
+   104                  if line.Count > detail.Lines[line.Num] {
+   105                      detail.Lines[line.Num] = line.Count
+   106                  }
    107              case "cond":
    108                  // Track as both a line and a branch point
+   109                  if line.Count > detail.Lines[line.Num] {
+   110                      detail.Lines[line.Num] = line.Count
+   111                  }
+   112                  branchKey := strconv.Itoa(line.Num)
+   113                  if line.Count > detail.Branches[branchKey] {
+   114                      detail.Branches[branchKey] = line.Count
+   115                  }
    116              case "method":
+   117                  if line.Count > detail.Lines[line.Num] {
+   118                      detail.Lines[line.Num] = line.Count
+   119                  }
+   120                  funcKey := name + ":" + strconv.Itoa(line.Num)
+   121                  if line.Count > detail.Functions[funcKey] {
+   122                      detail.Functions[funcKey] = line.Count
+   123                  }
    124              }
    125          }
    126
+   127          if hasLineData {
+   128              fileDetails[name] = detail
+   129          }
    130      }
    131
    132      // If we have line-level detail, compute summaries from it for merge support.
    133      // But also preserve the project-level metrics for single-file accuracy,
    134      // since project metrics may include data not in individual file line elements.
+   135      result := &CoverageResult{
+   136          Line:        &Metric{Hit: m.CoveredStatements, Total: m.Statements},
+   137          FileDetails: fileDetails,
+   138      }
    139
+   140      if m.Conditionals > 0 {
+   141          result.Branch = &Metric{Hit: m.CoveredConditionals, Total: m.Conditionals}
+   142      }
    143
+   144      if m.Methods > 0 {
+   145          result.Function = &Metric{Hit: m.CoveredMethods, Total: m.Methods}
+   146      }
    147
    148      // Compute per-file summaries for suggestions
+   149      for _, f := range allFiles {
+   150          name := f.Path
+   151          if name == "" {
+   152              name = f.Name
+   153          }
+   154          if err := f.Metrics.validate(fileScope(name)); err != nil {
+   155              return nil, err
+   156          }
+   157          if name == "" || f.Metrics.Statements == 0 {
+   158              continue
    159          }
    160
+   161          fc := FileCoverage{
+   162              Path: name,
+   163              Line: &Metric{Hit: f.Metrics.CoveredStatements, Total: f.Metrics.Statements},
+   164          }
+   165          if f.Metrics.Conditionals > 0 {
+   166              fc.Branch = &Metric{Hit: f.Metrics.CoveredConditionals, Total: f.Metrics.Conditionals}
+   167          }
+   168          if f.Metrics.Methods > 0 {
+   169              fc.Function = &Metric{Hit: f.Metrics.CoveredMethods, Total: f.Metrics.Methods}
+   170          }
+   171          result.Files = append(result.Files, fc)
    172      }
    173
+   174      return result, nil
    175  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_jacoco.go`

# `internal/coverage/parse_jacoco.go`

**100.0%** of statements covered: 82 of 82.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/parse_jacoco.go) at `bd42826`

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
      9  // maxJacocoCounterExpansion caps the number of individual branch/method entries
     10  // expanded per source file element. This prevents amplification attacks where a
     11  // crafted XML file with enormous counter values (e.g., mb="2000000000") causes
     12  // billions of map allocations from a few bytes of input.
     13  const maxJacocoCounterExpansion = 10000
     14
     15  const maxJacocoReportExpansion = 1000000
     16
     17  type jacocoReport struct {
     18      XMLName  xml.Name        `xml:"report"`
     19      Counters []jacocoCounter `xml:"counter"`
     20      Packages []jacocoPackage `xml:"package"`
     21  }
     22
     23  type jacocoPackage struct {
     24      Name        string             `xml:"name,attr"`
     25      SourceFiles []jacocoSourceFile `xml:"sourcefile"`
     26  }
     27
     28  type jacocoSourceFile struct {
     29      Name     string          `xml:"name,attr"`
     30      Lines    []jacocoLine    `xml:"line"`
     31      Counters []jacocoCounter `xml:"counter"`
     32  }
     33
     34  type jacocoLine struct {
     35      Nr int   `xml:"nr,attr"`
     36      Mi int64 `xml:"mi,attr"` // missed instructions
     37      Ci int64 `xml:"ci,attr"` // covered instructions
     38      Mb int64 `xml:"mb,attr"` // missed branches
     39      Cb int64 `xml:"cb,attr"` // covered branches
     40  }
     41
     42  type jacocoCounter struct {
     43      Type    string `xml:"type,attr"`
     44      Missed  int64  `xml:"missed,attr"`
     45      Covered int64  `xml:"covered,attr"`
     46  }
     47
     48  func (c jacocoCounter) validate() error {
+    49      if c.Missed < 0 || c.Covered < 0 {
+    50          return fmt.Errorf("jacoco: invalid %q counter: %d missed, %d covered", c.Type, c.Missed, c.Covered)
+    51      }
+    52      return nil
     53  }
     54
     55  func jacocoExpansionFits(covered, missed, budget int64) bool {
+    56      return covered <= budget && missed <= budget-covered
+    57  }
     58
     59  func parseJacoco(data []byte) (*CoverageResult, error) {
+    60      if err := rejectXMLEntities(data); err != nil {
+    61          return nil, err
+    62      }
     63
+    64      var report jacocoReport
+    65      if err := xml.Unmarshal(data, &report); err != nil {
+    66          return nil, fmt.Errorf("parsing jacoco XML: %w", err)
+    67      }
     68
+    69      if len(report.Counters) == 0 {
+    70          return nil, fmt.Errorf("jacoco: no counters found at report level")
+    71      }
     72
     73      // Use report-level counters for single-file summary
+    74      result := &CoverageResult{}
+    75
+    76      for _, c := range report.Counters {
+    77          if err := c.validate(); err != nil {
+    78              return nil, err
+    79          }
+    80          total := c.Missed + c.Covered
+    81          switch c.Type {
     82          case "LINE":
+    83              result.Line = &Metric{Hit: c.Covered, Total: total}
     84          case "BRANCH":
+    85              if total > 0 {
+    86                  result.Branch = &Metric{Hit: c.Covered, Total: total}
+    87              }
     88          case "METHOD":
+    89              if total > 0 {
+    90                  result.Function = &Metric{Hit: c.Covered, Total: total}
+    91              }
     92          }
     93      }
     94
+    95      if result.Line == nil {
+    96          return nil, fmt.Errorf("jacoco: no LINE counter found")
+    97      }
     98
     99      // Build per-file detail from line elements and sourcefile counters
+   100      fileDetails := map[string]*FileLineDetail{}
+   101      var reportExpanded int64
+   102
+   103      for _, pkg := range report.Packages {
+   104          for _, sf := range pkg.SourceFiles {
+   105              filePath := pkg.Name + "/" + sf.Name
+   106              detail := &FileLineDetail{
+   107                  Lines:     map[int]int64{},
+   108                  Branches:  map[string]int64{},
+   109                  Functions: map[string]int64{},
+   110                  NoCounts:  true,
+   111              }
    112
+   113              var expandedBranches int64
+   114              for _, line := range sf.Lines {
+   115                  if line.Mi < 0 || line.Ci < 0 || line.Mb < 0 || line.Cb < 0 {
+   116                      return nil, fmt.Errorf("jacoco: invalid counts on line %d of %q", line.Nr, filePath)
+   117                  }
    118
    119                  // A line is covered if it has any covered instructions
+   120                  if line.Ci > 0 {
+   121                      detail.Lines[line.Nr] = line.Ci
+   122                  } else {
+   123                      detail.Lines[line.Nr] = 0
+   124                  }
    125
    126                  // Track individual branch points per line
+   127                  if line.Mb > 0 || line.Cb > 0 {
+   128                      budget := min(maxJacocoCounterExpansion-expandedBranches, maxJacocoReportExpansion-reportExpanded)
+   129                      if !jacocoExpansionFits(line.Cb, line.Mb, budget) {
    130                          // Use aggregate entries to prevent memory exhaustion from
    131                          // crafted XML with enormous counter values
+   132                          if line.Cb > 0 {
+   133                              detail.Branches[strconv.Itoa(line.Nr)+":covered"] = line.Cb
+   134                          }
+   135                          if line.Mb > 0 {
+   136                              detail.Branches[strconv.Itoa(line.Nr)+":missed"] = 0
+   137                          }
    138                      } else {
+   139                          expandedBranches += line.Mb + line.Cb
+   140                          reportExpanded += line.Mb + line.Cb
+   141                          for i := int64(0); i < line.Cb; i++ {
+   142                              detail.Branches[strconv.Itoa(line.Nr)+":"+strconv.FormatInt(i, 10)] = 1
+   143                          }
+   144                          for i := int64(0); i < line.Mb; i++ {
+   145                              detail.Branches[strconv.Itoa(line.Nr)+":missed:"+strconv.FormatInt(i, 10)] = 0
+   146                          }
    147                      }
    148                  }
    149              }
    150
    151              // Track methods from sourcefile-level METHOD counter
+   152              for _, c := range sf.Counters {
+   153                  if err := c.validate(); err != nil {
+   154                      return nil, err
+   155                  }
+   156                  if c.Type == "METHOD" {
+   157                      budget := min(maxJacocoCounterExpansion, maxJacocoReportExpansion-reportExpanded)
+   158                      if !jacocoExpansionFits(c.Covered, c.Missed, budget) {
    159                          // Use aggregate entries to prevent memory exhaustion
+   160                          if c.Covered > 0 {
+   161                              detail.Functions[filePath+":method:covered"] = 1
+   162                          }
+   163                          if c.Missed > 0 {
+   164                              detail.Functions[filePath+":method:missed"] = 0
+   165                          }
    166                      } else {
+   167                          reportExpanded += c.Covered + c.Missed
+   168                          for i := int64(0); i < c.Covered; i++ {
+   169                              detail.Functions[filePath+":method:"+strconv.FormatInt(i, 10)] = 1
+   170                          }
+   171                          for i := int64(0); i < c.Missed; i++ {
+   172                              detail.Functions[filePath+":method:missed:"+strconv.FormatInt(i, 10)] = 0
+   173                          }
    174                      }
    175                  }
    176              }
    177
+   178              if len(detail.Lines) > 0 {
+   179                  fileDetails[filePath] = detail
+   180              }
    181
    182              // Build FileCoverage for suggestions
+   183              fc := FileCoverage{Path: filePath}
+   184              for _, c := range sf.Counters {
+   185                  total := c.Missed + c.Covered
+   186                  switch c.Type {
    187                  case "LINE":
+   188                      fc.Line = &Metric{Hit: c.Covered, Total: total}
    189                  case "BRANCH":
+   190                      if total > 0 {
+   191                          fc.Branch = &Metric{Hit: c.Covered, Total: total}
+   192                      }
    193                  case "METHOD":
+   194                      if total > 0 {
+   195                          fc.Function = &Metric{Hit: c.Covered, Total: total}
+   196                      }
    197                  }
    198              }
+   199              if fc.Line != nil {
+   200                  result.Files = append(result.Files, fc)
+   201              }
    202          }
    203      }
    204
+   205      result.FileDetails = fileDetails
+   206
+   207      if err := validateResult("jacoco", result); err != nil {
+   208          return nil, err
+   209      }
    210
+   211      return result, nil
    212  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

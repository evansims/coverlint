[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_jacoco.go`

# `internal/coverage/parse_jacoco.go`

**100.0%** of statements covered: 81 of 81.

[View on GitHub](https://github.com/evansims/coverlint/blob/3b69b1e7729546ff2a3020c0e293f885e8094a13/internal/coverage/parse_jacoco.go) at `3b69b1e`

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
     59  func expandJacocoSlots(slots map[string]int64, prefix string, covered, missed int64) {
+    60      for i := int64(0); i < covered+missed; i++ {
+    61          var hit int64
+    62          if i < covered {
+    63              hit = 1
+    64          }
+    65          slots[prefix+strconv.FormatInt(i, 10)] = hit
     66      }
     67  }
     68
     69  func parseJacoco(data []byte) (*CoverageResult, error) {
+    70      if err := rejectXMLEntities(data); err != nil {
+    71          return nil, err
+    72      }
     73
+    74      var report jacocoReport
+    75      if err := xml.Unmarshal(data, &report); err != nil {
+    76          return nil, fmt.Errorf("parsing jacoco XML: %w", err)
+    77      }
     78
+    79      if len(report.Counters) == 0 {
+    80          return nil, fmt.Errorf("jacoco: no counters found at report level")
+    81      }
     82
     83      // Use report-level counters for single-file summary
+    84      result := &CoverageResult{}
+    85
+    86      for _, c := range report.Counters {
+    87          if err := c.validate(); err != nil {
+    88              return nil, err
+    89          }
+    90          total := c.Missed + c.Covered
+    91          switch c.Type {
     92          case "LINE":
+    93              result.Line = &Metric{Hit: c.Covered, Total: total}
     94          case "BRANCH":
+    95              if total > 0 {
+    96                  result.Branch = &Metric{Hit: c.Covered, Total: total}
+    97              }
     98          case "METHOD":
+    99              if total > 0 {
+   100                  result.Function = &Metric{Hit: c.Covered, Total: total}
+   101              }
    102          }
    103      }
    104
+   105      if result.Line == nil {
+   106          return nil, fmt.Errorf("jacoco: no LINE counter found")
+   107      }
    108
    109      // Build per-file detail from line elements and sourcefile counters
+   110      fileDetails := map[string]*FileLineDetail{}
+   111      var reportExpanded int64
+   112
+   113      for _, pkg := range report.Packages {
+   114          for _, sf := range pkg.SourceFiles {
+   115              filePath := pkg.Name + "/" + sf.Name
+   116              detail := &FileLineDetail{
+   117                  Lines:     map[int]int64{},
+   118                  Branches:  map[string]int64{},
+   119                  Functions: map[string]int64{},
+   120                  NoCounts:  true,
+   121              }
    122
+   123              var expandedBranches int64
+   124              for _, line := range sf.Lines {
+   125                  if line.Mi < 0 || line.Ci < 0 || line.Mb < 0 || line.Cb < 0 {
+   126                      return nil, fmt.Errorf("jacoco: invalid counts on line %d of %q", line.Nr, filePath)
+   127                  }
    128
    129                  // A line is covered if it has any covered instructions
+   130                  if line.Ci > 0 {
+   131                      detail.Lines[line.Nr] = line.Ci
+   132                  } else {
+   133                      detail.Lines[line.Nr] = 0
+   134                  }
    135
    136                  // Track individual branch points per line
+   137                  if line.Mb > 0 || line.Cb > 0 {
+   138                      budget := min(maxJacocoCounterExpansion-expandedBranches, maxJacocoReportExpansion-reportExpanded)
+   139                      if !jacocoExpansionFits(line.Cb, line.Mb, budget) {
    140                          // Use aggregate entries to prevent memory exhaustion from
    141                          // crafted XML with enormous counter values
+   142                          if line.Cb > 0 {
+   143                              detail.Branches[strconv.Itoa(line.Nr)+":covered"] = line.Cb
+   144                          }
+   145                          if line.Mb > 0 {
+   146                              detail.Branches[strconv.Itoa(line.Nr)+":missed"] = 0
+   147                          }
    148                      } else {
+   149                          expandedBranches += line.Mb + line.Cb
+   150                          reportExpanded += line.Mb + line.Cb
+   151                          expandJacocoSlots(detail.Branches, strconv.Itoa(line.Nr)+":", line.Cb, line.Mb)
+   152                      }
    153                  }
    154              }
    155
    156              // Track methods from sourcefile-level METHOD counter
+   157              for _, c := range sf.Counters {
+   158                  if err := c.validate(); err != nil {
+   159                      return nil, err
+   160                  }
+   161                  if c.Type == "METHOD" {
+   162                      budget := min(maxJacocoCounterExpansion, maxJacocoReportExpansion-reportExpanded)
+   163                      if !jacocoExpansionFits(c.Covered, c.Missed, budget) {
    164                          // Use aggregate entries to prevent memory exhaustion
+   165                          if c.Covered > 0 {
+   166                              detail.Functions[filePath+":method:covered"] = 1
+   167                          }
+   168                          if c.Missed > 0 {
+   169                              detail.Functions[filePath+":method:missed"] = 0
+   170                          }
    171                      } else {
+   172                          reportExpanded += c.Covered + c.Missed
+   173                          expandJacocoSlots(detail.Functions, filePath+":method:", c.Covered, c.Missed)
+   174                      }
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

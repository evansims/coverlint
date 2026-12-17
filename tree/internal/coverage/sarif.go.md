[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `sarif.go`

# `internal/coverage/sarif.go`

**97.7%** of statements covered: 128 of 131. 5 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/sarif.go) at `2ce9a81`

## Uncovered lines

[300](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/sarif.go#L300), [371-372](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/sarif.go#L371-L372), [380-381](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/sarif.go#L380-L381)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | ▲ 0.7 | 97.7% | [#62 feat\(sarif\): name files by their repository path](https://github.com/evansims/coverlint/pull/62) |
| 2026-12-15 | ▲ 0.3 | 97.0% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "slices"
      6      "sort"
      7      "strconv"
      8      "strings"
      9  )
     10
     11  // sanitizeSARIFPath normalizes a file path for use in SARIF artifact URIs.
     12  // Strips path traversal sequences, ensures the path is relative, and caps length.
     13  func sanitizeSARIFPath(p string) string {
+    14      p = strings.ReplaceAll(p, "\\", "/")
+    15      parts := strings.Split(p, "/")
+    16      var clean []string
+    17      for _, part := range parts {
+    18          if part == ".." || part == "" {
+    19              continue
     20          }
+    21          clean = append(clean, part)
     22      }
+    23      p = strings.Join(clean, "/")
+    24      if len(p) > 1024 {
+    25          p = p[:1024]
+    26      }
+    27      if p == "" {
+    28          p = "unknown"
+    29      }
+    30      return p
     31  }
     32
     33  // defaultSARIFMaxResults is the default cap when SARIF is enabled with "true".
     34  const defaultSARIFMaxResults = 500
     35
     36  // SARIFDocument represents a SARIF 2.1.0 log file.
     37  type SARIFDocument struct {
     38      Schema  string     `json:"$schema"`
     39      Version string     `json:"version"`
     40      Runs    []SARIFRun `json:"runs"`
     41  }
     42
     43  // SARIFRun represents a single analysis run.
     44  type SARIFRun struct {
     45      Tool    SARIFTool     `json:"tool"`
     46      Results []SARIFResult `json:"results"`
     47  }
     48
     49  // SARIFTool describes the analysis tool.
     50  type SARIFTool struct {
     51      Driver SARIFDriver `json:"driver"`
     52  }
     53
     54  // SARIFDriver describes the tool driver (name, version, rules).
     55  type SARIFDriver struct {
     56      Name    string      `json:"name"`
     57      Version string      `json:"version"`
     58      Rules   []SARIFRule `json:"rules"`
     59  }
     60
     61  // SARIFRule defines a reportable rule.
     62  type SARIFRule struct {
     63      ID               string          `json:"id"`
     64      ShortDescription SARIFMessage    `json:"shortDescription"`
     65      DefaultConfig    SARIFRuleConfig `json:"defaultConfiguration"`
     66  }
     67
     68  // SARIFRuleConfig holds the default severity level for a rule.
     69  type SARIFRuleConfig struct {
     70      Level string `json:"level"`
     71  }
     72
     73  // SARIFResult represents a single finding.
     74  type SARIFResult struct {
     75      RuleID    string          `json:"ruleId"`
     76      Message   SARIFMessage    `json:"message"`
     77      Locations []SARIFLocation `json:"locations"`
     78  }
     79
     80  // SARIFMessage holds a human-readable message.
     81  type SARIFMessage struct {
     82      Text string `json:"text"`
     83  }
     84
     85  // SARIFLocation describes where a result was found.
     86  type SARIFLocation struct {
     87      PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
     88  }
     89
     90  // SARIFPhysicalLocation identifies a file and optional region.
     91  type SARIFPhysicalLocation struct {
     92      ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
     93      Region           *SARIFRegion          `json:"region,omitempty"`
     94  }
     95
     96  // SARIFArtifactLocation identifies an artifact by URI.
     97  type SARIFArtifactLocation struct {
     98      URI string `json:"uri"`
     99  }
    100
    101  // SARIFRegion identifies a region within a file.
    102  type SARIFRegion struct {
    103      StartLine int `json:"startLine"`
    104      EndLine   int `json:"endLine,omitempty"`
    105  }
    106
    107  // GenerateSARIF creates a SARIF 2.1.0 document from coverage data.
    108  // It emits one result per uncovered line in fileDetails and one result per uncovered block in blockDetails,
    109  // named by repoPath when it is set and left out when repoPath does not map the file.
    110  // Results are sorted by path, then start line, then line results before block results, and then capped at maxResults.
    111  func GenerateSARIF(fileDetails map[string]*FileLineDetail, blockDetails map[string]map[string]*BlockEntry, maxResults int, toolVersion string, repoPath func(reportPath string) (string, bool)) (SARIFDocument, int) {
+   112      rules := []SARIFRule{
+   113          {
+   114              ID:               "coverage/uncovered-line",
+   115              ShortDescription: SARIFMessage{Text: "Line not covered by tests"},
+   116              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   117          },
+   118          {
+   119              ID:               "coverage/uncovered-block",
+   120              ShortDescription: SARIFMessage{Text: "Block not covered by tests"},
+   121              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   122          },
+   123      }
    124
+   125      results := []SARIFResult{}
+   126      uris := &artifactURIs{repoPath: repoPath, seen: map[string]string{}}
+   127
+   128      if fileDetails != nil {
+   129          results = append(results, generateLineResults(fileDetails, uris)...)
+   130      }
+   131      if blockDetails != nil {
+   132          results = append(results, generateBlockResults(blockDetails, uris)...)
+   133      }
+   134      results = uniqueResults(results)
+   135
+   136      sort.SliceStable(results, func(i, j int) bool {
+   137          a := results[i].Locations[0].PhysicalLocation
+   138          b := results[j].Locations[0].PhysicalLocation
+   139          if a.ArtifactLocation.URI != b.ArtifactLocation.URI {
+   140              return a.ArtifactLocation.URI < b.ArtifactLocation.URI
+   141          }
+   142          if a.Region.StartLine != b.Region.StartLine {
+   143              return a.Region.StartLine < b.Region.StartLine
+   144          }
+   145          return results[i].RuleID == "coverage/uncovered-line" && results[j].RuleID != "coverage/uncovered-line"
    146      })
    147
    148      // Cap results
+   149      if maxResults > 0 && len(results) > maxResults {
+   150          results = results[:maxResults]
+   151      }
    152
+   153      return SARIFDocument{
+   154          Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
+   155          Version: "2.1.0",
+   156          Runs: []SARIFRun{
+   157              {
+   158                  Tool: SARIFTool{
+   159                      Driver: SARIFDriver{
+   160                          Name:    "coverlint",
+   161                          Version: toolVersion,
+   162                          Rules:   rules,
+   163                      },
+   164                  },
+   165                  Results: results,
+   166              },
+   167          },
+   168      }, uris.leftOut
    169  }
    170
    171  func uniqueResults(results []SARIFResult) []SARIFResult {
+   172      type place struct {
+   173          ruleID     string
+   174          uri        string
+   175          start, end int
+   176      }
+   177      seen := make(map[place]bool, len(results))
+   178      return slices.DeleteFunc(results, func(r SARIFResult) bool {
+   179          loc := r.Locations[0].PhysicalLocation
+   180          p := place{r.RuleID, loc.ArtifactLocation.URI, loc.Region.StartLine, loc.Region.EndLine}
+   181          if seen[p] {
+   182              return true
+   183          }
+   184          seen[p] = true
+   185          return false
    186      })
    187  }
    188
    189  type artifactURIs struct {
    190      repoPath func(string) (string, bool)
    191      seen     map[string]string
    192      leftOut  int
    193  }
    194
    195  func (a *artifactURIs) uri(reportPath string) (string, bool) {
+   196      uri, seen := a.seen[reportPath]
+   197      if !seen {
+   198          uri = a.resolve(reportPath)
+   199          a.seen[reportPath] = uri
+   200          if uri == "" {
+   201              a.leftOut++
+   202          }
    203      }
+   204      return uri, uri != ""
    205  }
    206
    207  func (a *artifactURIs) resolve(reportPath string) string {
+   208      if a.repoPath == nil {
+   209          return sanitizeSARIFPath(reportPath)
+   210      }
+   211      mapped, ok := a.repoPath(reportPath)
+   212      if !ok {
+   213          return ""
+   214      }
+   215      return sanitizeSARIFPath(mapped)
    216  }
    217
    218  // generateLineResults produces SARIF results for uncovered lines from line-based formats.
    219  func generateLineResults(fileDetails map[string]*FileLineDetail, uris *artifactURIs) []SARIFResult {
    220      // Collect all file paths and sort for deterministic order
+   221      paths := make([]string, 0, len(fileDetails))
+   222      for p := range fileDetails {
+   223          paths = append(paths, p)
+   224      }
+   225      sort.Strings(paths)
+   226
+   227      var results []SARIFResult
+   228      for _, path := range paths {
+   229          detail := fileDetails[path]
+   230          if detail.Lines == nil {
+   231              continue
    232          }
    233
    234          // Collect uncovered line numbers and sort
+   235          var uncovered []int
+   236          for line, count := range detail.Lines {
+   237              if count == 0 {
+   238                  uncovered = append(uncovered, line)
+   239              }
    240          }
+   241          sort.Ints(uncovered)
+   242          if len(uncovered) == 0 {
+   243              continue
    244          }
    245
+   246          safeURI, ok := uris.uri(path)
+   247          if !ok {
+   248              continue
    249          }
+   250          for _, line := range uncovered {
+   251              results = append(results, SARIFResult{
+   252                  RuleID:  "coverage/uncovered-line",
+   253                  Message: SARIFMessage{Text: fmt.Sprintf("Line %d is not covered by tests", line)},
+   254                  Locations: []SARIFLocation{
+   255                      {
+   256                          PhysicalLocation: SARIFPhysicalLocation{
+   257                              ArtifactLocation: SARIFArtifactLocation{URI: safeURI},
+   258                              Region:           &SARIFRegion{StartLine: line},
+   259                          },
+   260                      },
+   261                  },
+   262              })
+   263          }
    264      }
    265
+   266      return results
    267  }
    268
    269  // generateBlockResults produces SARIF results for uncovered blocks from gocover format.
    270  func generateBlockResults(blockDetails map[string]map[string]*BlockEntry, uris *artifactURIs) []SARIFResult {
    271      // Collect all file paths and sort for deterministic order
+   272      paths := make([]string, 0, len(blockDetails))
+   273      for p := range blockDetails {
+   274          paths = append(paths, p)
+   275      }
+   276      sort.Strings(paths)
+   277
+   278      type blockResult struct {
+   279          path      string
+   280          startLine int
+   281          endLine   int
+   282          key       string
+   283      }
    284
+   285      var uncovered []blockResult
+   286      for _, path := range paths {
+   287          blocks := blockDetails[path]
+   288          // Collect and sort block keys for this file
+   289          keys := make([]string, 0, len(blocks))
+   290          for k := range blocks {
+   291              keys = append(keys, k)
+   292          }
+   293          sort.Strings(keys)
+   294
+   295          for _, key := range keys {
+   296              entry := blocks[key]
+   297              if entry.Count == 0 {
+   298                  start, end, err := parseBlockRange(key)
+   299                  if err != nil {
-   300                      continue
    301                  }
+   302                  uncovered = append(uncovered, blockResult{
+   303                      path:      path,
+   304                      startLine: start,
+   305                      endLine:   end,
+   306                      key:       key,
+   307                  })
    308              }
    309          }
    310      }
    311
    312      // Sort by path, then by start line
+   313      sort.Slice(uncovered, func(i, j int) bool {
+   314          if uncovered[i].path != uncovered[j].path {
+   315              return uncovered[i].path < uncovered[j].path
+   316          }
+   317          return uncovered[i].startLine < uncovered[j].startLine
    318      })
    319
+   320      results := make([]SARIFResult, 0, len(uncovered))
+   321      for _, u := range uncovered {
+   322          uri, ok := uris.uri(u.path)
+   323          if !ok {
+   324              continue
    325          }
+   326          region := &SARIFRegion{StartLine: u.startLine}
+   327          if u.endLine != u.startLine {
+   328              region.EndLine = u.endLine
+   329          }
+   330          results = append(results, SARIFResult{
+   331              RuleID:  "coverage/uncovered-block",
+   332              Message: SARIFMessage{Text: blockMessage(u.startLine, u.endLine)},
+   333              Locations: []SARIFLocation{
+   334                  {
+   335                      PhysicalLocation: SARIFPhysicalLocation{
+   336                          ArtifactLocation: SARIFArtifactLocation{URI: uri},
+   337                          Region:           region,
+   338                      },
+   339                  },
+   340              },
+   341          })
    342      }
    343
+   344      return results
    345  }
    346
    347  // blockMessage returns a human-readable message for an uncovered block.
    348  // Uses singular "line" when startLine == endLine, plural "lines" otherwise.
    349  func blockMessage(startLine, endLine int) string {
+   350      if startLine == endLine {
+   351          return fmt.Sprintf("Block at line %d is not covered by tests", startLine)
+   352      }
+   353      return fmt.Sprintf("Block at lines %d-%d is not covered by tests", startLine, endLine)
    354  }
    355
    356  // parseBlockRange parses a gocover block key like "file.go:5.1,10.1" and returns
    357  // startLine=5 and endLine=10.
    358  func parseBlockRange(key string) (startLine, endLine int, err error) {
+   359      rangeStr := key
+   360      if lastColon := strings.LastIndex(key, ":"); lastColon >= 0 {
+   361          rangeStr = key[lastColon+1:]
+   362      }
    363
+   364      parts := strings.SplitN(rangeStr, ",", 2)
+   365      if len(parts) != 2 {
+   366          return 0, 0, fmt.Errorf("no comma in range %q", rangeStr)
+   367      }
    368
+   369      startParts := strings.SplitN(parts[0], ".", 2)
+   370      if len(startParts) < 1 {
-   371          return 0, 0, fmt.Errorf("invalid start in range %q", rangeStr)
-   372      }
+   373      startLine, err = strconv.Atoi(startParts[0])
+   374      if err != nil {
+   375          return 0, 0, fmt.Errorf("parsing start line in %q: %w", rangeStr, err)
+   376      }
    377
+   378      endParts := strings.SplitN(parts[1], ".", 2)
+   379      if len(endParts) < 1 {
-   380          return 0, 0, fmt.Errorf("invalid end in range %q", rangeStr)
-   381      }
+   382      endLine, err = strconv.Atoi(endParts[0])
+   383      if err != nil {
+   384          return 0, 0, fmt.Errorf("parsing end line in %q: %w", rangeStr, err)
+   385      }
    386
+   387      return startLine, endLine, nil
    388  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

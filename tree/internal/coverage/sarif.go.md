[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `sarif.go`

# `internal/coverage/sarif.go`

**97.0%** of statements covered: 97 of 100. 5 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/sarif.go) at `b4062a0`

## Uncovered lines

[243](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/sarif.go#L243), [310-311](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/sarif.go#L310-L311), [319-320](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/sarif.go#L319-L320)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | ▲ 0.3 | 97.0% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "fmt"
      5      "sort"
      6      "strconv"
      7      "strings"
      8  )
      9
     10  // sanitizeSARIFPath normalizes a file path for use in SARIF artifact URIs.
     11  // Strips path traversal sequences, ensures the path is relative, and caps length.
     12  func sanitizeSARIFPath(p string) string {
+    13      p = strings.ReplaceAll(p, "\\", "/")
+    14      parts := strings.Split(p, "/")
+    15      var clean []string
+    16      for _, part := range parts {
+    17          if part == ".." || part == "" {
+    18              continue
     19          }
+    20          clean = append(clean, part)
     21      }
+    22      p = strings.Join(clean, "/")
+    23      if len(p) > 1024 {
+    24          p = p[:1024]
+    25      }
+    26      if p == "" {
+    27          p = "unknown"
+    28      }
+    29      return p
     30  }
     31
     32  // defaultSARIFMaxResults is the default cap when SARIF is enabled with "true".
     33  const defaultSARIFMaxResults = 500
     34
     35  // SARIFDocument represents a SARIF 2.1.0 log file.
     36  type SARIFDocument struct {
     37      Schema  string     `json:"$schema"`
     38      Version string     `json:"version"`
     39      Runs    []SARIFRun `json:"runs"`
     40  }
     41
     42  // SARIFRun represents a single analysis run.
     43  type SARIFRun struct {
     44      Tool    SARIFTool     `json:"tool"`
     45      Results []SARIFResult `json:"results"`
     46  }
     47
     48  // SARIFTool describes the analysis tool.
     49  type SARIFTool struct {
     50      Driver SARIFDriver `json:"driver"`
     51  }
     52
     53  // SARIFDriver describes the tool driver (name, version, rules).
     54  type SARIFDriver struct {
     55      Name    string      `json:"name"`
     56      Version string      `json:"version"`
     57      Rules   []SARIFRule `json:"rules"`
     58  }
     59
     60  // SARIFRule defines a reportable rule.
     61  type SARIFRule struct {
     62      ID               string          `json:"id"`
     63      ShortDescription SARIFMessage    `json:"shortDescription"`
     64      DefaultConfig    SARIFRuleConfig `json:"defaultConfiguration"`
     65  }
     66
     67  // SARIFRuleConfig holds the default severity level for a rule.
     68  type SARIFRuleConfig struct {
     69      Level string `json:"level"`
     70  }
     71
     72  // SARIFResult represents a single finding.
     73  type SARIFResult struct {
     74      RuleID    string          `json:"ruleId"`
     75      Message   SARIFMessage    `json:"message"`
     76      Locations []SARIFLocation `json:"locations"`
     77  }
     78
     79  // SARIFMessage holds a human-readable message.
     80  type SARIFMessage struct {
     81      Text string `json:"text"`
     82  }
     83
     84  // SARIFLocation describes where a result was found.
     85  type SARIFLocation struct {
     86      PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
     87  }
     88
     89  // SARIFPhysicalLocation identifies a file and optional region.
     90  type SARIFPhysicalLocation struct {
     91      ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
     92      Region           *SARIFRegion          `json:"region,omitempty"`
     93  }
     94
     95  // SARIFArtifactLocation identifies an artifact by URI.
     96  type SARIFArtifactLocation struct {
     97      URI string `json:"uri"`
     98  }
     99
    100  // SARIFRegion identifies a region within a file.
    101  type SARIFRegion struct {
    102      StartLine int `json:"startLine"`
    103      EndLine   int `json:"endLine,omitempty"`
    104  }
    105
    106  // GenerateSARIF creates a SARIF 2.1.0 document from coverage data.
    107  // It emits one result per uncovered line in fileDetails and one result per uncovered block in blockDetails.
    108  // Results are sorted by path, then start line, then line results before block results, and then capped at maxResults.
    109  func GenerateSARIF(fileDetails map[string]*FileLineDetail, blockDetails map[string]map[string]*BlockEntry, maxResults int, toolVersion string) SARIFDocument {
+   110      rules := []SARIFRule{
+   111          {
+   112              ID:               "coverage/uncovered-line",
+   113              ShortDescription: SARIFMessage{Text: "Line not covered by tests"},
+   114              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   115          },
+   116          {
+   117              ID:               "coverage/uncovered-block",
+   118              ShortDescription: SARIFMessage{Text: "Block not covered by tests"},
+   119              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   120          },
+   121      }
    122
+   123      results := []SARIFResult{}
+   124
+   125      if fileDetails != nil {
+   126          results = append(results, generateLineResults(fileDetails)...)
+   127      }
+   128      if blockDetails != nil {
+   129          results = append(results, generateBlockResults(blockDetails)...)
+   130      }
    131
+   132      sort.SliceStable(results, func(i, j int) bool {
+   133          a := results[i].Locations[0].PhysicalLocation
+   134          b := results[j].Locations[0].PhysicalLocation
+   135          if a.ArtifactLocation.URI != b.ArtifactLocation.URI {
+   136              return a.ArtifactLocation.URI < b.ArtifactLocation.URI
+   137          }
+   138          if a.Region.StartLine != b.Region.StartLine {
+   139              return a.Region.StartLine < b.Region.StartLine
+   140          }
+   141          return results[i].RuleID == "coverage/uncovered-line" && results[j].RuleID != "coverage/uncovered-line"
    142      })
    143
    144      // Cap results
+   145      if maxResults > 0 && len(results) > maxResults {
+   146          results = results[:maxResults]
+   147      }
    148
+   149      return SARIFDocument{
+   150          Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
+   151          Version: "2.1.0",
+   152          Runs: []SARIFRun{
+   153              {
+   154                  Tool: SARIFTool{
+   155                      Driver: SARIFDriver{
+   156                          Name:    "coverlint",
+   157                          Version: toolVersion,
+   158                          Rules:   rules,
+   159                      },
+   160                  },
+   161                  Results: results,
+   162              },
+   163          },
+   164      }
    165  }
    166
    167  // generateLineResults produces SARIF results for uncovered lines from line-based formats.
    168  func generateLineResults(fileDetails map[string]*FileLineDetail) []SARIFResult {
    169      // Collect all file paths and sort for deterministic order
+   170      paths := make([]string, 0, len(fileDetails))
+   171      for p := range fileDetails {
+   172          paths = append(paths, p)
+   173      }
+   174      sort.Strings(paths)
+   175
+   176      var results []SARIFResult
+   177      for _, path := range paths {
+   178          detail := fileDetails[path]
+   179          if detail.Lines == nil {
+   180              continue
    181          }
    182
    183          // Collect uncovered line numbers and sort
+   184          var uncovered []int
+   185          for line, count := range detail.Lines {
+   186              if count == 0 {
+   187                  uncovered = append(uncovered, line)
+   188              }
    189          }
+   190          sort.Ints(uncovered)
+   191
+   192          safeURI := sanitizeSARIFPath(path)
+   193          for _, line := range uncovered {
+   194              results = append(results, SARIFResult{
+   195                  RuleID:  "coverage/uncovered-line",
+   196                  Message: SARIFMessage{Text: fmt.Sprintf("Line %d is not covered by tests", line)},
+   197                  Locations: []SARIFLocation{
+   198                      {
+   199                          PhysicalLocation: SARIFPhysicalLocation{
+   200                              ArtifactLocation: SARIFArtifactLocation{URI: safeURI},
+   201                              Region:           &SARIFRegion{StartLine: line},
+   202                          },
+   203                      },
+   204                  },
+   205              })
+   206          }
    207      }
    208
+   209      return results
    210  }
    211
    212  // generateBlockResults produces SARIF results for uncovered blocks from gocover format.
    213  func generateBlockResults(blockDetails map[string]map[string]*BlockEntry) []SARIFResult {
    214      // Collect all file paths and sort for deterministic order
+   215      paths := make([]string, 0, len(blockDetails))
+   216      for p := range blockDetails {
+   217          paths = append(paths, p)
+   218      }
+   219      sort.Strings(paths)
+   220
+   221      type blockResult struct {
+   222          path      string
+   223          startLine int
+   224          endLine   int
+   225          key       string
+   226      }
    227
+   228      var uncovered []blockResult
+   229      for _, path := range paths {
+   230          blocks := blockDetails[path]
+   231          // Collect and sort block keys for this file
+   232          keys := make([]string, 0, len(blocks))
+   233          for k := range blocks {
+   234              keys = append(keys, k)
+   235          }
+   236          sort.Strings(keys)
+   237
+   238          for _, key := range keys {
+   239              entry := blocks[key]
+   240              if entry.Count == 0 {
+   241                  start, end, err := parseBlockRange(key)
+   242                  if err != nil {
-   243                      continue
    244                  }
+   245                  uncovered = append(uncovered, blockResult{
+   246                      path:      path,
+   247                      startLine: start,
+   248                      endLine:   end,
+   249                      key:       key,
+   250                  })
    251              }
    252          }
    253      }
    254
    255      // Sort by path, then by start line
+   256      sort.Slice(uncovered, func(i, j int) bool {
+   257          if uncovered[i].path != uncovered[j].path {
+   258              return uncovered[i].path < uncovered[j].path
+   259          }
+   260          return uncovered[i].startLine < uncovered[j].startLine
    261      })
    262
+   263      results := make([]SARIFResult, 0, len(uncovered))
+   264      for _, u := range uncovered {
+   265          region := &SARIFRegion{StartLine: u.startLine}
+   266          if u.endLine != u.startLine {
+   267              region.EndLine = u.endLine
+   268          }
+   269          results = append(results, SARIFResult{
+   270              RuleID:  "coverage/uncovered-block",
+   271              Message: SARIFMessage{Text: blockMessage(u.startLine, u.endLine)},
+   272              Locations: []SARIFLocation{
+   273                  {
+   274                      PhysicalLocation: SARIFPhysicalLocation{
+   275                          ArtifactLocation: SARIFArtifactLocation{URI: sanitizeSARIFPath(u.path)},
+   276                          Region:           region,
+   277                      },
+   278                  },
+   279              },
+   280          })
    281      }
    282
+   283      return results
    284  }
    285
    286  // blockMessage returns a human-readable message for an uncovered block.
    287  // Uses singular "line" when startLine == endLine, plural "lines" otherwise.
    288  func blockMessage(startLine, endLine int) string {
+   289      if startLine == endLine {
+   290          return fmt.Sprintf("Block at line %d is not covered by tests", startLine)
+   291      }
+   292      return fmt.Sprintf("Block at lines %d-%d is not covered by tests", startLine, endLine)
    293  }
    294
    295  // parseBlockRange parses a gocover block key like "file.go:5.1,10.1" and returns
    296  // startLine=5 and endLine=10.
    297  func parseBlockRange(key string) (startLine, endLine int, err error) {
+   298      rangeStr := key
+   299      if lastColon := strings.LastIndex(key, ":"); lastColon >= 0 {
+   300          rangeStr = key[lastColon+1:]
+   301      }
    302
+   303      parts := strings.SplitN(rangeStr, ",", 2)
+   304      if len(parts) != 2 {
+   305          return 0, 0, fmt.Errorf("no comma in range %q", rangeStr)
+   306      }
    307
+   308      startParts := strings.SplitN(parts[0], ".", 2)
+   309      if len(startParts) < 1 {
-   310          return 0, 0, fmt.Errorf("invalid start in range %q", rangeStr)
-   311      }
+   312      startLine, err = strconv.Atoi(startParts[0])
+   313      if err != nil {
+   314          return 0, 0, fmt.Errorf("parsing start line in %q: %w", rangeStr, err)
+   315      }
    316
+   317      endParts := strings.SplitN(parts[1], ".", 2)
+   318      if len(endParts) < 1 {
-   319          return 0, 0, fmt.Errorf("invalid end in range %q", rangeStr)
-   320      }
+   321      endLine, err = strconv.Atoi(endParts[0])
+   322      if err != nil {
+   323          return 0, 0, fmt.Errorf("parsing end line in %q: %w", rangeStr, err)
+   324      }
    325
+   326      return startLine, endLine, nil
    327  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `sarif.go`

# `internal/coverage/sarif.go`

**96.7%** of statements covered: 89 of 92. 5 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/sarif.go) at `bd42826`

## Uncovered lines

[231](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/sarif.go#L231), [298-299](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/sarif.go#L298-L299), [307-308](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/sarif.go#L307-L308)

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
    107  // For line-based formats (fileDetails != nil), it emits one result per uncovered line.
    108  // For block-based formats (blockDetails != nil), it emits one result per uncovered block.
    109  // Results are capped at maxResults and sorted for deterministic output.
    110  func GenerateSARIF(fileDetails map[string]*FileLineDetail, blockDetails map[string]map[string]*BlockEntry, maxResults int) SARIFDocument {
+   111      rules := []SARIFRule{
+   112          {
+   113              ID:               "coverage/uncovered-line",
+   114              ShortDescription: SARIFMessage{Text: "Line not covered by tests"},
+   115              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   116          },
+   117          {
+   118              ID:               "coverage/uncovered-block",
+   119              ShortDescription: SARIFMessage{Text: "Block not covered by tests"},
+   120              DefaultConfig:    SARIFRuleConfig{Level: "note"},
+   121          },
+   122      }
    123
+   124      var results []SARIFResult
+   125
+   126      if fileDetails != nil {
+   127          results = generateLineResults(fileDetails)
+   128      } else if blockDetails != nil {
+   129          results = generateBlockResults(blockDetails)
+   130      }
    131
    132      // Cap results
+   133      if maxResults > 0 && len(results) > maxResults {
+   134          results = results[:maxResults]
+   135      }
    136
+   137      return SARIFDocument{
+   138          Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json",
+   139          Version: "2.1.0",
+   140          Runs: []SARIFRun{
+   141              {
+   142                  Tool: SARIFTool{
+   143                      Driver: SARIFDriver{
+   144                          Name:    "coverlint",
+   145                          Version: "1.0.0",
+   146                          Rules:   rules,
+   147                      },
+   148                  },
+   149                  Results: results,
+   150              },
+   151          },
+   152      }
    153  }
    154
    155  // generateLineResults produces SARIF results for uncovered lines from line-based formats.
    156  func generateLineResults(fileDetails map[string]*FileLineDetail) []SARIFResult {
    157      // Collect all file paths and sort for deterministic order
+   158      paths := make([]string, 0, len(fileDetails))
+   159      for p := range fileDetails {
+   160          paths = append(paths, p)
+   161      }
+   162      sort.Strings(paths)
+   163
+   164      var results []SARIFResult
+   165      for _, path := range paths {
+   166          detail := fileDetails[path]
+   167          if detail.Lines == nil {
+   168              continue
    169          }
    170
    171          // Collect uncovered line numbers and sort
+   172          var uncovered []int
+   173          for line, count := range detail.Lines {
+   174              if count == 0 {
+   175                  uncovered = append(uncovered, line)
+   176              }
    177          }
+   178          sort.Ints(uncovered)
+   179
+   180          safeURI := sanitizeSARIFPath(path)
+   181          for _, line := range uncovered {
+   182              results = append(results, SARIFResult{
+   183                  RuleID:  "coverage/uncovered-line",
+   184                  Message: SARIFMessage{Text: fmt.Sprintf("Line %d is not covered by tests", line)},
+   185                  Locations: []SARIFLocation{
+   186                      {
+   187                          PhysicalLocation: SARIFPhysicalLocation{
+   188                              ArtifactLocation: SARIFArtifactLocation{URI: safeURI},
+   189                              Region:           &SARIFRegion{StartLine: line},
+   190                          },
+   191                      },
+   192                  },
+   193              })
+   194          }
    195      }
    196
+   197      return results
    198  }
    199
    200  // generateBlockResults produces SARIF results for uncovered blocks from gocover format.
    201  func generateBlockResults(blockDetails map[string]map[string]*BlockEntry) []SARIFResult {
    202      // Collect all file paths and sort for deterministic order
+   203      paths := make([]string, 0, len(blockDetails))
+   204      for p := range blockDetails {
+   205          paths = append(paths, p)
+   206      }
+   207      sort.Strings(paths)
+   208
+   209      type blockResult struct {
+   210          path      string
+   211          startLine int
+   212          endLine   int
+   213          key       string
+   214      }
    215
+   216      var uncovered []blockResult
+   217      for _, path := range paths {
+   218          blocks := blockDetails[path]
+   219          // Collect and sort block keys for this file
+   220          keys := make([]string, 0, len(blocks))
+   221          for k := range blocks {
+   222              keys = append(keys, k)
+   223          }
+   224          sort.Strings(keys)
+   225
+   226          for _, key := range keys {
+   227              entry := blocks[key]
+   228              if entry.Count == 0 {
+   229                  start, end, err := parseBlockRange(key)
+   230                  if err != nil {
-   231                      continue
    232                  }
+   233                  uncovered = append(uncovered, blockResult{
+   234                      path:      path,
+   235                      startLine: start,
+   236                      endLine:   end,
+   237                      key:       key,
+   238                  })
    239              }
    240          }
    241      }
    242
    243      // Sort by path, then by start line
+   244      sort.Slice(uncovered, func(i, j int) bool {
+   245          if uncovered[i].path != uncovered[j].path {
+   246              return uncovered[i].path < uncovered[j].path
+   247          }
+   248          return uncovered[i].startLine < uncovered[j].startLine
    249      })
    250
+   251      results := make([]SARIFResult, 0, len(uncovered))
+   252      for _, u := range uncovered {
+   253          region := &SARIFRegion{StartLine: u.startLine}
+   254          if u.endLine != u.startLine {
+   255              region.EndLine = u.endLine
+   256          }
+   257          results = append(results, SARIFResult{
+   258              RuleID:  "coverage/uncovered-block",
+   259              Message: SARIFMessage{Text: blockMessage(u.startLine, u.endLine)},
+   260              Locations: []SARIFLocation{
+   261                  {
+   262                      PhysicalLocation: SARIFPhysicalLocation{
+   263                          ArtifactLocation: SARIFArtifactLocation{URI: sanitizeSARIFPath(u.path)},
+   264                          Region:           region,
+   265                      },
+   266                  },
+   267              },
+   268          })
    269      }
    270
+   271      return results
    272  }
    273
    274  // blockMessage returns a human-readable message for an uncovered block.
    275  // Uses singular "line" when startLine == endLine, plural "lines" otherwise.
    276  func blockMessage(startLine, endLine int) string {
+   277      if startLine == endLine {
+   278          return fmt.Sprintf("Block at line %d is not covered by tests", startLine)
+   279      }
+   280      return fmt.Sprintf("Block at lines %d-%d is not covered by tests", startLine, endLine)
    281  }
    282
    283  // parseBlockRange parses a gocover block key like "file.go:5.1,10.1" and returns
    284  // startLine=5 and endLine=10.
    285  func parseBlockRange(key string) (startLine, endLine int, err error) {
+   286      rangeStr := key
+   287      if lastColon := strings.LastIndex(key, ":"); lastColon >= 0 {
+   288          rangeStr = key[lastColon+1:]
+   289      }
    290
+   291      parts := strings.SplitN(rangeStr, ",", 2)
+   292      if len(parts) != 2 {
+   293          return 0, 0, fmt.Errorf("no comma in range %q", rangeStr)
+   294      }
    295
+   296      startParts := strings.SplitN(parts[0], ".", 2)
+   297      if len(startParts) < 1 {
-   298          return 0, 0, fmt.Errorf("invalid start in range %q", rangeStr)
-   299      }
+   300      startLine, err = strconv.Atoi(startParts[0])
+   301      if err != nil {
+   302          return 0, 0, fmt.Errorf("parsing start line in %q: %w", rangeStr, err)
+   303      }
    304
+   305      endParts := strings.SplitN(parts[1], ".", 2)
+   306      if len(endParts) < 1 {
-   307          return 0, 0, fmt.Errorf("invalid end in range %q", rangeStr)
-   308      }
+   309      endLine, err = strconv.Atoi(endParts[0])
+   310      if err != nil {
+   311          return 0, 0, fmt.Errorf("parsing end line in %q: %w", rangeStr, err)
+   312      }
    313
+   314      return startLine, endLine, nil
    315  }
    316
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

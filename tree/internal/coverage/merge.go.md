[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `merge.go`

# `internal/coverage/merge.go`

**100.0%** of statements covered: 162 of 162.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/merge.go) at `b4062a0`

## Uncovered lines

None.

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | no change | 100.0% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  // MergeResults combines multiple CoverageResults into one by merging
      4  // at the line/block level. A line is considered covered if it was hit
      5  // in ANY of the input reports. A metric that a report gives without
      6  // line details is added from its totals. Handles mixed formats (e.g.,
      7  // gocover + lcov in a monorepo) by separating block-based and line-based
      8  // results, merging each group, then combining the summaries.
      9  func MergeResults(results []*CoverageResult) *CoverageResult {
+    10      if len(results) == 0 {
+    11          return nil
+    12      }
+    13      if len(results) == 1 {
+    14          return results[0]
+    15      }
     16
     17      // Separate results by detail type
+    18      var lineBased, blockBased []*CoverageResult
+    19      for _, r := range results {
+    20          if r.BlockDetails != nil {
+    21              blockBased = append(blockBased, r)
+    22          } else {
+    23              lineBased = append(lineBased, r)
+    24          }
     25      }
     26
     27      // If all results use the same strategy, merge directly
+    28      if len(blockBased) == 0 {
+    29          return mergeLineBased(lineBased)
+    30      }
+    31      if len(lineBased) == 0 {
+    32          return mergeBlockBased(blockBased)
+    33      }
     34
     35      // Mixed formats — merge each group, then combine summaries
+    36      lineResult := mergeLineBased(lineBased)
+    37      blockResult := mergeBlockBased(blockBased)
+    38      return mergeSummaries([]*CoverageResult{lineResult, blockResult})
     39  }
     40
     41  // mergeLineBased merges results from line-based formats (LCOV, Cobertura, Clover, JaCoCo).
     42  func mergeLineBased(results []*CoverageResult) *CoverageResult {
+    43      merged := map[string]*FileLineDetail{}
+    44
+    45      for _, r := range results {
+    46          for file, detail := range r.FileDetails {
+    47              existing, ok := merged[file]
+    48              if !ok {
+    49                  existing = &FileLineDetail{
+    50                      Lines:     map[int]int64{},
+    51                      Branches:  map[string]int64{},
+    52                      Functions: map[string]int64{},
+    53                  }
+    54                  merged[file] = existing
+    55              }
+    56              existing.NoCounts = existing.NoCounts || detail.NoCounts
+    57
+    58              for line, count := range detail.Lines {
+    59                  if prev, exists := existing.Lines[line]; !exists || count > prev {
+    60                      existing.Lines[line] = count
+    61                  }
     62              }
+    63              for key, count := range detail.Branches {
+    64                  if prev, exists := existing.Branches[key]; !exists || count > prev {
+    65                      existing.Branches[key] = count
+    66                  }
     67              }
+    68              for name, count := range detail.Functions {
+    69                  if prev, exists := existing.Functions[name]; !exists || count > prev {
+    70                      existing.Functions[name] = count
+    71                  }
     72              }
     73          }
     74      }
     75
+    76      result := computeLineBasedSummary(merged)
+    77      for _, r := range results {
+    78          result.Line = addTotalsWithoutDetails(result.Line, r.Line, detailsHold(r.FileDetails, func(d *FileLineDetail) bool { return len(d.Lines) > 0 }))
+    79          result.Branch = addTotalsWithoutDetails(result.Branch, r.Branch, detailsHold(r.FileDetails, func(d *FileLineDetail) bool { return len(d.Branches) > 0 }))
+    80          result.Function = addTotalsWithoutDetails(result.Function, r.Function, detailsHold(r.FileDetails, func(d *FileLineDetail) bool { return len(d.Functions) > 0 }))
     81      }
+    82      return result
     83  }
     84
     85  func detailsHold(details map[string]*FileLineDetail, holds func(*FileLineDetail) bool) bool {
+    86      for _, d := range details {
+    87          if holds(d) {
+    88              return true
+    89          }
     90      }
+    91      return false
     92  }
     93
     94  func addTotalsWithoutDetails(merged, reported *Metric, detailed bool) *Metric {
+    95      if detailed || reported == nil || reported.Total <= 0 {
+    96          return merged
+    97      }
+    98      if merged == nil {
+    99          return &Metric{Hit: reported.Hit, Total: reported.Total}
+   100      }
+   101      return &Metric{Hit: merged.Hit + reported.Hit, Total: merged.Total + reported.Total}
    102  }
    103
    104  // mergeBlockBased merges results from gocover (block-based format).
    105  func mergeBlockBased(results []*CoverageResult) *CoverageResult {
+   106      merged := map[string]map[string]*BlockEntry{}
+   107      var setMode bool
+   108
+   109      for _, r := range results {
+   110          setMode = setMode || r.GoSetMode
+   111          for file, blocks := range r.BlockDetails {
+   112              existing, ok := merged[file]
+   113              if !ok {
+   114                  existing = map[string]*BlockEntry{}
+   115                  merged[file] = existing
+   116              }
    117
+   118              for key, block := range blocks {
+   119                  if eb, ok := existing[key]; ok {
+   120                      if block.Count > eb.Count {
+   121                          eb.Count = block.Count
+   122                      }
    123                  } else {
+   124                      existing[key] = &BlockEntry{Stmts: block.Stmts, Count: block.Count}
+   125                  }
    126              }
    127          }
    128      }
    129
+   130      result := computeBlockBasedSummary(merged)
+   131      result.GoSetMode = setMode
+   132      return result
    133  }
    134
    135  // computeLineBasedSummary recomputes summary metrics from merged line-level data.
    136  func computeLineBasedSummary(merged map[string]*FileLineDetail) *CoverageResult {
+   137      var totalLines, hitLines int64
+   138      var totalBranches, hitBranches int64
+   139      var totalFuncs, hitFuncs int64
+   140      var hasBranches, hasFuncs bool
+   141
+   142      var files []FileCoverage
+   143
+   144      for path, detail := range merged {
+   145          var fileLines, fileHitLines int64
+   146          for _, count := range detail.Lines {
+   147              totalLines++
+   148              fileLines++
+   149              if count > 0 {
+   150                  hitLines++
+   151                  fileHitLines++
+   152              }
    153          }
    154
+   155          fc := FileCoverage{Path: path}
+   156          if fileLines > 0 {
+   157              fc.Line = &Metric{Hit: fileHitLines, Total: fileLines}
+   158          }
    159
+   160          var fileBranches, fileHitBranches int64
+   161          for _, count := range detail.Branches {
+   162              totalBranches++
+   163              fileBranches++
+   164              hasBranches = true
+   165              if count > 0 {
+   166                  hitBranches++
+   167                  fileHitBranches++
+   168              }
    169          }
+   170          if fileBranches > 0 {
+   171              fc.Branch = &Metric{Hit: fileHitBranches, Total: fileBranches}
+   172          }
    173
+   174          var fileFuncs, fileHitFuncs int64
+   175          for _, count := range detail.Functions {
+   176              totalFuncs++
+   177              fileFuncs++
+   178              hasFuncs = true
+   179              if count > 0 {
+   180                  hitFuncs++
+   181                  fileHitFuncs++
+   182              }
    183          }
+   184          if fileFuncs > 0 {
+   185              fc.Function = &Metric{Hit: fileHitFuncs, Total: fileFuncs}
+   186          }
    187
+   188          files = append(files, fc)
    189      }
    190
+   191      result := &CoverageResult{
+   192          Files:       files,
+   193          FileDetails: merged,
+   194      }
    195
+   196      if totalLines > 0 {
+   197          result.Line = &Metric{Hit: hitLines, Total: totalLines}
+   198      }
+   199      if hasBranches {
+   200          result.Branch = &Metric{Hit: hitBranches, Total: totalBranches}
+   201      }
+   202      if hasFuncs {
+   203          result.Function = &Metric{Hit: hitFuncs, Total: totalFuncs}
+   204      }
    205
+   206      return result
    207  }
    208
    209  // mergeSummaries combines results from different format families (e.g., line-based
    210  // and block-based) by additively combining their summary metrics.
    211  func mergeSummaries(results []*CoverageResult) *CoverageResult {
+   212      merged := &CoverageResult{}
+   213
+   214      var totalLines, hitLines int64
+   215      var totalBranches, hitBranches int64
+   216      var totalFuncs, hitFuncs int64
+   217      var hasLine, hasBranch, hasFunc bool
+   218
+   219      for _, r := range results {
+   220          if r.Line != nil {
+   221              hasLine = true
+   222              totalLines += r.Line.Total
+   223              hitLines += r.Line.Hit
+   224          }
+   225          if r.Branch != nil {
+   226              hasBranch = true
+   227              totalBranches += r.Branch.Total
+   228              hitBranches += r.Branch.Hit
+   229          }
+   230          if r.Function != nil {
+   231              hasFunc = true
+   232              totalFuncs += r.Function.Total
+   233              hitFuncs += r.Function.Hit
+   234          }
+   235          merged.Files = append(merged.Files, r.Files...)
+   236          merged.GoSetMode = merged.GoSetMode || r.GoSetMode
+   237
    238          // Preserve detail data from each group
+   239          if r.FileDetails != nil {
+   240              if merged.FileDetails == nil {
+   241                  merged.FileDetails = map[string]*FileLineDetail{}
+   242              }
+   243              for k, v := range r.FileDetails {
+   244                  merged.FileDetails[k] = v
+   245              }
    246          }
+   247          if r.BlockDetails != nil {
+   248              if merged.BlockDetails == nil {
+   249                  merged.BlockDetails = map[string]map[string]*BlockEntry{}
+   250              }
+   251              for k, v := range r.BlockDetails {
+   252                  merged.BlockDetails[k] = v
+   253              }
    254          }
    255      }
    256
+   257      if hasLine {
+   258          merged.Line = &Metric{Hit: hitLines, Total: totalLines}
+   259      }
+   260      if hasBranch {
+   261          merged.Branch = &Metric{Hit: hitBranches, Total: totalBranches}
+   262      }
+   263      if hasFunc {
+   264          merged.Function = &Metric{Hit: hitFuncs, Total: totalFuncs}
+   265      }
    266
+   267      return merged
    268  }
    269
    270  // computeBlockBasedSummary recomputes summary metrics from merged gocover block data.
    271  func computeBlockBasedSummary(merged map[string]map[string]*BlockEntry) *CoverageResult {
+   272      var totalStmts, coveredStmts int64
+   273
+   274      var files []FileCoverage
+   275
+   276      for path, blocks := range merged {
+   277          var fileTotal, fileCovered int64
+   278          for _, block := range blocks {
+   279              totalStmts += block.Stmts
+   280              fileTotal += block.Stmts
+   281              if block.Count > 0 {
+   282                  coveredStmts += block.Stmts
+   283                  fileCovered += block.Stmts
+   284              }
    285          }
+   286          files = append(files, FileCoverage{
+   287              Path: path,
+   288              Line: &Metric{Hit: fileCovered, Total: fileTotal},
+   289          })
    290      }
    291
+   292      return &CoverageResult{
+   293          Line:         &Metric{Hit: coveredStmts, Total: totalStmts},
+   294          Files:        files,
+   295          BlockDetails: merged,
+   296      }
    297  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

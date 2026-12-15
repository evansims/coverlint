[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `merge.go`

# `internal/coverage/merge.go`

**100.0%** of statements covered: 145 of 145.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/merge.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  // MergeResults combines multiple CoverageResults into one by merging
      4  // at the line/block level. A line is considered covered if it was hit
      5  // in ANY of the input reports. Handles mixed formats (e.g., gocover +
      6  // lcov in a monorepo) by separating block-based and line-based results,
      7  // merging each group, then combining the summaries.
      8  func MergeResults(results []*CoverageResult) *CoverageResult {
+     9      if len(results) == 0 {
+    10          return nil
+    11      }
+    12      if len(results) == 1 {
+    13          return results[0]
+    14      }
     15
     16      // Separate results by detail type
+    17      var lineBased, blockBased []*CoverageResult
+    18      for _, r := range results {
+    19          if r.BlockDetails != nil {
+    20              blockBased = append(blockBased, r)
+    21          } else {
+    22              lineBased = append(lineBased, r)
+    23          }
     24      }
     25
     26      // If all results use the same strategy, merge directly
+    27      if len(blockBased) == 0 {
+    28          return mergeLineBased(lineBased)
+    29      }
+    30      if len(lineBased) == 0 {
+    31          return mergeBlockBased(blockBased)
+    32      }
     33
     34      // Mixed formats — merge each group, then combine summaries
+    35      lineResult := mergeLineBased(lineBased)
+    36      blockResult := mergeBlockBased(blockBased)
+    37      return mergeSummaries([]*CoverageResult{lineResult, blockResult})
     38  }
     39
     40  // mergeLineBased merges results from line-based formats (LCOV, Cobertura, Clover, JaCoCo).
     41  func mergeLineBased(results []*CoverageResult) *CoverageResult {
+    42      merged := map[string]*FileLineDetail{}
+    43
+    44      for _, r := range results {
+    45          for file, detail := range r.FileDetails {
+    46              existing, ok := merged[file]
+    47              if !ok {
+    48                  existing = &FileLineDetail{
+    49                      Lines:     map[int]int64{},
+    50                      Branches:  map[string]int64{},
+    51                      Functions: map[string]int64{},
+    52                  }
+    53                  merged[file] = existing
+    54              }
+    55              existing.NoCounts = existing.NoCounts || detail.NoCounts
+    56
+    57              for line, count := range detail.Lines {
+    58                  if prev, exists := existing.Lines[line]; !exists || count > prev {
+    59                      existing.Lines[line] = count
+    60                  }
     61              }
+    62              for key, count := range detail.Branches {
+    63                  if prev, exists := existing.Branches[key]; !exists || count > prev {
+    64                      existing.Branches[key] = count
+    65                  }
     66              }
+    67              for name, count := range detail.Functions {
+    68                  if prev, exists := existing.Functions[name]; !exists || count > prev {
+    69                      existing.Functions[name] = count
+    70                  }
     71              }
     72          }
     73      }
     74
+    75      return computeLineBasedSummary(merged)
     76  }
     77
     78  // mergeBlockBased merges results from gocover (block-based format).
     79  func mergeBlockBased(results []*CoverageResult) *CoverageResult {
+    80      merged := map[string]map[string]*BlockEntry{}
+    81      var setMode bool
+    82
+    83      for _, r := range results {
+    84          setMode = setMode || r.GoSetMode
+    85          for file, blocks := range r.BlockDetails {
+    86              existing, ok := merged[file]
+    87              if !ok {
+    88                  existing = map[string]*BlockEntry{}
+    89                  merged[file] = existing
+    90              }
     91
+    92              for key, block := range blocks {
+    93                  if eb, ok := existing[key]; ok {
+    94                      if block.Count > eb.Count {
+    95                          eb.Count = block.Count
+    96                      }
     97                  } else {
+    98                      existing[key] = &BlockEntry{Stmts: block.Stmts, Count: block.Count}
+    99                  }
    100              }
    101          }
    102      }
    103
+   104      result := computeBlockBasedSummary(merged)
+   105      result.GoSetMode = setMode
+   106      return result
    107  }
    108
    109  // computeLineBasedSummary recomputes summary metrics from merged line-level data.
    110  func computeLineBasedSummary(merged map[string]*FileLineDetail) *CoverageResult {
+   111      var totalLines, hitLines int64
+   112      var totalBranches, hitBranches int64
+   113      var totalFuncs, hitFuncs int64
+   114      var hasBranches, hasFuncs bool
+   115
+   116      var files []FileCoverage
+   117
+   118      for path, detail := range merged {
+   119          var fileLines, fileHitLines int64
+   120          for _, count := range detail.Lines {
+   121              totalLines++
+   122              fileLines++
+   123              if count > 0 {
+   124                  hitLines++
+   125                  fileHitLines++
+   126              }
    127          }
    128
+   129          fc := FileCoverage{Path: path}
+   130          if fileLines > 0 {
+   131              fc.Line = &Metric{Hit: fileHitLines, Total: fileLines}
+   132          }
    133
+   134          var fileBranches, fileHitBranches int64
+   135          for _, count := range detail.Branches {
+   136              totalBranches++
+   137              fileBranches++
+   138              hasBranches = true
+   139              if count > 0 {
+   140                  hitBranches++
+   141                  fileHitBranches++
+   142              }
    143          }
+   144          if fileBranches > 0 {
+   145              fc.Branch = &Metric{Hit: fileHitBranches, Total: fileBranches}
+   146          }
    147
+   148          var fileFuncs, fileHitFuncs int64
+   149          for _, count := range detail.Functions {
+   150              totalFuncs++
+   151              fileFuncs++
+   152              hasFuncs = true
+   153              if count > 0 {
+   154                  hitFuncs++
+   155                  fileHitFuncs++
+   156              }
    157          }
+   158          if fileFuncs > 0 {
+   159              fc.Function = &Metric{Hit: fileHitFuncs, Total: fileFuncs}
+   160          }
    161
+   162          files = append(files, fc)
    163      }
    164
+   165      result := &CoverageResult{
+   166          Files:       files,
+   167          FileDetails: merged,
+   168      }
    169
+   170      if totalLines > 0 {
+   171          result.Line = &Metric{Hit: hitLines, Total: totalLines}
+   172      }
+   173      if hasBranches {
+   174          result.Branch = &Metric{Hit: hitBranches, Total: totalBranches}
+   175      }
+   176      if hasFuncs {
+   177          result.Function = &Metric{Hit: hitFuncs, Total: totalFuncs}
+   178      }
    179
+   180      return result
    181  }
    182
    183  // mergeSummaries combines results from different format families (e.g., line-based
    184  // and block-based) by additively combining their summary metrics. Since files from
    185  // different formats never overlap, no deduplication is needed.
    186  func mergeSummaries(results []*CoverageResult) *CoverageResult {
+   187      merged := &CoverageResult{}
+   188
+   189      var totalLines, hitLines int64
+   190      var totalBranches, hitBranches int64
+   191      var totalFuncs, hitFuncs int64
+   192      var hasLine, hasBranch, hasFunc bool
+   193
+   194      for _, r := range results {
+   195          if r.Line != nil {
+   196              hasLine = true
+   197              totalLines += r.Line.Total
+   198              hitLines += r.Line.Hit
+   199          }
+   200          if r.Branch != nil {
+   201              hasBranch = true
+   202              totalBranches += r.Branch.Total
+   203              hitBranches += r.Branch.Hit
+   204          }
+   205          if r.Function != nil {
+   206              hasFunc = true
+   207              totalFuncs += r.Function.Total
+   208              hitFuncs += r.Function.Hit
+   209          }
+   210          merged.Files = append(merged.Files, r.Files...)
+   211          merged.GoSetMode = merged.GoSetMode || r.GoSetMode
+   212
    213          // Preserve detail data from each group
+   214          if r.FileDetails != nil {
+   215              if merged.FileDetails == nil {
+   216                  merged.FileDetails = map[string]*FileLineDetail{}
+   217              }
+   218              for k, v := range r.FileDetails {
+   219                  merged.FileDetails[k] = v
+   220              }
    221          }
+   222          if r.BlockDetails != nil {
+   223              if merged.BlockDetails == nil {
+   224                  merged.BlockDetails = map[string]map[string]*BlockEntry{}
+   225              }
+   226              for k, v := range r.BlockDetails {
+   227                  merged.BlockDetails[k] = v
+   228              }
    229          }
    230      }
    231
+   232      if hasLine {
+   233          merged.Line = &Metric{Hit: hitLines, Total: totalLines}
+   234      }
+   235      if hasBranch {
+   236          merged.Branch = &Metric{Hit: hitBranches, Total: totalBranches}
+   237      }
+   238      if hasFunc {
+   239          merged.Function = &Metric{Hit: hitFuncs, Total: totalFuncs}
+   240      }
    241
+   242      return merged
    243  }
    244
    245  // computeBlockBasedSummary recomputes summary metrics from merged gocover block data.
    246  func computeBlockBasedSummary(merged map[string]map[string]*BlockEntry) *CoverageResult {
+   247      var totalStmts, coveredStmts int64
+   248
+   249      var files []FileCoverage
+   250
+   251      for path, blocks := range merged {
+   252          var fileTotal, fileCovered int64
+   253          for _, block := range blocks {
+   254              totalStmts += block.Stmts
+   255              fileTotal += block.Stmts
+   256              if block.Count > 0 {
+   257                  coveredStmts += block.Stmts
+   258                  fileCovered += block.Stmts
+   259              }
    260          }
+   261          files = append(files, FileCoverage{
+   262              Path: path,
+   263              Line: &Metric{Hit: fileCovered, Total: fileTotal},
+   264          })
    265      }
    266
+   267      return &CoverageResult{
+   268          Line:         &Metric{Hit: coveredStmts, Total: totalStmts},
+   269          Files:        files,
+   270          BlockDetails: merged,
+   271      }
    272  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

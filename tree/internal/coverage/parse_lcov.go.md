[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `parse_lcov.go`

# `internal/coverage/parse_lcov.go`

**100.0%** of statements covered: 154 of 154.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/parse_lcov.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "bufio"
      5      "bytes"
      6      "fmt"
      7      "strconv"
      8      "strings"
      9  )
     10
     11  func parseLcov(data []byte) (*CoverageResult, error) {
+    12      scanner := bufio.NewScanner(bytes.NewReader(data))
+    13
+    14      var hasRecords bool
+    15
     16      // Per-file detail tracking for merge support
+    17      fileDetails := map[string]*FileLineDetail{}
+    18      var currentFile string
+    19      var currentDetail *FileLineDetail
+    20      var hasDetailLines bool // tracks if any DA/BRDA/FNDA lines were found
+    21
     22      // Summary-line fallback tracking (for files without DA lines)
+    23      type fileSummary struct {
+    24          lf, lh, brf, brh, fnf, fnh int64
+    25      }
+    26      fileSummaries := map[string]*fileSummary{}
+    27      var currentSummary *fileSummary
+    28
+    29      ensureDetail := func() {
+    30          if currentDetail != nil {
+    31              return
+    32          }
+    33          currentDetail = &FileLineDetail{
+    34              Lines:     map[int]int64{},
+    35              Branches:  map[string]int64{},
+    36              Functions: map[string]int64{},
+    37          }
     38      }
     39
+    40      ensureSummary := func() {
+    41          if currentSummary != nil {
+    42              return
+    43          }
+    44          currentSummary = &fileSummary{}
     45      }
     46
+    47      flushFile := func() {
+    48          if currentFile == "" {
+    49              return
+    50          }
+    51          if currentDetail != nil {
+    52              if existing, ok := fileDetails[currentFile]; ok {
     53                  // Merge into existing record using max-count semantics
+    54                  for lineNum, count := range currentDetail.Lines {
+    55                      if count > existing.Lines[lineNum] {
+    56                          existing.Lines[lineNum] = count
+    57                      }
     58                  }
+    59                  for key, count := range currentDetail.Branches {
+    60                      if count > existing.Branches[key] {
+    61                          existing.Branches[key] = count
+    62                      }
     63                  }
+    64                  for key, count := range currentDetail.Functions {
+    65                      if count > existing.Functions[key] {
+    66                          existing.Functions[key] = count
+    67                      }
     68                  }
     69              } else {
+    70                  fileDetails[currentFile] = currentDetail
+    71              }
     72          }
+    73          if currentSummary != nil {
+    74              if existing, ok := fileSummaries[currentFile]; ok {
     75                  // Accumulate summary counts for duplicate files
+    76                  existing.lf += currentSummary.lf
+    77                  existing.lh += currentSummary.lh
+    78                  existing.brf += currentSummary.brf
+    79                  existing.brh += currentSummary.brh
+    80                  existing.fnf += currentSummary.fnf
+    81                  existing.fnh += currentSummary.fnh
+    82              } else {
+    83                  fileSummaries[currentFile] = currentSummary
+    84              }
     85          }
+    86          currentFile = ""
+    87          currentDetail = nil
+    88          currentSummary = nil
     89      }
     90
+    91      for scanner.Scan() {
+    92          line := strings.TrimSpace(scanner.Text())
+    93          if line == "" {
+    94              continue
     95          }
+    96          if line == "end_of_record" {
+    97              flushFile()
+    98              continue
     99          }
    100
+   101          parts := strings.SplitN(line, ":", 2)
+   102          if len(parts) != 2 {
+   103              continue
    104          }
    105
+   106          key := parts[0]
+   107          val := parts[1]
+   108
+   109          switch key {
    110          case "SF":
+   111              currentFile = val
+   112              ensureDetail()
+   113              ensureSummary()
+   114              hasRecords = true
    115
    116          case "DA":
    117              // DA:line_number,execution_count
+   118              daParts := strings.SplitN(val, ",", 2)
+   119              if len(daParts) != 2 {
+   120                  continue
    121              }
+   122              lineNum, err := strconv.Atoi(daParts[0])
+   123              if err != nil {
+   124                  continue
    125              }
+   126              count, err := strconv.ParseInt(daParts[1], 10, 64)
+   127              if err != nil {
+   128                  continue
    129              }
+   130              ensureDetail()
+   131              currentDetail.Lines[lineNum] = count
+   132              hasDetailLines = true
    133
    134          case "BRDA":
    135              // BRDA:line,block,branch,taken  (taken may be "-" for not executed)
+   136              brdaParts := strings.SplitN(val, ",", 4)
+   137              if len(brdaParts) != 4 {
+   138                  continue
    139              }
+   140              taken := brdaParts[3]
+   141              var count int64
+   142              if taken != "-" {
+   143                  n, err := strconv.ParseInt(taken, 10, 64)
+   144                  if err != nil {
+   145                      continue
    146                  }
+   147                  count = n
    148              }
+   149              branchKey := brdaParts[0] + ":" + brdaParts[1] + ":" + brdaParts[2]
+   150              ensureDetail()
+   151              currentDetail.Branches[branchKey] = count
+   152              hasDetailLines = true
    153
    154          case "FNDA":
    155              // FNDA:execution_count,function_name
+   156              fndaParts := strings.SplitN(val, ",", 2)
+   157              if len(fndaParts) != 2 {
+   158                  continue
    159              }
+   160              count, err := strconv.ParseInt(fndaParts[0], 10, 64)
+   161              if err != nil {
+   162                  continue
    163              }
+   164              ensureDetail()
+   165              currentDetail.Functions[fndaParts[1]] = count
+   166              hasDetailLines = true
    167
    168          case "FN":
    169              // FN:line_number,function_name — defines a function (count from FNDA)
+   170              fnParts := strings.SplitN(val, ",", 2)
+   171              if len(fnParts) != 2 {
+   172                  continue
    173              }
+   174              ensureDetail()
+   175              // Register function with 0 count if not yet seen
+   176              if _, ok := currentDetail.Functions[fnParts[1]]; !ok {
+   177                  currentDetail.Functions[fnParts[1]] = 0
+   178              }
    179
    180          // Summary lines — used as fallback when no DA lines present
    181          case "LF":
+   182              n, _ := strconv.ParseInt(val, 10, 64)
+   183              ensureSummary()
+   184              currentSummary.lf = n
    185          case "LH":
+   186              n, _ := strconv.ParseInt(val, 10, 64)
+   187              ensureSummary()
+   188              currentSummary.lh = n
    189          case "BRF":
+   190              n, _ := strconv.ParseInt(val, 10, 64)
+   191              ensureSummary()
+   192              currentSummary.brf = n
    193          case "BRH":
+   194              n, _ := strconv.ParseInt(val, 10, 64)
+   195              ensureSummary()
+   196              currentSummary.brh = n
    197          case "FNF":
+   198              n, _ := strconv.ParseInt(val, 10, 64)
+   199              ensureSummary()
+   200              currentSummary.fnf = n
    201          case "FNH":
+   202              n, _ := strconv.ParseInt(val, 10, 64)
+   203              ensureSummary()
+   204              currentSummary.fnh = n
    205          }
    206      }
    207
    208      // Flush last file if no trailing end_of_record
+   209      flushFile()
+   210
+   211      if err := scanner.Err(); err != nil {
+   212          return nil, fmt.Errorf("reading lcov data: %w", err)
+   213      }
    214
+   215      if !hasRecords {
+   216          return nil, fmt.Errorf("lcov: no coverage records found")
+   217      }
    218
    219      // If we have detail lines (DA/BRDA/FNDA), compute summaries from them
+   220      if hasDetailLines {
+   221          return computeLineBasedSummary(fileDetails), nil
+   222      }
    223
    224      // Fallback: use summary lines (LF/LH/BRF/BRH/FNF/FNH)
+   225      var totalLines, hitLines int64
+   226      var totalBranches, hitBranches int64
+   227      var totalFuncs, hitFuncs int64
+   228      var hasBranch, hasFunc bool
+   229
+   230      for path, s := range fileSummaries {
+   231          if err := validateMetrics("lcov", fileScope(path),
+   232              &Metric{Hit: s.lh, Total: s.lf},
+   233              &Metric{Hit: s.brh, Total: s.brf},
+   234              &Metric{Hit: s.fnh, Total: s.fnf},
+   235          ); err != nil {
+   236              return nil, err
+   237          }
+   238          totalLines += s.lf
+   239          hitLines += s.lh
+   240          if s.brf > 0 {
+   241              hasBranch = true
+   242              totalBranches += s.brf
+   243              hitBranches += s.brh
+   244          }
+   245          if s.fnf > 0 {
+   246              hasFunc = true
+   247              totalFuncs += s.fnf
+   248              hitFuncs += s.fnh
+   249          }
    250      }
    251
+   252      result := &CoverageResult{}
+   253      if totalLines > 0 {
+   254          result.Line = &Metric{Hit: hitLines, Total: totalLines}
+   255      }
+   256      if hasBranch && totalBranches > 0 {
+   257          result.Branch = &Metric{Hit: hitBranches, Total: totalBranches}
+   258      }
+   259      if hasFunc && totalFuncs > 0 {
+   260          result.Function = &Metric{Hit: hitFuncs, Total: totalFuncs}
+   261      }
    262
+   263      if err := validateResult("lcov", result); err != nil {
+   264          return nil, err
+   265      }
    266
+   267      return result, nil
    268  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `coverage.go`

# `internal/coverage/coverage.go`

**97.1%** of statements covered: 231 of 238. 14 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go) at `2ce9a81`

## Uncovered lines

[24-25](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L24-L25), [30-31](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L30-L31), [38-39](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L38-L39), [105-106](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L105-L106), [251-252](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L251-L252), [284-285](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L284-L285), [366-367](https://github.com/evansims/coverlint/blob/2ce9a81a6239e556c26324e08418a97598466a32/internal/coverage/coverage.go#L366-L367)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | ▲ 0.1 | 97.1% | [#62 feat\(sarif\): name files by their repository path](https://github.com/evansims/coverlint/pull/62) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "encoding/json"
      5      "fmt"
      6      "io"
      7      "os"
      8      "path/filepath"
      9      "strings"
     10  )
     11
     12  // maxCoverageFileSize is the maximum allowed size for a coverage report file (50 MB).
     13  const maxCoverageFileSize = 50 * 1024 * 1024
     14
     15  // readCoverageFile reads a coverage file with size validation.
     16  // Uses a single file handle to avoid TOCTOU between size check and read.
     17  func readCoverageFile(path string) (data []byte, err error) {
+    18      f, err := os.Open(path)
+    19      if err != nil {
+    20          return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
+    21      }
+    22      defer func() {
+    23          if cerr := f.Close(); cerr != nil && err == nil {
-    24              err = fmt.Errorf("closing coverage file %q: %w", path, cerr)
-    25          }
     26      }()
     27
+    28      info, err := f.Stat()
+    29      if err != nil {
-    30          return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
-    31      }
+    32      if info.Size() > maxCoverageFileSize {
+    33          return nil, fmt.Errorf("coverage file %q exceeds maximum size of %d bytes (%d bytes)", path, maxCoverageFileSize, info.Size())
+    34      }
     35
+    36      data, err = io.ReadAll(f)
+    37      if err != nil {
-    38          return nil, fmt.Errorf("reading coverage file %q: %w", path, err)
-    39      }
+    40      return data, nil
     41  }
     42
     43  // formatResult pairs a format name with its parsed coverage results.
     44  type formatResult struct {
     45      Format  string
     46      Results []*CoverageResult
     47  }
     48
     49  var stdout io.Writer = os.Stdout
     50
     51  // Run is the main entry point for the coverage action.
     52  func Run() error {
+    53      inp, err := ParseInputs()
+    54      if err != nil {
+    55          return &ConfigError{Message: err.Error(), Cause: err}
+    56      }
     57
+    58      annotator := NewAnnotator(inp.Annotations, stdout)
+    59
     60      // Parse coverage files grouped by format
+    61      var perFormat []formatResult
+    62
+    63      if strings.TrimSpace(inp.Path) == "" && inp.AutoFormat {
     64          // Both format and path auto-discovered
+    65          discovered, err := DiscoverAllReports(inp.WorkDir)
+    66          if err != nil {
+    67              return &ConfigError{Message: err.Error(), Cause: err}
+    68          }
+    69          annotator.Emit("notice", fmt.Sprintf("auto-discovered %d report(s): %s",
+    70              len(discovered), strings.Join(discovered, ", ")))
+    71
+    72          perFormat, err = parseWithFormats(discovered, inp.Formats, inp.WorkDir)
+    73          if err != nil {
+    74              return &ConfigError{Message: err.Error(), Cause: err}
+    75          }
     76
+    77          var detectedFormats []string
+    78          for _, fr := range perFormat {
+    79              detectedFormats = append(detectedFormats, fr.Format)
+    80          }
+    81          annotator.Emit("notice", fmt.Sprintf("auto-detected format(s): %s",
+    82              strings.Join(detectedFormats, ", ")))
+    83      } else if strings.TrimSpace(inp.Path) == "" {
     84          // Explicit formats, auto-discover paths per format
+    85          for _, format := range inp.Formats {
+    86              results, err := discoverAndParse(format, inp.WorkDir, annotator)
+    87              if err != nil {
+    88                  return &ConfigError{Message: err.Error(), Cause: err}
+    89              }
+    90              perFormat = append(perFormat, formatResult{Format: format, Results: results})
     91          }
     92      } else {
     93          // Explicit paths: resolve once, then route each file to matching parser
+    94          resolved, err := ResolvePaths(inp.Path, inp.WorkDir)
+    95          if err != nil {
+    96              return &ConfigError{Message: err.Error(), Cause: err}
+    97          }
+    98          perFormat, err = parseWithFormats(resolved, inp.Formats, inp.WorkDir)
+    99          if err != nil {
+   100              return &ConfigError{Message: err.Error(), Cause: err}
+   101          }
    102      }
    103
+   104      if len(perFormat) == 0 {
-   105          return &ConfigError{Message: "no coverage reports were parsed"}
-   106      }
    107
    108      // Build per-format merged results and entry results
+   109      multiFormat := len(perFormat) > 1
+   110      var allParsed []*CoverageResult
+   111      var entryResults []EntryResult
+   112
+   113      for _, fr := range perFormat {
+   114          allParsed = append(allParsed, fr.Results...)
+   115
+   116          if multiFormat {
+   117              entry := buildEntryResult(fr.Format, MergeResults(fr.Results), inp.Threshold.Weights)
+   118              entry.Passed = true // per-format rows don't show pass/fail
+   119              entryResults = append(entryResults, entry)
+   120          }
    121      }
    122
    123      // Merge all results for the combined/total result
+   124      combined := MergeResults(allParsed)
+   125      if len(allParsed) > 1 {
+   126          annotator.Emit("notice", fmt.Sprintf("merged %d coverage reports", len(allParsed)))
+   127      }
+   128      cr := CheckThresholds(combined, &inp.Threshold)
+   129      hasThresholds := inp.Threshold.MinCoverage != nil || inp.Threshold.Line != nil || inp.Threshold.Branch != nil || inp.Threshold.Function != nil
+   130
    131      // Single-format: label the row with the format name; multi-format: "Total"
+   132      var totalLabel string
+   133      if multiFormat {
+   134          totalLabel = "Total"
+   135      } else {
+   136          totalLabel = perFormat[0].Format
+   137      }
+   138      totalEntry := buildEntryResult(totalLabel, combined, inp.Threshold.Weights)
+   139
    140      // Collect actual format names for messages
+   141      var formatNames []string
+   142      for _, fr := range perFormat {
+   143          formatNames = append(formatNames, fr.Format)
+   144      }
    145
+   146      for _, s := range cr.Skipped {
+   147          annotator.Emit("notice", fmt.Sprintf("%s: %s threshold configured but not reported by %s format, so it was skipped",
+   148              s.Entry, s.Metric, strings.Join(formatNames, ", ")))
+   149      }
    150
    151      // Emit annotations
+   152      for _, v := range cr.Violations {
+   153          annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(v))
+   154      }
    155
+   156      patchResult, patchErr := computePatch(inp, combined)
+   157      var patchFailure *Violation
+   158      if patchResult != nil {
+   159          if v, failed := patchViolation(patchResult, inp.MinPatch); failed {
+   160              patchFailure = &v
+   161          }
    162      }
    163
+   164      if cr.Passed && patchFailure == nil {
+   165          var parts []string
+   166          if totalEntry.Score != nil {
+   167              parts = append(parts, fmt.Sprintf("score %.1f%%", *totalEntry.Score))
+   168          }
+   169          if totalEntry.Line != nil {
+   170              parts = append(parts, fmt.Sprintf("line %.1f%%", *totalEntry.Line))
+   171          }
+   172          if totalEntry.Branch != nil {
+   173              parts = append(parts, fmt.Sprintf("branch %.1f%%", *totalEntry.Branch))
+   174          }
+   175          if totalEntry.Function != nil {
+   176              parts = append(parts, fmt.Sprintf("function %.1f%%", *totalEntry.Function))
+   177          }
+   178          if hasThresholds && len(parts) > 0 {
+   179              msg := fmt.Sprintf("coverage: %s (all minimums met)", strings.Join(parts, ", "))
+   180              annotator.Emit("notice", msg)
+   181          } else if len(parts) > 0 {
+   182              annotator.Emit("notice", fmt.Sprintf("coverage: %s", strings.Join(parts, ", ")))
+   183          }
    184      }
    185
    186      // Baseline comparison (before writing outputs so cr.Passed reflects delta violations)
+   187      if inp.Baseline != "" {
+   188          prev, loadErr := LoadBaseline(inp.Baseline)
+   189          if loadErr != nil {
+   190              annotator.Emit("warning", fmt.Sprintf("failed to load baseline: %v", loadErr))
+   191          } else {
+   192              deltaViolations := CompareBaseline(prev, cr.Score, inp.MinDelta)
+   193              if len(deltaViolations) > 0 {
+   194                  cr.Violations = append(cr.Violations, deltaViolations...)
+   195                  cr.Passed = false
+   196                  for _, v := range deltaViolations {
+   197                      annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(v))
+   198                  }
    199              }
    200          }
+   201      } else if inp.MinDelta != nil {
+   202          annotator.Emit("warning", "min-delta is set but no baseline was provided, so the delta comparison was skipped")
+   203      }
    204
+   205      if patchErr != nil {
+   206          annotator.Emit("warning", fmt.Sprintf("changed-line coverage skipped: %v", patchErr))
+   207      }
+   208      var sections []string
+   209      if patchResult != nil {
+   210          if patchFailure != nil {
+   211              cr.Violations = append(cr.Violations, *patchFailure)
+   212              cr.Passed = false
+   213              annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(*patchFailure))
+   214          }
+   215          emitPatchAnnotations(annotator, patchResult)
+   216          sections = append(sections, patchSummary(patchResult, inp.MinPatch))
    217      }
    218
+   219      totalEntry.Passed = cr.Passed
+   220
+   221      var resultsForOutput []EntryResult
+   222      var totalForSummary *EntryResult
+   223      if multiFormat {
+   224          resultsForOutput = entryResults
+   225          totalForSummary = &totalEntry
+   226      } else {
+   227          resultsForOutput = []EntryResult{totalEntry}
+   228      }
    229
    230      // Compute suggestions if enabled
+   231      var suggestions []Suggestion
+   232      if inp.Suggestions && len(combined.Files) > 0 {
+   233          suggestions = RankSuggestions(combined.Files)
+   234      }
    235
    236      // Generate SARIF report if configured
+   237      var sarifJSON string
+   238      if inp.SARIFMaxResults > 0 {
+   239          repoPath, ok := sarifRepoPaths(inp, combined)
+   240          if !ok {
+   241              annotator.Emit("warning", "SARIF uses the paths in the coverage report, because the repository's file list could not be read")
+   242          }
+   243          sarifDoc, leftOut := GenerateSARIF(combined.FileDetails, combined.BlockDetails, inp.SARIFMaxResults, inp.ToolVersion, repoPath)
+   244          if leftOut == 1 {
+   245              annotator.Emit("notice", "SARIF left out 1 file that matches no single file in the repository")
+   246          } else if leftOut > 1 {
+   247              annotator.Emit("notice", fmt.Sprintf("SARIF left out %d files that match no single file in the repository", leftOut))
+   248          }
+   249          sarifBytes, merr := json.MarshalIndent(sarifDoc, "", "  ")
+   250          if merr != nil {
-   251              annotator.Emit("warning", fmt.Sprintf("failed to marshal SARIF: %v", merr))
-   252          } else {
+   253              sarifJSON = string(sarifBytes)
+   254              annotator.Emit("notice", "SARIF output generated")
+   255          }
    256      }
    257
    258      // Write job summary and outputs
    259      // For multi-format, include per-format rows + total footer
+   260      allResults := resultsForOutput
+   261      if totalForSummary != nil {
+   262          allResults = append(allResults, *totalForSummary)
+   263      }
    264
+   265      if err := WriteJobSummary(allResults, totalForSummary != nil, suggestions, sections...); err != nil {
+   266          annotator.Emit("warning", fmt.Sprintf("failed to write job summary: %v", err))
+   267      }
    268
    269      // Always generate baseline output
+   270      var baselineOutput *BaselineData
+   271      bd := GenerateBaseline(allResults)
+   272      baselineOutput = &bd
+   273
+   274      if err := WriteOutputs(cr.Passed, allResults, baselineOutput, sarifJSON); err != nil {
+   275          annotator.Emit("warning", fmt.Sprintf("failed to write outputs: %v", err))
+   276      }
    277
+   278      if patchResult != nil {
+   279          patchJSON, perr := json.Marshal(patchResult)
+   280          if perr == nil {
+   281              perr = WriteOutput("patch", string(patchJSON))
+   282          }
+   283          if perr != nil {
-   284              annotator.Emit("warning", fmt.Sprintf("failed to write patch output: %v", perr))
-   285          }
    286      }
    287
+   288      if inp.Record {
+   289          recordPath, err := saveRecord(inp.RecordDir, buildRecord(inp, cr, combined, patchResult))
+   290          if err != nil {
+   291              annotator.Emit("warning", err.Error())
+   292          } else if data := buildLineData(inp, combined); data != nil {
+   293              if err := saveLines(recordPath, data); err != nil {
+   294                  annotator.Emit("warning", err.Error())
+   295              }
    296          }
    297      }
    298
+   299      if !cr.Passed && inp.FailOnError {
+   300          return &ThresholdError{Message: "coverage below threshold"}
+   301      }
    302
+   303      return nil
    304  }
    305
    306  func violationLevel(failOnError bool) string {
+   307      if failOnError {
+   308          return "error"
+   309      }
+   310      return "warning"
    311  }
    312
    313  // parseWithFormats tries each parser in order against each file and groups
    314  // results by which parser succeeded. Used when paths are known but format
    315  // may need to be auto-detected (or when multiple formats are configured
    316  // with explicit paths).
    317  func parseWithFormats(paths []string, formats []string, workDir string) ([]formatResult, error) {
+   318      type namedParser struct {
+   319          name   string
+   320          parser parserFunc
+   321      }
+   322      var nps []namedParser
+   323      for _, f := range formats {
+   324          p, err := getParser(f)
+   325          if err != nil {
+   326              return nil, err
+   327          }
+   328          nps = append(nps, namedParser{name: f, parser: p})
    329      }
    330
+   331      results := map[string][]*CoverageResult{}
+   332      for _, p := range paths {
+   333          fullPath := filepath.Join(workDir, p)
+   334          data, err := readCoverageFile(fullPath)
+   335          if err != nil {
+   336              return nil, err
+   337          }
    338
+   339          matched := false
+   340          var failures []string
+   341          for _, np := range nps {
+   342              result, err := np.parser(data)
+   343              if err == nil {
+   344                  results[np.name] = append(results[np.name], result)
+   345                  matched = true
+   346                  break
    347              }
+   348              failures = append(failures, parserFailure(np.name, err))
    349          }
+   350          if !matched {
+   351              if len(failures) == 1 {
+   352                  return nil, fmt.Errorf("parsing %q: %s", p, failures[0])
+   353              }
+   354              return nil, fmt.Errorf("parsing %q: no configured parser succeeded (%s)", p, strings.Join(failures, "; "))
    355          }
    356      }
    357
    358      // Preserve format order from input
+   359      var out []formatResult
+   360      for _, f := range formats {
+   361          if r, ok := results[f]; ok {
+   362              out = append(out, formatResult{Format: f, Results: r})
+   363          }
    364      }
+   365      if len(out) == 0 {
-   366          return nil, fmt.Errorf("no coverage reports could be parsed")
-   367      }
+   368      return out, nil
    369  }
    370
    371  const maxParserFailureLength = 300
    372
    373  func parserFailure(format string, err error) string {
+   374      reason := err.Error()
+   375      if !strings.HasPrefix(reason, format+": ") {
+   376          reason = format + ": " + reason
+   377      }
+   378      if len(reason) > maxParserFailureLength {
+   379          reason = strings.ToValidUTF8(reason[:maxParserFailureLength], "") + "..."
+   380      }
+   381      return reason
    382  }
    383
    384  // buildEntryResult creates an EntryResult from a CoverageResult.
    385  func buildEntryResult(name string, r *CoverageResult, w Weights) EntryResult {
+   386      entry := EntryResult{Name: name}
+   387      if r.Line != nil {
+   388          pct := r.Line.Pct()
+   389          entry.Line = &pct
+   390      }
+   391      if r.Branch != nil {
+   392          pct := r.Branch.Pct()
+   393          entry.Branch = &pct
+   394      }
+   395      if r.Function != nil {
+   396          pct := r.Function.Pct()
+   397          entry.Function = &pct
+   398      }
+   399      score := CoverageScore(entry.Line, entry.Branch, entry.Function, w)
+   400      entry.Score = &score
+   401      return entry
    402  }
    403
    404  // discoverAndParse auto-discovers and parses coverage files for a single format.
    405  func discoverAndParse(format, workDir string, annotator *Annotator) ([]*CoverageResult, error) {
+   406      parser, err := getParser(format)
+   407      if err != nil {
+   408          return nil, err
+   409      }
    410
+   411      discovered, err := DiscoverReports(format, workDir)
+   412      if err != nil {
+   413          return nil, err
+   414      }
+   415      annotator.Emit("notice", fmt.Sprintf("auto-discovered %d %s report(s): %s",
+   416          len(discovered), format, strings.Join(discovered, ", ")))
+   417
+   418      var results []*CoverageResult
+   419      for _, p := range discovered {
+   420          fullPath := filepath.Join(workDir, p)
+   421          data, err := readCoverageFile(fullPath)
+   422          if err != nil {
+   423              return nil, err
+   424          }
    425
+   426          result, err := parser(data)
+   427          if err != nil {
+   428              return nil, fmt.Errorf("parsing %q: %w", p, err)
+   429          }
+   430          results = append(results, result)
    431      }
    432
+   433      return results, nil
    434  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `coverage.go`

# `internal/coverage/coverage.go`

**97.0%** of statements covered: 224 of 231. 14 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go) at `b4062a0`

## Uncovered lines

[24-25](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L24-L25), [30-31](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L30-L31), [38-39](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L38-L39), [105-106](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L105-L106), [242-243](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L242-L243), [275-276](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L275-L276), [357-358](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/coverage.go#L357-L358)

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
+   239          sarifDoc := GenerateSARIF(combined.FileDetails, combined.BlockDetails, inp.SARIFMaxResults, inp.ToolVersion)
+   240          sarifBytes, merr := json.MarshalIndent(sarifDoc, "", "  ")
+   241          if merr != nil {
-   242              annotator.Emit("warning", fmt.Sprintf("failed to marshal SARIF: %v", merr))
-   243          } else {
+   244              sarifJSON = string(sarifBytes)
+   245              annotator.Emit("notice", "SARIF output generated")
+   246          }
    247      }
    248
    249      // Write job summary and outputs
    250      // For multi-format, include per-format rows + total footer
+   251      allResults := resultsForOutput
+   252      if totalForSummary != nil {
+   253          allResults = append(allResults, *totalForSummary)
+   254      }
    255
+   256      if err := WriteJobSummary(allResults, totalForSummary != nil, suggestions, sections...); err != nil {
+   257          annotator.Emit("warning", fmt.Sprintf("failed to write job summary: %v", err))
+   258      }
    259
    260      // Always generate baseline output
+   261      var baselineOutput *BaselineData
+   262      bd := GenerateBaseline(allResults)
+   263      baselineOutput = &bd
+   264
+   265      if err := WriteOutputs(cr.Passed, allResults, baselineOutput, sarifJSON); err != nil {
+   266          annotator.Emit("warning", fmt.Sprintf("failed to write outputs: %v", err))
+   267      }
    268
+   269      if patchResult != nil {
+   270          patchJSON, perr := json.Marshal(patchResult)
+   271          if perr == nil {
+   272              perr = WriteOutput("patch", string(patchJSON))
+   273          }
+   274          if perr != nil {
-   275              annotator.Emit("warning", fmt.Sprintf("failed to write patch output: %v", perr))
-   276          }
    277      }
    278
+   279      if inp.Record {
+   280          recordPath, err := saveRecord(inp.RecordDir, buildRecord(inp, cr, combined, patchResult))
+   281          if err != nil {
+   282              annotator.Emit("warning", err.Error())
+   283          } else if data := buildLineData(inp, combined); data != nil {
+   284              if err := saveLines(recordPath, data); err != nil {
+   285                  annotator.Emit("warning", err.Error())
+   286              }
    287          }
    288      }
    289
+   290      if !cr.Passed && inp.FailOnError {
+   291          return &ThresholdError{Message: "coverage below threshold"}
+   292      }
    293
+   294      return nil
    295  }
    296
    297  func violationLevel(failOnError bool) string {
+   298      if failOnError {
+   299          return "error"
+   300      }
+   301      return "warning"
    302  }
    303
    304  // parseWithFormats tries each parser in order against each file and groups
    305  // results by which parser succeeded. Used when paths are known but format
    306  // may need to be auto-detected (or when multiple formats are configured
    307  // with explicit paths).
    308  func parseWithFormats(paths []string, formats []string, workDir string) ([]formatResult, error) {
+   309      type namedParser struct {
+   310          name   string
+   311          parser parserFunc
+   312      }
+   313      var nps []namedParser
+   314      for _, f := range formats {
+   315          p, err := getParser(f)
+   316          if err != nil {
+   317              return nil, err
+   318          }
+   319          nps = append(nps, namedParser{name: f, parser: p})
    320      }
    321
+   322      results := map[string][]*CoverageResult{}
+   323      for _, p := range paths {
+   324          fullPath := filepath.Join(workDir, p)
+   325          data, err := readCoverageFile(fullPath)
+   326          if err != nil {
+   327              return nil, err
+   328          }
    329
+   330          matched := false
+   331          var failures []string
+   332          for _, np := range nps {
+   333              result, err := np.parser(data)
+   334              if err == nil {
+   335                  results[np.name] = append(results[np.name], result)
+   336                  matched = true
+   337                  break
    338              }
+   339              failures = append(failures, parserFailure(np.name, err))
    340          }
+   341          if !matched {
+   342              if len(failures) == 1 {
+   343                  return nil, fmt.Errorf("parsing %q: %s", p, failures[0])
+   344              }
+   345              return nil, fmt.Errorf("parsing %q: no configured parser succeeded (%s)", p, strings.Join(failures, "; "))
    346          }
    347      }
    348
    349      // Preserve format order from input
+   350      var out []formatResult
+   351      for _, f := range formats {
+   352          if r, ok := results[f]; ok {
+   353              out = append(out, formatResult{Format: f, Results: r})
+   354          }
    355      }
+   356      if len(out) == 0 {
-   357          return nil, fmt.Errorf("no coverage reports could be parsed")
-   358      }
+   359      return out, nil
    360  }
    361
    362  const maxParserFailureLength = 300
    363
    364  func parserFailure(format string, err error) string {
+   365      reason := err.Error()
+   366      if !strings.HasPrefix(reason, format+": ") {
+   367          reason = format + ": " + reason
+   368      }
+   369      if len(reason) > maxParserFailureLength {
+   370          reason = strings.ToValidUTF8(reason[:maxParserFailureLength], "") + "..."
+   371      }
+   372      return reason
    373  }
    374
    375  // buildEntryResult creates an EntryResult from a CoverageResult.
    376  func buildEntryResult(name string, r *CoverageResult, w Weights) EntryResult {
+   377      entry := EntryResult{Name: name}
+   378      if r.Line != nil {
+   379          pct := r.Line.Pct()
+   380          entry.Line = &pct
+   381      }
+   382      if r.Branch != nil {
+   383          pct := r.Branch.Pct()
+   384          entry.Branch = &pct
+   385      }
+   386      if r.Function != nil {
+   387          pct := r.Function.Pct()
+   388          entry.Function = &pct
+   389      }
+   390      score := CoverageScore(entry.Line, entry.Branch, entry.Function, w)
+   391      entry.Score = &score
+   392      return entry
    393  }
    394
    395  // discoverAndParse auto-discovers and parses coverage files for a single format.
    396  func discoverAndParse(format, workDir string, annotator *Annotator) ([]*CoverageResult, error) {
+   397      parser, err := getParser(format)
+   398      if err != nil {
+   399          return nil, err
+   400      }
    401
+   402      discovered, err := DiscoverReports(format, workDir)
+   403      if err != nil {
+   404          return nil, err
+   405      }
+   406      annotator.Emit("notice", fmt.Sprintf("auto-discovered %d %s report(s): %s",
+   407          len(discovered), format, strings.Join(discovered, ", ")))
+   408
+   409      var results []*CoverageResult
+   410      for _, p := range discovered {
+   411          fullPath := filepath.Join(workDir, p)
+   412          data, err := readCoverageFile(fullPath)
+   413          if err != nil {
+   414              return nil, err
+   415          }
    416
+   417          result, err := parser(data)
+   418          if err != nil {
+   419              return nil, fmt.Errorf("parsing %q: %w", p, err)
+   420          }
+   421          results = append(results, result)
    422      }
    423
+   424      return results, nil
    425  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

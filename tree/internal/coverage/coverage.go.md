[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `coverage.go`

# `internal/coverage/coverage.go`

**97.3%** of statements covered: 251 of 258. 14 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go) at `e7a829b`

## Uncovered lines

[24-25](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L24-L25), [30-31](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L30-L31), [38-39](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L38-L39), [105-106](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L105-L106), [246-247](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L246-L247), [279-280](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L279-L280), [403-404](https://github.com/evansims/coverlint/blob/e7a829b53c297ecc45463f718751bc7731d4c9f6/internal/coverage/coverage.go#L403-L404)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-17 | ▲ 0.2 | 97.3% | [#64 feat\(action\): load the stored baseline when min-delta is set](https://github.com/evansims/coverlint/pull/64) |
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
+   187      if prev, warning := resolveBaseline(inp); warning != "" {
+   188          annotator.Emit("warning", warning)
+   189      } else if prev != nil {
+   190          deltaViolations := CompareBaseline(prev, cr.Score, inp.MinDelta)
+   191          if len(deltaViolations) > 0 {
+   192              cr.Violations = append(cr.Violations, deltaViolations...)
+   193              cr.Passed = false
+   194              for _, v := range deltaViolations {
+   195                  annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(v))
+   196              }
    197          }
    198      }
    199
+   200      if patchErr != nil {
+   201          annotator.Emit("warning", fmt.Sprintf("changed-line coverage skipped: %v", patchErr))
+   202      }
+   203      var sections []string
+   204      if patchResult != nil {
+   205          if patchFailure != nil {
+   206              cr.Violations = append(cr.Violations, *patchFailure)
+   207              cr.Passed = false
+   208              annotator.Emit(violationLevel(inp.FailOnError), FormatViolation(*patchFailure))
+   209          }
+   210          emitPatchAnnotations(annotator, patchResult)
+   211          sections = append(sections, patchSummary(patchResult, inp.MinPatch))
    212      }
    213
+   214      totalEntry.Passed = cr.Passed
+   215
+   216      var resultsForOutput []EntryResult
+   217      var totalForSummary *EntryResult
+   218      if multiFormat {
+   219          resultsForOutput = entryResults
+   220          totalForSummary = &totalEntry
+   221      } else {
+   222          resultsForOutput = []EntryResult{totalEntry}
+   223      }
    224
    225      // Compute suggestions if enabled
+   226      var suggestions []Suggestion
+   227      if inp.Suggestions && len(combined.Files) > 0 {
+   228          suggestions = RankSuggestions(combined.Files)
+   229      }
    230
    231      // Generate SARIF report if configured
+   232      var sarifJSON string
+   233      if inp.SARIFMaxResults > 0 {
+   234          repoPath, ok := sarifRepoPaths(inp, combined)
+   235          if !ok {
+   236              annotator.Emit("warning", "SARIF uses the paths in the coverage report, because the repository's file list could not be read")
+   237          }
+   238          sarifDoc, leftOut := GenerateSARIF(combined.FileDetails, combined.BlockDetails, inp.SARIFMaxResults, inp.ToolVersion, repoPath)
+   239          if leftOut == 1 {
+   240              annotator.Emit("notice", "SARIF left out 1 file that matches no single file in the repository")
+   241          } else if leftOut > 1 {
+   242              annotator.Emit("notice", fmt.Sprintf("SARIF left out %d files that match no single file in the repository", leftOut))
+   243          }
+   244          sarifBytes, merr := json.MarshalIndent(sarifDoc, "", "  ")
+   245          if merr != nil {
-   246              annotator.Emit("warning", fmt.Sprintf("failed to marshal SARIF: %v", merr))
-   247          } else {
+   248              sarifJSON = string(sarifBytes)
+   249              annotator.Emit("notice", "SARIF output generated")
+   250          }
    251      }
    252
    253      // Write job summary and outputs
    254      // For multi-format, include per-format rows + total footer
+   255      allResults := resultsForOutput
+   256      if totalForSummary != nil {
+   257          allResults = append(allResults, *totalForSummary)
+   258      }
    259
+   260      if err := WriteJobSummary(allResults, totalForSummary != nil, suggestions, sections...); err != nil {
+   261          annotator.Emit("warning", fmt.Sprintf("failed to write job summary: %v", err))
+   262      }
    263
    264      // Always generate baseline output
+   265      var baselineOutput *BaselineData
+   266      bd := GenerateBaseline(allResults)
+   267      baselineOutput = &bd
+   268
+   269      if err := WriteOutputs(cr.Passed, allResults, baselineOutput, sarifJSON); err != nil {
+   270          annotator.Emit("warning", fmt.Sprintf("failed to write outputs: %v", err))
+   271      }
    272
+   273      if patchResult != nil {
+   274          patchJSON, perr := json.Marshal(patchResult)
+   275          if perr == nil {
+   276              perr = WriteOutput("patch", string(patchJSON))
+   277          }
+   278          if perr != nil {
-   279              annotator.Emit("warning", fmt.Sprintf("failed to write patch output: %v", perr))
-   280          }
    281      }
    282
+   283      if inp.Record {
+   284          recordPath, err := saveRecord(inp.RecordDir, buildRecord(inp, cr, combined, patchResult))
+   285          if err != nil {
+   286              annotator.Emit("warning", err.Error())
+   287          } else if data := buildLineData(inp, combined); data != nil {
+   288              if err := saveLines(recordPath, data); err != nil {
+   289                  annotator.Emit("warning", err.Error())
+   290              }
    291          }
    292      }
    293
+   294      if !cr.Passed && inp.FailOnError {
+   295          return &ThresholdError{Message: "coverage below threshold"}
+   296      }
    297
+   298      return nil
    299  }
    300
    301  func resolveBaseline(inp *Input) (*BaselineData, string) {
+   302      source := inp.Baseline
+   303      switch {
+   304      case source != "":
    305      case inp.BaselinePath != "":
+   306          data, err := readBaselineFile(inp.BaselinePath)
+   307          if err != nil {
+   308              return nil, fmt.Sprintf("failed to load baseline: %v", err)
+   309          }
+   310          source = data
    311      case inp.MinDelta == nil:
+   312          return nil, ""
    313      default:
+   314          return nil, noBaselineWarning(inp)
    315      }
+   316      prev, err := LoadBaseline(source)
+   317      if err != nil {
+   318          return nil, fmt.Sprintf("failed to load baseline: %v", err)
+   319      }
+   320      return prev, ""
    321  }
    322
    323  func noBaselineWarning(inp *Input) string {
+   324      switch inp.BaselineStatus {
    325      case "missing":
+   326          return fmt.Sprintf("min-delta is set but no coverage-baseline.json was found on branch %s, so the delta comparison was skipped. The publish action stores one after a push to the default branch passes; if it has, check that the token can read this repository.", inp.BaselineBranch)
    327      case "error":
+   328          return fmt.Sprintf("min-delta is set but the stored baseline could not be read from branch %s, so the delta comparison was skipped. The token needs contents: read.", inp.BaselineBranch)
    329      }
+   330      return "min-delta is set but no baseline was provided, so the delta comparison was skipped"
    331  }
    332
    333  func readBaselineFile(path string) (string, error) {
+   334      f, err := os.Open(path)
+   335      if err != nil {
+   336          return "", err
+   337      }
+   338      defer func() { _ = f.Close() }()
+   339      data, err := io.ReadAll(io.LimitReader(f, maxBaselineSize+1))
+   340      return string(data), err
    341  }
    342
    343  func violationLevel(failOnError bool) string {
+   344      if failOnError {
+   345          return "error"
+   346      }
+   347      return "warning"
    348  }
    349
    350  // parseWithFormats tries each parser in order against each file and groups
    351  // results by which parser succeeded. Used when paths are known but format
    352  // may need to be auto-detected (or when multiple formats are configured
    353  // with explicit paths).
    354  func parseWithFormats(paths []string, formats []string, workDir string) ([]formatResult, error) {
+   355      type namedParser struct {
+   356          name   string
+   357          parser parserFunc
+   358      }
+   359      var nps []namedParser
+   360      for _, f := range formats {
+   361          p, err := getParser(f)
+   362          if err != nil {
+   363              return nil, err
+   364          }
+   365          nps = append(nps, namedParser{name: f, parser: p})
    366      }
    367
+   368      results := map[string][]*CoverageResult{}
+   369      for _, p := range paths {
+   370          fullPath := filepath.Join(workDir, p)
+   371          data, err := readCoverageFile(fullPath)
+   372          if err != nil {
+   373              return nil, err
+   374          }
    375
+   376          matched := false
+   377          var failures []string
+   378          for _, np := range nps {
+   379              result, err := np.parser(data)
+   380              if err == nil {
+   381                  results[np.name] = append(results[np.name], result)
+   382                  matched = true
+   383                  break
    384              }
+   385              failures = append(failures, parserFailure(np.name, err))
    386          }
+   387          if !matched {
+   388              if len(failures) == 1 {
+   389                  return nil, fmt.Errorf("parsing %q: %s", p, failures[0])
+   390              }
+   391              return nil, fmt.Errorf("parsing %q: no configured parser succeeded (%s)", p, strings.Join(failures, "; "))
    392          }
    393      }
    394
    395      // Preserve format order from input
+   396      var out []formatResult
+   397      for _, f := range formats {
+   398          if r, ok := results[f]; ok {
+   399              out = append(out, formatResult{Format: f, Results: r})
+   400          }
    401      }
+   402      if len(out) == 0 {
-   403          return nil, fmt.Errorf("no coverage reports could be parsed")
-   404      }
+   405      return out, nil
    406  }
    407
    408  const maxParserFailureLength = 300
    409
    410  func parserFailure(format string, err error) string {
+   411      reason := err.Error()
+   412      if !strings.HasPrefix(reason, format+": ") {
+   413          reason = format + ": " + reason
+   414      }
+   415      if len(reason) > maxParserFailureLength {
+   416          reason = strings.ToValidUTF8(reason[:maxParserFailureLength], "") + "..."
+   417      }
+   418      return reason
    419  }
    420
    421  // buildEntryResult creates an EntryResult from a CoverageResult.
    422  func buildEntryResult(name string, r *CoverageResult, w Weights) EntryResult {
+   423      entry := EntryResult{Name: name}
+   424      if r.Line != nil {
+   425          pct := r.Line.Pct()
+   426          entry.Line = &pct
+   427      }
+   428      if r.Branch != nil {
+   429          pct := r.Branch.Pct()
+   430          entry.Branch = &pct
+   431      }
+   432      if r.Function != nil {
+   433          pct := r.Function.Pct()
+   434          entry.Function = &pct
+   435      }
+   436      score := CoverageScore(entry.Line, entry.Branch, entry.Function, w)
+   437      entry.Score = &score
+   438      return entry
    439  }
    440
    441  // discoverAndParse auto-discovers and parses coverage files for a single format.
    442  func discoverAndParse(format, workDir string, annotator *Annotator) ([]*CoverageResult, error) {
+   443      parser, err := getParser(format)
+   444      if err != nil {
+   445          return nil, err
+   446      }
    447
+   448      discovered, err := DiscoverReports(format, workDir)
+   449      if err != nil {
+   450          return nil, err
+   451      }
+   452      annotator.Emit("notice", fmt.Sprintf("auto-discovered %d %s report(s): %s",
+   453          len(discovered), format, strings.Join(discovered, ", ")))
+   454
+   455      var results []*CoverageResult
+   456      for _, p := range discovered {
+   457          fullPath := filepath.Join(workDir, p)
+   458          data, err := readCoverageFile(fullPath)
+   459          if err != nil {
+   460              return nil, err
+   461          }
    462
+   463          result, err := parser(data)
+   464          if err != nil {
+   465              return nil, fmt.Errorf("parsing %q: %w", p, err)
+   466          }
+   467          results = append(results, result)
    468      }
    469
+   470      return results, nil
    471  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `output.go`

# `internal/coverage/output.go`

**94.5%** of statements covered: 137 of 145. 16 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go) at `b4062a0`

## Uncovered lines

[54-55](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L54-L55), [171-172](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L171-L172), [177-178](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L177-L178), [201-202](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L201-L202), [220-221](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L220-L221), [226-227](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L226-L227), [240-241](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L240-L241), [270-271](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/output.go#L270-L271)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-15 | ▲ 0.1 | 94.5% | [#60 fix: correct findings from the README audit](https://github.com/evansims/coverlint/pull/60) |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package coverage
      2
      3  import (
      4      "crypto/rand"
      5      "encoding/hex"
      6      "encoding/json"
      7      "fmt"
      8      "io"
      9      "os"
     10      "strings"
     11  )
     12
     13  // EntryResult holds the coverage results for a single entry, formatted for output.
     14  type EntryResult struct {
     15      Name     string   `json:"name"`
     16      Score    *float64 `json:"score,omitempty"`
     17      Line     *float64 `json:"line,omitempty"`
     18      Branch   *float64 `json:"branch,omitempty"`
     19      Function *float64 `json:"function,omitempty"`
     20      Passed   bool     `json:"passed"`
     21  }
     22
     23  // EmitAnnotation writes a GitHub Actions workflow command to stdout.
     24  // Message is sanitized to prevent workflow command injection.
     25  func EmitAnnotation(level, message string) {
+    26      fmt.Printf("::%s::%s\n", level, sanitizeWorkflowCommand(message))
+    27  }
     28
     29  // sanitizeWorkflowCommand strips characters that could inject additional
     30  // GitHub Actions workflow commands into stdout.
     31  func sanitizeWorkflowCommand(s string) string {
+    32      s = strings.ReplaceAll(s, "\n", " ")
+    33      s = strings.ReplaceAll(s, "\r", " ")
+    34      s = strings.ReplaceAll(s, "::", ": :")
+    35      return s
+    36  }
     37
     38  // sanitizeMarkdown escapes characters that could break markdown table formatting.
     39  func sanitizeMarkdown(s string) string {
+    40      s = strings.ReplaceAll(s, "|", "\\|")
+    41      s = strings.ReplaceAll(s, "\n", " ")
+    42      s = strings.ReplaceAll(s, "\r", " ")
+    43      return s
+    44  }
     45
     46  // randomDelimiter generates a unique delimiter for GITHUB_OUTPUT multiline values.
     47  // Uses crypto/rand to prevent injection via crafted coverage file paths that match
     48  // the delimiter string.
     49  func randomDelimiter(prefix string) string {
+    50      b := make([]byte, 16)
+    51      if _, err := rand.Read(b); err != nil {
     52          // Fallback: use a long prefix unlikely to appear in output content.
     53          // This path should never be reached on any modern OS.
-    54          return prefix + "_FALLBACK_9f8e7d6c5b4a3210"
-    55      }
+    56      return prefix + "_" + hex.EncodeToString(b)
     57  }
     58
     59  // WriteJobSummary writes a markdown coverage table to $GITHUB_STEP_SUMMARY.
     60  // When hasTotal is true, the last entry in results is rendered as a bold total
     61  // footer row separated from the per-format rows above it.
     62  func WriteJobSummary(results []EntryResult, hasTotal bool, suggestions []Suggestion, sections ...string) (err error) {
+    63      summaryPath := os.Getenv("GITHUB_STEP_SUMMARY")
+    64      if summaryPath == "" {
+    65          return nil // not running in GitHub Actions
+    66      }
     67
     68      // Determine which metric columns have data across all results
+    69      var hasLine, hasBranch, hasFunction bool
+    70      for _, r := range results {
+    71          if r.Line != nil {
+    72              hasLine = true
+    73          }
+    74          if r.Branch != nil {
+    75              hasBranch = true
+    76          }
+    77          if r.Function != nil {
+    78              hasFunction = true
+    79          }
     80      }
     81
+    82      var sb strings.Builder
+    83      sb.WriteString("## Coverage Results\n\n")
+    84
     85      // Build header dynamically based on available metrics
+    86      header := "| Name | Score"
+    87      separator := "|------|-------"
+    88      if hasLine {
+    89          header += " | Line"
+    90          separator += "|------"
+    91      }
+    92      if hasBranch {
+    93          header += " | Branch"
+    94          separator += "|--------"
+    95      }
+    96      if hasFunction {
+    97          header += " | Function"
+    98          separator += "|----------"
+    99      }
+   100      header += " | Status |\n"
+   101      separator += "|--------|\n"
+   102      sb.WriteString(header)
+   103      sb.WriteString(separator)
+   104
    105      // Separate regular rows from total row
+   106      regularRows := results
+   107      var totalRow *EntryResult
+   108      if hasTotal && len(results) > 1 {
+   109          regularRows = results[:len(results)-1]
+   110          last := results[len(results)-1]
+   111          totalRow = &last
+   112      }
    113
+   114      for _, r := range regularRows {
+   115          status := "Pass"
+   116          if totalRow != nil {
+   117              status = ""
+   118          } else if !r.Passed {
+   119              status = "**Fail**"
+   120          }
    121
+   122          fmt.Fprintf(&sb, "| %s | %s", sanitizeMarkdown(r.Name), fmtPct(r.Score))
+   123          if hasLine {
+   124              fmt.Fprintf(&sb, " | %s", fmtPct(r.Line))
+   125          }
+   126          if hasBranch {
+   127              fmt.Fprintf(&sb, " | %s", fmtPct(r.Branch))
+   128          }
+   129          if hasFunction {
+   130              fmt.Fprintf(&sb, " | %s", fmtPct(r.Function))
+   131          }
+   132          fmt.Fprintf(&sb, " | %s |\n", status)
    133      }
    134
    135      // Render total footer row with bold formatting
+   136      if totalRow != nil {
+   137          status := "**Pass**"
+   138          if !totalRow.Passed {
+   139              status = "**Fail**"
+   140          }
    141
+   142          fmt.Fprintf(&sb, "| **%s** | **%s** ", sanitizeMarkdown(totalRow.Name), fmtPct(totalRow.Score))
+   143          if hasLine {
+   144              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Line))
+   145          }
+   146          if hasBranch {
+   147              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Branch))
+   148          }
+   149          if hasFunction {
+   150              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Function))
+   151          }
+   152          fmt.Fprintf(&sb, "| %s |\n", status)
    153      }
    154
+   155      sb.WriteString("\n")
+   156
+   157      for _, section := range sections {
+   158          sb.WriteString(section)
+   159      }
    160
+   161      if suggestionsSection := FormatSuggestions(suggestions); suggestionsSection != "" {
+   162          sb.WriteString(suggestionsSection)
+   163      }
    164
+   165      f, err := os.OpenFile(summaryPath, os.O_APPEND|os.O_WRONLY, 0644)
+   166      if err != nil {
+   167          return fmt.Errorf("opening step summary file: %w", err)
+   168      }
+   169      defer func() {
+   170          if cerr := f.Close(); cerr != nil && err == nil {
-   171              err = fmt.Errorf("closing step summary file: %w", cerr)
-   172          }
    173      }()
    174
+   175      _, err = f.WriteString(sb.String())
+   176      if err != nil {
-   177          return fmt.Errorf("writing step summary: %w", err)
-   178      }
    179
+   180      return nil
    181  }
    182
    183  // WriteOutputs writes action outputs to $GITHUB_OUTPUT.
    184  // Uses randomized multiline delimiter syntax for all multi-value outputs to
    185  // prevent injection via crafted coverage file paths or content.
    186  // Badge outputs are generated from the last entry's line coverage (the total).
    187  // If baseline is non-nil, baseline JSON is written as a multiline output.
    188  // If sarifJSON is non-empty, SARIF JSON is written as a multiline output.
    189  func WriteOutputs(passed bool, results []EntryResult, baseline *BaselineData, sarifJSON string) (err error) {
+   190      outputPath := os.Getenv("GITHUB_OUTPUT")
+   191      if outputPath == "" {
+   192          return nil
+   193      }
    194
+   195      f, err := os.OpenFile(outputPath, os.O_APPEND|os.O_WRONLY, 0644)
+   196      if err != nil {
+   197          return fmt.Errorf("opening output file: %w", err)
+   198      }
+   199      defer func() {
+   200          if cerr := f.Close(); cerr != nil && err == nil {
-   201              err = fmt.Errorf("closing output file: %w", cerr)
-   202          }
    203      }()
    204
+   205      return writeOutputsTo(f, passed, results, baseline, sarifJSON)
    206  }
    207
    208  func WriteOutput(name, value string) (err error) {
+   209      outputPath := os.Getenv("GITHUB_OUTPUT")
+   210      if outputPath == "" {
+   211          return nil
+   212      }
    213
+   214      f, err := os.OpenFile(outputPath, os.O_APPEND|os.O_WRONLY, 0644)
+   215      if err != nil {
+   216          return fmt.Errorf("opening output file: %w", err)
+   217      }
+   218      defer func() {
+   219          if cerr := f.Close(); cerr != nil && err == nil {
-   220              err = fmt.Errorf("closing output file: %w", cerr)
-   221          }
    222      }()
    223
+   224      delimiter := randomDelimiter("COVERLINT_OUTPUT")
+   225      if _, err = fmt.Fprintf(f, "%s<<%s\n%s\n%s\n", name, delimiter, value, delimiter); err != nil {
-   226          return fmt.Errorf("writing %s output: %w", name, err)
-   227      }
+   228      return nil
    229  }
    230
    231  // writeOutputsTo writes action outputs to the given writer.
    232  // Extracted for testability — allows injecting a failing writer.
    233  func writeOutputsTo(w io.Writer, passed bool, results []EntryResult, baseline *BaselineData, sarifJSON string) error {
+   234      if _, err := fmt.Fprintf(w, "passed=%v\n", passed); err != nil {
+   235          return fmt.Errorf("writing passed output: %w", err)
+   236      }
    237
+   238      resultsJSON, err := json.Marshal(results)
+   239      if err != nil {
-   240          return fmt.Errorf("marshaling results: %w", err)
-   241      }
    242
    243      // Use randomized multiline delimiter syntax to prevent output injection
+   244      delimiter := randomDelimiter("COVERLINT_RESULTS")
+   245      if _, err = fmt.Fprintf(w, "results<<%s\n%s\n%s\n", delimiter, string(resultsJSON), delimiter); err != nil {
+   246          return fmt.Errorf("writing results output: %w", err)
+   247      }
    248
    249      // Generate badge outputs from the total/last entry's coverage score
+   250      if len(results) > 0 {
+   251          total := results[len(results)-1]
+   252          if total.Score != nil {
+   253              svgDelimiter := randomDelimiter("COVERLINT_SVG")
+   254              svg := GenerateBadgeSVG(*total.Score)
+   255              if _, err = fmt.Fprintf(w, "badge-svg<<%s\n%s\n%s\n", svgDelimiter, svg, svgDelimiter); err != nil {
+   256                  return fmt.Errorf("writing badge-svg output: %w", err)
+   257              }
    258
+   259              jsonDelimiter := randomDelimiter("COVERLINT_JSON")
+   260              badgeJSON := GenerateBadgeJSON(*total.Score)
+   261              if _, err = fmt.Fprintf(w, "badge-json<<%s\n%s\n%s\n", jsonDelimiter, badgeJSON, jsonDelimiter); err != nil {
+   262                  return fmt.Errorf("writing badge-json output: %w", err)
+   263              }
    264          }
    265      }
    266
+   267      if baseline != nil {
+   268          baselineJSON, merr := json.Marshal(baseline)
+   269          if merr != nil {
-   270              return fmt.Errorf("marshaling baseline: %w", merr)
-   271          }
+   272          baselineDelimiter := randomDelimiter("COVERLINT_BASELINE")
+   273          if _, err = fmt.Fprintf(w, "baseline<<%s\n%s\n%s\n", baselineDelimiter, string(baselineJSON), baselineDelimiter); err != nil {
+   274              return fmt.Errorf("writing baseline output: %w", err)
+   275          }
    276      }
    277
+   278      if sarifJSON != "" {
+   279          sarifDelimiter := randomDelimiter("COVERLINT_SARIF")
+   280          if _, err = fmt.Fprintf(w, "sarif<<%s\n%s\n%s\n", sarifDelimiter, sarifJSON, sarifDelimiter); err != nil {
+   281              return fmt.Errorf("writing sarif output: %w", err)
+   282          }
    283      }
    284
+   285      return nil
    286  }
    287
    288  func fmtPct(p *float64) string {
+   289      if p == nil {
+   290          return "N/A"
+   291      }
+   292      return fmt.Sprintf("%.1f%%", *p)
    293  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

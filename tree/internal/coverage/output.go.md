[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `output.go`

# `internal/coverage/output.go`

**94.4%** of statements covered: 135 of 143. 16 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go) at `bd42826`

## Uncovered lines

[54-55](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L54-L55), [169-170](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L169-L170), [175-176](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L175-L176), [199-200](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L199-L200), [218-219](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L218-L219), [224-225](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L224-L225), [238-239](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L238-L239), [268-269](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/output.go#L268-L269)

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
+   116          if !r.Passed {
+   117              status = "**Fail**"
+   118          }
    119
+   120          fmt.Fprintf(&sb, "| %s | %s", sanitizeMarkdown(r.Name), fmtPct(r.Score))
+   121          if hasLine {
+   122              fmt.Fprintf(&sb, " | %s", fmtPct(r.Line))
+   123          }
+   124          if hasBranch {
+   125              fmt.Fprintf(&sb, " | %s", fmtPct(r.Branch))
+   126          }
+   127          if hasFunction {
+   128              fmt.Fprintf(&sb, " | %s", fmtPct(r.Function))
+   129          }
+   130          fmt.Fprintf(&sb, " | %s |\n", status)
    131      }
    132
    133      // Render total footer row with bold formatting
+   134      if totalRow != nil {
+   135          status := "**Pass**"
+   136          if !totalRow.Passed {
+   137              status = "**Fail**"
+   138          }
    139
+   140          fmt.Fprintf(&sb, "| **%s** | **%s** ", sanitizeMarkdown(totalRow.Name), fmtPct(totalRow.Score))
+   141          if hasLine {
+   142              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Line))
+   143          }
+   144          if hasBranch {
+   145              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Branch))
+   146          }
+   147          if hasFunction {
+   148              fmt.Fprintf(&sb, "| **%s** ", fmtPct(totalRow.Function))
+   149          }
+   150          fmt.Fprintf(&sb, "| %s |\n", status)
    151      }
    152
+   153      sb.WriteString("\n")
+   154
+   155      for _, section := range sections {
+   156          sb.WriteString(section)
+   157      }
    158
+   159      if suggestionsSection := FormatSuggestions(suggestions); suggestionsSection != "" {
+   160          sb.WriteString(suggestionsSection)
+   161      }
    162
+   163      f, err := os.OpenFile(summaryPath, os.O_APPEND|os.O_WRONLY, 0644)
+   164      if err != nil {
+   165          return fmt.Errorf("opening step summary file: %w", err)
+   166      }
+   167      defer func() {
+   168          if cerr := f.Close(); cerr != nil && err == nil {
-   169              err = fmt.Errorf("closing step summary file: %w", cerr)
-   170          }
    171      }()
    172
+   173      _, err = f.WriteString(sb.String())
+   174      if err != nil {
-   175          return fmt.Errorf("writing step summary: %w", err)
-   176      }
    177
+   178      return nil
    179  }
    180
    181  // WriteOutputs writes action outputs to $GITHUB_OUTPUT.
    182  // Uses randomized multiline delimiter syntax for all multi-value outputs to
    183  // prevent injection via crafted coverage file paths or content.
    184  // Badge outputs are generated from the last entry's line coverage (the total).
    185  // If baseline is non-nil, baseline JSON is written as a multiline output.
    186  // If sarifJSON is non-empty, SARIF JSON is written as a multiline output.
    187  func WriteOutputs(passed bool, results []EntryResult, baseline *BaselineData, sarifJSON string) (err error) {
+   188      outputPath := os.Getenv("GITHUB_OUTPUT")
+   189      if outputPath == "" {
+   190          return nil
+   191      }
    192
+   193      f, err := os.OpenFile(outputPath, os.O_APPEND|os.O_WRONLY, 0644)
+   194      if err != nil {
+   195          return fmt.Errorf("opening output file: %w", err)
+   196      }
+   197      defer func() {
+   198          if cerr := f.Close(); cerr != nil && err == nil {
-   199              err = fmt.Errorf("closing output file: %w", cerr)
-   200          }
    201      }()
    202
+   203      return writeOutputsTo(f, passed, results, baseline, sarifJSON)
    204  }
    205
    206  func WriteOutput(name, value string) (err error) {
+   207      outputPath := os.Getenv("GITHUB_OUTPUT")
+   208      if outputPath == "" {
+   209          return nil
+   210      }
    211
+   212      f, err := os.OpenFile(outputPath, os.O_APPEND|os.O_WRONLY, 0644)
+   213      if err != nil {
+   214          return fmt.Errorf("opening output file: %w", err)
+   215      }
+   216      defer func() {
+   217          if cerr := f.Close(); cerr != nil && err == nil {
-   218              err = fmt.Errorf("closing output file: %w", cerr)
-   219          }
    220      }()
    221
+   222      delimiter := randomDelimiter("COVERLINT_OUTPUT")
+   223      if _, err = fmt.Fprintf(f, "%s<<%s\n%s\n%s\n", name, delimiter, value, delimiter); err != nil {
-   224          return fmt.Errorf("writing %s output: %w", name, err)
-   225      }
+   226      return nil
    227  }
    228
    229  // writeOutputsTo writes action outputs to the given writer.
    230  // Extracted for testability — allows injecting a failing writer.
    231  func writeOutputsTo(w io.Writer, passed bool, results []EntryResult, baseline *BaselineData, sarifJSON string) error {
+   232      if _, err := fmt.Fprintf(w, "passed=%v\n", passed); err != nil {
+   233          return fmt.Errorf("writing passed output: %w", err)
+   234      }
    235
+   236      resultsJSON, err := json.Marshal(results)
+   237      if err != nil {
-   238          return fmt.Errorf("marshaling results: %w", err)
-   239      }
    240
    241      // Use randomized multiline delimiter syntax to prevent output injection
+   242      delimiter := randomDelimiter("COVERLINT_RESULTS")
+   243      if _, err = fmt.Fprintf(w, "results<<%s\n%s\n%s\n", delimiter, string(resultsJSON), delimiter); err != nil {
+   244          return fmt.Errorf("writing results output: %w", err)
+   245      }
    246
    247      // Generate badge outputs from the total/last entry's coverage score
+   248      if len(results) > 0 {
+   249          total := results[len(results)-1]
+   250          if total.Score != nil {
+   251              svgDelimiter := randomDelimiter("COVERLINT_SVG")
+   252              svg := GenerateBadgeSVG(*total.Score)
+   253              if _, err = fmt.Fprintf(w, "badge-svg<<%s\n%s\n%s\n", svgDelimiter, svg, svgDelimiter); err != nil {
+   254                  return fmt.Errorf("writing badge-svg output: %w", err)
+   255              }
    256
+   257              jsonDelimiter := randomDelimiter("COVERLINT_JSON")
+   258              badgeJSON := GenerateBadgeJSON(*total.Score)
+   259              if _, err = fmt.Fprintf(w, "badge-json<<%s\n%s\n%s\n", jsonDelimiter, badgeJSON, jsonDelimiter); err != nil {
+   260                  return fmt.Errorf("writing badge-json output: %w", err)
+   261              }
    262          }
    263      }
    264
+   265      if baseline != nil {
+   266          baselineJSON, merr := json.Marshal(baseline)
+   267          if merr != nil {
-   268              return fmt.Errorf("marshaling baseline: %w", merr)
-   269          }
+   270          baselineDelimiter := randomDelimiter("COVERLINT_BASELINE")
+   271          if _, err = fmt.Fprintf(w, "baseline<<%s\n%s\n%s\n", baselineDelimiter, string(baselineJSON), baselineDelimiter); err != nil {
+   272              return fmt.Errorf("writing baseline output: %w", err)
+   273          }
    274      }
    275
+   276      if sarifJSON != "" {
+   277          sarifDelimiter := randomDelimiter("COVERLINT_SARIF")
+   278          if _, err = fmt.Fprintf(w, "sarif<<%s\n%s\n%s\n", sarifDelimiter, sarifJSON, sarifDelimiter); err != nil {
+   279              return fmt.Errorf("writing sarif output: %w", err)
+   280          }
    281      }
    282
+   283      return nil
    284  }
    285
    286  func fmtPct(p *float64) string {
+   287      if p == nil {
+   288          return "N/A"
+   289      }
+   290      return fmt.Sprintf("%.1f%%", *p)
    291  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

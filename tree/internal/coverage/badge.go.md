[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `badge.go`

# `internal/coverage/badge.go`

**100.0%** of statements covered: 51 of 51.

[View on GitHub](https://github.com/evansims/coverlint/blob/b4062a0be22139660f54774390a21da9a4571d0f/internal/coverage/badge.go) at `b4062a0`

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
      3  import (
      4      "encoding/json"
      5      "fmt"
      6      "math"
      7      "strings"
      8  )
      9
     10  // clampPct normalizes a coverage percentage to a safe value.
     11  func clampPct(pct float64) float64 {
+    12      if math.IsNaN(pct) || math.IsInf(pct, 0) {
+    13          return 0
+    14      }
+    15      return pct
     16  }
     17
     18  func badgeScore(pct float64) float64 {
+    19      return clampPct(pct) + gateTolerance
+    20  }
     21
     22  func badgePercent(score float64) string {
+    23      return fmt.Sprintf("%.0f%%", math.Floor(score))
+    24  }
     25
     26  // badgeColor returns a color based on coverage percentage,
     27  // using the conventional thresholds for coverage badges.
     28  func badgeColor(pct float64) string {
+    29      switch {
     30      case pct >= 90:
+    31          return "brightgreen"
     32      case pct >= 80:
+    33          return "green"
     34      case pct >= 70:
+    35          return "yellowgreen"
     36      case pct >= 60:
+    37          return "yellow"
     38      case pct >= 50:
+    39          return "orange"
     40      default:
+    41          return "red"
     42      }
     43  }
     44
     45  // badgeColorHex returns the hex color for SVG rendering.
     46  func badgeColorHex(pct float64) string {
+    47      switch {
     48      case pct >= 90:
+    49          return "#4c1"
     50      case pct >= 80:
+    51          return "#97ca00"
     52      case pct >= 70:
+    53          return "#a4a61d"
     54      case pct >= 60:
+    55          return "#dfb317"
     56      case pct >= 50:
+    57          return "#fe7d37"
     58      default:
+    59          return "#e05d44"
     60      }
     61  }
     62
     63  // shieldsEndpoint is the JSON format for shields.io endpoint badges.
     64  type shieldsEndpoint struct {
     65      SchemaVersion int    `json:"schemaVersion"`
     66      Label         string `json:"label"`
     67      Message       string `json:"message"`
     68      Color         string `json:"color"`
     69  }
     70
     71  // GenerateBadgeJSON returns a shields.io endpoint-compatible JSON string
     72  // for the given coverage percentage.
     73  func GenerateBadgeJSON(pct float64) string {
+    74      score := badgeScore(pct)
+    75      endpoint := shieldsEndpoint{
+    76          SchemaVersion: 1,
+    77          Label:         "coverage",
+    78          Message:       badgePercent(score),
+    79          Color:         badgeColor(score),
+    80      }
+    81      data, _ := json.Marshal(endpoint)
+    82      return string(data)
+    83  }
     84
     85  // GenerateBadgeSVG returns an SVG badge string for the given coverage percentage.
     86  // All interpolated values are derived from controlled sources (numeric formatting
     87  // and hardcoded strings) — no user-controlled text reaches the SVG template.
     88  func GenerateBadgeSVG(pct float64) string {
+    89      score := badgeScore(pct)
+    90      label := "coverage"
+    91      value := badgePercent(score)
+    92      color := badgeColorHex(score)
+    93
     94      // Approximate text widths using Verdana 11px metrics.
     95      // Average character width ~6.8px, with padding.
+    96      labelWidth := len(label)*7 + 10
+    97      valueWidth := len(value)*7 + 10
+    98      totalWidth := labelWidth + valueWidth
+    99
+   100      var sb strings.Builder
+   101      fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">`, totalWidth, label, value)
+   102      sb.WriteString(`<title>`)
+   103      fmt.Fprintf(&sb, "%s: %s", label, value)
+   104      sb.WriteString(`</title>`)
+   105      sb.WriteString(`<linearGradient id="s" x2="0" y2="100%"><stop offset="0" stop-color="#bbb" stop-opacity=".1"/><stop offset="1" stop-opacity=".1"/></linearGradient>`)
+   106      sb.WriteString(`<clipPath id="r"><rect width="`)
+   107      fmt.Fprintf(&sb, `%d`, totalWidth)
+   108      sb.WriteString(`" height="20" rx="3" fill="#fff"/></clipPath>`)
+   109      sb.WriteString(`<g clip-path="url(#r)">`)
+   110      fmt.Fprintf(&sb, `<rect width="%d" height="20" fill="#555"/>`, labelWidth)
+   111      fmt.Fprintf(&sb, `<rect x="%d" width="%d" height="20" fill="%s"/>`, labelWidth, valueWidth, color)
+   112      fmt.Fprintf(&sb, `<rect width="%d" height="20" fill="url(#s)"/>`, totalWidth)
+   113      sb.WriteString(`</g>`)
+   114      sb.WriteString(`<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" text-rendering="geometricPrecision" font-size="110">`)
+   115      fmt.Fprintf(&sb, `<text aria-hidden="true" x="%d" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)">%s</text>`, (labelWidth*10)/2, label)
+   116      fmt.Fprintf(&sb, `<text x="%d" y="140" transform="scale(.1)">%s</text>`, (labelWidth*10)/2, label)
+   117      fmt.Fprintf(&sb, `<text aria-hidden="true" x="%d" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)">%s</text>`, labelWidth*10+(valueWidth*10)/2, value)
+   118      fmt.Fprintf(&sb, `<text x="%d" y="140" transform="scale(.1)">%s</text>`, labelWidth*10+(valueWidth*10)/2, value)
+   119      sb.WriteString(`</g></svg>`)
+   120
+   121      return sb.String()
+   122  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

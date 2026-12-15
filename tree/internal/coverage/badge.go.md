[evansims/coverlint](../../../README.md) / [internal](../README.md) / [coverage](README.md) / `badge.go`

# `internal/coverage/badge.go`

**100.0%** of statements covered: 49 of 49.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/coverage/badge.go) at `bd42826`

## Uncovered lines

None.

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
     18  // badgeColor returns a color based on coverage percentage,
     19  // using the conventional thresholds for coverage badges.
     20  func badgeColor(pct float64) string {
+    21      switch {
     22      case pct >= 90:
+    23          return "brightgreen"
     24      case pct >= 80:
+    25          return "green"
     26      case pct >= 70:
+    27          return "yellowgreen"
     28      case pct >= 60:
+    29          return "yellow"
     30      case pct >= 50:
+    31          return "orange"
     32      default:
+    33          return "red"
     34      }
     35  }
     36
     37  // badgeColorHex returns the hex color for SVG rendering.
     38  func badgeColorHex(pct float64) string {
+    39      switch {
     40      case pct >= 90:
+    41          return "#4c1"
     42      case pct >= 80:
+    43          return "#97ca00"
     44      case pct >= 70:
+    45          return "#a4a61d"
     46      case pct >= 60:
+    47          return "#dfb317"
     48      case pct >= 50:
+    49          return "#fe7d37"
     50      default:
+    51          return "#e05d44"
     52      }
     53  }
     54
     55  // shieldsEndpoint is the JSON format for shields.io endpoint badges.
     56  type shieldsEndpoint struct {
     57      SchemaVersion int    `json:"schemaVersion"`
     58      Label         string `json:"label"`
     59      Message       string `json:"message"`
     60      Color         string `json:"color"`
     61  }
     62
     63  // GenerateBadgeJSON returns a shields.io endpoint-compatible JSON string
     64  // for the given coverage percentage.
     65  func GenerateBadgeJSON(pct float64) string {
+    66      pct = clampPct(pct)
+    67      endpoint := shieldsEndpoint{
+    68          SchemaVersion: 1,
+    69          Label:         "coverage",
+    70          Message:       fmt.Sprintf("%.0f%%", pct),
+    71          Color:         badgeColor(pct),
+    72      }
+    73      data, _ := json.Marshal(endpoint)
+    74      return string(data)
+    75  }
     76
     77  // GenerateBadgeSVG returns an SVG badge string for the given coverage percentage.
     78  // All interpolated values are derived from controlled sources (numeric formatting
     79  // and hardcoded strings) — no user-controlled text reaches the SVG template.
     80  func GenerateBadgeSVG(pct float64) string {
+    81      pct = clampPct(pct)
+    82      label := "coverage"
+    83      value := fmt.Sprintf("%.0f%%", pct)
+    84      color := badgeColorHex(pct)
+    85
     86      // Approximate text widths using Verdana 11px metrics.
     87      // Average character width ~6.8px, with padding.
+    88      labelWidth := len(label)*7 + 10
+    89      valueWidth := len(value)*7 + 10
+    90      totalWidth := labelWidth + valueWidth
+    91
+    92      var sb strings.Builder
+    93      fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">`, totalWidth, label, value)
+    94      sb.WriteString(`<title>`)
+    95      fmt.Fprintf(&sb, "%s: %s", label, value)
+    96      sb.WriteString(`</title>`)
+    97      sb.WriteString(`<linearGradient id="s" x2="0" y2="100%"><stop offset="0" stop-color="#bbb" stop-opacity=".1"/><stop offset="1" stop-opacity=".1"/></linearGradient>`)
+    98      sb.WriteString(`<clipPath id="r"><rect width="`)
+    99      fmt.Fprintf(&sb, `%d`, totalWidth)
+   100      sb.WriteString(`" height="20" rx="3" fill="#fff"/></clipPath>`)
+   101      sb.WriteString(`<g clip-path="url(#r)">`)
+   102      fmt.Fprintf(&sb, `<rect width="%d" height="20" fill="#555"/>`, labelWidth)
+   103      fmt.Fprintf(&sb, `<rect x="%d" width="%d" height="20" fill="%s"/>`, labelWidth, valueWidth, color)
+   104      fmt.Fprintf(&sb, `<rect width="%d" height="20" fill="url(#s)"/>`, totalWidth)
+   105      sb.WriteString(`</g>`)
+   106      sb.WriteString(`<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" text-rendering="geometricPrecision" font-size="110">`)
+   107      fmt.Fprintf(&sb, `<text aria-hidden="true" x="%d" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)">%s</text>`, (labelWidth*10)/2, label)
+   108      fmt.Fprintf(&sb, `<text x="%d" y="140" transform="scale(.1)">%s</text>`, (labelWidth*10)/2, label)
+   109      fmt.Fprintf(&sb, `<text aria-hidden="true" x="%d" y="150" fill="#010101" fill-opacity=".3" transform="scale(.1)">%s</text>`, labelWidth*10+(valueWidth*10)/2, value)
+   110      fmt.Fprintf(&sb, `<text x="%d" y="140" transform="scale(.1)">%s</text>`, labelWidth*10+(valueWidth*10)/2, value)
+   111      sb.WriteString(`</g></svg>`)
+   112
+   113      return sb.String()
+   114  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

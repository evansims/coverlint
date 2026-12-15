[evansims/coverlint](../../../README.md) / [internal](../README.md) / [chart](README.md) / `chart.go`

# `internal/chart/chart.go`

**100.0%** of statements covered: 107 of 107.

[View on GitHub](https://github.com/evansims/coverlint/blob/bd428267a82644abdbed0f5e83f8903c6948d50d/internal/chart/chart.go) at `bd42826`

## Uncovered lines

None.

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package chart
      2
      3  import (
      4      "encoding/xml"
      5      "fmt"
      6      "math"
      7      "strconv"
      8      "strings"
      9      "time"
     10  )
     11
     12  type Theme int
     13
     14  const (
     15      Light Theme = iota
     16      Dark
     17  )
     18
     19  type Point struct {
     20      At    time.Time
     21      Value float64
     22  }
     23
     24  type Spec struct {
     25      Branch string
     26      Points []Point
     27      PR     float64
     28      Min    *float64
     29  }
     30
     31  const (
     32      MaxPoints    = 30
     33      titleRunes   = 40
     34      keyRunes     = 8
     35      sparkBlocks  = "▁▂▃▄▅▆▇█"
     36      fontFamily   = "-apple-system,BlinkMacSystemFont,'Segoe UI',system-ui,sans-serif"
     37      plotLeft     = 40.0
     38      plotRight    = 630.0
     39      lastBranchX  = 606.6
     40      plotTop      = 50.0
     41      plotBottom   = 188.2
     42      areaBase     = 202.0
     43      gridLabelX   = 32.0
     44      minLabelX    = 46.0
     45      keyDotX      = 650.0
     46      keyLabelX    = 659.0
     47      keySpacing   = 26.0
     48      dateY        = 219.0
     49      titleY       = 13.0
     50      captionY     = 31.0
     51      textBaseline = 4.0
     52  )
     53
     54  type palette struct {
     55      surface, text, muted, grid, axis, branch, pr string
     56  }
     57
     58  var (
     59      lightPalette = palette{surface: "#ffffff", text: "#1f2328", muted: "#59636e", grid: "#e7e7e7", axis: "#c2c2c2", branch: "#257de0", pr: "#f47230"}
     60      darkPalette  = palette{surface: "#0d1117", text: "#f0f6fc", muted: "#9198a1", grid: "#21262d", axis: "#3d444d", branch: "#338ced", pr: "#e76624"}
     61  )
     62
     63  func (t Theme) palette() palette {
+    64      if t == Dark {
+    65          return darkPalette
+    66      }
+    67      return lightPalette
     68  }
     69
     70  func Floor(values ...float64) float64 {
+    71      lowest := 100.0
+    72      for _, v := range values {
+    73          lowest = math.Min(lowest, v)
+    74      }
+    75      return math.Max(0, math.Min(90, math.Floor(lowest/10)*10))
     76  }
     77
     78  func Sparkline(values []float64, floor float64) string {
+    79      blocks := []rune(sparkBlocks)
+    80      var b strings.Builder
+    81      for _, v := range values {
+    82          i := int(math.Floor((v - floor) / (100 - floor) * 8))
+    83          b.WriteRune(blocks[max(0, min(len(blocks)-1, i))])
+    84      }
+    85      return b.String()
     86  }
     87
     88  func AltText(s Spec) string {
+    89      values := pointValues(s.Points)
+    90      if len(values) == 0 {
+    91          return fmt.Sprintf("Coverage on %s. This pull request: %s.", s.Branch, percent(s.PR))
+    92      }
+    93      return fmt.Sprintf("Coverage on %s: %s now %s. This pull request: %s.",
+    94          s.Branch, Sparkline(values, specFloor(s)), percent(values[len(values)-1]), percent(s.PR))
     95  }
     96
     97  func Render(s Spec, t Theme) []byte {
+    98      n := len(s.Points)
+    99      if n < 2 || n > MaxPoints {
+   100          return nil
+   101      }
+   102      p := t.palette()
+   103      floor := specFloor(s)
+   104      y := plotY(floor)
+   105      branch := escape(titleName(s.Branch))
+   106
+   107      var b strings.Builder
+   108      openChart(&b, p, AltText(s), "Coverage on "+branch+" and in this PR", fmt.Sprintf("last %d commits on %s", n, branch))
+   109      writeGrid(&b, p, floor, plotRight, s.Min)
+   110
+   111      xs, line := branchLine(s.Points, lastBranchX, y)
+   112      lastX, lastY, prY := xs[n-1], y(s.Points[n-1].Value), y(s.PR)
+   113      writeArea(&b, p, line, lastX)
+   114      fmt.Fprintf(&b, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="2" stroke-linecap="round"/>`, num(lastX), num(lastY), num(plotRight), num(prY), p.pr)
+   115      writeDot(&b, lastX, lastY, p.branch, p.surface)
+   116      writeDot(&b, plotRight, prY, p.pr, p.surface)
+   117
+   118      branchKey, prKey := keyCentres(lastY, prY)
+   119      fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4" fill="%s"/>`, num(keyDotX), num(branchKey), p.branch)
+   120      fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" fill="%s">%s <tspan font-weight="600">%s</tspan></text>`, num(keyLabelX), num(branchKey+textBaseline), p.text, escape(keyName(s.Branch)), percent(s.Points[n-1].Value))
+   121      fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="4" fill="%s"/>`, num(keyDotX), num(prKey), p.pr)
+   122      fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12" fill="%s">this PR <tspan font-weight="600">%s</tspan></text>`, num(keyLabelX), num(prKey+textBaseline), p.text, percent(s.PR))
+   123
+   124      writeDates(&b, p, s.Points, xs, "Jan 2")
+   125      b.WriteString("</svg>\n")
+   126      return []byte(b.String())
    127  }
    128
    129  func plotY(floor float64) func(float64) float64 {
+   130      return func(v float64) float64 {
+   131          return plotTop + float64((100-v)/(100-floor)*(plotBottom-plotTop))
+   132      }
    133  }
    134
    135  func openChart(b *strings.Builder, p palette, alt, title, caption string) {
+   136      fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" width="766" height="226" viewBox="0 0 766 226" role="img" font-family="%s">`, fontFamily)
+   137      fmt.Fprintf(b, `<title>%s</title>`, escape(alt))
+   138      fmt.Fprintf(b, `<text x="%s" y="%s" font-size="13" font-weight="600" fill="%s">%s</text>`, num(0), num(titleY), p.text, title)
+   139      fmt.Fprintf(b, `<text x="%s" y="%s" font-size="12" fill="%s">%s</text>`, num(0), num(captionY), p.muted, caption)
+   140  }
    141
    142  func writeGrid(b *strings.Builder, p palette, floor, right float64, minimum *float64) {
+   143      y := plotY(floor)
+   144      for _, v := range []float64{floor, (floor + 100) / 2, 100} {
+   145          fmt.Fprintf(b, `<line x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1"/>`, num(plotLeft), num(right), num(y(v)), num(y(v)), p.grid)
+   146          fmt.Fprintf(b, `<text x="%s" y="%s" font-size="11" fill="%s" text-anchor="end">%s%%</text>`, num(gridLabelX), num(y(v)+textBaseline), p.muted, level(v))
+   147      }
+   148      if minimum != nil {
+   149          my := y(*minimum)
+   150          fmt.Fprintf(b, `<line x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1"/>`, num(plotLeft), num(right), num(my), num(my), p.axis)
+   151          fmt.Fprintf(b, `<text x="%s" y="%s" font-size="11" fill="%s">%s%% minimum</text>`, num(minLabelX), num(my-6), p.muted, level(*minimum))
+   152      }
    153  }
    154
    155  func branchLine(points []Point, right float64, y func(float64) float64) ([]float64, string) {
+   156      n := len(points)
+   157      xs := make([]float64, n)
+   158      var line strings.Builder
+   159      for i, pt := range points {
+   160          xs[i] = plotLeft + float64(float64(i)*(right-plotLeft)/float64(n-1))
+   161          if i == 0 {
+   162              line.WriteString("M")
+   163          } else {
+   164              line.WriteString(" L")
+   165          }
+   166          fmt.Fprintf(&line, "%s %s", num(xs[i]), num(y(pt.Value)))
    167      }
+   168      return xs, line.String()
    169  }
    170
    171  func writeArea(b *strings.Builder, p palette, line string, lastX float64) {
+   172      fmt.Fprintf(b, `<path d="%s L%s %s L%s %s Z" fill="%s" fill-opacity="0.1"/>`, line, num(lastX), num(areaBase), num(plotLeft), num(areaBase), p.branch)
+   173      fmt.Fprintf(b, `<path d="%s" fill="none" stroke="%s" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`, line, p.branch)
+   174  }
    175
    176  func writeDot(b *strings.Builder, x, y float64, fill, ring string) {
+   177      fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="4.5" fill="%s" stroke="%s" stroke-width="2"/>`, num(x), num(y), fill, ring)
+   178  }
    179
    180  func writeDates(b *strings.Builder, p palette, points []Point, xs []float64, layout string) {
+   181      n := len(points)
+   182      ticks := []struct {
+   183          i      int
+   184          anchor string
+   185      }{{0, "start"}, {n / 2, "middle"}, {n - 1, "end"}}
+   186      drawn := ""
+   187      for _, tick := range ticks {
+   188          if tick.anchor == "middle" && tick.i == n-1 {
+   189              continue
    190          }
+   191          label := points[tick.i].At.UTC().Format(layout)
+   192          if label == drawn {
+   193              continue
    194          }
+   195          drawn = label
+   196          fmt.Fprintf(b, `<text x="%s" y="%s" font-size="11" fill="%s" text-anchor="%s">%s</text>`, num(xs[tick.i]), num(dateY), p.muted, tick.anchor, label)
    197      }
    198  }
    199
    200  func keyCentres(branchY, prY float64) (float64, float64) {
+   201      if math.Abs(branchY-prY) >= keySpacing {
+   202          return branchY, prY
+   203      }
+   204      mid := (branchY + prY) / 2
+   205      if branchY <= prY {
+   206          return mid - keySpacing/2, mid + keySpacing/2
+   207      }
+   208      return mid + keySpacing/2, mid - keySpacing/2
    209  }
    210
    211  func pointValues(points []Point) []float64 {
+   212      values := make([]float64, len(points))
+   213      for i, p := range points {
+   214          values[i] = p.Value
+   215      }
+   216      return values
    217  }
    218
    219  func specFloor(s Spec) float64 {
+   220      values := append(pointValues(s.Points), s.PR)
+   221      if s.Min != nil {
+   222          values = append(values, *s.Min)
+   223      }
+   224      return Floor(values...)
    225  }
    226
    227  func titleName(branch string) string {
+   228      return cut(branch, titleRunes, titleRunes)
+   229  }
    230
    231  func keyName(branch string) string {
+   232      return cut(branch, keyRunes, keyRunes-1)
+   233  }
    234
    235  func cut(s string, limit, keep int) string {
+   236      runes := []rune(s)
+   237      if len(runes) <= limit {
+   238          return s
+   239      }
+   240      return string(runes[:keep]) + "…"
    241  }
    242
    243  func escape(s string) string {
+   244      var b strings.Builder
+   245      _ = xml.EscapeText(&b, []byte(s))
+   246      return b.String()
+   247  }
    248
    249  func num(v float64) string {
+   250      return strconv.FormatFloat(v, 'f', 1, 64)
+   251  }
    252
    253  func percent(v float64) string {
+   254      return num(v) + "%"
+   255  }
    256
    257  func level(v float64) string {
+   258      if v == math.Trunc(v) {
+   259          return strconv.FormatFloat(v, 'f', 0, 64)
+   260      }
+   261      return num(v)
    262  }
```

<sub>Generated by [Coverlint](https://github.com/evansims/coverlint).</sub>

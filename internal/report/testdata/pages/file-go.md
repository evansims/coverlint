[evansims/coverlint](../../../README.md) / [internal](../README.md) / [store](README.md) / `pick.go`

# `internal/store/pick.go`

**71.4%** of statements covered: 5 of 7. 4 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go) at `9bf3a4c`

## Uncovered lines

[5-6](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go#L5-L6), [8-9](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go#L8-L9)

## History

| Date | Change | Coverage | Pull request |
| :--- | ---: | ---: | :--- |
| 2026-12-14 | ▲ 8.9 | 71.4% | [#55 Speed up the store](https://github.com/evansims/coverlint/pull/55) `9bf3a4c` |
| 2026-12-10 | no change | 62.5% | direct push `37a4e26` |
| 2026-12-01 | added | 62.5% | [#47 Add the store](https://github.com/evansims/coverlint/pull/47) `7622c8c` |

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements. The column after the line number is how many times the line ran.

```diff
      1         package store
      2
+     3  1234x  func Pick(a, b int) int {
+     4  1234x      if a > b {
-     5                 return a
-     6             }
+     7     4x      for a < b {
-     8                 a++
-     9             }
+    10     4x      return a
     11         }
+    12     1x  var zero = Pick(0, 0)
```

[evansims/coverlint](../../../README.md) / [internal](../README.md) / [store](README.md) / `pick.go`

# `internal/store/pick.go`

**71.4%** of statements covered: 5 of 7. 4 lines not covered.

[View on GitHub](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go) at `9bf3a4c`

## Uncovered lines

[5-6](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go#L5-L6), [8-9](https://github.com/evansims/coverlint/blob/9bf3a4c658f686ce23cdfe09bb3d38a2e4e3f552/internal/store/pick.go#L8-L9)

## Source

Lines starting with + (green) ran during the tests, lines starting with - (red) never ran, and unmarked lines hold no statements.

```diff
      1  package store
      2
+     3  func Pick(a, b int) int {
+     4      if a > b {
-     5          return a
-     6      }
+     7      for a < b {
-     8          a++
-     9      }
+    10      return a
     11  }
+    12  var zero = Pick(0, 0)
```

# Monorepos

This page shows how to check several languages in one step, or hold parts of a repository to different minimums.

```yaml
- uses: evansims/coverlint@v1
  with:
    format: |
      gocover
      lcov
      cobertura
    path: |
      go-service/cover.out
      node-service/coverage/lcov.info
      python-service/coverage.xml
    min-coverage: 80
```

The job summary has a row per format and a `Total` row. Thresholds apply to `Total` only, so each format's `results` entry has `passed: true`. Each file is tried against the formats in order, not paired by position. A format listed twice counts once. A metric a report gives only as totals, such as LCOV without `DA` lines, is merged by adding totals. Where Cobertura and JaCoCo count a line's branches, a merged line has the most branches any one report covered.

For a different minimum per area, use one step per area, each with its own `path` and `min-coverage`. With [Coverage Insights](insights.md), set `record: true` on only one of them: the publish job fails on a run with two records.

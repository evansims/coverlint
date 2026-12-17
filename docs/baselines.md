# Baselines

This page shows how to fail a pull request when its score drops below the default branch's.

Set `min-delta` to the lowest change in score you accept: `0` fails on any drop, and `-2` allows a drop of up to 2 points.

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
    min-delta: -2
```

The step compares against `coverage-baseline.json`, which the [publish action](insights.md) stores on its data branch after each push to the default branch that passes its checks. The step reads it with the `token` input, which needs `contents: read`. If you set the publish action's `branch`, set `baseline-branch` to match.

The step warns and skips the comparison when the data branch holds no baseline yet, as before the first passing push, when it cannot read the baseline, or when the baseline is not valid JSON.

A `baseline` input is compared instead of the stored file. Without the publish action, store the `baseline` output of a passing default-branch push yourself and pass it as `baseline`.

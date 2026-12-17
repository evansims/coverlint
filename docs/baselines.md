# Baselines

This page shows how to fail a pull request when its score drops below the default branch's.

`min-delta` sets the lowest change in score you accept against the `baseline` input: `0` fails on any drop, and `-2` allows a drop of up to 2 points. The [publish action](insights.md) stores the baseline as `coverage-baseline.json` after each push to the default branch that passes its checks. Load it before the Coverlint step:

```yaml
      - name: Load previous baseline
        id: load-baseline
        env:
          REPO: ${{ github.repository }}
        run: |
          baseline=$(curl -fsL "https://raw.githubusercontent.com/${REPO}/coverlint/coverage-baseline.json" 2>/dev/null || true)
          echo "baseline=${baseline}" >> "$GITHUB_OUTPUT"

      - uses: evansims/coverlint@v1
        id: coverage
        with:
          format: gocover
          min-coverage: 80
          baseline: ${{ steps.load-baseline.outputs.baseline }}
          min-delta: -2
```

With `min-delta` alone, an empty baseline as on the first run, or a baseline that is not valid JSON, the step warns and skips the comparison. `baseline` alone compares nothing. If you set the publish action's `branch`, change `coverlint` in the URL.

Without the publish action, store the `baseline` output of a passing default-branch push yourself.

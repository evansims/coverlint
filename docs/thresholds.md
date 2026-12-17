# Thresholds

This page covers the coverage score and the minimums that fail the step.

With no minimum set, the step reports coverage and does not fail on it. A step that falls short fails with an annotation such as:

```text
coverage: score coverage 73.8% < 90.0% required
```

With `fail-on-error: false`, a shortfall is a warning instead. To limit drops against an earlier run, see [Baselines](baselines.md).

## Coverage score

`min-coverage` is the lowest weighted score the step accepts. The score weighs line (50), branch (30), and function (20) coverage. `weight-line`, `weight-branch`, and `weight-function` change the weights: each takes 0 to 100, only their ratio matters, and 0 leaves a metric out. A metric the file has no data for, such as branches in a Go cover profile, passes its weight to the others in proportion.

## Per-metric floors

`min-line`, `min-branch`, and `min-function` each set a minimum for one metric, whatever the score:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
    min-branch: 60 # fails if branch drops below 60%, even if the overall score passes
```

A floor for a metric the file does not report, such as `min-branch` with `gocover`, is skipped with a notice.

## Changed lines

`min-patch` sets the minimum percentage of the lines a pull request adds or modifies that tests must cover. Coverlint checks it on `pull_request` events only, and a shortfall fails with `coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)`.

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
    min-patch: 80 # fails if fewer than 80% of the changed lines are covered
```

| Report                          | Covered                 | Not covered                         | Not counted       |
| ------------------------------- | ----------------------- | ----------------------------------- | ----------------- |
| LCOV, Cobertura, Clover, JaCoCo | Hit count above 0       | Hit count of 0                      | Line not listed   |
| Go cover profile                | A block spanning it ran | Every block spanning it has count 0 | No block spans it |

Deleted lines and unchanged context do not count, and a pull request with no measurable changed lines passes.

When the action reads the diff, on pull requests with `min-patch` set or `record: true`, the job summary lists each file's uncovered ranges, up to 10 ranges become warning annotations within the `annotations` setting, and the `patch` output carries the result as JSON.

### Permissions

The action reads the diff with the `token` input, which defaults to the job's `GITHUB_TOKEN`:

| Checked-out commit                                                               | Permissions                                |
| -------------------------------------------------------------------------------- | ------------------------------------------ |
| The pull request's merge commit, the `actions/checkout` default                  | `contents: read`                           |
| The pull request's head commit, `ref: ${{ github.event.pull_request.head.sha }}` | `contents: read` and `pull-requests: read` |

For any other checked-out commit, or when GitHub does not return the diff (too large, or a missing permission), Coverlint skips the check with a warning.

With `min-delta` set and no `baseline`, the action also reads the stored [baseline](baselines.md) with the same token, which needs `contents: read`.

### Matching files

A changed file matches a report entry when one path ends with the other, by whole path segments: `github.com/you/repo/pkg/a.go` matches `pkg/a.go`, and `/home/runner/work/repo/repo/src/a.ts` matches `src/a.ts`. The longest match wins. A changed file with no entry, such as documentation, is ignored. In detail:

- `\` reads as `/`, and a relative report path is also tried with `working-directory` in front.
- A report path no longer than the changed path needs only to end the same way.
- A longer report path's extra leading part must lie within the directories shared by every entry of its kind (Go cover profile entries, absolute paths, or other relative paths), counting a prepended `working-directory` as shared. So an unlisted root `main.go` does not match a measured `cmd/app/main.go` when other measured files sit outside `cmd/app`. Go or absolute entries that share no leading directory skip this check.
- Among equal matches, the entry with the shortest extra part wins if it alone is that short and every other tied entry's extra part starts with it: `src/a.ts` matches `src/a.ts` over `src/src/a.ts`. Otherwise the changed file is left out and named in the job summary. When several changed files match the same entry equally well, all of them are left out.
- When every measured file of a kind sits in one directory, an unlisted root file matches a measured file of the same name there: a new root `a.ts` matches `src/a.ts` when `src` holds every measured file.

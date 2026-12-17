# Coverlint

[![Release](https://img.shields.io/github/v/release/evansims/coverlint?sort=semver)](https://github.com/evansims/coverlint/releases/latest)
[![Marketplace](https://img.shields.io/badge/marketplace-coverlint-blue?logo=github)](https://github.com/marketplace/actions/coverlint)
[![Coverage](https://raw.githubusercontent.com/evansims/coverlint/coverlint/coverage.svg)](https://github.com/evansims/coverlint/blob/coverlint/README.md)

[![SLSA 3](https://slsa.dev/images/gh-badge-level3.svg)](https://github.com/evansims/coverlint/blob/main/docs/security.md#verifying-releases)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/evansims/coverlint/badge)](https://scorecard.dev/viewer/?uri=github.com/evansims/coverlint)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18113/badge)](https://www.bestpractices.dev/projects/18113)
[![License](https://img.shields.io/badge/license-Apache--2.0%20OR%20MIT-blue)](#license)

Coverlint checks test coverage in GitHub Actions. It reads the coverage file your tests write, fails the step when coverage falls below your minimums, and reports the result in the job summary and as annotations. The coverage file stays on the runner, and you need no account, service, or secret.

Coverlint reads [five coverage formats](#supported-formats) and runs on Linux, macOS, and Windows runners, on x64 and arm64.

## Quick Start

Add Coverlint after the step that runs your tests:

```yaml
name: Tests
on:
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6
      - run: go test -coverprofile=cover.out ./...
      - uses: evansims/coverlint@v1
        with:
          min-coverage: 80
```

Without `format` and `path`, Coverlint finds the coverage file and detects its format. The step fails when the score is below 80%, and the job summary lists up to five files with the most uncovered lines. [Languages](https://github.com/evansims/coverlint/blob/main/docs/languages.md) has the test command and `format` for Rust, TypeScript, JavaScript, Python, PHP, and Java.

If your organization allows only selected actions, also allow `actions/upload-artifact`: the runner fetches it for every job that uses Coverlint. [Security](https://github.com/evansims/coverlint/blob/main/docs/security.md#allowed-actions) lists what each job needs.

## Supported Formats

| Format           | `format`    | Metrics                                                      | Written by                                           |
| ---------------- | ----------- | ------------------------------------------------------------ | ---------------------------------------------------- |
| LCOV             | `lcov`      | line, branch, function                                       | `cargo llvm-cov`, `c8`, `istanbul`, `jest`, `vitest` |
| Go cover profile | `gocover`   | line, counted in statements                                  | `go test -coverprofile`                              |
| Cobertura XML    | `cobertura` | line, branch, function                                       | `pytest-cov`, `istanbul`, `cargo tarpaulin`          |
| Clover XML       | `clover`    | line (statements), branch (conditionals), function (methods) | `phpunit`                                            |
| JaCoCo XML       | `jacoco`    | line, branch, function (methods)                             | Gradle and Maven JaCoCo plugins                      |

## Thresholds

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
    min-branch: 60
    min-patch: 80
```

`min-coverage` is the lowest score the step accepts, weighted from line (50), branch (30), and function (20) coverage. `min-line`, `min-branch`, and `min-function` each set a floor for one metric. On pull requests, `min-patch` sets the percentage of changed lines that tests must cover. [Thresholds](https://github.com/evansims/coverlint/blob/main/docs/thresholds.md) covers the weights, how changed lines match the report, and the permissions `min-patch` needs.

## Coverage Insights

Set `record: true` on the Coverlint step and add the publish action in a second workflow to keep coverage history on a branch of your repository, `coverlint` by default. Only the second workflow holds write permissions, so its pull request comment works on pull requests from forks and Dependabot. [Coverage Insights](https://github.com/evansims/coverlint/blob/main/docs/insights.md) has both workflows.

- **[Pull request comment](https://github.com/evansims/coverlint/blob/main/docs/insights.md#the-pull-request-comment).** Each pull request gets one comment, edited by later runs, with its score against the base branch. A pull request that fails a check, lowers the score, or leaves changed lines uncovered also gets a trend chart and the uncovered lines.
- **[Coverage report](https://github.com/evansims/coverlint/blob/main/docs/insights.md#the-coverage-report).** With `report: true`, each push to the default branch updates Markdown pages on the data branch that show each file's source marked by coverage. The report copies each measured source file to the data branch.
- **[Badges](https://github.com/evansims/coverlint/blob/main/docs/badges.md).** The data branch holds a badge for the default branch and for each recorded branch: `![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)`.
- **[Baselines](https://github.com/evansims/coverlint/blob/main/docs/baselines.md).** `min-delta` sets how far a pull request's score may drop below the baseline the publish action stores.

## Inputs

| Input               | Description                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------ |
| `format`            | Coverage format(s) from [Supported Formats](#supported-formats), one per line or comma-separated. Auto-detected if omitted |
| `path`              | Path(s) to coverage files, one per line or comma-separated, relative to `working-directory` and inside it. `*`, `?`, and `[...]` match within one directory level, and `**` does not recurse. A file can be up to 50 MB. [Auto-discovered](https://github.com/evansims/coverlint/blob/main/docs/languages.md#finding-the-coverage-file) if omitted |
| `min-coverage`      | Minimum weighted coverage score (0-100), computed from line, branch, and function coverage             |
| `min-line`          | Minimum line coverage (0-100), checked independently of the weighted score                             |
| `min-branch`        | Minimum branch coverage (0-100), checked independently                                                 |
| `min-function`      | Minimum function coverage (0-100), checked independently                                               |
| `weight-line`       | Relative weight, 0-100, for line coverage in the score (default: `50`)                                 |
| `weight-branch`     | Relative weight, 0-100, for branch coverage in the score (default: `30`)                               |
| `weight-function`   | Relative weight, 0-100, for function coverage in the score (default: `20`)                             |
| `working-directory` | Working directory for resolving relative paths (default: `.`)                                          |
| `fail-on-error`     | Fail the action when thresholds are not met (default: `true`)                                          |
| `suggestions`       | Show the 5 files with the most uncovered lines in the job summary (default: `true`)                    |
| `annotations`       | Annotation output: `true` (default), `false`, or a max count                                           |
| `baseline`          | JSON from an earlier run's `baseline` output, compared instead of the stored baseline. Used only when `min-delta` is set |
| `min-delta`         | Lowest allowed change in score against the [stored baseline](https://github.com/evansims/coverlint/blob/main/docs/baselines.md), from -100 to 100 (`0` = no drop, `-2` = a drop of up to 2 points). Skipped with a warning when the baseline cannot be loaded |
| `baseline-branch`   | Branch to load the stored baseline from. Match the publish action's `branch` (default: `coverlint`)    |
| `min-patch`         | Minimum percentage (0-100) of [changed lines](https://github.com/evansims/coverlint/blob/main/docs/thresholds.md#changed-lines) covered by tests. Checked on `pull_request` events only |
| `sarif`             | SARIF output: `true` (default max 500 results), `false`, or a number (default: `false`)                |
| `record`            | Upload a record of this run as a workflow artifact for the [publish action](https://github.com/evansims/coverlint/blob/main/docs/insights.md) (default: `false`) |
| `token`             | Token used to fetch the pull request diff when `min-patch` is set or `record` is `true`, and the stored baseline when `min-delta` is set and `baseline` is empty. See [Permissions](https://github.com/evansims/coverlint/blob/main/docs/thresholds.md#permissions) for the permissions it needs (default: `${{ github.token }}`) |

## Documentation

- [Languages](https://github.com/evansims/coverlint/blob/main/docs/languages.md): the test command and `format` for each language, and where Coverlint looks for coverage files.
- [Thresholds](https://github.com/evansims/coverlint/blob/main/docs/thresholds.md): the coverage score and its weights, per-metric floors, and changed-line coverage.
- [Coverage Insights](https://github.com/evansims/coverlint/blob/main/docs/insights.md): the publish action, its pull request comment, its data branch, and the coverage report.
- [Baselines](https://github.com/evansims/coverlint/blob/main/docs/baselines.md): failing a pull request when its score drops.
- [Badges](https://github.com/evansims/coverlint/blob/main/docs/badges.md): coverage badges for the default branch and other branches.
- [Monorepos](https://github.com/evansims/coverlint/blob/main/docs/monorepos.md): several languages in one step, and a different minimum per area.
- [Code Scanning](https://github.com/evansims/coverlint/blob/main/docs/code-scanning.md): uncovered lines as Code Scanning alerts.
- [Migrating from Codecov or Coveralls](https://github.com/evansims/coverlint/blob/main/docs/migrating.md): how Coverlint compares with a hosted service, and how to replace its upload step.
- [Security](https://github.com/evansims/coverlint/blob/main/docs/security.md): what Coverlint reads and sends, pinning by commit SHA, and verifying releases.
- [Reference](https://github.com/evansims/coverlint/blob/main/docs/reference.md): requirements, outputs, exit codes, and the publish action's inputs and outputs.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to report a problem, build, and test.

## License

Dual-licensed under [Apache 2.0](LICENSE-APACHE) and [MIT](LICENSE-MIT). Choose whichever you prefer.

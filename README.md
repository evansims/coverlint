# Coverlint

[![Release](https://img.shields.io/github/v/release/evansims/coverlint?sort=semver)](https://github.com/evansims/coverlint/releases/latest)
[![Marketplace](https://img.shields.io/badge/marketplace-coverlint-blue?logo=github)](https://github.com/marketplace/actions/coverlint)
[![Coverage](https://raw.githubusercontent.com/evansims/coverlint/coverlint/coverage.svg)](https://github.com/evansims/coverlint/blob/coverlint/README.md)
[![Go Reference](https://pkg.go.dev/badge/github.com/evansims/coverlint.svg)](https://pkg.go.dev/github.com/evansims/coverlint)

[![SLSA 3](https://slsa.dev/images/gh-badge-level3.svg)](#verifying-releases)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/evansims/coverlint/badge)](https://scorecard.dev/viewer/?uri=github.com/evansims/coverlint)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18113/badge)](https://www.bestpractices.dev/projects/18113)
[![License](https://img.shields.io/badge/license-Apache--2.0%20OR%20MIT-blue)](#license)

Coverage checks for GitHub Actions — no external services, no secrets, no accounts. Add one step to your workflow, set a threshold, and get pass/fail results with annotations and a job summary.

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
```

Coverlint parses coverage files in [all major formats](#supported-formats), enforces configurable thresholds, and runs entirely within your GitHub Actions runner. It supports Linux, macOS, and Windows runners on x64 and arm64.

## What You Get

Every run writes a job summary. This one is Coverlint checking its own code:

| Name    | Score | Line  | Status |
| ------- | ----- | ----- | ------ |
| gocover | 97.7% | 97.7% | Pass   |

**Top Opportunities for Coverage Improvement**

| File                                                          | Coverage | Uncovered Lines |
| ------------------------------------------------------------- | -------- | --------------- |
| `github.com/evansims/coverlint/internal/coverage/discover.go` | 89.6%    | 7               |
| `github.com/evansims/coverlint/internal/coverage/output.go`   | 95.3%    | 6               |
| `github.com/evansims/coverlint/internal/coverage/coverage.go` | 97.0%    | 6               |

The step also annotates the run. When coverage meets every minimum:

```text
coverage: score 97.7%, line 97.7% — all minimums met
```

When it falls short, the step fails:

```text
coverage: score coverage 73.8% < 90.0% required
```

The same step can also:

- [fail a pull request when coverage drops](#baseline--regression-detection) against a stored baseline
- [show uncovered lines in Code Scanning](#code-scanning-integration)
- [publish a coverage badge](#coverage-badges) from your own repository
- [comment on pull requests](#pr-comments)
- [combine several languages](#monorepo) into one result

## Why Coverlint

- **Nothing to sign up for.** Coverlint is one step in your workflow. It reads the report your tests already write, and that report never leaves the runner.
- **No token to manage.** By default the action uses no secrets and never reads `GITHUB_TOKEN`. With `min-patch` set or `record: true`, it uses the job's read-only token for one request on pull request runs: the pull request's diff. Either way the check behaves the same on pull requests from forks and from Dependabot, where repository secrets are not available.
- **One step for every language.** LCOV, Cobertura, Clover, JaCoCo, and Go cover profiles are parsed by the same action, and a monorepo can merge them into one result.
- **Runs wherever Actions runs.** It is a single static binary for Linux, macOS, and Windows on x64 and arm64. It needs no container and no language runtime.
- **A pin that covers the binary.** Pinning the action to a commit SHA also pins the SHA-256 of the binary it downloads. Releases are reproducible, carry SLSA Build Level 3 provenance, and can be [verified independently](#verifying-releases).

### Coverlint or a Hosted Coverage Service

Codecov and Coveralls are hosted services. Coverlint is an alternative for teams that want a coverage gate without one.

|                                | Coverlint                                                                                                                       | Hosted service                                                             |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| Account with a third party     | None                                                                                                                            | Required                                                                   |
| Where your coverage file goes  | Stays on the runner                                                                                                             | Uploaded to the service                                                    |
| Credentials                    | None for the check. The workflow's `GITHUB_TOKEN` for [`min-patch`](#changed-lines) and [Coverage Insights](#coverage-insights) | Codecov: an upload token or OIDC. Coveralls: the workflow's `GITHUB_TOKEN` |
| History                        | Kept on a [branch of your repository](#coverage-insights), one line per recorded push                                           | Hosted dashboards and trend charts                                         |
| Pull request comments          | One comment per pull request with a trend chart, from the [publish action](#coverage-insights)                                  | Posted by the service                                                      |
| Browsable report               | Markdown pages on the data branch with each file's source marked by coverage, from the [publish action](#the-coverage-report)   | Hosted pages with each file's source                                       |
| Changed-line coverage          | [`min-patch`](#changed-lines) gates the lines a pull request changes                                                            | A service feature, such as Codecov's patch coverage                        |

A hosted service is the better choice when you want one dashboard across several CI providers. Coverlint is the better choice when you want a threshold, a summary, a badge, a pull request comment, and a coverage report without adding a vendor to your pipeline.

### Migrating from Codecov or Coveralls

Keep the step that writes your coverage file and replace the upload step. For example, from Codecov:

```yaml
- uses: codecov/codecov-action@v5
  with:
    files: ./coverage.xml
    token: ${{ secrets.CODECOV_TOKEN }}
```

or from Coveralls:

```yaml
- uses: coverallsapp/github-action@v2
```

to Coverlint:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: cobertura
    path: coverage.xml
    min-line: 80
```

- Hosted services report a line-based percentage, so `min-line` is the closest match. `min-coverage` is Coverlint's [weighted score](#coverage-score) across line, branch, and function coverage.
- A target you set in the service's configuration becomes `min-line` or `min-coverage`. An allowed drop becomes `min-delta` with a [baseline](#baseline--regression-detection).
- A README badge moves to [Coverage Badges](#coverage-badges).
- Afterwards you can delete the upload token from your repository secrets.

## Supported Formats

- **LCOV** (`lcov`) — `cargo llvm-cov`, `c8`, `istanbul`, `jest`, `vitest`
- **Go cover profile** (`gocover`) — `go test -coverprofile`
- **Cobertura XML** (`cobertura`) — `pytest-cov`, `istanbul`, `cargo tarpaulin`
- **Clover XML** (`clover`) — `phpunit`, some JS tools
- **JaCoCo XML** (`jacoco`) — Gradle/Maven JaCoCo plugin

## Usage

Add coverlint after your test step. Without any inputs, it auto-detects the format, finds your report, and shows coverage without enforcing a threshold — handy for tracking trends before you commit to a minimum:

```yaml
- uses: evansims/coverlint@v1
```

To enforce a minimum, set `min-coverage` — a combined score across line, branch, and function coverage (see [Custom Weights](#custom-weights) for how the score is computed):

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
```

Set `format` explicitly for faster runs and to avoid ambiguity when files share names (e.g. `coverage.xml` could be Cobertura or Clover):

```yaml
- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
```

## Quick Start by Language

<details>
<summary>Go</summary>

```yaml
- run: go test -coverprofile=cover.out ./...

- uses: evansims/coverlint@v1
  with:
    format: gocover
    min-coverage: 80
```

</details>

<details>
<summary>Rust</summary>

```yaml
- run: cargo llvm-cov --lcov --output-path lcov.info

- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
```

</details>

<details>
<summary>TypeScript / JavaScript</summary>

```yaml
- run: npx vitest run --coverage --coverage.reporter=lcov

- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
```

</details>

<details>
<summary>Python</summary>

```yaml
- run: pytest --cov --cov-report=xml:coverage.xml

- uses: evansims/coverlint@v1
  with:
    format: cobertura
    min-coverage: 80
```

</details>

<details>
<summary>PHP</summary>

```yaml
- run: vendor/bin/phpunit --coverage-clover=coverage.xml

- uses: evansims/coverlint@v1
  with:
    format: clover
    min-coverage: 80
```

</details>

<details>
<summary>Java (Gradle)</summary>

```yaml
- run: ./gradlew test jacocoTestReport

- uses: evansims/coverlint@v1
  with:
    format: jacoco
    min-coverage: 80
```

</details>

## Thresholds

### Coverage Score

When you set `min-coverage`, coverlint computes a weighted score from line (50), branch (30), and function (20) coverage. If your format doesn't report a metric — like branch and function in `gocover` — its weight redistributes to the rest.

### Custom Weights

Weights are relative — adjust them to match what matters to your project:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
    weight-line: 100 # only line coverage counts toward the score
    weight-branch: 0
    weight-function: 0
```

### Per-Metric Floors

Set `min-line`, `min-branch`, or `min-function` to require a minimum for a single metric, regardless of the overall score. Combine with `min-coverage` to enforce both:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
    min-branch: 60 # fails if branch drops below 60%, even if the overall score passes
```

> [!NOTE]
> If you set a floor that your format doesn't support (e.g. `min-branch` with `gocover`), it's skipped with a warning annotation.

### Per-Area Thresholds

Use separate steps when parts of your project need different bars:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: gocover
    path: cover.out
    min-coverage: 80

- uses: evansims/coverlint@v1
  with:
    format: lcov
    path: coverage/lcov.info
    min-coverage: 90
```

### Changed Lines

Set `min-patch` to require a minimum percentage of the lines a pull request changes to be covered by tests:

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
    min-patch: 80 # fails if fewer than 80% of the changed lines are covered
```

`min-patch` is checked on `pull_request` events only. On other events it is ignored.

- **Changed lines** are the lines the pull request adds or modifies. Deleted lines and unchanged context do not count.
- **Matching files.** A file in the diff matches a report entry when one path ends with the other, compared by whole path segments, after `\` separators are read as `/`. A relative report path is also tried with `working-directory` in front of it. When the two paths are the same length, or the changed path is the longer one, that is all a match needs. When the report path is the longer one, its extra leading part must lie within the leading directories shared by every report entry of the same kind. The kinds are Go cover profile entries, absolute paths, and other relative paths, and with `working-directory` in front of a path, the working directory counts as part of that shared part. This lets the Go import path `github.com/you/repo/pkg/a.go` match `pkg/a.go` and the absolute path `/home/runner/work/repo/repo/src/a.ts` match `src/a.ts`, while a root `main.go` the report does not list does not match a measured `cmd/app/main.go`. A relative report path that is not from a Go cover profile and is longer than the changed path matches only when every such entry in the report shares that leading part. When the Go cover profile entries or the absolute paths share no leading directory at all, the report mixes roots, and the extra part is not checked for that kind. The longest match wins. When more than one entry matches equally well, the one with the shortest extra leading part wins when it is the only one that short and every other tied entry's extra leading part starts with it, so a changed `src/a.ts` matches the entry `src/a.ts` over `src/src/a.ts`. Otherwise the file is left out and named in the job summary. A file that matches the same entry as another changed file equally well is also left out and named there. A changed file with no report entry, such as documentation, is ignored. One limit remains: when every measured file of a kind sits in one directory, that directory is the shared part, so a root file the report does not list still matches a measured file with the same name there. A new root `a.ts` matches a measured `src/a.ts` when `src` holds every measured file.
- **Covered lines.** For LCOV, Cobertura, Clover, and JaCoCo, a changed line with a hit count above zero is covered, a line with a count of zero is not, and a line the report does not list is not executable and does not count. For Go cover profiles, a changed line is covered when any block spanning it ran, not covered when every block spanning it has a count of zero, and does not count when no block spans it.
- A pull request with no measurable changed lines passes.

When the changed lines fall short, the step fails:

```text
coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)
```

Whenever the action reads the diff, which it does on pull requests when `min-patch` is set or `record` is `true`, the job summary gains a Changed lines section with the uncovered ranges of each file, and up to 10 of those ranges are annotated as warnings, within the `annotations` setting, so they show in the pull request's Files changed tab. The `patch` output carries the result as JSON.

The action reads the pull request's diff from the GitHub API with the `token` input, which defaults to the job's `GITHUB_TOKEN`. The permissions it needs depend on the commit you check out:

| Checked-out commit                                                               | Permissions                                |
| -------------------------------------------------------------------------------- | ------------------------------------------ |
| The pull request's merge commit, the `actions/checkout` default                  | `contents: read`                           |
| The pull request's head commit, `ref: ${{ github.event.pull_request.head.sha }}` | `contents: read` and `pull-requests: read` |

When the checked-out commit is neither, or GitHub does not return the diff (it may be too large, or the token may lack a permission), changed-line coverage is skipped with a warning and `min-patch` does not fail the step.

## Coverage Insights

Coverlint can keep coverage history in your own repository and post one comment on each pull request with its coverage, a trend chart, and the changed lines that tests miss. It can also write a [coverage report](#the-coverage-report) that you browse on GitHub. It takes two workflows: your test workflow records each run, and a second workflow publishes it. No data leaves your repository.

In your test workflow, set `record: true` on the Coverlint step:

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 90
    min-patch: 80
    record: true
```

The step uploads a record of the run as a workflow artifact, whether its checks pass or fail. The line data, which lines of each file ran, is uploaded with the record. The test job needs only `contents: read`, plus `pull-requests: read` if you check out the pull request's head commit (see [Changed Lines](#changed-lines)).

Your test workflow must also run on pushes to your base branch. The comparison, the chart, the baseline, and the report come from push runs, not from pull request runs.

Then add a workflow that runs when your test workflow completes. Set `workflows` to your test workflow's `name`:

```yaml
name: Coverage
on:
  workflow_run:
    workflows: [Tests]
    types: [completed]
permissions: {}
jobs:
  publish:
    runs-on: ubuntu-latest
    timeout-minutes: 5
    permissions:
      contents: write
      pull-requests: write
      actions: read
    concurrency:
      group: coverlint-publish
      queue: max
    steps:
      - uses: evansims/coverlint/publish@v1
        with:
          report: true
```

`report: true` writes the [coverage report](#the-coverage-report). If your repository is private, read the warning in that section first.

The publish job needs three permissions:

| Permission             | Why                                                          |
| ---------------------- | ------------------------------------------------------------ |
| `actions: read`        | Download the record from the run that triggered the workflow |
| `contents: write`      | Push the data branch                                         |
| `pull-requests: write` | Post or update the pull request comment                      |

The concurrency group stops two publish runs from pushing the data branch at the same time or out of order, and `queue: max` keeps waiting runs instead of cancelling them. `timeout-minutes: 5` ends a stuck run, which would otherwise hold the queue and every publish run waiting in it. A very large repository with the report on may need a longer `timeout-minutes`.

If your organization allows only selected actions, every job that uses Coverlint needs `actions/upload-artifact` to be allowed, whether or not you set `record`. Coverlint is a composite action with an `actions/upload-artifact` step, and the runner fetches every action a composite action uses when the job starts, whatever that step's `if:` says. The publish action also needs `actions/download-artifact`.

### What Gets Published

- A push records the branch's totals in its history, keeps its latest record, and writes the branch's badge once a push to it has passed its checks. A push to the default branch also removes the chart images of pull requests that are no longer open and the data of branches that no longer exist, and, when its checks passed, updates the root badge and the baseline.
- With `report: true`, a push to any branch also stores the line data uploaded with its record, and a push to the default branch updates the [coverage report](#the-coverage-report).
- A pull request run updates the pull request's comment and its chart images. It writes nothing else.
- A run that recorded nothing publishes nothing, and the publish job still succeeds. This happens when `record` is off, or when the test job failed before the Coverlint step uploaded its record.
- A run with two records is an error. Coverlint publishes one record per run: merge the reports and run Coverlint once, or set `record: true` on a single step.

Everything is stored on a data branch, `coverlint` by default, which the publish action creates when it does not exist:

| Path                                               | Contents                                                                                                                             |
| -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `README.md`                                        | The report's home page once a report is written. Until then, a notice that the branch is generated and not to be edited by hand      |
| `coverage.svg`                                     | Badge for the default branch                                                                                                         |
| `coverage.json`                                    | [shields.io](https://shields.io) endpoint JSON for the default branch                                                                |
| `coverage-baseline.json`                           | Baseline for the `baseline` input                                                                                                    |
| `files.md`, `changes.md`                           | The report's list of files and its list of pushes                                                                                    |
| `charts/trend-<range>-light.svg`, `-dark.svg`      | The report's trend charts, in light and dark                                                                                         |
| `tree/`                                            | The report's directory and file pages                                                                                                |
| `branches/<branch>/history.jsonl`                  | One line of totals per recorded push to that branch                                                                                  |
| `branches/<branch>/latest.json`                    | The latest record for that branch, which pull request comments compare against                                                       |
| `branches/<branch>/coverage.svg`                   | Badge for that branch: the score of its most recent push that passed its checks                                                      |
| `branches/<branch>/coverage.json`                  | [shields.io](https://shields.io) endpoint JSON for that branch                                                                       |
| `branches/<branch>/lines.json`                     | The line data uploaded with the latest record for that branch                                                                        |
| `branches/<branch>/report.json`                    | Each file in the default branch's latest report, which the next push compares against                                                |
| `branches/<branch>/changes.jsonl`                  | One line per recorded push to the default branch: the score before and after, the pull request, and the files whose coverage changed |
| `pulls/<number>/trend-light.svg`, `trend-dark.svg` | The pull request's trend chart, in light and dark                                                                                    |

The report's pages and charts, `lines.json`, `report.json`, and `changes.jsonl` are written only while `report` is on. `history.jsonl` and `changes.jsonl` grow by one line per push and are not trimmed.

The first push to the default branch after a branch is deleted removes that branch's data, and a branch created again after that starts a new history. When that push cannot list the repository's branches, the run warns and keeps the data for a later push to the default branch to remove.

A branch's directory is its name with ASCII letters, digits, `-`, and `_` kept, a `.` kept unless it is first, last, or follows another `.`, and every other byte written as `~` and two uppercase hex digits, so `release/1.x` is stored under `branches/release~2F1.x/`. The badge URLs in [Coverage Badges](#coverage-badges) and the baseline URL in [Baseline & Regression Detection](#baseline--regression-detection) read from the same files, so they work with the publish action unchanged.

### The Pull Request Comment

Each pull request gets one comment, which later runs edit in place. The publish action finds it by a hidden `<!-- coverlint -->` marker at its start. With the default token, only the action's own comment is ever edited.

When a pull request fails a check, leaves changed lines uncovered, or lowers the score, the comment opens with the result. This one is from a pull request that failed `min-patch`:

```markdown
### Coverage 96.7% ▼ 1.0 from `main`

> [!CAUTION]
> `coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)`

Passes the 90.0% minimum. `main` was 97.7% at `7622c8c`.
```

It goes on with a trend chart of the last 30 recorded pushes to the base branch and the pull request's score, a table of changed files with links to their uncovered lines, and every file's coverage in a collapsed block. The chart appears once the base branch has at least two recorded pushes. A pull request that passes, covers every changed line, and keeps the score gets a short comment: one result line, every file's coverage in a collapsed block, and a footer that links to the workflow run.

Charts are on by default. `charts: false` gives a text-only comment and stores no images. `comment: false` posts no comment. Either way, the publish job's summary shows the same content as the comment.

### The Coverage Report

Set `report: true` on the publish step to write a coverage report for your default branch to the data branch:

```yaml
- uses: evansims/coverlint/publish@v1
  with:
    report: true
```

Each push to the default branch updates the report. Pull request runs write no report pages. Once a report exists, the pull request comment's footer and the job summary of each push run link to its home page, which you open on GitHub at `https://github.com/OWNER/REPO/blob/coverlint/README.md`.

| Page                         | What it shows                                                                                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `README.md`                  | Coverage, each metric, whether each minimum is met, trend charts, a table of directories, the 10 files with the most uncovered lines, and the 5 most recent pushes |
| `files.md`                   | Every measured file, most uncovered first                                                                                                                          |
| `changes.md`                 | One row per recorded push, newest first, with the pull request GitHub associates with the pushed commit, or "direct push"                                          |
| `tree/<directory>/README.md` | One page per directory that holds measured files, with the coverage of each subdirectory and file in it                                                            |
| `tree/<path>.md`             | One page per measured file: its totals, links to its uncovered lines, its last 20 changes, and its source                                                          |

A file's source is shown in a `diff` block, which GitHub colours. A line that starts with `+` ran during the tests, a line that starts with `-` never ran, and an unmarked line holds nothing to run.

The home page draws trend charts for the last 3 months, the last 30 pushes, the last 12 months, and all time, in that order. A range is drawn only when it has at least two points and reaches further back than the ranges before it. The first chart drawn is shown and the others sit in collapsed blocks. Points are spaced evenly, one per push, not by date, and a long range is thinned to 60 points. Each chart has a light and a dark version.

Go files are counted in statements, as `go test` counts them. Other formats are counted in lines.

Source views need the Coverlint step with `record: true` and the publish action both at v1.6.0 or later. An older Coverlint step uploads no line data with the record, so the report has every page, but a file's page has no source and no links to its uncovered lines.

Limits:

- A source view is shown for a file up to 10,000 lines whose page stays under 400,000 bytes. A line longer than 1,000 characters is cut. A larger file's page has a sentence in place of its source.
- `files.md` lists up to 3,000 files, and `changes.md` up to 1,000 pushes.
- A file named in your coverage file that matches no file in the repository, such as a generated file that is not committed, is listed without a page. The home page and `files.md` each name up to 100 of these files and count the rest.
- A file's page is named after the file with `.md` added, and a page name can be up to 200 bytes, so a file whose name is longer than 197 bytes is listed without a page. So is a file in a directory whose name is longer than 200 bytes.
- If the publish action cannot fetch the pushed commit, it still publishes the history, the badge, and the baseline, leaves the report as it was, and adds a warning.

A file's page is rewritten only when something it shows has changed. A page shows how many times each line ran when the coverage format records it, so a file whose counts change gets a new page even when the same lines are covered. The home page, `changes.md`, the charts, `lines.json`, and `report.json` are rewritten on each push. Setting `report` back to `false` leaves the report as it was after the last push that wrote it. [Security](#security) describes how the publish action reads the pushed commit.

> [!WARNING]
> The report puts a copy of each measured source file on the data branch. If your repository is private and a public GitHub Pages site is built from the data branch, for example to serve the badge, that site publishes those copies.

### Security

- The test job, which runs the pull request's code, holds no write token: it needs only read permissions. The write permissions belong to the `workflow_run` workflow, which GitHub always runs from the workflow file on your default branch.
- The record carries no identity. It names no repository, pull request, commit, or branch, and the publish action takes those from the `workflow_run` event and the GitHub API.
- A pull request can make its own comment show false numbers, and nothing else. A pull request run writes only that pull request's chart images and comment, never the history, the badge, or the baseline.
- A ruleset or branch protection that covers the data branch must let GitHub Actions push to it. Otherwise the publish job fails and says so.
- The `workflow_run` workflow starts working once it is on your default branch, so it does not run for the pull request that adds it.
- With `report: true`, the publish action fetches the pushed commit's objects and reads its files through git plumbing as data. It never checks out or runs the commit.
- The line data, like the record, is untrusted input and is validated before use. Text from your repository, such as paths, pull request titles, and source, is escaped or placed in a code block before it reaches a page.
- The publish action needs the GitHub CLI (`gh`). GitHub-hosted runners include it.

### Publish Inputs

| Input     | Description                                                                                                                                                                                                         |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `branch`  | Branch that holds coverage history, badges, and pull request charts. Created as an orphan branch when it does not exist (default: `coverlint`)                                                                      |
| `charts`  | Show trend charts in the pull request comment: `true` or `false` (default: `true`)                                                                                                                                  |
| `comment` | Post or update the pull request comment (default: `true`)                                                                                                                                                           |
| `report`  | Write a [coverage report](#the-coverage-report) for the default branch to the data branch: `true` or `false`. The report holds a copy of each measured source file (default: `false`)                               |
| `token`   | Token that reads the triggering run's artifacts, pushes the data branch, and writes the pull request comment. Needs `actions: read`, `contents: write`, and `pull-requests: write` (default: `${{ github.token }}`) |

### Publish Outputs

| Output         | Description                                                                             |
| -------------- | --------------------------------------------------------------------------------------- |
| `data-sha`     | Commit on the data branch that holds this run's files, empty when nothing was published |
| `comment-file` | Path to the pull request comment Markdown, set on pull request runs                     |
| `summary-file` | Path to the job summary Markdown                                                        |

## Monorepo

Combine coverage from multiple languages in one step — you'll get a job summary that breaks down each format with a combined total. Use YAML block scalars (`|`) to pass multiple values:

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

## Auto-Detection and Discovery

You don't need to specify `format` or `path` — coverlint can figure both out. It tries each parser until one succeeds, and looks for reports in common locations:

| Format      | Searched Paths                                                                                  |
| ----------- | ----------------------------------------------------------------------------------------------- |
| `lcov`      | `coverage/lcov.info`, `lcov.info`, `coverage.lcov`                                              |
| `gocover`   | `cover.out`, `coverage.out`, `c.out`                                                            |
| `cobertura` | `coverage.xml`, `cobertura.xml`, `cobertura-coverage.xml`                                       |
| `clover`    | `coverage.xml`, `clover.xml`                                                                    |
| `jacoco`    | `build/reports/jacoco/test/jacocoTestReport.xml`, `target/site/jacoco/jacoco.xml`, `jacoco.xml` |

## Baseline & Regression Detection

[Coverage Insights](#coverage-insights) keeps `coverage-baseline.json` up to date on the `coverlint` branch for you, and the recipe below does the same with a workflow you maintain yourself.

Catch coverage regressions before they land, and fail a pull request when coverage drops. Pass a previous run's baseline as JSON and set `min-delta` to control how far the score can drop — `0` fails on any decrease, `-2` allows up to a 2-point drop. Skip `baseline` entirely if you don't need delta comparison yet.

Each run emits its own `baseline` output as JSON — store it and feed it back next time. The workflow below keeps the baseline on an orphan branch, loading it before each run and updating it after merges to `main`:

```yaml
on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    outputs:
      baseline: ${{ steps.coverage.outputs.baseline }}
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      # ... your test steps ...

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

  update-baseline:
    needs: test
    if: github.ref == 'refs/heads/main' && github.event_name == 'push'
    runs-on: ubuntu-latest
    concurrency:
      group: coverlint-update
      cancel-in-progress: false
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      - name: Push baseline
        env:
          BASELINE: ${{ needs.test.outputs.baseline }}
        run: |
          tmpdir=$(mktemp -d)
          printf '%s' "$BASELINE" > "$tmpdir/coverage-baseline.json"

          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"

          if git ls-remote --exit-code origin coverlint &>/dev/null; then
            git fetch origin coverlint
            git checkout coverlint
          else
            git checkout --orphan coverlint
            git rm -rf . 2>/dev/null || true
          fi

          cp "$tmpdir/coverage-baseline.json" .
          git add coverage-baseline.json
          git diff --cached --quiet && exit 0
          git commit -m "Update coverage baseline"
          git push origin coverlint
```

## Code Scanning Integration

See uncovered lines and blocks right in GitHub's Code Scanning tab. Enable `sarif: true` and upload the [SARIF](https://sarifweb.azurewebsites.net/) output alongside your test results:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    outputs:
      sarif: ${{ steps.coverage.outputs.sarif }}
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      # ... your test steps ...

      - uses: evansims/coverlint@v1
        id: coverage
        with:
          format: lcov
          sarif: true

  upload-sarif:
    needs: test
    runs-on: ubuntu-latest
    permissions:
      security-events: write
    steps:
      - name: Write SARIF file
        env:
          SARIF: ${{ needs.test.outputs.sarif }}
        run: printf '%s' "$SARIF" > coverage.sarif

      - uses: github/codeql-action/upload-sarif@536ab0cf61cdc964bbc218ac93b5274e7c297b2c # v4
        with:
          sarif_file: coverage.sarif
```

Results are capped at 500 by default. For large codebases, lower the cap to stay within GitHub's 1 MB action output limit — pass a number instead of `true` (e.g. `sarif: 200`).

## PR Comments

[Coverage Insights](#coverage-insights) posts a fuller comment that also works on pull requests from forks and Dependabot, and the recipe below posts a one-line comment from your test workflow. Use one or the other: both comment as `github-actions[bot]`, and the recipe edits that account's last comment, which can be the Coverage Insights comment.

Give reviewers coverage context without leaving the PR. Use the `results` output to post a summary comment:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    outputs:
      results: ${{ steps.coverage.outputs.results }}
      passed: ${{ steps.coverage.outputs.passed }}
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      # ... your test steps ...

      - uses: evansims/coverlint@v1
        id: coverage
        with:
          format: gocover
          min-coverage: 80

  comment:
    needs: test
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    permissions:
      pull-requests: write
    steps:
      - name: Comment on PR
        env:
          GH_TOKEN: ${{ github.token }}
          RESULTS: ${{ needs.test.outputs.results }}
          PASSED: ${{ needs.test.outputs.passed }}
          PR_NUMBER: ${{ github.event.pull_request.number }}
        run: |
          score=$(echo "$RESULTS" | jq -r '.[-1].score // empty') || exit 0
          status="Pass"
          if [[ "$PASSED" != "true" ]]; then status="**Fail**"; fi

          body="<!-- coverlint-coverage -->**Coverage:** ${score}% — ${status}"
          gh pr comment "$PR_NUMBER" --edit-last --body "$body" 2>/dev/null || \
            gh pr comment "$PR_NUMBER" --body "$body"
```

## Coverage Badges

[Coverage Insights](#coverage-insights) writes the same `coverage.svg` and `coverage.json` to the `coverlint` branch, so the badge URLs below work with either setup.

Show live coverage in your README — no external services or secrets needed:

```yaml
on:
  push:
    branches: [main]
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    outputs:
      badge-svg: ${{ steps.coverage.outputs.badge-svg }}
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      # ... your test steps ...

      - uses: evansims/coverlint@v1
        id: coverage
        with:
          format: gocover
          min-coverage: 80

  update-badges:
    needs: test
    if: github.ref == 'refs/heads/main' && github.event_name == 'push'
    runs-on: ubuntu-latest
    concurrency:
      group: coverlint-update
      cancel-in-progress: false
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@d23441a48e516b6c34aea4fa41551a30e30af803 # v6

      - name: Push coverage badge
        env:
          BADGE_SVG: ${{ needs.test.outputs.badge-svg }}
        run: |
          tmpdir=$(mktemp -d)
          printf '%s' "$BADGE_SVG" > "$tmpdir/coverage.svg"

          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"

          if git ls-remote --exit-code origin coverlint &>/dev/null; then
            git fetch origin coverlint
            git checkout coverlint
          else
            git checkout --orphan coverlint
            git rm -rf . 2>/dev/null || true
          fi

          cp "$tmpdir/coverage.svg" .
          git add coverage.svg
          git diff --cached --quiet && exit 0
          git commit -m "Update coverage badge"
          git push origin coverlint
```

Add to your README:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)
```

Prefer [shields.io](https://shields.io) styling? Use `badge-json` instead:

```markdown
![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.json)
```

With the [coverage report](#the-coverage-report) on, link the badge to the report's home page:

```markdown
[![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)](https://github.com/OWNER/REPO/blob/coverlint/README.md)
```

The publish action also writes a badge for each branch it records, in that branch's directory on the data branch, named as described in [What Gets Published](#what-gets-published). The badge for `release/1.x`:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/branches/release~2F1.x/coverage.svg)
```

With shields.io styling:

```markdown
![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/OWNER/REPO/coverlint/branches/release~2F1.x/coverage.json)
```

A branch badge shows the score of the branch's most recent push that passed its checks, and a branch with no such push has no badge. Branch badges need the publish action at v1.6.0 or later and a test workflow with `record: true` that runs on pushes to that branch. The `update-badges` job above writes only the root badge.

## Inputs

| Input               | Description                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------ |
| `format`            | Coverage format(s), one per line or comma-separated. Auto-detected if omitted                          |
| `path`              | Path(s) to coverage files, one per line or comma-separated. Supports globs. Auto-discovered if omitted |
| `min-coverage`      | Minimum weighted coverage score (0-100), computed from line, branch, and function coverage             |
| `min-line`          | Minimum line coverage (0-100), checked independently of the weighted score                             |
| `min-branch`        | Minimum branch coverage (0-100), checked independently                                                 |
| `min-function`      | Minimum function coverage (0-100), checked independently                                               |
| `weight-line`       | Relative weight for line coverage in score (default: `50`)                                             |
| `weight-branch`     | Relative weight for branch coverage in score (default: `30`)                                           |
| `weight-function`   | Relative weight for function coverage in score (default: `20`)                                         |
| `working-directory` | Working directory for resolving relative paths (default: `.`)                                          |
| `fail-on-error`     | Fail the action when thresholds are not met (default: `true`)                                          |
| `suggestions`       | Show top coverage improvement opportunities in job summary (default: `true`)                           |
| `annotations`       | Annotation output: `true` (default), `false`, or a max count                                           |
| `baseline`          | JSON string of previous baseline data for delta comparison                                             |
| `min-delta`         | Minimum allowed score change (e.g. `0` = no regression, `-2` = max 2pt drop). Ignored without `baseline` |
| `min-patch`         | Minimum percentage (0-100) of [changed lines](#changed-lines) covered by tests. Checked on `pull_request` events only |
| `sarif`             | SARIF output: `true` (default max 500 results), `false`, or a number (default: `false`)                |
| `record`            | Upload a record of this run as a workflow artifact for the [publish action](#coverage-insights) (default: `false`) |
| `token`             | Token used to fetch the pull request diff when `min-patch` is set or `record` is `true`. Needs `contents: read`, and `pull-requests: read` when the head commit is checked out (default: `${{ github.token }}`) |

## Outputs

| Output       | Description                                                                |
| ------------ | -------------------------------------------------------------------------- |
| `passed`     | Whether all thresholds were met (`true` or `false`)                        |
| `results`    | Coverage data as JSON                                                      |
| `badge-svg`  | Ready-to-use SVG coverage badge                                            |
| `badge-json` | Coverage badge as [shields.io](https://shields.io) endpoint JSON           |
| `baseline`   | Current run's baseline as JSON — store and feed back as the `baseline` input next run |
| `sarif`      | SARIF JSON for uploading to GitHub Code Scanning                           |
| `patch`      | Changed-line coverage as JSON, set when the pull request diff was read, e.g. `{"covered":57,"total":87,"percent":65.5,"files":[…]}` |

<details>
<summary><strong>Example <code>results</code> output</strong></summary>

The `results` JSON has one entry per format, each with a weighted `score` and available metrics. Multi-format runs include a `Total`:

```json
[
  { "name": "gocover", "score": 85, "line": 85, "passed": true },
  {
    "name": "lcov",
    "score": 77,
    "line": 78.3,
    "branch": 65.2,
    "function": 90.1,
    "passed": true
  },
  {
    "name": "Total",
    "score": 79,
    "line": 81.1,
    "branch": 65.2,
    "function": 90.1,
    "passed": true
  }
]
```

Use GitHub Actions' `fromJSON()` expression to read values in later steps:

```yaml
- env:
    LINE: ${{ fromJSON(steps.coverage.outputs.results)[0].line }}
  run: echo "Line coverage is ${LINE}%"
```

</details>

## Exit Codes

| Code | Meaning                                   |
| ---- | ----------------------------------------- |
| 0    | All checks passed                         |
| 1    | Coverage below threshold                  |
| 2    | Configuration, parse, or unexpected error |

This distinction helps you tell apart "coverage is too low" from "something is broken." If you see exit 1, your tests ran fine but coverage fell short. Exit 2 usually means the action step itself needs fixing.

## Pinning

[Pin actions by commit SHA](https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions#using-third-party-actions) in production workflows and use [Dependabot](https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/about-dependabot-version-updates) to keep them current. If you prefer a floating tag, `@v1` follows the latest v1 release. Either way, a release commit always installs the binary built for that same release.

The examples in this README use `@v1` for brevity. To pin the current release:

```yaml
- uses: evansims/coverlint@77bf360b1e0e5d7b99d774caf7bea557e04926f1 # v1.5.0
- uses: evansims/coverlint/publish@77bf360b1e0e5d7b99d774caf7bea557e04926f1 # v1.5.0
```

A commit SHA pin covers the binary as well as the action: every release commit carries the SHA-256 of each platform binary, and the action refuses to run a download that does not match. All releases use [immutable tags](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases).

## Verifying Releases

Release binaries are built with [SLSA Build Level 3](https://slsa.dev/spec/v1.0/levels) provenance, and `checksums.txt` is signed with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/). To check a release yourself, using [`slsa-verifier`](https://github.com/slsa-framework/slsa-verifier) for the provenance:

```bash
tag=v1.2.5
gh release download "$tag" --repo evansims/coverlint \
  --pattern checksums.txt --pattern checksums.txt.bundle \
  --pattern 'coverlint_linux_amd64*'

cosign verify-blob checksums.txt \
  --bundle checksums.txt.bundle \
  --certificate-identity "https://github.com/evansims/coverlint/.github/workflows/release.yml@refs/tags/${tag}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com

sha256sum --check --ignore-missing checksums.txt

slsa-verifier verify-artifact coverlint_linux_amd64 \
  --provenance-path coverlint_linux_amd64.intoto.jsonl \
  --source-uri github.com/evansims/coverlint \
  --source-tag "$tag"
```

Release builds are reproducible. From a checkout of a release tag, `./release.sh --digests` rebuilds every platform binary and prints the SHA-256 digests that `scripts/install.sh` pins for that release.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full guide. To clone and run the tests you need only standard Go tooling:

```bash
git clone https://github.com/evansims/coverlint.git && cd coverlint
go test -race -cover ./...
go vet ./...
```

## License

Dual-licensed under [Apache 2.0](LICENSE-APACHE) and [MIT](LICENSE-MIT). Choose whichever you prefer.

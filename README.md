# Coverlint

[![Release](https://img.shields.io/github/v/release/evansims/coverlint?sort=semver)](https://github.com/evansims/coverlint/releases/latest)
[![Marketplace](https://img.shields.io/badge/marketplace-coverlint-blue?logo=github)](https://github.com/marketplace/actions/coverlint)
[![Coverage](https://raw.githubusercontent.com/evansims/coverlint/coverlint/coverage.svg)](https://github.com/evansims/coverlint/blob/coverlint/README.md)
[![Go Reference](https://pkg.go.dev/badge/github.com/evansims/coverlint.svg)](https://pkg.go.dev/github.com/evansims/coverlint)

[![SLSA 3](https://slsa.dev/images/gh-badge-level3.svg)](#verifying-releases)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/evansims/coverlint/badge)](https://scorecard.dev/viewer/?uri=github.com/evansims/coverlint)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18113/badge)](https://www.bestpractices.dev/projects/18113)
[![License](https://img.shields.io/badge/license-Apache--2.0%20OR%20MIT-blue)](#license)

Coverage checks for GitHub Actions, with no external services, no secrets, and no accounts. Add one step to your workflow, set a threshold, and get pass/fail results with annotations and a job summary.

```yaml
- uses: evansims/coverlint@v1
  with:
    min-coverage: 80
```

Coverlint reads [five coverage formats](#supported-formats) and runs on Linux, macOS, and Windows runners, on x64 and arm64.

## What You Get

Each run that reads a coverage file writes a job summary: a results table and up to five files with the most uncovered lines. This one is from Coverlint checking its own code, with the file list cut to three:

| Name    | Score | Line  | Status |
| ------- | ----- | ----- | ------ |
| gocover | 98.1% | 98.1% | Pass   |

**Top Opportunities for Coverage Improvement**

| File                                                            | Coverage | Uncovered Lines |
| --------------------------------------------------------------- | -------- | --------------- |
| `github.com/evansims/coverlint/internal/publish/store.go`       | 94.5%    | 22              |
| `github.com/evansims/coverlint/internal/publish/reportstore.go` | 89.5%    | 15              |
| `github.com/evansims/coverlint/internal/coverage/output.go`     | 94.4%    | 8               |

The step also annotates the run. When coverage meets every minimum:

```text
coverage: score 98.1%, line 98.1% — all minimums met
```

When it falls short, the step fails:

```text
coverage: score coverage 73.8% < 90.0% required
```

Coverlint can also:

- [fail a pull request when too few of its changed lines are covered](#changed-lines)
- [fail a pull request when coverage drops](#baseline--regression-detection) against a stored baseline
- [keep coverage history, comment on pull requests, publish badges, and write a coverage report](#coverage-insights) on a branch of your repository, from a second workflow
- [show uncovered lines in Code Scanning](#code-scanning-integration)
- [combine several languages](#monorepo) into one result

## Why Coverlint

- **Nothing to sign up for.** Coverlint is one step in your workflow. It reads the coverage file your tests already write, and the file stays on the runner. With `record: true`, the totals and per-line results taken from it are uploaded as a workflow artifact of your repository.
- **No token to manage.** By default no step of the action is given a token or a secret. With `min-patch` set or `record: true`, the action sends the job's `GITHUB_TOKEN` in one request on pull request runs, which fetches the pull request's diff and needs only [read permissions](#changed-lines). The check therefore works on pull requests from forks and from Dependabot, where repository secrets are not available.
- **One step for every language.** The same step reads each [supported format](#supported-formats) and can [merge several reports](#monorepo) into one result.
- **No container and no language runtime.** The action downloads one static binary for the runner's platform. The runner needs `bash`, `curl`, and `sha256sum` or `shasum`, which GitHub-hosted runners include.
- **A pin that covers the binary.** A [commit SHA pin](#pinning) also fixes the SHA-256 of the binary the action downloads. Releases carry SLSA Build Level 3 provenance and can be [verified independently](#verifying-releases).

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
- uses: codecov/codecov-action@v7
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
- A target you set in the service's configuration becomes `min-line` or `min-coverage`. An allowed drop becomes `min-delta` with a [baseline](#baseline--regression-detection). `min-delta` compares the weighted score, so set `weight-branch: 0` and `weight-function: 0` to measure the drop in line coverage alone.
- The service's pull request comment and history move to [Coverage Insights](#coverage-insights), which also keeps the badge and the baseline up to date.
- A README badge moves to [Coverage Badges](#coverage-badges).
- Afterwards you can delete the upload token from your repository secrets.

## Supported Formats

| Format           | `format`    | Metrics                                                      | Written by                                           |
| ---------------- | ----------- | ------------------------------------------------------------ | ---------------------------------------------------- |
| LCOV             | `lcov`      | line, branch, function                                       | `cargo llvm-cov`, `c8`, `istanbul`, `jest`, `vitest` |
| Go cover profile | `gocover`   | line, counted in statements                                  | `go test -coverprofile`                              |
| Cobertura XML    | `cobertura` | line, branch, function                                       | `pytest-cov`, `istanbul`, `cargo tarpaulin`          |
| Clover XML       | `clover`    | line (statements), branch (conditionals), function (methods) | `phpunit`                                            |
| JaCoCo XML       | `jacoco`    | line, branch, function (methods)                             | Gradle and Maven JaCoCo plugins                      |

A metric counts only when the file has data for it. An XML file that declares entities is rejected.

## Usage

Add Coverlint after your test step. With no inputs it [finds your coverage file and detects its format](#auto-detection-and-discovery), then reports coverage without enforcing a minimum:

```yaml
- uses: evansims/coverlint@v1
```

To enforce a minimum, set `min-coverage`, the lowest [coverage score](#coverage-score) the step accepts. Set `format` to skip detection. Coverlint then tries only that parser and, when `path` is omitted, looks only in that format's [default paths](#auto-detection-and-discovery):

```yaml
- uses: evansims/coverlint@v1
  with:
    format: lcov
    min-coverage: 80
```

If your organization allows only selected actions, allow `actions/upload-artifact` for every job that uses Coverlint, with or without `record`. Coverlint is a composite action, and the runner fetches every action a composite action names when the job starts.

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

Gradle writes only the HTML report by default. Turn on the XML report in `build.gradle`:

```groovy
jacocoTestReport {
    reports {
        xml.required = true
    }
}
```

</details>

## Thresholds

### Coverage Score

Coverlint computes a weighted score on every run from line (50), branch (30), and function (20) coverage, and `min-coverage` sets its minimum. When the coverage file has no data for a metric, as a Go cover profile has none for branches or functions, that metric's weight is shared among the others in proportion.

### Custom Weights

Set `weight-line`, `weight-branch`, and `weight-function` to change the weights. Each is a number from 0 to 100, only their ratio matters, and a weight of 0 leaves that metric out of the score:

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
> A floor for a metric the coverage file does not report, such as `min-branch` with `gocover`, is skipped with a notice annotation and does not fail the step.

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

With [Coverage Insights](#coverage-insights), set `record: true` on only one of the steps. The publish job fails on a run that uploaded two records.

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
- **Matching files.** A changed file matches a report entry when one path ends with the other, compared by whole path segments. The Go import path `github.com/you/repo/pkg/a.go` matches the changed file `pkg/a.go`, and the absolute path `/home/runner/work/repo/repo/src/a.ts` matches `src/a.ts`. The longest match wins. A changed file with no report entry, such as documentation, is ignored. A changed file that ties between entries, or that matches the same entry as another changed file equally well, is left out and named in the job summary. The exact rules follow this list.
- **Covered lines.** For LCOV, Cobertura, Clover, and JaCoCo, a changed line with a hit count above zero is covered, a line with a count of zero is not, and a line the report does not list is not executable and does not count. For Go cover profiles, a changed line is covered when any block spanning it ran, not covered when every block spanning it has a count of zero, and does not count when no block spans it.
- A pull request with no measurable changed lines passes.

<details>
<summary>Exact matching rules</summary>

- `\` separators are read as `/`, and a relative report path is also tried with `working-directory` in front of it.
- When the report path is the same length as the changed path, or shorter, ending the same way is all a match needs.
- When the report path is longer, its extra leading part must lie within the leading directories shared by every report entry of the same kind. The kinds are Go cover profile entries, absolute paths, and other relative paths. With `working-directory` in front of a path, the working directory counts as part of the shared part. A root `main.go` that the report does not list does not match a measured `cmd/app/main.go` when other measured files sit outside `cmd/app`.
- When the Go cover profile entries, or the absolute paths, share no leading directory, the extra leading part is not checked for that kind.
- When several entries match equally well, the one with the shortest extra leading part wins if it is the only one that short and every other tied entry's extra leading part starts with it. A changed `src/a.ts` matches the entry `src/a.ts` over `src/src/a.ts`. Otherwise the file is left out and named in the job summary.
- When several changed files match the same entry equally well, all of them are left out and named in the job summary.
- One limit remains. When every measured file of a kind sits in one directory, that directory is the shared part, so a root file that the report does not list matches a measured file of the same name there. A new root `a.ts` matches a measured `src/a.ts` when `src` holds every measured file.

</details>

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

Your test workflow must also run on pushes. A pull request's comparison and chart come from pushes to its base branch, and the root badge, the baseline, and the report come from pushes to the default branch. None of them come from pull request runs.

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

The concurrency group stops two publish runs from pushing the data branch at the same time or out of order, and `queue: max` keeps up to 100 waiting runs instead of cancelling them. `timeout-minutes: 5` ends a stuck run, which would otherwise hold the queue and every publish run waiting in it. A large repository with the report on may need a longer `timeout-minutes`.

If your organization allows only selected actions, the publish action also needs `actions/download-artifact`.

- A ruleset or branch protection that covers the data branch must let GitHub Actions push to it. Otherwise the publish job fails and says so.
- The `workflow_run` workflow starts working once it is on your default branch, so it does not run for the pull request that adds it.
- The publish action needs the GitHub CLI (`gh`). GitHub-hosted runners include it.

### What Gets Published

- A push records the branch's totals in its history, keeps its latest record, and writes the branch's badge once a push to it has passed its checks. A push to the default branch also removes the chart images of pull requests that are no longer open and the data of branches that no longer exist, and, when its checks passed, updates the root badge and the baseline.
- With `report: true`, a push to any branch also stores the line data uploaded with its record, and a push to the default branch updates the [coverage report](#the-coverage-report).
- A pull request run updates the pull request's comment and its chart images. It writes nothing else.
- A run that recorded nothing publishes nothing, and the publish job still succeeds. This happens when `record` is off, when the test job failed before the Coverlint step uploaded its record, or when the step skipped the record with a warning, as it does for a record that would pass 4 MiB or hold more than 20,000 files.
- Only runs started by a `push` to a branch or by `pull_request` are published. A run started by another event, such as `schedule`, `workflow_dispatch`, or `pull_request_target`, a push of a tag, a cancelled or skipped run, and a pull request run whose commit is no longer the head of an open pull request publish nothing, and the publish job still succeeds.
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

When a push to the default branch cannot list the repository's branches, the run warns and keeps the data of deleted branches for a later push to remove.

A branch's directory is its name with ASCII letters, digits, `-`, and `_` kept, a `.` kept unless it is first, last, or follows another `.`, and every other byte written as `~` and two uppercase hex digits, so `release/1.x` is stored under `branches/release~2F1.x/`. A push to a branch whose directory name would be longer than 200 bytes records nothing, and the run warns.

The badge URLs in [Coverage Badges](#coverage-badges) read the root `coverage.svg` and `coverage.json`, and the baseline URL in [Baseline & Regression Detection](#baseline--regression-detection) reads `coverage-baseline.json`, so they work with the publish action unchanged.

### The Pull Request Comment

Each pull request gets one comment, which later runs edit in place. The publish action finds it by a hidden `<!-- coverlint -->` marker at its start. With the default token, the comment must also be by `github-actions[bot]`. With a custom `token`, the first comment that starts with the marker is edited, whoever wrote it.

When a pull request fails a check, leaves changed lines uncovered, or lowers the score, the comment opens with the result. This one is from a pull request that failed `min-patch`:

```markdown
### Coverage 96.7% ▼ 1.0 from `main`

> [!CAUTION]
> `coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)`

Passes the 90.0% minimum. `main` was 97.7% at `7622c8c`.
```

It goes on with a trend chart of the last 30 recorded pushes to the base branch and the pull request's score, a table of up to 25 changed files with links to up to 8 uncovered ranges each, and the coverage of up to 200 files in a collapsed block. Both lists are cut further when the comment would pass 60,000 bytes. The chart appears once the base branch has at least two recorded pushes. A pull request that passes, covers every changed line, and keeps the score gets a short comment: one result line, the same collapsed block, and a footer that links to the workflow run.

Charts are on by default. `charts: false` gives a text-only comment and stores no images. `comment: false` posts no comment. Either way, the publish job's summary shows the same content as the comment.

### The Coverage Report

Set `report: true` on the publish step to write a coverage report for your default branch to the data branch:

```yaml
- uses: evansims/coverlint/publish@v1
  with:
    report: true
```

Each push to the default branch updates the report. Once a report exists, the pull request comment's footer and the job summary of each push run link to its home page, which you open on GitHub at `https://github.com/OWNER/REPO/blob/coverlint/README.md`.

| Page                         | What it shows                                                                                                                                                                                                                              |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `README.md`                  | Coverage, each metric, whether the `min-coverage` minimum is met, the checks a failing push failed, trend charts, a table of the top-level directories and files, the 10 files with the most uncovered lines, and the 5 most recent pushes |
| `files.md`                   | Every measured file, most uncovered first                                                                                                                                                                                                  |
| `changes.md`                 | One row per recorded push, newest first, with the pull request GitHub associates with the pushed commit, or "direct push"                                                                                                                  |
| `tree/<directory>/README.md` | One page per directory that holds measured files, with the coverage of each subdirectory and file in it                                                                                                                                    |
| `tree/<path>.md`             | One page per measured file: its totals, links to its uncovered lines, its last 20 changes, and its source                                                                                                                                  |

A file's source is shown in a `diff` block, which GitHub colours. A line that starts with `+` ran during the tests, a line that starts with `-` never ran, and an unmarked line holds nothing to run. When the coverage file records hit counts, a column after the line number shows how many times each line ran.

The home page draws trend charts for the last 3 months, the last 30 pushes, the last 12 months, and all time, in that order. A range is drawn only when it has at least two points and reaches further back than the ranges before it. The first chart drawn is shown and the others sit in collapsed blocks. Points are spaced evenly, one per push, not by date, and a long range is thinned to 60 points. Each chart has a light and a dark version.

Go files are counted in statements, as `go test` counts them. Other formats are counted in lines.

Source views need the Coverlint step with `record: true` and the publish action both at v1.6.0 or later. An older Coverlint step uploads no line data with the record, so the report has every page, but a file's page has no source and no links to its uncovered lines.

Limits:

- A source view is shown for a text file up to 10,000 lines whose page stays within 400,000 bytes. A line longer than 1,000 characters is cut. A larger file, a file that is not UTF-8 text, and a Git LFS pointer each get a sentence in place of the source. Line data larger than 32 MiB is not uploaded, and the report then has no source views.
- `files.md` lists up to 3,000 files, and `changes.md` up to 1,000 pushes.
- A file named in your coverage file that matches no file in the repository, such as a generated file that is not committed, is listed without a page. The home page and `files.md` each name up to 100 of these files and count the rest.
- A file's page is named after the file with `.md` added, and a page name can be up to 200 bytes, so a file whose name is longer than 197 bytes is listed without a page. So is a file in a directory whose name is longer than 200 bytes.
- If the publish action cannot fetch the pushed commit, it still publishes the history, the badge, and the baseline, leaves the report as it was, and adds a warning.

A file's page is rewritten only when something it shows has changed, hit counts included. Setting `report` back to `false` leaves the report as it was after the last push that wrote it, and the comment and job summaries stop linking to it. [Security](#security) describes how the publish action reads the pushed commit.

> [!WARNING]
> The report puts a copy of each measured source file on the data branch. If your repository is private and a public GitHub Pages site is built from the data branch, for example to serve the badge, that site publishes those copies.

### Security

- The test job, which runs the pull request's code, holds no write token: it needs only read permissions. The write permissions belong to the `workflow_run` workflow, which GitHub always runs from the workflow file on your default branch.
- The record carries no identity. It names no repository, pull request, commit, or branch, and the publish action takes those from the `workflow_run` event and the GitHub API.
- A pull request can make its own comment show false numbers, and nothing else: a pull request run [writes only its comment and chart images](#what-gets-published).
- With `report: true`, the publish action fetches the pushed commit's objects and reads its files through git plumbing as data. It never checks out or runs the commit.
- The line data, like the record, is untrusted input and is validated before use. Text from your repository, such as paths, pull request titles, and source, is escaped or placed in a code block before it reaches a page.

### Publish Inputs

| Input     | Description                                                                                                                                                                                                         |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `branch`  | Branch that holds coverage history, badges, pull request charts, and the coverage report. Created as an orphan branch when it does not exist (default: `coverlint`)                                                 |
| `charts`  | Show trend charts in the pull request comment: `true` or `false` (default: `true`)                                                                                                                                  |
| `comment` | Post or update the pull request comment (default: `true`)                                                                                                                                                           |
| `report`  | Write a [coverage report](#the-coverage-report) for the default branch to the data branch: `true` or `false`. The report holds a copy of each measured source file (default: `false`)                               |
| `token`   | Token that reads the triggering run's artifacts, pushes the data branch, and writes the pull request comment. Needs `actions: read`, `contents: write`, and `pull-requests: write` (default: `${{ github.token }}`) |

### Publish Outputs

| Output         | Description                                                                                         |
| -------------- | --------------------------------------------------------------------------------------------------- |
| `data-sha`     | Commit on the data branch that holds this run's files, empty when nothing was published             |
| `comment-file` | Path to the pull request comment Markdown, set on pull request runs, also when `comment` is `false` |
| `summary-file` | Path to the job summary Markdown                                                                    |

## Monorepo

List several formats and paths to check more than one language in one step. The job summary has a row for each format and a `Total` row:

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

Thresholds are checked against `Total` only. A format's own row always shows Pass, and its entry in the `results` output always has `passed: true`. The two lists are not paired by position: each file is tried against the listed formats in order, so list each format once, however many files it has.

## Auto-Detection and Discovery

With `path` omitted, Coverlint looks for the files below under `working-directory`: in every row when `format` is omitted, or in the rows of the formats you set. It reads every file it finds and merges them into one result. When `format` is omitted, each file goes to the parsers in this order until one accepts it: `gocover`, `lcov`, `jacoco`, `cobertura`, `clover`. The step exits 2 when it finds no file, or when no parser accepts a file it found.

| Format      | Searched Paths                                                                                  |
| ----------- | ----------------------------------------------------------------------------------------------- |
| `lcov`      | `coverage/lcov.info`, `lcov.info`, `coverage.lcov`                                              |
| `gocover`   | `cover.out`, `coverage.out`, `c.out`                                                            |
| `cobertura` | `coverage.xml`, `cobertura.xml`, `cobertura-coverage.xml`                                       |
| `clover`    | `coverage.xml`, `clover.xml`                                                                    |
| `jacoco`    | `build/reports/jacoco/test/jacocoTestReport.xml`, `target/site/jacoco/jacoco.xml`, `jacoco.xml` |

## Baseline & Regression Detection

[Coverage Insights](#coverage-insights) maintains `coverage-baseline.json` on its data branch. The workflow below does the same without the publish action.

Pass an earlier run's `baseline` output as the `baseline` input and set `min-delta` to the lowest change in score you accept: `0` fails on any drop, and `-2` allows a drop of up to 2 points. Both inputs are needed. `baseline` alone compares nothing. With `min-delta` alone, or with a baseline that is not valid JSON, the step warns and skips the comparison, which is what happens on the first run, before a baseline is stored.

The workflow below stores the `baseline` output on the `coverlint` branch after each push to `main`, and loads it before each run. The same job writes the files for [Coverage Badges](#coverage-badges):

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
      badge-svg: ${{ steps.coverage.outputs.badge-svg }}
      badge-json: ${{ steps.coverage.outputs.badge-json }}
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

  update-data:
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

      - name: Push baseline and badge
        env:
          BASELINE: ${{ needs.test.outputs.baseline }}
          BADGE_SVG: ${{ needs.test.outputs.badge-svg }}
          BADGE_JSON: ${{ needs.test.outputs.badge-json }}
        run: |
          tmpdir=$(mktemp -d)
          printf '%s' "$BASELINE" > "$tmpdir/coverage-baseline.json"
          printf '%s' "$BADGE_SVG" > "$tmpdir/coverage.svg"
          printf '%s' "$BADGE_JSON" > "$tmpdir/coverage.json"

          git config user.name "github-actions[bot]"
          git config user.email "41898282+github-actions[bot]@users.noreply.github.com"

          if git ls-remote --exit-code origin coverlint &>/dev/null; then
            git fetch origin coverlint
            git checkout coverlint
          else
            git checkout --orphan coverlint
            git rm -rf . 2>/dev/null || true
          fi

          cp "$tmpdir/coverage-baseline.json" "$tmpdir/coverage.svg" "$tmpdir/coverage.json" .
          git add coverage-baseline.json coverage.svg coverage.json
          git diff --cached --quiet && exit 0
          git commit -m "Update coverage baseline and badge"
          git push origin coverlint
```

## Code Scanning Integration

With `sarif: true`, the `sarif` output holds one [SARIF](https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/sarif-support) result for each uncovered line, or for each uncovered block of a Go cover profile. Upload it to Code Scanning from a second job, so that the test job does not need `security-events: write`:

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

The output holds at most 500 results by default, taken in path order, so files that sort later are left out. Pass a number instead of `true` to set another cap, such as `sarif: 200`. The workflow above passes the SARIF between jobs as a job output, and GitHub limits a job's outputs to 1 MB, so a much higher cap can exceed it.

Each result names its file as the coverage file writes it, with a leading `/` removed, and Code Scanning reads that as a path from the repository root. A Go cover profile names files by import path (`github.com/you/repo/pkg/a.go`) and some tools write absolute paths, and neither is a path from the repository root. In a run that combines a Go cover profile with another format, the output holds only the other format's uncovered lines.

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

[Coverage Insights](#coverage-insights) maintains `coverage.svg` and `coverage.json` on its data branch. Without the publish action, the `update-data` job in [Baseline & Regression Detection](#baseline--regression-detection) writes them on each push to `main`.

Add to your README:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)
```

The badge shows the weighted score, rounded to a whole percent. It is bright green from 90, green from 80, yellow-green from 70, yellow from 60, orange from 50, and red below 50.

For [shields.io](https://shields.io) styling, point its endpoint badge at `coverage.json`:

```markdown
![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.json)
```

With the [coverage report](#the-coverage-report) on, link the badge to the report's home page:

```markdown
[![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)](https://github.com/OWNER/REPO/blob/coverlint/README.md)
```

The publish action also writes a badge for each branch it records, once a push to that branch has passed its checks, in that branch's directory on the data branch, named as described in [What Gets Published](#what-gets-published). The badge for `release/1.x`:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/branches/release~2F1.x/coverage.svg)
```

With shields.io styling:

```markdown
![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/OWNER/REPO/coverlint/branches/release~2F1.x/coverage.json)
```

A branch with no push that passed its checks has no badge, and a deleted branch's badge is removed with its other data on the next push to the default branch. Branch badges need the publish action at v1.6.0 or later and a test workflow with `record: true` that runs on pushes to that branch. The `update-data` job in [Baseline & Regression Detection](#baseline--regression-detection) writes only the root badge.

## Inputs

| Input               | Description                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------ |
| `format`            | Coverage format(s) from [Supported Formats](#supported-formats), one per line or comma-separated, each listed once. Auto-detected if omitted |
| `path`              | Path(s) to coverage files, one per line or comma-separated, relative to `working-directory` and inside it. `*`, `?`, and `[...]` match within one directory level, and `**` does not recurse. A file can be up to 50 MB. [Auto-discovered](#auto-detection-and-discovery) if omitted |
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
| `baseline`          | JSON from an earlier run's `baseline` output. Compared only when `min-delta` is set                    |
| `min-delta`         | Lowest allowed change in score, from -100 to 100 (`0` = no drop, `-2` = a drop of up to 2 points). Skipped with a warning without `baseline` |
| `min-patch`         | Minimum percentage (0-100) of [changed lines](#changed-lines) covered by tests. Checked on `pull_request` events only |
| `sarif`             | SARIF output: `true` (default max 500 results), `false`, or a number (default: `false`)                |
| `record`            | Upload a record of this run as a workflow artifact for the [publish action](#coverage-insights) (default: `false`) |
| `token`             | Token used to fetch the pull request diff when `min-patch` is set or `record` is `true`. See [Changed Lines](#changed-lines) for the permissions it needs (default: `${{ github.token }}`) |

## Outputs

| Output       | Description                                                                |
| ------------ | -------------------------------------------------------------------------- |
| `passed`     | Whether all thresholds were met (`true` or `false`)                        |
| `results`    | Coverage data as JSON                                                      |
| `badge-svg`  | SVG badge of the weighted score                                            |
| `badge-json` | Coverage badge as [shields.io](https://shields.io) endpoint JSON           |
| `baseline`   | This run's score and metrics as JSON, for the `baseline` input of a later run |
| `sarif`      | SARIF JSON for GitHub Code Scanning, set when the `sarif` input is on      |
| `patch`      | Changed-line coverage as JSON, set when the pull request diff was read, e.g. `{"covered":57,"total":87,"percent":65.5,"files":[…]}` |

<details>
<summary><strong>Example <code>results</code> output</strong></summary>

The `results` JSON has one entry per format, each with its weighted `score` and the metrics that format reports. A run with more than one format adds a `Total` entry, which alone carries the result: every per-format entry has `passed: true`. Real values are not rounded as they are here, so a `line` can read `66.66666666666666`.

```json
[
  { "name": "gocover", "score": 85, "line": 85, "passed": true },
  {
    "name": "lcov",
    "score": 76.7,
    "line": 78.3,
    "branch": 65.2,
    "function": 90.1,
    "passed": true
  },
  {
    "name": "Total",
    "score": 78.1,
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

| Code | Meaning                                                                                  |
| ---- | ---------------------------------------------------------------------------------------- |
| 0    | All checks passed                                                                        |
| 1    | A threshold was not met: `min-coverage`, a per-metric floor, `min-delta`, or `min-patch` |
| 2    | Configuration, parse, or unexpected error                                                |

These are the exit codes of the coverage check. With `fail-on-error: false`, a threshold that is not met is reported as a warning and the check exits 0. The install step exits 1 with its own message when it cannot download or verify the binary.

## Pinning

[Pin actions by commit SHA](https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions#using-third-party-actions) in production workflows and use [Dependabot](https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/about-dependabot-version-updates) to keep them current. If you prefer a tag, `@v1` moves to each new v1 release.

The examples in this README use `@v1` for brevity. To pin the current release:

```yaml
- uses: evansims/coverlint@77bf360b1e0e5d7b99d774caf7bea557e04926f1 # v1.5.0
- uses: evansims/coverlint/publish@77bf360b1e0e5d7b99d774caf7bea557e04926f1 # v1.5.0
```

A commit SHA pin covers the binary as well as the action: every release commit carries the SHA-256 of each platform binary, and the action refuses to run a download that does not match. Each version tag belongs to an [immutable release](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) and cannot be moved. `v1` is moved at each release.

## Verifying Releases

Release binaries are built with [SLSA Build Level 3](https://slsa.dev/spec/v1.0/levels) provenance, and `checksums.txt` is signed with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/). To check a release yourself, using [`slsa-verifier`](https://github.com/slsa-framework/slsa-verifier) for the provenance:

```bash
tag=$(gh release view --repo evansims/coverlint --json tagName --jq .tagName)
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

`checksums.txt` lists the `.tar.gz` and `.zip` archives, so the `sha256sum` step checks `coverlint_linux_amd64.tar.gz`. The action installs the bare `coverlint_linux_amd64` binary, which the `slsa-verifier` step checks.

Release builds are reproducible. From a checkout of a release tag, `./release.sh --digests` rebuilds every platform binary and prints the SHA-256 digests that `scripts/install.sh` pins for that release.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) to report a problem, build, and test.

## License

Dual-licensed under [Apache 2.0](LICENSE-APACHE) and [MIT](LICENSE-MIT). Choose whichever you prefer.

# Coverage Insights

This page covers the publish action, which keeps coverage history on a branch of your repository, comments on pull requests, and can write a coverage report you browse on GitHub.

## Setup

Your test workflow records each run, and a second workflow, which alone holds write permissions, publishes it. So the comment works on fork and Dependabot pull requests, and no data leaves your repository.

Set `record: true` on the Coverlint step:

```yaml
- uses: evansims/coverlint@v1
  with:
    record: true
```

The step uploads the record, with the lines that ran, as a workflow artifact, pass or fail. The test job needs only `contents: read`, plus `pull-requests: read` with a [head-commit checkout](thresholds.md#permissions). The test workflow must also run on pushes: comparisons come from pushes to the base branch, and the root badge, baseline, and report from pushes to the default branch.

Add a workflow that runs when your test workflow completes, with `workflows` set to its `name`:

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

`actions: read` downloads the record, `contents: write` pushes the data branch, and `pull-requests: write` posts the comment. The concurrency group publishes runs one at a time, in order, and `queue: max` holds up to 100 waiting runs. A stuck run holds the whole queue until `timeout-minutes` ends it. Raise it for a large repository with the report on. Inputs and outputs are in the [reference](reference.md#publish-inputs).

Before the first run:

- Let GitHub Actions push to the data branch in any ruleset or branch protection that covers it. Otherwise the publish job fails and says so.
- The workflow runs once it is on your default branch, so not for the pull request that adds it.
- The runner needs the GitHub CLI (`gh`), which GitHub-hosted runners include.
- If your organization limits actions, allow the [two Coverlint uses](security.md#allowed-actions).

## What gets published

- A push writes its branch's history and latest record, and the branch badge once a push passes its checks.
- A push to the default branch that passed its checks also writes the root badge and the baseline. Every default-branch push removes the charts of closed pull requests and the data of deleted branches.
- With `report: true`, a push also stores its line data, and a default-branch push updates the report.
- A pull request run writes its comment and chart images, nothing else.
- Only runs started by a `push` to a branch or by `pull_request` publish. Other runs, such as `schedule`, `workflow_dispatch`, `pull_request_target`, or a tag push, publish nothing; the job still succeeds. So does a cancelled or skipped run, a pull request run whose commit is no longer the head of an open pull request, and a run that uploaded no record (`record` off, the test job failed first, or a record over 4 MiB or 20,000 files was skipped with a warning).
- A run with two records fails the job.

## The data branch

The data branch, `coverlint` by default, is created when missing. Do not edit it by hand. Its root holds the default branch's [badge](badges.md) (`coverage.svg`, `coverage.json`), the [baseline](baselines.md) (`coverage-baseline.json`), and the report. `branches/<branch>/` holds each branch's badge, latest record, and `history.jsonl`, which gains a line per push and is not trimmed. `pulls/<number>/` holds pull request charts.

[Branch badges](badges.md#branch-badges) explains how a branch name becomes its directory. A branch whose directory name would pass 200 bytes records nothing, with a warning. Removing deleted branches' data adds a notice. When branches cannot be listed, the run warns and keeps the data. A recreated or renamed branch starts a new history once its old data is gone. Removed files stay in the data branch's git history.

## The pull request comment

Each pull request gets one comment, edited in place, found by a hidden `<!-- coverlint -->` marker. With the default token it must also be by `github-actions[bot]`. With a custom `token`, the first comment with the marker is edited, whoever wrote it.

A pull request that fails a check, leaves changed lines uncovered, or lowers the score gets the result, a trend chart of the base branch's last 30 recorded pushes (once it has two), up to 25 changed files with up to 8 uncovered ranges each, and up to 200 files' coverage in a collapsed block. Both lists are cut further to keep the comment under 60,000 bytes. Other pull requests get one result line, the same collapsed block, and a link to the run. `charts: false` drops the charts and stores no images. `comment: false` posts nothing. The job summary shows the same content either way.

## The coverage report

With `report: true`, each push to the default branch updates a report at `https://github.com/OWNER/REPO/blob/coverlint/README.md`, linked from the comment and push job summaries. It has a home page with trend charts, a list of files (`files.md`) and of pushes (`changes.md`), and a page per directory and per file under `tree/`.

A file's page shows its source in a `diff` block: `+` lines ran, `-` lines never ran, and unmarked lines hold nothing to run, with hit counts when the coverage file has them. Go counts statements; other formats count lines. Source views need the Coverlint step and the publish action at v1.6.0 or later.

Limits:

- A file over 10,000 lines or a page over 400,000 bytes, non-UTF-8 text, and a Git LFS pointer get a sentence in place of the source. Lines over 1,000 characters are cut. Line data over 32 MiB is not uploaded, so no file shows source.
- `files.md` lists up to 3,000 files and `changes.md` up to 1,000 pushes.
- A measured file that matches no repository file, such as an uncommitted generated file, a file name over 197 bytes, and a directory name over 200 bytes get no page. The home page and `files.md` name up to 100 unmatched files.
- When the pushed commit cannot be fetched, the run warns and publishes everything but the report.

Turning `report` off leaves the last report in place, unlinked.

> [!WARNING]
> The report copies each measured source file to the data branch. In a private repository, a public GitHub Pages site built from that branch publishes those copies.

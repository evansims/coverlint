# Reference

This page lists the coverage step's requirements, outputs, and exit codes, and the publish action's inputs and outputs. The coverage step's inputs are in the [README](../README.md#inputs).

## Requirements

Coverlint runs on Linux, macOS, and Windows runners, on x64 and arm64. It downloads one static binary for the runner's platform, and needs `bash`, `curl`, and `sha256sum` or `shasum`, which GitHub-hosted runners include.

## Outputs

Each run that reads a coverage file writes a job summary: a results table and, with `suggestions` on, the 5 files with the most uncovered lines.

| Output       | Description                                                                                                     |
| ------------ | --------------------------------------------------------------------------------------------------------------- |
| `passed`     | Whether all thresholds were met                                                                                 |
| `results`    | Coverage data as JSON                                                                                           |
| `badge-svg`  | SVG badge of the weighted score                                                                                 |
| `badge-json` | The badge as [shields.io](https://shields.io) endpoint JSON                                                     |
| `baseline`   | This run's score and metrics as JSON, for a later run's `baseline` input                                        |
| `sarif`      | SARIF JSON, set when the `sarif` input is on                                                                    |
| `patch`      | Changed-line coverage as JSON (`covered`, `total`, `percent`, `files`), set when the pull request diff was read |

`results` is an array with one entry per format: its `name`, weighted `score`, the metrics it reports, and `passed`. A run with several formats adds a `Total` entry, which alone carries the result. Values are not rounded.

```yaml
- env:
    LINE: ${{ fromJSON(steps.coverage.outputs.results)[0].line }}
  run: echo "Line coverage is ${LINE}%"
```

## Exit codes

| Code | Meaning                                                                                  |
| ---- | ---------------------------------------------------------------------------------------- |
| 0    | All checks passed                                                                        |
| 1    | A threshold was not met: `min-coverage`, a per-metric floor, `min-delta`, or `min-patch` |
| 2    | Configuration, parse, or unexpected error                                                |

With `fail-on-error: false`, an unmet threshold exits 0. The install step exits 1 with its own message when it cannot download or verify the binary.

## Publish inputs

| Input     | Description                                                                                                             |
| --------- | ----------------------------------------------------------------------------------------------------------------------- |
| `branch`  | Data branch, created as an orphan branch when missing (default: `coverlint`)                                            |
| `charts`  | Trend charts in the pull request comment (default: `true`)                                                              |
| `comment` | Post or update the pull request comment (default: `true`)                                                               |
| `report`  | Write the [coverage report](insights.md#the-coverage-report), which copies each measured source file (default: `false`) |
| `token`   | Needs `actions: read`, `contents: write`, and `pull-requests: write` (default: `${{ github.token }}`)                   |

## Publish outputs

| Output         | Description                                                                                         |
| -------------- | --------------------------------------------------------------------------------------------------- |
| `data-sha`     | Commit on the data branch that holds this run's files, empty when nothing was published             |
| `comment-file` | Path to the pull request comment Markdown, set on pull request runs, also when `comment` is `false` |
| `summary-file` | Path to the job summary Markdown                                                                    |

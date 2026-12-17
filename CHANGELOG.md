# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.8.0] - 2026-12-16

### Added

- With `min-delta` set and `baseline` empty, the coverage step reads `coverage-baseline.json` from the data branch itself, with the `token` input. The comparison now works in private repositories, where the `curl` load step from the docs got a 404 and was skipped. Remove that step: a baseline it passes is still compared instead, and in public repositories it could be up to 5 minutes old. When the data branch holds no baseline yet or it cannot be read, the step skips the comparison with a warning that says which. Workflows that set `min-delta` without a `baseline` used to skip the comparison and now run it, so a drop in coverage can fail the step.
- The `baseline-branch` input names the branch to load the baseline from, `coverlint` by default. Set it to the publish action's `branch` if you changed that.

## [1.7.0] - 2026-12-16

### Changed

- SARIF results name each file by its path from the repository root. Go cover profiles and absolute paths gave paths Code Scanning could not place. Existing alerts on the old paths close and reopen on the new ones once. Without the repository's file list, results keep the report's paths and a warning says why. Results for files that match no single file in the repository, including files inside Git submodules, are left out with a notice.
- The README covers the essentials. Language setup, thresholds, Coverage Insights, baselines, badges, monorepos, Code Scanning, migration, security and the full reference moved to pages under `docs/`.

## [1.6.1] - 2026-12-16

### Fixed

- Merging JaCoCo reports that cover the same lines no longer lowers branch or method coverage. Two reports with 1 of 2 and 2 of 2 branches on a line read 66.7%; they now read 100%.
- Merging Cobertura reports that cover the same files reads branch coverage line by line from `condition-coverage`. Reports at 35 of 50 and 10 of 50 branches read 45%; a merged line now has the most branches any one report covered. Reports without `condition-coverage` still add their totals.

## [1.6.0] - 2026-12-15

### Added

- The `report` input of the publish action writes a coverage report for the default branch to the data branch on each push to it: a home page with coverage, each metric, the minimums, trend charts, directories, the files with the most uncovered lines and the latest pushes, a page for every directory and measured file, a list of every file, and a list of pushes. A file's page shows its uncovered lines, its last 20 changes and its source coloured by coverage.
- The report keeps a history for each file and a table of what each push to the default branch did to coverage, with the pull request GitHub associates with the pushed commit.
- The report's home page draws trend charts for the last 3 months, the last 30 pushes, the last 12 months and all time.
- When a report exists, the pull request comment's footer and the job summary of a push run link to it.
- The publish action writes a badge for each branch it records: `branches/<branch>/coverage.svg` and `coverage.json` on the data branch, showing the branch's most recent push that passed its checks. A branch gets its badge with its first such push. The badge at the root still follows the default branch.

### Changed

- With `record: true`, the record artifact also holds `coverlint-lines.json`, the run's line-level coverage.
- On each push to the default branch, the publish action removes the coverage data of branches that no longer exist, and a notice on the run says how many.
- In a run with several formats, the job summary leaves the Status of each format's row empty. Thresholds apply to `Total` only, and those rows always showed Pass.
- Badges round the score down to a whole percent, so a badge never shows a number the score has not reached. A score of 89.5% reads 89%, where it read 90%.
- Three annotations are reworded: the notice that all minimums are met, the notice for a threshold on a metric the coverage file does not report, and the warning for `min-delta` without a baseline.

### Fixed

- With `sarif: true`, a run that combines a Go cover profile with another format reports the uncovered lines and the uncovered Go blocks. It reported only the lines.
- The SARIF output names the Coverlint version that wrote it. It always said `1.0.0`.
- A format listed twice in `format` is read once. Its files were read twice, so the summary listed the format twice and added a `Total` row.
- A metric that is exactly at its minimum passes. Some exact percentages, such as 57 of 100 lines against `min-line: 57`, were computed a hair low and failed.
- A run that merges several reports keeps every metric. Branch coverage from two or more Cobertura files was dropped, as was every metric of LCOV files without `DA` lines, and the minimums for those metrics were skipped. Their totals are now added, so the score and the `min-branch` result of such a run can change.
- The SARIF output has an empty `results` array, not `null`, when nothing is uncovered.
- `NaN` is rejected for every minimum and weight. It was accepted, and a minimum of `NaN` disabled its check.
- With fractional weights the score could come out a hair above 100, and `record: true` then skipped the record.

## [1.5.0] - 2026-12-14

### Added

- The `min-patch` input fails the step when less than the given percentage of the lines a pull request adds or changes is covered by tests. It is checked on `pull_request` events only, and the `token` input sets the token used to read the pull request's diff.
- Whenever the action reads a pull request's diff, the job summary lists each file's uncovered changed lines, up to 10 uncovered ranges are annotated as warnings, and the `patch` output carries the result as JSON.
- The `record` input uploads a record of the run as a workflow artifact, whether its checks pass or fail, for the publish action to read.
- The companion action `evansims/coverlint/publish` runs in a `workflow_run` workflow and keeps coverage history, the badge and the baseline on a data branch of your repository. It posts one comment on each pull request, edited in place, with its coverage, a trend chart and the changed lines that tests miss.
- The publish action takes the `branch`, `charts`, `comment` and `token` inputs and sets the `data-sha`, `comment-file` and `summary-file` outputs.

### Changed

- `action.yml` contains an `actions/upload-artifact` step for `record`, and the runner fetches that action for every job that uses Coverlint, even when `record` is off. Organizations that allow only selected actions must allow `actions/upload-artifact`, and also `actions/download-artifact` for the publish action.
- The release version and the pinned SHA-256 digests of the binaries are stamped in `scripts/install.sh`, which both actions run, instead of in `action.yml`.

### Fixed

- SARIF output includes the uncovered blocks of Go cover profiles, which it previously left out.
- When `min-delta` fails, the job summary row and the `passed` field of the `results` output show the failure instead of a pass.

## [1.4.3] - 2026-12-13

### Fixed

- `LICENSE-APACHE` matches the official Apache License 2.0 text, so pkg.go.dev and license scanners identify the license.

## [1.4.2] - 2026-12-12

### Fixed

- A report that no parser accepts fails with each parser's reason, cut at 300 bytes, instead of only "no configured parser succeeded".

## [1.4.1] - 2026-12-12

### Security

- All five parsers reject reports with negative counts or with more covered items than total items, in the report totals and in each file. A crafted Cobertura report could previously claim 1000% line coverage and pass any threshold.
- JaCoCo branch and method expansion is capped at 1,000,000 entries per report, and negative or overflowing counts no longer bypass the cap. A few kilobytes of crafted JaCoCo XML could previously exhaust the runner's memory.

## [1.4.0] - 2026-12-12

### Changed

- The install step downloads the release binary directly instead of an archive and `checksums.txt`, so it no longer needs `unzip` or PowerShell on Windows.

### Security

- Each release commit pins the SHA-256 digest of every platform binary in `action.yml`, and the action refuses a downloaded binary that does not match. A commit SHA pin covers the binary as well as the action, and a release fails unless its SLSA-built binaries match the pinned digests.

## [1.3.0] - 2026-12-12

### Added

- Releases include a Windows arm64 binary, and the action runs on ARM64 Windows runners.

## [1.2.6] - 2026-12-12

### Added

- `SECURITY.md` describes how to report a vulnerability privately, and the README gives the `cosign` and `slsa-verifier` commands for verifying a release.

### Changed

- The install step places the binary under `RUNNER_TEMP` and runs it by path instead of adding it to `PATH`, retries failed downloads, and fails with an explicit error on an unreleased ref, an unsupported platform or a failed download.

### Fixed

- `@v1` and every other ref install the release stamped in `action.yml`. Earlier releases built the download URL from the ref, so `@v1` requested a release that does not exist and failed.
- The install step extracts the Windows archive with PowerShell when `unzip` is missing, as it is on GitHub-hosted Windows runners.

### Security

- Release binaries are built with Go 1.27.5. Binaries built with Go 1.25.7 were affected by GO-2026-6088, unbounded recursion in `encoding/xml` that the Cobertura parser reaches.

## [1.2.5] - 2026-03-09

This release has no user-visible changes.

## [1.2.4] - 2026-03-09

Versions 1.2.0 to 1.2.3 were never published.

### Added

- The `annotations` input turns annotations off or caps how many are emitted.
- The `baseline` input and output and the `min-delta` input compare the coverage score with a stored baseline and fail the step when the score drops more than allowed.
- The `sarif` input and output produce SARIF 2.1.0 of uncovered lines and blocks for GitHub Code Scanning, capped at 500 results by default.
- Release binaries carry SLSA Build Level 3 provenance, `checksums.txt` is signed with cosign, and each archive has an SPDX SBOM.

### Changed

- Configuration, parse and unexpected errors exit with code `2`, and exit code `1` means only that coverage is below a minimum.

### Fixed

- An action pinned to a commit SHA installs the binary of its own release. Earlier releases built the download URL from the ref, which failed for a SHA.

### Security

- The install step fails when neither `sha256sum` nor `shasum` is available, instead of skipping checksum verification.
- XML reports are checked for entity declarations across the whole file instead of only the first 4 KB.
- JaCoCo branch and method expansion is capped at 10,000 entries per line and per method counter, so a small crafted report with huge counters cannot exhaust memory.
- Multiline step outputs use random delimiters, so report content cannot inject extra outputs.

## [1.1.0] - 2026-03-08

### Added

- The `min-coverage` input fails the step when the weighted coverage score is below a minimum. The score combines line, branch and function coverage and leaves out any metric the format does not report.
- The `weight-line`, `weight-branch` and `weight-function` inputs set the score's weights, which default to 50, 30 and 20.
- The `badge-svg` and `badge-json` outputs give a badge for the score as SVG and as shields.io endpoint JSON.
- The `results` output and the job summary include the weighted score.

### Changed

- The `threshold-line`, `threshold-branch` and `threshold-function` inputs are renamed `min-line`, `min-branch` and `min-function`. The old names are no longer read, so a workflow that still sets them enforces no minimum.

## [1.0.0] - 2026-03-08

### Added

- Coverlint parses LCOV, Go cover profile, Cobertura XML, Clover XML and JaCoCo XML reports, chosen with the `format` input or detected from the file.
- Coverlint finds reports in common default locations when `path` is omitted, and `path` accepts globs and lists.
- The `threshold-line`, `threshold-branch` and `threshold-function` inputs fail the step when line, branch or function coverage is below a minimum. A threshold the format does not report is skipped with a notice.
- The `fail-on-error` input, set to `false`, reports failed thresholds as warnings instead of failing the step.
- Coverlint merges several reports with line-level deduplication, and several formats in one step, with a row per format and a total in the job summary.
- The job summary shows a table of the results and, with the `suggestions` input, the files with the most uncovered lines.
- Annotations report failed thresholds and the measured coverage.
- The `results` output carries the results as JSON, and the `passed` output says whether every threshold was met.
- The `working-directory` input sets the directory that relative paths resolve from.
- Prebuilt binaries cover Linux and macOS on x64 and arm64 and Windows on x64, and the action checks the download against the release's `checksums.txt` before running it.
- Coverlint reads only reports inside the working directory and up to 50 MB, rejects XML with entity declarations, and sanitizes report text before it reaches annotations, outputs and the job summary.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.8.0...HEAD
[1.8.0]: https://github.com/evansims/coverlint/compare/v1.7.0...v1.8.0
[1.7.0]: https://github.com/evansims/coverlint/compare/v1.6.1...v1.7.0
[1.6.1]: https://github.com/evansims/coverlint/compare/v1.6.0...v1.6.1
[1.6.0]: https://github.com/evansims/coverlint/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/evansims/coverlint/compare/v1.4.3...v1.5.0
[1.4.3]: https://github.com/evansims/coverlint/compare/v1.4.2...v1.4.3
[1.4.2]: https://github.com/evansims/coverlint/compare/v1.4.1...v1.4.2
[1.4.1]: https://github.com/evansims/coverlint/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/evansims/coverlint/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/evansims/coverlint/compare/v1.2.6...v1.3.0
[1.2.6]: https://github.com/evansims/coverlint/compare/v1.2.5...v1.2.6
[1.2.5]: https://github.com/evansims/coverlint/compare/v1.2.4...v1.2.5
[1.2.4]: https://github.com/evansims/coverlint/compare/v1.1.0...v1.2.4
[1.1.0]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0

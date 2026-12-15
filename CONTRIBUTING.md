# Contributing to Coverlint

Bug reports, coverage reports that parse incorrectly, and pull requests are all welcome. Everyone taking part is expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting a Problem

- Open an [issue](https://github.com/evansims/coverlint/issues/new/choose) for bugs and feature requests. A small coverage report that reproduces the problem is the most useful thing you can attach.
- Ask questions in [Discussions](https://github.com/evansims/coverlint/discussions).
- Report security issues privately, as described in [SECURITY.md](SECURITY.md).

## Development

You need Go at the version in `go.mod`. Nothing else is required to build and test.

```bash
git clone https://github.com/evansims/coverlint.git && cd coverlint
go test -race -cover ./...
go vet ./...
```

CI also runs [golangci-lint](https://golangci-lint.run) and, for workflow changes, [actionlint](https://github.com/rhysd/actionlint).

The five coverage parsers, the diff parser, and the record decoder each have a fuzz target, and the Fuzz workflow runs all seven weekly. To run one yourself:

```bash
go test ./internal/coverage -run '^$' -fuzz '^FuzzParseLcov$' -fuzztime 60s
go test ./internal/patch -run '^$' -fuzz '^FuzzParseDiff$' -fuzztime 60s
```

When a target fails, Go writes the input to the package's `testdata/fuzz` directory, such as `internal/coverage/testdata/fuzz`. Commit it with the fix, and it runs with the ordinary tests from then on.

### Layout

- `cmd/coverlint` is the entry point both actions run. The publish action runs it as `coverlint publish`.
- `internal/coverage` holds the parsers (`parse_<format>.go`), threshold logic, the `min-patch` gate, and the summary, annotation, badge, baseline, SARIF, and record output.
- `internal/patch` parses unified diffs and computes the coverage of the lines they change.
- `internal/record` defines the run record and its strict decoder.
- `internal/lines` defines the line data file, the run's coverage line by line, and its strict decoder.
- `internal/strictjson` holds the strict JSON decoding the record and the line data share: a size cap, valid UTF-8, no unknown fields or trailing data, and errors that never echo the input.
- `internal/publish` reads the `workflow_run` event, updates the data branch, renders the pull request comment and job summary, and writes the coverage report to the data branch.
- `internal/report` maps the paths in a coverage file to the repository's paths, keeps the state each push to the default branch compares against, renders the report's pages, and decides which pages to rewrite.
- `internal/source` reads a commit's file list and file contents through git plumbing (`git ls-tree` and `git cat-file`), without a checkout.
- `internal/chart` renders the pull request's coverage trend chart and the report's longer trend charts as SVG, each with its text-only alternative.
- `internal/md` escapes running text for Markdown and writes text as a code span, either safe in a table cell or for use outside tables.
- `testdata/<format>` holds sample reports for the parser tests.
- `testdata/projects` holds small real projects. The Integration Tests workflow generates coverage from each with its own toolchain and checks the result.
- `action.yml` is the composite action. It installs the release binary, fetches the pull request diff when `min-patch` or `record` needs it, runs the binary, and uploads the record.
- `scripts/install.sh` downloads the release binary for the runner and verifies it against the SHA-256 digests pinned in the script. Both actions run it.
- `scripts/changelog.sh` checks the structure of `CHANGELOG.md` and moves its Unreleased entries under a new version. `release.sh` runs it, and CI runs its tests (`scripts/changelog_test.sh`).
- `scripts/release_test.sh` tests the checks `release.sh` makes before it asks to proceed, in throwaway clones. CI runs it.
- `publish/` holds the publish action: its `action.yml`, the shell functions it uses (`publish.sh`), and their tests (`publish_test.sh`), which CI runs.

A change to what a file page shows must raise `pageFormat` in `internal/report/build.go`, because the publish action leaves a page whose inputs did not change in its old format, and `TestFilePageFormat` fails when the file page golden files change without it.

### Trying a Change

Build the binary and run it the way the action does, with inputs as `INPUT_*` environment variables:

```bash
go build -o coverlint ./cmd/coverlint
INPUT_FORMAT=lcov INPUT_PATH=testdata/lcov/basic.info ./coverlint
```

To run the action itself against a local build, set `COVERLINT_TEST_BINARY` to the binary's path in a workflow that uses `./`. The Action Test workflow does this on every pull request.

## Pull Requests

- Add or update tests with the change. A parser fix should come with the report that exposed it, trimmed to the smallest input that fails.
- Update `README.md` when inputs, outputs, or behavior change.
- Add an entry under `[Unreleased]` in `CHANGELOG.md` when a user of the action would notice the change.
- Write commit subjects as [Conventional Commits](https://www.conventionalcommits.org), for example `fix: handle empty LCOV records`. Pull requests are rebase-merged. The GitHub release notes are built from the commit subjects, and `CHANGELOG.md` is written by hand.
- All checks must pass before merge.

## Releases

Maintainers cut releases with `release.sh`. It runs only on `main`, level with `origin/main`. It moves the entries under `[Unreleased]` in `CHANGELOG.md` under the new version in the release commit, and it refuses to release when there are none. Release binaries are reproducible, and their SHA-256 digests are pinned in `scripts/install.sh` at the release commit. You can rebuild them and print the digests with `./release.sh --digests`.

## License

By contributing you agree that your contributions are dual-licensed under [Apache 2.0](LICENSE-APACHE) and [MIT](LICENSE-MIT), as the project is.

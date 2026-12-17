# Code Scanning

This page shows how to send uncovered lines to GitHub Code Scanning.

With `sarif: true`, the `sarif` output holds a [SARIF](https://docs.github.com/en/code-security/reference/code-scanning/sarif-files/sarif-support) result for each uncovered line, or uncovered block of a Go cover profile. Upload it from a second job, so the test job needs no `security-events: write`:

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

The output holds up to 500 results in path order, dropping files that sort later. Set a number, such as `sarif: 200`, for another cap. The workflow above passes the SARIF as a job output, and GitHub limits a job's outputs to 1 MB.

Results name files by their path from the repository root, found with `git ls-files` when the repository is checked out at the workspace root. Otherwise they keep the report's paths, with a warning. Results for files that match no single tracked file, including files in Git submodules and untracked generated files, are left out with a notice.

# Security

This page covers what Coverlint reads and sends, and how to pin and verify releases.

## Tokens and data

Your coverage file stays on the runner. With `record: true`, its totals and per-line results go to a workflow artifact of your repository. No step of the coverage action gets a token or secret by default. With `min-patch` or `record: true`, it uses the job's `GITHUB_TOKEN` for one [read](thresholds.md#permissions) of a pull request's diff, so the check works on pull requests from forks and Dependabot. With `min-delta` and no `baseline`, it uses the same token to read the stored [baseline](baselines.md). The publish action uses its `token` input, with the [write permissions](reference.md#publish-inputs) it needs.

## Allowed actions

If your organization allows only selected actions, allow `actions/upload-artifact` for every job that uses Coverlint, with or without `record`: the runner fetches every action a composite action names. Allow `actions/download-artifact` for the [publish](insights.md) job.

## Coverage Insights

- The test job, which runs pull request code, has only read permissions. Write permissions belong to the `workflow_run` workflow, which GitHub always runs from your default branch.
- The record names no repository, pull request, commit, or branch. The publish action takes those from the `workflow_run` event and the GitHub API.
- A pull request can at most make its own comment show false numbers: its run [writes nothing else](insights.md#what-gets-published).
- The report reads the pushed commit's files as data through git plumbing, never checking out or running it.
- The record and line data are validated as untrusted input. Paths, pull request titles, and source are escaped or put in a code block before they reach a page.

## Pinning

[Pin actions by commit SHA](https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions#using-third-party-actions) and let [Dependabot](https://docs.github.com/en/code-security/dependabot/dependabot-version-updates/about-dependabot-version-updates) update them. `@v1`, used in these docs, moves to each v1 release.

```yaml
- uses: evansims/coverlint@a23819e6fa6cee2a158a24779037060c70f2cbc0 # v1.8.0
- uses: evansims/coverlint/publish@a23819e6fa6cee2a158a24779037060c70f2cbc0 # v1.8.0
```

A SHA pin also pins the binary: each release commit carries every platform binary's SHA-256, and the action refuses a download that does not match. Version tags belong to [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) and cannot move.

## Verifying releases

Binaries carry [SLSA Build Level 3](https://slsa.dev/spec/v1.0/levels) provenance, and `checksums.txt` is signed with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/). To check a release with [`slsa-verifier`](https://github.com/slsa-framework/slsa-verifier):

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

`sha256sum` checks the `.tar.gz` archive that `checksums.txt` lists, and `slsa-verifier` the bare binary the action installs. Builds are reproducible: from a release tag, `./release.sh --digests` prints the SHA-256 digests that `scripts/install.sh` pins.

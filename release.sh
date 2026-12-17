#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "Usage: $0 <version>"
  echo "       $0 --rollback <version>"
  echo "       $0 --digests"
  echo ""
  echo "  version      Semver version to release (e.g., 1.0.0 or v1.0.0)"
  echo "  --rollback   Clean up a failed release (delete tag and GitHub release)"
  echo "  --digests    Build the release binaries and print their SHA-256 digests"
  echo ""
  echo "Release steps:"
  echo "  1. Validate the version and check prerequisites"
  echo "  2. Build the release binaries, stamp COVERLINT_VERSION and their SHA-256"
  echo "     digests in scripts/install.sh, move CHANGELOG.md's Unreleased entries"
  echo "     under the new version, and commit"
  echo "  3. Create and push a git tag"
  echo "  4. Wait for the SLSA release workflow to build a draft GitHub release"
  echo "     (it fails if its binaries differ from the pinned digests)"
  echo "  5. Update the major version tag (e.g., v1) for Actions marketplace"
  echo "  6. Append SHA pinning guidance and publish the release"
  echo "  7. Update the pinned commit SHAs in README.md and docs/"
  echo "  8. Reset COVERLINT_VERSION and the digests to dev placeholders"
  exit 1
}

sha256() {
  if command -v sha256sum &>/dev/null; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

build_digests() {
  local work="$1" toolchain target goos goarch
  mkdir -p "${work}/src" "${work}/bin"
  git archive HEAD | tar -x -C "${work}/src"
  toolchain=$(awk '$1 == "toolchain" { t = $2 } $1 == "go" { g = "go" $2 } END { print (t ? t : g) }' go.mod)
  (
    cd "${work}/src"
    export GOTOOLCHAIN="$toolchain" GOFLAGS="" CGO_ENABLED=0
    go mod vendor >&2
    for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
      goos="${target%/*}"
      goarch="${target#*/}"
      GOOS="$goos" GOARCH="$goarch" go build -mod=vendor -trimpath -buildvcs=false "-ldflags=-s -w" \
        -o "${work}/bin/coverlint_${goos}_${goarch}" ./cmd/coverlint >&2
      echo "COVERLINT_SHA256_$(echo "${goos}_${goarch}" | tr '[:lower:]' '[:upper:]') $(sha256 "${work}/bin/coverlint_${goos}_${goarch}")"
    done
  )
}

if [[ $# -lt 1 ]]; then
  usage
fi

if [[ "$1" == "--digests" ]]; then
  digest_dir=$(mktemp -d)
  trap 'rm -rf "$digest_dir"' EXIT
  build_digests "$digest_dir"
  exit 0
fi

# --- Rollback mode ---
if [[ "$1" == "--rollback" ]]; then
  if [[ $# -ne 2 ]]; then
    echo "Usage: $0 --rollback <version>" >&2
    exit 1
  fi

  version="${2#v}"
  tag="v${version}"
  repo=$(gh repo view --json nameWithOwner -q .nameWithOwner 2>/dev/null || echo "unknown")

  echo "Rollback plan for ${tag}:"

  # Check what exists
  local_tag=$(git rev-parse "$tag" 2>/dev/null || true)
  remote_tag=$(git ls-remote --tags origin "refs/tags/${tag}" 2>/dev/null | awk '{print $1}' || true)
  has_release=$(gh release view "$tag" --json tagName -q .tagName 2>/dev/null || true)

  [[ -n "$local_tag" ]]  && echo "  Local tag:      ${local_tag:0:7}" || echo "  Local tag:      (none)"
  [[ -n "$remote_tag" ]] && echo "  Remote tag:     ${remote_tag:0:7}" || echo "  Remote tag:     (none)"
  [[ -n "$has_release" ]] && echo "  GitHub release: yes" || echo "  GitHub release: (none)"

  if [[ -z "$local_tag" && -z "$remote_tag" && -z "$has_release" ]]; then
    echo ""
    echo "Nothing to roll back."
    exit 0
  fi

  echo ""
  read -rp "Delete all of the above? [y/N] " confirm
  if [[ "$confirm" != [yY] ]]; then
    echo "Aborted."
    exit 0
  fi

  if [[ -n "$has_release" ]]; then
    echo "Deleting GitHub release ${tag}..."
    gh release delete "$tag" --yes --cleanup-tag
  fi

  if [[ -n "$remote_tag" ]]; then
    echo "Deleting remote tag ${tag}..."
    git push origin ":refs/tags/${tag}" 2>/dev/null || true
  fi

  if [[ -n "$local_tag" ]]; then
    echo "Deleting local tag ${tag}..."
    git tag -d "$tag" 2>/dev/null || true
  fi

  echo ""
  echo "Rollback complete. You can now re-run: $0 ${version}"
  exit 0
fi

# --- Release mode ---
if [[ $# -ne 1 ]]; then
  usage
fi

# Normalize version: strip leading 'v' then re-add it
version="${1#v}"
tag="v${version}"
major="v$(echo "$version" | cut -d. -f1)"
branch=$(git branch --show-current)

# Validate semver format
if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Error: '${version}' is not a release version (expected: X.Y.Z; pre-releases are not supported)" >&2
  exit 1
fi

# Check prerequisites
if ! command -v gh &>/dev/null; then
  echo "Error: gh CLI is required (https://cli.github.com)" >&2
  exit 1
fi

if ! command -v go &>/dev/null; then
  echo "Error: go is required to build and pin the release binaries" >&2
  exit 1
fi

if [[ "$branch" != "main" ]]; then
  if [[ -z "$branch" ]]; then
    echo "Error: releases are cut from main (HEAD is detached)" >&2
  else
    echo "Error: releases are cut from main (you are on '${branch}')" >&2
  fi
  exit 1
fi

if ! git diff --quiet HEAD 2>/dev/null; then
  echo "Error: working tree has uncommitted changes" >&2
  exit 1
fi

if ! git fetch --quiet origin main; then
  echo "Error: could not fetch main from origin" >&2
  exit 1
fi

if [[ "$(git rev-parse HEAD)" != "$(git rev-parse origin/main)" ]]; then
  echo "Error: main is not level with origin/main (local $(git rev-parse --short HEAD), origin $(git rev-parse --short origin/main)); pull or push first" >&2
  exit 1
fi

if git rev-parse "$tag" &>/dev/null; then
  echo "Error: tag '${tag}' already exists" >&2
  echo ""
  echo "If the previous release failed, clean up first:"
  echo "  $0 --rollback ${version}"
  exit 1
fi

if ! scripts/changelog.sh check "$version"; then
  exit 1
fi

# Confirm
echo "Release plan:"
echo "  Tag:           ${tag}"
echo "  Major tag:     ${major}"
echo "  Branch:        ${branch}"
echo "  Commit:        $(git rev-parse --short HEAD)"
echo ""
read -rp "Proceed? [y/N] " confirm
if [[ "$confirm" != [yY] ]]; then
  echo "Aborted."
  exit 0
fi

# Stamp COVERLINT_VERSION in scripts/install.sh so SHA-pinned usage can resolve the release tag
echo ""
echo "Stamping COVERLINT_VERSION=${tag} in scripts/install.sh..."
perl -pi -e "s{COVERLINT_VERSION=\"[^\"]*\"}{COVERLINT_VERSION=\"${tag}\"}g" scripts/install.sh

echo "Building release binaries to pin their digests..."
build_dir=$(mktemp -d)
trap 'rm -rf "$build_dir"' EXIT
while read -r key digest; do
  echo "  ${key}=${digest}"
  perl -pi -e "s{${key}=\"[^\"]*\"}{${key}=\"${digest}\"}g" scripts/install.sh
done < <(build_digests "$build_dir")
pinned=$(grep -cE 'COVERLINT_SHA256_[A-Z0-9_]+="[0-9a-f]{64}"' scripts/install.sh || true)
if [[ "$pinned" -ne 6 ]]; then
  echo "Error: expected 6 pinned digests in scripts/install.sh, found ${pinned}" >&2
  git checkout -- scripts/install.sh
  exit 1
fi

# Move CHANGELOG.md's Unreleased entries under the new version in the release commit
if ! scripts/changelog.sh roll "$version" "$(date +%F)"; then
  git checkout -- scripts/install.sh
  exit 1
fi

git add scripts/install.sh CHANGELOG.md
if ! git diff --cached --quiet; then
  git commit -m "release: ${tag}"
  git push origin "${branch}"
fi

# Create and push the version tag
echo "Creating tag ${tag}..."
push_time=$(date -u +%Y-%m-%dT%H:%M:%SZ)
git tag "$tag"
git push origin "$tag"

# Wait for the release workflow to complete.
# Filter to runs created after push_time to avoid matching stale failed runs
# from previous attempts with the same tag.
echo "Waiting for release workflow..."
run_id=""
for i in $(seq 1 30); do
  run_id=$(gh run list --workflow=release.yml --limit=5 --json databaseId,headBranch,createdAt \
    --jq "[.[] | select(.headBranch == \"${tag}\" and .createdAt >= \"${push_time}\")] | first | .databaseId // empty" 2>/dev/null || true)
  if [[ -n "$run_id" ]]; then
    break
  fi
  sleep 2
done

if [[ -z "$run_id" ]]; then
  echo "Error: could not find release workflow run for ${tag}" >&2
  echo "Check https://github.com/$(gh repo view --json nameWithOwner -q .nameWithOwner)/actions/workflows/release.yml" >&2
  echo ""
  echo "To clean up and retry: $0 --rollback ${version}"
  exit 1
fi

echo "Workflow run: ${run_id}"
if ! gh run watch "$run_id" --exit-status; then
  echo "Error: release workflow failed" >&2
  echo "Check: gh run view ${run_id} --log-failed" >&2
  echo ""
  echo "To clean up and retry: $0 --rollback ${version}"
  exit 1
fi

echo ""
echo "Release workflow completed (draft release with all assets)."

# Update major version tag
echo "Updating ${major} tag..."
git tag -fa "$major" -m "release: update ${major} to ${tag}"
git push origin "$major" --force

commit_sha=$(git rev-parse "$tag")
repo=$(gh repo view --json nameWithOwner -q .nameWithOwner)

# Generate changelog from conventional commits since the previous tag
echo "Generating changelog..."
prev_tag=$(git tag --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+' | grep -v "^${tag}$" | head -1 || true)
if [[ -n "$prev_tag" ]]; then
  log_range="${prev_tag}..${tag}"
  compare_url="https://github.com/${repo}/compare/${prev_tag}...${tag}"
else
  log_range="$tag"
  compare_url=""
fi

# Collect commits grouped by conventional commit type.
# Uses temp files per category for bash 3.2 compatibility (no associative arrays).
changelog_dir=$(mktemp -d)
trap 'rm -rf "$build_dir" "$changelog_dir"' EXIT

while IFS= read -r line; do
  [[ -z "$line" ]] && continue
  sha="${line%% *}"
  msg="${line#* }"
  short_sha="${sha:0:7}"

  # Skip release machinery commits
  case "$msg" in
    release:*|"chore(release):"*) continue ;;
  esac

  # Parse conventional commit prefix
  type="other"
  desc="$msg"
  case "$msg" in
    feat\(*\):*|feat:*)       type="feat" ;;
    fix\(*\):*|fix:*)         type="fix" ;;
    security\(*\):*|security:*) type="security" ;;
    perf\(*\):*|perf:*)       type="perf" ;;
    refactor\(*\):*|refactor:*) type="refactor" ;;
    docs\(*\):*|docs:*)       type="docs" ;;
    test\(*\):*|test:*)       type="test" ;;
    ci\(*\):*|ci:*)           type="ci" ;;
    build\(*\):*|build:*)     type="build" ;;
    chore\(*\):*|chore:*)     type="chore" ;;
  esac

  # Strip the type prefix to get the description
  if [[ "$type" != "other" ]]; then
    desc="${msg#*: }"
  fi

  echo "- ${desc} (${short_sha})" >> "${changelog_dir}/${type}"
done < <(git log --format="%H %s" "$log_range" --)

# Build the changelog body in display order
changelog=""
for pair in \
  "feat:Features" \
  "fix:Bug Fixes" \
  "security:Security" \
  "perf:Performance" \
  "refactor:Refactoring" \
  "docs:Documentation" \
  "test:Tests" \
  "ci:CI/CD" \
  "build:Build" \
  "chore:Maintenance" \
  "other:Other"; do
  key="${pair%%:*}"
  heading="${pair#*:}"
  if [[ -f "${changelog_dir}/${key}" ]]; then
    changelog="${changelog}### ${heading}

$(cat "${changelog_dir}/${key}")

"
  fi
done

# Build the full release body
compare_line=""
if [[ -n "$compare_url" ]]; then
  compare_line="**Full Changelog**: ${compare_url}

"
fi

release_body="## What's Changed

${changelog}${compare_line}"

pin_section="## SHA Pinning

For security hardening, pin to the exact commit SHA for this release:

\`\`\`yaml
- uses: evansims/coverlint@${commit_sha} # ${tag}
\`\`\`

See [GitHub's guide on security hardening](https://docs.github.com/en/actions/security-for-github-actions/security-guides/security-hardening-for-github-actions#using-third-party-actions) for details."

release_body+="${pin_section}"

echo "Updating release notes..."
gh release edit "$tag" --notes "${release_body}"

# Publish the release (transitions from draft to published; immutable after this)
echo "Publishing release ${tag}..."
gh release edit "$tag" --draft=false
echo "Release ${tag} published."

# Resolve a git tag to its commit SHA, dereferencing annotated tags
resolve_tag_sha() {
  local repo="$1" tag="$2"
  local ref_json sha obj_type

  ref_json=$(gh api "repos/${repo}/git/ref/tags/${tag}" 2>/dev/null) || return 1
  sha=$(echo "$ref_json" | jq -r '.object.sha')
  obj_type=$(echo "$ref_json" | jq -r '.object.type')

  if [[ "$obj_type" == "tag" ]]; then
    sha=$(gh api "repos/${repo}/git/tags/${sha}" --jq '.object.sha' 2>/dev/null) || return 1
  fi

  echo "$sha"
}

# Update the pinned examples in README.md and docs/ with the release SHA
pinned_docs=(README.md)
for doc in docs/*.md; do
  if [[ -f "$doc" ]]; then
    pinned_docs+=("$doc")
  fi
done
echo "Updating pinned SHAs in README.md and docs/..."
perl -pi -e "s{uses: evansims/coverlint(/publish)?\@[0-9a-f]{40}(\s+#\s*\S+)?}{uses: evansims/coverlint\$1\@${commit_sha} # ${tag}}g" "${pinned_docs[@]}"

# Update third-party action SHAs to their latest release commits
echo "Resolving third-party action SHAs..."
perl -ne 'print "$1 $2\n" if m{uses:\s+(?!evansims/coverlint)(\S+?)\@\S+\s+#\s*(\S+)}' "${pinned_docs[@]}" | sort -u | while IFS=' ' read -r action version_tag; do
  [[ -z "$action" ]] && continue

  # Extract the repo (first two path components, e.g. github/codeql-action from github/codeql-action/upload-sarif)
  action_repo=$(echo "$action" | cut -d/ -f1,2)

  action_sha=$(resolve_tag_sha "$action_repo" "$version_tag") || {
    echo "  Warning: could not resolve ${action_repo}@${version_tag}, skipping" >&2
    continue
  }

  echo "  ${action}@${version_tag} → ${action_sha:0:7}"
  perl -pi -e "s{uses: \Q${action}\E\@\S+(\s+#\s*\S+)?}{uses: ${action}\@${action_sha} # ${version_tag}}g" "${pinned_docs[@]}"
done

# Reset COVERLINT_VERSION to dev placeholder for the working branch
perl -pi -e "s{COVERLINT_VERSION=\"[^\"]*\"}{COVERLINT_VERSION=\"v0.0.0-dev\"}g" scripts/install.sh
perl -pi -e 's{(COVERLINT_SHA256_[A-Z0-9_]+)="[^"]*"}{$1=""}g' scripts/install.sh

git add "${pinned_docs[@]}" scripts/install.sh
if ! git diff --cached --quiet; then
  git commit -m "chore(release): post-release ${tag} SHA pins and version reset"
  git push origin "${branch}"
fi

echo ""
echo "Done! ${tag} is live."
echo "  Release:     https://github.com/${repo}/releases/tag/${tag}"
echo "  Marketplace: https://github.com/marketplace/actions/coverlint"
echo ""
echo "Pin to this exact release in workflows:"
echo "  uses: evansims/coverlint@${commit_sha} # ${tag}"

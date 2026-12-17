#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/coverlint-release-test.XXXXXX")
trap 'rm -rf "$work"' EXIT

export GIT_CONFIG_GLOBAL="$work/gitconfig" GIT_CONFIG_NOSYSTEM=1
: > "$GIT_CONFIG_GLOBAL"
git config --global user.name "Release Test"
git config --global user.email release-test@example.com
git config --global init.defaultBranch main
git config --global advice.detachedHead false

mkdir "$work/bin"
for stub in gh go; do
  printf '#!/bin/sh\nexit 0\n' > "$work/bin/$stub"
  chmod +x "$work/bin/$stub"
done
export PATH="$work/bin:$PATH"

with_entries="$work/changelog-with-entries"
without_entries="$work/changelog-without-entries"
cp "$root/CHANGELOG.md" "$with_entries"
if ! "$BASH" "$here/changelog.sh" check 99.0.0 "$with_entries" > /dev/null 2>&1; then
  awk '{ print } $0 == "## [Unreleased]" { print ""; print "- A change." }' "$root/CHANGELOG.md" > "$with_entries"
fi
awk '
  skip && /^## \[/ { skip = 0 }
  skip { next }
  { print }
  $0 == "## [Unreleased]" { print ""; skip = 1 }
' "$root/CHANGELOG.md" > "$without_entries"

passed=0
failed=0

assert() {
  local description=$1
  shift
  if "$@"; then
    passed=$((passed + 1))
    echo "ok - ${description}"
  else
    failed=$((failed + 1))
    echo "not ok - ${description}"
  fi
}

contains() {
  [[ $1 == *"$2"* ]]
}

lacks() {
  [[ $1 != *"$2"* ]]
}

sandbox() {
  local dir
  dir=$(mktemp -d "$work/case.XXXXXX") || return 1
  git init -q --bare "$dir/origin.git" || return 1
  git clone -q "$dir/origin.git" "$dir/clone" 2> /dev/null || return 1
  mkdir "$dir/clone/scripts"
  cp "$root/release.sh" "$root/go.mod" "$dir/clone/" || return 1
  cp "$here/changelog.sh" "$here/install.sh" "$dir/clone/scripts/" || return 1
  cp "$1" "$dir/clone/CHANGELOG.md" || return 1
  git -C "$dir/clone" add -A || return 1
  git -C "$dir/clone" commit -q -m "Initial commit" || return 1
  git -C "$dir/clone" push -q origin main || return 1
  printf '%s\n' "$dir/clone"
}

commit_file() {
  echo "$2" > "$1/$2"
  git -C "$1" add "$2" && git -C "$1" commit -q -m "Add $2"
}

run() {
  local dir=$1
  shift
  rc=0
  (cd "$dir" && "$BASH" ./release.sh "$@") <<< n > "$work/stdout" 2> "$work/stderr" || rc=$?
  out=$(cat "$work/stdout")
  err=$(cat "$work/stderr")
}

short() {
  git -C "$1" rev-parse --short "$2"
}

not_level() {
  printf 'Error: main is not level with origin/main (local %s, origin %s); pull or push first' "$(short "$1" HEAD)" "$(short "$1" origin/main)"
}

clone=$(sandbox "$with_entries")
before=$(git -C "$clone" rev-parse HEAD)
run "$clone" 99.0.0
assert "a release on main level with origin exits 0 when declined" [ "$rc" = 0 ]
assert "a release on main level with origin shows the release plan" contains "$out" "Release plan:"
assert "a declined release prints Aborted." contains "$out" "Aborted."
assert "a declined release makes no commit" [ "$(git -C "$clone" rev-parse HEAD)" = "$before" ]
assert "a declined release creates no tag" [ -z "$(git -C "$clone" tag -l)" ]
assert "a declined release leaves a clean tree" [ -z "$(git -C "$clone" status --porcelain)" ]

clone=$(sandbox "$with_entries")
git -C "$clone" checkout -q -b feature/guard
run "$clone" 99.0.0
assert "a release from a feature branch exits 1" [ "$rc" = 1 ]
assert "a release from a feature branch names the branch" contains "$err" "Error: releases are cut from main (you are on 'feature/guard')"
assert "a release from a feature branch shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$with_entries")
git -C "$clone" checkout -q --detach
run "$clone" 99.0.0
assert "a release from a detached HEAD exits 1" [ "$rc" = 1 ]
assert "a release from a detached HEAD says HEAD is detached" contains "$err" "Error: releases are cut from main (HEAD is detached)"
assert "a release from a detached HEAD shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$with_entries")
commit_file "$clone" ahead.txt
run "$clone" 99.0.0
assert "a release from main ahead of origin exits 1" [ "$rc" = 1 ]
assert "a release from main ahead of origin says main is not level" contains "$err" "$(not_level "$clone")"
assert "a release from main ahead of origin shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$with_entries")
commit_file "$clone" behind.txt
git -C "$clone" push -q origin main
git -C "$clone" reset -q --hard HEAD~1
run "$clone" 99.0.0
assert "a release from main behind origin exits 1" [ "$rc" = 1 ]
assert "a release from main behind origin says main is not level" contains "$err" "$(not_level "$clone")"
assert "a release from main behind origin shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$with_entries")
git -C "$clone" remote set-url origin "$work/missing.git"
run "$clone" 99.0.0
assert "a release with origin unreachable exits 1" [ "$rc" = 1 ]
assert "a release with origin unreachable prints an error" contains "$err" "Error: "
assert "a release with origin unreachable shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$without_entries")
run "$clone" 99.0.0
assert "a release with nothing unreleased exits 1" [ "$rc" = 1 ]
assert "a release with nothing unreleased names the empty Unreleased section" contains "$err" "Error: CHANGELOG.md has nothing under [Unreleased]; add the changes in 99.0.0 before releasing"
assert "a release with nothing unreleased shows no release plan" lacks "$out" "Release plan:"

clone=$(sandbox "$with_entries")
git -C "$clone" checkout -q -b feature/guard
run "$clone" --rollback 9.9.9
assert "a rollback from a feature branch exits 0" [ "$rc" = 0 ]
assert "a rollback from a feature branch shows the rollback plan" contains "$out" "Rollback plan for v9.9.9:"
assert "a rollback is not refused on a feature branch" lacks "$out$err" "releases are cut from main"
run "$clone" --digests
assert "--digests is not refused on a feature branch" lacks "$out$err" "releases are cut from main"

mkdir "$work/release-bin"
cat > "$work/release-bin/gh" << 'EOF'
#!/bin/sh
case "$1 $2" in
  "run list") echo 42 ;;
  "repo view") echo evansims/coverlint ;;
  "api repos/actions/checkout/git/ref/tags/v6") echo '{"object":{"sha":"fedcba9876543210fedcba9876543210fedcba98","type":"commit"}}' ;;
esac
exit 0
EOF
cat > "$work/release-bin/go" << 'EOF'
#!/bin/sh
out=
while [ $# -gt 0 ]; do
  [ "$1" = -o ] && out=$2
  shift
done
[ -n "$out" ] && echo "$GOOS/$GOARCH" > "$out"
exit 0
EOF
chmod +x "$work/release-bin/gh" "$work/release-bin/go"

old_sha=0123456789abcdef0123456789abcdef01234567
checkout_sha=fedcba9876543210fedcba9876543210fedcba98
clone=$(sandbox "$with_entries")
mkdir "$clone/docs"
printf -- '- uses: evansims/coverlint@%s # v1.0.0\n- uses: actions/checkout@%s # v6\n' "$old_sha" "$old_sha" > "$clone/README.md"
printf -- '- uses: evansims/coverlint@%s # v1.0.0\n- uses: evansims/coverlint/publish@%s # v1.0.0\n' "$old_sha" "$old_sha" > "$clone/docs/security.md"
printf -- '- uses: actions/checkout@%s # v6\n' "$old_sha" > "$clone/docs/code-scanning.md"
git -C "$clone" add -A
git -C "$clone" commit -q -m "Add pinned examples"
git -C "$clone" push -q origin main
rc=0
(cd "$clone" && PATH="$work/release-bin:$PATH" "$BASH" ./release.sh 99.0.0) <<< y > "$work/stdout" 2> "$work/stderr" || rc=$?
out=$(cat "$work/stdout")
released=$(git -C "$clone" rev-parse v99.0.0 2> /dev/null || true)
published() {
  git --git-dir="$clone/../origin.git" show "main:$1" 2> /dev/null
}
assert "a completed release exits 0" [ "$rc" = 0 ]
assert "a completed release pins the README to the release commit" contains "$(published README.md)" "uses: evansims/coverlint@${released} # v99.0.0"
assert "a completed release pins the action in a docs page to the release commit" contains "$(published docs/security.md)" "uses: evansims/coverlint@${released} # v99.0.0"
assert "a completed release pins the publish action in a docs page to the release commit" contains "$(published docs/security.md)" "uses: evansims/coverlint/publish@${released} # v99.0.0"
assert "a completed release pins a third-party action in the README to its tag's commit" contains "$(published README.md)" "uses: actions/checkout@${checkout_sha} # v6"
assert "a completed release pins a third-party action in a docs page to its tag's commit" contains "$(published docs/code-scanning.md)" "uses: actions/checkout@${checkout_sha} # v6"
assert "a completed release leaves a clean tree" [ -z "$(git -C "$clone" status --porcelain)" ]

echo "${passed} passed, ${failed} failed"
[[ $failed -eq 0 ]]

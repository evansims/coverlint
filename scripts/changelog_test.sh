#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/coverlint-changelog-test.XXXXXX")
trap 'rm -rf "$work"' EXIT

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

same() {
  cmp -s "$1" "$2"
}

run() {
  rc=0
  "$BASH" "$here/changelog.sh" "$@" > "$work/stdout" 2> "$work/stderr" || rc=$?
  out=$(cat "$work/stdout")
  err=$(cat "$work/stderr")
}

fixture() {
  local dir
  dir=$(mktemp -d "$work/case.XXXXXX")
  cat > "$dir/CHANGELOG.md"
  cp "$dir/CHANGELOG.md" "$dir/before"
  printf '%s\n' "$dir"
}

only_changelog() {
  ! compgen -G "$1/CHANGELOG.md.*" > /dev/null
}

heading_after_unreleased() {
  awk '
    found && $0 != "" { print; exit }
    $0 == "## [Unreleased]" { found = 1 }
  ' "$1"
}

two_versions() {
  fixture <<'EOF'
# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Added

- The new input does a new thing.

### Fixed

- The broken thing works.

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

## [1.0.0] - 2026-01-01

### Added

- The first release.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0
EOF
}

released_and_empty() {
  fixture <<'EOF'
# Changelog

## [Unreleased]

## [1.2.0] - 2026-12-14

### Added

- The new input does a new thing.

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/evansims/coverlint/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
}

released_with_more() {
  fixture <<'EOF'
# Changelog

## [Unreleased]

### Fixed

- A later fix.

## [1.2.0] - 2026-12-14

### Added

- The new input does a new thing.

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/evansims/coverlint/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
}

empty_unreleased() {
  fixture <<'EOF'
# Changelog

## [Unreleased]

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
}

empty_subsection() {
  fixture <<'EOF'
# Changelog

## [Unreleased]

### Added

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
}

dir=$(two_versions)
run lint "$dir/CHANGELOG.md"
assert "a well-formed changelog passes lint" [ "$rc" = 0 ]
assert "a passing lint prints nothing" [ -z "$out$err" ]

cat > "$work/rolled" <<'EOF'
# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [1.2.0] - 2026-12-14

### Added

- The new input does a new thing.

### Fixed

- The broken thing works.

## [1.1.0] - 2026-02-01

### Fixed

- An old fix.

## [1.0.0] - 2026-01-01

### Added

- The first release.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/evansims/coverlint/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0
EOF
run roll 1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "a roll succeeds" [ "$rc" = 0 ]
assert "a roll moves the unreleased entries under the new version and links it" same "$dir/CHANGELOG.md" "$work/rolled"
assert "a roll leaves no temporary file behind" only_changelog "$dir"
run lint "$dir/CHANGELOG.md"
assert "a rolled changelog passes lint" [ "$rc" = 0 ]

run roll 1.2.0 2026-12-15 "$dir/CHANGELOG.md"
assert "a second roll of the same version succeeds" [ "$rc" = 0 ]
assert "a second roll of the same version changes nothing" same "$dir/CHANGELOG.md" "$work/rolled"

dir=$(two_versions)
run roll v1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "a roll strips a leading v from the version" same "$dir/CHANGELOG.md" "$work/rolled"

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

This release has no user-visible changes.

## [1.0.0] - 2026-01-01

- The first release.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0
EOF
)
cat > "$work/sentence" <<'EOF'
# Changelog

## [Unreleased]

## [1.0.1] - 2026-12-14

This release has no user-visible changes.

## [1.0.0] - 2026-01-01

- The first release.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.0.1...HEAD
[1.0.1]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0
EOF
run roll 1.0.1 2026-12-14 "$dir/CHANGELOG.md"
assert "a roll of an Unreleased section holding only a sentence succeeds" [ "$rc" = 0 ]
assert "a roll moves a lone sentence under the new version" same "$dir/CHANGELOG.md" "$work/sentence"

dir=$(two_versions)
printf '%s' "$(cat "$dir/CHANGELOG.md")" > "$dir/CHANGELOG.md"
printf '%s' "$(cat "$work/rolled")" > "$work/rolled-no-newline"
run roll 1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "a roll keeps a missing final newline missing" same "$dir/CHANGELOG.md" "$work/rolled-no-newline"

dir=$(two_versions)
run check 1.2.0 "$dir/CHANGELOG.md"
assert "check passes a new version with unreleased entries" [ "$rc" = 0 ]

dir=$(empty_unreleased)
run check 1.2.0 "$dir/CHANGELOG.md"
assert "check refuses a new version with nothing unreleased" [ "$rc" = 1 ]
assert "check names the empty Unreleased section" [ "$err" = "Error: CHANGELOG.md has nothing under [Unreleased]; add the changes in 1.2.0 before releasing" ]

dir=$(released_and_empty)
run check 1.2.0 "$dir/CHANGELOG.md"
assert "check passes a retry of a version already rolled" [ "$rc" = 0 ]

dir=$(released_with_more)
run check 1.2.0 "$dir/CHANGELOG.md"
assert "check refuses a rolled version with more unreleased entries" [ "$rc" = 1 ]
assert "check says to move the entries by hand or release a new version" contains "$err" "move them under [1.2.0] by hand or release a new version"
assert "check prints an error line" contains "$err" "Error: "

dir=$(empty_subsection)
run check 1.2.0 "$dir/CHANGELOG.md"
assert "check refuses an Unreleased section with only an empty subsection" [ "$rc" = 1 ]
assert "check explains an Unreleased section with only an empty subsection" contains "$err" "has nothing under [Unreleased]"
run roll 1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "roll refuses an Unreleased section with only an empty subsection" [ "$rc" = 1 ]
assert "a refused roll leaves the file byte-identical" same "$dir/CHANGELOG.md" "$dir/before"

dir=$(released_with_more)
run roll 1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "roll refuses a rolled version with more unreleased entries" [ "$rc" = 1 ]
assert "a roll refused for leftover entries leaves the file byte-identical" same "$dir/CHANGELOG.md" "$dir/before"
assert "a refused roll leaves no temporary file behind" only_changelog "$dir"

dir=$(released_and_empty)
run roll 1.2.0 2026-12-20 "$dir/CHANGELOG.md"
assert "a roll of a version already rolled succeeds" [ "$rc" = 0 ]
assert "a roll of a version already rolled changes nothing" same "$dir/CHANGELOG.md" "$dir/before"

run lint "$work/missing/CHANGELOG.md"
assert "lint fails for a missing file" [ "$rc" = 1 ]
assert "lint names a missing file" contains "$err" "Error: "

dir=$(fixture <<'EOF'
# Changelog

## [1.1.0] - 2026-02-01

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails without an Unreleased heading" [ "$rc" = 1 ]
assert "lint names the missing Unreleased heading" contains "$err" "[Unreleased]"

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [Unreleased]

- Another change.

## [1.1.0] - 2026-02-01

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails with two Unreleased headings" [ "$rc" = 1 ]

dir=$(fixture <<'EOF'
# Changelog

## [1.1.0] - 2026-02-01

- An old fix.

## [Unreleased]

- A change.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails when Unreleased follows a version heading" [ "$rc" = 1 ]

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [1.1.0] - 2026-02-01

- An old fix.

[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails without an [unreleased] link" [ "$rc" = 1 ]
assert "lint names the missing [unreleased] link" contains "$err" "[unreleased]"
run roll 1.2.0 2026-12-14 "$dir/CHANGELOG.md"
assert "roll fails without an [unreleased] link" [ "$rc" = 1 ]
assert "a roll that fails lint leaves the file byte-identical" same "$dir/CHANGELOG.md" "$dir/before"

for link in \
  "[unreleased]: https://github.com/evansims/coverlint/compare/1.1.0...HEAD" \
  "[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...main" \
  "[unreleased]: https://github.com/someone/else/compare/v1.1.0...HEAD" \
  "[unreleased]: https://github.com/evansims/coverlint/compare/v1.1...HEAD"; do
  dir=$(fixture <<EOF
# Changelog

## [Unreleased]

- A change.

## [1.1.0] - 2026-02-01

- An old fix.

${link}
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
  run lint "$dir/CHANGELOG.md"
  assert "lint fails for a malformed link: ${link}" [ "$rc" = 1 ]
done

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [1.1.0] - 2026-02-01

- An old fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails with two [unreleased] links" [ "$rc" = 1 ]

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [1.1.0] - 2026-02-01

- A fix.

## [1.0.0] - 2026-01-01

- The first release.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails for a version heading with no link" [ "$rc" = 1 ]
assert "lint names the version heading with no link" contains "$err" "1.0.0"

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [1.1.0] - 2026-02-01

- A fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evansims/coverlint/releases/tag/v1.0.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails for a link with no heading" [ "$rc" = 1 ]
assert "lint names the link with no heading" contains "$err" "1.0.0"

dir=$(fixture <<'EOF'
# Changelog

## [Unreleased]

- A change.

## [1.1.0]

- A fix.

[unreleased]: https://github.com/evansims/coverlint/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/evansims/coverlint/releases/tag/v1.1.0
EOF
)
run lint "$dir/CHANGELOG.md"
assert "lint fails for a version heading without a date" [ "$rc" = 1 ]

dir=$(two_versions)
for args in "1.2 2026-12-14" "1.2.0.1 2026-12-14" "next 2026-12-14" "1.2.0 2026-1-14" "1.2.0 14-12-2026" "1.2.0 today"; do
  read -r version date <<< "$args"
  run roll "$version" "$date" "$dir/CHANGELOG.md"
  assert "roll exits 2 for version ${version} and date ${date}" [ "$rc" = 2 ]
done
assert "a roll with bad arguments leaves the file byte-identical" same "$dir/CHANGELOG.md" "$dir/before"
run check 1.2 "$dir/CHANGELOG.md"
assert "check exits 2 for a bad version" [ "$rc" = 2 ]
run roll 1.2.0
assert "roll exits 2 without a date" [ "$rc" = 2 ]
run bogus
assert "an unknown subcommand exits 2" [ "$rc" = 2 ]

run lint
assert "the repository's CHANGELOG.md passes lint" [ "$rc" = 0 ]
copy=$(mktemp -d "$work/real.XXXXXX")
cp "$here/../CHANGELOG.md" "$copy/CHANGELOG.md"
run check 99.0.0 "$copy/CHANGELOG.md"
if [[ $rc != 0 ]]; then
  awk '{ print } $0 == "## [Unreleased]" { print ""; print "- A change." }' "$here/../CHANGELOG.md" > "$copy/CHANGELOG.md"
fi
run roll 99.0.0 2026-12-14 "$copy/CHANGELOG.md"
assert "a roll of the repository's CHANGELOG.md succeeds" [ "$rc" = 0 ]
run lint "$copy/CHANGELOG.md"
assert "the rolled repository CHANGELOG.md passes lint" [ "$rc" = 0 ]
assert "the rolled repository CHANGELOG.md has 99.0.0 right after Unreleased" [ "$(heading_after_unreleased "$copy/CHANGELOG.md")" = "## [99.0.0] - 2026-12-14" ]

echo "${passed} passed, ${failed} failed"
[[ $failed -eq 0 ]]

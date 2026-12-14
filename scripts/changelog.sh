#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
repo_url=https://github.com/evansims/coverlint

usage() {
  [[ $# -eq 0 ]] || echo "Error: $*" >&2
  echo "Usage: $0 lint [FILE]" >&2
  echo "       $0 check VERSION [FILE]" >&2
  echo "       $0 roll VERSION DATE [FILE]" >&2
  exit 2
}

fail() {
  echo "Error: $*" >&2
  exit 1
}

release_version() {
  local version=${1#v}
  [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage "'$1' is not a release version (expected X.Y.Z)"
  printf '%s\n' "$version"
}

lint() {
  local file=$1 problems
  [[ -f $file ]] || fail "$file does not exist"
  problems=$(awk -v prefix="[unreleased]: ${repo_url}/compare/v" '
    BEGIN {
      v = "[0-9]+\\.[0-9]+\\.[0-9]+"
      heading = "^## \\[" v "\\] - [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$"
      ref = "^\\[" v "\\]: "
    }
    $0 == "## [Unreleased]" {
      unreleased++
      if (headings) print "## [Unreleased] on line " NR " comes after a version heading"
      next
    }
    $0 ~ heading {
      name = substr($0, 5, index($0, "]") - 5)
      if (!(name in heads)) order[++headings] = name
      heads[name]++
      next
    }
    /^## \[/ {
      print "line " NR " is not \"## [Unreleased]\" or \"## [X.Y.Z] - YYYY-MM-DD\": " $0
      next
    }
    /^\[unreleased\]:/ {
      links++
      rest = substr($0, length(prefix) + 1)
      if (substr($0, 1, length(prefix)) != prefix || rest !~ ("^" v "\\.\\.\\.HEAD$")) {
        print "line " NR " is not \"" prefix "X.Y.Z...HEAD\": " $0
      }
      next
    }
    $0 ~ ref {
      name = substr($0, 2, index($0, "]") - 2)
      if (!(name in refs)) seen[++refcount] = name
      refs[name]++
    }
    END {
      if (unreleased != 1) print "expected one \"## [Unreleased]\" heading, found " unreleased + 0
      if (links != 1) print "expected one [unreleased] link reference, found " links + 0
      for (i = 1; i <= headings; i++) {
        name = order[i]
        if (heads[name] > 1) print "## [" name "] appears " heads[name] " times"
        if (!(name in refs)) print "## [" name "] has no [" name "]: link reference"
      }
      for (i = 1; i <= refcount; i++) {
        name = seen[i]
        if (refs[name] > 1) print "[" name "]: appears " refs[name] " times"
        if (!(name in heads)) print "[" name "]: has no ## [" name "] heading"
      }
    }
  ' "$file")
  if [[ -n $problems ]]; then
    while IFS= read -r line; do
      echo "Error: ${file##*/}: $line" >&2
    done <<< "$problems"
    exit 1
  fi
}

released() {
  awk -v h="## [$1] - " 'index($0, h) == 1 { found = 1 } END { print found + 0 }' "$2"
}

unreleased_entries() {
  awk '
    inside && /^## \[/ { inside = 0 }
    $0 == "## [Unreleased]" { inside = 1; next }
    inside && $0 !~ /^[ \t]*$/ && $0 !~ /^#/ && $0 !~ /^\[[^ ]*\]: / { count++ }
    END { print count + 0 }
  ' "$1"
}

check() {
  local version=$1 file=$2 name=${2##*/}
  lint "$file"
  if [[ $(released "$version" "$file") == 0 ]]; then
    [[ $(unreleased_entries "$file") != 0 ]] || fail "$name has nothing under [Unreleased]; add the changes in $version before releasing"
  else
    [[ $(unreleased_entries "$file") == 0 ]] || fail "$name already has a [$version] section and more entries under [Unreleased]; move them under [$version] by hand or release a new version"
  fi
}

roll() {
  local version=$1 date=$2 file=$3 prefix="[unreleased]: ${repo_url}/compare/v" original previous final=1
  check "$version" "$file"
  [[ $(released "$version" "$file") == 0 ]] || return 0
  previous=$(awk -v p="$prefix" 'index($0, p) == 1 { s = substr($0, length(p) + 1); sub(/\.\.\.HEAD$/, "", s); print s }' "$file")
  IFS= read -r -d '' original < "$file" || true
  [[ $original == *$'\n' ]] || final=0
  tmp=$(mktemp "$file.XXXXXX")
  trap 'rm -f "$tmp"' EXIT
  cp -p "$file" "$tmp"
  awk -v version="$version" -v date="$date" -v previous="$previous" -v prefix="$prefix" -v url="$repo_url" -v final="$final" '
    function emit(s) {
      if (held) printf "%s\n", buffer
      buffer = s
      held = 1
    }
    skipping && $0 == "" { next }
    { skipping = 0 }
    $0 == "## [Unreleased]" {
      emit($0)
      emit("")
      emit("## [" version "] - " date)
      emit("")
      skipping = 1
      next
    }
    $0 == prefix previous "...HEAD" {
      emit(prefix version "...HEAD")
      emit("[" version "]: " url "/compare/v" previous "...v" version)
      next
    }
    { emit($0) }
    END { if (held) printf "%s%s", buffer, (final ? "\n" : "") }
  ' "$file" > "$tmp"
  mv "$tmp" "$file"
}

changelog="$root/CHANGELOG.md"

case "${1:-}" in
  lint)
    [[ $# -le 2 ]] || usage
    lint "${2:-$changelog}"
    ;;
  check)
    [[ $# -eq 2 || $# -eq 3 ]] || usage
    version=$(release_version "$2")
    check "$version" "${3:-$changelog}"
    ;;
  roll)
    [[ $# -eq 3 || $# -eq 4 ]] || usage
    version=$(release_version "$2")
    [[ $3 =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || usage "'$3' is not a date (expected YYYY-MM-DD)"
    roll "$version" "$3" "${4:-$changelog}"
    ;;
  *)
    usage
    ;;
esac

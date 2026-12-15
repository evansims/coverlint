#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/coverlint-publish-test.XXXXXX")
trap 'rm -rf "$work"' EXIT

export GIT_CONFIG_GLOBAL="$work/gitconfig" GIT_CONFIG_NOSYSTEM=1
: > "$GIT_CONFIG_GLOBAL"

(cd "$here/.." && go build -o "$work/coverlint" ./cmd/coverlint)
export COVERLINT_BINARY="$work/coverlint"
export COVERLINT_TEST_RETRY_PAUSE=0
export COVERLINT_DATA_BRANCH=coverlint
export GITHUB_REPOSITORY=evansims/coverlint
unset COVERLINT_TEST_FIXTURE COVERLINT_TOKEN COVERLINT_OPEN_PRS_FILE COVERLINT_TOKEN_IS_DEFAULT COVERLINT_REPORT COVERLINT_LINES COVERLINT_SOURCE_DIR COVERLINT_MERGED_PR_FILE COVERLINT_BRANCHES_FILE

source "$here/publish.sh"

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

run() {
  rc=0
  "$@" > "$work/stdout" 2> "$work/stderr" || rc=$?
  out=$(cat "$work/stdout")
  err=$(cat "$work/stderr")
}

new_remote() {
  local remote
  remote=$(mktemp -d "$work/remote.XXXXXX")
  git init -q --bare "$remote" || return 1
  printf '%s\n' "$remote"
}

new_checkout() {
  local dir
  dir=$(mktemp -d "$work/data.XXXXXX")
  COVERLINT_REMOTE=$1 data_checkout "$dir" > /dev/null || return 1
  printf '%s\n' "$dir"
}

remote_head() {
  git --git-dir="$1" rev-parse --verify -q refs/heads/coverlint || true
}

remote_has() {
  git --git-dir="$1" cat-file -e "refs/heads/coverlint:$2" 2> /dev/null
}

remote_lacks() {
  ! remote_has "$1" "$2"
}

remote_show() {
  git --git-dir="$1" show "refs/heads/coverlint:$2" 2> /dev/null || true
}

remote_fences() {
  git --git-dir="$1" grep -l '^```' refs/heads/coverlint -- '*.md' 2> /dev/null || true
}

readme_is_report() {
  [[ $(remote_show "$1" README.md) == "# Coverage for"* ]]
}

merged_title_is() {
  jq -e --arg title "$3" --argjson number "$2" '.number == $number and .title == $title' "$1" > /dev/null
}

page_has_diff() {
  grep -q '^```diff' <<< "$(remote_show "$1" "$2")"
}

history_of() {
  git --git-dir="$1" show refs/heads/coverlint:branches/main/history.jsonl 2> /dev/null || true
}

history_count() {
  local history
  history=$(history_of "$1")
  if [[ -z $history ]]; then
    echo 0
  else
    printf '%s\n' "$history" | grep -c ''
  fi
}

use_fixture() {
  local fixture="$here/testdata/$1" output="$work/event-output"
  : > "$output"
  GITHUB_OUTPUT="$output" GITHUB_EVENT_PATH="$fixture/event.json" "$COVERLINT_BINARY" publish event > /dev/null
  COVERLINT_KIND=$(output_value kind "$output")
  COVERLINT_SHA=$(output_value head-sha "$output")
  COVERLINT_AT=$(output_value at "$output")
  COVERLINT_DEFAULT_BRANCH=$(output_value default-branch "$output")
  COVERLINT_CHARTS=$(output_value charts-default "$output")
  COVERLINT_BRANCH=$(output_value head-branch "$output")
  COVERLINT_PR=""
  if [[ -f "$fixture/pr" ]]; then
    read -r COVERLINT_PR COVERLINT_BRANCH < "$fixture/pr"
  fi
  COVERLINT_RECORD="$fixture/coverlint-record.json"
  COVERLINT_LINES=""
  if [[ -f "$fixture/coverlint-lines.json" ]]; then
    COVERLINT_LINES="$fixture/coverlint-lines.json"
  fi
  COVERLINT_OUT_DIR=$(mktemp -d "$work/out.XXXXXX")
  export COVERLINT_KIND COVERLINT_SHA COVERLINT_AT COVERLINT_DEFAULT_BRANCH COVERLINT_CHARTS COVERLINT_BRANCH COVERLINT_PR COVERLINT_RECORD COVERLINT_LINES COVERLINT_OUT_DIR
}

stage_source() {
  local remote=$1 files="$here/testdata/$2/source" index tree parent commit
  index="$(mktemp -d "$work/index.XXXXXX")/index" || return 1
  GIT_INDEX_FILE=$index git --git-dir="$remote" --work-tree="$files" add -A . || return 1
  tree=$(GIT_INDEX_FILE=$index git --git-dir="$remote" write-tree) || return 1
  parent=$(git --git-dir="$remote" rev-parse --verify -q refs/heads/main) || parent=""
  commit=$(git --git-dir="$remote" -c user.name="Fixture Author" -c user.email=fixture@example.com commit-tree "$tree" ${parent:+-p "$parent"} -m "Commit the $2 source") || return 1
  git --git-dir="$remote" update-ref refs/heads/main "$commit" || return 1
  git --git-dir="$remote" config uploadpack.allowAnySHA1InWant true || return 1
  printf '%s\n' "$commit"
}

fetch_source() {
  local dir
  dir=$(mktemp -d "$work/source.XXXXXX") || return 1
  COVERLINT_REMOTE=$1 source_fetch "$dir" "$2" > /dev/null || return 1
  printf '%s\n' "$dir"
}

publish_report() {
  COVERLINT_REPORT=true GITHUB_SERVER_URL=https://github.example data_publish "$1"
}

stage_competitor() {
  local remote=$1 clone
  clone=$(mktemp -d "$work/clone.XXXXXX") || return 1
  if [[ -n $(remote_head "$remote") ]]; then
    git clone -q --branch coverlint "$remote" "$clone" || return 1
  else
    git init -q "$clone" || return 1
  fi
  git -C "$clone" config user.name "Competing Run"
  git -C "$clone" config user.email competitor@example.com
  echo competing > "$clone/competitor.txt"
  git -C "$clone" add competitor.txt || return 1
  git -C "$clone" commit -q -m "Competing commit" || return 1
  git -C "$clone" push -q "$remote" HEAD:refs/heads/competitor || return 1
  cat > "$remote/hooks/update" <<HOOK
#!/bin/sh
if [ "\$1" = refs/heads/coverlint ] && [ ! -f "$remote/moved" ]; then
  touch "$remote/moved"
  unset GIT_QUARANTINE_PATH
  git update-ref refs/heads/coverlint refs/heads/competitor || exit 1
fi
exit 0
HOOK
  chmod +x "$remote/hooks/update"
}

has_header() {
  git -C "$1" config --local --get http.https://github.example/.extraheader > /dev/null
}

lacks_header() {
  ! has_header "$1"
}

refused_sha() {
  ! is_commit_sha "$1"
}

writes_no_lines() {
  local changed
  changed=$(git --git-dir="$1" diff --name-only "$2" "$3") || return 1
  ! grep -q 'lines\.json$' <<< "$changed"
}

only_pull_39() {
  local changed
  changed=$(git --git-dir="$1" diff --name-only "$2" "$3")
  [[ -n $changed ]] && ! grep -qv '^pulls/39/' <<< "$changed"
}

run annotate notice $'50% done\r\nnext'
assert "annotations escape percent signs and line breaks" [ "$err" = "::notice::50%25 done%0D%0Anext" ]

long_sha=$(printf '%064d' 0 | tr 0 f)
for sha in 0123456789abcdef0123456789abcdef01234567 "$long_sha"; do
  assert "a ${#sha} character lower-case hex SHA is a commit SHA" is_commit_sha "$sha"
done
for sha in "" HEAD 0123456789ABCDEF0123456789ABCDEF01234567 0123456789abcdef0123456789abcdef0123456 0123456789abcdef0123456789abcdef012345678 "${long_sha:1}" "${long_sha}0" 0123456789abcdef0123456789abcdef0123456g $'0123456789abcdef0123456789abcdef01234567\n' "-0123456789abcdef0123456789abcdef01234567"; do
  assert "$(printf '%q' "$sha") is not a commit SHA" refused_sha "$sha"
done

run select_record_artifact 1 < /dev/null
assert "no record artifact prints nothing and succeeds" [ "$rc" = 0 ]
assert "no record artifact prints no name" [ -z "$out" ]

run select_record_artifact 2 <<< $'coverlint-record-1-aaa\ncoverlint-record-2-bbb'
assert "a re-run selects the triggering attempt's record" [ "$rc:$out" = "0:coverlint-record-2-bbb" ]

run select_record_artifact 1 <<< $'coverlint-record-1-aaa\ncoverlint-record-1-bbb'
assert "two records for one attempt fail" [ "$rc" = 1 ]
assert "two records for one attempt explain the rule" contains "$err" "one record per run"

remote=$(new_remote)
dir=$(new_checkout "$remote")
use_fixture push
run data_publish "$dir"
assert "the first publish succeeds" [ "$rc" = 0 ]
assert "the first publish creates the branch with a README" remote_has "$remote" README.md
assert "the first publish records one history line" [ "$(history_count "$remote")" = 1 ]
assert "the first publish prints the data commit" [ "$out" = "$(remote_head "$remote")" ]

dir=$(new_checkout "$remote")
use_fixture push-later
run data_publish "$dir"
assert "a publish for another commit succeeds" [ "$rc" = 0 ]
assert "a publish for another commit adds a history line" [ "$(history_count "$remote")" = 2 ]

dir=$(new_checkout "$remote")
competitor="$work/competitor"
git clone -q --branch coverlint "$remote" "$competitor"
git -C "$competitor" config user.name "Competing Run"
git -C "$competitor" config user.email competitor@example.com
echo competing > "$competitor/competitor.txt"
git -C "$competitor" add competitor.txt
git -C "$competitor" commit -q -m "Competing commit"
git -C "$competitor" push -q origin HEAD:refs/heads/coverlint
third=$(printf '%040d' 0 | tr 0 c)
export COVERLINT_SHA=$third COVERLINT_AT=2026-12-13T21:00:00Z
run data_publish "$dir"
assert "a rejected push is retried onto the new tip" [ "$rc" = 0 ]
assert "the competing commit made the first push fail" contains "$err" "[rejected]"
assert "the retried publish keeps the competing commit's file" remote_has "$remote" competitor.txt
assert "the retried publish adds its history line" contains "$(history_of "$remote")" "\"sha\":\"$third\""
assert "the retried publish prints the new tip" [ "$out" = "$(remote_head "$remote")" ]

race=$(new_remote)
first=$(new_checkout "$race")
second=$(new_checkout "$race")
use_fixture push
run data_publish "$first"
first_rc=$rc
use_fixture push-later
run data_publish "$second"
assert "the first run to create the data branch succeeds" [ "$first_rc" = 0 ]
assert "the second run to create the data branch retries and succeeds" [ "$rc" = 0 ]
assert "the second run's first push was rejected" contains "$err" "[rejected]"
assert "both racing runs land in the history" [ "$(history_count "$race")" = 2 ]

before=$(remote_head "$remote")
dir=$(new_checkout "$remote")
use_fixture pull-request
run data_publish "$dir"
after=$(remote_head "$remote")
assert "a pull request publish succeeds" [ "$rc" = 0 ]
assert "a pull request publish writes its chart" remote_has "$remote" pulls/39/trend-light.svg
assert "a pull request publish changes only pulls/39/" only_pull_39 "$remote" "$before" "$after"

dir=$(new_checkout "$remote")
use_fixture pull-request
run data_publish "$dir"
assert "a repeated publish succeeds" [ "$rc" = 0 ]
assert "a repeated publish makes no new commit" [ "$(remote_head "$remote")" = "$after" ]
assert "a repeated publish prints the branch head" [ "$out" = "$after" ]

crlf_config="$work/crlf-gitconfig"
printf '[core]\n\tautocrlf = true\n' > "$crlf_config"
dir=$(GIT_CONFIG_GLOBAL=$crlf_config new_checkout "$remote")
assert "a checkout on a runner that converts line endings keeps them as committed" [ -z "$(grep -l $'\r' "$dir/README.md")" ]
dir=$(GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.autocrlf GIT_CONFIG_VALUE_0=true new_checkout "$remote")
use_fixture pull-request
GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.autocrlf GIT_CONFIG_VALUE_0=true run data_publish "$dir"
assert "a repeated publish that converts line endings succeeds" [ "$rc" = 0 ]
assert "a repeated publish that converts line endings makes no new commit" [ "$(remote_head "$remote")" = "$after" ]
assert "a repeated publish that converts line endings prints the branch head" [ "$out" = "$after" ]

empty=$(new_remote)
dir=$(new_checkout "$empty")
use_fixture pull-request
run data_publish "$dir"
assert "an unchanged publish without a data branch succeeds" [ "$rc" = 0 ]
assert "an unchanged publish without a data branch prints nothing" [ -z "$out" ]
assert "an unchanged publish without a data branch creates none" [ -z "$(remote_head "$empty")" ]

protected=$(new_remote)
attempts="$work/attempts"
printf '#!/bin/sh\necho attempt >> "%s"\nexit 1\n' "$attempts" > "$protected/hooks/pre-receive"
chmod +x "$protected/hooks/pre-receive"
dir=$(new_checkout "$protected")
use_fixture push
run data_publish "$dir"
assert "a push refused by the remote fails" [ "$rc" = 1 ]
assert "a push refused by the remote names the permission and rulesets" contains "$err" "::error::Could not push to the 'coverlint' branch. Check that the job has contents: write. If a ruleset or branch protection covers the branch, allow GitHub Actions to push or exclude it."
assert "a push refused by the remote is tried once" [ "$(grep -c '' "$attempts")" = 1 ]

moved=$(new_remote)
dir=$(new_checkout "$moved")
use_fixture push
run data_publish "$dir"
stage_competitor "$moved"
dir=$(new_checkout "$moved")
use_fixture push-later
run data_publish "$dir"
assert "a branch moved on the server during the push is retried" [ "$rc" = 0 ]
assert "the server refused the first push" contains "$err" "[remote rejected]"
assert "the retry after a server-side move keeps the competing file" remote_has "$moved" competitor.txt
assert "the retry after a server-side move records both runs" [ "$(history_count "$moved")" = 2 ]
assert "the retry after a server-side move prints the new tip" [ "$out" = "$(remote_head "$moved")" ]

created=$(new_remote)
stage_competitor "$created"
dir=$(new_checkout "$created")
use_fixture push
run data_publish "$dir"
assert "a branch created on the server during the first push is retried" [ "$rc" = 0 ]
assert "the server refused the first creation" contains "$err" "[remote rejected]"
assert "the retry after a lost creation keeps the competing file" remote_has "$created" competitor.txt
assert "the retry after a lost creation records the run" [ "$(history_count "$created")" = 1 ]

vanished=$(new_remote)
dir=$(new_checkout "$vanished")
use_fixture push
run data_publish "$dir"
assert "the remote that will vanish has a data branch" [ -n "$(remote_head "$vanished")" ]
printf '#!/bin/sh\nmv "%s" "%s.gone"\nexit 1\n' "$vanished" "$vanished" > "$vanished/hooks/pre-receive"
chmod +x "$vanished/hooks/pre-receive"
dir=$(new_checkout "$vanished")
use_fixture push-later
run data_publish "$dir"
assert "a push whose remote cannot be read afterwards fails" [ "$rc" = 1 ]
assert "a push whose remote cannot be read afterwards names the permission" contains "$err" "Check that the job has contents: write."

signing=$(new_remote)
dir=$(new_checkout "$signing")
use_fixture push
GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=true GIT_CONFIG_KEY_1=gpg.program GIT_CONFIG_VALUE_1=false run data_publish "$dir"
assert "a runner that signs commits by default still publishes" [ "$rc" = 0 ]
assert "a runner that signs commits by default gets an unsigned bot commit" [ -z "$(git --git-dir="$signing" cat-file commit refs/heads/coverlint 2> /dev/null | grep '^gpgsig')" ]

tokened=$(new_remote)
dir=$(mktemp -d "$work/data.XXXXXX")
COVERLINT_REMOTE=$tokened COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example data_checkout "$dir" > /dev/null
use_fixture push
GITHUB_SERVER_URL=https://github.example run data_publish "$dir"
assert "a successful publish with a token succeeds" [ "$rc" = 0 ]
assert "a successful publish removes the auth header" lacks_header "$dir"

dir=$(mktemp -d "$work/data.XXXXXX")
COVERLINT_REMOTE=$protected COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example data_checkout "$dir" > /dev/null
use_fixture push
GITHUB_SERVER_URL=https://github.example run data_publish "$dir"
assert "a failed publish with a token fails" [ "$rc" = 1 ]
assert "a failed publish removes the auth header" lacks_header "$dir"

dir=$(mktemp -d "$work/data.XXXXXX")
GITHUB_SERVER_URL=https://github.example run data_forget_token "$dir"
assert "removing the auth header from a directory that is not a repository succeeds" [ "$rc" = 0 ]

dir=$(mktemp -d "$work/data.XXXXXX")
header=$(printf 'x-access-token:%s' test-token | base64 | tr -d '\n')
COVERLINT_REMOTE=$remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example run data_checkout "$dir"
assert "a checkout with a token succeeds" [ "$rc" = 0 ]
assert "a checkout with a token masks the header" contains "$out" "::add-mask::${header}"
assert "a checkout with a token sets the header in the data repository" [ "$(git -C "$dir" config --local --get http.https://github.example/.extraheader)" = "AUTHORIZATION: basic ${header}" ]
assert "a checkout with a token leaves the global config alone" [ ! -s "$GIT_CONFIG_GLOBAL" ]
assert "a checkout of an existing branch has its files" [ -f "$dir/README.md" ]

source_remote=$(new_remote)
first_source=$(stage_source "$source_remote" report)
stage_source "$source_remote" report-later > /dev/null
fetched=$(mktemp -d "$work/source.XXXXXX")
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example run source_fetch "$fetched" "$first_source"
assert "fetching the pushed commit succeeds" [ "$rc" = 0 ]
assert "a pushed commit that is no longer the branch tip is fetched" git -C "$fetched" cat-file -e "${first_source}^{commit}"
assert "fetching the pushed commit removes the auth header" lacks_header "$fetched"
assert "fetching the pushed commit checks out nothing" [ "$(ls -A "$fetched")" = .git ]
assert "fetching the pushed commit prints no token" lacks "$out$err" test-token

fetched=$(mktemp -d "$work/source.XXXXXX")
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example run source_fetch "$fetched" "$(printf '%040d' 0 | tr 0 f)"
assert "fetching a commit the remote does not have fails" [ "$rc" != 0 ]
assert "a failed fetch removes the auth header" lacks_header "$fetched"

fetched=$(mktemp -d "$work/source.XXXXXX")
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example run source_fetch "$fetched" "$(tr a-f A-F <<< "$first_source")"
assert "a pushed commit that is not a lower-case hex SHA is refused" [ "$rc" != 0 ]
assert "a refused pushed commit reaches no git command" [ -z "$(ls -A "$fetched")" ]

source_tree=$(git --git-dir="$source_remote" rev-parse "${first_source}^{tree}")
fetched=$(mktemp -d "$work/source.XXXXXX")
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example run source_fetch "$fetched" "$source_tree"
assert "fetching the id of a tree that is not a commit fails" [ "$rc" != 0 ]
assert "a tree that is not a commit is refused after it is fetched" git -C "$fetched" cat-file -e "$source_tree"
assert "a fetched tree that is not a commit removes the auth header" lacks_header "$fetched"

data_left=$(mktemp -d "$work/data.XXXXXX")
source_left=$(mktemp -d "$work/source.XXXXXX")
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example origin_init "$data_left" > /dev/null
COVERLINT_REMOTE=$source_remote COVERLINT_TOKEN=test-token GITHUB_SERVER_URL=https://github.example origin_init "$source_left" > /dev/null
assert "a fetch cancelled after writing its config leaves the auth header" has_header "$source_left"
GITHUB_SERVER_URL=https://github.example run forget_tokens "$data_left" "$source_left"
assert "removing the credentials succeeds" [ "$rc" = 0 ]
assert "removing the credentials clears the data directory's header" lacks_header "$data_left"
assert "removing the credentials clears a cancelled fetch's header" lacks_header "$source_left"
GITHUB_SERVER_URL=https://github.example run forget_tokens "$data_left" ""
assert "removing the credentials without a fetch directory succeeds" [ "$rc" = 0 ]

off=$(new_remote)
dir=$(new_checkout "$off")
use_fixture report
COVERLINT_REPORT=false run data_publish "$dir"
assert "a publish with the report off succeeds" [ "$rc" = 0 ]
plain=$(new_remote)
dir=$(new_checkout "$plain")
use_fixture report
COVERLINT_LINES="" run data_publish "$dir"
assert "the report off writes the same files as a run without line data" [ "$(git --git-dir="$off" rev-parse 'refs/heads/coverlint^{tree}')" = "$(git --git-dir="$plain" rev-parse 'refs/heads/coverlint^{tree}')" ]

reported=$(new_remote)
report_sha=$(stage_source "$reported" report)
dir=$(new_checkout "$reported")
use_fixture report
export COVERLINT_SHA=$report_sha
fetched=$(fetch_source "$reported" "$report_sha")
merged="$(mktemp -d "$work/merged.XXXXXX")/merged-pr.json"
COVERLINT_TEST_FIXTURE="$here/testdata/report" find_merged_pr "$report_sha" "$merged"
COVERLINT_SOURCE_DIR=$fetched COVERLINT_MERGED_PR_FILE=$merged run publish_report "$dir"
assert "a reported push succeeds" [ "$rc" = 0 ]
assert "a reported push prints no warning" lacks "$out$err" "::warning::"
assert "a reported push replaces the README with the report" readme_is_report "$reported"
assert "a reported push shows the source behind a diff gutter" page_has_diff "$reported" tree/calc/calc.go.md
assert "a reported push writes a page for each measured file" remote_has "$reported" tree/web/app.js.md
assert "a reported push writes a page for each directory" remote_has "$reported" tree/web/README.md
assert "a reported push writes the file list" remote_has "$reported" files.md
assert "a reported push names the merged pull request" contains "$(remote_show "$reported" changes.md)" "#7 Add subtraction"
assert "a reported push stores the line data" remote_has "$reported" branches/main/lines.json
assert "a reported push stores the report state" remote_has "$reported" branches/main/report.json
assert "a reported push stores the change log" remote_has "$reported" branches/main/changes.jsonl

later_sha=$(stage_source "$reported" report-later)
dir=$(new_checkout "$reported")
use_fixture report-later
export COVERLINT_SHA=$later_sha
fetched=$(fetch_source "$reported" "$later_sha")
COVERLINT_SOURCE_DIR=$fetched run publish_report "$dir"
assert "a second reported push succeeds" [ "$rc" = 0 ]
assert "a second reported push removes the page of a file no longer measured" remote_lacks "$reported" tree/web/app.js.md
assert "a second reported push removes the page of a directory no longer measured" remote_lacks "$reported" tree/web/README.md
assert "a second reported push adds a change line" [ "$(remote_show "$reported" branches/main/changes.jsonl | grep -c '')" = 2 ]

before=$(remote_head "$reported")
dir=$(new_checkout "$reported")
use_fixture pull-request
export COVERLINT_LINES="$here/testdata/report/coverlint-lines.json"
run publish_report "$dir"
pr_data=$out
assert "a pull request run with the report on succeeds" [ "$rc" = 0 ]
assert "a pull request run with the report on writes nothing but its chart" only_pull_39 "$reported" "$before" "$(remote_head "$reported")"
assert "a pull request run with line data writes no lines.json" writes_no_lines "$reported" "$before" "$(remote_head "$reported")"
COVERLINT_REPORT=true GITHUB_SERVER_URL=https://github.example COVERLINT_DATA_DIR=$dir COVERLINT_DATA_SHA=$pr_data COVERLINT_RUN_ID=1 run "$COVERLINT_BINARY" publish comment
assert "a pull request comment with the report on links the report" contains "$(cat "$COVERLINT_OUT_DIR/comment.md" 2> /dev/null)" "[Coverage report]("

raced=$(new_remote)
raced_sha=$(stage_source "$raced" report)
dir=$(new_checkout "$raced")
use_fixture report
export COVERLINT_SHA=$raced_sha
fetched=$(fetch_source "$raced" "$raced_sha")
COVERLINT_SOURCE_DIR=$fetched run publish_report "$dir"
stage_competitor "$raced"
raced_sha=$(stage_source "$raced" report-later)
dir=$(new_checkout "$raced")
use_fixture report-later
export COVERLINT_SHA=$raced_sha
fetched=$(fetch_source "$raced" "$raced_sha")
COVERLINT_SOURCE_DIR=$fetched run publish_report "$dir"
assert "a reported push moved on the server during the push is retried" [ "$rc" = 0 ]
assert "the server refused the first reported push" contains "$err" "[remote rejected]"
assert "the retried report lands on top of the competing commit" git --git-dir="$raced" merge-base --is-ancestor refs/heads/competitor refs/heads/coverlint
assert "the retried report keeps the competing file" remote_has "$raced" competitor.txt
assert "the retried report removes the page of a file no longer measured" remote_lacks "$raced" tree/web/app.js.md
assert "the retried report adds its change line" [ "$(remote_show "$raced" branches/main/changes.jsonl | grep -c '')" = 2 ]

unlined=$(new_remote)
unlined_sha=$(stage_source "$unlined" report)
dir=$(new_checkout "$unlined")
use_fixture report
export COVERLINT_SHA=$unlined_sha COVERLINT_LINES=""
fetched=$(fetch_source "$unlined" "$unlined_sha")
COVERLINT_SOURCE_DIR=$fetched run publish_report "$dir"
assert "a reported push without line data succeeds" [ "$rc" = 0 ]
assert "a reported push without line data writes the file pages" remote_has "$unlined" tree/calc/calc.go.md
assert "a reported push without line data shows no source" [ -z "$(remote_fences "$unlined")" ]

invalid=$(new_remote)
invalid_sha=$(stage_source "$invalid" report)
dir=$(new_checkout "$invalid")
use_fixture report
printf '{"schema":2,"files":[]}\n' > "$work/invalid-lines.json"
export COVERLINT_SHA=$invalid_sha COVERLINT_LINES="$work/invalid-lines.json"
fetched=$(fetch_source "$invalid" "$invalid_sha")
COVERLINT_SOURCE_DIR=$fetched run publish_report "$dir"
assert "a reported push with invalid line data succeeds" [ "$rc" = 0 ]
assert "a reported push with invalid line data warns" contains "$err" "::warning::The line data could not be read and was ignored"
assert "a reported push with invalid line data writes the file pages" remote_has "$invalid" tree/calc/calc.go.md
assert "a reported push with invalid line data shows no source" [ -z "$(remote_fences "$invalid")" ]

sourceless=$(new_remote)
dir=$(new_checkout "$sourceless")
use_fixture report
run publish_report "$dir"
assert "a reported push without the pushed commit succeeds" [ "$rc" = 0 ]
assert "a reported push without the pushed commit records the history" [ "$(history_count "$sourceless")" = 1 ]
assert "a reported push without the pushed commit warns" contains "$err" "The coverage report was not updated: the pushed commit could not be read"
assert "a reported push without the pushed commit still stores the line data" remote_has "$sourceless" branches/main/lines.json

pruned=$(new_remote)
dir=$(new_checkout "$pruned")
use_fixture push-branch
run data_publish "$dir"
assert "a push to another branch succeeds" [ "$rc" = 0 ]
assert "a push to another branch writes its badge" remote_has "$pruned" branches/feature~2Fx/coverage.svg
dir=$(new_checkout "$pruned")
use_fixture push-prune
printf 'main\n' > "$work/live-branches"
COVERLINT_BRANCHES_FILE="$work/live-branches" run data_publish "$dir"
assert "a default-branch push with a branch list succeeds" [ "$rc" = 0 ]
assert "a default-branch push with a branch list prints no warning" lacks "$out$err" "::warning::"
assert "a default-branch push says how many deleted branches it pruned" contains "$out$err" "::notice::Removed the coverage data of 1 deleted branch"
assert "a default-branch push removes the history of a deleted branch" remote_lacks "$pruned" branches/feature~2Fx/history.jsonl
assert "a default-branch push removes the badge of a deleted branch" remote_lacks "$pruned" branches/feature~2Fx/coverage.svg
assert "a default-branch push writes the default branch's badge" remote_has "$pruned" branches/main/coverage.svg
dir=$(new_checkout "$pruned")
use_fixture push-prune
COVERLINT_SHA=$(printf '%040d' 0 | tr 0 e) COVERLINT_AT=2026-12-13T22:00:00Z COVERLINT_BRANCHES_FILE="$work/live-branches" run data_publish "$dir"
assert "a default-branch push with nothing stale succeeds" [ "$rc" = 0 ]
assert "a default-branch push with nothing stale prints no pruning notice" lacks "$out$err" "Removed the coverage data"

mkdir "$work/bin"
cat > "$work/bin/gh" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
dir=$FAKE_GH_DIR
{ printf '%s\n' "$@"; echo '--'; } >> "$dir/calls"
shift
method=GET endpoint="" filter="" input="" include=false
while (( $# > 0 )); do
  case $1 in
    --method) method=$2; shift 2 ;;
    --jq) filter=$2; shift 2 ;;
    -F)
      if [[ $2 == body=@* ]]; then input=${2#body=@}; fi
      shift 2
      ;;
    -f) shift 2 ;;
    --paginate) shift ;;
    --include) include=true; shift ;;
    *) endpoint=$1; shift ;;
  esac
done
key=$(printf '%s %s' "$method" "$endpoint" | tr '/ ' '__')
if [[ -n $input ]]; then cp "$input" "$dir/$key.sent"; fi
status=200
if [[ -f "$dir/$key.status" ]]; then status=$(cat "$dir/$key.status"); fi
body='{}'
if [[ -f "$dir/$key.json" ]]; then body=$(cat "$dir/$key.json"); fi
if $include; then printf 'HTTP/2.0 %s\n\n' "$status"; fi
if (( status >= 400 )); then
  if [[ -f "$dir/$key.partial" ]]; then cat "$dir/$key.partial"; fi
  echo "gh: request failed (HTTP ${status})" >&2
  exit 1
fi
if [[ -n $filter ]]; then "$FAKE_GH_JQ" -r "$filter" <<< "$body"; else printf '%s\n' "$body"; fi
FAKE
chmod +x "$work/bin/gh"
FAKE_GH_JQ=$(command -v jq)
export FAKE_GH_JQ PATH="$work/bin:$PATH"
mkdir "$work/nojq"
printf '#!/bin/sh\nexit 127\n' > "$work/nojq/jq"
chmod +x "$work/nojq/jq"

fake_gh() {
  FAKE_GH_DIR=$(mktemp -d "$work/gh.XXXXXX")
  export FAKE_GH_DIR
  : > "$FAKE_GH_DIR/calls"
}

reply() {
  local key
  key=$(printf '%s %s' "$1" "$2" | tr '/ ' '__')
  printf '%s\n' "$3" > "$FAKE_GH_DIR/$key.status"
  if [[ $# -gt 3 ]]; then printf '%s\n' "$4" > "$FAKE_GH_DIR/$key.json"; fi
}

called() {
  grep -Fxq -- "$1" "$FAKE_GH_DIR/calls"
}

sent() {
  printf '%s/%s.sent' "$FAKE_GH_DIR" "$(printf '%s %s' "$1" "$2" | tr '/ ' '__')"
}

sent_body_is() {
  [[ -f $1 ]] && cmp -s "$1" "$2"
}

fake_gh
reply GET repos/evansims/coverlint/git/ref/heads/main 200 '{"ref":"refs/heads/main"}'
run branch_exists heads/main
assert "an existing branch is found" [ "$rc" = 0 ]
reply GET repos/evansims/coverlint/git/ref/heads/v1.4.3 404 '{"message":"Not Found"}'
run branch_exists heads/v1.4.3
assert "a ref that is not a branch returns 1" [ "$rc" = 1 ]
reply GET repos/evansims/coverlint/git/ref/heads/main 502 '{"message":"Bad Gateway"}'
run branch_exists heads/main
assert "a failed branch lookup returns 2" [ "$rc" = 2 ]
run branch_exists heads/a:owner
assert "a colon in the ref path is percent-encoded" called repos/evansims/coverlint/git/ref/heads/a%3Aowner

fake_gh
sha=099bfe17563fa79c76791e0d8f2bcde8da0212e9
reply GET repos/evansims/coverlint/pulls 200 "[{\"number\":38,\"head\":{\"sha\":\"$third\"},\"base\":{\"ref\":\"main\"}},{\"number\":39,\"head\":{\"sha\":\"$sha\"},\"base\":{\"ref\":\"release/1.x\"}}]"
run find_pull_request -octo 'feat/a#b?c&d %20' "$sha"
assert "the pull request whose head is the tested commit is found" [ "$rc:$out" = "0:39 release/1.x" ]
assert "the pull request lookup passes the head as a field" called 'head=-octo:feat/a#b?c&d %20'
assert "the pull request lookup keeps the branch out of the path" called repos/evansims/coverlint/pulls
run find_pull_request evansims main "$(printf '%040d' 0 | tr 0 e)"
assert "no pull request at the tested commit prints nothing" [ "$rc:$out" = "0:" ]

fake_gh
merged_dir=$(mktemp -d "$work/merged.XXXXXX")
pulls="repos/evansims/coverlint/commits/${sha}/pulls"
reply GET "$pulls" 200 '[{"number":3,"title":"First","merged_at":"2026-12-14T09:00:00Z","merge_commit_sha":"'"$third"'"},{"number":5,"title":"Second","merged_at":"2026-12-14T09:30:00Z","merge_commit_sha":"'"$sha"'"}]'
run find_merged_pr "$sha" "$merged_dir/merge-commit.json"
assert "the merged pull request whose merge commit is the pushed commit is chosen" [ "$rc:$(cat "$merged_dir/merge-commit.json" 2> /dev/null)" = '0:{"number":5,"title":"Second"}' ]
assert "the merged pull request lookup asks for the commit's pull requests" called "$pulls"
reply GET "$pulls" 200 '[{"number":2,"title":"Open","merged_at":null,"merge_commit_sha":"'"$sha"'"},{"number":9,"title":"Merged","merged_at":"2026-12-14T09:00:00Z","merge_commit_sha":"'"$third"'"}]'
run find_merged_pr "$sha" "$merged_dir/open.json"
assert "an open pull request is not the merged one" [ "$rc:$(cat "$merged_dir/open.json" 2> /dev/null)" = '0:{"number":9,"title":"Merged"}' ]
reply GET "$pulls" 200 '[{"number":9,"title":"Later","merged_at":"2026-12-14T09:00:00Z","merge_commit_sha":"'"$third"'"},{"number":4,"title":"Earlier","merged_at":"2026-12-14T09:30:00Z","merge_commit_sha":"'"$third"'"}]'
run find_merged_pr "$sha" "$merged_dir/lowest.json"
assert "without a matching merge commit the lowest number is chosen" [ "$rc:$(cat "$merged_dir/lowest.json" 2> /dev/null)" = '0:{"number":4,"title":"Earlier"}' ]
reply GET "$pulls" 200 '[{"number":2,"title":"Open","merged_at":null,"merge_commit_sha":"'"$sha"'"}]'
run find_merged_pr "$sha" "$merged_dir/none.json"
assert "no merged pull request succeeds" [ "$rc" = 0 ]
assert "no merged pull request writes no file" [ ! -e "$merged_dir/none.json" ]
reply GET "$pulls" 200 '[{"number":6,"title":"Say \"hi\" \\ back\nthen","merged_at":"2026-12-14T09:00:00Z","merge_commit_sha":"'"$sha"'"}]'
run find_merged_pr "$sha" "$merged_dir/title.json"
assert "a title with a quote, a backslash and a newline is valid JSON" merged_title_is "$merged_dir/title.json" 6 $'Say "hi" \\ back\nthen'
reply GET "$pulls" 200 '[{"number":3,"title":"First","merged_at":"2026-12-14T09:00:00Z","merge_commit_sha":"'"$third"'"},{"number":5,"title":"Second","merged_at":"2026-12-14T09:30:00Z","merge_commit_sha":"'"$sha"'"}]'
PATH="$work/nojq:$PATH" run find_merged_pr "$sha" "$merged_dir/no-jq.json"
assert "the merged pull request is found on a runner without jq" [ "$rc:$(cat "$merged_dir/no-jq.json" 2> /dev/null)" = '0:{"number":5,"title":"Second"}' ]
assert "the merged pull request is selected by gh's own filter" called --jq
reply GET "$pulls" 502
run find_merged_pr "$sha" "$merged_dir/failed.json"
assert "a failed merged pull request lookup fails" [ "$rc" != 0 ]
assert "a failed merged pull request lookup writes no file" [ ! -e "$merged_dir/failed.json" ]

fake_gh
run find_merged_pr "$(tr a-f A-F <<< "$sha")" "$merged_dir/refused.json"
assert "a pushed commit that is not a lower-case hex SHA is not looked up" [ "$rc:$(grep -c '' "$FAKE_GH_DIR/calls")" = "1:0" ]

fake_gh
reply GET repos/evansims/coverlint/actions/runs/7/artifacts 200 '{"artifacts":[{"name":"coverlint-record-2-old","expired":true},{"name":"coverlint-record-1-abc","expired":false},{"name":"other","expired":false}]}'
run find_record_artifact 7 1
assert "the triggering run's record artifact is found" [ "$rc:$out" = "0:coverlint-record-1-abc" ]
run find_record_artifact 7 2
assert "an expired record artifact is not found" [ "$rc:$out" = "0:" ]
reply GET repos/evansims/coverlint/actions/runs/7/artifacts 403 '{"message":"Resource not accessible by integration"}'
run find_record_artifact 7 1
assert "a failed artifact listing fails" [ "$rc" = 1 ]
assert "a failed artifact listing names the permission" contains "$err" "::error::Could not list the artifacts of the triggering run. Check that the job has actions: read."

fake_gh
reply GET repos/evansims/coverlint/pulls 200 '[{"number":39},{"number":41}]'
prs="$work/prs/open-prs"
mkdir -p "$work/prs"
run list_open_prs "$prs"
assert "the open pull requests are listed" [ "$rc:$(cat "$prs" 2> /dev/null)" = $'0:39\n41' ]
rm "$prs"
reply GET repos/evansims/coverlint/pulls 502
printf '39\n' > "$FAKE_GH_DIR/GET_repos_evansims_coverlint_pulls.partial"
run list_open_prs "$prs"
assert "a failed listing returns 1" [ "$rc" = 1 ]
assert "a failed listing leaves no file" [ -z "$(ls -A "$work/prs")" ]

listed=$(new_remote)
empty_tree=$(git --git-dir="$listed" mktree < /dev/null)
listed_commit=$(git --git-dir="$listed" -c user.name="Fixture Author" -c user.email=fixture@example.com commit-tree "$empty_tree" -m "Seed the branches")
for ref in refs/heads/main refs/heads/release/1.x refs/heads/feature/a-b refs/tags/v1 refs/pull/1/head; do
  git --git-dir="$listed" update-ref "$ref" "$listed_commit"
done
dir=$(new_checkout "$listed")
mkdir "$work/branches"
run list_branches "$dir" "$work/branches/list"
assert "the branches are listed" [ "$rc:$(cat "$work/branches/list" 2> /dev/null)" = $'0:feature/a-b\nmain\nrelease/1.x' ]
rm -f "$work/branches/list"
mkdir "$work/fakegit"
cat > "$work/fakegit/git" <<'FAKE'
#!/usr/bin/env bash
for arg in "$@"; do
  if [[ " $FAKE_GIT_REFUSE " == *" $arg "* ]]; then
    echo "error: unknown option \`${arg#--}'" >&2
    exit 129
  fi
done
exec "$FAKE_GIT_REAL" "$@"
FAKE
chmod +x "$work/fakegit/git"
FAKE_GIT_REAL=$(command -v git)
export FAKE_GIT_REAL
FAKE_GIT_REFUSE=--branches PATH="$work/fakegit:$PATH" run list_branches "$dir" "$work/branches/list"
assert "a git without --branches lists the branches with --heads" [ "$rc:$(cat "$work/branches/list" 2> /dev/null)" = $'0:feature/a-b\nmain\nrelease/1.x' ]
assert "a git without --branches prints nothing to stderr" [ -z "$err" ]
rm -f "$work/branches/list"
FAKE_GIT_REFUSE=--heads PATH="$work/fakegit:$PATH" run list_branches "$dir" "$work/branches/list"
assert "a git without --heads lists the branches with --branches" [ "$rc:$(cat "$work/branches/list" 2> /dev/null)" = $'0:feature/a-b\nmain\nrelease/1.x' ]
rm -f "$work/branches/list"
FAKE_GIT_REFUSE="--branches --heads" PATH="$work/fakegit:$PATH" run list_branches "$dir" "$work/branches/list"
assert "a git that lists branches with neither spelling returns 1" [ "$rc" = 1 ]
assert "a git that lists branches with neither spelling leaves no file" [ -z "$(ls -A "$work/branches")" ]
dir=$(mktemp -d "$work/data.XXXXXX")
COVERLINT_REMOTE="$work/missing.git" origin_init "$dir"
run list_branches "$dir" "$work/branches/list"
assert "a branch listing of a remote that cannot be read returns 1" [ "$rc" = 1 ]
assert "a branch listing of a remote that cannot be read leaves no file" [ -z "$(ls -A "$work/branches")" ]
dir=$(new_checkout "$(new_remote)")
run list_branches "$dir" "$work/branches/list"
assert "a branch listing of a remote without branches returns 1" [ "$rc" = 1 ]
assert "a branch listing of a remote without branches leaves no file" [ -z "$(ls -A "$work/branches")" ]

comment="$work/comment.md"
printf '<!-- coverlint -->\nCoverage report\n' > "$comment"
comments='[{"id":1,"user":{"login":"mallory"},"body":"<!-- coverlint -->\nfake"},{"id":2,"user":{"login":"github-actions[bot]"},"body":"<!-- coverlint -->\nold"}]'

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 200 "$comments"
COVERLINT_TOKEN_IS_DEFAULT=true run upsert_comment 39 "$comment"
assert "with the default token the action's own comment is updated" sent_body_is "$(sent PATCH repos/evansims/coverlint/issues/comments/2)" "$comment"
assert "with the default token another author's marker comment is left alone" [ ! -f "$(sent PATCH repos/evansims/coverlint/issues/comments/1)" ]

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 200 '[{"id":1,"user":{"login":"mallory"},"body":"<!-- coverlint -->\nfake"}]'
COVERLINT_TOKEN_IS_DEFAULT=true run upsert_comment 39 "$comment"
assert "with the default token and no comment of its own a new one is posted" sent_body_is "$(sent POST repos/evansims/coverlint/issues/39/comments)" "$comment"
assert "with the default token no comment is edited" [ ! -f "$(sent PATCH repos/evansims/coverlint/issues/comments/1)" ]

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 200 "$comments"
COVERLINT_TOKEN_IS_DEFAULT=false run upsert_comment 39 "$comment"
assert "with a custom token the first marker comment is updated" sent_body_is "$(sent PATCH repos/evansims/coverlint/issues/comments/1)" "$comment"
assert "with a custom token nothing new is posted" [ ! -f "$(sent POST repos/evansims/coverlint/issues/39/comments)" ]

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 200 "$comments"
reply PATCH repos/evansims/coverlint/issues/comments/2 404
COVERLINT_TOKEN_IS_DEFAULT=true run upsert_comment 39 "$comment"
assert "a failed update posts a new comment" sent_body_is "$(sent POST repos/evansims/coverlint/issues/39/comments)" "$comment"

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 200 "$comments"
reply PATCH repos/evansims/coverlint/issues/comments/2 403
reply POST repos/evansims/coverlint/issues/39/comments 403
COVERLINT_TOKEN_IS_DEFAULT=true run upsert_comment 39 "$comment"
assert "a comment that can be neither updated nor created fails" [ "$rc" = 1 ]
assert "a comment that can be neither updated nor created names the permission" contains "$err" "::error::Could not write the pull request comment. Check that the job has pull-requests: write."

fake_gh
reply GET repos/evansims/coverlint/issues/39/comments 403
COVERLINT_TOKEN_IS_DEFAULT=true run upsert_comment 39 "$comment"
assert "a comment listing that fails returns 1" [ "$rc" = 1 ]
assert "a comment listing that fails names the permission" contains "$err" "::error::Could not write the pull request comment. Check that the job has pull-requests: write."
assert "a comment listing that fails posts nothing" [ ! -f "$(sent POST repos/evansims/coverlint/issues/39/comments)" ]

fake_gh
COVERLINT_TEST_FIXTURE="$here/testdata/tag-push" run branch_exists heads/v1.4.3
assert "a fixture's branches file omits the tag" [ "$rc" = 1 ]
COVERLINT_TEST_FIXTURE="$here/testdata/push" run branch_exists heads/main
assert "a fixture without a branches file has every branch" [ "$rc" = 0 ]
COVERLINT_TEST_FIXTURE="$here/testdata/pull-request" run find_pull_request evansims docs/openssf-best-practices-badge "$sha"
assert "a fixture supplies the pull request" [ "$rc:$out" = "0:39 main" ]
COVERLINT_TEST_FIXTURE="$here/testdata/pull-request" run upsert_comment 39 "$comment"
assert "a fixture run posts no comment" [ "$rc" = 0 ]
COVERLINT_TEST_FIXTURE="$here/testdata/report" run find_merged_pr "$sha" "$merged_dir/fixture.json"
assert "a fixture supplies the merged pull request" [ "$rc:$(cat "$merged_dir/fixture.json" 2> /dev/null)" = '0:{"number": 7, "title": "Add subtraction"}' ]
COVERLINT_TEST_FIXTURE="$here/testdata/push" run find_merged_pr "$sha" "$merged_dir/no-fixture.json"
assert "a fixture without a merged pull request supplies none" [ "$rc" = 0 ]
assert "a fixture without a merged pull request writes no file" [ ! -e "$merged_dir/no-fixture.json" ]
COVERLINT_TEST_FIXTURE="$here/testdata/tag-push" run list_branches "$work" "$work/branches/fixture"
assert "a fixture supplies the branches" [ "$rc:$(cat "$work/branches/fixture" 2> /dev/null)" = "0:main" ]
rm -f "$work/branches/fixture"
COVERLINT_TEST_FIXTURE="$here/testdata/push" run list_branches "$work" "$work/branches/fixture"
assert "a fixture without a branches file fails the branch listing" [ "$rc" = 1 ]
assert "a fixture without a branches file leaves no branch list" [ -z "$(ls -A "$work/branches")" ]
assert "fixture runs make no gh call" [ ! -s "$FAKE_GH_DIR/calls" ]

echo "${passed} passed, ${failed} failed"
[[ $failed -eq 0 ]]

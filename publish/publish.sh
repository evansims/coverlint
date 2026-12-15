#!/usr/bin/env bash

COVERLINT_MARKER='<!-- coverlint -->'
COVERLINT_BOT='github-actions[bot]'
COVERLINT_BOT_EMAIL='41898282+github-actions[bot]@users.noreply.github.com'
COVERLINT_ATTEMPTS=5

annotate() {
  local text=$2
  text=${text//[%]/%25}
  text=${text//$'\r'/%0D}
  text=${text//$'\n'/%0A}
  printf '::%s::%s\n' "$1" "$text" >&2
}

output_value() {
  awk -v name="$1" 'found { print; exit } index($0, name "<<") == 1 { found = 1 }' "$2"
}

is_commit_sha() {
  local pattern='^[0-9a-f]{40}([0-9a-f]{24})?$'
  [[ $1 =~ $pattern ]]
}

select_record_artifact() {
  local attempt=$1 name found="" count=0
  if [[ ! $attempt =~ ^[1-9][0-9]*$ ]]; then
    annotate error "The run attempt '${attempt}' is not a positive integer"
    return 1
  fi
  while IFS= read -r name || [[ -n $name ]]; do
    if [[ $name == "coverlint-record-${attempt}-"* ]]; then
      count=$((count + 1))
      found=$name
    fi
  done
  if [[ $count -gt 1 ]]; then
    annotate error "Found ${count} coverage records for this run. Coverlint publishes one record per run: merge the reports and run Coverlint once, or set record: true on a single step."
    return 1
  fi
  if [[ $count -eq 1 ]]; then
    printf '%s\n' "$found"
  fi
  return 0
}

find_record_artifact() {
  local run_id=$1 attempt=$2 names
  if ! names=$(gh api --method GET "repos/${GITHUB_REPOSITORY}/actions/runs/${run_id}/artifacts" -f per_page=100 --paginate \
    --jq '.artifacts[] | select(.expired | not) | .name'); then
    annotate error "Could not list the artifacts of the triggering run. Check that the job has actions: read."
    return 1
  fi
  select_record_artifact "$attempt" <<< "$names"
}

data_fetch() {
  local dir=$1 branch=$2
  git -C "$dir" fetch -q --no-tags --depth=1 origin "+refs/heads/${branch}:refs/remotes/origin/${branch}" || return 1
  git -C "$dir" reset -q --hard "refs/remotes/origin/${branch}" || return 1
  git -C "$dir" clean -q -fdx || return 1
}

origin_init() {
  local dir=$1 header
  if [[ -z ${COVERLINT_REMOTE:-} ]]; then
    annotate error "COVERLINT_REMOTE is not set"
    return 1
  fi
  git -C "$dir" init -q || return 1
  git -C "$dir" config --local core.autocrlf false || return 1
  git -C "$dir" remote add origin "$COVERLINT_REMOTE" || return 1
  if [[ -n ${COVERLINT_TOKEN:-} ]]; then
    if [[ -z ${GITHUB_SERVER_URL:-} ]]; then
      annotate error "GITHUB_SERVER_URL is not set"
      return 1
    fi
    header=$(printf 'x-access-token:%s' "$COVERLINT_TOKEN" | base64 | tr -d '\n') || return 1
    echo "::add-mask::${header}"
    git -C "$dir" config --local "http.${GITHUB_SERVER_URL}/.extraheader" "AUTHORIZATION: basic ${header}" || return 1
  fi
}

data_checkout() {
  local dir=$1 branch=${COVERLINT_DATA_BRANCH:-} status=0
  if ! git check-ref-format "refs/heads/${branch}"; then
    annotate error "The branch input '${branch}' is not a valid branch name"
    return 1
  fi
  origin_init "$dir" || return 1
  git -C "$dir" symbolic-ref HEAD "refs/heads/${branch}" || return 1
  git -C "$dir" ls-remote --exit-code origin "refs/heads/${branch}" > /dev/null || status=$?
  case $status in
    0) data_fetch "$dir" "$branch" ;;
    2) return 0 ;;
    *)
      annotate error "Could not read the '${branch}' branch of this repository"
      return 1
      ;;
  esac
}

data_moved() {
  local dir=$1 branch=$2 remote tracked
  remote=$(git -C "$dir" ls-remote origin "refs/heads/${branch}") || return 1
  remote=${remote%%[[:space:]]*}
  tracked=$(git -C "$dir" rev-parse --verify -q "refs/remotes/origin/${branch}") || tracked=""
  [[ $remote != "$tracked" ]]
}

data_forget_token() {
  local status=0
  [[ -n ${GITHUB_SERVER_URL:-} ]] || return 0
  [[ -d "$1/.git" ]] || return 0
  git -C "$1" config --local --unset-all "http.${GITHUB_SERVER_URL}/.extraheader" || status=$?
  [[ $status -eq 0 || $status -eq 5 ]]
}

source_fetch() {
  local dir=$1 sha=$2 status=0
  if ! is_commit_sha "$sha"; then
    annotate error "The pushed commit is not a 40 or 64 character hex SHA"
    return 1
  fi
  if origin_init "$dir"; then
    git -C "$dir" fetch -q --no-tags --depth=1 origin "$sha" || status=1
  else
    status=1
  fi
  data_forget_token "$dir" || status=1
  [[ $status -eq 0 ]] || return 1
  git -C "$dir" cat-file -e "${sha}^{commit}"
}

forget_tokens() {
  local dir status=0
  for dir in "$@"; do
    [[ -n $dir ]] || continue
    data_forget_token "$dir" || status=1
  done
  return "$status"
}

data_head() {
  git -C "$1" rev-parse --verify -q HEAD || true
}

data_publish() {
  local status=0
  data_push "$1" || status=$?
  data_forget_token "$1" || status=1
  return "$status"
}

data_push() {
  local dir=$1 branch=${COVERLINT_DATA_BRANCH:-} attempt=0 output changed log
  log="${COVERLINT_OUT_DIR}/push.log"
  while [[ $attempt -lt $COVERLINT_ATTEMPTS ]]; do
    attempt=$((attempt + 1))
    output="${COVERLINT_OUT_DIR}/data-output-${attempt}"
    : > "$output" || return 1
    GITHUB_OUTPUT="$output" COVERLINT_DATA_DIR="$dir" "$COVERLINT_BINARY" publish data >&2 || return 1
    changed=$(output_value changed "$output")
    if [[ $changed == false ]]; then
      data_head "$dir"
      return 0
    fi
    if [[ $changed != true ]]; then
      annotate error "coverlint publish data did not report whether the data changed"
      return 1
    fi
    git -C "$dir" add -A || return 1
    if git -C "$dir" diff --cached --quiet; then
      data_head "$dir"
      return 0
    fi
    git -C "$dir" -c commit.gpgsign=false -c "user.name=${COVERLINT_BOT}" -c "user.email=${COVERLINT_BOT_EMAIL}" commit -q -F "${COVERLINT_OUT_DIR}/commit-message.txt" >&2 || return 1
    if git -C "$dir" push --porcelain origin "HEAD:refs/heads/${branch}" > "$log" 2>&1; then
      cat "$log" >&2
      data_head "$dir"
      return 0
    fi
    cat "$log" >&2
    if ! data_moved "$dir" "$branch"; then
      annotate error "Could not push to the '${branch}' branch. Check that the job has contents: write. If a ruleset or branch protection covers the branch, allow GitHub Actions to push or exclude it."
      return 1
    fi
    if [[ $attempt -lt $COVERLINT_ATTEMPTS ]]; then
      data_fetch "$dir" "$branch" || return 1
      sleep "${COVERLINT_TEST_RETRY_PAUSE:-$((RANDOM % 3 + 1))}"
    fi
  done
  annotate error "Could not push to the '${branch}' branch: other runs moved it ${COVERLINT_ATTEMPTS} times in a row. Re-run this workflow to publish."
  return 1
}

branch_exists() {
  local path=$1 name response not_found='^HTTP/[0-9.]+ 404( |$)'
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    [[ -f "$COVERLINT_TEST_FIXTURE/branches" ]] || return 0
    while IFS= read -r name || [[ -n $name ]]; do
      if [[ "heads/${name}" == "$path" ]]; then
        return 0
      fi
    done < "$COVERLINT_TEST_FIXTURE/branches"
    return 1
  fi
  if response=$(gh api --include "repos/${GITHUB_REPOSITORY}/git/ref/${path//:/%3A}" 2>&1); then
    return 0
  fi
  if [[ ${response%%$'\n'*} =~ $not_found ]]; then
    return 1
  fi
  printf '%s\n' "$response" >&2
  annotate error "Could not check whether the pushed ref is a branch of this repository"
  return 2
}

find_pull_request() {
  local owner=$1 branch=$2 sha=$3 matches line number base
  if ! is_commit_sha "$sha"; then
    annotate error "The tested commit is not a 40 or 64 character hex SHA"
    return 1
  fi
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    if [[ -f "$COVERLINT_TEST_FIXTURE/pr" ]]; then
      IFS= read -r line < "$COVERLINT_TEST_FIXTURE/pr" || [[ -n $line ]] || return 1
      printf '%s\n' "$line"
    fi
    return 0
  fi
  matches=$(gh api --method GET "repos/${GITHUB_REPOSITORY}/pulls" -f state=open -f "head=${owner}:${branch}" -f per_page=100 --paginate \
    --jq '.[] | select(.head.sha == "'"$sha"'") | "\(.number) \(.base.ref)"') || return 1
  line=${matches%%$'\n'*}
  [[ -n $line ]] || return 0
  number=${line%% *}
  base=${line#* }
  if [[ ! $number =~ ^[1-9][0-9]*$ || -z $base || $base == "$line" ]]; then
    annotate error "GitHub returned a pull request without a number or base branch"
    return 1
  fi
  printf '%s %s\n' "$number" "$base"
}

find_merged_pr() {
  local sha=$1 file=$2 merged
  if ! is_commit_sha "$sha"; then
    annotate error "The pushed commit is not a 40 or 64 character hex SHA"
    return 1
  fi
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    if [[ -f "$COVERLINT_TEST_FIXTURE/merged-pr.json" ]]; then
      cp "$COVERLINT_TEST_FIXTURE/merged-pr.json" "$file" || return 1
    fi
    return 0
  fi
  merged=$(gh api --method GET "repos/${GITHUB_REPOSITORY}/commits/${sha}/pulls" -f per_page=100 \
    --jq '[.[] | select(.merged_at != null)] | map(select(.merge_commit_sha == "'"$sha"'")) + sort_by(.number) | .[0] // empty | {number, title} | tojson') || return 1
  [[ -n $merged ]] || return 0
  printf '%s\n' "$merged" > "$file"
}

list_open_prs() {
  local file=$1 partial
  partial=$(mktemp "${file}.XXXXXX") || return 1
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    if [[ ! -f "$COVERLINT_TEST_FIXTURE/open-prs" ]] || ! cp "$COVERLINT_TEST_FIXTURE/open-prs" "$partial"; then
      rm -f "$partial"
      return 1
    fi
  elif ! gh api --method GET "repos/${GITHUB_REPOSITORY}/pulls" -f state=open -f per_page=100 --paginate --jq '.[].number' > "$partial"; then
    rm -f "$partial"
    return 1
  fi
  if grep -qvE '^[1-9][0-9]*$' "$partial" || ! mv "$partial" "$file"; then
    rm -f "$partial"
    return 1
  fi
}

branch_names() {
  local refs line pattern=$'^[0-9a-f]{40}([0-9a-f]{24})?\trefs/heads/(.+)$'
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    [[ -f "$COVERLINT_TEST_FIXTURE/branches" ]] || return 1
    cat "$COVERLINT_TEST_FIXTURE/branches"
    return
  fi
  refs=$(git -C "$1" ls-remote --branches origin 2> /dev/null) || refs=$(git -C "$1" ls-remote --heads origin) || return 1
  [[ -n $refs ]] || return 1
  while IFS= read -r line; do
    [[ $line =~ $pattern ]] || return 1
    printf '%s\n' "${BASH_REMATCH[2]}"
  done <<< "$refs"
}

list_branches() {
  local file=$2 partial
  partial=$(mktemp "${file}.XXXXXX") || return 1
  if branch_names "$1" > "$partial" && mv "$partial" "$file"; then
    return 0
  fi
  rm -f "$partial"
  return 1
}

upsert_comment() {
  local pr=$1 file=$2 filter ids id denied="Could not write the pull request comment. Check that the job has pull-requests: write."
  if [[ ! $pr =~ ^[1-9][0-9]*$ ]]; then
    annotate error "The pull request number '${pr}' is not a positive integer"
    return 1
  fi
  if [[ ! -f $file ]]; then
    annotate error "The comment file ${file} does not exist"
    return 1
  fi
  if [[ -n ${COVERLINT_TEST_FIXTURE:-} ]]; then
    echo "Test fixture run: the comment in ${file} was not posted"
    return 0
  fi
  filter='.[] | select((.body // "") | startswith("'"$COVERLINT_MARKER"'"))'
  if [[ ${COVERLINT_TOKEN_IS_DEFAULT:-} != false ]]; then
    filter="${filter} | select(.user.login == \"${COVERLINT_BOT}\")"
  fi
  if ! ids=$(gh api --method GET "repos/${GITHUB_REPOSITORY}/issues/${pr}/comments" -f per_page=100 --paginate --jq "${filter} | .id"); then
    annotate error "$denied"
    return 1
  fi
  id=${ids%%$'\n'*}
  if [[ $id =~ ^[1-9][0-9]*$ ]] && gh api --method PATCH "repos/${GITHUB_REPOSITORY}/issues/comments/${id}" -F "body=@${file}" > /dev/null; then
    return 0
  fi
  if gh api --method POST "repos/${GITHUB_REPOSITORY}/issues/${pr}/comments" -F "body=@${file}" > /dev/null; then
    return 0
  fi
  annotate error "$denied"
  return 1
}

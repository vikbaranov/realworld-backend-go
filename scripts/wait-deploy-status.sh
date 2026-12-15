#!/usr/bin/env bash
# Waits for the rollout result that Argo CD writes as commit statuses on the GitOps repository.
# Argo CD writes the statuses on the commit that it synced: SHA or a newer commit of the branch.
# A newer commit that does not change the manifests gets no sync and no status.
# Thus the script uses the newest commit from SHA to the head that has a matching status.
# Input: REPO (owner/name), SHA. Optional: BRANCH, CONTEXT_PATTERN, TIMEOUT_SECONDS, INTERVAL_SECONDS.
set -euo pipefail

: "${REPO:?}" "${SHA:?}"
branch=${BRANCH:-main}
pattern=${CONTEXT_PATTERN:-^deploy/.+-backend$}
timeout=${TIMEOUT_SECONDS:-900}
interval=${INTERVAL_SECONDS:-30}
commit_url="${GITHUB_SERVER_URL:-https://github.com}/$REPO/commit"

# Writes the line to the log and to the job summary.
report() {
  echo "$1"
  if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
    echo "$2" >>"$GITHUB_STEP_SUMMARY"
  fi
}

# Prints the matching statuses of the newest commit that has them, as "<commit> <context>=<state> ...".
# If no commit has them, prints "none (<count> commits up to <head>)".
read_states() {
  local compare commit states
  compare=$(gh api "repos/$REPO/compare/$SHA...$branch") || return 1
  case $(jq -r .status <<<"$compare") in
    identical | ahead) ;;
    *)
      echo "::error::Commit $SHA is not on the branch $branch of $REPO." >&2
      return 2
      ;;
  esac
  local head count
  head=$(jq -r --arg sha "$SHA" '.commits[-1].sha // $sha' <<<"$compare")
  count=$(jq -r '.commits | length + 1' <<<"$compare")
  for commit in $(jq -r '.commits | reverse | .[].sha' <<<"$compare") "$SHA"; do
    states=$(gh api "repos/$REPO/commits/$commit/status" |
      jq -r --arg p "$pattern" '[.statuses[] | select(.context | test($p)) | "\(.context)=\(.state)"] | join(" ")') || return 1
    if [[ -n $states ]]; then
      echo "$commit $states"
      return 0
    fi
  done
  echo "none ($count commits up to ${head:0:7})"
}

echo "Argo CD writes the commit status $pattern on the GitOps commit that it synced."
echo "The script reads $commit_url/$SHA and the newer commits of $branch every $interval seconds for $timeout seconds."

deadline=$((SECONDS + timeout))
result=none
while :; do
  rc=0
  result=$(read_states) || rc=$?
  if ((rc == 2)); then
    exit 1
  elif ((rc == 0)); then
    commit=${result%% *}
    if [[ $result == *=failure* || $result == *=error* ]]; then
      report "::error::Rollout failed: ${result#* } on $commit_url/$commit" "Rollout failed: ${result#* } on $commit_url/$commit"
      exit 1
    fi
    if [[ $result != none* && $result != *=pending* ]]; then
      report "Rollout succeeded: ${result#* } on $commit_url/$commit" "Rollout succeeded: ${result#* } on $commit_url/$commit"
      exit 0
    fi
    echo "$(date -u +%H:%M:%S) waiting: $result"
  else
    echo "Could not read the GitOps repository. The script tries again." >&2
  fi
  if ((SECONDS >= deadline)); then
    report "::error::No rollout result after $timeout seconds. Last result: $result" "No rollout result after $timeout seconds. Last result: $result"
    exit 1
  fi
  sleep "$interval"
done

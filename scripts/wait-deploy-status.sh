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

# Prints the matching statuses of the newest commit that has them, as "<commit> <context>=<state> ...".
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
  for commit in $(jq -r '.commits | reverse | .[].sha' <<<"$compare") "$SHA"; do
    states=$(gh api "repos/$REPO/commits/$commit/status" |
      jq -r --arg p "$pattern" '[.statuses[] | select(.context | test($p)) | "\(.context)=\(.state)"] | join(" ")') || return 1
    if [[ -n $states ]]; then
      echo "$commit $states"
      return 0
    fi
  done
  echo "none"
}

deadline=$((SECONDS + timeout))
result=none
while :; do
  rc=0
  result=$(read_states) || rc=$?
  if ((rc == 2)); then
    exit 1
  elif ((rc == 0)); then
    if [[ $result == *=failure* || $result == *=error* ]]; then
      echo "::error::Rollout failed: $result"
      exit 1
    fi
    if [[ $result != none && $result != *=pending* ]]; then
      echo "Rollout succeeded: $result"
      exit 0
    fi
  else
    echo "Could not read the GitOps repository. The script tries again." >&2
  fi
  if ((SECONDS >= deadline)); then
    echo "::error::No rollout result after $timeout seconds. Last result: $result"
    exit 1
  fi
  sleep "$interval"
done

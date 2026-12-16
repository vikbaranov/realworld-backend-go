#!/usr/bin/env bash
# Compares the latency of two versions of the API under the same load:
#   base: the commit BASE_REF
#   head: this checkout, with uncommitted changes
# A slower route in head gives a warning. If head breaks a limit in perf/load.js, the exit code is 1.
# To change a setting for one run, set the variable: make test-perf MED_PERCENT=15
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# Limits for the warning: the median or p95 of a route must grow by more than the percentage and MIN_MS.
# In local runs, identical versions differed by up to 8% (median) and 14% (p95).
MED_PERCENT=${MED_PERCENT:-10}
P95_PERCENT=${P95_PERCENT:-20}
MIN_MS=${MIN_MS:-0.5}

# Settings of the run.
BASE_REF=${BASE_REF:-origin/main}
BASE_NAME=${BASE_NAME:-$BASE_REF} # For the report.
ROUNDS=${ROUNDS:-4}               # Keep it even: then each version runs first equally often.
DURATION=${DURATION:-30}          # Seconds of measured load for each version in each round.
PERF_RESULTS=${PERF_RESULTS:-$PWD/tmp/perf}

# For perf/docker-compose.yaml. With the IDs, k6 writes the results as the current user, not as root.
PERF_UID=$(id -u)
PERF_GID=$(id -g)
export DURATION PERF_RESULTS PERF_UID PERF_GID

# k6 exits with this code if a limit in perf/load.js is broken.
K6_THRESHOLD_EXIT_CODE=99

comparison=$PERF_RESULTS/comparison.json
summary=$PERF_RESULTS/summary.md
base_dir=$(mktemp -d)
head_failed=false
run=0

step() {
  echo "==> $1"
}

compose() {
  docker compose --progress quiet -f perf/docker-compose.yaml "$@"
}

psql() {
  compose exec -T postgres psql --quiet --username postgres "$@" >/dev/null
}

# shellcheck disable=SC2329 # The trap calls it.
cleanup() {
  compose --profile test down --volumes --remove-orphans >/dev/null 2>&1 || true
  rm -rf "$base_dir"
}

# Usage: build <base|head> <source directory>
build() {
  local target=$1 dir=$2
  docker build --quiet --tag "realworld-perf-api:$target" "$dir" >/dev/null
  docker build --quiet --tag "realworld-perf-migrations:$target" --file "$dir/Dockerfile.migrations" "$dir" >/dev/null
}

# Usage: create_database <base|head>
create_database() {
  local target=$1
  psql --command "CREATE DATABASE $target"
  compose run --rm "migrations-$target"
  psql --dbname "$target" <perf/seed.sql
}

# Usage: run_load <base|head> <round>
run_load() {
  local target=$1 round=$2 exit_code=0
  run=$((run + 1))
  step "Run $run/$((ROUNDS * 2)): $target, round $round"
  TARGET=$target ROUND=$round compose run --rm k6 || exit_code=$?

  case $exit_code in
    0) ;;
    "$K6_THRESHOLD_EXIT_CODE")
      # A broken limit in base is not the fault of this change.
      if [[ $target == head ]]; then
        head_failed=true
      fi
      ;;
    *) exit "$exit_code" ;;
  esac
}

compare() {
  jq --slurp \
    --argjson med_percent "$MED_PERCENT" \
    --argjson p95_percent "$P95_PERCENT" \
    --argjson min_ms "$MIN_MS" \
    --from-file perf/compare.jq \
    "$PERF_RESULTS"/{base,head}-*.json >"$comparison"

  jq --raw-output --arg base "$BASE_NAME" --from-file perf/summary.jq "$comparison" | tee "$summary"
}

slower_routes() {
  jq --raw-output 'map(select(.med.slower or .p95.slower).route) | join(", ")' "$comparison"
}

trap cleanup EXIT
rm -rf "$PERF_RESULTS"
mkdir -p "$PERF_RESULTS"

step "Build base ($BASE_NAME) and head"
git archive "$BASE_REF" | tar -x -C "$base_dir"
build base "$base_dir"
build head "$PWD"

step "Start the stack"
compose up --detach --wait postgres
create_database base
create_database head
compose up --detach api-base api-head

# The order alternates, so that neither version always runs first.
for ((round = 1; round <= ROUNDS; round++)); do
  if ((round % 2 == 1)); then
    run_load base "$round"
    run_load head "$round"
  else
    run_load head "$round"
    run_load base "$round"
  fi
done

step "Compare"
compare

slower=$(slower_routes)
if [[ -n $slower ]]; then
  echo "::warning title=Performance::Slower than $BASE_NAME: $slower"
fi

if [[ $head_failed == true ]]; then
  printf "\n❌ The test failed: this version breaks a limit of perf/load.js. See the log.\n" >>"$summary"
  echo "::error title=Performance::head breaks a limit of perf/load.js"
  exit 1
fi

# Performance tests

The performance test shows if a change makes the API slower. It puts the same [k6](https://grafana.com/docs/k6/latest/) load on two versions of the API and compares their latency:

- `base`: the version to compare with, by default `origin/main`
- `head`: your checkout, with uncommitted changes

## Run the test on your computer

You need Docker and `jq`. The test takes several minutes.

```sh
git fetch origin
make test-perf
```

To change a setting for one run, add it to the command:

| Command | Result |
|---|---|
| `make test-perf BASE_REF=HEAD~1` | Compares with another commit |
| `make test-perf ROUNDS=2 DURATION=10` | Checks quickly that the test works. The comparison is less reliable |

All settings are at the top of [`scripts/perf.sh`](../scripts/perf.sh).

## Run the test in a pull request

Add the label `perf` to the pull request. The [`Performance`](../.github/workflows/performance.yml) workflow compares the pull request with its base branch.

New commits do not start the test again. To repeat it, remove the label and add it again. **Re-run jobs** is not enough: it tests the same commit as before.

The comparison table is in the summary of the workflow run. The reports are in its `k6-reports` artifact.

Add the label if you change SQL queries, migrations, or request handlers.

## Read the result

| Result | Meaning | What to do |
|---|---|---|
| `✅ ok` for all routes | No slowdown above the limits | Nothing |
| `⚠️ slower` | The median or p95 of the route grew more than the limits. The test still passes | Run the test again. If the same route is slower again, look for the cause in your change |
| The test fails with a broken limit | `head` has too many errors, a p95 that is too high, or requests that k6 could not start on time | Find the limit in the k6 output, and fix the cause |

The table shows the latency of `base` and the change in `head`. The change is the median of the changes in all rounds. The latency of `head` itself is in `comparison.json`.

A slower route is only a warning because timings on a shared machine are noisy.

The files are in `tmp/perf`:

| File | Content |
|---|---|
| `summary.md` | The report with the comparison table |
| `comparison.json` | The same data for scripts |
| `<version>-<round>.html` | The k6 report of one run, with charts |
| `<version>-<round>.json` | The request count, median, and p95 of each route in one run |

## How it works

```mermaid
flowchart TD
    build["Build the images of base and head"] --> stack["Start PostgreSQL and both APIs.<br/>Fill two databases with the same data"]
    stack --> rounds["Run k6 in each round:<br/>first one version, then the other"]
    rounds --> compare["Compare each route:<br/>median and p95"]
    compare --> slower{"Is a route in head slower?"}
    slower -- yes --> warning["Warning"]
    slower -- no --> limit
    warning --> limit{"Did head break<br/>a limit in load.js?"}
    limit -- yes --> fail["The test fails"]
    limit -- no --> pass["The test passes"]
```

In each k6 run, [`perf/load.js`](../perf/load.js) does these steps:

1. `setup` waits until the API is ready and logs in.
2. `warmup` sends requests to all routes. The comparison does not include them.
3. `measure` sends requests to all routes at the same time. Each route has its own constant rate.
4. `handleSummary` writes the results.

These choices make the comparison fair:

- **Same machine.** The speed of the machine changes from run to run, so the test does not compare with saved results.
- **Alternating order.** Each version runs first in half of the rounds.
- **Comparison in pairs.** The test compares `head` with `base` in each round and takes the median of the rounds. One bad round does not change the result much.
- **Constant rate.** k6 does not send fewer requests when the API is slow.

## Limits

All routes have the same limits.

| Limit | File | Applies to | If it is broken |
|---|---|---|---|
| `MED_PERCENT`, `P95_PERCENT`, `MIN_MS` | `scripts/perf.sh` | Each route, compared with `base` | Warning |
| `MAX_P95_MS` | `perf/load.js` | Each route | The test fails |
| `MAX_ERROR_RATE` | `perf/load.js` | All requests together | The test fails |
| `MAX_DROPPED_ITERATIONS` | `perf/load.js` | All requests together | The test fails |

The limits for the warning come from local runs. Two identical versions differed by up to 8% in the median. One extra SQL query for each article in a list made the list 12–14% slower. The limit of 10% is between the two.

The noise on GitHub runners can be different. If you get false warnings, increase `MED_PERCENT` or `P95_PERCENT`.

## Add a route

In `perf/load.js`:

1. Write a function that sends the request, such as `getTags`.
2. Add the route to `ROUTES` with its rate.

The scenario, the p95 limit, and the row in the table come from `ROUTES`. If the route needs new data, add it to [`perf/seed.sql`](../perf/seed.sql).

## What the test does not show

- **The maximum load.** The rate is constant and moderate.
- **The behavior in AWS.** There is no RDS, load balancer, or autoscaling.
- **Slow problems**, such as memory leaks. Each run is too short.
- **Problems with large tables.** The test data is small, so a missing index can stay hidden.
- **Many small slowdowns.** Each change is compared only with its own base.

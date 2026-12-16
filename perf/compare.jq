# Compares `base` and `head` for each route.
# Input: an array with the results of all runs of perf/load.js.
# Arguments: $med_percent, $p95_percent, $min_ms. See the limits in scripts/perf.sh.
def median: sort | if length % 2 == 1 then .[(length - 1) / 2] else (.[length / 2 - 1] + .[length / 2]) / 2 end;

(map(select(.target == "base")) | sort_by(.round)) as $base
| (map(select(.target == "head")) | sort_by(.round)) as $head
| $head[0].routes | keys_unsorted | map(
    . as $route
    | def stat($metric; $percent):
        ($base | map(.routes[$route][$metric])) as $b
        | ($head | map(.routes[$route][$metric])) as $h
        # Compare within a round: its two runs are close in time, so the state of the machine is similar.
        | ([range($b | length) | $h[.] / $b[.]] | median) as $ratio
        | { base: ($b | median), head: ($h | median), change: (($ratio - 1) * 100) }
        | .slower = (.change > $percent and .head - .base > $min_ms);
      { route: $route, med: stat("med"; $med_percent), p95: stat("p95"; $p95_percent) }
  )

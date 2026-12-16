# Formats the output of perf/compare.jq as a Markdown report. Argument: $base, the name of the base version.
def ms: (. * 100 | round | tostring | if length < 3 then ("00" + .)[-3:] else . end) | "\(.[:-2]).\(.[-2:]) ms";
def percent: round | if . > 0 then "+\(.)%" elif . == 0 then "0%" else "\(.)%" end;
def is_slower: .med.slower or .p95.slower;
def result: if is_slower then "⚠️ slower" else "✅ ok" end;
def headline:
  map(select(is_slower) | "`\(.route)`")
  | if . == [] then "✅ No route is slower than in `\($base)`." else "⚠️ Slower than in `\($base)`: \(join(", "))." end;

"### API latency compared with `\($base)`",
"",
headline,
"",
"| Route | Median in `\($base)` | Median change | p95 in `\($base)` | p95 change | Result |",
"|---|--:|--:|--:|--:|---|",
(.[] | "| `\(.route)` | \(.med.base | ms) | \(.med.change | percent) | \(.p95.base | ms) | \(.p95.change | percent) | \(result) |"),
"",
"A change is the median of the changes in all rounds."

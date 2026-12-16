# Formats the output of perf/compare.jq as a Markdown table. Argument: $base, the name of the base version.
def ms: . * 100 | round / 100 | tostring;
def change: (if . > 0 then "+" else "" end) + (round | tostring) + "%";
def stat: "\(.base | ms) | \(.head | ms) | \(.change | change)";
def result: if .med.slower or .p95.slower then "⚠️ slower" else "ok" end;

"### Performance: head and `\($base)`",
"",
"| Route | Median base, ms | Median head, ms | Change | p95 base, ms | p95 head, ms | Change | Result |",
"|---|---|---|---|---|---|---|---|",
(.[] | "| `\(.route)` | \(.med | stat) | \(.p95 | stat) | \(result) |")

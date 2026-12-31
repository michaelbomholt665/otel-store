# Plan 06: Comparisons and the agent skill

**Goal:** Summarize and compare time windows on the server, and ship an `otel-debug` skill whose every command is tested.

**Requirements:** [UPGRADES section 6](../otel/UPGRADES.md#6-measure-changes-and-ship-the-agent-skill)

**Maps:** [investigation skill](../codebase-map/investigation-skill-map.md), [HTTP API](../codebase-map/http-api-map.md), [tests and tooling](../codebase-map/tests-and-tooling-map.md)

**Depends on:** plans [02](02-query-contract.md), [03](03-native-metrics.md) and [05](05-logs-and-correlation.md). The catalog recipe also needs [plan 04](04-catalog-vs-observed.md).

**Architecture:** Four read commands use the plan 02 command definitions. SQL aggregates spans and number points. Go decodes histogram payloads and estimates percentiles. The skill contains instructions only and calls the installed binary.

## Commands

| Command | Result |
|---|---|
| `traces stats` | One row per service and span name: count, errors, rate, p50, p95, p99, maximum and the trace ID of the slowest span |
| `metrics stats METRIC_NAME` | One row per series, with values that suit its type |
| `traces compare` | The `traces stats` fields for two windows, with differences |
| `metrics compare METRIC_NAME` | The `metrics stats` fields for two windows, with differences |

The compare commands take `--before START/END` and `--after START/END` in RFC3339. All other filters apply to both windows, so scope and filters always match. The windows must not overlap.

## Calculation rules

The reference documents define no percentile method and an incomplete reset rule (F-OTELREF-6, F-OTELREF-7). These rules fill that gap. Every row names the `method` it used.

| Input | Calculation | `method` |
|---|---|---|
| Span durations | Exact observed value with `quantile_disc`, so the reported duration belongs to a real span | `exact` |
| Gauge | Minimum, maximum, average and last value. No rate. | `samples` |
| Delta monotonic sum | Sum of values divided by covered seconds | `delta` |
| Cumulative monotonic sum | Sum of increases. After a reset, the new value counts as the increase. | `cumulative` |
| Non-monotonic sum | Cumulative: first, last and difference. Delta: net sum. No rate. | `samples` or `delta` |
| Histogram | Bucket differences, then linear interpolation inside the bucket. Return the bucket bounds with each percentile. | `linear_bucket` |
| Exponential histogram | Bucket differences at the lowest common scale, then logarithmic interpolation | `exponential_bucket` |
| Summary | Count and sum differences, and the received quantiles of the last point. Never average quantiles. | `supplied` |

- A percentile in the open-ended last bucket returns its lower bound and `open_ended:true`, not a number.
- Refuse the request with status 422 when histogram bounds change within one series, or when a compared series has a different type, unit or temporality in the two windows. Name the difference in the error.
- Never combine series. A row is one series.

Each row also has `unit`, `population`, `sample_count`, `gap_count`, `reset_count`, `first_ns`, `last_ns` and `empty_buckets`. The last one is the number of empty parts when the window is split into 20 equal parts.

| Evidence code | Present when |
|---|---|
| `SpanSamplingUnknown` | Any span summary. Rates describe stored spans, not all requests. |
| `LowSampleCount` | A percentile uses fewer than 20 samples |
| `SampleGaps` | `gap_count` or `empty_buckets` is above 0 |
| `MissingBefore`, `MissingAfter` | A group has data in only one window |

A difference is null when either side is missing. The comparison never labels a result as better or worse.

## Review focus

- Missing data never appears as 0, as a lower error rate or as an improvement.
- Span statistics and native metrics are never mixed in one row.
- The skill never starts a server, builds code or changes a store.

## Steps

### 1. Bound the cost of a read

- [ ] Give every diagnostic read a 10-second context timeout and return 504 with a clear message when it expires. An aggregate holds the only DuckDB connection, so exports wait for it. A probe confirmed that a context timeout interrupts DuckDB and that the connection works afterwards. → verify: a slow read ends at the limit, and the next export succeeds.
- [ ] Rank and limit groups in SQL. Use the plan 02 page and byte limits. End a metric summary with an error after 100,000 points and ask for a narrower window or `--attr` filter.

### 2. Summarize one window

- [ ] Build one test fixture by ingestion: two equal windows, a slower operation with more errors in the second, a counter reset, a missing interval, one series present only before, and one histogram with changed bounds. Write down the expected numbers by hand. → verify: the new tests fail.
- [ ] Add `traces stats`, ordered by p95 descending, then service and name. Support `--project`, `--service`, `--attr` and `--errors`. → verify: the slowest trace ID opens with `traces get`, and its duration equals the reported maximum.
- [ ] Add `metrics stats METRIC_NAME` with the rules above. Include the last point before the window when it is needed for a difference. → verify: values equal the hand-written numbers for all five shapes, including the reset.

### 3. Compare two windows

- [ ] Accept two windows in the server's command definition, bind both to the cursor and write both to the completion record as `before` and `after`. → verify: a cursor with either window changed returns 400.
- [ ] Add `traces compare` and `metrics compare`. Return both sides, the difference, the ratio and the request count of each side, so a changed workload is visible. → verify: the known regression appears with the expected numbers.
- [ ] → verify: the missing interval gives `SampleGaps`, the series present only before gives `MissingAfter` with null differences, and changed bounds give 422.

### 4. Write the skill

- [ ] Create `.pi/skills/otel-debug/SKILL.md` and `.pi/skills/otel-debug/references/query-recipes.md`. Adapt the workflow of `.pi/skills/lakehouse-debug/`. Do not copy its launcher, working directory, `.lakehouse` paths, `configuration_source` or the 200-row limit. Leave the old skill unchanged.
- [ ] Start with a prerequisite check: `ots` is on the path, `ots traces stats --help` exits 0, and `ots --ai projects list --last 15m --limit 1` reaches the server. If one fails, report which, and stop. Do not build, install or start anything.
- [ ] Write the search rules: use the narrowest known clue first. Otherwise use 15 minutes and 20 rows, then one hour, then one day, with a reason for each step. Read one relevant record before widening.
- [ ] Write one recipe for each case:

| Recipe | First command |
|---|---|
| Find the project and service | `projects list`, `services list` |
| Problem just reproduced | `logs list --last 5m` |
| Known message or error code | `logs search` |
| Known log, trace or span ID | `logs get`, `traces get`, `logs correlated` |
| Recent warnings | `logs list --min-severity WARN` |
| Startup or database failure | `logs list` without `--errors`, because useful events can be INFO |
| Operation or source file | `logs search`, `attributes list` |
| Intermittent failure | `traces list --errors`, then compare a failing and a passing trace |
| New metric | `metrics list`, then `metrics points` |
| Unknown or deprecated name | `catalog search` |
| Exemplar to logs | `metrics points`, `traces get`, `logs correlated` |
| Regression after a change | `traces compare`, `metrics compare` |

- [ ] Write the report format: commands with exact bounds and filters, IDs, timestamps, observed values, inference marked as inference, confidence, evidence codes, omissions, retention limits and one next check. State that an empty page means no matching record was stored, not that nothing happened. Diagnose only, unless the user asks for a code change.

### 5. Verify and document

- [ ] Add a test that reads every command block in `query-recipes.md`, fills the placeholders from the fixture and runs it with the built binary against a temporary server. → verify: every command exits 0 and ends with a completion record.
- [ ] Run each cited result twice with the returned bounds. → verify: rows are identical.
- [ ] Read the skill once against the section 6 checklist. Do not start model evaluations of the skill unless the user asks for them.
- [ ] Document the four commands, methods and evidence codes in `README.md`. Run `go test ./...`, `go vet ./...` and `task check`. Tick only verified items.
- [ ] Rebuild the installed binary with `task build:dev` after merging. The `ots` on the path was built before the diagnostic commands existed, so the skill's prerequisite check fails until then.

## Done when

- The known regression is reported with the expected numbers and IDs that can be opened.
- The missing interval is reported as missing evidence.
- Every command in the recipes runs in the test suite.

# Lakehouse Telemetry Query Recipes

Choose the narrowest command that matches the evidence already available. Set the working directory to
`<workspace>/.lakehouse`; every example uses the checked-in C# project and the existing build output.

## Command selection

| Command | Use it when | Required bounds or identifiers |
| :--- | :--- | :--- |
| `otel logs list` | Browse recent events without a stable text clue. | One time selector; optional limit 1–200. |
| `otel logs search` | Locate known literal text in indexed diagnostic fields. | Literal text and one time selector. |
| `otel logs correlated` | Find compact logs for a trace/span. | Trace ID and one time selector; optional span ID. |
| `otel logs get` | Load one complete record from its `log_id`. | Nonzero 32-hex `LOG_ID`. |
| `otel traces list` | Discover executions for timing or error analysis. | One time selector; optional limit 1–200. |
| `otel metrics list` | Discover persisted metric identities and aggregation shapes. | One time selector; AI/NDJSON; optional limit 1–200. |
| `otel metrics points <METRIC_NAME>` | Inspect complete stored points for one known metric. | Exact case-sensitive metric name, one time selector, AI/NDJSON. |
| `otel traces get` | Inspect stored spans for a known trace. | Nonzero 32-hex `TRACE_ID`; optional limit/cursor. |

List, search, correlation, and trace-list results are compact. Use `logs get` for full diagnostic, resource, and
instrumentation-scope attributes. Use `traces get` for stored span hierarchy, duration, status, events, and links.

Metric list results are compact identities and shapes. Use `metrics points` for stored values, sanitized attributes,
resources, and instrumentation scope. Metric commands require AI/NDJSON presentation.

## C# command prefix

Run each query through the pinned .NET toolchain:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel <GROUP> <COMMAND> ... --ai
```

The process must run from `.lakehouse` because the CLI loads exactly `CWD/global.config.yaml`. `--ai` defaults to
NDJSON. These commands do not create or migrate a missing OTEL store; unavailable storage is evidence to report.

## Bounds, filters, and pagination

Time-bounded commands accept exactly one of:

- `--last <Ns|Nm|Nh|Nd>` using a positive integer and lowercase unit.
- `--since <RFC3339> --until <RFC3339>` using an inclusive lower and exclusive upper bound.

Log list, search, and correlation accept `--errors`, `--min-severity <TRACE|DEBUG|INFO|WARN|ERROR>`, `--trace-id`,
and `--span-id`. `--errors` conflicts with `--min-severity`; `--span-id` requires `--trace-id`. Correlation always
requires `--trace-id`. Trace list accepts only `--errors` in addition to time, paging, and shared output options.
There are no project, target, context-kind, or service filters in the C# CLI.

`--errors` selects logs with ERROR severity or a stored error code; for trace discovery it selects traces containing
an ERROR-status stored span. A lower-severity log can therefore carry a meaningful error code.

When `next_cursor` is present, reuse the completion record's exact `since` and `until`, command, search text, filters,
and limit. Add `--cursor` and do not reuse `--last`. For `traces get`, reuse the trace ID and limit with the cursor.

Metric commands accept only `--ai` and NDJSON output. Metric point queries require an exact case-sensitive metric name.
For metric pagination, reuse the completion's exact UTC range and limit. Also reuse the metric name for `metrics points`.

## A just-reproduced problem

Start with the shortest useful window so unrelated startup events do not dominate:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 5m --limit 20 --ai
```

Match the reproduction time and operation, then retrieve the strongest candidate:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs get <LOG_ID> --ai
```

## A just-produced metric

Discover metric identities in the shortest useful window:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel metrics list --last 15m --limit 20 --ai
```

Select one exact returned metric name and inspect its persisted points:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel metrics points <METRIC_NAME> --last 15m --limit 20 --ai
```

Confirm that point timestamps match the operation window. Compare constrained attributes and values with related logs
or traces when correlation is available. A stored point proves persistence for that point. The completion evidence
`HistoricalMetricCompletenessUnknown` does not prove that earlier history is complete.

## A known error code or message fragment

Start with literal search instead of scanning unrelated records:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs search 'database_unavailable' --last 30m --limit 20 --ai
```

Search covers body, event name, error code/message, operation name, error-origin file/member, and bounded cause
message/stack text. The CLI treats the supplied text as literal search input rather than caller-authored FTS syntax.
Use trace, span, time, and severity options as filters instead of embedding them in the text. Search results remain
compact; retrieve a selected `log_id` with `logs get`.

## Recent errors or warnings

For logs with an error signal:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 30m --limit 20 --errors --ai
```

For warning-and-higher severity, replace `--errors` with `--min-severity WARN`. If neither finds the symptom, repeat
the unfiltered list over the same window because a lower-severity event can still be operationally relevant.

## A known log ID

Retrieve it directly; listing nearby records is not required:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs get <LOG_ID> --ai
```

If the full record suggests surrounding evidence matters, use its timestamp or trace ID in a follow-up list, search,
or correlation query. A missing record can mean the ID is invalid or outside retention; it does not prove that the
underlying operation never happened.

## A known trace or span

Use correlation with an explicit time range to obtain compact logs for the execution context:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs correlated --trace-id <TRACE_ID> --span-id <SPAN_ID> \
  --last 30m --limit 30 --ai
```

Omit `--span-id` for trace-wide logs. Retrieve important records by `log_id`. Inspect stored execution structure
separately:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel traces get <TRACE_ID> --limit 30 --ai
```

`traces get` has no `--span-id` option; select the relevant returned span by its `span_id`. Correlation proves shared
context, not causal order. Use event timestamps, span start times, durations, and parent IDs for ordering claims.

## Discovering a trace

Prefer trace discovery when the question concerns latency, span status, parent-child order, or execution structure:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel traces list --last 30m --limit 20 --ai
```

Add `--errors` to select traces containing a stored ERROR-status span. After choosing a trace ID, use `traces get`;
use `logs correlated` with an explicit time window when compact logs from the same trace are also needed.

## Startup or database problems

Do not start with `--errors`; initialization events carrying an error code may be emitted below ERROR severity.

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 15m --limit 30 --ai
```

Prioritize initialization event names, qualified operations, and non-null `error_code` values. If a stable code,
operation, or message emerges, switch to `logs search` over the same range before exact retrieval.

## Operation or source-member symptoms

The fixed FTS index includes captured operation names and error-origin file/member text. Search the narrowest stable
literal fragment:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs search 'postgres.migrate' --last 1h --limit 30 --ai
```

The result does not expose a separate target, service, project, or source column. Retrieve an exact log to inspect
the full stored attributes and producer information.

## Intermittent or repeated failures

Search a stable error code or message fragment when one is known; otherwise use a wider bounded list:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 1h --limit 50 --ai
```

Paginate relevant results before widening beyond one hour. Retrieve representative `log_id` values from successful
and failing periods when available, then compare `attributes_json`, timestamps, and correlation rather than body
text alone.

## Suggested findings format

Report:

1. `.lakehouse` as the working directory plus the exact query bounds, literal text, and filters.
2. Selected log IDs and timestamps, or trace and span IDs.
3. Exact observed fields and attributes.
4. Interpretation, clearly labeled as inference.
5. Completion metadata: configuration source, truncation, cursor, and evidence flags.
6. Missing evidence or retention limitations.
7. One narrow next check, or a proposed fix only when requested.

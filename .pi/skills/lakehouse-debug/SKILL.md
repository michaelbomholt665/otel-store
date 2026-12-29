---
name: lakehouse-debug
description: >-
  Diagnose Lakehouse runtime and command failures through its read-only local OpenTelemetry query CLI. Use for recent
  errors, regressions, database symptoms, trace-correlated behavior, and persisted metric evidence; do not use for
  code-only review without runtime telemetry.
---

# Lakehouse Debug

Use persisted Lakehouse telemetry as evidence. Start with the narrowest query supported by the evidence already
available, then read complete records only when their attributes, span structure, or metric values can answer the
investigation.

## Run the C# CLI

For this repository's checked-in development configuration, set the command working directory to
`<workspace>/.lakehouse`. The query composition loads exactly `CWD/global.config.yaml`; it does not search the
workspace root or accept a bootstrap-path override.

Run the already-built C# application through the pinned toolchain:

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 15m --limit 20 --ai
```

Use `--ai` for deterministic NDJSON. Keep `--no-build`: a diagnostic query should not restore dependencies or
change build output. If compiled output is unavailable, report that prerequisite instead of initializing storage or
changing the repository as part of diagnosis.

The query commands are read-only. They resolve existing settings, open the existing SQLite store read-only, and do
not initialize PostgreSQL, seed settings, create the store, run migrations, start writers, run retention, or record
their own query. Never substitute `db initialize` or another mutating command while following this skill.

## Choose the Starting Query

- Use `otel logs list` for time-bounded discovery when no stable text or correlation identifier is known.
- Use `otel logs search` when an error code, event phrase, operation, source member, or message fragment is known.
  Search is a valid starting query; it does not need a preceding list.
- Use `otel logs correlated` when a trace ID or trace-and-span pair is known and the question concerns logs from that
  execution context. Correlation still requires an explicit time window.
- Use `otel logs get` immediately when a `log_id` is supplied. A surrounding list is optional.
- Use `otel traces list` to discover stored executions by time or error status, especially for latency, ordering, or
  multi-span behavior.
- Use `otel traces get` immediately when a trace ID is supplied and stored span hierarchy or status is relevant.
  The C# command retrieves the trace page; it has no span-ID filter.

- Use `otel metrics list` to discover persisted metric identities and aggregation shapes in an explicit time window.
  Metric commands require `--ai` and emit NDJSON only.
- Use `otel metrics points <METRIC_NAME>` when an exact case-sensitive metric name is known and persisted point
  values, attributes, resources, or instrumentation scope can answer the investigation. An explicit time window is
  required.
Read [references/query-recipes.md](references/query-recipes.md) and apply only the recipe relevant to the current
investigation.

## Discover Compact Candidates

Keep discovery and search time-bounded. Choose the shortest plausible range and a small limit; default to 15 minutes
and 20 records when the request provides no better bounds.

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --last 15m --limit 20 --ai
```

Add only filters justified by the issue. `--errors` and `--min-severity` conflict. Severity values are the exact
uppercase tokens `TRACE`, `DEBUG`, `INFO`, `WARN`, and `ERROR`. A `--span-id` filter requires `--trace-id`.

Compact log rows contain only `log_id`, `event_time`, `trace_id`, `span_id`, `severity`, `event_name`, `body`,
`error_code`, and `operation`. Compact trace rows contain `trace_id`, `latest_start`, `observed_span_count`, and
`has_error`. Do not expect target, context, project, or service fields and do not invent filters for them.

Select the smallest candidate set that can answer the question, normally one record or trace first. If a bounded
query is empty, report that fact and widen proportionally, such as 15 minutes to 1 hour and then 1 day. An empty page
does not prove that the behavior did not occur; telemetry may be outside retention, dropped, or disabled.

## Inspect Exact Evidence

Use `otel logs get <LOG_ID>` for one complete persisted log. The ID is a nonzero 32-character hexadecimal record ID;
a trace ID or span ID is not a log identifier.

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs get <LOG_ID> --ai
```

Full log output contains `record_id`, `ingestion_id`, timestamps, context, severity, event/body,
`attributes_json`, producer reference IDs, resolved `resource`, resolved `instrumentation_scope`, and `omissions`.
Those JSON values are already objects; do not parse them a second time. Promoted discovery fields such as
`error_code` and `operation` remain available inside the full record's `attributes_json` under their stored keys.

Use `otel metrics list` for compact persisted metric identities and shapes. Use
`otel metrics points <METRIC_NAME>` for complete stored point records for one exact metric name. Point output includes
record and ingestion identities, timestamps, descriptor and aggregation data, sanitized attributes, resource, and
instrumentation scope. Metric reads require `--ai` and an explicit time window.

Use `otel traces get <TRACE_ID>` when span timing, parents, status, events, links, or producer attributes matter.
Trace IDs are nonzero 32-character hexadecimal values; span IDs are nonzero 16-character hexadecimal values.
Several logs may share one trace and span, so keep exact log identities and timestamps separate.

## Continue a Page

Read `next_cursor`, `since`, and `until` from the NDJSON completion record. For time-bounded commands, pass the exact
returned UTC range, same command or search text, filters, and limit with `--cursor`. Do not reuse `--last`; it would
create a new anchor and conflicts with the cursor.

```bash
mise exec -- dotnet run --project ../lakehouse.csproj --no-build -- \
  otel logs list --since <SINCE> --until <UNTIL> --limit 20 --cursor <CURSOR> --ai
```

For `traces get`, reuse the same trace ID, limit, and returned cursor; that exact query has no time window. Paginate a
relevant full page before broadening its time range. A cursor is navigation state, not authentication or a snapshot
guarantee; concurrent inserts and retention can affect later pages.

For `metrics list`, reuse the completion record's exact UTC range, limit, and cursor. For `metrics points`, also reuse
the exact metric name. Metric cursors bind the original selection and cannot be combined with `--last`.

## Interpret and Report Evidence

- Record the working directory, query bounds, literal search text, and filters used.
- Separate observed fields from inference. Cite the `log_id` and `event_time`, or trace and span IDs, supporting each
  important conclusion.
- Treat severity, `error_code`, and span status as distinct signals. An `INFO` event may still carry an error code.
- Correlation shows shared execution context, not necessarily causation or complete history.
- Read completion `truncation`, `next_cursor`, and `evidence` before claiming that results are complete.
- Preserve redacted values as redacted. Do not seek secrets or expose private causes beyond returned safe fields.
- For metric queries, record the exact metric name and report `HistoricalMetricCompletenessUnknown` when present.
  Persisted selected points prove storage for those points, not complete historical capture.
- Note whether completion reports `configuration_source` as `postgres` or `yaml_outage`.
- If telemetry is disabled, unavailable, outside retention, or lacks a relevant record, state the limitation instead
  of inventing a cause.
- End with the most likely explanation, confidence, and one narrow next check. Diagnose only unless the user also
  asks to implement a fix.

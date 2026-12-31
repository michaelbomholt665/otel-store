# Plan 05: Logs and connected evidence

**Goal:** Receive OTLP logs, search them safely and follow an exemplar to its trace, span and logs by ID.

**Requirements:** [UPGRADES section 5](../otel/UPGRADES.md#5-add-logs-and-connect-evidence), log rows of section 2

**Maps:** [ingestion](../codebase-map/ingestion-map.md), [HTTP API](../codebase-map/http-api-map.md), [investigation skill](../codebase-map/investigation-skill-map.md)

**Depends on:** [plan 02](02-query-contract.md) (contract, D1 error rules) and [plan 03](03-native-metrics.md) phases 1 and 2 (generic receiver, redaction). It does not need plan 04.

**Architecture:** Logs use the same receiver, sanitizer and command definitions as metrics. Each log is one row with a stable ID, promoted fields, one search column and its full payload.

## Values chosen

- Search is a case-insensitive literal match with `contains` on one prepared column. The DuckDB build has no bundled full-text extension, so an index would need a download at runtime.
- Search text is 1 to 256 characters. The search column holds at most 64 KiB per log, and a cut is recorded as an omission.
- The body preview is 200 characters, with `body_truncated`.
- Minimum severities are TRACE 1, DEBUG 5, INFO 9, WARN 13, ERROR 17 and FATAL 21.
- `logs list` and `logs search` return newest first. `logs correlated` returns oldest first. Log ID breaks ties.

## Decision

**D6: How is a log identified and deduplicated?** OTLP logs have no ID, and a client can resend an export after a timeout.

- **O1 (recommended, assumed below):** Hash the redacted record with its resource and scope, plus an occurrence number for identical records in the same export. A retry adds nothing, and repeats inside one export are kept. Identical records with the same timestamp in two different exports become one.
- **O2:** Assign a random ID to each record. Nothing is ever merged, but every retry creates duplicates.
- **O3:** Hash the record without an occurrence number. This also merges real repeats inside one export.

## Field sources

The first non-empty value wins. Read them after redaction.

| Field | Source |
|---|---|
| Event time | `time_unix_nano`, then `observed_time_unix_nano`, then the time of receipt. `event_time_source` says which. |
| Error code | `error.type`, `error.code`, `error_code` |
| Operation | `operation.name`, `operation`, `code.function.name`, `code.function` |
| Source member | `code.function.name`, `code.function`, `code.file.path`, `code.filepath` |
| Exception record | event name `exception`, or an `exception.type` attribute |
| Search column | body, event name, error code, `error.message`, `exception.message`, operation, source member, `exception.stacktrace` |

## Storage

`internal/database/migrations/005_logs.sql` adds `logs` with primary key `log_id`: `ingestion_id`, `ingested_ns`, `event_ns`, `event_time_source`, `time_ns`, `observed_ns`, severity number and text, event name, `trace_id`, `span_id`, identity columns, `body_text`, `error_code`, `operation`, `has_exception`, `search_text`, `attributes`, `redacted`, `omissions` and `payload`.

`ingestion_id` is one random ID per export. Missing trace and span IDs are NULL.

## Review focus

- Redacted values must not return through the search column, preview, log ID or error text.
- A log is linked to a trace only by its stored IDs, never by time.
- Unspecified severity stays unspecified.

## Steps

### 1. Receive and store logs

- [ ] Add receiver and database tests for: structured body, INFO with an error code, FATAL, severity 0, no IDs, a trace ID only, two logs on one span, and a body that is empty or bytes. → verify: they fail.
- [ ] Export `Logs` on the generic receiver. Accept missing or all-zero IDs as missing. Reject a record when an ID has another length, a span ID comes without a trace ID, or a time is 2^63 or higher. Count it in `rejected_log_records`.
- [ ] Apply the sanitizer to the body as well, including nested maps and text patterns.
- [ ] Add `SaveLogs` in `internal/database/logs.go` and register `POST /v1/logs`. Use the same field-by-field hashing as `series_id` in plan 03. The redaction placeholder keeps records with different hidden values apart. → verify: a retry adds no rows, and two identical records in one export give two IDs.
- [ ] Extend the `retention_days` cleanup from plan 03 to logs, by event time. → verify: the default `0` deletes nothing.

### 2. Discover and search

- [ ] Add `logs list` and `logs search TEXT`. Compact rows have `log_id`, `event_time`, `severity_number`, `severity`, `service`, `project`, `trace_id`, `span_id`, `event_name`, `body`, `body_truncated`, `error_code` and `operation`.
- [ ] Add `--trace-id`, `--span-id` (requires `--trace-id`), `--attr` with location `log`, `--errors` and `--min-severity`. Reject the last two together. → verify: invalid combinations fail in the CLI before any request, and the server returns 400 for them too.
- [ ] Apply D1 to `--errors` and add `matched` to each row: any of `severity`, `error_code` and `exception`. → verify: the INFO log with an error code matches with `["error_code"]` only.
- [ ] Filter on the severity number. Add the evidence code `UnspecifiedSeverityExcluded` whenever `--min-severity` is used.
- [ ] Bind the search text and every filter to the cursor. Treat `%`, `_` and quotes as literal characters. → verify: searching `100%` does not match `1000`.

### 3. Read one record and correlate

- [ ] Add `logs get LOG_ID` with optional scope and no time window. Return the full sanitized body, both timestamps, ingestion fields, resource, scope, attributes, redacted keys and omissions. → verify: an unknown ID and an ID outside the scope both return 404 and exit 1.
- [ ] Add `logs correlated --trace-id ID` with a required time selector and optional `--span-id`. Without a span ID it returns span logs and trace-level logs. With one, it returns only that span's logs and adds the evidence code `TraceLevelLogsExcluded`. → verify: a trace-only log never appears under a span.
- [ ] Extend `attributes list` to logs.

### 4. Verify and document

- [ ] Add an end-to-end test through the built binary: read an exemplar with `metrics points`, open its trace with `traces get`, pick the span, then read its logs with `logs correlated` and `logs get`. → verify: every step uses an ID from the previous output.
- [ ] Add a log close in time to the span but without IDs. → verify: it is not returned by `logs correlated`.
- [ ] Plant one secret in the body, an attribute and the resource. → verify: it is absent from list, search and get output, and from every stored column.
- [ ] Document the endpoint, commands, field sources, error rule and deduplication in `README.md`. Mention that `logs search` needs `--fmt=json` with an equals sign, and `--` before text that starts with a dash.
- [ ] Run `go test ./...`, `go vet ./...` and `task check`. Tick section 5 items and the log items in section 2 only when verified.

## Done when

- The section 5 check passes after a server restart.
- Redacted data stays redacted in discovery, search and detail.
- The full path from exemplar to log works with IDs alone.

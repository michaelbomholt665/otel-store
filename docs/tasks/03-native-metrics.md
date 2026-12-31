# Plan 03: Native metrics

**Goal:** Receive all five OTLP metric shapes, redact them before storage and read them back through `metrics list` and `metrics points`.

**Requirements:** [UPGRADES section 3](../otel/UPGRADES.md#3-receive-native-metrics-first), metric rows of section 2

**Maps:** [ingestion](../codebase-map/ingestion-map.md), [storage](../codebase-map/storage-map.md), [OTel reference](../codebase-map/otel-reference-map.md)

**Depends on:** [plan 02](02-query-contract.md) for phases 4 and 5. Phases 1 to 3 can start earlier.

**Architecture:** One internal receive function serves all signals. A sanitizer runs between validation and save. Series metadata is stored once and points reference it.

## Values chosen

- Limits stay at 4 MiB on the wire and 16 MiB expanded, for every signal. The four slots are shared across signals, because all of them write through one DuckDB connection.
- Metric names are sent as the query parameter `name`. They are case-sensitive and may contain `/`.
- No new modules. `go.opentelemetry.io/proto/otlp v1.12.0` already contains the metric messages. Tests build those messages by hand, because the SDK metric exporter is not in `go.mod`.
- Invalid points are dropped and counted in `partial_success`. Valid points in the same export are stored. Trace exports keep their current all-or-nothing rule.

## Decisions

**D2: What is redacted by default?** The reference list redacts whole log bodies, which would make `logs search` useless (F-OTELREF-4). It also omits exception text (F-OTELREF-5).

- **O1 (recommended, assumed below):** Replace the full value of sensitive keys, and replace secret patterns inside free text.
  - Keys: `db.query.text`, `db.statement`, `process.command_args`, `process.command_line`, `http.request.header.*`, `http.response.header.*`, `url.full`, `url.query`, `http.url`, `http.target`, `user.*`, `enduser.*`, `gen_ai.input.messages`, `gen_ai.output.messages`.
  - Any key whose last segment is `password`, `secret`, `token`, `authorization`, `cookie` or `api_key`.
  - Text patterns: URL credentials, `Bearer` and `Basic` tokens, and `name=value` or `name: value` pairs for the names above.
- **O2:** Use the reference list unchanged, including the whole log body. This is safest, and log text search finds nothing in bodies.
- **O3:** Redact keys only. This is simpler and leaves secrets in messages and stack traces.

**D3: What happens to spans stored before redaction exists?**

- **O1 (recommended, assumed below):** Leave them and state this in the README. The user deletes the old file if needed. No stored evidence is changed.
- **O2:** Rewrite old payloads once at startup. This cannot be undone.

**D4: Is there automatic retention?** Decided: it is a setting, `retention_days` in `ots.json`, default `0`. With `0` nothing is deleted.

## Storage

`internal/database/migrations/004_metrics.sql`, using `CREATE TABLE IF NOT EXISTS`:

| Table | Columns | Key |
|---|---|---|
| `metric_series` | `series_id`, project, service, version, instance, environment, name, type, unit, temporality, monotonic, `attributes` (same list type as spans), `redacted VARCHAR[]`, `envelope BLOB` | `series_id` |
| `metric_points` | `series_id`, `time_ns`, `start_ns`, `value_int BIGINT`, `value_double DOUBLE`, `count BIGINT`, `sum DOUBLE`, `no_value BOOLEAN`, `exemplars INTEGER`, `redacted VARCHAR[]`, `payload BLOB` | `(series_id, time_ns, start_ns)` |

- `envelope` holds the resource, scope, schema URLs and metric header once. `payload` holds the complete data point, including buckets, quantiles and exemplars.
- `series_id` is the first 16 bytes of SHA-256 over length-prefixed, key-sorted fields: resource attributes, scope name, version and attributes, schema URLs, metric name, type, unit, temporality, monotonic flag and point attributes. Compute it after redaction. Do not hash `proto.Marshal` output, because its byte order is not guaranteed.
- Redacted values are replaced by `[REDACTED:1f2e3d4c]`. The suffix is the start of an HMAC of the value, keyed with a random secret created once per store in the one-row table `redaction_key`. Without it, two series that differ only in a redacted value would merge and show false resets.
- The suffix lets someone who has the database file test guesses for a value. The README already tells users to restrict access to that file.
- Description and metadata are not part of the ID. The first received values are kept.
- Insert with `ON CONFLICT DO NOTHING`, so a retry adds nothing.
- Absent optional values are NULL, never 0. The Go getters return 0 for absent fields, so check the pointer or the oneof.

## Review focus

- No unredacted copy in any column, payload, envelope or error text.
- Integer and double values stay distinct from the wire to the CLI.
- Exemplar IDs sent as hexadecimal JSON survive unchanged.

## Steps

### 1. Make the receiver generic

- [ ] Add a JSON test with an exemplar that has hexadecimal IDs, decoded through the existing decoder with a metrics request. → verify: it fails, because `normalize` decodes hex only for `Span` and `Span.Link` (`internal/otlp/json.go:53`).
- [ ] Select ID fields by protobuf name (`trace_id`, `span_id`, `parent_span_id`) and bytes type. Leave `AnyValue.bytesValue` as base64.
- [ ] Turn `Receiver` into one internal generic function that takes the shared slots, a validator, a response builder and a save function. Export `Traces` and `Metrics` on top of it. → verify: every existing receiver test passes after changing only its constructor call.
- [ ] Return the names of unknown JSON fields from `normalize`, at most 20, and send them as a `partial_success` message with zero rejected records. → verify: an unknown field is reported and the export is stored.

### 2. Redact before storage

- [ ] Add tests that send a secret in a resource attribute, scope attribute, span attribute, nested map, event, link, status message and exemplar attribute. Search every stored column and payload for it. → verify: they fail.
- [ ] Add `internal/otlp/redact.go` with one function that edits the decoded message in place, as decided in D2. Walk nested maps and arrays. Use the placeholder described under Storage. Return the affected keys, never the values.
- [ ] Run it for traces and metrics before `save`. Add a `redacted VARCHAR[]` column to `spans` in migration 004. Add the evidence code `ValuesRedacted` when a returned row has redacted keys. → verify: the tests pass, and `gen_ai.usage.input_tokens` keeps its value.

### 3. Validate and store metrics

- [ ] Add round-trip tests for gauge, sum, histogram, exponential histogram and summary, with int and double points. → verify: they fail.
- [ ] Reject a point when its time is 0, a time or count is 2^63 or higher, histogram bucket counts do not match the bounds, or an exemplar ID has the wrong length. Reject a metric without a data type. Count each rejection. Values of NaN and infinity are valid.
- [ ] Take `*resource.Resource` in `resourceIdentity` (`internal/database/identity.go:19`), so all signals share it.
- [ ] Add `SaveMetrics` in `internal/database/metrics.go`. Write series and points in one transaction. Register `POST /v1/metrics` in `internal/server/server.go`. → verify: retrying an export adds no rows, a failed insert stores nothing, and a mixed export returns 200 with the right `rejected_data_points`.
- [ ] Add `retention_days` to `Settings` in `internal/config/config.go` and reject negative values. When it is above 0, `serve` deletes spans by end time and metric points by sample time at startup and every hour, then removes series without points. Log a failed cleanup and keep serving. → verify: with `0` or no key nothing is deleted, and with `1` only rows older than one day are gone.

### 4. Read metrics

- [ ] Add `metrics list`. One row per project, service, name, type, unit, temporality and monotonic flag, with series count, point count, gap count, exemplar count and first and last sample time. → verify: one name sent with two units gives two rows.
- [ ] Add `metrics points METRIC_NAME`, ordered by time, series ID and start time. Return identity, `series_id`, times, `gap`, `reset`, redacted keys, the resource and scope, and the point as OTLP JSON with hexadecimal IDs. → verify: `asInt` and `asDouble` stay different fields, and an unknown name returns zero rows with a completion record.
- [ ] Compute `reset` per series for monotonic cumulative sums and cumulative histograms. Use `start_time` when the start time moved forward, and `value_decrease` when the value or count dropped. Compare the first row of a page with the last stored point before it. → verify: the result is the same with `limit=1` and `limit=100`.
- [ ] Show `NO_RECORDED_VALUE` as `gap:true` with no value.
- [ ] Extend `attributes list` and `--attr` to metrics with the location `point`. Its `count` is the number of points for metrics.
- [ ] Add `HistoricalMetricCompletenessUnknown` to every metric completion record.

### 5. Verify and document

- [ ] Add an end-to-end test through the built binary: five shapes, a reset, a missing sample, a custom name and an exemplar. Restart, then read through the CLI.
- [ ] Follow the exemplar's trace ID with `traces get`. → verify: it resolves in its own project and returns 404 with another `--project`.
- [ ] Document the endpoint, exporter variables, limits, redaction list, D3 and D4 in `README.md`. Update the help texts that mention only traces.
- [ ] Run `go test ./...`, `go vet ./...` and `task check`. Tick only verified items.

## Done when

- All five shapes survive ingestion, restart and CLI output with equal field values.
- A search of every stored column, including payloads and envelopes, finds none of the planted secrets.
- A retried export leaves row counts unchanged.

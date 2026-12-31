# Ingestion map

Read on 2026-12-31 at commit a9d7b33. Nothing was built or run, so behaviour is derived from source. `$OTLP` is `/home/michael/go/pkg/mod/go.opentelemetry.io/proto/otlp@v1.12.0`, `$PJ` is `/home/michael/go/pkg/mod/google.golang.org/protobuf@v1.36.12/encoding/protojson`, and `otel.md` is `docs/otel/otel.md (verified against OpenTelemetry).md`.

## Purpose

`internal/otlp` turns one OTLP/HTTP trace export into an `ExportTraceServiceRequest`, validates it, passes it to a save callback, and acknowledges only after that callback returns nil (`internal/otlp/receiver.go:26-93`). It accepts Protobuf and JSON, plain or gzip. Only `POST /v1/traces` is mounted (`internal/server/server.go:39`). There is no metrics or logs route.

## Files

| File | Responsibility | Key symbols |
|---|---|---|
| `internal/otlp/doc.go` | Package comment; says "trace exports" | none |
| `internal/otlp/receiver.go` | HTTP handling, limits, concurrency, validation, response encoding | `Receiver` :27, `wireLimit`/`decodedLimit` :22-23, `respond` :41, `validID` :95, `valid` :99 |
| `internal/otlp/json.go` | OTLP JSON to protojson conversion | `decodeJSON` :18, `normalize` :36, `errJSON` :16 |
| `internal/server/server.go` | Route registration, Host check, server timeouts | `Handler` :23, `handler` :27, `Run` :55 |
| `internal/tests/otlp/receiver_test.go` | Receiver contract with a stub save | `TestExport` :97, `TestReject` :115, `TestOverload` :153, `TestCommitFailure` :185 |
| `internal/database/store.go` (adjacent) | Save callback target | `Save` :40, `marshalSpan` :73 |
| `internal/database/identity.go` (adjacent) | Promotes resource identity | `resourceIdentity` :19 |

## Data flow

1. `handler` rejects any Host other than `127.0.0.1:<port>` or `localhost:<port>` with 403 before routing (`server.go:44-47`).
2. It starts a span on a tracer provider with no exporters (`server.go:24,48,65`), so requests do not feed back into the store.
3. `Receiver` picks the response encoding: JSON for `application/json`, Protobuf for everything else (`receiver.go:30-40`).
4. It takes one of four slots without waiting. If none is free it returns 429 before reading the body (`receiver.go:53-59`).
5. It checks the media type and `Content-Encoding` (`receiver.go:60-64`).
6. It reads at most 4 MiB + 1 wire bytes. For gzip it then reads at most 16 MiB + 1 decompressed bytes (`receiver.go:65-81`).
7. It decodes, runs `valid`, then calls `save(r.Context(), &req)` (`receiver.go:82-90`).
8. `database.Save` writes the whole request in one transaction. It stores promoted columns plus a re-marshalled single-span envelope, with `ON CONFLICT (trace_id, span_id) DO NOTHING` (`store.go:40-82`, `internal/database/queries/insert.sql:1-3`).
9. The receiver returns 200 with an empty `ExportTraceServiceResponse` (`receiver.go:91`).

### Status mapping

| Condition | HTTP | `google.rpc` code | Source |
|---|---|---|---|
| No free slot | 429, `Retry-After: 1` | ResourceExhausted | `receiver.go:46-48,57` |
| Bad or repeated Content-Type, unsupported encoding | 415 | InvalidArgument | `receiver.go:61-62` |
| Wire or decompressed limit exceeded | 413 | ResourceExhausted | `receiver.go:66-68,76-78` |
| Read, gzip, decode or validation failure | 400 | InvalidArgument | `receiver.go:83-84` |
| Any save error | 503, `Retry-After: 1` | Unavailable | `receiver.go:87-88` |

Error bodies contain only `http.StatusText(code)` (`receiver.go:44`).

## Contracts and invariants

- **Commit before acknowledge.** A 200 means the transaction committed (`receiver.go:87-91`, `store.go:70`).
- **All or nothing.** One invalid span rejects the request, and nothing is saved. `partial_success` is never set.
- **Trace validation** (`receiver.go:99-118`): trace IDs are 16 nonzero bytes and span IDs 8 nonzero bytes, on spans and links. A parent is absent or valid. End is not before start. An empty request passes.
- **JSON rules** (`json.go:18-83`): valid UTF-8, exactly one JSON object, lowerCamelCase keys, numeric enums, hex IDs. Unknown keys are deleted. A known field sent in snake_case is an error.
- **Integer precision.** `UseNumber` keeps JSON numbers as text (`json.go:20`), so 64-bit values survive re-marshalling.
- **Server timeouts:** 5 s headers, 15 s read, 30 s write, 60 s idle (`server.go:69`).
- **Redaction: none.** A search for redact, sanitize, scrub and mask across `internal`, `main.go`, `README.md` and `docs/superpowers` found nothing. The README only warns that attributes can be sensitive (`README.md:125`).

### What is trace-specific

| Element | Coupling | Change for another signal |
|---|---|---|
| Media, encoding, size, gzip, slot and status logic | None | Reusable as is |
| `Receiver` save signature | `*ExportTraceServiceRequest` (`receiver.go:27`) | Type parameter or `proto.Message` |
| `decode` closure and `req` variable | Same type (`receiver.go:32,82`) | Allocate the signal's request type |
| Success response | `ExportTraceServiceResponse` (`receiver.go:42`) | Per-signal type. An empty response is zero Protobuf bytes or `{}` for every signal, so the type matters on the wire only once `partial_success` is set |
| `valid` | Walks spans (`receiver.go:99`) | Per-signal function |
| `decodeJSON` destination type | Same type (`json.go:18`) | `proto.Message`. The body already uses only `ProtoReflect` and `protojson` |
| `normalize` ID conversion | Two hard-coded message names (`json.go:53`) | Must be extended, see F-INGEST-1 |
| Slots | One channel per `Receiver` call (`receiver.go:28`) | Three receivers allow 12 concurrent exports unless a channel is shared |

### How `normalize` treats metrics and logs

It walks the message descriptor, so everything except ID conversion already works for any OTLP message:

- **Nested messages and oneofs** (`gauge`, `sum`, `histogram`, `exponentialHistogram`, `summary`, `positive`, `body`, `kvlistValue`) are found by JSON name and recursed into (`json.go:39,68-79`).
- **Enums** `aggregationTemporality` and `severityNumber` must be JSON numbers; names give 400 (`json.go:48-51`). Undefined numbers pass, because protojson accepts any 32-bit value (`$PJ/decode.go:510-513`).
- **`flags`** is `uint32`, not an enum, on data points and log records, so it passes through.
- **Doubles** pass through; protojson accepts `"NaN"`, `"Infinity"` and `"-Infinity"` strings (`$PJ/decode.go:429-446`).
- **`bytesValue`** stays base64, which is correct for `AnyValue`.
- **`traceId` and `spanId` on `Exemplar` and `LogRecord` are not converted.** They hit the `continue` at `json.go:53-54`. protojson then reads the hex text as base64 (`$PJ/decode.go:478-495`). Hex digits are all valid base64, so 32 characters become 24 wrong bytes and 16 become 12, with no error.
- **Unknown fields** are deleted without a count or report (`json.go:44`).

### Go bindings v1.12.0

`collector/metrics/v1`, `collector/logs/v1`, `metrics/v1` and `logs/v1` all exist in the module already required by `go.mod`. No profiles package exists.

Export messages:

- `ExportMetricsServiceRequest.resource_metrics`; response `partial_success{rejected_data_points, error_message}` (`$OTLP/collector/metrics/v1/metrics_service.pb.go:39-161`).
- `ExportLogsServiceRequest.resource_logs`; response `partial_success{rejected_log_records, error_message}` (`$OTLP/collector/logs/v1/logs_service.pb.go:39-161`).

Metrics (`$OTLP/metrics/v1/metrics.pb.go`):

| Message | Fields |
|---|---|
| `ResourceMetrics` :288 | `resource`, `scope_metrics`, `schema_url` |
| `ScopeMetrics` :358 | `scope`, `metrics`, `schema_url` |
| `Metric` :515 | `name`, `description`, `unit`, `metadata` (repeated KeyValue, :546), oneof `data`: `gauge`, `sum`, `histogram`, `exponential_histogram`, `summary` |
| `Gauge` :704 | `data_points` (NumberDataPoint) |
| `Sum` :752 | `data_points` (NumberDataPoint), `aggregation_temporality`, `is_monotonic` |
| `Histogram` :819 | `data_points`, `aggregation_temporality` |
| `ExponentialHistogram` :877 | `data_points`, `aggregation_temporality` |
| `Summary` :942 | `data_points` |
| `NumberDataPoint` :990 | `attributes`, `start_time_unix_nano`, `time_unix_nano`, oneof `value`: `as_double` or `as_int` (int64), `exemplars`, `flags` |
| `HistogramDataPoint` :1143 | `attributes`, `start_time_unix_nano`, `time_unix_nano`, `count` (uint64), optional `sum`/`min`/`max`, `bucket_counts` (uint64), `explicit_bounds`, `exemplars`, `flags` |
| `ExponentialHistogramDataPoint` :1327 | `attributes`, `start_time_unix_nano`, `time_unix_nano`, `count`, optional `sum`/`min`/`max`, `scale` (int32), `zero_count`, `zero_threshold`, `positive`, `negative`, `exemplars`, `flags` |
| `...Buckets` :1796 | `offset` (int32), `bucket_counts` (uint64) |
| `SummaryDataPoint` :1540 | `attributes`, `start_time_unix_nano`, `time_unix_nano`, `count`, `sum` (not optional), `quantile_values[]{quantile, value}`, `flags` |
| `Exemplar` :1663 | `filtered_attributes`, `time_unix_nano`, oneof `value`: `as_double` or `as_int`, `span_id`, `trace_id` |

- Data point flags: bit 1 is `NO_RECORDED_VALUE_MASK` (:167). Test it with a bitwise AND.
- Temporality: 0 unspecified, 1 delta, 2 cumulative (:47-108).
- **Getter trap.** `GetAsDouble`, `GetAsInt` and `HistogramDataPoint.GetSum` return 0 when the value is absent (:1085-1101, :1274-1279). Check the oneof or pointer to keep a gap distinct from zero.

Logs (`$OTLP/logs/v1/logs.pb.go`):

| Message | Fields |
|---|---|
| `ResourceLogs` :272 | `resource`, `scope_logs`, `schema_url` |
| `ScopeLogs` :342 | `scope`, `log_records`, `schema_url` |
| `LogRecord` :414 | `time_unix_nano`, `observed_time_unix_nano`, `severity_number`, `severity_text`, `body` (AnyValue), `attributes`, `dropped_attributes_count`, `flags`, `trace_id`, `span_id`, `event_name` (:495) |

- Severity runs from 0 (unspecified) to 24; FATAL is 21-24 (:44-68). The trace-flags mask is 255 (:170).
- There is no log ID field, so the store must generate one.
- The binding comments say receivers SHOULD treat a log with an absent, all-zero or wrong-length ID as having no trace or span (:458-482).

Shared: `Resource` has `attributes`, `dropped_attributes_count` and `entity_refs` (`$OTLP/resource/v1/resource.pb.go:40-57`). `InstrumentationScope` has `name`, `version`, `attributes` and `dropped_attributes_count` (`$OTLP/common/v1/common.pb.go:416-432`).

Every `bytes` field in these packages:

| Field | JSON encoding | Converted today |
|---|---|---|
| `Span.trace_id`, `span_id`, `parent_span_id` | hex | yes |
| `Span.Link.trace_id`, `span_id` | hex | yes |
| `Exemplar.trace_id`, `span_id` | hex | **no** |
| `LogRecord.trace_id`, `span_id` | hex | **no** |
| `AnyValue.bytes_value` | base64 | correctly left alone |

## Tests that pin this behaviour

- `TestExport` (`receiver_test.go:97`): both formats across no encoding, identity and gzip; mixed-case hex; exact nanoseconds; base64 attribute bytes; an ignored unknown field.
- `TestReject` (`receiver_test.go:115`): 16 cases with zero saves, including a batch mixing valid and invalid spans, trailing JSON, enum names, snake_case, a truncated gzip trailer, and both size limits.
- `TestOverload` (`receiver_test.go:153`): the fifth concurrent request gets 429 without a body read. It pins a capacity of 4 for one receiver.
- `TestCommitFailure` (`receiver_test.go:185`): no response before save returns; 503 without the error text.
- `TestHost` and `TestIsolatedInstrumentation` (`internal/tests/server/server_test.go:34,61`): 403 for foreign hosts, and no self-export.
- `TestServeSDK` (`internal/tests/cli/serve_test.go`): a real Go SDK gzip export survives a restart.

Not covered: invalid UTF-8 in Protobuf, body read timeouts, unknown-field reporting, or any metrics or logs payload.

## What sections 2-6 will touch

**Section 2 (query contract).** No receiver change is needed. Fields the receiver drops never reach storage, so completion evidence cannot report them (F-INGEST-8).

**Section 3 (metrics).**
- Seams: make `Receiver` and `decodeJSON` generic, supply a decoder type, validator and response per signal, and mount `POST /v1/metrics` beside `server.go:39`.
- Reusable as is: media, gzip, limits, slots, status mapping and the descriptor walk.
- Blocks: F-INGEST-1, no redaction step, and no metrics tables. `resourceIdentity` takes `*trace.ResourceSpans` (`identity.go:19`) but only reads the resource, so it can take `*resource.Resource`.
- Redaction seam: between `valid` and `save` (`receiver.go:83-87`), mutating the decoded message. That is before identity promotion and payload marshalling (`store.go:53-56`), so it covers both copies.
- Validation to define: the bindings require `bucket_counts` to be one longer than `explicit_bounds`, or both empty (`metrics.pb.go:1176-1201`). A metric with no `data` also needs a rule.
- Tests: the metrics SDK and `otlpmetrichttp` are not in `go.mod`. No extracted `otlpmetrichttp` was found in the module cache. Hand-built Protobuf and JSON fixtures avoid the new dependency.

**Section 4 (catalog versus observed).** The receiver has no name allowlist, so custom and future names need no receiver change. Keep catalog lookup out of `valid`.

**Section 5 (logs).**
- Seams: the same generic receiver plus `POST /v1/logs`.
- Blocks: F-INGEST-1, F-INGEST-6, and generated log IDs.
- `valid` must not be copied, since logs without IDs are legitimate. Clear wrong-length or zero IDs instead of rejecting them. Non-hex JSON text currently fails in `hex.DecodeString` (`json.go:63-66`), so decide whether logs clear that too.

**Section 6 (comparisons and skill).** No direct change. Rejected or dropped data is neither counted nor logged, so a comparison cannot tell missing traffic from rejected exports.

## Findings

F-INGEST-1 and F-INGEST-6 are latent: they apply once metrics or logs are mounted.

**F-INGEST-1 (high, latent). JSON exemplar and log IDs would be silently corrupted.** `internal/otlp/json.go:53`. A log with a 32-digit hex `traceId` decodes to 24 unrelated bytes. If wrong-length IDs are treated as absent, every JSON log loses its trace link and still gets a 200. With trace-style validation, every such export gets a 400.
Fix: select ID fields by proto name (`trace_id`, `span_id`, `parent_span_id`) instead of message name, and test both messages.

**F-INGEST-2 (medium). One bad span discards the whole batch.** `internal/otlp/receiver.go:83,99-118`, pinned by `receiver_test.go:126`. One zero span ID, invalid link or reversed time returns a non-retryable 400, and valid spans from the same export are lost. `otel.md:42,59` calls for `partial_success`.
Fix: filter invalid items, save the rest, and return the rejected count, or record the strict behaviour as a decision.

**F-INGEST-3 (medium). Nothing is redacted before storage.** `internal/otlp/receiver.go:87`, `internal/database/store.go:56-63`. Credentials in attributes or span names are written verbatim. Section 3 requires redaction before any copy persists, and `otel.md:49` lists default targets. Rows already stored would stay unredacted.
Fix: add one shared redaction pass between validation and save.

**F-INGEST-4 (medium). Invalid UTF-8 rejects the whole export.** `internal/otlp/receiver.go:33,83`, `internal/otlp/json.go:22`. Go's `proto.Unmarshal` returns an error for invalid UTF-8 in a string field, so one truncated multibyte attribute gives a 400 for the batch. `otel.md:48` calls for U+FFFD replacement. `proto.UnmarshalOptions` in v1.36.12 has no option to allow it.
Fix: decide explicitly. JSON is simple with `bytes.ToValidUTF8`; Protobuf needs a wire-level pass.

**F-INGEST-5 (medium). Save errors are discarded and always marked retryable.** `internal/otlp/receiver.go:87-90`. The error is neither logged nor returned to the server. A permanent failure, such as a constraint violation, gets 503 with `Retry-After: 1`, so exporters resend a batch that cannot succeed and the operator sees no cause.
Fix: log the error to stderr without payload data, and return a non-retryable status for permanent errors.

**F-INGEST-6 (medium, latent). Retries would duplicate metrics and logs.** Spans are protected by their primary key (`insert.sql:3`). If a commit succeeds but the client never receives the 200, it resends. Metric points and logs have no equivalent key, so counts and sums inflate.
Fix: define a dedup key per signal before creating tables, such as series identity plus times for points and a content hash for logs. Identical log records then need an explicit rule.

**F-INGEST-7 (low). An interrupted upload is reported as permanent bad data.** `internal/otlp/receiver.go:65,83`. A body read error, including the 15 s read timeout, returns 400. If the client receives it, the exporter drops a batch that was valid. `otel.md:42` lists 408 as retryable.
Fix: return 408 for read timeouts, and keep 400 for gzip and decode errors.

**F-INGEST-8 (low). Unknown fields are lost without a trace.** `internal/otlp/json.go:44`, `internal/database/store.go:73-82`. JSON unknown fields are deleted. Protobuf unknown fields survive inside a span but are lost at the `ResourceSpans` and `ScopeSpans` levels, because `marshalSpan` rebuilds those wrappers. Section 3 requires reporting unsupported fields.
Fix: count dropped fields during `normalize`, check `GetUnknown()` for Protobuf, and store an omissions value.

**F-INGEST-9 (low). Duplicate JSON keys lose data.** `internal/otlp/json.go:21-22`. Decoding into a map keeps the last value, so a body with two `resourceSpans` keys saves only the second and returns 200. protojson's duplicate check never sees the first. Not executed.
Fix: reject duplicate keys, or document the behaviour.

**F-INGEST-10 (low). The uncompressed limit is 4 MiB, not 16.** `internal/otlp/receiver.go:22,65-69`. The wire limit also covers identity bodies, so a 5 MiB uncompressed export gets a non-retryable 413 although it would be accepted gzipped. `otel.md:47` cites 64 MiB as the recommended default. The README documents the current limits (`README.md:41`).
Fix: choose limits per signal in the section 3 plan, and size them together with total concurrency.

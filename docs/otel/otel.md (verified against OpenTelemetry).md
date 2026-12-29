# OTel store rules

Source: `docs/qa/features/02-04`, `qa/risks/02`. Store = DuckDB (`features/otel`). Built in full in this order: standard, then test, then advanced (no MVP). Reference: C# `lakehouse-debug` skill.

> **Verification status (2026-12-05).** Every catalog entry below has been checked against the OpenTelemetry Rust crates, the OpenTelemetry specification, OTLP and the semantic conventions. The baseline versions are listed in [Verification baseline](#verification-baseline). `unconfirmed` has been replaced by a concrete status, defined in [Status legend](#status-legend). The full standard catalog (31 events, 44 span types, 505 metrics, plus deprecated aliases) is in the appendix `otel-semconv-catalog.md`.

## Verification baseline

| Component | Version checked | Notes |
|---|---|---|
| `opentelemetry`, `opentelemetry_sdk`, `opentelemetry-otlp`, `opentelemetry-proto`, `opentelemetry-appender-tracing`, `opentelemetry-semantic-conventions` | **0.33.1** (released 2026-10-08) ([crates.io](https://crates.io/crates/opentelemetry)) | Logs API/SDK/OTLP exporter, the tracing appender and Metrics API/SDK/OTLP exporter are **Stable**. Traces API/SDK/OTLP exporter are **Beta**. Context and propagators are Beta. Baggage is RC ([opentelemetry-rust README](https://github.com/open-telemetry/opentelemetry-rust/blob/main/README.md)). |
| `tracing-opentelemetry` (spans bridge, maintained by tokio-rs) | 0.34.0 ([crates.io](https://crates.io/crates/tracing-opentelemetry)) | Not maintained by OTel. It bridges `tracing` spans into OTel spans. |
| Semantic conventions bundled in the Rust crate | **v1.42.0** ([semconv crate CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-semantic-conventions/CHANGELOG.md)) | 3 releases behind upstream. |
| Semantic conventions (upstream) | **v1.45.0** + main @ 2026-12-04 ([CHANGELOG](https://github.com/open-telemetry/semantic-conventions/blob/main/CHANGELOG.md)) | GenAI and client-side namespaces moved to separate registries ([naming.md](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/naming.md)). |
| OTLP protocol / proto | **1.12.0** (2026-12-04) ([proto CHANGELOG](https://github.com/open-telemetry/opentelemetry-proto/blob/main/CHANGELOG.md)) | `opentelemetry-proto` 0.33.1 is generated from **v1.10.0** ([crate CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-proto/CHANGELOG.md)). See [Receiver gaps in the Rust crates](#receiver-gaps-in-the-rust-crates). |
| OTel specification | v1.63.0 (2026-11-23) ([CHANGELOG](https://github.com/open-telemetry/opentelemetry-specification/blob/main/CHANGELOG.md)) | Logs data model is Stable. Profiles is Alpha. Entities are Development. |

### What "supported by OpenTelemetry" means

OpenTelemetry does not keep an allow-list of event or metric names. Any name that follows the naming rules is valid OTLP and is carried end to end. A catalog entry is therefore "supported" when:

1. its signal shape exists in the OTel data model: log severity, `event_name`, instrument kind and unit, and
2. the Rust crates can emit it, and
3. it follows the semantic-convention naming and unit rules.

Where an OTel convention already exists, it MUST be used instead of a custom name. The semconv rules for custom names are: prefix with an application namespace (`lake.` is fine); never reuse an existing semconv namespace as the prefix; never start an attribute with `otel.`, which is reserved for the specification ([naming.md](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/naming.md)). Event names MUST NOT contain dynamic values ([events.md](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/events.md)). `lake.otel.*` is allowed, because the reservation only covers names that start with `otel.`.

### Status legend

| Status | Meaning |
|---|---|
| `semconv-stable` / `semconv-rc` / `semconv-dev` | Defined by OTel semantic conventions at that stability. Use the exact name, unit and required attributes. |
| `confirmed-custom` | Not defined by OTel. The shape is fully supported, the name follows the rules, and Rust 0.33.1 can emit it. Implement it as-is. |
| `confirmed-custom (fix)` | Supported once the listed fix is applied. Do not implement it as currently written. |
| `confirmed-custom (rust-gap)` | OTel supports it, but the default Rust path (`tracing` plus the appender) cannot produce it. Needs the noted workaround. |

## Process model
- `otel serve` is the only long-lived mode. It runs as a host process (only PG is containerised) and is the only process that opens DuckDB read-write. It runs the OTLP receiver (gRPC 4317 / HTTP 4318), ingest, retention by age and size (warning at 80% of the size limit) and scheduled prune. A manual prune command is still to be designed.
- CLI queries go through the daemon's local socket. If the daemon is down, the CLI opens the file read-only under the `otel.lock` flock. The CLI never writes to DuckDB. Socket path, transport and auth: still open.
- The daemon's own `tracing` output goes to OTLP at the daemon. If the daemon is down, it goes to a local spool that is replayed on the next start.
- **Added (OTLP compliance):** the receiver MUST accept OTLP/gRPC and OTLP/HTTP. Over HTTP it MUST accept both `application/x-protobuf` and `application/json` (`POST /v1/traces`, `/v1/metrics`, `/v1/logs`). It MUST support `none` and `gzip` compression ([OTLP spec](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)). Also accept `zstd`, because the Rust exporter ships a `zstd-http` feature ([otlp CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-otlp/CHANGELOG.md)). Profiles use `/v1development/profiles` together with the `OTLP-Profiles-Development-Version` header or gRPC metadata ([OTLP spec](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)).
- **Added (responses):** full success leaves `partial_success` unset. When some records are dropped, return success with `partial_success.rejected_spans|rejected_data_points|rejected_log_records|rejected_profiles` and an `error_message`. Permanent bad data gets HTTP 400 or gRPC `INVALID_ARGUMENT` and must not be retried. Overload gets 429 or 503 (gRPC `UNAVAILABLE`/`RESOURCE_EXHAUSTED`) with `Retry-After`/`RetryInfo`. Clients retry 408, 429, 502, 503 and 504; 408 was made retryable in OTLP 1.12 ([OTLP spec](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md), [proto CHANGELOG](https://github.com/open-telemetry/opentelemetry-proto/blob/main/CHANGELOG.md)). The Rust exporter retries 429/502/503/504 by default (3 retries) and honours `Retry-After` and `RetryInfo` ([otlp CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-otlp/CHANGELOG.md)).
- **Added (duplicates):** OTLP has no exactly-once delivery, so retries can deliver duplicates ([OTLP spec, Known Limitations](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)). Spans: deduplicate on (`trace_id`, `span_id`). Logs, which have no natural key: deduplicate on a content hash, or accept duplicates and document that.

## Security
- Bind to `127.0.0.1` only. Non-loopback binding needs explicit config. Enforce payload size limits. Apply attribute redaction at ingest (configurable).
- **Added (size limits):** OTLP 1.11 made a request size limit mandatory. 64 MiB is the recommended default for both the decompressed and the compressed body. Requests over the limit get HTTP 413 or gRPC `RESOURCE_EXHAUSTED` (non-retryable) ([OTLP spec](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)). Enforce the limit after decompression as well, to stop gzip bombs.
- **Added (UTF-8):** replace invalid UTF-8 in string fields with U+FFFD instead of rejecting the batch ([OTLP spec, UTF-8 handling](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)).
- **Added (redaction targets):** redact or allow-list these by default: `db.query.text`, `process.command_args`, `http.request.header.*`, `url.full`/`url.query`, `user.*`/`enduser.*`, `gen_ai.input.messages`/`gen_ai.output.messages`, and log `body`.

## Query contract (`otel logs|trace|metr`)
- Read-only. `--ai` = deterministic NDJSON. Never initialise, migrate or write. Metrics require `--ai`.
- Window: `--last` or `--since/--until`, plus `-n`. Cursor via `--cur` with the exact `since/until` that was returned (`--last` conflicts with `--cur`). `logs corr` needs an explicit window.
- `--err` xor `--sev <min>`. **Changed:** `--sev` takes `TRACE|DEBUG|INFO|WARN|ERROR|FATAL`. FATAL (SeverityNumber 21–24) is a first-class OTel severity ([logs data model](https://opentelemetry.io/docs/specs/otel/logs/data-model/)), and external senders will use it. Filter on `severity_number`, not on `severity_text`, which is free-form. Records with `SEVERITY_NUMBER_UNSPECIFIED` (0) are valid ([proto CHANGELOG 1.10](https://github.com/open-telemetry/opentelemetry-proto/blob/main/CHANGELOG.md)) and only match when no severity filter is set. `--err` = `severity_number >= 17`, OR span status `ERROR`, OR an `exception` event/record exists.
- A span filter requires a trace filter (flags to register: `--span-id`, `--trace-id`).
- Compact log row: `log_id, event_time, trace_id, span_id, severity, event_name, body, error_code, operation`. **Added:** `severity_number`, `observed_time` (`event_time` = `time_unix_nano`; when that is 0, fall back to `observed_time_unix_nano`), `service_name`. Compact trace row: `trace_id, latest_start, observed_span_count, has_error`. **Added:** `root_span_name`, `root_service_name`, `duration` (root end − root start, when the root is present), `has_missing_parent`. `logs show` returns the full record (attributes_json, resource, instrumentation_scope, omissions).
- Fixed FTS index over operation names and error-origin file/member text. **Added:** for error-origin text, index both current and legacy code attributes: `code.file.path`, `code.function.name`, `code.line.number` (current) and `code.filepath`, `code.namespace`, `code.lineno` (legacy, still emitted by the Rust tracing appender, see [Rust emission notes](#rust-emission-notes)). Also index `exception.type`, `exception.message` and `exception.stacktrace`.
- NDJSON ends with a completion record: `next_cursor, since, until`, config source, truncation, evidence flags.
- IDs: `log_id` 32 hex (store-generated; **OTel log records have no ID**), `trace_id` 32 hex, `span_id` 16 hex. **Changed:** "nonzero" applies only *when present*. Log records may legitimately have no trace context (empty or all-zero `trace_id`/`span_id`) and MUST still be accepted and stored with NULL. A span with an all-zero `trace_id` or `span_id` is invalid and is rejected via `partial_success`.
- No NDJSON schema versioning in dev. `insta` snapshots catch unintended changes.

## Logs catalog (`docs/designs/otel/otel-logs-catalog.md`)
Comprehensive by intent for the future OTLP receiver. **Verified against OTel on 2026-12-05.** All entries are OTel log-based events, meaning a LogRecord with `event_name` set ([events.md](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/events.md)). None of them duplicates a semantic convention, so they stay `lake.*`.

| Event name | Severity | Scope | Summary | OTel support status | Recommended OTel attributes |
|---|---|---|---|---|---|
| `lake.db.busy_retry` | Warn | Db | Retryable database lock/busy contention encountered | confirmed-custom | `db.system.name` (`duckdb` is not in the enum: use `other_sql`; `postgresql` for PG), `db.operation.name`, `error.type`, `db.response.status_code`, `lake.db.retry.attempt` |
| `lake.db.query_slow` | Warn | Db | Database operation exceeded latency threshold | confirmed-custom | `db.system.name`, `db.query.summary` (not raw `db.query.text`), `db.operation.name`, `lake.db.duration_s`, `lake.db.threshold_s`. Keep it in addition to the stable `db.client.operation.duration` histogram and the `db.client.operation` span. |
| `lake.db.cleanup_failed` | Warn | Db | Database connection close or rollback failed during cleanup | confirmed-custom | `error.type`, `exception.type`, `exception.message` |
| `lake.tc.check_completed` | Info | Tc | Toolchain rule check pass completed | confirmed-custom | `lake.tc.rule_count`, `lake.tc.violation_count`, `lake.tc.duration_s` |
| `lake.tc.hook_blocked` | Warn | Tc | Agent tool action blocked by lake tc hook (exit 2) | confirmed-custom | `process.exit.code`=2, `lake.tc.rule.id`, `gen_ai.tool.name` when the blocked action is an agent tool call |
| `lake.tc.proc_spawned` | Debug | Tc | Approved scanner or LSP worker process started | confirmed-custom | `process.pid`, `process.executable.name`, `process.command_args` (redact) |
| `lake.tc.proc_timeout_killed` | Error | Tc | Subprocess exceeded timeout and process group was terminated | confirmed-custom | `process.pid`, `process.executable.name`, `error.type`=`timeout`, `lake.tc.timeout_s` |
| `lake.tc.proc_reap_failed` | Warn | Tc | Child process or temp resource cleanup failed | confirmed-custom | `process.pid`, `error.type`, `exception.message` |
| `lake.tc.lsp_idle_shutdown` | Info | Tc | Idle persistent LSP/scanner worker shut down gracefully | confirmed-custom | `process.pid`, `process.executable.name`, `lake.tc.idle_s` |
| `lake.pm.project_registered` | Info | Pm | Project registered in local metadata store | confirmed-custom | `lake.pm.project.id`, `service.name`/`service.namespace` mapping (see [Project mapping](#project-mapping-otlp-to-pm)) |
| `lake.otel.ingest_partial_reject` | Warn | Otel | Malformed OTLP records quarantined during batch ingest | confirmed-custom | `lake.otel.signal` (`traces`/`logs`/`metrics`/`profiles`), `lake.otel.rejected_count`, `error.type`, `service.name` of the sender. The same count MUST be returned in OTLP `partial_success`. |
| `lake.otel.retention_pruned` | Info | Otel | Expired hot log partitions pruned or exported to archive | confirmed-custom | `lake.otel.signal`, `lake.otel.pruned_count`, `lake.otel.pruned_bytes`, `lake.otel.retention.reason` (`age`/`size`/`manual`) |
| `lake.config.updated` | Info | Config | Configuration value updated | confirmed-custom | `lake.config.key`. Never log the value unless it is allow-listed. |
| `lake.cli.panic_hook` | Fatal | Cli | Unhandled panic caught by reserved panic hook (exit 101) | **confirmed-custom (rust-gap)**: FATAL exists in OTel (21–24), but `tracing` has no FATAL level, so the appender caps at ERROR (17). Emit via the OTel Logs Bridge API directly, then force-flush before exit. | `exception.type` (panic payload type), `exception.message`, `exception.stacktrace` (from `std::backtrace`), `code.file.path`, `code.line.number`, `process.exit.code`=101 |

### Logs catalog: missing entries

These cover behaviour already described in this document that had no event yet. All are `confirmed-custom`.

| Event name | Severity | Scope | Summary |
|---|---|---|---|
| `lake.otel.daemon_started` | Info | Otel | `otel serve` started: bind address, ports, transports, store path, retention config |
| `lake.otel.daemon_stopped` | Info | Otel | Graceful shutdown completed: flushed and spool-drained counts |
| `lake.otel.non_loopback_bind` | Warn | Otel | Receiver bound to a non-loopback address via explicit config |
| `lake.otel.request_rejected` | Warn | Otel | Whole OTLP request rejected (400 decode error, 413 too large, 415 unsupported content type or encoding) |
| `lake.otel.throttled` | Warn | Otel | Request refused with 429/503 or `UNAVAILABLE` because of backpressure; includes `retry_after_s` |
| `lake.otel.store_size_warning` | Warn | Otel | Store passed 80% of its size limit |
| `lake.otel.store_size_exceeded` | Error | Otel | Store reached its size limit; forced prune or ingest refusal |
| `lake.otel.spool_written` | Warn | Otel | Daemon down; own telemetry was diverted to the local spool |
| `lake.otel.spool_replayed` | Info | Otel | Spool replayed on start: record and byte counts |
| `lake.otel.spool_overflow` | Error | Otel | Spool limit reached; oldest records dropped |
| `lake.otel.readonly_fallback` | Info | Otel | CLI opened DuckDB read-only under `otel.lock` because the daemon socket was unavailable |
| `lake.otel.lock_contended` | Warn | Otel | `otel.lock` flock could not be acquired within the timeout |
| `lake.otel.redaction_applied` | Debug | Otel | Attributes redacted at ingest (count per rule; never the values) |
| `lake.otel.unknown_project` | Warn | Otel | OTLP data arrived whose resource does not map to a registered project |
| `lake.otel.unknown_profiles_version` | Warn | Otel | Profiles request with an unsupported `OTLP-Profiles-Development-Version` |
| `lake.otel.migration_applied` | Info | Otel | DuckDB schema migration applied by the daemon |
| `lake.otel.checkpoint_completed` | Debug | Otel | DuckDB checkpoint or compaction completed |
| `lake.otel.fts_reindexed` | Info | Otel | FTS index rebuilt |
| `lake.pm.project_unregistered` | Info | Pm | Project removed; its telemetry was retained or pruned per policy |
| `lake.cli.command_failed` | Error | Cli | CLI command exited non-zero; includes `process.exit.code` and `error.type` |
| `exception` (**semconv-stable**) | Error | any | Use the standard event name for every caught error that is worth recording, rather than a custom name ([exceptions-logs](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/exceptions/exceptions-logs.md)) |

## Metrics catalog (`docs/designs/otel/otel-metrics-catalog.md`)
Comprehensive by intent for the future OTLP receiver. **Verified against OTel on 2026-12-05.** Rules applied: durations MUST use `s`; counters of countable things are pluralized; UpDownCounters are not pluralized; units never appear in the name; never use `_total` ([semconv metrics naming](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/naming.md), [semconv units](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/metrics.md)).

| Name | Kind | Unit | Description | OTel support status |
|---|---|---|---|---|
| `db.client.operation.duration` | Histogram | `s` | Duration of database queries and writes | **semconv-stable**. `db.system.name` is required (`other_sql` for DuckDB, `postgresql` for PG). Recommended: `db.operation.name`, `db.collection.name`, `error.type`, `db.response.status_code` ([db metrics model](https://github.com/open-telemetry/semantic-conventions/blob/main/model/db/metrics.yaml)). Rust: `f64_histogram` with the seconds boundaries below. |
| `lake.db.busy_retries` | Counter | `{retry}` | Total retries triggered by DB_BUSY or DB_OVERLOAD | confirmed-custom. Add `db.system.name` and `error.type`. Rust: `u64_counter`. |
| `lake.tc.subprocess.active` | UpDownCounter | `{process}` | Currently running external scanners and LSP helpers | confirmed-custom. Not pluralized, which is correct. Add `process.executable.name`. Rust: `i64_up_down_counter`. |
| `lake.tc.subprocess.duration` | Histogram | ~~`ms`~~ **`s`** | Execution duration of external toolchain invocations | **confirmed-custom (fix)**: unit must be `s`. Add `process.executable.name` and `error.type`. |
| `lake.tc.violations` | Counter | `{violation}` | Rule violations detected by lake tc | confirmed-custom. Add `lake.tc.rule.id` (keep it low-cardinality). |
| `lake.otel.ingest.records` | Counter | `{record}` | Accepted OTLP spans, logs, and metric points | confirmed-custom. **Required attribute `lake.otel.signal`**, because the unit mixes three kinds of item. OTel's own self-metrics use per-signal units (`{span}`, `{log_record}`, `{data_point}`) ([otel metrics model](https://github.com/open-telemetry/semantic-conventions/blob/main/model/otel/metrics.yaml)). Also add `lake.otel.transport` (`grpc`/`http`) and `lake.otel.encoding` (`protobuf`/`json`). |
| `lake.otel.ingest.rejected` | Counter | `{record}` | Malformed OTLP records quarantined at ingest | confirmed-custom. Add `lake.otel.signal` and `error.type`. |
| `lake.otel.flush.duration` | Histogram | ~~`ms`~~ **`s`** | DuckDB Appender batch flush duration | **confirmed-custom (fix)**: unit must be `s`. |
| ~~`lake.otel.spool.backlog_bytes`~~ **`lake.otel.spool.usage`** | ~~Gauge~~ **UpDownCounter (async)** | `By` | Unflushed local OTLP spool size on disk | **confirmed-custom (fix)**: no units in the name; sizes are additive, so use (Observable)UpDownCounter, not Gauge (compare `system.filesystem.usage`). |
| ~~`lake.otel.store.bytes`~~ **`lake.otel.store.usage`** | ~~Gauge~~ **UpDownCounter (async)** | `By` | Total DuckDB OTel store size (used blocks) | **confirmed-custom (fix)**: same reasons; pair it with `.limit` and `.utilization` below, which drive the 80% warning. |
| `lake.cli.command.duration` | Histogram | ~~`ms`~~ **`s`** | End-to-end CLI command execution duration | **confirmed-custom (fix)**: unit must be `s`. Add `lake.cli.command` (low-cardinality subcommand name) and `process.exit.code`. Also emit the `cli.execute` span (semconv-dev): span name = `process.executable.name`, plus `process.pid` and `process.exit.code`; status is ERROR when the exit code is not 0. |

**Histogram boundaries (Rust).** The Rust SDK's default explicit buckets are `[0, 5, 10, 25, 50, 75, 100, 250, 500, 750, 1000, 2500, 5000, 7500, 10000]`, which are designed for milliseconds ([sdk pipeline.rs](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-sdk/src/metrics/pipeline.rs)). Every `s` histogram MUST call `.with_boundaries(...)` with the semconv seconds progression, `[0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 600, 1800, 3600, …]` ([semconv metrics.md](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/metrics.md)), or use `Base2ExponentialHistogram` via a View.

### Metrics catalog: missing entries

| Name | Kind | Unit | Description | OTel support status |
|---|---|---|---|---|
| `http.server.request.duration` | Histogram | `s` | OTLP/HTTP receiver request duration (`/v1/*`) | **semconv-stable**. Use instead of a custom receiver latency metric. Attributes: `http.request.method`, `http.route`, `http.response.status_code`, `error.type`. |
| `http.server.request.body.size` | Histogram | `By` | OTLP/HTTP request payload size (compressed) | semconv-dev |
| `http.server.active_requests` | UpDownCounter | `{request}` | In-flight OTLP/HTTP requests | semconv-dev |
| `rpc.server.call.duration` | Histogram | `s` | OTLP/gRPC `Export` call duration | **semconv-stable**. Attributes: `rpc.system.name`=`grpc`, `rpc.method`, `rpc.status_code` (renamed from `rpc.response.status_code` in v1.45) |
| `lake.otel.ingest.payload.size` | Histogram | `By` | Decompressed OTLP payload size | confirmed-custom |
| `lake.otel.ingest.lag` | Histogram | `s` | Commit time minus `observed_time` (or end time for spans) | confirmed-custom |
| `lake.otel.ingest.throttled` | Counter | `{request}` | Requests refused with 429/503 or `UNAVAILABLE` | confirmed-custom |
| `lake.otel.ingest.requests.rejected` | Counter | `{request}` | Whole requests rejected (400/413/415), by `error.type` | confirmed-custom |
| `lake.otel.ingest.duplicates` | Counter | `{record}` | Duplicate spans dropped on (`trace_id`, `span_id`) | confirmed-custom |
| `lake.otel.ingest.queue.size` | UpDownCounter | `{record}` | Records buffered before the Appender flush | confirmed-custom (mirrors `otel.sdk.processor.*.queue.size`) |
| `lake.otel.ingest.queue.capacity` | UpDownCounter | `{record}` | Configured buffer capacity | confirmed-custom |
| `lake.otel.redactions` | Counter | `{attribute}` | Attributes redacted at ingest, by rule | confirmed-custom |
| `lake.otel.store.limit` | UpDownCounter (async) | `By` | Configured size limit | confirmed-custom (semconv `*.limit` pattern) |
| `lake.otel.store.utilization` | Gauge (async) | `1` | usage ÷ limit, ratio 0–1; the 80% warning threshold is 0.8 | confirmed-custom (semconv `*.utilization` pattern) |
| `lake.otel.store.records` | UpDownCounter (async) | `{record}` | Stored records by `lake.otel.signal` | confirmed-custom |
| `lake.otel.store.oldest_record.age` | Gauge (async) | `s` | Age of the oldest retained record, by signal | confirmed-custom |
| `lake.otel.retention.pruned` | Counter | `{record}` | Records pruned, by `lake.otel.signal` and `lake.otel.retention.reason` | confirmed-custom |
| `lake.otel.retention.duration` | Histogram | `s` | Prune run duration | confirmed-custom |
| `lake.otel.spool.replayed` | Counter | `{record}` | Records replayed from the spool | confirmed-custom |
| `lake.otel.spool.dropped` | Counter | `{record}` | Records dropped because of spool overflow | confirmed-custom |
| `lake.otel.query.duration` | Histogram | `s` | CLI query duration via socket or read-only file, by `lake.otel.query.kind` (`logs`/`trace`/`metr`) and `lake.otel.query.path` (`socket`/`readonly`) | confirmed-custom |
| `lake.otel.socket.connection.count` | UpDownCounter | `{connection}` | Open local query-socket connections | confirmed-custom |
| `lake.otel.checkpoint.duration` | Histogram | `s` | DuckDB checkpoint duration | confirmed-custom |
| `db.client.connection.count` | UpDownCounter | `{connection}` | PG pool connections by `db.client.connection.state` | semconv-dev |
| `db.client.connection.wait_time` | Histogram | `s` | Time to obtain a PG pool connection | semconv-dev |
| `db.client.connection.timeouts` | Counter | `{timeout}` | PG pool acquisition timeouts | semconv-dev |
| `db.client.connection.limit` | UpDownCounter | `{connection}` | Max PG pool size (renamed from `.max` in v1.45) | semconv-dev |
| `process.cpu.time` | Counter | `s` | Daemon CPU time | semconv-rc |
| `process.memory.usage` | UpDownCounter | `By` | Daemon resident memory | semconv-rc |
| `process.uptime` | Gauge | `s` | Daemon uptime | semconv-rc |
| `process.thread.count` | UpDownCounter | `{thread}` | Daemon threads | semconv-rc |
| `process.unix.file_descriptor.count` | UpDownCounter | `{file_descriptor}` | Daemon open FDs | semconv-rc |
| `otel.sdk.log.created`, `otel.sdk.processor.log.processed`, `otel.sdk.processor.span.processed`, `otel.sdk.processor.log.queue.capacity` | Counter / UpDownCounter | `{log_record}`/`{span}` | Daemon's own OTel SDK pipeline health | semconv-dev. **Rust 0.33 emits these** behind `experimental_metrics_bound_instruments` ([sdk CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-sdk/CHANGELOG.md)). The full `otel.sdk.*` set (17 metrics) is in the appendix. |

## Rust emission notes

- **Event name from `tracing`:** the appender calls `set_event_name(metadata.name())` ([layer.rs](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-appender-tracing/src/layer.rs)). By default the name is `event src/file.rs:LINE`, so every catalog event MUST be written as `tracing::warn!(name: "lake.db.busy_retry", ...)`. Enforce this in a lint or test: a bare `warn!` produces a high-cardinality, non-semconv event name.
- **Severity mapping:** TRACE→1, DEBUG→5, INFO→9, WARN→13, ERROR→17. There is no FATAL ([layer.rs](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-appender-tracing/src/layer.rs)). For `lake.cli.panic_hook`, use `opentelemetry::logs::Logger` directly: `create_log_record()`, then `set_event_name`, `set_severity_number(Severity::Fatal)` and `set_severity_text("FATAL")`, then `emit`. Then call `force_flush()` on the `SdkLoggerProvider` before returning 101, because the batch processor otherwise loses it.
- **Code location attributes:** with `experimental_metadata_attributes`, the appender writes the legacy `code.namespace`, `code.filepath`, `code.filename` and `code.lineno`, not the current `code.function.name`, `code.file.path` and `code.line.number` ([layer.rs](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-appender-tracing/src/layer.rs)). The receiver MUST normalise both.
- **Errors:** `record_error` only sets `exception.message`; the code comments that `exception.type` and `exception.stacktrace` cannot be obtained ([layer.rs](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-appender-tracing/src/layer.rs)). Add them as explicit fields where they matter.
- **Span context on logs:** with `experimental_span_attributes`, span fields can be copied onto log records (allow-list). Trace and span IDs come from the active OTel context.
- **Span events vs log events:** OTEP 4430 deprecates the Span Event API (`AddEvent`, `RecordException`) in favour of log-based events. Span events are still carried in OTLP ([OTEP 4430](https://github.com/open-telemetry/opentelemetry-specification/blob/main/oteps/4430-span-event-api-deprecation-plan.md)). Instrumentations are switching exceptions to logs via `OTEL_SEMCONV_EXCEPTION_SIGNAL_OPT_IN=logs|logs/dup` ([exceptions-logs](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/exceptions/exceptions-logs.md)). Emit our own events as logs. The receiver MUST treat span events and log events as one "event" query surface and deduplicate `logs/dup` pairs.
- **Instruments available in 0.33.1:** `u64/f64_counter`, `i64/f64_up_down_counter`, `u64/f64_histogram`, `u64/i64/f64_gauge`, and observable counter/up-down-counter/gauge. There is no `i64_counter` or `i64_histogram`. Aggregations: `Drop`, `Default`, `Sum`, `LastValue`, `ExplicitBucketHistogram`, `Base2ExponentialHistogram`. The default cardinality limit is 2000 per metric and can be changed per View ([sdk CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-sdk/CHANGELOG.md)).
- **Exemplars:** the Rust SDK never populates exemplars. Every aggregator emits `exemplars: vec![]` ([sdk source](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-sdk/src/metrics/internal/histogram.rs)), and the compliance matrix marks all exemplar items as unknown or missing ([rust compliance matrix](https://github.com/open-telemetry/opentelemetry-specification/blob/main/spec-compliance-matrix/rust.yaml)). Metric→trace linking from our own app therefore needs an explicit `trace_id` field on the matching `lake.*` event. The receiver must still store exemplars sent by other SDKs (Java, .NET, Go).
- **Semconv constants:** `opentelemetry-semantic-conventions` 0.33.1 is on v1.42.0. Names that changed in v1.43–v1.45 (for example `rpc.status_code` and `db.client.connection.limit`) must be hard-coded until the crate catches up ([semconv CHANGELOG](https://github.com/open-telemetry/semantic-conventions/blob/main/CHANGELOG.md)).

## Receiver coverage: what OTLP can carry

This is everything a "local Sentry/Datadog" must persist from external projects. Fields come from the OTLP 1.12.0 protos ([opentelemetry-proto](https://github.com/open-telemetry/opentelemetry-proto/tree/main/opentelemetry/proto)). Anything not stored as a column MUST land in a JSON column, never be dropped. `logs show` already exposes `omissions` for this.

| Level | Fields to persist |
|---|---|
| Resource | `attributes`, `dropped_attributes_count`, `entity_refs[]` (`type`, `id_keys`, `description_keys`, `schema_url`; Entities = Development), `schema_url` |
| Instrumentation scope | `name`, `version`, `attributes` (now settable from Rust via `builder_with_scope_attributes`), `dropped_attributes_count`, scope `schema_url` |
| Common values | `AnyValue`: string, bool, int64, double, bytes, array, kvlist (nested to any depth), empty. `string_value_strindex`/`key_strindex` (v1.10; profiles dictionary only) |
| Span | `trace_id`, `span_id`, `parent_span_id`, `trace_state`, `flags` (W3C sampled + random-trace-id bits; bits 8–9 = parent is-remote), `name`, `kind` (UNSPECIFIED/INTERNAL/SERVER/CLIENT/PRODUCER/CONSUMER), start/end time, `attributes`, `events[]` (time, name, attributes, dropped), `links[]` (trace/span id, trace_state, attributes, flags, dropped), `status` (UNSET/OK/ERROR + message), all `dropped_*_count`, **`type`** (new in 1.12, Development: low-cardinality semconv span type such as `http.client.request`) |
| LogRecord | `time_unix_nano`, `observed_time_unix_nano`, `severity_number` (0–24), `severity_text`, `body` (any AnyValue, including structured maps), `attributes`, `dropped_attributes_count`, `flags`, `trace_id`, `span_id`, `event_name` |
| Metric | `name`, `description`, `unit`, `metadata` (KeyValue list), and exactly one of the types below |
| Gauge | NumberDataPoint (`as_int` or `as_double`), attributes, start/time, exemplars, flags |
| Sum | NumberDataPoint, plus `aggregation_temporality` (DELTA/CUMULATIVE) and `is_monotonic`. Store temporality, because Rust exporters can be set to delta and others to cumulative. Compute rates correctly on reset (start time changes). |
| Histogram | `count`, optional `sum`/`min`/`max`, `bucket_counts`, `explicit_bounds`, exemplars, flags, temporality |
| ExponentialHistogram | `scale`, `zero_count`, `zero_threshold`, positive/negative `offset` + `bucket_counts`, `count`, `sum`, `min`, `max`, exemplars, flags, temporality |
| Summary | `count`, `sum`, `quantile_values[]` (legacy; sent by Prometheus/StatsD bridges). Store it; never synthesise it. |
| Exemplar | `filtered_attributes`, time, value, `trace_id`, `span_id`. This is the metric→trace pivot. |
| DataPoint flags | `NO_RECORDED_VALUE` (staleness marker): store it and render it as a gap, not a zero. |
| Profiles | `/v1development/profiles`, development version 1 ([OTLP spec](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)). Status Development/Alpha. **Recommendation: accept and store raw (or reply with a clear `Unimplemented`) for now. Do not build a schema yet.** |
| ProcessContext | Development (OTLP 1.11); not an export signal. Ignore. |

### Receiver gaps in the Rust crates

- OpenTelemetry Rust has **no OTLP receiver**. `opentelemetry-proto` 0.33.1 ships the generated tonic **server** traits (`trace_service_server`, `logs_service_server`, `metrics_service_server`, `profiles_service_server`), with serde for OTLP/JSON behind `with-serde` ([proto Cargo.toml](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-proto/Cargo.toml)). The HTTP endpoints, compression, limits and partial-success logic are ours to build.
- **Version skew:** the crate is generated from OTLP **v1.10.0**. Its `Span` has no field 17 (`type`), and prost silently discards unknown fields. **Decision required:** build the receiver's types from the vendored OTLP 1.12.0 `.proto` files with `tonic-prost-build` (pinned, and bumped on each OTLP release), instead of depending on `opentelemetry-proto` for decoding.
- **OTLP/JSON interop:** 0.33.0–0.33.1 fixed several decode bugs: `asInt` as a string, exemplar value placement, omitted default fields in exponential histograms and summaries, null or empty `AnyValue`, and `entityRefs` without `descriptionKeys` (still unreleased) ([proto CHANGELOG](https://github.com/open-telemetry/opentelemetry-rust/blob/main/opentelemetry-proto/CHANGELOG.md)). If the crate is used for JSON, require ≥0.33.1. Either way, add conformance fixtures for: hex (not base64) IDs, lowerCamelCase keys, enum ints, and int64/fixed64 values as strings ([OTLP spec, JSON encoding](https://github.com/open-telemetry/opentelemetry-proto/blob/main/docs/specification.md)).

## Attributes to promote to columns

These drive the Sentry/Datadog-style features. Everything else stays in `attributes_json`.

| Feature | Attributes / fields |
|---|---|
| Service and project identity | `service.name` (required by OTel SDKs; default `unknown_service:<exe>`), `service.namespace`, `service.version` (= release), `service.instance.id`, `deployment.environment.name` (= environment), `telemetry.sdk.name`/`.language`/`.version` |
| Error grouping (issues) | `exception.type`, `exception.message`, `exception.stacktrace`, `error.type`, span `status.code`/`status.message`, `code.function.name`, `code.file.path`, `code.line.number` (plus the legacy `code.*` aliases). Fingerprint = `service.name` + `exception.type` + top in-app frame. |
| Performance | span `kind`, `type`, `name`, duration; `http.route`, `http.request.method`, `http.response.status_code`; `db.system.name`, `db.operation.name`, `db.query.summary`; `rpc.method`; `messaging.operation.type`; `gen_ai.operation.name`, `gen_ai.request.model`, `gen_ai.usage.*` tokens |
| Host and runtime | `host.name`, `process.pid`, `process.executable.name`, `process.runtime.name`/`.version`, `os.type`, `container.id`, `k8s.pod.name`, `k8s.namespace.name` |
| Client-side (browser/mobile senders) | `session.id`, `browser.*`, `device.*`, `app.*`, `user.id`/`enduser.id` (development; owned by the client-side registry) |
| Feature flags | `feature_flag.key`, `feature_flag.result.variant`, `feature_flag.provider.name` (`feature_flag.evaluation` event, RC) |
| VCS / CI | `vcs.ref.head.revision`, `vcs.repository.url.full`, `cicd.pipeline.name` (development) |

## Project mapping (OTLP to pm)

- Map an incoming resource to a pm project by (`service.namespace`, `service.name`). Allow an explicit override via a configurable resource attribute, `lake.pm.project.id`, set through `OTEL_RESOURCE_ATTRIBUTES` in the sending project.
- Unmapped data is stored under an "unassigned" bucket and triggers `lake.otel.unknown_project`. It is never dropped.
- A per-project retention override is optional; the global age and size retention still applies.

## Standard catalog (appendix)

`otel-semconv-catalog.md` lists every current OTel-defined event (31), span type (44) and metric (505: 53 stable, 66 RC, 386 development) across the core, GenAI and client-side registries, plus the deprecated names to alias. The receiver should load it as its "known names" dictionary (name → instrument, unit, stability, area), so it can label, validate units and pick default visualisations. Regenerate it from the registries' YAML on each semconv release.

## Open decisions surfaced by this review

1. Vendor the OTLP 1.12 protos instead of decoding with `opentelemetry-proto` 0.33.1 (which drops span `type`).
2. Profiles: store raw or return `Unimplemented` until the signal leaves Development.
3. Deduplicating log records (a content hash, or accept duplicates).
4. Alias table for deprecated or renamed semconv names (the appendix, section 4).
5. Enforcing `name:` on every `tracing` event (lint or test).

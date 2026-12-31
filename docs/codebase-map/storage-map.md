# Storage map

Scope: `internal/database/**`, `sqlc.yaml`, `internal/tests/database/*`. Callers and driver code were read where they determine storage behaviour. No tests, builds, `EXPLAIN` runs or database files were used, so every statement about query plans or cost is labelled as inference.

## Purpose

- The package stores OTLP spans in one DuckDB table, `spans`, and serves reads for two surfaces: the older whole-trace query (`Traces`, `Spans`, `HasTrace`) and the scoped diagnostics (`Evidence`).
- It has no metric, log, attribute, catalog, retention or redaction code. The package comment states traces only (`internal/database/doc.go:1`).
- The store test pins the engine version to `v2.0.1` (`internal/tests/database/store_test.go:83`). The driver is `github.com/duckdb/duckdb-go/v2 v2.20001.0` (`go.mod:10`).

## Files

| File | Responsibility | Key symbols |
|---|---|---|
| `internal/database/store.go` | Open, create schema, write spans, build payloads | `Open` :22, `Save` :40, `marshalSpan` :73 |
| `internal/database/identity.go` | Extract resource identity, run migration 002 and its backfill | `identity` :17, `resourceIdentity` :19, `migrateIdentity` :45 |
| `internal/database/query.go` | Whole-trace list and detail reads | `Page` :20, `Filter` :26, `Summary` :33, `Detail` :41, `errLimit` :53, `Traces` :56, `HasTrace` :79, `Spans` :86 |
| `internal/database/scope.go` | Scoped reads for projects, services, traces and spans | `Scope` :11, `Position` :19, `EvidenceRow` :24, `scoped` CTE :44, `Evidence` :56 |
| `internal/database/migrations/001_spans.sql` | Creates `spans` | primary key :12, check :11 |
| `internal/database/migrations/002_identity.sql` | Adds `project`, `version`, `instance`, `environment` | :1-4 |
| `internal/database/queries/insert.sql` | Idempotent insert | conflict clause :3 |
| `internal/database/queries/traces.sql` | Whole-trace list | keyset :13 |
| `internal/database/queries/spans.sql` | Whole-trace detail | keyset :4 |
| `internal/database/queries/discover.sql` | Project and service counts | keyset :5 |
| `internal/database/queries/summaries.sql` | Scoped trace list with partial flag | partial :2, window :5, keyset :6 |
| `internal/database/queries/details.sql` | Scoped span detail with partial flag | partial :3, keyset :5 |
| `sqlc.yaml` | sqlc settings, output `internal/database/dbgen` | :3-9 |
| `internal/tests/database/store_test.go` | Write, retry, rollback, migration tests | see Tests |
| `internal/tests/database/query_test.go` | Read, keyset, scope tests | see Tests |

`internal/database/dbgen` does not exist, and no Go file refers to it. SQL is loaded with `go:embed` and run through `database/sql`.

## Data flow

**Startup**
1. `server.Run` calls `database.Open` before binding the socket (`internal/server/server.go:56-61`).
2. `Open` sets one connection, executes 001, then calls `migrateIdentity` (`store.go:27-35`). Either failure closes the database and returns the error.

**Write**
1. `POST /v1/traces` decodes and validates the whole request, then calls `Save` (`internal/otlp/receiver.go:82-91`).
2. `Save` opens one transaction, prepares the insert once and executes it once per span (`store.go:41-69`).
3. Identity is computed once per `ResourceSpans` (`store.go:53`). The payload is marshalled per span, inside the transaction (`store.go:56`).
4. Commit precedes the HTTP 200. Any save error becomes HTTP 503 (`receiver.go:87-91`).

**Read**
1. Handlers build a `Filter` or `Scope`, and the package fetches `Limit+1` rows. The caller trims the extra row and builds the cursor (`internal/server/query.go:180-184`, `internal/server/diagnostics.go:178-188`).
2. Payload bytes are converted to OTLP JSON in the server package (`internal/server/page.go:27-44`).

## Schema

Table `spans`, one row per span:

| Column | Type | Null | Source |
|---|---|---|---|
| `trace_id`, `span_id` | VARCHAR | NOT NULL | Lowercase hex, 32 and 16 characters (`store.go:60-61`) |
| `parent_id` | VARCHAR | NOT NULL | Hex, or `''` for a root span |
| `service` | VARCHAR | NOT NULL | `service.name`, or `''` |
| `name` | VARCHAR | NOT NULL | Span name |
| `start_ns`, `end_ns` | UBIGINT | NOT NULL | Unix nanoseconds, `CHECK (end_ns >= start_ns)` |
| `status` | INTEGER | NOT NULL | OTLP status code (2 = ERROR) |
| `payload` | BLOB | NOT NULL | Protobuf envelope |
| `project`, `version`, `instance`, `environment` | VARCHAR | nullable | Resource identity, `''` when absent |

- Primary key: `(trace_id, span_id)` (`001_spans.sql:12`). There are no other indexes, and no index on time, project or service.
- Span kind, attributes, events, links, flags, trace state, status message and scope exist only inside `payload`.

## Migration mechanism

- There is no version table and no migration list. Each file is embedded by its own variable and called by hand (`store.go:15-16`, `identity.go:14-15`).
- 001 runs on every open and relies on `CREATE TABLE IF NOT EXISTS`.
- 002 is considered done when `information_schema.columns` contains `spans.project` in the current schema (`identity.go:47-50`). The other three columns are not checked. They are added in the same transaction, so a partial state is not expected from this code.
- 002 adds the columns, then repeatedly reads up to 256 rows with `project IS NULL`, decodes each payload and updates by primary key, until none remain (`identity.go:59-95`). NULL is therefore the "not yet backfilled" marker. The backfill writes `''` for missing values, which ends the loop.
- A payload that does not decode, or does not hold exactly one `ResourceSpans`, aborts the transaction and startup (`identity.go:77-80`).
- 001 and 002 are separate transactions. A crash between them leaves a legacy-shaped store that the next open upgrades.
- A new database also runs both steps.

**Adding a third or fourth migration**

| Case | What fits the current mechanism |
|---|---|
| New table (`metric_series`, `metric_points`, `logs`) | A `003_*.sql` using only `CREATE TABLE IF NOT EXISTS`, embedded and executed in `Open` after 002. No done-check is needed. |
| New column on `spans` or a later table | A new Go function with its own `information_schema` check, `ALTER` and any backfill in one transaction, as in `migrateIdentity`. |
| Changing the shape of a table already created | `IF NOT EXISTS` silently keeps the old shape. It needs an explicit check. |

A `schema_migrations(version)` table with an ordered list would replace the per-migration checks. It must treat an existing store with `spans.project` as version 2. With two more migrations planned, that is a reasonable point to add it, but it is not required for table-only additions.

## Contracts and invariants

**Save semantics**
- One export is one transaction. A failure on any span stores nothing.
- Conflict key `(trace_id, span_id)` with `DO NOTHING` (`insert.sql:3`): the first stored copy wins. Differing later content is discarded, and `Save` ignores the affected-row count (`store.go:60`).
- `Save` does not modify the request (pinned by `store_test.go:70`).

**Payload envelope**
- Each payload is a complete `ExportTraceServiceRequest` holding one resource, one scope and one span, with both schema URLs (`store.go:73-82`). A row can be decoded without other rows.
- Resource and scope are copied into every row.
- The `Resource`, `Scope` and `Span` messages are passed by pointer, so protobuf unknown fields inside them survive marshalling. Unknown fields directly on `ResourceSpans` or `ScopeSpans` are lost because those wrappers are rebuilt. For JSON input, unknown fields are removed before storage (`internal/otlp/json.go:44`).
- No redaction happens before persisting.

**Identity**
- `service.namespace` maps to `project`. `deployment.environment.name` takes precedence over `deployment.environment` (`identity.go:24-39`).
- Non-string values read as `''` because `GetStringValue` is used (`identity.go:22`).
- `resourceIdentity` accepts `*trace.ResourceSpans`, not a `*resource.Resource` (`identity.go:19`).

**NULL and empty string**

| Value | Meaning |
|---|---|
| Stored `''` in `project` | No namespace, shown as unassigned (`scope.go:96`) |
| Stored NULL in `project` | Not backfilled. Should not exist after a successful open. Scanning it into a Go `string` would fail. |
| `Scope.Project == nil` | All projects (`$1 IS NULL`) |
| `Scope.Project` pointing to `''` | Unassigned only |
| `Scope.Service == ""` | All services. There is no way to select only spans without a service. |
| `AfterID == ""` | First page for `Traces`, `Spans` and the scoped trace and span lists. Discovery uses an explicit boolean instead, because `''` is a valid key there (`scope.go:68`). |

**Connection limit**
- `SetMaxOpenConns(1)` (`store.go:27`) serialises every read and write in the process, including the full duration of a `Save` transaction and of iterating a result set.
- Code must not call `db.Query` while it holds open rows or a transaction from the same `db`. It would wait for the only connection. Current code avoids this: `migrateIdentity` uses `tx` throughout, and `Evidence` closes its rows before the handler issues a second call.
- The receiver admits four concurrent requests and returns 429 beyond that (`receiver.go:28,53-59`). Admitted requests queue for the connection inside `BeginTx`.
- The driver interrupts a running DuckDB call when its context is cancelled (driver `context.go:77-133`), so a disconnected reader releases the connection.
- A second process cannot open the same file while the server runs (`internal/tests/cli/serve_test.go:173-187`).

**Parameter binding**
- The driver's `CheckNamedValue` skips plain scalars (driver `connection.go:72-85`). `database/sql` then applies its default converter, which rejects `uint64` values of 2^63 or more. Slices such as `[]uint64` and driver `TypedValue` bypass that converter.

## Queries

| Query | Parameters in order | Order and keyset | Rows read (inference from SQL shape) |
|---|---|---|---|
| `insert.sql` | 13 positional column values | none | Primary key check per span |
| `traces.sql` | from, to, service, error (nullable), after ID, after ns, limit+1 | `first_ns DESC, trace_id ASC` | Aggregates all spans on every page; filters apply after grouping |
| `spans.sql` | trace ID, after span ID, after ns, limit+1 | `start_ns ASC, span_id ASC` | One trace. Whether the composite key index serves a `trace_id`-only predicate is not verified. |
| `HasTrace` (inline, `query.go:81`) | trace ID | none | Existence check |
| `scoped` CTE (`scope.go:44`) | `$1` project (nullable), `$2` service | none | Prefix for the next three queries |
| `discover.sql` | `$3` include service, `$4` from, `$5` to, `$6` has cursor, `$7` project, `$8` service, `$9` limit+1 | `project, service_key` ascending | Filters by scope and span start, then groups |
| `summaries.sql` | `$3` from, `$4` to, `$5` after ID, `$6` after ns, `$7` limit+1 | `first_ns DESC, trace_id ASC` | Aggregates every scoped span; the window applies in `HAVING`; adds a correlated `EXISTS` per trace |
| `details.sql` | `$3` trace ID, `$4` after span ID, `$5` after ns, `$6` limit+1 | `start_ns, span_id` ascending | One trace, plus an uncorrelated `EXISTS` for the partial flag |

- Both keyset tie-breakers are unique within their result: trace ID per group, span ID within one trace.
- Page limits are 1 to 100, enforced in Go (`query.go:57,87`, `scope.go:57`).
- Pages are not a snapshot. A late span can lower a trace's `first_ns` and move it past a cursor already issued.
- `duration_ns` is `end_ns - start_ns`, which cannot underflow because of the check constraint.
- The error flag is `bool_or(status = 2)`. Exception events and error codes are not considered.

## Tests that pin this behaviour

| Test | Pins |
|---|---|
| `TestReopenAndRetry` (`store_test.go:58`) | Persistence, first copy wins, full envelope round trip, engine version, request not mutated |
| `TestRollback` (`store_test.go:88`) | An invalid span rolls back the whole export |
| `TestIdentityMigration` (`store_test.go:100`) | Backfill, unchanged payload, repeat open, rollback on a corrupt payload |
| `TestWholeTrace` (`query_test.go:36`) | Service and error filters return whole traces, envelope content |
| `TestKeysets` (`query_test.go:65`) | Newest first, tie-break by trace ID, lookahead row |
| `TestBounds` (`query_test.go:87`) | Inclusive start, exclusive end |
| `TestLateChild` (`query_test.go:96`) | Late spans move a trace's start, equal-time span paging, missing parents kept |
| `TestScopedEvidence` (`query_test.go:120`) | Service scope applied before aggregation, partial flag |

Not covered in this directory: `Scope.Project`, the `projects` and `services` kinds, and scoped cursors. `TestScopedRestart` (`internal/tests/cli/serve_test.go:189`) and `TestDiagnosticScope` (`internal/tests/server/diagnostics_test.go:10`) exercise them through the server. I found no test for a backfill over 256 rows, for reads concurrent with writes, or for timestamps of 2^63 or more.

## What sections 2-6 will touch

### Section 2: query contract
- **Seams:** `Scope`, `Position` and the `kind` switch in `Evidence` (`scope.go:66-75,83-92`), plus one SQL file per command.
- **Reusable as is:** the `scoped` CTE for `spans`, limit+1 paging, nil-versus-empty project semantics, `details.sql` ordering.
- **Blocks:**
  - `attributes list` and typed attribute filters have no queryable source. Attributes exist only in the protobuf BLOB. Options are decoding in Go over a bounded scan, or storing sanitized attributes in a JSON column or key/type/value table.
  - `traces list` by error has no parameter in `summaries.sql`.
  - `Position` and `EvidenceRow` are span-shaped. `EvidenceRow` embeds `Detail`. Metrics and logs need their own row types.

### Section 3: metrics
- **Seams:** `Open` for the new DDL, a new save function beside `Save`, and `resourceIdentity`, which needs to accept `*resource.Resource`.
- **Reusable:** the transaction pattern, the envelope approach with `ExportMetricsServiceRequest`, the identity columns. The metrics and logs packages are already in the `go.opentelemetry.io/proto/otlp v1.12.0` module.
- **Blocks:** no natural key exists, `CHECK (end_ns >= start_ns)` does not suit points whose start time may be 0, and `uint64` counts cannot be bound as plain scalars at 2^63 or more.

A consistent design would follow these rules:

| Element | Rule |
|---|---|
| `metric_series` | Primary key `series_id`. Columns: five identity columns, metric name (exact case), unit, description, type, temporality, monotonic flag, scope name and version, sanitized attributes. |
| `series_id` | Hash of resource, scope, name, unit, type, temporality, monotonic flag and point attributes. Sort attributes by key first, because OTLP does not make their order significant. |
| `metric_points` | Primary key including `series_id` and `time_ns`, with `ON CONFLICT DO NOTHING`, so retries are idempotent. Include `start_ns` if two points may share a sample time. |
| Values | Separate nullable BIGINT and DOUBLE columns. Use NULL for absent optional `sum`, `min` and `max`, because 0 is a valid value. This differs from the `''` convention for text. |
| Gaps | Store `flags`. Keep `NO_RECORDED_VALUE` points with a NULL value. |
| Payload | One sanitized envelope per point preserves exemplars, buckets and metadata. Keeping the resource in the series row avoids copying it per point. |
| Order | `time_ns`, then `series_id`, as the unique tie-breaker. |

### Section 4: catalog versus observed
- **Seams:** none in the current schema. A catalog should be embedded read-only data or a separate table, never joined into observed counts.
- **Reusable:** `discover.sql` shows the pattern of deriving discovery from stored rows only.
- **Blocks:** depends on the attribute storage choice in section 2. Promoted columns beyond identity require an `ALTER` plus a backfill from `payload`, for which `migrateIdentity` is the template.

### Section 5: logs
- **Seams:** new DDL in `Open`, a new save function, and new queries using the same scope predicate.
- **Reusable:** identity columns, scope predicate, envelope, keyset form `(time, id)`.
- **Schema rules:** primary key `log_id` as 32 lowercase hex characters, matching the ID format in `UPGRADES.md`. Store both event and observed timestamps, and define an effective sort time for records whose event time is 0. Use `''` for absent trace and span IDs, as `parent_id` does. Store numeric severity with 0 meaning unspecified. Store a sanitized text column for literal search, because the BLOB cannot be searched in SQL.

Stable log ID options:

| Option | Retry behaviour | Limitation |
|---|---|---|
| Random 128-bit ID at ingest | Retry creates duplicates | Stable only after storage |
| Hash of resource, scope and record | Retry is idempotent | Two genuinely identical records collapse into one |
| Hash of content plus occurrence number within the export | Retry of the same batch is idempotent, and repeats inside a batch are kept | Identical records in different batches still collapse; a re-batched retry can change the number |
| Hash of the whole export plus record position | Retry of the same batch is idempotent | A re-batched retry creates duplicates |
| Database sequence | Retry creates duplicates | Not a 32-character hex ID without encoding |

- The current `ON CONFLICT DO NOTHING` pattern supports all three hash options without other changes.
- The third option best matches first-copy semantics while keeping repeated records (inference). `UPGRADES.md` still lists log deduplication as an open decision.
- Hash the redacted record. An ID derived from unredacted content could be used to test guesses about the removed value. The cost is that a changed redaction rule changes the ID of a later retry.
- Protobuf does not guarantee identical serialized bytes across library versions, so define the hash input explicitly instead of hashing `proto.Marshal` output.

### Section 6: comparisons and skill
- **Seams:** new aggregate queries over `scoped`. Start, duration, status, service, name and identity are already typed columns, so throughput, error rate, latency percentiles and slow operations need no schema change.
- **Blocks:** workload filters beyond service and name need the attribute storage from section 2. Summaries occupy the single connection while they run. The current schema stores no sampling-rate column, so span statistics must be labelled as covering stored spans only.

## Findings

**F-STORAGE-1 (medium): a timestamp of 2^63 ns or more makes the export fail as retryable.** `store.go:62`, `receiver.go:87-88,99-108`.
- Scenario: the receiver validates only that end is not before start. `Save` binds the `uint64`, `database/sql` rejects the high bit, and the client receives 503 with `Retry-After` for data that can never succeed. Valid spans in the same batch are lost with it. This was traced through the driver and standard library source, not executed.
- Fix: reject out-of-range timestamps with 400 in `valid`.

**F-STORAGE-2 (medium): one slow read blocks all ingestion.** `store.go:27`, `traces.sql:1-7`, `summaries.sql:1-6`.
- Scenario: trace lists aggregate all matching stored spans whatever the time window, and storage has no retention. As the store grows, a list holds the only connection for longer. Exports queue, and the fifth concurrent export gets 429. Actual timings were not measured.
- Fix: measure on a large fixture, then narrow candidates by time before aggregating, or allow separate read connections after testing them.

**F-STORAGE-3 (medium): resource and scope are copied into every row.** `store.go:73-82`.
- Scenario: a 10 KB resource with 10,000 spans adds about 100 MB of uncompressed payload from one export. The 16 MiB decoded limit bounds the request, not the stored size. Metric points would multiply this further.
- Fix: for metrics and logs, store resource and scope once and reference them by hash.

**F-STORAGE-4 (medium): sensitive values are persisted unredacted.** `store.go:56-63`.
- Scenario: any secret in an attribute, event or status message is written to `payload` and returned in detail output. The README documents the risk (`README.md:125`), but section 3 requires redaction before any copy is stored.
- Fix: apply one sanitizer to the decoded request before `Save` extracts columns or marshals payloads.

**F-STORAGE-5 (medium): service and trace lists apply the same window differently.** `discover.sql:3`, `summaries.sql:5`.
- Scenario: a trace that began before the window but has spans inside it is counted by `services list` and is missing from `traces list`. An agent can see activity and then find no trace. The README documents both rules, but the completion record does not mention the difference.
- Fix: select traces with any scoped span in the window, or report the rule in the completion evidence.

**F-STORAGE-6 (low): conflicting duplicates are dropped without a signal.** `insert.sql:3`, `store.go:60`.
- Scenario: a second export with the same span ID and different content returns 200, and nothing records that it was ignored.
- Fix: sum `RowsAffected` and expose or log the skipped count.

**F-STORAGE-7 (low): spans without `service.name` cannot be selected.** `scope.go:44`, `diagnostics.go:75`.
- Scenario: `services list` can return a row with an empty service, but an empty `--service` means all services in SQL and is rejected by the server.
- Fix: make `Scope.Service` a pointer, as `Project` is.

**F-STORAGE-8 (low): the identity backfill has no supporting index.** `identity.go:60`.
- Scenario: each batch of 256 searches again for `project IS NULL`, and every update is a separate statement in one transaction. A large legacy store could start slowly. Not measured.
- Fix: page by primary key. This matters mainly if the function is copied for later backfills.

**F-STORAGE-9 (low): sqlc is configured but unused.** `sqlc.yaml:1-9`, `taskfiles/sql.yml:17-35`.
- Scenario: the query files have no `-- name:` annotations, and three of them select from `scoped`, which exists only in Go (`scope.go:44`). They cannot yield the configured generated package as written. Whether `sqlc generate` or `sqlc diff` fails was not verified.
- Fix: remove the sqlc configuration and tasks, or adopt it deliberately before adding more queries.

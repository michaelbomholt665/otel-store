# OTEL Store v1: Storage Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Persist complete trace exports and page through traces and spans.

**Architecture:** Use internal/database and embedded SQL under its existing migrations and queries directories. Keep transport decoding outside the store.

**Tech Stack:** Go 1.26+, database/sql, DuckDB, official OTLP types, OpenTelemetry Go SDK, net/http, html/template, Cobra.

**Spec:** [OTEL Store v1](../specs/2026-12-29-otel-store-design.md) — read before execution.

## Global Constraints

- Use Go 1.26 or later. Use the OpenTelemetry Go SDK for instrumentation and interoperability tests. Use the official OTLP trace message types for ingestion.
- Pin `github.com/duckdb/duckdb-go/v2` at `v2.20001.0`, which bundles DuckDB `v2.0.1`. Use one persistent file and parameterized queries.
- Use Go `net/http` and `html/template` for the server. Use Cobra for CLI commands and global flags. Ship one binary without a frontend toolchain or an additional service.
- Support only OpenTelemetry traces over OTLP/HTTP. Do not add a Collector dependency, OTLP/gRPC, metrics, logs, arbitrary SQL, or other storage backends.
- Do not expose the store as a shared service. Do not add authentication, automatic retention, or remote access in v1.
- Keep `127.0.0.1:24750` and `./otel-store.duckdb` as defaults. Keep self-export disabled.
- Preserve global --user, --ai and --fmt before or after commands. Keep diagnostics on stderr and HTTP formats independent.
- Execute in order: **1 (here)** → [2](2026-12-29-otel-store-02-ingestion.md) → [3](2026-12-29-otel-store-03-inspection.md). Run commands from the module root.
- This directory has no Git metadata. In a checkout, commit only the listed files after each green test cycle. Otherwise record the checkpoint without initializing Git.

## Review Focus

- R1: A reopened file retains full resource and scope metadata.
- R2: A changed retry cannot overwrite the first span.
- R3: A later insert failure leaves no partial batch.
- R4: A different service can supply the error and earliest start.
- R5: Equal timestamps must not skip rows at page boundaries.

---

Test blocks specify assertions inside the named Go tests. Bind results from the stated fixtures; fail on unexpected errors.

### Task 1: Persist one export atomically

**Files:**
- Create `internal/database/store.go`, `internal/database/migrations/001_spans.sql`, `internal/database/queries/insert.sql`. Update direct requirements in `go.mod` without dropping later SDK dependencies.
- Test: `internal/tests/database/store_test.go`

**Interfaces:**
- Consumes: `*collectortrace.ExportTraceServiceRequest` from `go.opentelemetry.io/proto/otlp/collector/trace/v1`.
- Produces: `database.Open(ctx context.Context, path string) (*sql.DB, error)`; `database.Save(ctx context.Context, db *sql.DB, req *collectortrace.ExportTraceServiceRequest) error`.

- [x] **Step 1: Write the failing tests.** Use a temporary file. Save a child with missing parent, attributes, scope and both schema URLs. Use `gen_ai.client.inference` from [the AI catalog](../../otel/01_AI.md) as an opaque span name. Include an `exception` event, a link, trace state and flags in the original proto.Equal fixture. Do not register or rename catalog entries. Retry with a changed name. Reopen and unmarshal the stored single-span export.

```go
// TestReopenAndRetry (R1, R2): SELECT version(), count and payload
if version != "v2.0.1" || count != 1 || !proto.Equal(got, original) { t.Fatal(version, count, got) }
// TestRollback (R3): insert two new spans; second violates end_ns >= start_ns
if err == nil || added != 0 { t.Fatal(err, added) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/database`. Expect FAIL: undefined database.Open.
- [x] **Step 3:** Create spans with lowercase hex VARCHAR trace_id, span_id, parent_id (empty for roots), service, name, UBIGINT start_ns/end_ns, INTEGER status and BLOB payload. Require non-null fields, the tested CHECK and PRIMARY KEY(trace_id, span_id).
- [x] **Step 4:** Implement Open in store.go with the pinned driver and one connection. Embed and run CREATE TABLE IF NOT EXISTS; close on failure.
- [x] **Step 5:** Implement Save in store.go with BeginTx, deferred rollback and one prepared INSERT … ON CONFLICT(trace_id, span_id) DO NOTHING. Return commit errors. Marshal one resource/scope envelope per span without siblings or input mutation. Use service.name or empty string and status zero when absent.
- [x] **Step 6: Run** `go test -count=1 ./internal/tests/database`. Expect PASS for all listed tests.
- [x] **Step 7: Commit** the listed paths with `git commit -m "Persist OTLP exports atomically"` after staging them with `git add`.

### Task 2: Page trace summaries and details

**Files:**
- Create `internal/database/query.go`, `internal/database/queries/traces.sql`, `internal/database/queries/spans.sql`.
- Test: `internal/tests/database/query_test.go`

**Interfaces:**
- Consumes: Task 1 Open and Save.
- Produces: `database.Traces(ctx context.Context, db *sql.DB, f Filter) ([]Summary, error)`; `database.Spans(ctx context.Context, db *sql.DB, id string, p Page) ([]Detail, error)`.

- [x] **Step 1: Write the failing tests.** Use nonzero padded hex IDs A < B < C. Give A a pay ERROR at 10 and checkout OK at 20. Give B and C only pay OK spans at 10 and 20 respectively. Query [10,20).

```go
// TestWholeTrace (R4): service=checkout, error=true
if len(rows)!=1 || rows[0].TraceID!=a || rows[0].StartNS!=10 || rows[0].SpanCount!=2 || !rows[0].Error { t.Fatal(rows) }
// TestKeysets (R5): no service/error filter, limit 1; continue from A
if first[0].TraceID!=a || second[0].TraceID!=b || len(second)!=1 { t.Fatal(first,second) }
// TestBounds: request limit 100 with no filters except [10,20)
if len(all)!=2 || all[0].TraceID!=a || all[1].TraceID!=b { t.Fatal(all) }
// TestLateChild: add orphan at 5, then another at 5; page by span ID
if len(oldWindow)!=0 || page1[0].SpanID>=page2[0].SpanID || page2[0].StartNS!=5 { t.Fatal(oldWindow,page1,page2) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/database`. Expect FAIL: undefined database.Traces.
- [x] **Step 3:** Define exported types in query.go: `Page{Limit int; AfterNS uint64; AfterID string}`, `Filter{Page; Service string; FromNS, ToNS uint64; Error *bool}`, `Summary{TraceID string; StartNS uint64; Services []string; SpanCount int64; Error bool}`, `Detail{TraceID, SpanID, ParentID, Service, Name string; StartNS, DurationNS uint64; Status string; Payload []byte}`.
- [x] **Step 4:** Implement Traces with grouped min(start_ns), sorted distinct services, count and bool_or(status=2). Apply exact membership, error and time predicates after grouping. Sort start DESC, trace_id ASC. Continue at smaller starts or equal starts with larger IDs.
- [x] **Step 5:** Implement Spans by trace_id, start ASC then span_id ASC, using the greater pair. Return end minus start and enum names. For both queries bind LIMIT p.Limit+1 (1–100 requested); expose the extra row to the caller. Empty AfterID starts a page. Close rows and check rows.Err().
- [x] **Step 6: Run** `go test -count=1 ./internal/tests/database`. Expect PASS for all listed tests.
- [x] **Step 7: Commit** the listed paths with `git commit -m "Query whole traces with stable keysets"` after staging them with `git add`.
/mnt/storage/projekter/
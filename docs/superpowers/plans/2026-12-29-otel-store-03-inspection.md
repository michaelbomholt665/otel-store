# OTEL Store v1: Trace Inspection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Inspect the same persisted traces through JSON, HTML and the terminal.

**Architecture:** Serve JSON and HTML from the same paged reads. Keep the CLI an HTTP client and never open another database in either client.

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
- Execute in order: [1](2026-12-29-otel-store-01-storage.md) → [2](2026-12-29-otel-store-02-ingestion.md) → **3 (here)**. Run commands from the module root.
- This directory has no Git metadata. In a checkout, commit only the listed files after each green test cycle. Otherwise record the checkpoint without initializing Git.

## Review Focus

- R1: The last-hour window must not drift between pages.
- R2: Invalid cursors and malformed IDs must not trigger broad reads.
- R3: A missing parent must not hide a child.
- R4: Untrusted span attributes must display as text, not markup.
- R5: An HTTP error must not corrupt automation output.

---

Test blocks specify assertions inside the named Go tests. Bind results from the stated fixtures; fail on unexpected errors.

### Task 1: Expose bounded JSON pages

**Files:**
- Create `internal/server/query.go`, `internal/server/page.go`. Modify `internal/server/server.go`, `internal/database/query.go`.
- Test: `internal/tests/server/query_test.go`

**Interfaces:**
- Consumes: Plan 1 Traces and Spans with one lookahead row; Plan 2 Handler.
- Produces: `server.readPage(ctx context.Context, db *sql.DB, id string, q url.Values, now time.Time) (Page, error)`; `server.Page{Traces []database.Summary; Spans []Span; Next string}`; `server.Span{database.Detail; OTLP json.RawMessage}`.

- [x] **Step 1: Write the failing tests.** Seed 101 traces inside one hour and a child with missing parent. Use httptest through Handler. Follow next after moving the clock; include a span at the exclusive upper bound.

```go
// TestListWindow (R1): default, continuation, explicit limit=100
if len(first.Traces)!=50 || len(second.Traces)!=50 || second.Next=="" || len(maxPage.Traces)!=100 || total!=101 { t.Fatal(total) }
// TestBadQuery (R2): malformed hex, cursor, UTC range, error or limit 0/101
if code!=400 { t.Fatal(code) }
// TestDetail (R3): limit=1 with another span remaining
if len(p.Spans)!=1 || p.Spans[0].ParentID!=missing || p.Next=="" || !json.Valid(p.Spans[0].OTLP) { t.Fatal(p) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/server`. Expect FAIL: missing server.Page.
- [x] **Step 3:** Register GET /api/traces and GET /api/traces/{trace_id} in Handler. Validate 32 nonzero hex digits and normalize lowercase. Use 404 for unknown traces, 400 for bad parameters and 500 for internal errors. Return JSON error objects with key error.
- [x] **Step 4:** Implement readPage in query.go. Accept service, from, to, error=true|false on lists and limit, cursor on both. Use UTC RFC3339Nano Z, to=now and from=to−1h by default. Require 0 ≤ from < to in representable Unix nanoseconds. Reject duplicates and unknown keys.
- [x] **Step 5:** Encode cursor as raw URL-safe base64 JSON of start_ns and id. Validate both keys against the route and expected ID width. Trim the lookahead row. Set next to the encoded query string with normalized filters, fixed bounds, limit and cursor from the last returned row. Omit next on final pages.
- [x] **Step 6:** Define Page and Span in page.go. Use lower snake_case JSON tags on exported fields, including Plan 1 Summary and Detail in `internal/database/query.go` (modify). Hide Payload. Return only traces or spans as an array, even when empty. Use a route-specific response struct rather than omitempty on empty slices. Decode stored envelopes with proto.Unmarshal and expose protojson as otlp, using hex span/link IDs and numeric enums. Keep nanoseconds exact.
- [x] **Step 7: Run** `go test -count=1 ./internal/tests/server`. Expect PASS for all listed tests.
- [x] **Step 8: Commit** the listed paths with `git commit -m "Expose filtered trace and span pages"` after staging them with `git add`.

### Task 2: Render the trace browser

**Files:**
- Create `internal/server/web.go`, `internal/server/traces.html`, `internal/server/spans.html`. Modify `internal/server/server.go`.
- Test: `internal/tests/server/web_test.go`

**Interfaces:**
- Consumes: Task 1 readPage and Page.
- Produces: `server.browser(db *sql.DB) http.HandlerFunc` for GET /{$} and GET /traces/{trace_id}.

- [x] **Step 1: Write the failing tests.** Render both routes with a checkout span, missing parent and attribute `<script>alert(1)</script>`. Follow a filtered next link.

```go
// TestBrowser (R3,R4): check visible fields and escaped attribute
for _, s := range []string{"checkout","124 ms","ERROR",missing,"alert(1)"} {
    if !strings.Contains(detail,s) { t.Fatal(s) }
}
if strings.Contains(detail,"<script>") || !strings.Contains(list,"/traces/"+id) { t.Fatal(detail,list) }
// TestBrowserNext
if gotService!="checkout" || gotID!=apiSecondID { t.Fatal(gotService,gotID) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/server -run TestBrowser`. Expect FAIL: GET / returns 404.
- [x] **Step 3:** Register browser behind the existing Host check. Use readPage with PathValue("trace_id") and the same error codes. Parse embedded html/template files once.
- [x] **Step 4:** Render a labeled GET form for service, from, to and tri-state error. Show UTC start, services, span count, error and linked trace ID. Preserve filter values and link Next using the same path.
- [x] **Step 5:** Render every returned span with UTC start, service, name, duration, status, parent and pretty-printed OTLP attributes. Pass unescaped text to html/template, never trusted HTML. Include the next link.
- [x] **Step 6: Run** `go test -count=1 ./internal/tests/server -run TestBrowser`. Expect PASS for all listed tests.
- [x] **Step 7: Commit** the listed paths with `git commit -m "Render trace lists and details safely"` after staging them with `git add`.

### Task 3: Query through Cobra and verify restart

**Files:**
- Create `internal/cli/query.go`. Modify `internal/cli/root.go`, `README.md`, `internal/tests/cli/serve_test.go`.
- Test: `internal/tests/cli/query_test.go`, `internal/tests/cli/serve_test.go`

**Interfaces:**
- Consumes: Plan 2 Runtime and Execute, Task 1 JSON wire contract, Plan 2 TestServeSDK fixture.
- Produces: `cli.newQuery(format *string) *cobra.Command` and `cli.runQuery(ctx context.Context, client *http.Client, endpoint, format string, out io.Writer) error`.

- [x] **Step 1: Write the failing tests.** Use a loopback test server for two rows. Test flags before and after query. Restart the real SDK fixture on the same file and query while the server owns it.

```go
// TestQueryModes: default/--user, --ai, --ai --fmt=json and bare --fmt
if !strings.Contains(human,"checkout") || len(lines)!=2 || !json.Valid(document) { t.Fatal(human,lines,document) }
for _, line:=range lines { if !json.Valid(line) { t.Fatal(line) } }
// TestQueryFailure (R5): conflict, non-2xx, invalid JSON, connection refused
if err==nil || stdout.Len()!=0 || stderr.Len()==0 { t.Fatal(err,stdout,stderr) }
// TestServeSDK: after restart, compare both routes and both query modes
for _, body:=range []string{apiList,apiDetail,htmlList,htmlDetail,cliList,cliDetail} {
    if !strings.Contains(body,traceID) || !strings.Contains(body,"checkout") { t.Fatal(body) }
}
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/cli`. Expect FAIL: unknown command query.
- [x] **Step 3:** Register newQuery(&format) in Execute. Build the loopback URL from Runtime and optional --port. Map --service, --from, --to, --error, --limit and --cursor to the API. For --trace-id use the detail route and reject list-only filters. Validate IDs before constructing URLs.
- [x] **Step 4:** Implement runQuery in query.go with a 30-second client and no redirects. Check HTTP status and decode one complete page before writing. Retain raw JSON records for automation. Propagate transport, decoding and writer errors.
- [x] **Step 5:** Print one page document for json or one row per line for ndjson. Include next on the last NDJSON record when present. For text show browser columns, attributes and continuation parameters. Print the trace ID on detail views, including the HTML heading from Task 2.
- [x] **Step 6:** Document query examples, JSON fields, pagination, time bounds and output modes in README.md. Explain how to continue with the same filters and fixed bounds.
- [x] **Step 7:** Run `go version && go build ./... && go test -count=1 ./...`. Expect Go 1.26 or later, exit 0 and no failing packages.
- [x] **Step 8: Run** `go test -count=1 ./internal/tests/cli`. Expect PASS for all listed tests.
- [x] **Step 9: Commit** the listed paths with `git commit -m "Inspect persisted traces through the query command"` after staging them with `git add`.

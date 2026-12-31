# HTTP API map

Based on reading the source at commit a9d7b33. No tests were run and no server was started, so runtime behaviour is derived from code. SQL, CLI and driver files are cited only where they determine an HTTP result.

## Purpose

`internal/server` exposes one DuckDB store over loopback HTTP. It has four surfaces:

- OTLP trace ingestion: `POST /v1/traces`.
- Legacy whole-trace queries: `/api/traces`, used by `query`.
- Scoped reads: `/api/diagnostics/*`, used by `projects`, `services` and `traces`.
- A two-page HTML browser built on the legacy query path.

## Files

| File | Responsibility | Key symbols |
|---|---|---|
| `internal/server/server.go` | Routes, Host check, request span, listener, timeouts, shutdown | `Handler`, `handler`, `Run` |
| `internal/server/diagnostics.go` | Scoped reads: parameters, window, cursor, completion, row JSON | `Diagnostics`, `Completion`, `continuation`, `window`, `selection`, `readDiagnostics`, `diagnosticRow` |
| `internal/server/query.go` | Legacy list and detail, ID and timestamp validation, error mapping | `query`, `requestPage`, `paging`, `readPage`, `next`, `bound`, `validID`, `pageError` |
| `internal/server/page.go` | Legacy page types, stored Protobuf to OTLP JSON | `Page`, `Span`, `envelope`, `hexIDs` |
| `internal/server/web.go` | HTML handler, formatting helpers | `browser`, `UTCStart`, `Span.Duration`, `Span.StatusName`, `Span.Attributes` |
| `internal/server/traces.html` | Filter form, trace table, Next link | template |
| `internal/server/spans.html` | Span sections with collapsible OTLP JSON | template |
| `internal/tests/server/server_test.go` | Host rejection, no self-export | `TestHost`, `TestIsolatedInstrumentation`, `store` |
| `internal/tests/server/diagnostics_test.go` | Cursor binding, scoped 400/404/200 | `TestDiagnosticScope` |
| `internal/tests/server/query_test.go` | Legacy window, paging, validation, detail | `TestListWindow`, `TestBadQuery`, `TestExhaustedDetail`, `TestDetail`, `seed`, `request` |
| `internal/tests/server/web_test.go` | Escaping, empty form fields, Next link | `TestBrowser`, `TestBrowserNext` |

## Data flow

### Routes

| Route | Handler | Source |
|---|---|---|
| `GET /{$}`, `GET /traces/{trace_id}` | `browser` | `server.go:31-32` |
| `GET /api/traces`, `GET /api/traces/{trace_id}` | `query` | `server.go:33,38` |
| `GET /api/diagnostics/projects`, `services`, `traces` | `diagnostics(db, kind)` | `server.go:34-36` |
| `GET /api/diagnostics/traces/{trace_id}` | `diagnostics(db, "spans")` | `server.go:37` |
| `POST /v1/traces` | `otlp.Receiver` calling `database.Save` | `server.go:39-41` |

### Request path

1. The wrapper compares `r.Host` with `127.0.0.1:<port>` and `localhost:<port>`. Anything else gets a plain-text 403 (`server.go:44-47`).
2. It starts a span on a provider with no exporter, then dispatches to the mux (`server.go:48-50`).
3. Diagnostics: `selection` validates parameters, `database.Evidence` reads `limit+1` rows, and `readDiagnostics` trims the lookahead row, builds the cursor and completion, and encodes one JSON object (`diagnostics.go:150-199`).
4. Legacy and browser: `requestPage` parses the query, `readPage` calls `database.Traces` or `database.Spans`, and the result is written as JSON or HTML (`query.go:63-77,153-231`; `web.go:37-58`).

The HTTP diagnostics response is `{"rows":[...],"complete":{...}}` (`diagnostics.go:17-20`). The CLI converts it to NDJSON (`internal/cli/diagnostics.go:145-151`).

### Startup and shutdown

`Run` opens and migrates the store, binds `tcp4` on `127.0.0.1`, calls `ready`, then serves (`server.go:55-75`). On cancellation it allows 10 seconds for shutdown, then closes (`server.go:79-85`).

| Setting | Value (`server.go:69`) |
|---|---|
| `ReadHeaderTimeout` | 5 s |
| `ReadTimeout` | 15 s |
| `WriteTimeout` | 30 s |
| `IdleTimeout` | 60 s |

There is no query deadline. The CLI client timeout is also 30 s (`internal/cli/query.go:36`).

## Contracts and invariants

### Legacy compared with diagnostics

| Aspect | `/api/traces` | `/api/diagnostics/*` |
|---|---|---|
| Scope | Any span with the service selects the whole trace (`queries/traces.sql:11`) | Spans filtered before grouping (`database/scope.go:44`) |
| Parameters | `service`, `from`, `to`, `error`, `limit`, `cursor` | `project`, `unassigned`, `service`, `since`, `until`, `last`, `limit`, `cursor` |
| Default window | 1 hour before `to` (`query.go:195-199`) | 15 minutes (`diagnostics.go:51`) |
| One bound only | Allowed | Rejected (`diagnostics.go:43-47`) |
| Empty value | Accepted for `service`, meaning no filter | Always 400 (`diagnostics.go:75`) |
| Continuation | `next`, a full query string (`query.go:92-97`) | `complete.next_cursor`, an opaque token (`diagnostics.go:185-186`) |
| Cursor contents | `start_ns`, `id` (`query.go:87-90`) | `Kind`, `Selection`, `After` (`diagnostics.go:36-40`) |
| Partial flag | None | Per trace and span row |

### Validation

- Unknown and repeated parameters return 400 in both surfaces (`diagnostics.go:74-91`; `query.go:101-137`).
- Limits are 1-100, default 50 (`diagnostics.go:68,84-88`; `query.go:100,110-115`). The database layer checks again (`database/scope.go:57`; `database/query.go:57,87`).
- `project` and `unassigned` conflict, and `unassigned` accepts only `true` (`diagnostics.go:80-83`).
- `validID` requires exact width, hexadecimal and nonzero (`query.go:79-85`). Trace IDs are lowercased.
- Exact span lookup rejects `last`, `since` and `until` (`diagnostics.go:93-95`).

### Window parsing

- `last` is a positive integer plus `s`, `m`, `h` or `d`. It cannot reach before 1970 (`diagnostics.go:52-62`).
- `since` and `until` must appear together and cannot be combined with `last`. Start must precede end, within nonnegative signed nanoseconds (`diagnostics.go:43-49`).
- Timestamps must match `utcStamp`: uppercase `T` and `Z`, with at most nine fractional digits (`query.go:24,147`). Numeric offsets are rejected.
- Bounds are inclusive start, exclusive end (`queries/discover.sql:3`, `queries/summaries.sql:5`).
- Projects and services count spans that start in the window. Traces are selected by their earliest in-scope span, so a trace that began before the window is absent even if later spans fall inside it.

### Diagnostics cursor

- The token is unpadded base64url JSON. It is unsigned and has no version field.
- `Selection` is the encoded query without `cursor` and `last`, with normalized `limit`, `trace_id`, `since` and `until` (`diagnostics.go:101-102,128-132`).
- Reuse requires the same kind and an exact `Selection` string match (`diagnostics.go:105,117`). `last` with a cursor is rejected.
- Omitted `since` and `until` are filled from the cursor (`diagnostics.go:113-116`).
- `After` holds project, service, ID and start time (`database/scope.go:19-22`).

### Ordering

| Kind | Order | Source |
|---|---|---|
| projects, services | project, service | `queries/discover.sql:6` |
| traces | earliest start descending, trace ID | `queries/summaries.sql:7` |
| spans | start ascending, span ID | `queries/details.sql:6` |

Each order has a unique tie-breaker. `(trace_id, span_id)` is the primary key (`migrations/001_spans.sql:12`).

### Errors

| Condition | Response |
|---|---|
| `badQuery` | 400 JSON, "invalid query" |
| `notFound` | 404 JSON, "trace not found" |
| Any other error | 500 JSON, "could not read traces" |
| Wrong Host | 403 plain text |
| Unmatched route or method | Go mux default, plain text |

The first three come from `pageError` (`query.go:52-61`). The browser returns the same codes as plain text (`web.go:40-43`). An exhausted span page returns 200 only if the scoped trace still exists (`diagnostics.go:159-173`). An out-of-scope trace and an unknown trace both return 404.

### Section 2 comparison: completion record

| Requirement or example field | Current state | Gap |
|---|---|---|
| `type` | `"complete"` | None |
| Command identity | `kind`: `projects`, `services`, `traces`, `spans` | Not in the UPGRADES example. Decide whether to keep it. |
| `project` | Null for all, `""` for unassigned | No `unassigned` field. Meaning of `""` is implicit. |
| Service scope | Omitted when unset | Inconsistent with nullable `project` |
| `since`, `until` | UTC, omitted for exact lookup | None for current kinds |
| `limit`, `returned`, `truncated` | Present | None |
| `next_cursor` | Null when exhausted | None |
| `evidence` | Absent | Add an array, including on zero matches |
| Filters | Absent | Echo error, severity, attribute and span filters |
| Metric name, literal text, log ID | Absent | Add per command |
| Partial or omissions | `partial` on rows only | Add an evidence code for partial scope and field omissions |
| Source information | Absent | Section 2 asks for actual source information. No field is defined. |

### Section 2 comparison: cursor

| Must bind | Current state | Gap |
|---|---|---|
| Command | `Kind` | Add new kinds |
| IDs | `trace_id` | No span ID or log ID |
| Scope | `project`, `unassigned`, `service` | None |
| Bounds | Normalized `since`, `until` | Equivalent spellings fail (F-HTTP-5) |
| Limit | Normalized | None |
| Filters | None exist | Any validated query parameter is bound automatically |
| Metric name | None | A path value is not bound unless copied into `q`, as line 102 does for `trace_id` |
| Literal text | None | Binding through `Selection` would embed readable search text in the token. A digest avoids that. |
| Reject `last` | Yes | None |

### Section 2 comparison: other requirements

| Requirement | Current state |
|---|---|
| Require one time selector | Not enforced. Missing selector means 15 minutes. |
| RFC3339 `--since`, `--until` | Only the `Z` form |
| Traces by time or error | No `error` parameter in diagnostics |
| `attributes list`, typed attribute filters | Absent |
| `--span-id` requires `--trace-id` | No span ID parameter |
| Ordered spans with parents, links, status, events, attributes | Present through row fields and `otlp` |
| Keep children with missing parents | Rows are kept, but not flagged |
| Integer precision | Nanoseconds are JSON integers. `envelope` uses `UseNumber` (`page.go:37`). |

### Web UI

- The list form offers service, from, to and error. Empty `from`, `to` and `error` are removed only for path `/` (`query.go:66-72`).
- `html/template` escapes telemetry values.
- The UI has no project filter, partial marker or backward paging. It does not use the diagnostics path.

## Tests that pin this behaviour

| Test | Pins |
|---|---|
| `TestHost` (`server_test.go:34`) | 403 for foreign host, wrong port, missing port and IPv6. No write, no CORS header. |
| `TestIsolatedInstrumentation` (`server_test.go:61`) | Requests do not reach the global tracer provider |
| `TestDiagnosticScope` (`diagnostics_test.go:10`) | Paging across equal start times. Cursor rejected for another kind, project, service, limit, or with `last`. Scoped 404. |
| `TestListWindow` (`query_test.go:64`) | One-hour default, stable bounds, exclusive end, page sizes 50 and 100 |
| `TestBadQuery` (`query_test.go:99`) | Legacy 400 cases and JSON error body |
| `TestExhaustedDetail` (`query_test.go:112`) | Empty continuation is 200, unknown trace is 404, overflow cursor is 400 |
| `TestDetail` (`query_test.go:128`) | Uppercase ID accepted, hex IDs in OTLP, numeric enum, missing parent retained |
| `TestBrowser`, `TestBrowserNext` (`web_test.go:14,28`) | Escaping, empty form fields, filters kept in Next |
| `TestScopedRestart` (`internal/tests/cli/serve_test.go:189`) | End-to-end scope, unassigned, partial, cursors, zero-match completion |

No server test covers:

- Diagnostics with valid `since` and `until`, including resume with returned bounds.
- A span cursor reused for another trace.
- Malformed diagnostics cursors.
- A 500 response.
- Server timeouts or graceful shutdown under load.
- Every completion field.

## What sections 2-6 will touch

### Section 2: query contract

- **Seams:** routes (`server.go:34-37`), parameter allowlist (`diagnostics.go:78-91`), `Completion` (`22-34`), selection binding (`101-132`), row encoding (`201-228`), `database.Scope` and `Evidence`.
- **Reusable as is:** `validID`, lookahead paging, `UTCStart`, the numeric `last` parser, the CLI completion checks for count, limit and truncation.
- **Blocks:**
  - Exact lookup is encoded as `kind == "spans"` in five places (`diagnostics.go:93,113,122,159,175`). `logs get` needs the same treatment. Use a per-kind definition of allowed parameters, required values and window use.
  - `EvidenceRow` and `Position` are trace-shaped. Metrics and logs need their own rows and cursor positions.
  - `window` supplies a default, so it conflicts with a required selector.

### Section 3: metrics

- **Seams:** add `POST /v1/metrics` beside `server.go:39`, plus `metrics` list and points routes.
- **Reusable as is:** Host check, server timeouts, `hexIDs` for exemplar `traceId` and `spanId`.
- **Blocks:**
  - `otlp.Receiver` accepts only trace requests (`internal/otlp/receiver.go:27`).
  - Each `Receiver` call creates its own four slots (`receiver.go:28`). Separate metrics and logs receivers would raise total concurrency to 12 against one connection.
  - `envelope` decodes only trace exports (`page.go:28`).
  - `pageError` messages name traces.
  - The SQL driver path rejects `uint64` arguments with the high bit set (Go `database/sql/driver/types.go:282`; duckdb-go `connection.go:72-85` defers to it). Histogram counts are unsigned 64-bit, so binding must handle this.
- **Design note:** pass metric names as a query parameter. It avoids path escaping and binds through `Selection`.

### Section 4: catalog and observed data

- **Seams:** new `attributes list` kind and a separate catalog route.
- **Reusable as is:** the diagnostics envelope for observed data.
- **Blocks:** `Completion` has no source field to separate catalog results from observed results. Typed attribute filters need a repeatable parameter, but repeated keys return 400 (`diagnostics.go:75`).

### Section 5: logs

- **Seams:** add `POST /v1/logs` and routes for list, search, correlated and get.
- **Reusable as is:** `validID` for 32 and 16 digit IDs, window parsing, `hexIDs`.
- **Blocks:** correlation needs a trace ID and a window together, while `selection` takes trace ID only from the path and rejects windows for that kind. Search text needs a length cap and digest binding. No redaction occurs in this layer. `diagnosticRow` returns the stored payload in full.

### Section 6: comparisons and skill

- **Seams:** new summary and comparison routes.
- **Reusable as is:** scope validation and `window` for one interval.
- **Blocks:** `selection` and `Completion` support one window. A comparison needs two named windows. There is no query deadline for aggregate reads. Evidence codes must exist before the skill can report missing data.

## Findings

**F-HTTP-1 (medium): diagnostic queries have no deadline.** `server.go:67-70`, `diagnostics.go:155`, `database/store.go:27`.
Failure: `WriteTimeout` does not cancel the handler. A slow query for a client that stays connected holds the only database connection. Exports wait for it, fill the four slots, and further exports get 429. Section 6 aggregates increase the exposure.
Fix: wrap reads in a context timeout shorter than 30 s and map expiry to a distinct error.

**F-HTTP-2 (medium): read failures leave no record of the cause.** `query.go:58-59`, `diagnostics.go:139-144`.
Failure: a DuckDB, payload decode or cancellation error becomes "could not read traces". The server has no logger and its tracer has no exporter, so an operator cannot tell these apart.
Fix: log the internal error to stderr with route and kind, and keep the generic response.

**F-HTTP-3 (medium): pages are limited by rows, not bytes.** `diagnostics.go:84-88,190-197`, `query.go:185-192`.
Failure: the receiver accepts up to 16 MiB decoded per export (`internal/otlp/receiver.go:23`), and each span payload is returned whole. A 100-row detail page, plus the lookahead row, can load over 1 GiB of payload and is buffered before writing.
Fix: add a response byte cap that ends the page early with `truncated` and a cursor, and define behaviour for one oversized row.

**F-HTTP-4 (low): the diagnostics cursor position is not validated.** `diagnostics.go:104-120`.
Failure: a cursor with a valid `Selection` but an empty `After.ID` restarts traces or spans at the first page. `StartNS` above the signed maximum is rejected by the SQL parameter converter and becomes 500. The legacy path returns 400 for both (`query.go:131`).
Fix: validate `After` per kind, including ID width and window range.

**F-HTTP-5 (low): resume rejects equivalent timestamps.** `diagnostics.go:113-119,129-130`.
Failure: page one accepts `since=2026-12-29T11:30:00.000Z` and stores `2026-12-29T11:30:00Z`. Repeating the original arguments with the cursor returns 400. The returned bounds work.
Fix: parse and normalize bounds before comparing `Selection`.

**F-HTTP-6 (low): the legacy cursor is not bound to its query.** `query.go:87-97,116-134`.
Failure: a list cursor can be reused with a different service, error filter, limit or containing window. A span cursor can be used on another trace. The result is a silently skipped range.
Fix: move `query` and the browser to the diagnostics cursor, or remove the legacy API while compatibility is not required.

**F-HTTP-7 (low): spans without `service.name` can be listed but not selected.** `diagnostics.go:75,207`, `database/scope.go:44`.
Failure: `services list` returns such a group without a `service` key. An empty `service` returns 400, and the SQL treats an empty string as no filter.
Fix: return an explicit missing-service flag and add a selector equivalent to `unassigned`.

**F-HTTP-8 (low): false `partial` is omitted from span rows.** `database/scope.go:31`, `diagnostics.go:223-226`.
Failure: trace rows always include `partial`, but span rows include it only when true. A consumer cannot distinguish false from unsupported.
Fix: define an explicit span row without `omitempty` on `partial`.

**F-HTTP-9 (low): port 80 is accepted but unusable from a browser.** `server.go:42-44`, `internal/cli/serve.go:33`.
Failure: browsers omit the default port from Host, so `127.0.0.1` fails the exact comparison and returns 403. Browser behaviour is inferred from the URL standard, not tested.
Fix: accept the bare host when the port is 80.

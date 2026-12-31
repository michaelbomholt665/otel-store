# Plan 02: Query contract for traces, identities and attributes

**Goal:** Give every diagnostic command one bounded, resumable and self-describing contract. Add `attributes list` and `traces list --errors`.

**Requirements:** [UPGRADES section 2](../otel/UPGRADES.md#2-transfer-the-lakehouse-query-contract)

**Maps:** [HTTP API](../codebase-map/http-api-map.md), [CLI](../codebase-map/cli-map.md), [storage](../codebase-map/storage-map.md)

**Depends on:** nothing. Do A1 (make `task check` pass) from the [recommendations](../improvements/recommendations.md) first, so new failures are visible.

**Architecture:** One definition per command on the server and one in the CLI replace the `kind == "spans"` branches. SQL stays in `internal/database/queries/`. The CLI stays an HTTP client.

## Scope

| UPGRADES section 2 item | Delivered in |
|---|---|
| Shared selectors, cursors, completion record | This plan |
| `projects`, `services`, `attributes`, `traces` | This plan |
| `metrics list`, `metrics points` | [Plan 03](03-native-metrics.md), because no metric data exists before it |
| `logs list`, `search`, `correlated`, `get` | [Plan 05](05-logs-and-correlation.md), for the same reason |

Not in scope: changes to the older `query` command, `/api/traces` and the browser.

## Values chosen

- Page size: default 50, maximum 100. The Lakehouse maximum of 200 is not copied. Recipes use 20.
- Page bytes: end a page before the row that would exceed 8 MiB of stored payload and return `truncated` with a cursor. Always return at least one row. The CLI reads at most 64 MiB.
- `--since` and `--until` accept any RFC3339 offset. The server converts them to UTC before it compares or stores them.
- An attribute filter is `--attr LOCATION:TYPE:KEY=VALUE`. Repeat it for AND, at most 5 times. Location is `resource`, `scope` or `span`. Type is `string`, `int`, `double` or `bool`. Arrays, maps and bytes are listed but cannot be filtered. The key ends at the first `=`. Attributes of span events and links stay in the payload and are not searchable.

## Decision

**D1: What does `--errors` mean for each signal?** UPGRADES leaves this open, and the sources disagree (F-OTELREF-8).

- **O1 (recommended, assumed below):** Traces match when an in-scope span has status ERROR. An `exception` span event is shown as a separate `exception` field and does not select the trace, because a handled exception is not a failed operation. Logs match on severity 17 or higher, a non-empty error code, or an exception record. Each log row lists the signals that matched.
- **O2:** Traces also match on an `exception` event. This finds more, and it includes handled exceptions.
- **O3:** Status ERROR for traces and severity 17 or higher for logs only. This misses INFO logs that carry an error code.

## Contract

Completion record after this plan. New fields are `unassigned`, `filters`, `evidence` and `source`.

```json
{"type":"complete","kind":"traces","project":"shop","service":"api","since":"2026-12-29T11:30:00Z","until":"2026-12-29T11:45:00Z","filters":{"errors":true},"limit":20,"returned":0,"truncated":false,"next_cursor":null,"evidence":["SourceCompletenessUnknown"],"source":{"signals":["spans"],"database":"/data/otel-store.duckdb","revision":"a9d7b33"}}
```

| Evidence code | Present when |
|---|---|
| `SourceCompletenessUnknown` | Always. The store cannot know what senders dropped. |
| `PartialTraceScope` | A returned trace or span belongs to a trace with spans outside the scope |
| `PageByteLimitReached` | The page ended because of the byte limit |

`revision` comes from `runtime/debug.ReadBuildInfo` and is empty when the build has no VCS data. `database` comes from `duckdb_databases()`.

## Review focus

- Changed selections must fail, never return a different page.
- Every row in a window appears exactly once across pages on a static dataset.
- Old stores must open without losing spans.

## Steps

### 1. Close the gaps in the existing contract

- [ ] Require exactly one time selector for windowed reads in `window` (`internal/server/diagnostics.go:42`). A cursor without bounds still restores them. Update the calls that rely on the 15-minute default: `internal/tests/server/diagnostics_test.go:22,41` and `internal/tests/cli/serve_test.go:215-235,252`. → verify: a request with no selector returns 400, and a cursor with no selector returns the next page.
- [ ] Parse RFC3339 offsets and normalize bounds before comparing them with the cursor selection (`diagnostics.go:113-119`). Leave `utcStamp` in place for `/api/traces`. → verify: `13:30:00+02:00` and `11:30:00.000Z` both resume a page that started at `11:30:00Z`.
- [ ] Validate the cursor position per command: ID width, required fields and time range. → verify: an empty ID and a start time above the signed maximum return 400, not page one or 500.
- [ ] Return specific messages for bad input, such as `use exactly one of --last or --since with --until`. Include the server's `error` value, capped at 1 KiB, in the CLI error (`internal/cli/diagnostics.go:82-84`). → verify: stderr names the wrong flag, stdout is empty and the exit code is 1.
- [ ] Give `projects`, `services` and `traces` a `RunE` that fails on a missing or unknown verb (`internal/cli/diagnostics.go:20-25`). Today `ots --ai traces lst` prints help and exits 0. → verify: exit 1 and empty stdout.

### 2. Replace the per-kind branches

- [ ] Before refactoring, add tests for behavior that is not covered: spans exactly on `since` and `until`, `services` paging with `limit=1`, a span cursor reused for another trace. → verify: they pass on the current code.
- [ ] In `internal/server/diagnostics.go`, define each command once: allowed parameters, exact path value or window, read function, evidence. Let each command own its cursor position type, stored in the cursor as raw JSON. `database.Position` holds trace fields only and cannot page metrics or logs.
- [ ] In `internal/cli/diagnostics.go`, define each command once: path, arguments, flags, row check and text line. Fail on a kind without a definition.
- [ ] Give span rows their own struct so `partial:false` is always written. Add `missing_parent`, true when `parent_id` is set and that span is not stored. → verify: all existing diagnostics tests pass without edits other than those in phase 1.

### 3. Store searchable attributes

- [ ] Add a test that opens a version 2 store with typed resource, scope and span attributes and expects them in a new column. → verify: it fails.
- [ ] Add `internal/database/migrations/003_attributes.sql` with `attributes STRUCT(loc VARCHAR, key VARCHAR, type VARCHAR, value VARCHAR)[]` and `has_exception BOOLEAN` on `spans`. Store integers as decimal text so values above 2^53 stay exact. Write doubles in one canonical format and use the same format for filter values.
- [ ] Backfill from `payload` in one transaction, paged by primary key. Follow `migrateIdentity` (`internal/database/identity.go:45`) for the completion check and rollback. Fill both columns in `Save`.
- [ ] → verify: reopen is idempotent, payload bytes are unchanged, a malformed payload rolls back the whole migration, and 9007199254740993 survives.

One list column is used instead of one row per attribute. In a single probe of 1,000 spans with 12 attributes each, separate rows took 3.68 s and a list column took 0.27 s.

### 4. Add attribute discovery and trace filters

- [ ] Add `GET /api/diagnostics/attributes` and `attributes list`. Rows have `signal`, `location`, `key`, `type` and `count`, ordered by the first four. Never return values, so discovery cannot expose secrets. → verify: one key sent as both int and string gives two rows with correct counts.
- [ ] Add `--attr` to `services list`, `attributes list` and `traces list`. Allow repeated `attr` parameters and sort them before binding the cursor. For traces, one span must match all filters. → verify: `int` 500 does not match `string` "500", and a cursor with a changed filter returns 400.
- [ ] Add `--errors` to `traces list` as decided in D1. → verify: an ERROR span outside the scope does not select the trace.
- [ ] Select traces that have any in-scope span starting in the window, instead of only the earliest one (`internal/database/queries/summaries.sql:5`). Today `services list` can show activity for which `traces list` returns nothing. → verify: a trace that started before the window and continued into it appears in both.
- [ ] Add `duration_ns`, `root_span_name`, `root_service_name` and `exception` to trace rows. Leave root fields null when the root is missing or outside the scope.

### 5. Complete the completion record

- [ ] Add `unassigned`, `filters`, `evidence` and `source` to `Completion`. Always write `evidence` as an array. → verify: zero matches still end with one record.
- [ ] In the CLI, reject a response whose scope, filters, limit or explicit bounds differ from the request. Limit the bytes read.
- [ ] Apply the 8 MiB page limit while reading rows in `database.Evidence`, so the server never loads the full page first. → verify: three spans with 5 MiB payloads come back one per page, and one 10 MiB span is returned alone.

### 6. Verify and document

- [ ] Extend `TestScopedRestart` with attribute filters, `--errors` and resume by returned bounds. Test empty, truncated, resumed and failed reads as separate cases.
- [ ] Document commands, row fields, filter syntax and evidence codes in `README.md`. State that a time selector is now required.
- [ ] Run `go test ./...`, `go vet ./...` and `task check`. Tick section 2 items only when verified. Leave the metric and log rows to plans 03 and 05.

## Done when

- A cursor used with another project, limit, filter or command returns 400.
- Records with equal timestamps are neither skipped nor repeated across pages.
- Every successful `--ai` read ends with one completion record that has `evidence` and `source`.
- No failed read writes to stdout or exits 0.

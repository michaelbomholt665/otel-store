# CLI map

Basis: every file in the area was read in full, plus the server and database code the CLI depends on. Cobra behaviour was checked in the v1.10.2 module source. No tests or commands from the current source were run. `docs/otel/UPGRADES.md` is cited as `UPGRADES.md`.

## Purpose

`main.go` calls `cli.Execute` and maps any error to exit code 1 (`main.go:9-13`). The CLI has three jobs:

- Create or validate settings (`init`).
- Run the server (`serve`).
- Read evidence from a running server over loopback HTTP (`query`, `projects`, `services`, `traces`).

Read commands never open DuckDB. They use HTTP GET only (`internal/cli/diagnostics.go:73`, `internal/cli/query.go:88`).

## Files

| File | Responsibility | Key symbols |
|---|---|---|
| `main.go` | Process entry, exit code | `main` |
| `internal/cli/root.go` | Root command, global flags, format resolution, `init`, error rendering, JSON encoder | `Execute`, `formatArgs`, `encode` |
| `internal/cli/serve.go` | `serve`, flag overrides, signal handling | `newServe` |
| `internal/cli/query.go` | Older whole-trace `query` command; shared URL and client helpers | `queryBase`, `queryClient`, `newQuery`, `runQuery`, `printPage` |
| `internal/cli/diagnostics.go` | Scoped commands, response validation, rendering | `addDiagnostics`, `diagnosticCommand`, `printDiagnostics` |
| `internal/cli/doc.go` | Package comment | none |
| `internal/config/config.go` | Load, validate and create `ots.json` | `Settings`, `Dir`, `Runtime`, `Load`, `Init`, `developmentDir` |
| `internal/config/doc.go` | Package comment | none |
| `internal/tests/cli/root_test.go` | `init` formats, invalid flags | `TestInitOutput`, `TestInvalidFlags` |
| `internal/tests/cli/query_test.go` | `query` output and failures | `runCLI`, `TestQueryModes`, `TestQueryTerminalText`, `TestQueryFailure` |
| `internal/tests/cli/diagnostics_test.go` | `projects list` against a fake server | `TestDiagnosticCLI` |
| `internal/tests/cli/serve_test.go` | Built binary, SDK export, restart, scoped reads | `build`, `start`, `TestServeSDK`, `TestBusyStore`, `TestScopedRestart` |
| `internal/tests/config/config_test.go` | Defaults, overlay, invalid settings | `TestInit`, `TestRejectInvalidConfig`, `TestRuntime` |

## Data flow

### Command tree

```text
ots [--ai | --user] [--fmt[=text|json|ndjson]]
  init
  serve          --port --database
  query          --port --trace-id --service --from --to --error --limit --cursor
  projects list  --port --project --unassigned --service --limit --cursor --last --since --until
  services list  same flags as projects list
  traces list    same flags as projects list
  traces get ID  --port --project --unassigned --service --limit --cursor
```

- `projects`, `services` and `traces` are groups with no `RunE` (`diagnostics.go:20-25`).
- All four diagnostic commands come from one constructor, switched on `kind`. `traces get` is kind `spans` (`diagnostics.go:22-37`).
- Cobra also adds `help` and `completion`. There is no version command.

### Output format resolution

| Input | Result | Source |
|---|---|---|
| No flag, or `--user` | `text` | `root.go:39,41` |
| `--ai` without `--fmt` | `ndjson` | `root.go:26-28` |
| `--fmt=X`, any case | X, even with `--ai` or `--user` | `root.go:25-31` |
| Bare `--fmt` | `json` | `root.go:42` |
| `--fmt json` (space form) | Rewritten to `--fmt=json` before parsing | `root.go:90-107` |
| `--ai --user` | Error | `root.go:40` |

- The value of `--user` is never read. It exists only to conflict with `--ai`.
- `formatArgs` stops rewriting at `--` (`root.go:93-95`).

### A diagnostic read

1. For `traces get`, lowercase and parse the ID with `trace.TraceIDFromHex` before any request (`diagnostics.go:52-59`).
2. `queryBase` loads settings, applies an explicit `--port`, checks 1-65535 and returns `http://127.0.0.1:PORT` (`query.go:21-33`).
3. Copy only changed flags into the query string. `--unassigned` is sent as `unassigned=true` (`diagnostics.go:64-72`).
4. GET `/api/diagnostics/{projects|services|traces|traces/ID}` with a 30 s total timeout and no redirect following (`diagnostics.go:73-77`, `query.go:35-37`).
5. Any status other than 200 becomes `diagnostic read: HTTP N` (`diagnostics.go:82-84`).
6. Decode into `server.Diagnostics`, then validate the envelope, scope and rows.
7. Render to stdout.

### Time selection

- The CLI does not parse `--last`, `--since` or `--until`. It forwards the strings (`diagnostics.go:65-69`).
- The server's `window` parses `--last` as an unsigned integer plus lowercase `s`, `m`, `h` or `d`. It rejects zero and values reaching before the Unix epoch (`internal/server/diagnostics.go:52-62`).
- `--since` and `--until` must both be present, cannot be combined with `--last`, and must match a UTC pattern ending in `Z` (`internal/server/diagnostics.go:43-49`, `internal/server/query.go:24`).
- With no selector, the server uses the last 15 minutes (`internal/server/diagnostics.go:51`).

### Response validation (`diagnostics.go:85-98`)

- **Envelope:** exactly one JSON document, non-null `rows`, `type` is `complete`, `kind` matches, `returned` equals the row count, `limit` is 1-100, and `truncated` agrees with `next_cursor`.
- **Scope:** `service`, `trace_id` and `project` must equal the request.
- **Rows:** checked inside `printDiagnostics` for every format before anything is written (`diagnostics.go:104-141`).
  - Project is compared for every kind except `traces`; service only for `services` and `spans` (`diagnostics.go:112-113`).
  - Trace rows carry no project or service, so their scope cannot be checked.

### Rendering

| Format | Diagnostics | `query` |
|---|---|---|
| `text` | One line per row, `No matches` when empty, then `Next: CURSOR` | Tab-separated table, then `Next: QUERYSTRING` |
| `json` | Indented `{rows, complete}` | Indented server document |
| `ndjson` | Rows, then the completion record | Rows only; the last row gains a `next` key |

- Diagnostic rows stay `json.RawMessage`, so integers and nested objects survive (`internal/server/diagnostics.go:18`, `diagnostics.go:145-151`).
- The completion is decoded into a struct and re-encoded. Fields unknown to the CLI build are dropped (`diagnostics.go:85-90,151`).
- Free-text names are printed with `%q`, which escapes terminal control characters.
- `encode` uses Go's default HTML escaping, so `<`, `>` and `&` appear as `\u003c`, `\u003e` and `\u0026` (`root.go:109-118`).

### Errors and exit codes

- Every returned error gives exit code 1. There are no distinct codes for bad input, not found or server unavailable.
- Errors go to stderr as `Error: ...`, or as `{"error": ...}` when `--ai`, JSON or NDJSON is in effect (`root.go:80-86`).
- Cobra's own error and usage printing is off (`root.go:22-23`).

### Settings

- The directory is `developmentDir` if set at link time, otherwise `~/.config/dashboard` (`config.go:28-37`, `taskfiles/build.yml:14`).
- Defaults are port 24750 and `./otel-store.duckdb`, applied only when the file is missing (`config.go:24-26,40-50`).
- `Load` rejects unknown fields, trailing data, bad ports and blank paths (`config.go:52-74`).
- `Init` creates the file exclusively with mode 0600 and never overwrites it (`config.go:77-97`).

## Contracts and invariants

- Global flags work before or after the subcommand.
- `--fmt` overrides `--ai`.
- A failed diagnostic read writes nothing to stdout, because validation finishes before the first write. A stdout write error midway can still leave partial output.
- Every successful diagnostic `--ai` read ends with one completion record, including zero rows.
- `--project ""` and `--service ""` are sent and rejected by the server. `--unassigned` is the only way to select a missing namespace (`internal/server/diagnostics.go:74-83`).
- The server rejects unknown query parameters (`internal/server/diagnostics.go:89-90`). A new CLI flag sent to an older server therefore fails instead of being ignored.
- Cursors are opaque to the CLI. The server binds kind, scope, trace ID, limit and bounds (`internal/server/diagnostics.go:101-132`).
- The limit cap of 100 is repeated in `diagnostics.go:91`, `internal/server/diagnostics.go:86` and `internal/database/scope.go:57`.

## Tests that pin this behaviour

| Test | Pins |
|---|---|
| `TestInitOutput` | Seven flag combinations and their formats |
| `TestInvalidFlags` | `--ai --user`, `--fmt xml` and extra arguments fail with empty stdout |
| `TestQueryModes` | Flag position, large integers, `next` only on the last NDJSON row |
| `TestQueryTerminalText` | No escape or carriage-return bytes in `query` text |
| `TestQueryFailure` | Bad ID, HTTP 500, redirect, bad JSON, refused connection, trailing data |
| `TestDiagnosticCLI` | `projects list` in three formats; scope mismatch, bad envelope, HTTP 500 and offline failures |
| `TestServeFlags` | Invalid `serve` flags |
| `TestServeSDK` | SDK export through the built binary, restart, `query` against a real server |
| `TestBusyStore` | A second process cannot open the same store |
| `TestScopedRestart` | Five scoped identities, cursors, partial traces and an empty result after restart |
| `TestInit`, `TestRejectInvalidConfig`, `TestRuntime` | Settings creation, overlay and rejection |

Not covered by CLI tests:

- `--last`, `--since` and `--until` passed through the CLI.
- Text output for `services list`, `traces list` and `traces get`.
- The "row outside diagnostic scope" and invalid-row errors.
- An invalid trace ID on `traces get`.
- A group without a verb, or with an unknown verb.
- The content of stderr. Tests only check that it is not empty.

## What sections 2-6 will touch

### Section 2: gaps against the contract

| Requirement (`UPGRADES.md`) | Current state |
|---|---|
| `attributes list` with typed filters (30) | Missing. No attribute filter flag exists. |
| `traces list` by time or error (31) | Time only. There is no `--errors` flag; `query --error` exists on the older surface. |
| `traces get` with parents, links, status, events, attributes (31) | Present in JSON/NDJSON through `parent_id` and `otlp`. Text omits parent, duration, events, links and attributes (`diagnostics.go:139`). |
| `metrics list`, `metrics points` (32) | Missing |
| `logs list`, `search`, `correlated`, `get` (33-34) | Missing |
| Exactly one time selector (36) | Not required. The server defaults to 15 minutes. |
| RFC3339 bounds (36) | Only the `Z` form is accepted; numeric offsets are rejected. |
| Validate IDs before reading (37) | Done for the positional trace ID. No span ID or log ID input exists. |
| `--trace-id` required with `--span-id` (37) | Neither flag exists on diagnostic commands. |
| Stable order, bounded pages (38) | Done. The default is 50; agent recipes should pass `--limit 20`. |
| Completion record on every `--ai` query (39) | Done for diagnostics. |
| Completion contents (39) | Has bounds, scope, limit, returned, truncated and cursor. Lacks `evidence` and source information. |
| Cursor binding (40) | Done for current inputs. Literal text, filters and metric name are not selection inputs yet. |
| Reject `--last` with a cursor (40) | Done by the server. |
| Resume with returned bounds (40) | Accepted, but optional: omitted bounds are restored from the cursor (`internal/server/diagnostics.go:113-116`). |

**Steps to add a noun and verb today**

1. Add the noun to the loop in `addDiagnostics`, or register a separate group (`diagnostics.go:18-27`).
2. Set `Use`, `Args` and flags. The current branch is only "spans or not" (`diagnostics.go:34-42`).
3. Map kind to path and positional argument (`diagnostics.go:50-59`).
4. Add new flags to the forwarded key list (`diagnostics.go:65`).
5. Add a `printDiagnostics` case (`diagnostics.go:120-140`).
6. Register the route and extend `selection`, `Evidence` and `diagnosticRow` on the server (`internal/server/server.go:34-37`, `internal/server/diagnostics.go:67,201`, `internal/database/scope.go:56`).

**Reusable as is:** `Execute`, `formatArgs`, `encode`, `queryBase`, `queryClient`, the `server.Diagnostics` envelope and the JSON/NDJSON output branches.

**Hard-coded to spans or `EvidenceRow`:**

- Every row is decoded into `database.EvidenceRow` (`diagnostics.go:107-110`).
- The local `traceID` is set only for kind `spans`. A `--trace-id` flag echoed in the completion would fail the scope check (`diagnostics.go:51-58,94`).
- A project-scoped read of a new kind fails unless each row has a top-level `project` (`diagnostics.go:112`).
- `server.Completion` has no fields for filters, literal text, metric name, span ID or evidence (`internal/server/diagnostics.go:22-34`).

Inference: one small definition per command (path, arguments, flags, row check, text line) would remove these branches before six or more kinds are added.

### Section 3: metrics

- **Seams:** `metrics list` and `metrics points METRIC_NAME`, plus help text that says "trace store" and "Receive OTLP traces" (`root.go:21`, `serve.go:21`).
- **Reusable:** raw row passthrough keeps integer and double text distinct if the server emits them distinctly.
- **Blocks:** metric names are case-sensitive and may contain `/`. The only existing positional path is built by string concatenation (`diagnostics.go:58`), so a name needs escaping or a query parameter.
- No CLI flag controls receiver limits or redaction.

### Section 4: catalog and observed data

- **Seams:** `attributes list` and a separate catalog command.
- **Blocks:** group help says "Read observed ... from the local server" (`diagnostics.go:20`). An offline catalog lookup would not use the HTTP path or the completion's time bounds.
- The completion `kind` can separate catalog results from observed ones. The names are undecided.

### Section 5: logs

- **Seams:** four `logs` verbs, `--errors`, `--min-severity`, `--trace-id` and `--span-id`.
- **Reusable:** Cobra's `MarkFlagsMutuallyExclusive`, already used at `root.go:40`; OpenTelemetry's `TraceIDFromHex` and `SpanIDFromHex`.
- **Blocks:**
  - `EvidenceRow.Error` is a boolean (`internal/database/scope.go:32`). A log row with a string `error` field would fail to decode.
  - `logs search --fmt json` reads `json` as the format, leaving no search text (`root.go:96-102`). `logs search --fmt=ndjson -- json` is unambiguous.
  - Search text beginning with `-` needs `--`.

### Section 6: comparisons and agent skill

- **Seams:** summary and comparison commands. Two windows need four bounds; the current flags hold one window.
- **Reusable:** the completion record and `--ai`.
- **Blocks:**
  - A skill cannot query the binary's version or its supported commands.
  - F-CLI-1 lets a missing verb look like success.
  - F-CLI-2 hides the reason for a rejected query.
- By file time, both `bin/ots` and `bin/release/*` predate `diagnostics.go`. Rebuild before testing recipes.

## Findings

**F-CLI-1, high. A missing or unknown verb exits 0.** `diagnostics.go:20-25`
- **Scenario:** `ots --ai traces lst` or `ots --ai traces` prints help text on stdout and returns success. Cobra checks unknown subcommands only at the root (`args.go:35`), and `ExecuteC` turns the resulting help request into a nil error (`command.go:1152-1154`). An agent gets exit 0, non-JSON output and no completion record. Confirmed from source, not executed.
- **Fix:** give each group a `RunE` that returns an error for a missing or unknown verb.

**F-CLI-2, medium. The server's error message is discarded.** `diagnostics.go:82-84`, `query.go:97-99`
- **Scenario:** a bad `--last`, a reused cursor and `--limit 0` all print `diagnostic read: HTTP 400`. The server body does have an `error` field, but its text is also generic (`internal/server/query.go:22-23,52-61`).
- **Fix:** return specific server messages and include a size-limited `error` value in the CLI error.

**F-CLI-3, medium. An unhandled kind renders as empty text with exit 0.** `diagnostics.go:120-140,152-160`
- **Scenario:** a new kind is added without a `printDiagnostics` case. Rows are not validated, and text mode prints neither rows nor `No matches`. No current kind triggers this.
- **Fix:** add a default case that returns an error.

**F-CLI-4, low. Error format depends on where parsing stops.** `root.go:81`
- **Scenario:** `ots projects list --bogus --ai` reports plain text because parsing stops before `--ai`. `ots --ai unknown` does the same because Cobra fails before parsing flags.
- **Fix:** detect `--ai` and `--fmt` from the raw arguments when rendering errors.

**F-CLI-5, low. Invalid settings block reads that specify a port.** `query.go:22-28`
- **Scenario:** a blank `database_path` in `ots.json` makes `ots projects list --port 24751` fail, although reads do not use that path.
- **Fix:** skip loading settings when `--port` is set.

**F-CLI-6, low. The CLI does not check the returned limit or bounds.** `diagnostics.go:91-98`
- **Scenario:** a server that ignores `--limit 20` or `--since` and returns a consistent envelope is accepted. The current server does not do this.
- **Fix:** compare `limit`, `since` and `until` with the request when those flags are set.

**F-CLI-7, low. Repeating equivalent bounds with a cursor can fail.** `internal/server/diagnostics.go:117,129-130`
- **Scenario:** the first page uses `--since 2026-01-01T00:00:00.000Z`. The cursor stores `2026-01-01T00:00:00Z`. Repeating the original flag with `--cursor` returns HTTP 400 because the strings are compared before normalization. Using the returned bounds works.
- **Fix:** normalize `since` and `until` before comparing selections.

**F-CLI-8, low. Response size is not limited.** `query.go:100`, `diagnostics.go:86-87`
- **Scenario:** a page of up to 100 spans with large OTLP payloads is held fully in memory. Rows are capped, bytes are not.
- **Fix:** set a page byte limit on the server and a matching reader limit in the CLI.

**F-CLI-9, low. Two read contracts cover the same traces.** `query.go:39-85`, `diagnostics.go:29-102`
- **Scenario:** `ots --ai query` with no matches prints nothing and exits 0, while `ots --ai traces list` prints a completion record. Their time flags, default windows, cursors and scope rules also differ.
- **Fix:** move the error filter to `traces list`, then remove `query`; `UPGRADES.md:9` does not require compatibility.

# Investigation skill map

Abbreviations: `S` = `.pi/skills/lakehouse-debug/SKILL.md`, `R` = `.pi/skills/lakehouse-debug/references/query-recipes.md`, `U` = `docs/otel/UPGRADES.md`, `N` = `docs/otel/otel.md (verified against OpenTelemetry).md`. Other paths are relative to `/mnt/storage/projekter/mixed/otel-store`.

## Purpose

The Lakehouse skill tells an agent how to diagnose a C# application through a read-only telemetry CLI. `U:10` transfers its investigation workflow, not its launcher, SQLite access, `.lakehouse` directory or PostgreSQL configuration. The README documents the trace-only `ots` product that exists today.

This map lists the skill contract, compares it with the current source, and identifies what sections 2-6 must add. No commands, tests or servers were run. The Lakehouse C# implementation is outside this repository, so its behaviour is known only from the skill text.

## Files

| File | Responsibility | Key content |
|---|---|---|
| `.pi/skills/lakehouse-debug/SKILL.md` | Trigger, launcher, command choice, output fields, cursor rules, reporting rules | `S:3-6` trigger, `S:36-55` choice, `S:57-76` discovery, `S:102-118` paging, `S:120-135` evidence |
| `.pi/skills/lakehouse-debug/references/query-recipes.md` | Command table, flag rules, nine recipes, findings format | `R:8-23`, `R:37-56`, `R:58-202`, `R:204-214` |
| `.pi/skills/lakehouse-debug/agents/openai.yaml` | Agent UI metadata | Display name, short description, default prompt (`:2-4`), `allow_implicit_invocation: true` (`:7`) |
| `README.md` | User documentation for build, configuration, ingestion, `query` and scoped diagnostics | `README.md:48-85` for `query`, `README.md:87-118` for diagnostics |

Source used to verify what exists:

| File | Relevant symbols |
|---|---|
| `internal/cli/diagnostics.go` | `addDiagnostics`, `diagnosticCommand`, `printDiagnostics` |
| `internal/cli/root.go` | `--ai`, `--user`, `--fmt`, error output |
| `internal/server/diagnostics.go` | `Completion`, `continuation`, `window`, `selection`, `readDiagnostics`, `diagnosticRow` |
| `internal/database/scope.go` | `Scope`, `Position`, `EvidenceRow`, `scoped`, `Evidence` |
| `internal/database/queries/{discover,summaries,details}.sql` | Identity, trace-list and span queries |

## Data flow

Lakehouse: CLI, then `CWD/global.config.yaml`, then an existing SQLite store opened read-only (`S:17-19`, `S:32-34`).

ots today:

1. The CLI validates the trace ID, reads the port from settings or `--port`, and copies changed flags into a query string (`internal/cli/diagnostics.go:49-72`).
2. It sends a GET to `/api/diagnostics/{projects,services,traces}` or `/api/diagnostics/traces/{trace_id}` (`internal/server/server.go:34-37`).
3. `selection` rejects unknown, repeated and empty parameters, checks the cursor, and resolves the time window (`internal/server/diagnostics.go:67-134`).
4. `Evidence` applies scope first and fetches `limit+1` rows (`internal/database/scope.go:44`, `:56-75`).
5. The server returns `rows` and `complete`. The CLI checks the page and scope before printing (`internal/cli/diagnostics.go:85-98`).
6. `--ai` prints each row, then the completion record (`internal/cli/diagnostics.go:145-151`).

The prerequisite therefore changes: Lakehouse needs a readable store file, while ots needs a running server (`README.md:89-91`).

The skill's investigation flow is: narrowest known clue, compact candidates, one exact record, related evidence, completion metadata, then report (`S:11-13`, `S:74-76`, `S:120-135`).

## Contracts and invariants

Status values: **today** = in ots source, **partial** = present with a difference, **section N** = still needed, **do not transfer** = Lakehouse-specific.

### Commands

| Item | Source | Status |
|---|---|---|
| `logs list`: recent logs with no stable clue | `S:38`, `R:10` | Section 5 |
| `logs search TEXT`: literal text; valid first query | `S:39-40`, `R:11` | Section 5 |
| `logs correlated`: trace ID and window required, span ID optional | `S:41-42`, `R:12` | Section 5 |
| `logs get LOG_ID`: direct lookup, no prior list | `S:43`, `R:13` | Section 5 |
| `traces list`: executions by time or error | `S:44-45`, `R:14` | Partial: no error filter (`internal/cli/diagnostics.go:39-48`). Section 2 |
| `traces get TRACE_ID`: span page, no window, no span-ID filter | `S:46-47`, `R:17`, `R:151` | Today (`internal/cli/diagnostics.go:34-37`) |
| `metrics list`: persisted identities and shapes | `S:49`, `R:15` | Section 3 |
| `metrics points METRIC_NAME`: exact case-sensitive name and window | `S:51-53`, `R:16` | Section 3 |
| `projects list`, `services list` | Not in skill; `U:30` | Today |
| `attributes list` | Not in skill; `U:30` | Section 2 |

### Flags, bounds and predicates

| Item | Source | Status |
|---|---|---|
| `--last` with positive integer and lowercase `s`, `m`, `h`, `d` | `R:41` | Today (`internal/server/diagnostics.go:52-62`) |
| `--since` inclusive, `--until` exclusive, RFC3339 | `R:42` | Partial: only UTC timestamps ending in `Z` (`internal/server/query.go:24`, `:147`) |
| Exactly one time selector required | `R:39` | Partial: conflicts are rejected, but no selector means 15 minutes (`internal/server/diagnostics.go:46`, `:51`). Section 2 |
| `--limit` 1-200 | `R:10`, `R:14-15` | Partial: 1-100, default 50 (`internal/server/diagnostics.go:68`, `:86`) |
| Agent default of 15 minutes and 20 rows | `S:59-60` | Section 6 (recipe text) |
| `--cursor` | `S:104-106` | Today |
| `--errors` for traces: a stored span has ERROR status | `R:49-50` | Section 2. The `error` field already uses `status = 2` (`internal/database/queries/summaries.sql:1`) |
| `--errors` for logs: ERROR severity or stored error code | `R:49` | Section 5 |
| `--min-severity TRACE\|DEBUG\|INFO\|WARN\|ERROR`, exact uppercase | `S:67-68`, `R:44` | Section 5, plus FATAL (`U:79`) |
| `--errors` conflicts with `--min-severity` | `S:67`, `R:45` | Section 5 |
| `--trace-id`, `--span-id` on log list, search and correlation; span requires trace | `R:44-46` | Section 5 |
| `traces list` accepts only `--errors` beyond time, paging and output | `R:46` | Superseded by scope and attribute filters (`U:30`) |
| No project, target, context-kind or service filter | `S:72`, `R:47` | Do not transfer. Project and service filters exist |
| `--ai` emits deterministic NDJSON | `S:28` | Today (`internal/cli/root.go:26-28`) |
| Metrics accept only `--ai` | `S:50`, `R:55` | Do not transfer (`U:19`) |
| Trace, span and log IDs: nonzero hex, 32/16/32 characters | `S:80-81`, `S:99` | Trace ID today (`internal/cli/diagnostics.go:53`). Span and log filters: section 5 |

### Output fields

| Item | Source | Status |
|---|---|---|
| Compact log: `log_id`, `event_time`, `trace_id`, `span_id`, `severity`, `event_name`, `body`, `error_code`, `operation` | `S:70-71` | Section 5 |
| Compact trace: `trace_id`, `latest_start`, `observed_span_count`, `has_error` | `S:71-72` | Partial: `trace_id`, `start_ns`, `span_count`, `error`, `partial` (`internal/server/diagnostics.go:211-217`) |
| Full log: `record_id`, `ingestion_id`, timestamps, context, severity, event/body, `attributes_json`, producer IDs, `resource`, `instrumentation_scope`, `omissions` | `S:88-91` | Section 5 |
| Nested JSON values are objects, not encoded strings | `S:90` | Today for spans through `otlp` (`internal/server/page.go:27-44`) |
| Promoted fields stay in full attributes under stored keys | `S:90-91` | Section 5. Spans keep the full payload (`internal/database/store.go:73-82`) |
| Metric point: record and ingestion IDs, timestamps, descriptor, aggregation data, sanitized attributes, resource, scope | `S:94-96` | Section 3 |
| Span: timing, parent, status, events, links, attributes | `S:98`, `R:20` | Today: columns plus the `otlp` envelope |
| Completion: `since`, `until`, `next_cursor`, `truncation` | `S:104`, `S:127` | Today as `since`, `until`, `next_cursor`, `truncated` (`internal/server/diagnostics.go:22-34`) |
| Completion: `evidence` flags | `S:127`, `S:129` | Section 2; no field exists |
| Completion: `configuration_source` = `postgres` or `yaml_outage` | `S:131`, `R:212` | Do not transfer. `U:39` asks for actual source information |

### Cursor rules

| Item | Source | Status |
|---|---|---|
| Reuse command, text, filters, limit and exact returned UTC range | `S:104-106`, `R:52-53` | Today. ots also restores bounds if they are omitted (`internal/server/diagnostics.go:113-119`) |
| `--last` conflicts with a cursor | `S:105-106` | Today (`internal/server/diagnostics.go:105`) |
| `traces get`: reuse trace ID and limit, no window | `S:113` | Today (`internal/server/diagnostics.go:93`, `:102`) |
| `metrics points`: also reuse the metric name | `S:117-118`, `R:56` | Section 3 |
| Cursor is neither authentication nor a snapshot | `S:114-115` | Today (`README.md:117`) |
| Finish paging a relevant range before widening it | `S:113-114`, `R:200` | Section 6 |

### Evidence limits and reporting

| Item | Source | Status |
|---|---|---|
| Empty page does not prove absence | `S:75-76`, `R:130-131` | Section 6. Empty reads already return a completion record |
| `HistoricalMetricCompletenessUnknown`: stored points do not prove full history | `S:129-130`, `R:91-92` | Section 3 |
| Severity, error code and span status are distinct signals | `S:125`, `R:50` | Section 5 |
| Correlation shows shared context, not cause or order | `S:126`, `R:151-152` | Section 6 |
| Keep redacted values redacted | `S:128` | Sections 3 and 5; no redaction exists today |
| Report bounds, text, filters, IDs, times, observed fields, labelled inference, completion metadata, gaps, confidence and one next check | `S:122-135`, `R:204-214` | Section 6 |
| Diagnose only unless a fix is requested | `S:134-135` | Section 6 |
| Never initialize, migrate, retain, write or record a query | `S:32-34` | Today: diagnostics use GET only |
| Report a missing prerequisite instead of building | `S:28-30` | Section 6 |

### Recipes

| Recipe | Lakehouse steps | Status |
|---|---|---|
| Just-reproduced problem (`R:58-72`) | `logs list --last 5m --limit 20`, then `logs get` | Section 5 commands, section 6 text |
| Just-produced metric (`R:74-92`) | `metrics list --last 15m`, then `metrics points` | Section 3, then 6 |
| Known code or message (`R:94-106`) | `logs search --last 30m`, then `logs get` | Section 5, then 6 |
| Recent errors or warnings (`R:108-118`) | `--errors`, or `--min-severity WARN`, then the unfiltered list | Section 5, then 6 |
| Known log ID (`R:120-131`) | `logs get` directly | Section 5, then 6 |
| Known trace or span (`R:133-152`) | `logs correlated --last 30m --limit 30`, then `traces get` | Trace half today; logs section 5 |
| Discover a trace (`R:154-164`) | `traces list --last 30m`, optional `--errors`, then `traces get` | Today without `--errors` |
| Startup or database (`R:166-176`) | Unfiltered `logs list --last 15m --limit 30`; never start with `--errors` | Section 5, then 6 |
| Operation or source member (`R:178-189`) | `logs search --last 1h --limit 30` | Section 5, then 6 |
| Intermittent failure (`R:191-202`) | `logs list --last 1h --limit 50`; compare passing and failing records | Section 5, then 6 |
| Project discovery, exemplar traversal, regression comparison | Not in skill; `U:90` | Section 6; project discovery works today |

### Do not transfer

- `mise exec -- dotnet run --project ../lakehouse.csproj --no-build` (`S:23-26`, `R:25-32`).
- The `.lakehouse` working directory and `global.config.yaml` (`S:17-19`, `R:34`, `R:208`).
- Direct SQLite access and the PostgreSQL seeding and `db initialize` warnings (`S:32-34`).
- `configuration_source` values (`S:131`).
- The statement that no project or service filter exists (`S:72`, `R:47`, `R:188`).

### Contradictions

| Topic | Skill | `UPGRADES.md` or current source |
|---|---|---|
| Metric output | `--ai` required (`S:50`, `R:55`; also `N:52`) | `--ai` is not a requirement (`U:19`) |
| Project and service filters | Must not be invented (`S:72`) | Required (`U:16-17`) and implemented |
| Severity | TRACE to ERROR (`S:68`) | Adds FATAL and unspecified (`U:79`) |
| Log error predicate | ERROR severity or stored code (`R:49`) | `N:54`: severity number 17 or higher, ERROR span status, or an exception event. Left open at `U:100` |
| Page cap | 200 (`R:10`) | Source uses 100. `U:99` leaves new limits open |
| Recipe limits | 30 and 50 in some recipes (`R:140`, `R:148`, `R:172`, `R:185`, `R:197`) | Start at 20 (`U:38`) |
| First window | 5 or 30 minutes in some recipes (`R:64`, `R:100`, `R:114`) | 15 minutes when no narrower clue exists (`U:91`) |
| Time selector | Required (`R:39`) | Required by `U:36`; source defaults to 15 minutes |
| Retention | Missing data may be outside retention (`S:76`) | ots has no automatic retention (`README.md:128`) |
| Completion shape | Lists fields only | The `U:45` example has no `kind`; the source always emits it (`internal/server/diagnostics.go:24`) |

### Items that `UPGRADES.md` omits

- Field names for compact trace rows, metric list rows and metric point rows. `U:78` covers logs only.
- `--trace-id` and `--span-id` as filters on `logs list` and `logs search` (`R:44-45`). `U:34` mentions them for correlation.
- Search over error message and bounded cause message/stack text (`R:103-104`). `U:33` says "including" but does not name them.
- Exact uppercase severity tokens (`S:67-68`).
- Finish a relevant page before widening (`S:113-114`).
- Repeat an unfiltered list when error and warning filters find nothing (`R:117-118`).
- Do not start startup investigations with `--errors` (`R:168`). `U:90` names the recipe but not this rule.
- Compare records from passing and failing periods (`R:200-202`).
- `traces get` has no span-ID option (`S:47`, `R:151`).
- `agents/openai.yaml`. `U:89` lists only `SKILL.md` and `query-recipes.md`.
- Timestamp representation for new rows: `event_time` in the skill, integer `start_ns` in ots.

## Tests that pin this behaviour

| Test | What it pins |
|---|---|
| `internal/tests/cli/diagnostics_test.go:14` `TestDiagnosticCLI` | Text default, NDJSON completion record, JSON override, and empty stdout with stderr output for wrong scope, malformed page, HTTP 500 and offline server |
| `internal/tests/server/diagnostics_test.go:10` `TestDiagnosticScope` | Cursor continuation; rejection of changed kind, project, service, limit and `--last`; invalid IDs and bounds; 404 outside scope |
| `internal/tests/cli/serve_test.go:189` `TestScopedRestart` | Two namespaces, unassigned and a literal "unassigned" project after restart; scoped counts, `partial`, paging, and a zero-match completion |
| `internal/tests/database/query_test.go:120` `TestScopedEvidence` | Scope applied before trace summary; `partial` on list and detail |
| `internal/tests/cli/root_test.go:12`, `:48` | Output flag precedence and invalid flags |

No test covers the skill files or README examples. In the diagnostic tests listed above, I found no case for equal-timestamp paging or for an RFC3339 offset.

## What sections 2-6 will touch

### Section 2: query contract

- Seams: `diagnosticCommand` flags, the `selection` parameter list, `Completion`, `Scope`, `Evidence`, and `summaries.sql`.
- Reusable as is: `window`, the lookahead row, the NDJSON printer, and scope checks. The cursor stores the whole encoded query (`internal/server/diagnostics.go:132`), so any new accepted parameter is bound automatically.
- Blocks: no `evidence` field, no trace error filter, no attribute discovery or typed filters. `selection` rejects empty values (`:75`), so an attribute filter for an empty string needs its own encoding.
- Decisions: required selector or 15-minute default, page cap, timestamp offsets, trace row names.

### Section 3: metrics

- Seams: a metrics route in `handler`, metric tables, new `Evidence` kinds, `diagnosticRow`, and `printDiagnostics`.
- Reusable: scope, window, completion and cursor handling. The metric name can be a query parameter so the cursor binds it.
- Blocks: `Position` holds only project, service, ID and start time (`internal/database/scope.go:19-22`). `metrics list` also needs a unique key covering name, unit and shape. No redaction exists.

### Section 4: catalog and observed telemetry

- The skill has no catalog concept, so there is no contract to port.
- Seam: a separate offline catalog command. Observed commands must continue to read stored data only (`U:69-73`).

### Section 5: logs

- Seams: a logs route, a log table with generated IDs, four log commands, and the filter rules above.
- Reusable: scope, time bounds, completion, and trace ID validation.
- Blocks: undecided error predicate, deduplication and redaction (`U:99-100`). Shared errors say "trace not found" and "could not read traces" (`internal/server/query.go:23`, `:59`).

### Section 6: comparisons and skill

- Seams: `.pi/skills/otel-debug/SKILL.md`, `references/query-recipes.md`, and optionally `agents/openai.yaml`.
- Reusable: the selection order, evidence rules, recipes and findings format after replacing the launcher and retention wording.
- Blocks: recipes depend on commands from sections 2, 3 and 5. The skill has no comparison workflow. Installed binaries are stale (F-SKILL-1).

## Findings

**F-SKILL-1, high. The linked and built binaries do not contain the diagnostic commands.**
- Evidence: `~/.local/bin/ots` links to `bin/ots`. A byte search found no `api/diagnostics` in `bin/ots`, `bin/release/ots` or `bin/release/otel-store`. The two `ots` files also lack `v1/traces`. All three predate `internal/cli/diagnostics.go`. `bin/` is git-ignored, so this is the state of this machine only.
- Failure: `U:89` tells the skill to use the installed binary and not build. On this machine every scoped recipe would fail.
- Fix: rebuild before section 6 acceptance, and have the skill check that the required command exists first.

**F-SKILL-2, medium. The diagnostic CLI discards the server's error reason.**
- Evidence: `internal/cli/diagnostics.go:82-84` returns only `diagnostic read: HTTP <code>`. The server sends a JSON `error` value (`internal/server/diagnostics.go:141-143`).
- Failure: an agent cannot tell a changed cursor from a bad timestamp or limit. For 404 it does not see "trace not found".
- Fix: decode a bounded error body and include its message; give validation failures specific messages.

**F-SKILL-3, medium. Trace discovery can omit activity that service discovery counts.**
- Evidence: `internal/database/queries/summaries.sql:5` filters on the earliest matching span. `internal/database/queries/discover.sql:3` counts every span starting in the window. `README.md:108-109` documents the difference.
- Failure: a trace starts 20 minutes ago and records an error one minute ago. `services list --last 15m` counts the new span, but `traces list --last 15m` does not return the trace.
- Fix: select traces with any matching span in the window, or report this limitation in `evidence`.

**F-SKILL-4, medium. Completion records cannot state evidence limits.**
- Evidence: `Completion` has no `evidence` field (`internal/server/diagnostics.go:22-34`), although `S:127` and `U:39` require one.
- Failure: an empty result is `returned: 0` with no warning that data may be missing, so an agent can report absence.
- Fix: add an always-present `evidence` array in section 2 and define its values per command.

**F-SKILL-5, medium. `traces list` cannot filter by error.**
- Evidence: the registered flags have no `--errors` (`internal/cli/diagnostics.go:39-48`), and `selection` rejects unknown parameters (`internal/server/diagnostics.go:89-90`). The older `query` command has `--error`, but it uses whole-trace service matching rather than project scope (`internal/cli/query.go:78-81`).
- Failure: the trace recipe at `R:163` cannot be run within a project; the agent must page through all traces.
- Fix: add a scoped `--errors` filter before paging and bind it to the cursor.

**F-SKILL-6, low. Valid RFC3339 offsets are rejected.**
- Evidence: `internal/server/query.go:24` accepts only a `Z` suffix, while `U:36` and `R:42` say RFC3339. The README documents the restriction (`README.md:111`).
- Failure: `--since 2026-12-29T12:00:00+01:00` returns HTTP 400.
- Fix: accept offsets and normalize to UTC, or specify UTC `Z` in the section 2 contract.

**F-SKILL-7, low. Reusing the original timestamp text with a cursor can fail.**
- Evidence: the first request stores normalized bounds (`internal/server/diagnostics.go:129-132`), but a resumed request compares the supplied text before normalizing it (`:113-119`).
- Failure: `10:00:00.000Z` is stored as `10:00:00Z`. Repeating the original bounds with the cursor returns HTTP 400. Omitting them or using the returned bounds works.
- Fix: normalize supplied bounds before comparing the selection.

**F-SKILL-8, low. The README does not document diagnostic rows or routes.**
- Evidence: `README.md:69-71` lists fields and routes for the older API only. `README.md:113` names just `rows` and `complete`.
- Failure: a recipe author must read Go source to learn `partial`, `unassigned`, `span_count` and the completion fields.
- Fix: add a field table when section 2 fixes the row names.

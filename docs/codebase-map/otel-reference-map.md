# OpenTelemetry reference map

Paths are relative to `/mnt/storage/projekter/mixed/otel-store`. Citation aliases:

- `REF` = `docs/otel/otel.md (verified against OpenTelemetry).md`
- `CAT` = `docs/otel/OpenTelemetry standard catalog (appendix).md`
- `UP` = `docs/otel/UPGRADES.md`
- `SKILL` = `.pi/skills/lakehouse-debug/SKILL.md`
- `RECIPES` = `.pi/skills/lakehouse-debug/references/query-recipes.md`

The upstream claims in these files (spec text, crate behaviour, semconv renames) were not checked against the network. "Verified" in the file names is the documents' own claim.

## Purpose

`docs/otel` holds reference material written for a different, Rust-based project ("lake"). It is not a specification of this Go repository. UP:11 says to use "Receiver coverage" and "Attributes to promote" as checklists and to treat Rust details and custom instruments as examples.

- REF: receiver, query, redaction and storage rules, plus a custom `lake.*` catalog.
- CAT: a semantic-convention name dictionary generated 2026-12-05 (CAT:3).
- `01_*` to `06_*`: tier subsets of CAT that record the other project's priorities.

## Files

| File | Responsibility | Key content |
|---|---|---|
| `otel.md (verified against OpenTelemetry).md` (237 lines) | Rules and checklists | Baseline 7-16, process model 37-43, security 45-49, query contract 51-60, `lake.*` logs 62-108, metrics 110-165, Rust notes 167-177, receiver coverage 179-199, Rust gaps 201-205, promoted attributes 207-219, project mapping 221-225, open decisions 231-237 |
| `OpenTelemetry standard catalog (appendix).md` (790 lines) | Name dictionary | Events 13-49, spans 51-100, metrics 102-780, deprecated names 782-790 |
| `01_AI.md` | Tier 2, gen-ai/mcp/a2a | 26 metrics, 16 spans, 11 events |
| `01_JVM.md` | Tier 3, JVM | 27 metrics |
| `02_K8S.md` | Tier 3, Kubernetes | 137 metrics |
| `02_RUNTIMES.md` | Tier 2, Node.js/V8/CPython/Go | 31 metrics |
| `03_DOTNET.md` | Tier 2, .NET | 36 metrics, 5 spans |
| `03_SERVERLESS_MESSAGING.md` | Tier 3, FaaS and brokers | 13 metrics, 12 spans, 6 events |
| `04_INFRA.md` | Tier 2, container and dns | 14 metrics |
| `04_VENDOR.md` | Tier 3, Azure and AWS | 2 metrics, 1 span, 1 event |
| `05_CICD.md` | Tier 2, CI/CD | 5 metrics, 2 spans |
| `05_OTHER.md` | Tier 3, ASP.NET auth, GraphQL, feature flags | 22 metrics, 1 span, 1 event |
| `06_BROWSER.md` | Tier 2, browser | 5 events |

## Data flow

No code reads these documents. A search of `internal`, `scripts`, `taskfiles`, `Taskfile.yml`, `mise.toml` and `go.mod` for `semconv`, `registry` and `weaver` found nothing, so there is no generator or loader. The intended flow (REF:229) is registry YAML, then a dictionary, then labels and unit validation in the receiver.

## Contracts and invariants

### Transport and responses

| Rule | Source | Current Go trace receiver |
|---|---|---|
| OTLP/HTTP Protobuf and JSON on `/v1/traces`, `/v1/metrics`, `/v1/logs` | REF:41 | Traces only; both encodings (`internal/otlp/receiver.go:20-21,27`) |
| OTLP/gRPC MUST be accepted | REF:41 | Absent. UP:101 says it is not required initially |
| `none` and `gzip`; also `zstd` | REF:41 | `gzip` and `identity`; others get 415 (`receiver.go:61-62`) |
| 64 MiB recommended default, compressed and decompressed; 413 above it | REF:47 | 4 MiB wire, 16 MiB decoded, 413 (`receiver.go:22-23,66-67,76-77`) |
| Dropped records return success with `partial_success` counts | REF:42 | Not used; one invalid span rejects the batch with 400 (`receiver.go:83-85,99-118`) |
| 429/503 with `Retry-After` | REF:42 | Implemented (`receiver.go:46-48`) |
| Replace invalid UTF-8 with U+FFFD | REF:48 | Not implemented; JSON with invalid UTF-8 is rejected (`internal/otlp/json.go:22`) |
| Bind to loopback only by default | REF:46 | Outside this area |

### Receiver coverage checklist (REF:183-199)

Anything not stored as a column must be kept elsewhere, never dropped (REF:181).

| Level | Fields |
|---|---|
| Resource | attributes, dropped count, `entity_refs[]` (type, id_keys, description_keys, schema_url), schema_url |
| Scope | name, version, attributes, dropped count, schema_url |
| AnyValue | string, bool, int64, double, bytes, array, kvlist at any depth, empty |
| Span | IDs, trace_state, flags, name, kind, times, attributes, events, links, status, all dropped counts, `type` (OTLP 1.12) |
| LogRecord | time, observed time, severity number and text, body (any AnyValue), attributes, dropped count, flags, trace/span ID, event_name |
| Metric | name, description, unit, metadata, exactly one data type |
| Gauge | int or double value, attributes, start/time, exemplars, flags |
| Sum | as Gauge, plus temporality and `is_monotonic` |
| Histogram | count, optional sum/min/max, bucket counts, explicit bounds, exemplars, flags, temporality |
| Exponential histogram | scale, zero count and threshold, positive/negative offset and buckets, count, sum, min, max, exemplars, flags, temporality |
| Summary | count, sum, quantile values |
| Exemplar | filtered attributes, time, value, trace ID, span ID |
| Profiles | store raw or return `Unimplemented`; no schema. Deferred by UP:101 |

Go bindings `go.opentelemetry.io/proto/otlp v1.12.0` (`go.mod`) already include span `type` (`trace.pb.go:567`) and `entity_refs` (`resource.pb.go:57`). The Rust version-skew decision at REF:204 therefore does not apply. The module also contains `metrics` and `logs` packages.

### Identity, IDs and duplicates

- `log_id` is 32 hex characters generated by the store; OTel log records have no ID (REF:59).
- Logs with empty or all-zero trace/span IDs are valid and stored with NULL. Spans with zero IDs are invalid (REF:59).
- Event time falls back to observed time when `time_unix_nano` is 0 (REF:56).
- Spans deduplicate on `(trace_id, span_id)`; logs use a content hash or accept duplicates (REF:43). No rule exists for metric points.
- Missing project identity goes to an "unassigned" bucket and is never dropped (REF:224).

### Attributes to promote (REF:211-219)

| Feature | Attributes |
|---|---|
| Identity | `service.name`, `.namespace`, `.version`, `.instance.id`, `deployment.environment.name`, `telemetry.sdk.*` |
| Errors | `exception.type/.message/.stacktrace`, `error.type`, span status, `code.function.name`, `code.file.path`, `code.line.number` and legacy aliases |
| Performance | span kind/type/name/duration, `http.route`, `http.request.method`, `http.response.status_code`, `db.system.name`, `db.operation.name`, `db.query.summary`, `rpc.method`, `messaging.operation.type`, `gen_ai.*` |
| Host, client, flags, VCS/CI | see REF:216-219 |

Legacy code attributes to normalise: `code.filepath`, `code.namespace`, `code.lineno` (REF:57), plus `code.filename` (REF:171). Legacy `deployment.environment` is not mentioned in REF, but the store already falls back to it (`internal/database/identity.go:36-39`).

### Error predicates

| Source | Logs | Traces |
|---|---|---|
| REF:54 | `severity_number >= 17`, or an `exception` event/record exists. Error code is not included | span status ERROR, or an `exception` event |
| RECIPES:49-50 | ERROR severity or a stored error code | trace contains an ERROR-status span |
| SKILL:125, UP:80 | severity, error code and span status are distinct signals | same |
| Current Go | no logs | `bool_or(status = 2)` only (`internal/database/queries/summaries.sql:1`, `traces.sql:4`) |

UP:100 leaves this open. Exceptions can arrive as span events or as log records, and `logs/dup` senders emit both (REF:174).

### Severity

- Filter on `severity_number`, not `severity_text`. Number 0 is valid and matches only when no severity filter is set (REF:54).
- FATAL is 21-24 (REF:54). REF:170 gives the Rust mapping TRACE 1, DEBUG 5, INFO 9, WARN 13, ERROR 17. Using these as filter thresholds is an inference; REF states a threshold only for `--err`.

### Redaction

- Apply at ingest and make it configurable (REF:46).
- Default targets: `db.query.text`, `process.command_args`, `http.request.header.*`, `url.full`, `url.query`, `user.*`, `enduser.*`, `gen_ai.input.messages`, `gen_ai.output.messages`, log `body` (REF:49).
- UP:52 extends this to raw payloads and promoted fields. No redaction code exists under `internal`.

### Metric semantics

- Temporality: store DELTA/CUMULATIVE per point set. Rates must be correct on reset, described as "start time changes" (REF:192). UP:59 requires per-series detection.
- `NO_RECORDED_VALUE`: store it and render a gap, not zero (REF:197, UP:63). It is a bit mask with value 1, tested with `flags & mask` (`metrics.pb.go:157,167`).
- Summary: store, never synthesise (REF:195); never average quantiles across series (UP:62).
- Histogram and percentile estimation: no document gives a method. UP:87 only requires that the method be reported. REF:127 lists SDK default millisecond buckets and semconv seconds boundaries; these are emitter settings, but they show that resolution depends on the sender's bounds.
- Exemplars: the Rust SDK never emits them; the receiver must still store those from other SDKs (REF:176).

### Rust- or project-specific statements (do not port as requirements)

| Lines | Content |
|---|---|
| REF:11-13, 22, 33-35 | Rust crate versions; "supported" partly means "Rust can emit it" |
| REF:38-40 | `otel serve`, local socket, `otel.lock`, read-only file fallback, spool |
| REF:60 | `insta` snapshots |
| REF:62-108, 110-165 | `lake.*` events and metrics, except the standard names listed among them |
| REF:167-177 | Rust emission notes. General parts: code attribute normalisation, the exception signal migration, storing exemplars |
| REF:201-205 | Rust gaps. General part: JSON fixtures for hex IDs, lowerCamelCase keys, integer enums and 64-bit integers as strings |
| REF:223 | `lake.pm.project.id` override; UP:101 defers overrides |

### Catalog structure

| Section | Rows | Columns |
|---|---|---|
| `## 1. Events` | CAT:19-49 | Event name, Stability, Registry, Area, Summary |
| `## 2. Span definitions` | CAT:57-100 | Span type, Kind, Stability, Registry, Area |
| `## 3. Metrics` | area summary CAT:106-134, then 28 `### <area> (<n>)` tables | Name, Instrument, Unit, Stability, Description |
| `## 4. Deprecated names` | CAT:786, 788, 790 | No table: three comma-separated lines, `**Metrics (90):**`, `**Events (13):**`, `**Spans (10):**` |

Counts obtained by parsing every row:

| Item | Claimed | Counted | Breakdown |
|---|---|---|---|
| Metrics | 505 | 505 | 53 stable, 66 release candidate, 386 development; matches CAT:104 |
| Spans | 44 | 44 | 5 stable, 2 release candidate, 37 development |
| Events | 31 | 31 | 1 stable, 1 release candidate, 29 development |
| Deprecated | 113 | 113 | 90 + 13 + 10, all unique |

- All 28 area headings match their row counts. No duplicate names within a kind, no current name shared between kinds, and no deprecated name that is also current for its kind.
- Instruments: 246 updowncounter, 125 counter, 73 gauge, 61 histogram.
- Units and names are wrapped in backticks. Units are UCUM and include `1`, `%`, `By/s`, `rpm` and annotations such as `{request}`.
- Span kinds: 20 client, 12 internal, 9 server, 2 producer, 1 consumer. Registries: spans 28 core, 16 genai; events 14 core, 11 genai, 6 client-side.
- Every definition row has five cells and there are no escaped pipes. Names contain only `[a-z0-9_.]`.

**Parseability.** Sections 1-3 parse with a line-based parser keyed on headings; I did this for the counts above. Three traps: the area summary table at CAT:106 precedes the first `###` heading, metric rows have no registry column, and section 4 needs separate handling.

**Missing data.** Deprecated replacements; metric attributes; int/double value type; full descriptions (58 metric and 12 event texts end in `…`).

**Provenance.** Generation date, core "v1.45.0 + main @ 2026-12-04", and three registry URLs (CAT:3-7). There is no commit SHA, no version for the GenAI or client-side registries, and no per-row version.

**Tier files.** All 374 rows have nine columns: name, kind, support, what it captures, replaces deprecated, basis, function type, Catalog, Connected. The kind cell combines signal, instrument and unit, for example ``metric histogram `s` ``. Every row matches CAT on name, instrument, unit or kind, and stability. `replaces deprecated` is `-` in every row. They cover 313 metrics, 37 spans and 24 events, and add no facts for a snapshot.

## Tests that pin this behaviour

No test covers the documents or catalog. Related Go tests:

- `internal/tests/otlp/receiver_test.go:97` `TestExport`, `:115` `TestReject` (4 MiB wire and 16 MiB decoded limits, 415 at `:129`), `:153` `TestOverload` (429), `:185` `TestCommitFailure` (503).
- `internal/tests/database/store_test.go:58` `TestReopenAndRetry`, `:100` `TestIdentityMigration`.
- `internal/tests/database/query_test.go:120` `TestScopedEvidence` and `internal/tests/server/diagnostics_test.go:10` `TestDiagnosticScope`.

`TestReject` must change if limits move toward REF:47.

## What sections 2-6 will touch

**Section 2, query contract**
- Reusable: ID rules (REF:59), window and cursor semantics (REF:53), compact row field lists (REF:56).
- Do not copy: abbreviated names (`--cur`, `--err`, `--sev`, `logs corr`, `logs show`), socket or file fallback, "Metrics require `--ai`". UP:19-20, 26 and 30-34 override them.
- Blocks: `--errors` needs the predicate decision.

**Section 3, metrics**
- Reusable: coverage checklist, Go bindings v1.12.0, transport limits and slot handling in `receiver.go`.
- Seams: `Receiver` and `valid` accept only trace requests (`receiver.go:27,99`); `decodeJSON` is trace-typed (`json.go:18`).
- Blocks: exemplar IDs in JSON (F-OTELREF-1), redaction defaults, reset rule, metric point deduplication.

**Section 4, catalog**
- Reusable: CAT sections 1-3 for name, instrument, unit, stability and area.
- Blocks: alias lookup lacks targets (F-OTELREF-2); snapshot is not reproducible (F-OTELREF-3).
- Shape check, inferred: counter = monotonic Sum; updowncounter = non-monotonic Sum; gauge = Gauge; histogram = Histogram or exponential histogram. Report differences as mismatches, not errors.

**Section 5, logs**
- Reusable: LogRecord checklist, NULL correlation IDs, time fallback, severity rules.
- Blocks: hex IDs in JSON (F-OTELREF-1), body redaction versus search (F-OTELREF-4), error predicate, log deduplication.

**Section 6, comparisons and skill**
- Reusable: gap and Summary rules; UP:87 reporting requirements.
- Blocks: no percentile method (F-OTELREF-6); no full reset rule (F-OTELREF-7).
- The skill should cite this repository's commands, not REF's.

## Findings

**F-OTELREF-1 (high): the JSON decoder would corrupt log and exemplar IDs if reused.** `internal/otlp/json.go:53-57` hex-decodes IDs only for `Span` and `Span.Link`. Other bytes fields pass to `protojson` as base64. A 32-character hex trace ID is also valid base64 and decodes to 24 wrong bytes. Logs and exemplars sent as JSON would then fail validation or never correlate. REF:205 requires hex. This is latent, because only traces are accepted today.
Fix: include `LogRecord` and `Exemplar` in the ID check and add JSON fixtures for both.

**F-OTELREF-2 (high): deprecated names have no replacements.** CAT:786-790 lists names only, and all 374 tier rows have `-` under `replaces deprecated`. CAT:784 asks for a normalised alias and UP:69-70 needs alias lookup, neither of which can be built from this data. Guessing by similarity is unsafe: `gen_ai.client.token.usage` is deprecated while CAT lists several separate token metrics.
Fix: extract replacements from the registry YAML; until then, mark names deprecated with "replacement unknown".

**F-OTELREF-3 (medium): catalog provenance is not reproducible.** CAT:5-7 pins core to "main @ 2026-12-04" without a SHA and gives no version for the other two registries. No generator exists in the repository. A regenerated snapshot cannot be compared reliably with this one.
Fix: record repository, SHA and version per registry in the embedded snapshot.

**F-OTELREF-4 (medium): redaction defaults conflict with log search and promoted fields.** REF:49 redacts log `body`, `user.*` and `enduser.*`. REF:56 returns `body`, REF:217 promotes `user.id`/`enduser.id`, and UP:33-34 and UP:78 require body search and a full sanitized body. Whole-body redaction would make `logs search` useless; none would store secrets.
Fix: define pattern-based body sanitising and an explicit rule for user IDs before section 5.

**F-OTELREF-5 (medium): redaction targets omit exception text.** REF:49 does not list `exception.message` or `exception.stacktrace`, while REF:57 indexes them and REF:214 promotes them. A connection string in an exception message would be stored and searchable.
Fix: apply the same value sanitiser to exception text, span status messages and log bodies.

**F-OTELREF-6 (medium): no percentile estimation method is defined.** Neither REF nor UP covers interpolation, the open-ended last bucket, exponential buckets, or merging different bounds. Two implementations could report different p95 values for the same data.
Fix: specify the method in the section 6 plan, return the containing bucket bounds, and refuse to merge incompatible bounds.

**F-OTELREF-7 (medium): the reset rule is incomplete.** REF:192 mentions only a changed start time. A sender that omits or does not update start time would produce a negative rate after a restart.
Fix: also treat a decrease in a monotonic cumulative value as a reset, and report which signal was used.

**F-OTELREF-8 (medium): three different error predicates.** See "Error predicates". The same data gives different `--errors` results under each source; for example, an INFO log with an error code matches RECIPES:49 but not REF:54.
Fix: decide per signal and return the matched signals with each row, as UP:80 asks.

**F-OTELREF-9 (low): references to files that do not exist here.** REF:5 and REF:229 call the appendix `otel-semconv-catalog.md`. Every tier file cites `support-order.md` and `05_PROJECT_METRICS.md` (for example `01_AI.md:3`). REF:3, 62 and 110 cite other absent files.
Fix: correct the appendix name and mark the rest as external.

**F-OTELREF-10 (low): tier coverage is incomplete and one header is wrong.** `04_INFRA.md:3` describes hardware metrics, but the file contains only container and dns rows. The tiers omit 192 metrics (http, rpc, db, hardware, nfs, openshift, otel, process, system, vcs), 7 spans and 7 events, including `exception`.
Fix: build the snapshot from CAT only.

### Other contradictions

| Topic | Statement A | Statement B |
|---|---|---|
| Query access | REF:39: socket, then direct read-only file | UP:20: through the server |
| Metrics output | REF:52: `--ai` required | UP:19: not a requirement |
| gRPC | REF:41: MUST | UP:101: not required initially |
| Project | REF:223: maps `(service.namespace, service.name)` | UP:16: project is `service.namespace` alone |
| Feature flags | REF:218: promote `feature_flag.*` | `05_OTHER.md:3`: use a custom attribute instead |
| Browser attributes | `06_BROWSER.md:3`: promote `browser.*` regardless | UP:71: no column per convention |
| Catalog use | CAT:9: "apply their instrument and unit" | UP:69: never rewrite measurements silently |
| Duplicate exceptions | REF:174: deduplicate `logs/dup` pairs | UP:80: keep separate log IDs for multiple events on one span |

The last pair is compatible if deduplication applies only to a span event and its log copy, not to two logs.

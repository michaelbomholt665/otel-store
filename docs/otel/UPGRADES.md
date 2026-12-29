# OTEL Store upgrades for AI-assisted debugging

Status: requirements checklist, not a list of shipped features. Proposed commands use `ots` as shorthand. See the [README](../../README.md) for commands that work today.

The goal is to let an agent measure a problem, inspect supporting evidence and verify a change. Prioritize metrics and read-only CLI access over visualization. Distinguish projects from services. Keep the Go binary, local OTLP/HTTP server and DuckDB store.

## Baseline and references

- [Current design](../superpowers/specs/2026-12-29-otel-store-design.md): traces only. The app is less than a day old. Backward compatibility is not a requirement yet, including for `query`. Revisit it after more than a few days of actual use, once we know which interfaces people and scripts rely on.
- [Lakehouse skill](../../.pi/skills/lakehouse-debug/SKILL.md) and [query recipes](../../.pi/skills/lakehouse-debug/references/query-recipes.md): transfer the investigation workflow, not the C# launcher, SQLite access, `.lakehouse` directory or PostgreSQL configuration.
- [Receiver and store rules](<otel.md (verified against OpenTelemetry).md>): use “Receiver coverage” and “Attributes to promote” as checklists. Treat Rust details and custom project instruments as examples, not dependencies.
- [Standard catalog](<OpenTelemetry standard catalog (appendix).md>): snapshot of 505 metrics, 44 span definitions, 31 named events and 113 deprecated names. Do not add tier subsets to these counts. This is not an attribute allowlist.

## 1. Scope evidence and protect stored data

- [x] Use resource `service.namespace` for `--project` and `service.name` for `--service`. Preserve version, instance and environment. Keep missing namespaces discoverable as unassigned. Never infer a project from a service name alone.
- [x] Apply scope before grouping, counting, correlating or paging. Carry it through detail lookups and cursors. Flag partial traces when known. A project filter is not authorization.
- [x] Migrate existing stores without losing spans. Recover identity from retained resources when available. Run migrations during server setup, never from a diagnostic query.
- [x] Keep human-readable text as the terminal default. The global `--ai` flag selects NDJSON unless `--fmt` overrides it. Use `--ai` in agent query recipes, not as a requirement for metrics commands. Get representative telemetry and working queries first, then refine terminal output.
- [x] Add a separate read-only command surface through the server. Never start writers, initialize storage, run retention or ingest diagnostic queries. Return a nonzero exit and stderr diagnostics on failure. Never emit a success record for a failed read.

**Check:** Send `api` spans from two namespaces and one without a namespace. Verify scoped results, detail, continuations and unassigned discovery after restart. Update CLI fixtures when the intended behavior changes.

## 2. Transfer the Lakehouse query contract

Proposed names follow the skill rather than the older abbreviated Rust commands. These are new interfaces, not instructions to run today.

| Commands | Evidence and bounds |
|---|---|
| `projects list`, `services list`, `attributes list` | Discover observed identities, attribute locations, keys, types and counts within a window. Support scoped, typed attribute filters. |
| `traces list`, `traces get TRACE_ID` | Discover compact execution summaries by time or error. Fetch ordered spans by exact ID, including parents, links, status, events and attributes. Keep children with missing parents. |
| `metrics list`, `metrics points METRIC_NAME` | Discover observed names, units and aggregation shapes. Fetch complete points by exact case-sensitive name and time. |
| `logs list`, `logs search TEXT` | Return compact candidates by time or literal text. Search safe diagnostic fields, including body, event, error code, operation and source member. |
| `logs correlated`, `logs get LOG_ID` | Require a time window and trace ID for correlation. Allow an optional span ID. Fetch one full record directly by its own stable ID. |

- [ ] Require one selector for bounded queries: `--last` with a positive integer and `s`, `m`, `h` or `d`, or RFC3339 `--since` and `--until`. Use inclusive start and exclusive end. Exact trace and log lookups need no discovery query.
- [ ] Validate nonzero hexadecimal IDs before reading: 32 characters for traces and proposed log IDs, 16 for spans. Never broaden a failed lookup. Require `--trace-id` with `--span-id`.
- [ ] Use deterministic NDJSON with stable ordering and a unique tie-breaker. Keep discovery compact. Preserve integer precision and nested objects in detail output. Bound pages and document caps. Start agent recipes at 20 rows, not the maximum.
- [ ] End every successful new `--ai` query with one completion record, even on zero matches. Include effective UTC bounds when applicable, scope, limit, returned count, truncation, next cursor and evidence limitations. Report actual source information, not Lakehouse configuration labels.
- [ ] Bind cursors to the command, IDs, scope, bounds, literal text, filters, metric name and limit as applicable. Reject changed selections and `--last` with a cursor. Resume with returned UTC bounds. A fixed window does not guarantee a database snapshot.

Example successful empty response for the proposed `metrics list` contract:

```json
{"type":"complete","project":"lakehouse","since":"2026-12-29T11:30:00Z","until":"2026-12-29T11:45:00Z","limit":20,"returned":0,"truncated":false,"next_cursor":null,"evidence":["HistoricalMetricCompletenessUnknown"]}
```

**Check:** Test empty, truncated, resumed and failed reads separately. Reject a cursor reused for another project. Verify equal timestamps do not skip records on a static dataset.

## 3. Receive native metrics first

- [ ] Add `POST /v1/metrics` with OTLP JSON, Protobuf and gzip. Reuse receiver safeguards for logs. Bound compressed and expanded input. Apply redaction before persisting any copy, including raw payloads and promoted fields.
- [ ] Check the Go bindings against the receiver reference. Preserve resource and scope metadata, schema URLs, dropped counts and typed nested values. Report unsupported fields and omissions. Do not assume the previous Rust receiver limitations apply to Go.
- [ ] Preserve metric name, description, unit, metadata, source identity, point attributes, start and sample times, flags and exemplars. Keep integer and double values distinct.

| OTLP data | Required treatment |
|---|---|
| Gauge | Keep sampled values. Do not treat them as counters. |
| Sum | Preserve monotonicity and delta/cumulative temporality. Detect resets per series before calculating rates. |
| Histogram | Preserve explicit bounds, counts, temporality and optional sum/min/max. |
| Exponential histogram | Keep scale, zero threshold/count, both offsets and both bucket arrays, totals and temporality. |
| Summary | Preserve count, sum and supplied quantiles. Never average quantiles across series. |
| Exemplars and flags | Keep time, value, filtered attributes and optional trace/span IDs. Treat `NO_RECORDED_VALUE` as a gap, not zero. |

**Check:** Round-trip all five shapes through ingestion, restart and CLI. Include a reset, a missing sample, a custom name and an exemplar. Verify the exemplar resolves only within the selected scope.

## 4. Separate known definitions from observed telemetry

- [ ] Accept valid custom and future names without registry changes. Preserve received names, units and types. Use the catalog for descriptions, stability and alias lookup, never to rewrite measurements silently.
- [ ] Distinguish catalog search from observed metric and attribute discovery. Show mismatches between expected and received shapes. Keep deprecated aliases searchable without double-counting.
- [ ] Promote frequently filtered identity, timing, status and correlation fields. Retain the remaining sanitized data without one column per convention.

**Check:** Query an unknown metric, a deprecated name and a catalog entry never emitted. Only actual measurements belong in observed results.

## 5. Add logs and connect evidence

- [ ] Add `POST /v1/logs`. Preserve event and observed timestamps, numeric and textual severity, structured body, event name, attributes, flags, resource, scope and optional trace/span IDs. Accept independent logs without trace IDs.
- [ ] Return log ID, event time, correlation IDs, severity, event name, bounded body preview, error code and operation for discovery. Include full sanitized body, ingestion identity, resource, scope, attributes and omissions on exact lookup.
- [ ] Keep `--errors` separate from `--min-severity`. Reject their combination. Filter by numeric severity, not display text. Extend the skill's TRACE through ERROR thresholds with FATAL. Preserve unspecified severity without assigning a level.
- [ ] Distinguish an error code on an INFO log from an ERROR span. Document which signals matched. Preserve separate log IDs for multiple events on one span.
- [ ] Follow exemplar → trace → span → logs when IDs exist. Keep trace-only logs at trace level. Never infer a link from timestamps alone.

**Check:** Include structured logs, an INFO record with an error code, FATAL, missing IDs and two logs on one span. Verify redacted data stays redacted in discovery, search and detail.

## 6. Measure changes and ship the agent skill

- [ ] Add bounded server-side summaries for throughput, errors, latency percentiles and slow operations. Distinguish sampled span statistics from native metrics. Report units, population, sample count, gaps and estimation methods. Reject incompatible aggregation shapes.
- [ ] Compare explicit before/after windows with matching scope, workload and filters. Report missing evidence rather than treating missing samples as improvement.
- [ ] Create `.pi/skills/otel-debug/SKILL.md` and `references/query-recipes.md` beside it as commands become available. Use the installed binary and existing server. Report missing prerequisites instead of building or changing the application.
- [ ] Port recipes for recent reproductions, known messages or IDs, warnings, startup/database failures, operation or source clues, intermittent failures and newly emitted metrics. Add project discovery, exemplar traversal and regression comparisons.
- [ ] Start with the narrowest known clue. Otherwise use 15 minutes and 20 candidates. Widen to one hour, then one day only when justified. Inspect one relevant record first. Check completion metadata before claiming coverage.
- [ ] Report query context, exact bounds, filters, IDs, timestamps and observed values. Separate inference from observation. State confidence, omissions, retention limits and one next check. Diagnose only unless asked to change code.

**Check:** Run the recipes against a fixture with a known regression and a missing interval. Require reproducible citations. An empty page must not become a claim that nothing happened.

## Decisions still open

- Choose a pinned registry generator or a maintained embedded snapshot. Keep lookup offline and record provenance.
- Set new page and payload limits, redaction defaults, retention policy and log deduplication semantics. Current storage has no automatic retention.
- Resolve differing error predicates in the skill and receiver notes, including exception events and application-defined codes. Document the final behavior per signal.
- Decide separately on profiles, OTLP/gRPC, arbitrary SQL and project overrides. None is required for the initial CLI workflow.
- Keep a correlated waterfall as a secondary UI goal. Do not block metrics or agent access on it.

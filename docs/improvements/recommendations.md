# Improvement recommendations

Based on the seven maps in [docs/codebase-map](../codebase-map/) at commit a9d7b33, 2026-12-31. Codes such as F-CLI-1 refer to the Findings section of the matching map.

**Confirmed by running code for this review:** F-CLI-1 (a mistyped verb exits 0), F-CLI-4 (plain-text errors with `--ai`), the driver error behind F-STORAGE-1, and the failing gates in F-TESTS-1 and F-TESTS-2. The other findings come from reading source, and their maps say how each was checked.

## Do before plan 02

**A1. Make `task check` pass, in one separate change.** (F-TESTS-1, F-TESTS-2, F-TESTS-3, F-TESTS-6, F-STORAGE-9)
Tests, `go vet` and module verification pass. Formatting, golangci-lint (101 issues), staticcheck, struct alignment and SQL lint fail. New problems would be hidden among these.
- Pass `main.go internal` to golines and gofumpt instead of `.`, so they skip `.superpowers`.
- Remove `sqlc.yaml` and the sqlc tasks. The query files have no annotations, and three depend on a CTE that Go adds, so sqlc cannot process them.
- Use `$1` placeholders in `insert.sql`, so sqlfluff can parse it.
- Then format and fix the remaining lint errors.
- Verify: `task check` exits 0 on a clean checkout.

## Do together with a plan

**A2. Return 400 for span timestamps of 2^63 ns or more.** (F-STORAGE-1) With plan 03.
The driver rejects them, so the client gets 503 and retries data that can never be stored. Check the range in `valid` (`internal/otlp/receiver.go:99`).

**A3. Separate permanent from temporary save failures, and log the cause.** (F-INGEST-5, F-HTTP-2) With plan 03.
Every save error becomes 503, and every read error becomes "could not read traces". Nothing records the reason. Log to stderr with route and operation, without telemetry values. The real-server tests fail on any stderr output, so log real failures only.

**A4. Accept partly valid trace exports.** (F-INGEST-2) With plan 03.
One invalid span rejects the whole batch today. Plan 03 builds `partial_success` for metrics. Using it for traces means changing `TestReject`.

**A5. Replace invalid UTF-8 with U+FFFD.** (F-INGEST-4) With plan 05.
One bad byte in a log message rejects its whole export. Logs make this more likely than spans do.

**A6. Remove `query`, `/api/traces` and the unscoped cursor.** (F-CLI-9, F-HTTP-6) After plan 02.
Two contracts read the same traces with different scope, windows and cursors. A cursor from the older one can be reused with other filters and silently skip rows. Move the browser to the diagnostics reads first. UPGRADES does not require compatibility yet, and removal gets harder once scripts use `query`.

**A7. Make spans without `service.name` selectable.** (F-STORAGE-7, F-HTTP-7) With plan 02.
`services list` shows them, but no filter can select them. Add a selector like `--unassigned`.

## Measure first

**A8. Allow reads that do not block ingestion.** (F-STORAGE-2)
One connection serves all reads and writes. A slow list delays exports, and the fifth concurrent export gets 429. Plan 06 limits each read to 10 seconds. If exports still get 429 during normal queries, test a second connection for reads. Verify snapshot behavior and memory use before keeping it.

**A9. Store span resource and scope once.** (F-STORAGE-3)
Each span payload has its own copy. Plan 03 avoids this for metrics. Measure file size on real data before migrating spans.

**A10. Page the identity backfill by primary key.** (F-STORAGE-8)
Each batch searches the table again. This matters only for a large store from before migration 002. Plan 02 uses the better pattern for its own backfill.

## Small fixes

| Code | Fix | Findings |
|---|---|---|
| A11 | Report how many duplicate spans an export contained | F-STORAGE-6 |
| A12 | Allow 16 MiB for uncompressed exports too, or document the difference | F-INGEST-10 |
| A13 | Return 408 for an interrupted upload | F-INGEST-7 |
| A14 | Reject duplicate JSON keys instead of losing data | F-INGEST-9 |
| A15 | Read `--ai` and `--fmt` from the raw arguments when printing errors, so agents always get JSON | F-CLI-4 |
| A16 | Do not load settings for reads that set `--port` | F-CLI-5 |
| A17 | Accept a Host without a port when listening on port 80 | F-HTTP-9 |
| A18 | Run `go mod tidy` and add `go mod tidy -diff` to `task check` | F-TESTS-8 |
| A19 | Ignore `/.task/` and correct the `clean` description | F-TESTS-10 |
| A20 | Let tests use port 0 and read the URL from the readiness line | F-TESTS-9 |
| A21 | Add the configuration and templates for `scripts/docstore.py`, or remove it | F-TESTS-7 |
| A22 | Correct the appendix name in the OTel reference and mark links to files outside this repository | F-OTELREF-9 |

## Already in the plans

| Plan | Findings |
|---|---|
| [02 Query contract](../tasks/02-query-contract.md) | F-CLI-1, F-CLI-2, F-CLI-3, F-CLI-6, F-CLI-7, F-CLI-8, F-HTTP-3, F-HTTP-4, F-HTTP-5, F-HTTP-8, F-STORAGE-5, F-SKILL-2, F-SKILL-3, F-SKILL-4, F-SKILL-5, F-SKILL-6, F-SKILL-7, F-SKILL-8, F-TESTS-4, F-TESTS-5, F-OTELREF-8 |
| [03 Native metrics](../tasks/03-native-metrics.md) | F-INGEST-1, F-INGEST-3, F-INGEST-6, F-INGEST-8, F-STORAGE-4, F-OTELREF-1, F-OTELREF-4, F-OTELREF-5, F-OTELREF-7 |
| [04 Catalog](../tasks/04-catalog-vs-observed.md) | F-OTELREF-2, F-OTELREF-3, F-OTELREF-10 |
| [05 Logs](../tasks/05-logs-and-correlation.md) | F-INGEST-6, F-OTELREF-1, F-OTELREF-8 |
| [06 Comparisons and skill](../tasks/06-comparisons-and-agent-skill.md) | F-HTTP-1, F-SKILL-1, F-OTELREF-6 |

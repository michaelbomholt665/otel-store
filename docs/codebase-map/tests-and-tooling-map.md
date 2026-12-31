# Tests and tooling map

Checked on 2026-12-31 at commit a9d7b33 with a clean worktree. Installed tools match the pins in `mise.toml`.

## Purpose

- `internal/tests/**` holds every test in the repository: 34 test functions, or 64 tests including subtests.
- The Taskfile, linter and SQL configurations define the local gates. There is no `.github` directory, and no other CI configuration is tracked.
- `scripts/docstore.py` is a Markdown document store. No Taskfile, README or tracked document refers to it.

## Files

| File | Responsibility | Key symbols |
|---|---|---|
| `internal/tests/database/store_test.go` | Save, reopen, rollback, identity migration | `check`, `open`, `span`, `attr`, `export` (20-56) |
| `internal/tests/database/query_test.go` | Legacy trace and span queries, scoped evidence | `fixture` (22), `TestKeysets`, `TestLateChild`, `TestScopedEvidence` |
| `internal/tests/otlp/receiver_test.go` | Receiver encodings, rejection, overload, commit failure | `fixture`, `valid`, `binary`, `zip`, `post`, `check`, `counted` |
| `internal/tests/server/server_test.go` | Host check, no self-instrumentation | `store` (21), `counter` (53) |
| `internal/tests/server/query_test.go` | Legacy `/api/traces` contract | `request`, `seed`, `get`, `page` (23-63) |
| `internal/tests/server/diagnostics_test.go` | `/api/diagnostics/*` scope and cursors | `TestDiagnosticScope` |
| `internal/tests/server/web_test.go` | HTML list, detail, escaping, Next link | `TestBrowser`, `TestBrowserNext` |
| `internal/tests/cli/query_test.go` | `query` output modes and failures against a fake server | `runCLI` (15) |
| `internal/tests/cli/diagnostics_test.go` | Diagnostic output modes and failures against a fake server | `TestDiagnosticCLI` |
| `internal/tests/cli/root_test.go` | `init` output, flag conflicts | `TestInitOutput`, `TestInvalidFlags` |
| `internal/tests/cli/serve_test.go` | Real binary, SDK export, restart, locked store | `build`, `freePort`, `start` (38-113) |
| `internal/tests/config/config_test.go` | Settings creation, validation, defaults | `TestInit`, `TestRejectInvalidConfig`, `TestRuntime` |
| `Taskfile.yml` | `quick` and `check` sequences (22-42) | includes nine files from `taskfiles/` |
| `taskfiles/fmt.yml` | goimports, golines (120 columns), gofumpt | `default`, `file`, `check` |
| `taskfiles/lint.yml` | golangci-lint, staticcheck, betteralign | `golangci`, `staticcheck`, `align`, `align-fix` |
| `taskfiles/sql.yml` | sqlfluff and sqlc | `fmt`, `gen`, `lint` |
| `taskfiles/test.yml` | gotestsum; the full run uses `-race -count=1` | `default`, `changed` |
| `taskfiles/build.yml` | Release and development binaries, `go mod verify` | `default`, `dev`, `verify`, `release` |
| `taskfiles/security.yml` | gosec, opengrep, govulncheck, osv-scanner; not part of `check` | `code`, `deps`, `deps-changed` |
| `taskfiles/rules.yml`, `dev.yml`, `docs.yml` | go vet; tool install and binary link; doc listing | |
| `.golangci.yml` | Ten added linters, strict errcheck; wrapcheck is off for tests (30-33) | |
| `.sqlfluff` | DuckDB dialect, 120 columns | |
| `sqlc.yaml` | DuckDB engine, output `internal/database/dbgen` | |
| `mise.toml` | Pinned Go 1.27.5 and tools | |
| `go.mod` | Go 1.26.0; 10 direct and 38 indirect requirements | |
| `.gitignore` | Ignores `bin`, `.otel`, `*.duckdb`, `.env*`, `.pi/tasks`, `.pi/delegate`, `.superpowers` | |
| `scripts/docstore.py` | SQLite FTS5 document store and spec workflow | `Family`, `chunk_markdown`, `handle`, `run` |

## Data flow

There are four test levels. Every test package is external (`*_test`) and lives outside the package it tests.

| Level | How it starts | Black-box? |
|---|---|---|
| Receiver | `otlp.Receiver(func)` with `httptest.NewRecorder` | Yes, with a stub save function |
| Database | `database.Open` on a file in `t.TempDir()` | No. Also reads `spans` with raw SQL (store_test.go:80, 94, 140) |
| Server | `server.Handler(store(t), 24750)` in process, no socket | Mostly. `TestHost` reads `spans` directly (server_test.go:44) |
| CLI, fake server | `httptest.NewServer` plus `cli.Execute` in process | Yes |
| CLI, real server | `go build` into a temp directory, then `exec` | Yes while running. After `stop()` it opens the database file (serve_test.go:133, 257) |

`start` (serve_test.go:60-113) launches the real server:

1. It picks a free port, sets a temporary `HOME`, and adds `--port` and `--database`.
2. It waits for the readiness line on stdout and checks it exactly (89-103).
3. It returns the URL and a `stop` function that sends an interrupt and requires a zero exit.
4. Cleanup fails the test if the server wrote anything to stderr (84-86).
5. The process is killed after 30 seconds (65).

## Contracts and invariants

- `HOME` is redirected in every test that reads settings, so user configuration is never used.
- Any stderr output from `serve` fails the real-server tests (serve_test.go:84-86). Warnings added for redaction or omissions would trip this.
- The DuckDB engine version is pinned to `v2.0.1` (store_test.go:83).
- The path `migrations/001_spans.sql` is read directly by a test (store_test.go:105).
- Successful CLI calls must write nothing to stderr (query_test.go:18).
- Tests do not run in parallel, and none are skipped. There are no benchmarks, fuzz tests or `testdata` directories.
- `new(true)` in query_test.go:38 needs Go 1.26 or later.

### Dependencies

- Direct requirements: duckdb-go, cobra, otel, otlptracehttp, sdk, trace, proto/otlp, genproto rpc, grpc and protobuf. All ten are imported.
- `otel` and `otlptracehttp` are imported only by tests (server_test.go:12, serve_test.go:21).
- `proto/otlp` v1.12.0 already contains the metrics and logs messages and collector packages. `go list -deps` resolves both without new modules.
- `otlpmetrichttp` is not a known dependency, and `sdk/metric` is not in the module cache.
- `go mod tidy -diff` was not verified. It needs modules that are not cached, and I ran it with the proxy disabled.

### Gate results today

`task check` runs its steps in this order and stops at the first failure. It therefore fails at `fmt:check`. I ran the steps separately.

| Step | Result | Detail |
|---|---|---|
| `fmt:check` | Fail | In the repository: goimports 3 files, golines 22, gofumpt 10. Also lists files in `.superpowers` |
| `rules` (go vet) | Pass | |
| `lint:golangci` | Fail | 101 issues: wrapcheck 50, errcheck 33, noctx 13, staticcheck 3, errorlint 1, sqlclosecheck 1. 79 are in production code and 22 in tests |
| `lint:staticcheck` | Fail | server/query.go:22 and 23 (ST1012), cli/query_test.go:83 (ST1013) |
| `lint:align` | Fail | 11 structs in config, database and server |
| `sql:lint`, sqlfluff | Fail | 51 violations in the six query files, none in migrations |
| `sql:lint`, sqlc diff | Fail | "no queries contained in paths .../internal/database/queries" |
| `test` | Pass | 64 tests in 17.9 s with `-race -count=1` |
| `build` | Not run | It writes to `bin/`. The CLI tests compile the same main package successfully |
| `build:verify` | Pass | "all modules verified" |

`go test ./...` also passes. The CLI package takes about 13 s, because three tests each build the binary and start servers.

## Tests that pin this behaviour

| Behaviour | Test |
|---|---|
| First copy of a span wins; payload survives reopen | `TestReopenAndRetry` |
| A bad span rolls back the whole batch | `TestRollback` |
| Identity migration is atomic and repeatable | `TestIdentityMigration` |
| Legacy windows are start-inclusive and end-exclusive | `TestKeysets`, `TestBounds` |
| Equal start times page by ID | `TestLateChild`, `TestScopedRestart`, `TestDiagnosticScope` |
| Scope applies before counting; partial flag | `TestScopedEvidence`, `TestScopedRestart` |
| Cursor rejected for a changed kind, project, service, limit, or `last` | `TestDiagnosticScope` (diagnostics_test.go:33) |
| JSON, Protobuf, gzip, 4 MiB wire and 16 MiB expanded limits | `TestExport`, `TestReject` |
| Four concurrent requests; the fifth gets 429 before its body is read | `TestOverload` |
| 503 without the internal error text; no early acknowledgement | `TestCommitFailure` |
| Foreign hosts get 403 and store nothing | `TestHost` |
| Failed diagnostic reads leave stdout empty | `TestDiagnosticCLI` (diagnostics_test.go:40-48) |
| An empty diagnostic page still has one completion record | `TestScopedRestart` (serve_test.go:252-255) |

## What sections 2-6 will touch

### Section 2: query contract

- **Seams:** `TestDiagnosticScope`, `TestDiagnosticCLI` and `TestScopedRestart`.
- **Reusable as is:** `store`, `request`, `get`, `runCLI`, `build`, `start`.
- **Blocks:** Requiring one time selector breaks calls that omit it: server/diagnostics_test.go:22 and 41, and serve_test.go:215-235 and 252. If the CLI also validates it, cli/diagnostics_test.go:30 breaks too.
- **Fixtures needed:**
  - Spans exactly on the `since` and `until` bounds.
  - Attributes of each value type, for `attributes list` and typed filters.
  - A multi-page `services` result.
  - A completion record with the `evidence` field.

### Section 3: metrics

- **Seams:** new receiver, database, server and CLI tests beside the trace tests.
- **Reusable as is:** `zip` and `counted` (receiver), `open`, `check` and `attr` (database), all server helpers except `seed` and `page`, and all real-server helpers.
- **Needs a metric version:** `post` hard-codes `/v1/traces` (receiver_test.go:66). `check` decodes a trace response (81). `valid` and `binary` use the trace request type.
- **Blocks:** An SDK end-to-end test like `TestServeSDK` needs new modules. Hand-built `proto/otlp` messages do not.
- **Fixtures needed:**
  - All five metric shapes, with integer and double points.
  - A counter reset, a `NO_RECORDED_VALUE` point and a custom name.
  - An exemplar with hexadecimal IDs in JSON. `normalize` decodes hex only for `Span` and `Span.Link` (json.go:53), so this fixture should fail until that changes.
  - An exemplar whose trace is in another project.

### Section 4: catalog and observed telemetry

- **Reusable as is:** the section 3 metric fixtures.
- **Fixtures needed:** an unknown name, a deprecated name with its replacement, a catalog entry never sent, and a known name with the wrong unit or type.
- **Tooling:** a generated catalog needs a drift check. No current gate covers generated files except `sqlc diff`, which fails.

### Section 5: logs

- **Reusable as is:** the same helpers as section 3.
- **Blocks:** hex decoding for `LogRecord` IDs in JSON, as for exemplars.
- **Fixtures needed:**
  - Structured body, INFO with an error code, FATAL, and unspecified severity.
  - Logs with no IDs, with only a trace ID, and two on one span.
  - A secret value in the body, an attribute and the resource, checked in list, search and detail.

### Section 6: comparisons and skill

- **Reusable as is:** `build`, `start`, `runCLI` for running recipes against a real server.
- **Fixtures needed:** two windows with a known regression, a missing interval, matching and mismatched scope, and incompatible metric shapes.
- **Notes:** `.gitignore:3` ignores `*.duckdb`, so build the store by ingestion instead of committing one. `.pi/skills` is tracked, so a new skill directory there is not ignored.

## Findings

**F-TESTS-1 (high): `task check` fails, so it cannot gate new work.** Taskfile.yml:33-42. It stops at `fmt:check`; `lint` and `sql:lint` also fail. New violations from sections 2-6 would be hidden among the existing ones. Fix: clear the existing failures in one separate change before section 2.

**F-TESTS-2 (high): sqlc cannot generate or check anything.** sqlc.yaml:3-9, taskfiles/sql.yml:17-35. No query file has a `-- name:` annotation and `dbgen` does not exist, so `sqlc diff` fails. `task quick` runs `sql:gen` before its lint and test steps; `sqlc compile` fails with the same error, so I expect `quick` to stop there. sqlc 1.32.0 accepts the `duckdb` engine, so the engine is not the cause. Annotations alone are not enough: `discover.sql`, `summaries.sql` and `details.sql` read from `scoped`, a CTE that Go prepends (scope.go:44, 68-72). Fix: remove sqlc from the tasks, or annotate the files and move the CTE into them.

**F-TESTS-3 (medium): formatters process ignored snapshots.** taskfiles/fmt.yml:12-14 and 26-29. golines and gofumpt walk into `.superpowers`, which git ignores. `fmt:check` fails on those copies even when all tracked files are clean, and `task fmt` would rewrite them. Fix: pass `main.go internal` instead of `.`.

**F-TESTS-4 (medium): diagnostic window bounds are not tested.** discover.sql:3, summaries.sql:5. The boundary tests cover only the legacy query. Diagnostic tests use `last`, the default window or an invalid `since`. Changing `<` to `<=` in either file would pass every test. Fix: add spans exactly at `since` and `until` to a diagnostics test.

**F-TESTS-5 (medium): paging of `services` is not tested.** discover.sql:5, scope.go:68. Only `projects` is paged in tests (serve_test.go:219-230). A mistake in the service part of the cursor could skip or repeat services unnoticed. Fix: page through two services in one project with `limit=1`.

**F-TESTS-6 (low): sqlfluff cannot parse `insert.sql`.** insert.sql:2. It reports the `?` placeholders as unparsable, so that statement is not fully linted. The `$n` placeholders in the other files parse. Fix: use `$1` to `$13`.

**F-TESTS-7 (low): `docstore.py` cannot run in this repository.** scripts/docstore.py:1625 and 994. It needs `scripts/docstore.toml` and `docs/templates`, and neither exists. `docstore.py check` failed with "File or export failed: No such file or directory". Fix: add the configuration and templates, or remove the script.

**F-TESTS-8 (low): go.mod lists two unused modules.** go.mod:11 and 32. `go mod why -m` reports that `httpsnoop` and `otelhttp` are not needed. No gate checks for this. Fix: run `go mod tidy` and add `go mod tidy -diff` to `check`.

**F-TESTS-9 (low): the test port can be taken before use.** serve_test.go:48-59. `freePort` closes its listener before the server binds, so another process can claim the port and cause a rare failure. Fix: let tests request port 0 and read the URL from the readiness line. `serve` currently rejects port 0 (cli/serve.go:33).

**F-TESTS-10 (low): `.task` is not ignored.** .gitignore, taskfiles/security.yml:24-30. `security:deps-changed` uses `sources`, for which Task keeps checksums in `.task`. That directory would show up as untracked. The `clean` description (Taskfile.yml:45) also says it resets `task check`, which keeps no saved state. Fix: ignore `/.task/` and correct the description.

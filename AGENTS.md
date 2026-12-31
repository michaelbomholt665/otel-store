# OTEL Store

Local Go binary (`ots`) that receives OpenTelemetry traces over OTLP/HTTP, stores them in DuckDB and serves them through a CLI, a JSON API and a small web page. It exists so that coding agents can debug with evidence.

- Current focus: see `docs/otel/UPGRADES.md` for the requirements and `docs/tasks/` for the plans.
- Design goals: see `docs/superpowers/specs/`. Current layout and runtime behavior: see `docs/codebase-map/`. Usage: see `README.md`.
- Work in small steps. Test each change and stop for review. Read project-local configuration only with explicit opt-in.

## Rules
- All files must have header documentation at the top of each file, except for generated and test files. Older files do not have it yet. Add it when you edit one.
- In Go, keep the empty line before `package`. Without it the header becomes the package documentation, which belongs in `doc.go`.
```go
// path/to/file relative to root
// <description of the file, 1 line>

<rest of file>
```

## Stack

- Go 1.26 or later, Linux. `mise.toml` pins the development tools.
- DuckDB via `duckdb-go` and `database/sql`, one file and one connection
- `net/http` and `html/template` for the server, `cobra` for the CLI
- Official OTLP Protobuf types for ingestion

## Structure

- `main.go` — Runs the CLI and sets the exit code.
- `internal/cli/` — Commands, flags and output formats. Reads go through the HTTP API.
- `internal/config/` — Settings from `ots.json` and their defaults.
- `internal/otlp/` — Receive, decode and validate OTLP exports.
- `internal/database/` — Store and query telemetry in DuckDB, with `migrations/` and `queries/`.
- `internal/server/` — Loopback HTTP server, JSON API and web page.
- `internal/tests/` — All tests, one folder per package.
- `scripts/` — Helper scripts for the tasks.
- `docs/` — Requirements, designs, plans, codebase maps and OpenTelemetry references.

## Toolchain

**follow this while working**

- During: `task fmt:file -- <file>`, `task rules` (go vet), `go test -v -run <TestName> ./internal/tests/<package>`. Check that the test ran, because `go test` exits 0 when no name matches.
- After: `task check` (full run). It fails on older code until A1 in `docs/improvements/recommendations.md` is done. Until then, `task test` and `task rules` must pass, and your change must not add new lint errors.
- Migrate: add `internal/database/migrations/<NNN>_<name>.sql`, embed it with `go:embed` and run it from `database.Open`. It must be safe to run at every start and must keep stored data.
- Verify: `task build`. `task build:dev` builds `bin/ots` with the settings in `.otel/`.
- Output: checks and tests print nothing when they pass. With `task -x`, exit code 1 means problems were found and 2 means the tool could not finish. Wrap a new check in `scripts/quiet.sh`.

## Naming

You **MUST** follow these naming rules for new code. No task checks them. Do not rename existing code only to match.

| What | Good | Bad | Rule |
|---|---|---|---|
| Package | `internal/database/` is `package database` | `package Database`, `package db_store` | lowercase, one word, same name as the folder |
| Function | `database.SaveMetrics` | `database.Metrics`, `database.DatabaseSaveMetrics` | MixedCaps, at least 3 words. The package is the first word, so do not repeat it |
| Method | `server.Span.Duration` | `server.Span.SpanDuration` | package, type and method are the 3 words |
| Type, interface | `database.EvidenceRow` | `database.Evidence_Row` | MixedCaps, says what it is for |
| Constant, variable | `decodedLimit` | `DECODED_LIMIT` | MixedCaps, exported only when another package uses it |
| Evidence code | `HistoricalMetricCompletenessUnknown` | `historical_metric_completeness_unknown` | UpperCamelCase |
| File | `store_test.go` | `storeTest.go` | snake_case |
| Command | `traces list` | `list-traces` | noun, then verb, one word each |
| Flag | `--fmt` | `--output-format` | short |
| Config and JSON key | `database_path` | `database-path`, `databasePath` | snake_case |

## Don't

- Don't write SQL inline in Go. Put it in `internal/database/queries/` and load it with `go:embed`.
- Don't edit a committed migration. Add a new one.
- Don't open DuckDB from a CLI read command. Only `serve` opens the file.
- Don't write telemetry values to logs or error messages.

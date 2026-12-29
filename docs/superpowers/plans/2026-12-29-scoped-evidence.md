# Scoped Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Query scoped trace evidence without changing stored data during reads.

**Architecture:** Extract identity once per OTLP resource during save or migration. Filter in DuckDB, validate selections in the HTTP server and use the CLI as a read-only HTTP client.

**Tech Stack:** Go, DuckDB, OTLP Protobuf, net/http, Cobra.

**Spec:** [Approved design](../specs/2026-12-29-scoped-evidence-design.md), [Section 1](../../otel/UPGRADES.md)

## Global Constraints

- Use existing dependencies and Go 1.26 or later.
- Bind only to IPv4 loopback. Keep diagnostics read-only.
- Use temporary databases. Never migrate the developer's database during testing.
- Keep global output flags and preserve nanosecond precision.
- Use native execution in this non-Git workspace. Do not initialize a repository.

## Review focus

Check rollback, resource recovery, filter placement, cursor replay and failed reads. Check that empty namespace and literal project names remain distinct.

### 1. Persist identity

- [x] Add legacy-store, malformed-payload rollback and retry cases in `internal/tests/database/store_test.go`. Run `go test ./internal/tests/database` and confirm missing identity fails.
- [x] Add `internal/database/migrations/002_identity.sql` and `internal/database/identity.go`. Add project, version, instance and environment columns. Backfill in bounded batches from retained envelopes inside one transaction. Record completion atomically.
- [x] Call migration from `internal/database/store.go:Open`. Use the same resource helper in Save and update `internal/database/queries/insert.sql`. Retain the original payload and conflict key.
- [x] Repeat database tests. Assert byte equality, unchanged counts and idempotent reopen.

### 2. Scope SQL reads

- [x] Add mixed-trace tests in `internal/tests/database/query_test.go`. Verify failure before implementation with `go test ./internal/tests/database`.
- [x] Add `internal/database/scope.go` and embedded SQL under `internal/database/queries/`. Use an optional project selector (empty means missing) and exact service. Group projects and project/service pairs separately.
- [x] Compute scoped trace counts, earliest start and errors. Detect excluded spans separately for partial flags. Restrict detail and existence checks to matching spans. Use deterministic keysets with one lookahead row.
- [x] Repeat tests with equal timestamps and a filtered-out error span. Confirm no excluded counts or attributes.

### 3. Serve diagnostics

- [x] Add `internal/tests/server/diagnostics_test.go`. Run `go test ./internal/tests/server` and confirm new routes fail.
- [x] Register GET routes under `/api/diagnostics/` in `internal/server/server.go` for projects, services, traces and traces/{trace_id}. Implement validation and responses in `internal/server/diagnostics.go`.
- [x] Validate nonzero hexadecimal IDs and mutually exclusive project selectors. Bind cursors to route, ID, scope, UTC bounds and limit. Use 50 rows by default and cap at 100. Reject changed selections and return 404 for out-of-scope detail.
- [x] Repeat server tests. Check invalid, empty, resumed and exhausted pages.

### 4. Add read-only commands

- [x] Test commands in `internal/tests/cli/diagnostics_test.go` with a loopback test server. Run `go test ./internal/tests/cli` and verify unknown commands fail.
- [x] Register the four commands in `internal/cli/root.go`. Implement GET requests in `internal/cli/diagnostics.go`. Reuse port selection, timeout, redirect refusal and format handling from `internal/cli/query.go`.
- [x] Support `--project`, `--unassigned`, `--service`, `--limit` and `--cursor`. Use bounded list windows and exact detail IDs. Validate the response before printing. Include completion metadata for new AI reads, including empty results.
- [x] Repeat CLI tests. Check text, AI, explicit format overrides, unreachable server, malformed responses and stderr-only failure.

### 5. Verify and document

- [x] Extend `internal/tests/cli/serve_test.go` with a temporary server lifecycle test. Send api spans from two namespaces and one without a namespace. Restart and check discovery, detail, partial traces and continuations. Check that reads add no spans.
- [x] Document working commands in `README.md`. Run `go test ./...` and `go vet ./...`. Review changed files for data loss and scope leakage.
- [x] Mark only verified items in Section 1 of `docs/otel/UPGRADES.md` complete. Report results and remaining limitations.

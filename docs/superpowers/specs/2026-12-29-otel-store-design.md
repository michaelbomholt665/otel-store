# OTEL Store v1 design

## Intent

Make it easy to inspect OpenTelemetry traces on a developer's machine. Start one process, point an OpenTelemetry SDK at it, and inspect traces from a browser or terminal.

## Scope and constraints

- Use Go 1.26 or later. Use the OpenTelemetry Go SDK for instrumentation and interoperability tests. Use the official OTLP trace message types for ingestion.
- Store traces in one persistent DuckDB file. Pin `github.com/duckdb/duckdb-go/v2` at `v2.20001.0`, which bundles DuckDB `v2.0.1`. Verify the engine with `SELECT version()` in integration tests.
- Use Go `net/http` and `html/template` for the server. Use Cobra for CLI commands and global flags. Ship one binary without a frontend toolchain or an additional service.
- Support only OpenTelemetry traces over OTLP/HTTP. Do not add a Collector dependency, OTLP/gRPC, metrics, logs, arbitrary SQL, or other storage backends.
- Do not expose the store as a shared service. Do not add authentication, automatic retention, or remote access in v1. The database grows until the user removes it.

## Approaches

- **Selected: direct OTLP/HTTP.** Applications send traces straight to `otel-store`. This needs one process and keeps the project within OpenTelemetry, OTLP, and DuckDB.
- **Not selected: require a Collector.** This would add a process and configuration. It would also let clients use gRPC and let users configure routing before ingestion.

## Runtime

```text
Application OTel SDK --> POST /v1/traces --> otel-store serve --> DuckDB
Browser              --> /              --> trace queries   --> DuckDB
otel-store query     --> /api/traces    --> trace queries   --> DuckDB
```

`otel-store serve` listens on `127.0.0.1:24750` and opens `./otel-store.duckdb` by default. Allow a database path and port override. Keep the listener on loopback. Reject unexpected Host values and do not enable CORS. Treat local processes as trusted. Document that span attributes can contain sensitive data.

Point OTLP/HTTP clients at `http://127.0.0.1:24750/v1/traces`. The CLI uses `http://127.0.0.1:24750` as the default query server.

### Ingest and persist

- Accept `POST /v1/traces` with OTLP binary Protobuf or OTLP JSON, including gzip. Follow OTLP JSON encoding rules for trace and span IDs. Bound the request size before and after decompression. Reject malformed or unsupported requests without writing data.
- Derive query fields from each span and its resource. Keep trace ID, span ID, parent ID, service name, span name, start and end times, and span status in typed columns. Preserve the OTLP span, resource, and scope data for detail views.
- Commit each accepted request in one transaction. Acknowledge it only after the commit. Use `(trace_id, span_id)` as the unique key. Keep the first stored copy on retry. Do not require a parent span to arrive first.
- Return protocol-compatible responses. Keep server instrumentation separate from the receiver so SDK exports cannot create an ingestion loop. Disable self-export by default.

### Find and inspect traces

- Show a recent trace list at `/`. Filter by exact service name, UTC time range, and optional error status. Treat a trace as an error if any stored span has OpenTelemetry status `ERROR`.
- Match the time range against the earliest stored span start, inclusive at the lower bound and exclusive at the upper bound. Match a service if any span belongs to it.
- Sort newest first with a stable trace ID tie-breaker. Default to the last hour and 50 results. Cap each page at 100 results and use the sort keys to continue through older results.
- Show a selected trace's spans in start-time order, with service, name, duration, status, parent ID, and attributes. Show recorded spans even when some parents are missing. Page span details so a large trace does not require an unbounded response.
- Expose the same queries as JSON at `GET /api/traces` and `GET /api/traces/{trace_id}`. `otel-store query` lists matching traces. `otel-store query --trace-id ID` shows span details. Neither client opens DuckDB directly.

```text
Traces   Service [          ]   Time [ Last hour ]   Errors [ ]
Start (UTC)         Services          Spans  Error   Trace ID
08:04:13            checkout, pay        12    yes   ab12...

Trace ab12...       Start      Duration   Status   Parent
checkout /submit   08:04:13     124 ms    ERROR    --
pay /charge        08:04:13      88 ms    ERROR    51a0...
```

## CLI output contract

Support `--ai`, `--user`, and `--fmt` on every CLI command. Accept global flags before or after the subcommand. Apply the same output contract to any project skills or MCP interfaces if added later. Do not change the OTLP payloads or HTTP API with these flags.

| Flags | Output |
| --- | --- |
| None or `--user` | Human-readable text |
| `--ai` | NDJSON: one JSON record per line |
| `--fmt=json` with either mode or neither | One JSON document |

Reject `--ai` and `--user` together. Keep diagnostics on stderr so stdout stays parseable. Test default text, both explicit modes, JSON override, and conflicting flags.

## Verification

- Export spans from the OpenTelemetry Go SDK over OTLP/HTTP. Check visibility through the API, website, and CLI.
- Restart the server with the same database. Check that the traces remain available.
- Check filtering, pagination, duplicate exports, late spans, and missing parents. Check malformed, unsupported, and oversized input.
- Check that a failed transaction persists no spans and returns an error. Check the actual DuckDB engine version and build with Go 1.26 or later.

## Builder decisions

Choose exact package boundaries, schema migration details, request limits, timeouts, JSON field names, and CLI output layout. Use parameterized database queries and keep the website and API on one query implementation. Document the chosen defaults. Do not add another service to implement them.

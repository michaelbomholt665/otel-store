# OTEL Store

Run one local process to receive OpenTelemetry traces and store them in DuckDB.

```sh
task build:release
bin/release/otel-store serve
```

With Go 1.26 or later, you can also run `go build -o bin/release/otel-store .`.
The existing `task build` creates `bin/release/ots` from the same main package.
The development build (`task build:dev`) creates `bin/ots` and uses the repository's `.otel/ots.json`.

## Configuration

The defaults are `127.0.0.1:24750` and `./otel-store.duckdb` relative to the working directory.
Optionally run `otel-store init` to create `~/.config/dashboard/ots.json`.
Valid settings in this file override the defaults. Invalid settings prevent startup.
Explicit flags override the loaded settings:

```sh
otel-store serve --port 24751 --database ./traces.duckdb
```

Use a port from 1 to 65535. Only one process can write to a database file.
Use `--user` for text (default), `--ai` for NDJSON, or `--fmt=json` for one JSON document.
Global flags work before or after the command. Do not combine `--user` and `--ai`.
Diagnostics go to stderr. Output flags do not change HTTP responses.

## Send traces

Set these variables for the application that produces traces:

```sh
export OTEL_EXPORTER_OTLP_TRACES_PROTOCOL=http/protobuf
export OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://127.0.0.1:24750/v1/traces
```

Send OTLP/HTTP traces with `POST /v1/traces`. Use binary Protobuf (`application/x-protobuf`) or OTLP JSON (`application/json`).
Use hexadecimal trace and span IDs in JSON. Both formats support gzip.
Each export can contain up to 4 MiB on the wire and 16 MiB after decompression.

The server accepts four concurrent exports. It returns success only after commit.
Retry after one second for overload (429) or storage failure (503), as indicated by `Retry-After: 1`.
Retries keep the first stored copy of each span.
Timeouts are 5 seconds for headers, 15 for reads, 30 for writes, and 60 for idle connections.

## Inspect traces

With the server running, open http://127.0.0.1:24750/ or run:

```sh
otel-store query --service checkout --error=true --limit 10
otel-store --ai query --port 24750
otel-store query --trace-id abcdefabcdefabcdefabcdefabcdef01 --fmt=json
```

The browser and CLI use the running server, not a second database connection.
Select a trace to see its spans in start order, even when parents are missing.
Use a nonzero 32-digit hexadecimal trace ID. Only `--limit` and `--cursor` apply to both query types.

Lists show the newest traces first. The default window is the last hour.
Use UTC RFC3339 timestamps ending in `Z`, with up to nine fractional digits.
The earliest span must start at or after `from` and before `to` (default: now).
If omitted, `from` is one hour before `to`. Times must fit nonnegative signed Unix nanoseconds.
An exact service match on any span selects the whole trace.
Use `--error=true` for traces with any ERROR span, or `--error=false` for traces without one.

- `GET /api/traces` returns `traces` with `trace_id`, `start_ns`, `services`, `span_count`, and `error`.
- `GET /api/traces/{trace_id}` returns `spans` with `trace_id`, `span_id`, `parent_id`, `service`, `name`, `start_ns`, `duration_ns`, `status`, and `otlp`.
  The OTLP envelope includes resource, scope, and span attributes. IDs are hexadecimal and enums are numeric.
- HTTP errors return an `error` message. Use an integer-preserving JSON parser for nanosecond fields.

Each request returns one page (default 50, maximum 100). HTTP parameters use the flag names without `--`.
For another page, append `?` and the returned `next` query string to the same path.
For the CLI, URL-decode the parameters. Keep the returned bounds, filters and limit fixed.
Replace CURSOR with the returned cursor. For spans, repeat the trace ID instead of list filters.

```sh
otel-store query --service checkout --limit 10 --from 2026-12-29T10:00:00Z --to 2026-12-29T11:00:00Z --cursor CURSOR
```

Text shows continuation parameters after `Next:`. With `--ai`, only the last NDJSON row carries `next`.
Use `--fmt=json` or bare `--fmt` for the whole page, including empty arrays.
The last page omits `next`. The CLI times out after 30 seconds and does not follow redirects.

## Read scoped diagnostics

Start the server before running diagnostics. Only server startup migrates old stores.
The migration recovers identity from stored OTLP resources without replacing span payloads.
Diagnostic commands use HTTP GET and do not open DuckDB.

```sh
ots projects list --last 1h
ots services list --unassigned
ots traces list --project shop --service api --limit 10
ots traces get abcdefabcdefabcdefabcdefabcdef01 --project shop
ots --ai traces list --service api --last 15m
```

Use the installed binary name in place of `ots` if necessary.
`--project` matches resource `service.namespace`; `--service` matches `service.name`.
Omit both to search all resources. Use `--unassigned` for missing or empty namespaces.
The literal `--project unassigned` selects a project with that name. Filters are not access controls.

Unlike `query`, these commands filter spans before counting and paging.
A partial trace has other stored spans outside the selected scope.
Project and service lists count spans starting in the window.
Trace lists use the earliest matching span. Exact trace lookup has no time window.
Lists default to 15 minutes. Use `--last 30s`, `15m`, `1h` or `1d`, or supply both
`--since` (inclusive) and `--until` (exclusive) as UTC RFC3339 timestamps ending in Z.

Text is the default. `--fmt=json` returns `rows` and `complete`.
`--ai` emits NDJSON ending with a completion record, even for zero matches.
Pass `next_cursor` (text: `Next:`) to `--cursor` on the same command.
Repeat the scope, trace ID if applicable, and limit (default 50, maximum 100).
Omit `--last`. The cursor preserves the UTC window, not a database snapshot.
Failures produce stderr diagnostics and a nonzero exit.

## Local data and shutdown

Use only on a trusted machine. The listener accepts only IPv4 loopback connections.
The Host must be `127.0.0.1` or `localhost` with the listening port.
Local processes are trusted. There is no authentication or CORS. Self-export is disabled.
Span attributes can contain sensitive data. Restrict access to the database directory.

Stop the server with Ctrl+C or SIGTERM. Shutdown allows 10 seconds for active requests.
There is no automatic retention. To discard all traces, remove the database file manually after shutdown.

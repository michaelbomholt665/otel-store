# OTEL Store v1: Ingestion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Start a loopback receiver that acknowledges only committed OTLP exports.

**Architecture:** Use internal/otlp for wire handling. Mount it behind one Host check in internal/server and start it from Cobra.

**Tech Stack:** Go 1.26+, database/sql, DuckDB, official OTLP types, OpenTelemetry Go SDK, net/http, html/template, Cobra.

**Spec:** [OTEL Store v1](../specs/2026-12-29-otel-store-design.md) — read before execution.

## Global Constraints

- Use Go 1.26 or later. Use the OpenTelemetry Go SDK for instrumentation and interoperability tests. Use the official OTLP trace message types for ingestion.
- Pin `github.com/duckdb/duckdb-go/v2` at `v2.20001.0`, which bundles DuckDB `v2.0.1`. Use one persistent file and parameterized queries.
- Use Go `net/http` and `html/template` for the server. Use Cobra for CLI commands and global flags. Ship one binary without a frontend toolchain or an additional service.
- Support only OpenTelemetry traces over OTLP/HTTP. Do not add a Collector dependency, OTLP/gRPC, metrics, logs, arbitrary SQL, or other storage backends.
- Do not expose the store as a shared service. Do not add authentication, automatic retention, or remote access in v1.
- Keep `127.0.0.1:24750` and `./otel-store.duckdb` as defaults. Keep self-export disabled.
- Preserve global --user, --ai and --fmt before or after commands. Keep diagnostics on stderr and HTTP formats independent.
- Execute in order: [1](2026-12-29-otel-store-01-storage.md) → **2 (here)** → [3](2026-12-29-otel-store-03-inspection.md). Run commands from the module root.
- This directory has no Git metadata. In a checkout, commit only the listed files after each green test cycle. Otherwise record the checkpoint without initializing Git.

## Review Focus

- R1: A small gzip body inflating beyond the limit writes nothing.
- R2: A truncated gzip trailer invalidates even a decodable message.
- R3: Hex IDs that look like base64 must retain their bytes.
- R4: A failed commit must not receive a success response.
- R5: A foreign Host must never reach storage.

---

Test blocks specify assertions inside the named Go tests. Bind results from the stated fixtures; fail on unexpected errors.

### Task 1: Decode and acknowledge OTLP

**Files:**
- Create `internal/otlp/receiver.go`, `internal/otlp/json.go`. Promote used protobuf and OTLP modules in `go.mod`.
- Test: `internal/tests/otlp/receiver_test.go`

**Interfaces:**
- Consumes: Plan 1 Save via a closure binding db.
- Produces: `otlp.Receiver(save func(context.Context, *collectortrace.ExportTraceServiceRequest) error) http.Handler`.

- [x] **Step 1: Write the failing tests.** Use httptest with a counting Save stub. Post one child and a link in both encodings, plain and gzipped. Hand-write the JSON fixture with `startTimeUnixNano: "1700000000000000001"` and `endTimeUnixNano: "1700000000000000002"`. Compare against exact uint64 values in want. Include a mixed batch with a valid span followed by an all-zero span ID in TestReject (400, zero saves). Decode success bodies as ExportTraceServiceResponse and errors as google.rpc.Status.

```go
// TestExport (R3): mixed-case hex trace, parent, span and link IDs
if code!=200 || responseType!=requestType || calls!=1 || !proto.Equal(saved,want) { t.Fatal(code,saved) }
// TestReject (R1,R2): test wire and inflated overflow, truncated gzip, bad IDs, invalid protobuf/JSON, reversed times and unsupported types per Step 3–5
if code!=wantCode || calls!=0 || status.Message=="" { t.Fatal(code,calls,status) }
// TestOverload: hold four requests inside Save using channels. Send a fifth with a counting body.
if code!=429 || status.Code!=int32(codes.ResourceExhausted) || headers.Get("Retry-After")!="1" || reads!=0 { t.Fatal(code,status,headers,reads) }
// Release all four, wait for their responses, then send another valid request.
if nextCode!=200 || calls.Load()!=5 { t.Fatal(nextCode,calls.Load()) }
// TestCommitFailure (R4): block Save until released, then return an error
select { case <-done: t.Fatal("early acknowledgement"); default: }
close(release); <-done
if code!=503 || status.Code!=int32(codes.Unavailable) { t.Fatal(code,status) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/otlp`. Expect FAIL: undefined otlp.Receiver.
- [x] **Step 3:** Implement Receiver in receiver.go. Create one buffered channel of capacity four per receiver. Acquire without blocking before reading the body. If full, return 429 ResourceExhausted in the requested encoding. Defer release until the response is written. Set `Retry-After: 1` for 429 and 503. Accept application/x-protobuf and application/json, identity or gzip. Return 415 for other media or encodings. Read at most 4 MiB + 1 wire bytes and 16 MiB + 1 decoded bytes. Return 413 on overflow and 400 for malformed streams, messages or reversed times. Read gzip through EOF.
- [x] **Step 4:** Implement `decodeJSON(data []byte, dst *collectortrace.ExportTraceServiceRequest) error` in json.go. Use encoding/json with UseNumber. Convert hex IDs only on spans and links to protojson bytes. Require lowerCamelCase known keys and numeric enums; ignore unknown fields. Preserve base64 attribute bytes. Reject trailing documents.
- [x] **Step 5:** Validate both formats before Save. Require nonzero 16-byte trace and 8-byte span IDs including links; permit absent or empty parents. Reject malformed IDs with 400.
- [x] **Step 6:** Encode success only after Save returns nil. Match request media, defaulting to protobuf for unknown types. Use InvalidArgument for 400/415, ResourceExhausted for 413 and Unavailable for storage errors. Return generic messages without payloads. Keep Save synchronous: unlike the Rust buffered writer, queue admission is not a successful commit.
- [x] **Step 7: Run** `go test -count=1 ./internal/tests/otlp`. Expect PASS for all listed tests.
- [x] **Step 8: Commit** the listed paths with `git commit -m "Receive bounded OTLP HTTP exports"` after staging them with `git add`.

### Task 2: Serve the local store

**Files:**
- Create `internal/server/server.go`, `internal/cli/serve.go`, `README.md`. Modify `internal/cli/root.go`, `internal/config/config.go`, `taskfiles/build.yml`, `go.mod`, `go.sum` if required.
- Test: `internal/tests/server/server_test.go`, `internal/tests/cli/serve_test.go`, `internal/tests/config/config_test.go`

**Interfaces:**
- Consumes: Plan 1 Open/Save, Task 1 Receiver, `config.Dir() (string,error)`, `config.Load(dir string) (Settings,error)`, `cli.Execute(args []string, stdout, stderr io.Writer) error`.
- Produces: `server.Handler(db *sql.DB, port int) http.Handler`; `server.Run(ctx context.Context, cfg config.Settings, ready func(string) error) error`; `config.Runtime() (Settings,error)`; `cli.newServe(format *string) *cobra.Command`.

- [x] **Step 1: Write the failing tests.** Use a temporary HOME and file. Start a child binary with --port and --database overrides. Wait for its listening record. Send a synchronous checkout span with service.name=checkout using otlptracehttp with gzip. Stop with SIGINT before reopening.

```go
// TestHost (R5): foreign host or wrong port with a valid export
if code!=403 || count!=0 || headers.Get("Access-Control-Allow-Origin")!="" { t.Fatal(code,count,headers) }
// TestIsolatedInstrumentation: install a counting SDK exporter globally in a serial test.
// Restore the previous provider with t.Cleanup. Send a valid raw POST through Handler, then an invalid one.
if okCode!=200 || badCode!=400 || exported.Load()!=0 { t.Fatal(okCode,badCode,exported.Load()) }
// TestServeSDK: inspect after shutdown
if exit!=0 || count!=1 || name!="checkout" { t.Fatal(exit,count,name) }
// TestRuntime: missing config only
if cfg.Port!=24750 || cfg.DatabasePath!="./otel-store.duckdb" || invalidErr==nil { t.Fatal(cfg,invalidErr) }
// TestBusyStore: while the subprocess owns the file, start another on a free port with the same path
if secondExit==0 || secondStdout!="" || secondStderr=="" { t.Fatal(secondExit,secondStdout,secondStderr) }
// TestServeFlags: conflicting modes, port 0/65536, blank path
if err==nil || stdout.Len()!=0 || stderr.Len()==0 { t.Fatal(err,stdout,stderr) }
```

- [x] **Step 2: Run** `go test -count=1 ./internal/tests/...`. Expect FAIL: undefined server.Handler or config.Runtime.
- [x] **Step 3:** Implement Runtime using Dir and Load. Use defaults() only for fs.ErrNotExist. Keep Load and init semantics unchanged.
- [x] **Step 4:** Mount POST /v1/traces in Handler. Require Host 127.0.0.1:<port> or localhost:<port> before routing. Omit CORS. Use an isolated SDK tracer provider without exporters for request spans; avoid global exporters.
- [x] **Step 5:** Implement Run in server.go. Open the database, bind tcp4 to 127.0.0.1 and report the URL after binding. Set header/read/write/idle timeouts to 5/15/30/60 seconds. On cancellation allow 10 seconds for Shutdown. Close listener, provider and database on exit; propagate startup and shutdown errors.
- [x] **Step 6:** Register newServe(&format) in Execute. Apply changed flags only, validate port 1–65535 and nonblank path. Use signal.NotifyContext for interrupt and SIGTERM. Print `Listening on URL` or one `url` object through existing encode. Test text, --user, --ai and --ai --fmt=json on either side of serve.
- [x] **Step 7:** Keep both existing ots build targets. Add a release task building the same main as bin/release/otel-store. Build that name for the subprocess test with `go build -o` into t.TempDir().
- [x] **Step 8:** Document both binary names, config precedence, defaults, size limits, four concurrent exports, retry timing, timeouts, endpoint, sensitive attributes, trusted local processes, disabled self-export and manual database removal after shutdown in README.md.
- [x] **Step 9: Run** `go test -count=1 ./internal/tests/...`. Expect PASS for all listed tests.
- [x] **Step 10: Commit** the listed paths with `git commit -m "Serve traces on loopback with safe shutdown"` after staging them with `git add`.

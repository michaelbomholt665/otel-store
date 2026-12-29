# OpenTelemetry standard catalog (appendix to otel.md)

Generated 2026-12-05 from the YAML models (not the rendered docs) of three OpenTelemetry registries:

- Core semantic conventions v1.45.0 + main @ 2026-12-04: https://github.com/open-telemetry/semantic-conventions
- GenAI semantic conventions (owns `gen_ai.*`, `mcp.*`, `openai.*`, `a2a.*`): https://github.com/open-telemetry/semantic-conventions-genai
- Client-side semantic conventions (owns `browser.*`, `device.*`, `app.*`, `session.*`, `enduser.*`): https://github.com/open-telemetry/semantic-conventions-client-side

Use: seed dictionary for the OTLP receiver. Recognise these names, apply their instrument and unit, show their stability, and set up default dashboards and filters for them. Anything not listed is a custom name. Store custom names as-is; never reject them.

Stability: `stable` = frozen; `release_candidate` = near-frozen; `development` = may change or be renamed (map aliases using the deprecated list in section 4).

## 1. Events (log records with `event_name`)

31 current definitions.

| Event name | Stability | Registry | Area | Summary |
|---|---|---|---|---|
| `azure.resource.log` | development | core | azure | Describes Azure Resource Log event, see Azure Resource Log Top-level… |
| `browser.console` | development | client-side | browser | This event represents a message written to the browser console. |
| `browser.navigation` | development | client-side | browser | This event represents a navigation to a page, either a full document load or a same-document navigation performed by the application. |
| `browser.navigation_timing` | development | client-side | browser | This event represents the timing milestones the browser recorded while loading the current document, as reported by the… |
| `browser.resource_timing` | development | client-side | browser | This event represents the loading of a single resource by the page, as reported by the… |
| `browser.web_vital` | development | client-side | browser | This event describes the website performance metrics introduced by Google, See web vitals. |
| `db.client.operation.exception` | development | core | db | This event represents an exception that occurred during a database client operation, such as connection failures, query errors, timeouts,… |
| `device.app.lifecycle` | development | client-side | device | This event represents an occurrence of a lifecycle transition on Android or iOS platform. |
| `exception` | stable | core | exceptions | This event describes a single exception. |
| `faas.invocation.exception` | development | core | faas | This event represents an exception that occurred during FaaS function invocation, such as application errors, internal failures, or other… |
| `feature_flag.evaluation` | release_candidate | core | feature-flags | Defines feature flag evaluation as an event. |
| `gen_ai.client.embeddings.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI client embeddings operation to fail. |
| `gen_ai.client.fetch_response.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI client fetch response operation to fail. |
| `gen_ai.client.inference.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI client inference operation to fail, including `chat`, `generate_content`,… |
| `gen_ai.client.inference.operation.details` | development | genai | gen-ai | Describes the details of a GenAI completion request including chat history and parameters. |
| `gen_ai.client.invoke_agent.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI client agent invocation operation to fail. |
| `gen_ai.client.operation.exception` | development | genai | gen-ai | This event represents an exception that occurred during a Generative AI client operation other than inference, embeddings, agent… |
| `gen_ai.client.realtime_session.ended` | development | genai | gen-ai | Recorded when a realtime, bidirectional streaming session is closed. |
| `gen_ai.client.realtime_session.started` | development | genai | gen-ai | Recorded when a realtime, bidirectional streaming session (such as OpenAI Realtime or Gemini Live) is established. |
| `gen_ai.evaluation.result` | development | genai | gen-ai | This event captures the result of evaluating GenAI output for quality, accuracy, or other characteristics. This event SHOULD be parented… |
| `gen_ai.execute_tool.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI tool execution operation to fail. |
| `gen_ai.invoke_agent.exception` | development | genai | gen-ai | This event represents an exception that caused a Generative AI internal agent invocation operation to fail. |
| `http.client.request.exception` | development | core | http | This event represents an exception that occurred during an HTTP client request, such as network failures, timeouts, or other errors that… |
| `http.server.request.exception` | development | core | http | This event represents an exception that occurred during HTTP server request processing, such as application errors, internal failures, or… |
| `messaging.create.exception` | development | core | messaging | This event represents an exception that occurred during a messaging create operation. |
| `messaging.process.exception` | development | core | messaging | This event represents an exception that occurred during messaging process operations. |
| `messaging.receive.exception` | development | core | messaging | This event represents an exception that occurred during a messaging receive operation. |
| `messaging.send.exception` | development | core | messaging | This event represents an exception that occurred during a messaging send operation. |
| `messaging.settle.exception` | development | core | messaging | This event represents an exception that occurred during a messaging settle operation. |
| `rpc.client.call.exception` | development | core | rpc | This event represents an exception that occurred during an outgoing RPC call, such as network failures, timeouts, serialization errors, or… |
| `rpc.server.call.exception` | development | core | rpc | This event represents an exception that occurred during incoming RPC call processing, such as application errors, internal failures, or… |

## 2. Span definitions (match on `Span.type` (OTLP 1.12+) or on attributes and span name)

44 current definitions.

| Span type | Kind | Stability | Registry | Area |
|---|---|---|---|---|
| `a2a.client` | client | development | genai | a2a |
| `a2a.server` | server | development | genai | a2a |
| `aws.client.call` | client | development | core | aws |
| `azure.eventhubs.client.operation` | client | development | core | messaging |
| `azure.servicebus.client.operation` | client | development | core | messaging |
| `cicd.pipeline.task` | internal | release_candidate | core | cicd |
| `cicd.server.pipeline.run` | server | release_candidate | core | cicd |
| `cli.client.execute` | client | development | core | cli |
| `cli.execute` | internal | development | core | cli |
| `db.client.operation` | client | stable | core | db |
| `dotnet.dns.lookup` | internal | development | core | dotnet |
| `dotnet.http.connection_setup` | internal | development | core | dotnet |
| `dotnet.http.request.wait_for_connection` | internal | development | core | dotnet |
| `dotnet.socket.connect` | internal | development | core | dotnet |
| `dotnet.tls.handshake` | internal | development | core | dotnet |
| `faas.client.invocation` | client | development | core | faas |
| `faas.server.datasource` | server | development | core | faas |
| `faas.server.invocation` | server | development | core | faas |
| `faas.server.timer` | server | development | core | faas |
| `gen_ai.client.embeddings` | client | development | genai | gen-ai |
| `gen_ai.client.inference` | client | development | genai | gen-ai |
| `gen_ai.client.invoke_agent` | client | development | genai | gen-ai |
| `gen_ai.create_agent.client` | client | development | genai | gen-ai |
| `gen_ai.execute_tool` | internal | development | genai | gen-ai |
| `gen_ai.fetch_response.client` | client | development | genai | gen-ai |
| `gen_ai.invoke_agent.internal` | internal | development | genai | gen-ai |
| `gen_ai.memory.client` | client | development | genai | gen-ai |
| `gen_ai.plan.internal` | internal | development | genai | gen-ai |
| `gen_ai.realtime_inference.client` | client | development | genai | gen-ai |
| `gen_ai.retrieval` | internal | development | genai | gen-ai |
| `gen_ai.user_speech.internal` | internal | development | genai | gen-ai |
| `graphql.server.operation` | server | development | core | graphql |
| `http.client.request` | client | stable | core | http |
| `http.server.request` | server | stable | core | http |
| `mcp.client` | client | development | genai | mcp |
| `mcp.server` | server | development | genai | mcp |
| `messaging.client.receive` | client | development | core | messaging |
| `messaging.client.send` | client | development | core | messaging |
| `messaging.client.settle` | client | development | core | messaging |
| `messaging.consumer.process` | consumer | development | core | messaging |
| `messaging.producer.create` | producer | development | core | messaging |
| `messaging.producer.send` | producer | development | core | messaging |
| `rpc.client.call` | client | stable | core | rpc |
| `rpc.server.call` | server | stable | core | rpc |

## 3. Metrics

505 current metric definitions (53 stable, 66 release candidate, 386 development), grouped by area. Units are UCUM; durations are always `s`.

| Area | Metrics |
|---|---|
| k8s | 137 |
| system | 49 |
| hardware | 42 |
| aspnetcore | 29 |
| jvm | 27 |
| gen-ai | 22 |
| openshift | 20 |
| dotnet | 19 |
| otel | 17 |
| nfs | 16 |
| process | 15 |
| container | 13 |
| go | 13 |
| db | 11 |
| http | 10 |
| vcs | 10 |
| faas | 9 |
| nodejs | 9 |
| kestrel | 8 |
| v8js | 6 |
| cicd | 5 |
| mcp | 4 |
| messaging | 4 |
| cpython | 3 |
| azure | 2 |
| rpc | 2 |
| signalr | 2 |
| dns | 1 |

### dotnet (19)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `dotnet.assembly.count` | updowncounter | `{assembly}` | stable | The number of .NET assemblies that are currently loaded. |
| `dotnet.exceptions` | counter | `{exception}` | stable | The number of exceptions that have been thrown in managed code. |
| `dotnet.gc.collections` | counter | `{collection}` | stable | The number of garbage collections that have occurred since the process has started. |
| `dotnet.gc.heap.total_allocated` | counter | `By` | stable | The _approximate_ number of bytes allocated on the managed GC heap since the process has started. The… |
| `dotnet.gc.last_collection.heap.fragmentation.size` | updowncounter | `By` | stable | The heap fragmentation, as observed during the latest garbage collection. |
| `dotnet.gc.last_collection.heap.size` | updowncounter | `By` | stable | The managed GC heap size (including fragmentation), as observed during the latest garbage collection. |
| `dotnet.gc.last_collection.memory.committed_size` | updowncounter | `By` | stable | The amount of committed virtual memory in use by the .NET GC, as observed during the latest garbage… |
| `dotnet.gc.pause.time` | counter | `s` | stable | The total amount of time paused in GC since the process has started. |
| `dotnet.jit.compilation.time` | counter | `s` | stable | The amount of time the JIT compiler has spent compiling methods since the process has started. |
| `dotnet.jit.compiled_il.size` | counter | `By` | stable | Count of bytes of intermediate language that have been compiled since the process has started. |
| `dotnet.jit.compiled_methods` | counter | `{method}` | stable | The number of times the JIT compiler (re)compiled methods since the process has started. |
| `dotnet.monitor.lock_contentions` | counter | `{contention}` | stable | The number of times there was contention when trying to acquire a monitor lock since the process has started. |
| `dotnet.process.cpu.count` | updowncounter | `{cpu}` | stable | The number of processors available to the process. |
| `dotnet.process.cpu.time` | counter | `s` | stable | CPU time used by the process. |
| `dotnet.process.memory.working_set` | updowncounter | `By` | stable | The number of bytes of physical memory mapped to the process context. |
| `dotnet.thread_pool.queue.length` | updowncounter | `{work_item}` | stable | The number of work items that are currently queued to be processed by the thread pool. |
| `dotnet.thread_pool.thread.count` | updowncounter | `{thread}` | stable | The number of thread pool threads that currently exist. |
| `dotnet.thread_pool.work_item.count` | counter | `{work_item}` | stable | The number of work items that the thread pool has completed since the process has started. |
| `dotnet.timer.count` | updowncounter | `{timer}` | stable | The number of timer instances that are currently active. |

### jvm (27)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `jvm.buffer.count` | updowncounter | `{buffer}` | development | Number of buffers in the pool. |
| `jvm.buffer.memory.limit` | updowncounter | `By` | development | Measure of total memory capacity of buffers. |
| `jvm.buffer.memory.used` | updowncounter | `By` | development | Measure of memory used by buffers. |
| `jvm.class.count` | updowncounter | `{class}` | stable | Number of classes currently loaded. |
| `jvm.class.loaded` | counter | `{class}` | stable | Number of classes loaded since JVM start. |
| `jvm.class.unloaded` | counter | `{class}` | stable | Number of classes unloaded since JVM start. |
| `jvm.cpu.count` | updowncounter | `{cpu}` | stable | Number of processors available to the Java virtual machine. |
| `jvm.cpu.recent_utilization` | gauge | `1` | stable | Recent CPU utilization for the process as reported by the JVM. |
| `jvm.cpu.time` | counter | `s` | stable | CPU time used by the process as reported by the JVM. |
| `jvm.executor.queue.capacity` | updowncounter | `{task}` | development | The maximum number of tasks the executor queue can hold. |
| `jvm.executor.queue.size` | updowncounter | `{task}` | development | The number of tasks currently queued for execution. |
| `jvm.executor.task.completed` | counter | `{task}` | development | The number of tasks completed by the executor. |
| `jvm.executor.task.rejected` | counter | `{task}` | development | The number of task submissions rejected by the executor. |
| `jvm.executor.thread.core` | updowncounter | `{thread}` | development | The number of core threads configured for the executor. |
| `jvm.executor.thread.count` | updowncounter | `{thread}` | development | The number of executor threads that are currently in the state described by the `jvm.executor.thread.state`… |
| `jvm.executor.thread.limit` | updowncounter | `{thread}` | development | The maximum number of threads allowed for the executor. |
| `jvm.file_descriptor.count` | updowncounter | `{file_descriptor}` | release_candidate | Number of open file descriptors as reported by the JVM. |
| `jvm.file_descriptor.limit` | updowncounter | `{file_descriptor}` | release_candidate | Measure of max open file descriptors as reported by the JVM. |
| `jvm.gc.duration` | histogram | `s` | stable | Duration of JVM garbage collection actions. |
| `jvm.memory.committed` | updowncounter | `By` | stable | Measure of memory committed. |
| `jvm.memory.init` | updowncounter | `By` | development | Measure of initial memory requested. |
| `jvm.memory.limit` | updowncounter | `By` | stable | Measure of max obtainable memory. |
| `jvm.memory.used` | updowncounter | `By` | stable | Measure of memory used. |
| `jvm.memory.used_after_last_gc` | updowncounter | `By` | stable | Measure of memory used, as measured after the most recent garbage collection event on this pool. |
| `jvm.system.cpu.load_1m` | gauge | `{run_queue_item}` | development | Average CPU load of the whole system for the last minute as reported by the JVM. |
| `jvm.system.cpu.utilization` | gauge | `1` | development | Recent CPU utilization for the whole system as reported by the JVM. |
| `jvm.thread.count` | updowncounter | `{thread}` | stable | Number of executing platform threads. |

### kestrel (8)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `kestrel.active_connections` | updowncounter | `{connection}` | stable | Number of connections that are currently active on the server. |
| `kestrel.active_tls_handshakes` | updowncounter | `{handshake}` | stable | Number of TLS handshakes that are currently in progress on the server. |
| `kestrel.connection.duration` | histogram | `s` | stable | The duration of connections on the server. |
| `kestrel.queued_connections` | updowncounter | `{connection}` | stable | Number of connections that are currently queued and are waiting to start. |
| `kestrel.queued_requests` | updowncounter | `{request}` | stable | Number of HTTP requests on multiplexed connections (HTTP/2 and HTTP/3) that are currently queued and are… |
| `kestrel.rejected_connections` | counter | `{connection}` | stable | Number of connections rejected by the server. |
| `kestrel.tls_handshake.duration` | histogram | `s` | stable | The duration of TLS handshakes on the server. |
| `kestrel.upgraded_connections` | updowncounter | `{connection}` | stable | Number of connections that are currently upgraded (WebSockets). . |

### aspnetcore (29)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `aspnetcore.authentication.authenticate.duration` | histogram | `s` | development | The authentication duration for a request. |
| `aspnetcore.authentication.challenges` | counter | `{challenge}` | development | The total number of times a scheme is challenged. |
| `aspnetcore.authentication.forbids` | counter | `{forbid}` | development | The total number of times an authenticated user attempts to access a resource they are not permitted to… |
| `aspnetcore.authentication.sign_ins` | counter | `{sign_in}` | development | The total number of times a principal is signed in with a scheme. |
| `aspnetcore.authentication.sign_outs` | counter | `{sign_out}` | development | The total number of times a principal is signed out with a scheme. |
| `aspnetcore.authorization.attempts` | counter | `{attempt}` | development | The total number of authorization attempts. |
| `aspnetcore.diagnostics.exceptions` | counter | `{exception}` | stable | Number of exceptions caught by exception handling middleware. |
| `aspnetcore.identity.sign_in.authenticate.duration` | histogram | `s` | development | The duration of authenticate attempts. The authenticate metrics is recorded by sign in methods such as… |
| `aspnetcore.identity.sign_in.check_password_attempts` | counter | `{attempt}` | development | The total number of check password attempts. Checks that the account is in a state that can log in and that… |
| `aspnetcore.identity.sign_in.sign_ins` | counter | `{sign_in}` | development | The total number of calls to sign in user principals. |
| `aspnetcore.identity.sign_in.sign_outs` | counter | `{sign_out}` | development | The total number of calls to sign out user principals. |
| `aspnetcore.identity.sign_in.two_factor_clients_forgotten` | counter | `{client}` | development | The total number of two factor clients forgotten. |
| `aspnetcore.identity.sign_in.two_factor_clients_remembered` | counter | `{client}` | development | The total number of two factor clients remembered. |
| `aspnetcore.identity.user.check_password_attempts` | counter | `{attempt}` | development | The number of check password attempts. Only checks whether the password is valid and not whether the user… |
| `aspnetcore.identity.user.create.duration` | histogram | `s` | development | The duration of user creation operations. |
| `aspnetcore.identity.user.delete.duration` | histogram | `s` | development | The duration of user deletion operations. |
| `aspnetcore.identity.user.generated_tokens` | counter | `{count}` | development | The total number of token generations. |
| `aspnetcore.identity.user.update.duration` | histogram | `s` | development | The duration of user update operations. |
| `aspnetcore.identity.user.verify_token_attempts` | counter | `{attempt}` | development | The total number of token verification attempts. |
| `aspnetcore.memory_pool.allocated` | counter | `By` | development | Total number of bytes allocated by the memory pool. Allocation occurs when a memory rental request exceeds… |
| `aspnetcore.memory_pool.evicted` | counter | `By` | development | Total number of bytes evicted from the memory pool. Eviction occurs when idle pooled memory is reclaimed. |
| `aspnetcore.memory_pool.pooled` | updowncounter | `By` | development | Number of bytes currently pooled and available for reuse. |
| `aspnetcore.memory_pool.rented` | counter | `By` | development | Total number of bytes rented from the memory pool. |
| `aspnetcore.rate_limiting.active_request_leases` | updowncounter | `{request}` | stable | Number of requests that are currently active on the server that hold a rate limiting lease. |
| `aspnetcore.rate_limiting.queued_requests` | updowncounter | `{request}` | stable | Number of requests that are currently queued, waiting to acquire a rate limiting lease. |
| `aspnetcore.rate_limiting.request.time_in_queue` | histogram | `s` | stable | The time the request spent in a queue waiting to acquire a rate limiting lease. |
| `aspnetcore.rate_limiting.request_lease.duration` | histogram | `s` | stable | The duration of rate limiting lease held by requests on the server. |
| `aspnetcore.rate_limiting.requests` | counter | `{request}` | stable | Number of requests that tried to acquire a rate limiting lease. |
| `aspnetcore.routing.match_attempts` | counter | `{match_attempt}` | stable | Number of requests that were attempted to be matched to an endpoint. |

### http (10)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `http.client.active_requests` | updowncounter | `{request}` | development | Number of active HTTP requests. |
| `http.client.connection.duration` | histogram | `s` | development | The duration of the successfully established outbound HTTP connections. |
| `http.client.open_connections` | updowncounter | `{connection}` | development | Number of outbound HTTP connections that are currently active or idle on the client. |
| `http.client.request.body.size` | histogram | `By` | development | Size of HTTP client request bodies. |
| `http.client.request.duration` | histogram | `s` | stable | Duration of HTTP client requests. |
| `http.client.response.body.size` | histogram | `By` | development | Size of HTTP client response bodies. |
| `http.server.active_requests` | updowncounter | `{request}` | development | Number of active HTTP server requests. |
| `http.server.request.body.size` | histogram | `By` | development | Size of HTTP server request bodies. |
| `http.server.request.duration` | histogram | `s` | stable | Duration of HTTP server requests. |
| `http.server.response.body.size` | histogram | `By` | development | Size of HTTP server response bodies. |

### rpc (2)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `rpc.client.call.duration` | histogram | `s` | stable | Measures the duration of an outgoing Remote Procedure Call (RPC). |
| `rpc.server.call.duration` | histogram | `s` | stable | Measures the duration of an incoming Remote Procedure Call (RPC). |

### signalr (2)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `signalr.server.active_connections` | updowncounter | `{connection}` | stable | Number of connections that are currently active on the server. |
| `signalr.server.connection.duration` | histogram | `s` | stable | The duration of connections on the server. |

### db (11)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `db.client.connection.count` | updowncounter | `{connection}` | development | The number of connections that are currently in state described by the `state` attribute. |
| `db.client.connection.create_time` | histogram | `s` | development | The time it took to create a new connection. |
| `db.client.connection.idle.max` | updowncounter | `{connection}` | development | The maximum number of idle open connections allowed. |
| `db.client.connection.idle.min` | updowncounter | `{connection}` | development | The minimum number of idle open connections allowed. |
| `db.client.connection.limit` | updowncounter | `{connection}` | development | The maximum number of open connections allowed. |
| `db.client.connection.pending_requests` | updowncounter | `{request}` | development | The number of current pending requests for an open connection. |
| `db.client.connection.timeouts` | counter | `{timeout}` | development | The number of connection timeouts that have occurred trying to obtain a connection from the pool. |
| `db.client.connection.use_time` | histogram | `s` | development | The time between borrowing a connection and returning it to the pool. |
| `db.client.connection.wait_time` | histogram | `s` | development | The time it took to obtain an open connection from the pool. |
| `db.client.operation.duration` | histogram | `s` | stable | Duration of database client operations. |
| `db.client.response.returned_rows` | histogram | `{row}` | development | The actual number of records returned by the database operation. |

### azure (2)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `azure.cosmosdb.client.active_instance.count` | updowncounter | `{instance}` | development | Number of active client instances. |
| `azure.cosmosdb.client.operation.request_charge` | histogram | `{request_unit}` | development | Request units consumed by the operation. |

### cicd (5)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `cicd.pipeline.run.active` | updowncounter | `{run}` | release_candidate | The number of pipeline runs currently active in the system by state. |
| `cicd.pipeline.run.duration` | histogram | `s` | release_candidate | Duration of a pipeline run grouped by pipeline, state and result. |
| `cicd.pipeline.run.errors` | counter | `{error}` | release_candidate | The number of errors encountered in pipeline runs (eg. compile, test failures). |
| `cicd.system.errors` | counter | `{error}` | release_candidate | The number of errors in a component of the CI/CD system (eg. controller, scheduler, agent). |
| `cicd.worker.count` | updowncounter | `{worker}` | release_candidate | The number of workers on the CI/CD system by state. |

### container (13)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `container.cpu.time` | counter | `s` | release_candidate | Total CPU time consumed. |
| `container.cpu.usage` | gauge | `{cpu}` | release_candidate | Container's CPU usage, measured in CPUs. Range from 0 to the number of allocatable CPUs. |
| `container.disk.io` | counter | `By` | development | Disk bytes for the container. |
| `container.filesystem.available` | updowncounter | `By` | release_candidate | Container filesystem available bytes. |
| `container.filesystem.capacity` | updowncounter | `By` | release_candidate | Container filesystem capacity. |
| `container.filesystem.usage` | updowncounter | `By` | release_candidate | Container filesystem usage. |
| `container.memory.available` | updowncounter | `By` | release_candidate | Container memory available. |
| `container.memory.rss` | updowncounter | `By` | release_candidate | Container memory RSS. |
| `container.memory.usage` | updowncounter | `By` | release_candidate | Memory usage of the container. |
| `container.memory.working_set` | updowncounter | `By` | release_candidate | Container memory working set. |
| `container.network.io` | counter | `By` | development | Network bytes for the container. |
| `container.paging.faults` | counter | `{fault}` | release_candidate | Container memory paging faults. |
| `container.uptime` | gauge | `s` | release_candidate | The time the container has been running. |

### cpython (3)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `cpython.gc.collected_objects` | counter | `{object}` | development | The total number of objects collected inside a generation since interpreter start. |
| `cpython.gc.collections` | counter | `{collection}` | development | The number of times a generation was collected since interpreter start. |
| `cpython.gc.uncollectable_objects` | counter | `{object}` | development | The total number of objects which were found to be uncollectable inside a generation since interpreter start. |

### dns (1)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `dns.lookup.duration` | histogram | `s` | development | Measures the time taken to perform a DNS lookup. |

### faas (9)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `faas.coldstarts` | counter | `{coldstart}` | development | Number of invocation cold starts. |
| `faas.cpu_usage` | histogram | `s` | development | Distribution of CPU usage per invocation. |
| `faas.errors` | counter | `{error}` | development | Number of invocation errors. |
| `faas.init_duration` | histogram | `s` | development | Measures the duration of the function's initialization, such as a cold start. |
| `faas.invocations` | counter | `{invocation}` | development | Number of successful invocations. |
| `faas.invoke_duration` | histogram | `s` | development | Measures the duration of the function's logic execution. |
| `faas.mem_usage` | histogram | `By` | development | Distribution of max memory usage per invocation. |
| `faas.net_io` | histogram | `By` | development | Distribution of net I/O usage per invocation. |
| `faas.timeouts` | counter | `{timeout}` | development | Number of invocation timeouts. |

### gen-ai (22)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `gen_ai.client.embeddings.duration` | histogram | `s` | development | GenAI client embeddings operation duration. |
| `gen_ai.client.embeddings.operation.input_tokens` | histogram | `{token}` | development | The number of input tokens used per embeddings operation. |
| `gen_ai.client.inference.duration` | histogram | `s` | development | GenAI client inference operation duration. |
| `gen_ai.client.inference.operation.input_tokens` | histogram | `{token}` | development | The number of input (prompt) tokens used per inference operation. |
| `gen_ai.client.inference.operation.output_tokens` | histogram | `{token}` | development | The number of output (completion) tokens used per inference operation. |
| `gen_ai.client.inference.time_per_output_chunk` | histogram | `s` | development | Time per output chunk, recorded for each chunk received after the first one, measured as the time elapsed… |
| `gen_ai.client.inference.time_to_first_chunk` | histogram | `s` | development | Time from the start of a logical inference operation to the first chunk in its streaming response. |
| `gen_ai.client.inference.usage.cache_read.input_tokens` | counter | `{token}` | development | The number of input tokens served from a provider-managed cache. |
| `gen_ai.client.inference.usage.cache_write.input_tokens` | counter | `{token}` | development | The number of input tokens written to a provider-managed cache. |
| `gen_ai.client.inference.usage.input_tokens` | counter | `{token}` | development | The number of input (prompt) tokens used, including cached tokens. |
| `gen_ai.client.inference.usage.output_tokens` | counter | `{token}` | development | The number of output (completion) tokens used, including reasoning tokens. |
| `gen_ai.client.inference.usage.reasoning.output_tokens` | counter | `{token}` | development | The number of output tokens used for reasoning (e.g. chain-of-thought, extended thinking). |
| `gen_ai.client.invoke_agent.duration` | histogram | `s` | development | GenAI client invoke agent operation duration. |
| `gen_ai.client.operation.duration` | histogram | `s` | development | GenAI operation duration. |
| `gen_ai.execute_tool.duration` | histogram | `s` | development | The duration of a single tool execution. |
| `gen_ai.invoke_agent.duration` | histogram | `s` | development | The end-to-end duration of a single in-process agent, workflow, or framework entrypoint invocation, from the… |
| `gen_ai.invoke_agent.inference_calls` | histogram | `{inference_call}` | development | The number of inference (model) calls a GenAI agent, workflow, or framework entrypoint makes during a single… |
| `gen_ai.invoke_agent.tool_calls` | histogram | `{tool_call}` | development | The number of tool calls a GenAI agent, workflow, or framework entrypoint makes during a single invocation. |
| `gen_ai.retrieval.duration` | histogram | `s` | development | The duration of a retrieval operation - an execution of a framework retrieval pipeline that returns… |
| `gen_ai.server.request.duration` | histogram | `s` | development | Generative AI server request duration such as time-to-last byte or last output token. |
| `gen_ai.server.time_per_output_token` | histogram | `s` | development | Time per output token generated after the first token for successful responses. |
| `gen_ai.server.time_to_first_token` | histogram | `s` | development | Time to generate first token for successful responses. |

### go (13)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `go.config.gogc` | updowncounter | `%` | development | Heap size target percentage configured by the user, otherwise 100. |
| `go.cpu.time` | counter | `s` | development | Estimated CPU time spent by the Go runtime. |
| `go.goroutine.count` | updowncounter | `{goroutine}` | development | Count of live goroutines. |
| `go.memory.allocated` | counter | `By` | development | Memory allocated to the heap by the application. |
| `go.memory.allocations` | counter | `{allocation}` | development | Count of allocations to the heap by the application. |
| `go.memory.gc.cycles` | counter | `{gc_cycle}` | development | Number of completed GC cycles. |
| `go.memory.gc.goal` | updowncounter | `By` | development | Heap size target for the end of the GC cycle. |
| `go.memory.gc.pause.duration` | histogram | `s` | development | Distribution of individual GC-related stop-the-world pause latencies. This is the time from deciding to stop… |
| `go.memory.limit` | updowncounter | `By` | development | Go runtime memory limit configured by the user, if a limit exists. |
| `go.memory.used` | updowncounter | `By` | development | Memory used by the Go runtime. |
| `go.mutex.wait.time` | counter | `s` | development | Approximate cumulative time goroutines have spent blocked on a `sync.Mutex`, `sync.RWMutex`, or… |
| `go.processor.limit` | updowncounter | `{thread}` | development | The number of OS threads that can execute user-level Go code simultaneously. |
| `go.schedule.duration` | histogram | `s` | development | The time goroutines have spent in the scheduler in a runnable state before actually running. |

### hardware (42)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `hw.battery.charge` | gauge | `1` | development | Remaining fraction of battery charge. |
| `hw.battery.charge.limit` | gauge | `1` | development | Lower limit of battery charge fraction to ensure proper operation. |
| `hw.battery.time_left` | gauge | `s` | development | Time left before battery is completely charged or discharged. |
| `hw.cpu.speed` | gauge | `Hz` | development | CPU current frequency. |
| `hw.cpu.speed.limit` | gauge | `Hz` | development | CPU maximum frequency. |
| `hw.energy` | counter | `J` | development | Energy consumed by the component. |
| `hw.errors` | counter | `{error}` | development | Number of errors encountered by the component. |
| `hw.fan.speed` | gauge | `rpm` | development | Fan speed in revolutions per minute. |
| `hw.fan.speed.limit` | gauge | `rpm` | development | Speed limit in rpm. |
| `hw.fan.speed_ratio` | gauge | `1` | development | Fan speed expressed as a fraction of its maximum speed. |
| `hw.gpu.io` | counter | `By` | development | Received and transmitted bytes by the GPU. |
| `hw.gpu.memory.limit` | updowncounter | `By` | development | Size of the GPU memory. |
| `hw.gpu.memory.usage` | updowncounter | `By` | development | GPU memory used. |
| `hw.gpu.memory.utilization` | gauge | `1` | development | Fraction of GPU memory used. |
| `hw.gpu.utilization` | gauge | `1` | development | Fraction of time spent in a specific task. |
| `hw.host.ambient_temperature` | gauge | `Cel` | development | Ambient (external) temperature of the physical host. |
| `hw.host.energy` | counter | `J` | development | Total energy consumed by the entire physical host, in joules. |
| `hw.host.heating_margin` | gauge | `Cel` | development | By how many degrees Celsius the temperature of the physical host can be increased, before reaching a warning… |
| `hw.host.power` | gauge | `W` | development | Instantaneous power consumed by the entire physical host in Watts (`hw.host.energy` is preferred). |
| `hw.logical_disk.limit` | updowncounter | `By` | development | Size of the logical disk. |
| `hw.logical_disk.usage` | updowncounter | `By` | development | Logical disk space usage. |
| `hw.logical_disk.utilization` | gauge | `1` | development | Logical disk space utilization as a fraction. |
| `hw.memory.size` | updowncounter | `By` | development | Size of the memory module. |
| `hw.network.bandwidth.limit` | updowncounter | `By/s` | development | Link speed. |
| `hw.network.bandwidth.utilization` | gauge | `1` | development | Utilization of the network bandwidth as a fraction. |
| `hw.network.io` | counter | `By` | development | Received and transmitted network traffic in bytes. |
| `hw.network.packets` | counter | `{packet}` | development | Received and transmitted network traffic in packets (or frames). |
| `hw.network.up` | updowncounter | `1` | development | Link status: `1` (up) or `0` (down). |
| `hw.physical_disk.endurance_utilization` | gauge | `1` | development | Endurance remaining for this SSD disk. |
| `hw.physical_disk.size` | updowncounter | `By` | development | Size of the disk. |
| `hw.physical_disk.smart` | gauge | `1` | development | Value of the corresponding S.M.A.R.T. (Self-Monitoring, Analysis,… |
| `hw.power` | gauge | `W` | development | Instantaneous power consumed by the component. |
| `hw.power_supply.limit` | updowncounter | `W` | development | Maximum power output of the power supply. |
| `hw.power_supply.usage` | updowncounter | `W` | development | Current power output of the power supply. |
| `hw.power_supply.utilization` | gauge | `1` | development | Utilization of the power supply as a fraction of its maximum output. |
| `hw.status` | updowncounter | `1` | development | Operational status: `1` (true) or `0` (false) for each of the possible states. |
| `hw.tape_drive.operations` | counter | `{operation}` | development | Operations performed by the tape drive. |
| `hw.temperature` | gauge | `Cel` | development | Temperature in degrees Celsius. |
| `hw.temperature.limit` | gauge | `Cel` | development | Temperature limit in degrees Celsius. |
| `hw.voltage` | gauge | `V` | development | Voltage measured by the sensor. |
| `hw.voltage.limit` | gauge | `V` | development | Voltage limit in Volts. |
| `hw.voltage.nominal` | gauge | `V` | development | Nominal (expected) voltage. |

### k8s (137)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `k8s.container.cpu.limit.current` | updowncounter | `{cpu}` | development | Maximum CPU resource limit currently configured for a running container. |
| `k8s.container.cpu.limit.desired` | updowncounter | `{cpu}` | development | Maximum CPU resource limit as defined by the container spec. |
| `k8s.container.cpu.limit.utilization` | gauge | `1` | development | The ratio of container CPU usage to its current CPU limit. |
| `k8s.container.cpu.request.current` | updowncounter | `{cpu}` | development | CPU resource requested currently configured for a running container. |
| `k8s.container.cpu.request.desired` | updowncounter | `{cpu}` | development | CPU resource requested as defined by the container spec. |
| `k8s.container.cpu.request.utilization` | gauge | `1` | development | The ratio of container CPU usage to its current CPU request. |
| `k8s.container.ephemeral_storage.limit` | updowncounter | `By` | development | Maximum ephemeral storage resource limit set for the container. |
| `k8s.container.ephemeral_storage.request` | updowncounter | `By` | development | Ephemeral storage resource requested for the container. |
| `k8s.container.ephemeral_storage.usage` | updowncounter | `By` | development | The ephemeral storage used by a container. |
| `k8s.container.memory.limit.current` | updowncounter | `By` | development | Maximum memory resource limit currently configured for a running container. |
| `k8s.container.memory.limit.desired` | updowncounter | `By` | development | Maximum memory resource limit as defined by the container spec. |
| `k8s.container.memory.limit.utilization` | gauge | `1` | development | The ratio of container memory working set to its current memory limit. |
| `k8s.container.memory.request.current` | updowncounter | `By` | development | Memory resource request currently configured for a running container. |
| `k8s.container.memory.request.desired` | updowncounter | `By` | development | Memory resource requested as defined by the container spec. |
| `k8s.container.memory.request.utilization` | gauge | `1` | development | The ratio of container memory working set to its current memory request. |
| `k8s.container.ready` | updowncounter | `{container}` | development | Indicates whether the container is currently marked as ready to accept traffic, based on its readiness probe… |
| `k8s.container.restart.count` | updowncounter | `{restart}` | development | Describes how many times the container has restarted (since the last counter reset). |
| `k8s.container.status.reason` | updowncounter | `{container}` | development | Describes the number of K8s containers that are currently in a state for a given reason. |
| `k8s.container.status.state` | updowncounter | `{container}` | development | Describes the number of K8s containers that are currently in a given state. |
| `k8s.container.storage.limit` | updowncounter | `By` | development | Maximum storage resource limit set for the container. |
| `k8s.container.storage.request` | updowncounter | `By` | development | Storage resource requested for the container. |
| `k8s.cronjob.job.active` | updowncounter | `{job}` | development | The number of actively running jobs for a cronjob. |
| `k8s.daemonset.node.current_scheduled` | updowncounter | `{node}` | development | Number of nodes that are running at least 1 daemon pod and are supposed to run the daemon pod. |
| `k8s.daemonset.node.desired_scheduled` | updowncounter | `{node}` | development | Number of nodes that should be running the daemon pod (including nodes currently running the daemon pod). |
| `k8s.daemonset.node.misscheduled` | updowncounter | `{node}` | development | Number of nodes that are running the daemon pod, but are not supposed to run the daemon pod. |
| `k8s.daemonset.node.ready` | updowncounter | `{node}` | development | Number of nodes that should be running the daemon pod and have one or more of the daemon pod running and… |
| `k8s.deployment.pod.available` | updowncounter | `{pod}` | development | Total number of available replica pods (ready for at least minReadySeconds) targeted by this deployment. |
| `k8s.deployment.pod.desired` | updowncounter | `{pod}` | development | Number of desired replica pods in this deployment. |
| `k8s.hpa.metric.target.cpu.average_utilization` | gauge | `1` | development | Target average utilization, in percentage, for CPU resource in HPA config. |
| `k8s.hpa.metric.target.cpu.average_value` | gauge | `{cpu}` | development | Target average value for CPU resource in HPA config. |
| `k8s.hpa.metric.target.cpu.value` | gauge | `{cpu}` | development | Target value for CPU resource in HPA config. |
| `k8s.hpa.pod.current` | updowncounter | `{pod}` | development | Current number of replica pods managed by this horizontal pod autoscaler, as last seen by the autoscaler. |
| `k8s.hpa.pod.desired` | updowncounter | `{pod}` | development | Desired number of replica pods managed by this horizontal pod autoscaler, as last calculated by the… |
| `k8s.hpa.pod.max` | updowncounter | `{pod}` | development | The upper limit for the number of replica pods to which the autoscaler can scale up. |
| `k8s.hpa.pod.min` | updowncounter | `{pod}` | development | The lower limit for the number of replica pods to which the autoscaler can scale down. |
| `k8s.job.pod.active` | updowncounter | `{pod}` | development | The number of pending and actively running pods for a job. |
| `k8s.job.pod.desired_successful` | updowncounter | `{pod}` | development | The desired number of successfully finished pods the job should be run with. |
| `k8s.job.pod.failed` | updowncounter | `{pod}` | development | The number of pods which reached phase Failed for a job. |
| `k8s.job.pod.max_parallel` | updowncounter | `{pod}` | development | The max desired number of pods the job should run at any given time. |
| `k8s.job.pod.successful` | updowncounter | `{pod}` | development | The number of pods which reached phase Succeeded for a job. |
| `k8s.namespace.phase` | updowncounter | `{namespace}` | development | Describes number of K8s namespaces that are currently in a given phase. |
| `k8s.node.condition.status` | updowncounter | `{node}` | development | Describes the condition of a particular Node. |
| `k8s.node.cpu.allocatable` | updowncounter | `{cpu}` | development | Amount of CPU allocatable on the node. |
| `k8s.node.cpu.time` | counter | `s` | release_candidate | Total CPU time consumed. |
| `k8s.node.cpu.usage` | gauge | `{cpu}` | release_candidate | Node's CPU usage, measured in CPUs. Range from 0 to the number of allocatable CPUs. |
| `k8s.node.ephemeral_storage.allocatable` | updowncounter | `By` | development | Amount of ephemeral-storage allocatable on the node. |
| `k8s.node.filesystem.available` | updowncounter | `By` | release_candidate | Node filesystem available bytes. |
| `k8s.node.filesystem.capacity` | updowncounter | `By` | release_candidate | Node filesystem capacity. |
| `k8s.node.filesystem.inode.count` | updowncounter | `{inode}` | release_candidate | The total inodes in the node's root filesystem. |
| `k8s.node.filesystem.inode.free` | updowncounter | `{inode}` | release_candidate | The free inodes in the node's root filesystem. |
| `k8s.node.filesystem.usage` | updowncounter | `By` | release_candidate | Node filesystem usage. |
| `k8s.node.memory.allocatable` | updowncounter | `By` | development | Amount of memory allocatable on the node. |
| `k8s.node.memory.available` | updowncounter | `By` | release_candidate | Node memory available. |
| `k8s.node.memory.rss` | updowncounter | `By` | release_candidate | Node memory RSS. |
| `k8s.node.memory.usage` | updowncounter | `By` | release_candidate | Memory usage of the Node. |
| `k8s.node.memory.working_set` | updowncounter | `By` | release_candidate | Node memory working set. |
| `k8s.node.network.errors` | counter | `{error}` | release_candidate | Node network errors. |
| `k8s.node.network.io` | counter | `By` | release_candidate | Network bytes for the Node. |
| `k8s.node.paging.faults` | counter | `{fault}` | release_candidate | Node memory paging faults. |
| `k8s.node.pid.limit` | updowncounter | `{thread}` | development | Total number of processes/threads allowed by the operating system on the node. |
| `k8s.node.pid.usage` | updowncounter | `{thread}` | development | Total number of existing processes and threads on the node. |
| `k8s.node.pod.allocatable` | updowncounter | `{pod}` | development | Amount of pods allocatable on the node. |
| `k8s.node.system_container.cpu.time` | counter | `s` | development | Node's system container CPU time. |
| `k8s.node.system_container.cpu.usage` | gauge | `{cpu}` | development | Node's system container CPU usage, measured in CPUs. |
| `k8s.node.system_container.memory.usage` | updowncounter | `By` | development | Node's system container memory usage. |
| `k8s.node.system_container.memory.working_set` | updowncounter | `By` | development | The amount of working set memory. |
| `k8s.node.uptime` | gauge | `s` | release_candidate | The time the Node has been running. |
| `k8s.persistentvolume.status.phase` | updowncounter | `{persistentvolume}` | development | Number of PersistentVolumes in a given phase. |
| `k8s.persistentvolume.storage.capacity` | updowncounter | `By` | development | The storage capacity of the PersistentVolume. |
| `k8s.persistentvolumeclaim.status.phase` | updowncounter | `{persistentvolumeclaim}` | development | Number of PersistentVolumeClaims in a given phase. |
| `k8s.persistentvolumeclaim.storage.capacity` | updowncounter | `By` | development | The actual storage capacity provisioned for the PersistentVolumeClaim. |
| `k8s.persistentvolumeclaim.storage.request` | updowncounter | `By` | development | The storage requested by the PersistentVolumeClaim. |
| `k8s.pod.cpu.limit.current` | updowncounter | `{cpu}` | development | Maximum CPU resource limit currently configured for a running Pod. |
| `k8s.pod.cpu.limit.desired` | updowncounter | `{cpu}` | development | Maximum CPU resource limit as defined by the Pod spec. |
| `k8s.pod.cpu.limit.utilization` | gauge | `1` | development | The ratio of Pod CPU usage to its current CPU limit. |
| `k8s.pod.cpu.request.current` | updowncounter | `{cpu}` | development | CPU resource requested currently configured for a running Pod. |
| `k8s.pod.cpu.request.desired` | updowncounter | `{cpu}` | development | CPU resource requested as defined by the Pod spec. |
| `k8s.pod.cpu.request.utilization` | gauge | `1` | development | The ratio of Pod CPU usage to its current CPU request. |
| `k8s.pod.cpu.time` | counter | `s` | release_candidate | Total CPU time consumed. |
| `k8s.pod.cpu.usage` | gauge | `{cpu}` | release_candidate | Pod's CPU usage, measured in CPUs. Range from 0 to the number of allocatable CPUs. |
| `k8s.pod.filesystem.available` | updowncounter | `By` | release_candidate | Pod filesystem available bytes. |
| `k8s.pod.filesystem.capacity` | updowncounter | `By` | release_candidate | Pod filesystem capacity. |
| `k8s.pod.filesystem.inode.used` | updowncounter | `{inode}` | development | The inodes used by the Pod's ephemeral storage. |
| `k8s.pod.filesystem.usage` | updowncounter | `By` | release_candidate | Pod filesystem usage. |
| `k8s.pod.memory.available` | updowncounter | `By` | release_candidate | Pod memory available. |
| `k8s.pod.memory.limit.current` | updowncounter | `By` | development | Maximum memory resource limit currently configured for a running Pod. |
| `k8s.pod.memory.limit.desired` | updowncounter | `By` | development | Maximum memory resource limit as defined by the Pod spec. |
| `k8s.pod.memory.limit.utilization` | gauge | `1` | development | The ratio of Pod memory working set to its current memory limit. |
| `k8s.pod.memory.request.current` | updowncounter | `By` | development | Memory resource request currently configured for a running Pod. |
| `k8s.pod.memory.request.desired` | updowncounter | `By` | development | Memory resource requested as defined by the Pod spec. |
| `k8s.pod.memory.request.utilization` | gauge | `1` | development | The ratio of Pod memory working set to its current memory request. |
| `k8s.pod.memory.rss` | updowncounter | `By` | release_candidate | Pod memory RSS. |
| `k8s.pod.memory.usage` | updowncounter | `By` | release_candidate | Memory usage of the Pod. |
| `k8s.pod.memory.working_set` | updowncounter | `By` | release_candidate | Pod memory working set. |
| `k8s.pod.network.errors` | counter | `{error}` | release_candidate | Pod network errors. |
| `k8s.pod.network.io` | counter | `By` | release_candidate | Network bytes for the Pod. |
| `k8s.pod.paging.faults` | counter | `{fault}` | release_candidate | Pod memory paging faults. |
| `k8s.pod.status.phase` | updowncounter | `{pod}` | development | Describes number of K8s Pods that are currently in a given phase. |
| `k8s.pod.status.reason` | updowncounter | `{pod}` | development | Describes the number of K8s Pods that are currently in a state for a given reason. |
| `k8s.pod.uptime` | gauge | `s` | release_candidate | The time the Pod has been running. |
| `k8s.pod.volume.available` | updowncounter | `By` | development | Pod volume storage space available. |
| `k8s.pod.volume.capacity` | updowncounter | `By` | development | Pod volume total capacity. |
| `k8s.pod.volume.inode.count` | updowncounter | `{inode}` | development | The total inodes in the filesystem of the Pod's volume. |
| `k8s.pod.volume.inode.free` | updowncounter | `{inode}` | development | The free inodes in the filesystem of the Pod's volume. |
| `k8s.pod.volume.inode.used` | updowncounter | `{inode}` | development | The inodes used by the filesystem of the Pod's volume. |
| `k8s.pod.volume.usage` | updowncounter | `By` | development | Pod volume usage. |
| `k8s.replicaset.pod.available` | updowncounter | `{pod}` | development | Total number of available replica pods (ready for at least minReadySeconds) targeted by this replicaset. |
| `k8s.replicaset.pod.desired` | updowncounter | `{pod}` | development | Number of desired replica pods in this replicaset. |
| `k8s.replicationcontroller.pod.available` | updowncounter | `{pod}` | development | Total number of available replica pods (ready for at least minReadySeconds) targeted by this replication… |
| `k8s.replicationcontroller.pod.desired` | updowncounter | `{pod}` | development | Number of desired replica pods in this replication controller. |
| `k8s.resourcequota.cpu.limit.hard` | updowncounter | `{cpu}` | development | The CPU limits in a specific namespace. The value represents the configured quota limit of the resource in… |
| `k8s.resourcequota.cpu.limit.used` | updowncounter | `{cpu}` | development | The CPU limits in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.resourcequota.cpu.request.hard` | updowncounter | `{cpu}` | development | The CPU requests in a specific namespace. The value represents the configured quota limit of the resource in… |
| `k8s.resourcequota.cpu.request.used` | updowncounter | `{cpu}` | development | The CPU requests in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.resourcequota.ephemeral_storage.limit.hard` | updowncounter | `By` | development | The sum of local ephemeral storage limits in the namespace. The value represents the configured quota limit… |
| `k8s.resourcequota.ephemeral_storage.limit.used` | updowncounter | `By` | development | The sum of local ephemeral storage limits in the namespace. The value represents the current observed total… |
| `k8s.resourcequota.ephemeral_storage.request.hard` | updowncounter | `By` | development | The sum of local ephemeral storage requests in the namespace. The value represents the configured quota… |
| `k8s.resourcequota.ephemeral_storage.request.used` | updowncounter | `By` | development | The sum of local ephemeral storage requests in the namespace. The value represents the current observed… |
| `k8s.resourcequota.hugepage_count.request.hard` | updowncounter | `{hugepage}` | development | The huge page requests in a specific namespace. The value represents the configured quota limit of the… |
| `k8s.resourcequota.hugepage_count.request.used` | updowncounter | `{hugepage}` | development | The huge page requests in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.resourcequota.memory.limit.hard` | updowncounter | `By` | development | The memory limits in a specific namespace. The value represents the configured quota limit of the resource… |
| `k8s.resourcequota.memory.limit.used` | updowncounter | `By` | development | The memory limits in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.resourcequota.memory.request.hard` | updowncounter | `By` | development | The memory requests in a specific namespace. The value represents the configured quota limit of the resource… |
| `k8s.resourcequota.memory.request.used` | updowncounter | `By` | development | The memory requests in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.resourcequota.object_count.hard` | updowncounter | `{object}` | development | The object count limits in a specific namespace. The value represents the configured quota limit of the… |
| `k8s.resourcequota.object_count.used` | updowncounter | `{object}` | development | The object count limits in a specific namespace. The value represents the current observed total usage of… |
| `k8s.resourcequota.persistentvolumeclaim_count.hard` | updowncounter | `{persistentvolumeclaim}` | development | The total number of PersistentVolumeClaims that can exist in the namespace. The value represents the… |
| `k8s.resourcequota.persistentvolumeclaim_count.used` | updowncounter | `{persistentvolumeclaim}` | development | The total number of PersistentVolumeClaims that can exist in the namespace. The value represents the current… |
| `k8s.resourcequota.storage.request.hard` | updowncounter | `By` | development | The storage requests in a specific namespace. The value represents the configured quota limit of the… |
| `k8s.resourcequota.storage.request.used` | updowncounter | `By` | development | The storage requests in a specific namespace. The value represents the current observed total usage of the… |
| `k8s.service.endpoint.count` | gauge | `{endpoint}` | development | Number of endpoints for a service by condition and address type. |
| `k8s.service.load_balancer.ingress.count` | gauge | `{ingress}` | development | Number of load balancer ingress points (external IPs/hostnames) assigned to the service. |
| `k8s.statefulset.pod.available` | updowncounter | `{pod}` | development | Total number of available replica pods (ready for at least minReadySeconds) targeted by this statefulset. |
| `k8s.statefulset.pod.current` | updowncounter | `{pod}` | development | The number of replica pods created by the statefulset controller from the statefulset version indicated by… |
| `k8s.statefulset.pod.desired` | updowncounter | `{pod}` | development | Number of desired replica pods in this statefulset. |
| `k8s.statefulset.pod.ready` | updowncounter | `{pod}` | development | The number of replica pods created for this statefulset with a Ready Condition. |
| `k8s.statefulset.pod.updated` | updowncounter | `{pod}` | development | Number of replica pods created by the statefulset controller from the statefulset version indicated by… |

### mcp (4)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `mcp.client.operation.duration` | histogram | `s` | development | The duration of the MCP request or notification as observed on the sender from the time it was sent until… |
| `mcp.client.session.duration` | histogram | `s` | development | The duration of the MCP session as observed on the MCP client. |
| `mcp.server.operation.duration` | histogram | `s` | development | MCP request or notification duration as observed on the receiver from the time it was received until the… |
| `mcp.server.session.duration` | histogram | `s` | development | The duration of the MCP session as observed on the MCP server. |

### messaging (4)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `messaging.client.consumed.messages` | counter | `{message}` | development | Number of messages that were delivered to the application. |
| `messaging.client.operation.duration` | histogram | `s` | development | Duration of messaging operation initiated by a producer or consumer client. |
| `messaging.client.sent.messages` | counter | `{message}` | development | Number of messages producer attempted to send to the broker. |
| `messaging.process.duration` | histogram | `s` | development | Duration of processing operation. |

### nfs (16)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `nfs.client.net.count` | counter | `{record}` | development | Reports the count of kernel NFS client TCP segments and UDP datagrams handled. |
| `nfs.client.net.tcp.connection.accepted` | counter | `{connection}` | development | Reports the count of kernel NFS client TCP connections accepted. |
| `nfs.client.operation.count` | counter | `{operation}` | development | Reports the count of kernel NFSv4+ client operations. |
| `nfs.client.procedure.count` | counter | `{procedure}` | development | Reports the count of kernel NFS client procedures. |
| `nfs.client.rpc.authrefresh.count` | counter | `{authrefresh}` | development | Reports the count of kernel NFS client RPC authentication refreshes. |
| `nfs.client.rpc.count` | counter | `{request}` | development | Reports the count of kernel NFS client RPCs sent, regardless of whether they're accepted/rejected by the… |
| `nfs.client.rpc.retransmit.count` | counter | `{retransmit}` | development | Reports the count of kernel NFS client RPC retransmits. |
| `nfs.server.fh.stale.count` | counter | `{fh}` | development | Reports the count of kernel NFS server stale file handles. |
| `nfs.server.io` | counter | `By` | development | Reports the count of kernel NFS server bytes returned to receive and transmit (read and write) requests. |
| `nfs.server.net.count` | counter | `{record}` | development | Reports the count of kernel NFS server TCP segments and UDP datagrams handled. |
| `nfs.server.net.tcp.connection.accepted` | counter | `{connection}` | development | Reports the count of kernel NFS server TCP connections accepted. |
| `nfs.server.operation.count` | counter | `{operation}` | development | Reports the count of kernel NFSv4+ server operations. |
| `nfs.server.procedure.count` | counter | `{procedure}` | development | Reports the count of kernel NFS server procedures. |
| `nfs.server.repcache.requests` | counter | `{request}` | development | Reports the kernel NFS server reply cache request count by cache hit status. |
| `nfs.server.rpc.count` | counter | `{request}` | development | Reports the count of kernel NFS server RPCs handled. |
| `nfs.server.thread.count` | updowncounter | `{thread}` | development | Reports the count of kernel NFS server available threads. |

### nodejs (9)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `nodejs.eventloop.delay.max` | gauge | `s` | development | Event loop maximum delay. |
| `nodejs.eventloop.delay.mean` | gauge | `s` | development | Event loop mean delay. |
| `nodejs.eventloop.delay.min` | gauge | `s` | development | Event loop minimum delay. |
| `nodejs.eventloop.delay.p50` | gauge | `s` | development | Event loop 50 percentile delay. |
| `nodejs.eventloop.delay.p90` | gauge | `s` | development | Event loop 90 percentile delay. |
| `nodejs.eventloop.delay.p99` | gauge | `s` | development | Event loop 99 percentile delay. |
| `nodejs.eventloop.delay.stddev` | gauge | `s` | development | Event loop standard deviation delay. |
| `nodejs.eventloop.time` | counter | `s` | development | Cumulative duration of time the event loop has been in each state. |
| `nodejs.eventloop.utilization` | gauge | `1` | development | Event loop utilization. |

### openshift (20)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `openshift.clusterquota.cpu.limit.hard` | updowncounter | `{cpu}` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.cpu.limit.used` | updowncounter | `{cpu}` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.cpu.request.hard` | updowncounter | `{cpu}` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.cpu.request.used` | updowncounter | `{cpu}` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.ephemeral_storage.limit.hard` | updowncounter | `By` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.ephemeral_storage.limit.used` | updowncounter | `By` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.ephemeral_storage.request.hard` | updowncounter | `By` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.ephemeral_storage.request.used` | updowncounter | `By` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.hugepage_count.request.hard` | updowncounter | `{hugepage}` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.hugepage_count.request.used` | updowncounter | `{hugepage}` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.memory.limit.hard` | updowncounter | `By` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.memory.limit.used` | updowncounter | `By` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.memory.request.hard` | updowncounter | `By` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.memory.request.used` | updowncounter | `By` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.object_count.hard` | updowncounter | `{object}` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.object_count.used` | updowncounter | `{object}` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.persistentvolumeclaim_count.hard` | updowncounter | `{persistentvolumeclaim}` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.persistentvolumeclaim_count.used` | updowncounter | `{persistentvolumeclaim}` | development | The current observed total usage of the resource across all projects. |
| `openshift.clusterquota.storage.request.hard` | updowncounter | `By` | development | The enforced hard limit of the resource across all projects. |
| `openshift.clusterquota.storage.request.used` | updowncounter | `By` | development | The current observed total usage of the resource across all projects. |

### otel (17)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `otel.sdk.exporter.log.exported` | counter | `{log_record}` | development | The number of log records for which the export has finished, either successful or failed. |
| `otel.sdk.exporter.log.inflight` | updowncounter | `{log_record}` | development | The number of log records which were passed to the exporter, but that have not been exported yet (neither… |
| `otel.sdk.exporter.metric_data_point.exported` | counter | `{data_point}` | development | The number of metric data points for which the export has finished, either successful or failed. |
| `otel.sdk.exporter.metric_data_point.inflight` | updowncounter | `{data_point}` | development | The number of metric data points which were passed to the exporter, but that have not been exported yet… |
| `otel.sdk.exporter.operation.duration` | histogram | `s` | development | The duration of exporting a batch of telemetry records. |
| `otel.sdk.exporter.span.exported` | counter | `{span}` | development | The number of spans for which the export has finished, either successful or failed. |
| `otel.sdk.exporter.span.inflight` | updowncounter | `{span}` | development | The number of spans which were passed to the exporter, but that have not been exported yet (neither… |
| `otel.sdk.log.created` | counter | `{log_record}` | development | The number of log records submitted to an enabled `Logger`. |
| `otel.sdk.metric_reader.collection.duration` | histogram | `s` | development | The duration of the collect operation of the metric reader. |
| `otel.sdk.processor.log.processed` | counter | `{log_record}` | development | The number of log records for which the processing has finished, either successful or failed. |
| `otel.sdk.processor.log.queue.capacity` | updowncounter | `{log_record}` | development | The maximum number of log records the queue of a given instance of an SDK log processor can hold. |
| `otel.sdk.processor.log.queue.size` | updowncounter | `{log_record}` | development | The number of log records in the queue of a given instance of an SDK log processor. |
| `otel.sdk.processor.span.processed` | counter | `{span}` | development | The number of spans for which the processing has finished, either successful or failed. |
| `otel.sdk.processor.span.queue.capacity` | updowncounter | `{span}` | development | The maximum number of spans the queue of a given instance of an SDK span processor can hold. |
| `otel.sdk.processor.span.queue.size` | updowncounter | `{span}` | development | The number of spans in the queue of a given instance of an SDK span processor. |
| `otel.sdk.span.live` | updowncounter | `{span}` | development | The number of created spans with `recording=true` for which the end operation has not been called yet. |
| `otel.sdk.span.started` | counter | `{span}` | development | The number of created spans. |

### process (15)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `process.context_switches` | counter | `{context_switch}` | release_candidate | Number of times the process has been context switched. |
| `process.cpu.time` | counter | `s` | release_candidate | Total CPU seconds broken down by different CPU modes. |
| `process.cpu.utilization` | gauge | `1` | release_candidate | Difference in process.cpu.time since the last measurement, divided by the elapsed time and number of CPUs… |
| `process.disk.io` | counter | `By` | release_candidate | Disk bytes transferred. |
| `process.disk.operations` | counter | `{operation}` | development | Number of disk operations performed by the process. |
| `process.memory.usage` | updowncounter | `By` | release_candidate | The amount of physical memory in use. |
| `process.memory.utilization` | gauge | `1` | development | Percentage of total physical memory that is used by the process. |
| `process.memory.virtual` | updowncounter | `By` | release_candidate | The amount of committed virtual memory. |
| `process.network.io` | counter | `By` | release_candidate | Network bytes transferred. |
| `process.paging.faults` | counter | `{fault}` | release_candidate | Number of page faults the process has made. |
| `process.signals_pending` | updowncounter | `{signal}` | development | Number of pending signals for the process. |
| `process.thread.count` | updowncounter | `{thread}` | release_candidate | Process threads count. |
| `process.unix.file_descriptor.count` | updowncounter | `{file_descriptor}` | release_candidate | Number of UNIX file descriptors in use by the process. |
| `process.uptime` | gauge | `s` | release_candidate | The time the process has been running. |
| `process.windows.handle.count` | updowncounter | `{handle}` | release_candidate | Number of handles held by the process. |

### system (49)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `system.cpu.frequency` | gauge | `Hz` | development | Operating frequency of the logical CPU in Hertz. |
| `system.cpu.linux.pressure.some_time` | counter | `s` | development | Total time in which at least some runnable tasks were delayed due to a lack of CPU. |
| `system.cpu.logical.count` | updowncounter | `{cpu}` | development | Reports the number of logical (virtual) processor cores created by the operating system to manage… |
| `system.cpu.physical.count` | updowncounter | `{cpu}` | development | Reports the number of actual physical processor cores on the hardware. |
| `system.cpu.time` | counter | `s` | development | Seconds each logical CPU spent on each mode. |
| `system.cpu.utilization` | gauge | `1` | development | For each logical CPU, the utilization is calculated as the change in cumulative CPU time (cpu.time) over a… |
| `system.disk.io` | counter | `By` | development | Disk bytes transferred. |
| `system.disk.io_time` | counter | `s` | development | Time disk spent activated. |
| `system.disk.limit` | updowncounter | `By` | development | The total storage capacity of the disk. |
| `system.disk.merged` | counter | `{operation}` | development | The number of disk reads/writes merged into single physical disk access operations. |
| `system.disk.operation_time` | counter | `s` | development | Sum of the time each operation took to complete. |
| `system.disk.operations` | counter | `{operation}` | development | Disk operations count. |
| `system.filesystem.limit` | updowncounter | `By` | development | The total storage capacity of the filesystem. |
| `system.filesystem.lock.count` | updowncounter | `{lock}` | development | Filesystem lock counts. |
| `system.filesystem.usage` | updowncounter | `By` | development | Reports a filesystem's space usage across different states. |
| `system.filesystem.utilization` | gauge | `1` | development | Fraction of filesystem bytes used. |
| `system.io.linux.pressure.full_time` | counter | `s` | development | Total time in which all non-idle tasks were stalled simultaneously waiting for IO. |
| `system.io.linux.pressure.some_time` | counter | `s` | development | Total time in which at least some non-idle tasks were stalled waiting for IO. |
| `system.irq.linux.pressure.full_time` | counter | `s` | development | Total time in which all non-idle tasks were stalled due to IRQ or softirq handling. |
| `system.memory.limit` | updowncounter | `By` | development | Total virtual memory available in the system. |
| `system.memory.linux.available` | updowncounter | `By` | development | An estimate of how much memory is available for starting new applications, without causing swapping. |
| `system.memory.linux.buffers` | updowncounter | `By` | development | Memory used by kernel buffers. |
| `system.memory.linux.cached` | updowncounter | `By` | development | Memory used by the page cache. |
| `system.memory.linux.free` | updowncounter | `By` | development | Physical memory left completely unused by the system, excluding memory used by buffers and the page cache. |
| `system.memory.linux.hugepages.limit` | updowncounter | `{page}` | development | Total number of hugepages available. |
| `system.memory.linux.hugepages.page_size` | updowncounter | `By` | development | System hugepage size in bytes. |
| `system.memory.linux.hugepages.reserved` | updowncounter | `{page}` | development | Number of reserved hugepages. |
| `system.memory.linux.hugepages.surplus` | updowncounter | `{page}` | development | Number of surplus hugepages. |
| `system.memory.linux.hugepages.usage` | updowncounter | `{page}` | development | Number of hugepages in use by state. |
| `system.memory.linux.hugepages.utilization` | gauge | `1` | development | Percentage of hugepages in use by state. |
| `system.memory.linux.pressure.full_time` | counter | `s` | development | Total time in which all non-idle tasks were stalled simultaneously due to a lack of memory. |
| `system.memory.linux.pressure.some_time` | counter | `s` | development | Total time in which at least some non-idle tasks were stalled due to a lack of memory. |
| `system.memory.linux.shared` | updowncounter | `By` | development | Shared memory used (mostly by tmpfs). |
| `system.memory.linux.slab.usage` | updowncounter | `By` | development | Reports the memory used by the Linux kernel for managing caches of frequently used objects. |
| `system.memory.usage` | updowncounter | `By` | development | Reports memory by state. |
| `system.memory.utilization` | gauge | `1` | development | Fraction of memory bytes by state. |
| `system.network.connection.count` | updowncounter | `{connection}` | development | The number of connections. |
| `system.network.errors` | counter | `{error}` | development | Count of network errors detected. |
| `system.network.io` | counter | `By` | development | The number of bytes transmitted and received. |
| `system.network.packet.count` | counter | `{packet}` | development | The number of packets transferred. |
| `system.network.packet.dropped` | counter | `{packet}` | development | Count of packets that are dropped or discarded even though there was no error. |
| `system.paging.faults` | counter | `{fault}` | development | The number of page faults. |
| `system.paging.operations` | counter | `{operation}` | development | The number of paging operations. |
| `system.paging.usage` | updowncounter | `By` | development | UNIX swap or windows pagefile usage. |
| `system.paging.utilization` | gauge | `1` | development | Swap (UNIX) or pagefile (windows) utilization. |
| `system.process.count` | updowncounter | `{process}` | development | Total number of processes in each state. |
| `system.process.created` | counter | `{process}` | development | Total number of processes created over uptime of the host. |
| `system.process.limit` | updowncounter | `{thread}` | development | The maximum number of concurrent processes/tasks allowed by the operating system. |
| `system.uptime` | gauge | `s` | development | The time the system has been running. |

### v8js (6)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `v8js.gc.duration` | histogram | `s` | development | Garbage collection duration. |
| `v8js.memory.heap.space.available_size` | updowncounter | `By` | development | Heap space available size. |
| `v8js.memory.heap.space.physical_size` | updowncounter | `By` | development | Committed size of a heap space. |
| `v8js.memory.heap.space.size` | updowncounter | `By` | development | Total heap memory size pre-allocated for a heap space. |
| `v8js.memory.heap.used` | updowncounter | `By` | development | Heap Memory size allocated. |
| `v8js.resource.active` | gauge | `{resource}` | development | Gauge of the active resources that are currently keeping the event loop alive. |

### vcs (10)

| Name | Instrument | Unit | Stability | Description |
|---|---|---|---|---|
| `vcs.change.count` | updowncounter | `{change}` | release_candidate | The number of changes (pull requests/merge requests/changelists) in a repository, categorized by their state… |
| `vcs.change.duration` | gauge | `s` | release_candidate | The time duration a change (pull request/merge request/changelist) has been in a given state. |
| `vcs.change.time_to_approval` | gauge | `s` | development | The amount of time since its creation it took a change (pull request/merge request/changelist) to get the… |
| `vcs.change.time_to_merge` | gauge | `s` | development | The amount of time since its creation it took a change (pull request/merge request/changelist) to get merged… |
| `vcs.contributor.count` | gauge | `{contributor}` | release_candidate | The number of unique contributors to a repository. |
| `vcs.ref.count` | updowncounter | `{ref}` | release_candidate | The number of refs of type branch or tag in a repository. |
| `vcs.ref.lines_delta` | gauge | `{line}` | release_candidate | The number of lines added/removed in a ref (branch) relative to the ref from the `vcs.ref.base.name`… |
| `vcs.ref.revisions_delta` | gauge | `{revision}` | release_candidate | The number of revisions (commits) a ref (branch) is ahead/behind the branch from the `vcs.ref.base.name`… |
| `vcs.ref.time` | gauge | `s` | release_candidate | Time a ref (branch) created from the default branch (trunk) has existed. The `ref.type` attribute will… |
| `vcs.repository.count` | updowncounter | `{repository}` | release_candidate | The number of repositories in an organization. |

## 4. Deprecated names to alias on ingest (113)

Older SDKs and instrumentations still send these. Store them under the received name, and add a normalised alias so that queries and dashboards work across versions.

**Metrics (90):** `container.memory.paging.faults`, `cpu.frequency`, `cpu.time`, `cpu.utilization`, `db.client.connection.max`, `db.client.connections.create_time`, `db.client.connections.idle.max`, `db.client.connections.idle.min`, `db.client.connections.max`, `db.client.connections.pending_requests`, `db.client.connections.timeouts`, `db.client.connections.usage`, `db.client.connections.use_time`, `db.client.connections.wait_time`, `db.client.cosmosdb.active_instance.count`, `db.client.cosmosdb.operation.request_charge`, `gen_ai.client.operation.time_per_output_chunk`, `gen_ai.client.operation.time_to_first_chunk`, `gen_ai.client.token.usage`, `jvm.buffer.memory.usage`, `k8s.container.cpu.limit`, `k8s.container.cpu.limit_utilization`, `k8s.container.cpu.request`, `k8s.container.cpu.request_utilization`, `k8s.container.memory.limit`, `k8s.container.memory.request`, `k8s.cronjob.active_jobs`, `k8s.daemonset.current_scheduled_nodes`, `k8s.daemonset.desired_scheduled_nodes`, `k8s.daemonset.misscheduled_nodes`, `k8s.daemonset.ready_nodes`, `k8s.deployment.available_pods`, `k8s.deployment.desired_pods`, `k8s.hpa.current_pods`, `k8s.hpa.desired_pods`, `k8s.hpa.max_pods`, `k8s.hpa.min_pods`, `k8s.job.active_pods`, `k8s.job.desired_successful_pods`, `k8s.job.failed_pods`, `k8s.job.max_parallel_pods`, `k8s.job.successful_pods`, `k8s.node.allocatable.cpu`, `k8s.node.allocatable.ephemeral_storage`, `k8s.node.allocatable.memory`, `k8s.node.allocatable.pods`, `k8s.node.memory.paging.faults`, `k8s.pod.memory.paging.faults`, `k8s.replicaset.available_pods`, `k8s.replicaset.desired_pods`, `k8s.replication_controller.available_pods`, `k8s.replication_controller.desired_pods`, `k8s.replicationcontroller.available_pods`, `k8s.replicationcontroller.desired_pods`, `k8s.statefulset.current_pods`, `k8s.statefulset.desired_pods`, `k8s.statefulset.ready_pods`, `k8s.statefulset.updated_pods`, `messaging.client.published.messages`, `messaging.process.messages`, `messaging.publish.duration`, `messaging.publish.messages`, `messaging.receive.duration`, `messaging.receive.messages`, `otel.sdk.exporter.span.exported.count`, `otel.sdk.exporter.span.inflight.count`, `otel.sdk.processor.span.processed.count`, `otel.sdk.span.ended`, `otel.sdk.span.ended.count`, `otel.sdk.span.live.count`, `process.open_file_descriptor.count`, `rpc.client.duration`, `rpc.client.request.size`, `rpc.client.requests_per_rpc`, `rpc.client.response.size`, `rpc.client.responses_per_rpc`, `rpc.server.duration`, `rpc.server.request.size`, `rpc.server.requests_per_rpc`, `rpc.server.response.size`, `rpc.server.responses_per_rpc`, `system.linux.memory.available`, `system.linux.memory.slab.usage`, `system.memory.shared`, `system.network.connections`, `system.network.dropped`, `system.network.packets`, `v8js.heap.space.available_size`, `v8js.heap.space.physical_size`, `v8js.memory.heap.limit`

**Events (13):** `app.crash`, `app.jank`, `app.screen.click`, `app.widget.click`, `az.resource.log`, `gen_ai.assistant.message`, `gen_ai.choice`, `gen_ai.system.message`, `gen_ai.tool.message`, `gen_ai.user.message`, `rpc.message`, `session.end`, `session.start`

**Spans (10):** `anthropic.inference.client`, `aws.bedrock.client`, `azure.ai.inference.client`, `gen_ai.embeddings.client`, `gen_ai.execute_tool.internal`, `gen_ai.inference.client`, `gen_ai.invoke_agent.client`, `gen_ai.invoke_workflow.internal`, `gen_ai.retrieval.client`, `openai.inference.client`

# OTel tier 2: .NET (dotnet, kestrel, aspnetcore, signalr)

Tier 2 (deferred): not implemented yet. Names are stored as-is today; this list is the ready-to-promote catalog subset. Order: support-order.md section 2. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No until implemented. Promote to tier 1 if your own C# apps are already sent. ASP.NET Core auth/identity/authorization/memory-pool entries are in tier 3.

## .NET metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `dotnet.assembly.count` | metric updowncounter `{assembly}` | Deferred | The number of .NET assemblies that are currently loaded. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.exceptions` | metric counter `{exception}` | Deferred | The number of exceptions that have been thrown in managed code. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.collections` | metric counter `{collection}` | Deferred | The number of garbage collections that have occurred since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.heap.total_allocated` | metric counter `By` | Deferred | The _approximate_ number of bytes allocated on the managed GC heap since the process has started. The… (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.last_collection.heap.fragmentation.size` | metric updowncounter `By` | Deferred | The heap fragmentation, as observed during the latest garbage collection. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.last_collection.heap.size` | metric updowncounter `By` | Deferred | The managed GC heap size (including fragmentation), as observed during the latest garbage collection. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.last_collection.memory.committed_size` | metric updowncounter `By` | Deferred | The amount of committed virtual memory in use by the .NET GC, as observed during the latest garbage… (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.gc.pause.time` | metric counter `s` | Deferred | The total amount of time paused in GC since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.jit.compilation.time` | metric counter `s` | Deferred | The amount of time the JIT compiler has spent compiling methods since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.jit.compiled_il.size` | metric counter `By` | Deferred | Count of bytes of intermediate language that have been compiled since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.jit.compiled_methods` | metric counter `{method}` | Deferred | The number of times the JIT compiler (re)compiled methods since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.monitor.lock_contentions` | metric counter `{contention}` | Deferred | The number of times there was contention when trying to acquire a monitor lock since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.process.cpu.count` | metric updowncounter `{cpu}` | Deferred | The number of processors available to the process. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.process.cpu.time` | metric counter `s` | Deferred | CPU time used by the process. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.process.memory.working_set` | metric updowncounter `By` | Deferred | The number of bytes of physical memory mapped to the process context. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.thread_pool.queue.length` | metric updowncounter `{work_item}` | Deferred | The number of work items that are currently queued to be processed by the thread pool. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.thread_pool.thread.count` | metric updowncounter `{thread}` | Deferred | The number of thread pool threads that currently exist. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.thread_pool.work_item.count` | metric counter `{work_item}` | Deferred | The number of work items that the thread pool has completed since the process has started. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.timer.count` | metric updowncounter `{timer}` | Deferred | The number of timer instances that are currently active. (stable) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |

## .NET spans

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `dotnet.dns.lookup` | span internal | Deferred | Span definition in area `dotnet` (stability: development) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.http.connection_setup` | span internal | Deferred | Span definition in area `dotnet` (stability: development) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.http.request.wait_for_connection` | span internal | Deferred | Span definition in area `dotnet` (stability: development) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.socket.connect` | span internal | Deferred | Span definition in area `dotnet` (stability: development) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |
| `dotnet.tls.handshake` | span internal | Deferred | Span definition in area `dotnet` (stability: development) | - | support-order.md section 2 (deferred); build when `dotnet` apps are sent to the store | .NET runtime (GC, JIT, thread pool, networking) | Yes | No |

## Kestrel metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `kestrel.active_connections` | metric updowncounter `{connection}` | Deferred | Number of connections that are currently active on the server. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.active_tls_handshakes` | metric updowncounter `{handshake}` | Deferred | Number of TLS handshakes that are currently in progress on the server. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.connection.duration` | metric histogram `s` | Deferred | The duration of connections on the server. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.queued_connections` | metric updowncounter `{connection}` | Deferred | Number of connections that are currently queued and are waiting to start. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.queued_requests` | metric updowncounter `{request}` | Deferred | Number of HTTP requests on multiplexed connections (HTTP/2 and HTTP/3) that are currently queued and are… (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.rejected_connections` | metric counter `{connection}` | Deferred | Number of connections rejected by the server. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.tls_handshake.duration` | metric histogram `s` | Deferred | The duration of TLS handshakes on the server. (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |
| `kestrel.upgraded_connections` | metric updowncounter `{connection}` | Deferred | Number of connections that are currently upgraded (WebSockets). . (stable) | - | support-order.md section 2 (deferred); build when `kestrel` apps are sent to the store | Kestrel web server (ASP.NET Core) | Yes | No |

## ASP.NET Core metrics (routing, exceptions, rate limiting)

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `aspnetcore.diagnostics.exceptions` | metric counter `{exception}` | Deferred | Number of exceptions caught by exception handling middleware. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.rate_limiting.active_request_leases` | metric updowncounter `{request}` | Deferred | Number of requests that are currently active on the server that hold a rate limiting lease. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.rate_limiting.queued_requests` | metric updowncounter `{request}` | Deferred | Number of requests that are currently queued, waiting to acquire a rate limiting lease. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.rate_limiting.request.time_in_queue` | metric histogram `s` | Deferred | The time the request spent in a queue waiting to acquire a rate limiting lease. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.rate_limiting.request_lease.duration` | metric histogram `s` | Deferred | The duration of rate limiting lease held by requests on the server. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.rate_limiting.requests` | metric counter `{request}` | Deferred | Number of requests that tried to acquire a rate limiting lease. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |
| `aspnetcore.routing.match_attempts` | metric counter `{match_attempt}` | Deferred | Number of requests that were attempted to be matched to an endpoint. (stable) | - | support-order.md section 2 (deferred); build when `aspnetcore` apps are sent to the store | ASP.NET Core web framework | Yes | No |

## SignalR metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `signalr.server.active_connections` | metric updowncounter `{connection}` | Deferred | Number of connections that are currently active on the server. (stable) | - | support-order.md section 2 (deferred); build when `signalr` apps are sent to the store | SignalR real-time connections | Yes | No |
| `signalr.server.connection.duration` | metric histogram `s` | Deferred | The duration of connections on the server. (stable) | - | support-order.md section 2 (deferred); build when `signalr` apps are sent to the store | SignalR real-time connections | Yes | No |

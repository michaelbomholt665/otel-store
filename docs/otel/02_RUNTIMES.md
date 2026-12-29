# OTel tier 2: language runtimes (Node.js, V8, CPython, Go)

Tier 2 (deferred): not implemented yet. Names are stored as-is today; this list is the ready-to-promote catalog subset. Order: support-order.md section 2. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No until implemented. Trigger: add each section when an app in that language is sent.

## Node.js metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `nodejs.eventloop.delay.max` | metric gauge `s` | Deferred | Event loop maximum delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.mean` | metric gauge `s` | Deferred | Event loop mean delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.min` | metric gauge `s` | Deferred | Event loop minimum delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.p50` | metric gauge `s` | Deferred | Event loop 50 percentile delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.p90` | metric gauge `s` | Deferred | Event loop 90 percentile delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.p99` | metric gauge `s` | Deferred | Event loop 99 percentile delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.delay.stddev` | metric gauge `s` | Deferred | Event loop standard deviation delay. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.time` | metric counter `s` | Deferred | Cumulative duration of time the event loop has been in each state. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |
| `nodejs.eventloop.utilization` | metric gauge `1` | Deferred | Event loop utilization. (development) | - | support-order.md section 2 (deferred); build when `nodejs` apps are sent to the store | Node.js runtime (event loop) | Yes | No |

## V8 metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `v8js.gc.duration` | metric histogram `s` | Deferred | Garbage collection duration. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |
| `v8js.memory.heap.space.available_size` | metric updowncounter `By` | Deferred | Heap space available size. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |
| `v8js.memory.heap.space.physical_size` | metric updowncounter `By` | Deferred | Committed size of a heap space. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |
| `v8js.memory.heap.space.size` | metric updowncounter `By` | Deferred | Total heap memory size pre-allocated for a heap space. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |
| `v8js.memory.heap.used` | metric updowncounter `By` | Deferred | Heap Memory size allocated. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |
| `v8js.resource.active` | metric gauge `{resource}` | Deferred | Gauge of the active resources that are currently keeping the event loop alive. (development) | - | support-order.md section 2 (deferred); build when `v8js` apps are sent to the store | V8 JavaScript engine (heap, GC) | Yes | No |

## CPython metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `cpython.gc.collected_objects` | metric counter `{object}` | Deferred | The total number of objects collected inside a generation since interpreter start. (development) | - | support-order.md section 2 (deferred); build when `cpython` apps are sent to the store | CPython runtime (garbage collector) | Yes | No |
| `cpython.gc.collections` | metric counter `{collection}` | Deferred | The number of times a generation was collected since interpreter start. (development) | - | support-order.md section 2 (deferred); build when `cpython` apps are sent to the store | CPython runtime (garbage collector) | Yes | No |
| `cpython.gc.uncollectable_objects` | metric counter `{object}` | Deferred | The total number of objects which were found to be uncollectable inside a generation since interpreter start. (development) | - | support-order.md section 2 (deferred); build when `cpython` apps are sent to the store | CPython runtime (garbage collector) | Yes | No |

## Go metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `go.config.gogc` | metric updowncounter `%` | Deferred | Heap size target percentage configured by the user, otherwise 100. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.cpu.time` | metric counter `s` | Deferred | Estimated CPU time spent by the Go runtime. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.goroutine.count` | metric updowncounter `{goroutine}` | Deferred | Count of live goroutines. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.allocated` | metric counter `By` | Deferred | Memory allocated to the heap by the application. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.allocations` | metric counter `{allocation}` | Deferred | Count of allocations to the heap by the application. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.gc.cycles` | metric counter `{gc_cycle}` | Deferred | Number of completed GC cycles. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.gc.goal` | metric updowncounter `By` | Deferred | Heap size target for the end of the GC cycle. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.gc.pause.duration` | metric histogram `s` | Deferred | Distribution of individual GC-related stop-the-world pause latencies. This is the time from deciding to stop… (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.limit` | metric updowncounter `By` | Deferred | Go runtime memory limit configured by the user, if a limit exists. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.memory.used` | metric updowncounter `By` | Deferred | Memory used by the Go runtime. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.mutex.wait.time` | metric counter `s` | Deferred | Approximate cumulative time goroutines have spent blocked on a `sync.Mutex`, `sync.RWMutex`, or… (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.processor.limit` | metric updowncounter `{thread}` | Deferred | The number of OS threads that can execute user-level Go code simultaneously. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |
| `go.schedule.duration` | metric histogram `s` | Deferred | The time goroutines have spent in the scheduler in a runnable state before actually running. (development) | - | support-order.md section 2 (deferred); build when `go` apps are sent to the store | Go runtime (goroutines, heap, GC, scheduler) | Yes | No |

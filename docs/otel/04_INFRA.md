# OTel tier 2: infrastructure (container, dns, hardware rest)

Tier 2 (deferred): not implemented yet. Names are stored as-is today; this list is the ready-to-promote catalog subset. Order: support-order.md section 2. Same columns as `05_PROJECT_METRICS.md`; `Connected` = No until implemented. Hardware: CPU speed, temperature, memory module, errors/status, disk wear, battery, network link. Fans, power, voltage, energy, tape and host power are tier 4 (never).

## Container metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `container.cpu.time` | metric counter `s` | Deferred | Total CPU time consumed. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.cpu.usage` | metric gauge `{cpu}` | Deferred | Container's CPU usage, measured in CPUs. Range from 0 to the number of allocatable CPUs. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.disk.io` | metric counter `By` | Deferred | Disk bytes for the container. (development) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.filesystem.available` | metric updowncounter `By` | Deferred | Container filesystem available bytes. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.filesystem.capacity` | metric updowncounter `By` | Deferred | Container filesystem capacity. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.filesystem.usage` | metric updowncounter `By` | Deferred | Container filesystem usage. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.memory.available` | metric updowncounter `By` | Deferred | Container memory available. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.memory.rss` | metric updowncounter `By` | Deferred | Container memory RSS. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.memory.usage` | metric updowncounter `By` | Deferred | Memory usage of the container. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.memory.working_set` | metric updowncounter `By` | Deferred | Container memory working set. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.network.io` | metric counter `By` | Deferred | Network bytes for the container. (development) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.paging.faults` | metric counter `{fault}` | Deferred | Container memory paging faults. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |
| `container.uptime` | metric gauge `s` | Deferred | The time the container has been running. (release_candidate) | - | support-order.md section 2 (deferred); build when `container` apps are sent to the store | Container resource usage | Yes | No |

## DNS metrics

| name | kind | support | what it captures | replaces deprecated | basis | function type | Catalog | Connected |
|---|---|---|---|---|---|---|---|---|
| `dns.lookup.duration` | metric histogram `s` | Deferred | Measures the time taken to perform a DNS lookup. (development) | - | support-order.md section 2 (deferred); build when `dns` apps are sent to the store | DNS lookups | Yes | No |

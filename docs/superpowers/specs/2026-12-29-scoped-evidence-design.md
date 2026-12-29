# Scoped evidence and stored data

Implement [Section 1](../../otel/UPGRADES.md) for trace evidence. A project is the exact resource `service.namespace`. A service is `service.name`. Never derive one from the other. Preserve `service.version`, `service.instance.id` and `deployment.environment.name` (fallback: `deployment.environment`).

At server startup, migrate DuckDB transactionally using retained Protobuf resources. Keep payloads, keys and first-copy semantics intact. Abort on unreadable payloads without marking migration complete. Use the same extraction during ingestion.

Expose `projects list`, `services list`, `traces list` and `traces get TRACE_ID` through read-only loopback GETs. Missing namespaces appear as unassigned. Use `--unassigned` to distinguish them from a literal project named “unassigned”. No project selector means all projects. Scope is not authorization.

Filter spans before aggregation, ordering and pagination. Report partial traces when scope excludes stored spans. Do not count excluded spans or treat a page break as a partial trace. Bind continuations to selection and time window. Keep existing whole-trace queries distinct from these diagnostic reads.

Default to terminal text. Use global `--ai` for NDJSON unless `--fmt` overrides it. On failure return a nonzero exit, stderr diagnostics and no success record. Do not start a store, ingest reads or run maintenance from diagnostic commands.

Verify a legacy store, fresh ingestion, restart, duplicate service names, missing namespace, mixed traces, pagination and failures. Defer metrics, logs, advanced filters and presentation polish.

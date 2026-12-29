# ots init

Use Cobra in internal/cli for human and automation output. Default to --user (text); --ai selects NDJSON. Reject conflicting modes. Let --fmt override the format with text, JSON or NDJSON. Bare --fmt selects JSON.

Create only ots.json. Keep existing files and validate them. In internal/config overlay port and database path on 24750 and ./otel-store.duckdb. Keep loopback fixed. Do not initialize DuckDB.

Build development bin/ots with the absolute repository .otel directory. Link it once from ~/.local/bin/ots. Build production separately with ~/.config/dashboard. Do not infer the mode from the current directory: the link must work from anywhere.

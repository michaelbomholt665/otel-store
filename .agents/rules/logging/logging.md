---
trigger: glob
globs:
  - "internal/**/*.go"
  - "main.go"
description: Basic logging rules
---
# Logging

- Define every message in `src/telemetry/catalog/`, never at the call site. Give it `{...}` fields for the relevant facts.
- Log with `emit!(Entry)`, raise errors with `fault!(entry)`. No `tracing::` macros and no `eprintln!` for diagnostics.
- An error is returned or logged, not both. A logged error has an `error_code`.
- Levels: `Trace` per file or row, `Info` something happened, `Hint` what the user can do, `Warning` skipped or degraded, `Error` failed.
- Codes are snake_case with a category prefix (`cfg_`, `dbm_`, `snp_`, `brn_`, `wch_`, `doc_`) and are never renamed or reused.
- Never log file contents, secrets, search queries or URL query strings.
- Logs go to stderr. stdout is command output only.

Format and exit codes: `docs/telemetry.md`.

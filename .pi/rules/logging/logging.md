---
target: context
paths: ["internal/**/*.go", "main.go"]
---
# Logging

- Use `log/slog` for new structured logs. Keep messages fixed and put relevant, safe facts in named attributes.
- Return errors with context. Log each unrecovered failure once, at the boundary that handles it. Do not log it and return it for another caller to log.
- Include the source file, line, and a stable `error_code` in structured error logs. Use snake_case codes with a category prefix. Do not rename or reuse a code.
- Use `Debug` for detailed diagnostics, `Info` for normal events, `Warn` for degraded operation, and `Error` for failures.
- Never put telemetry values, file contents, secrets, search queries, or URL query strings in logs or error messages.
- Send logs and CLI diagnostics to stderr. Keep stdout for command output.

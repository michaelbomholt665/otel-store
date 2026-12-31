---
target: context
paths: ["**/*.go"]
---
# Basic coding rules

## Code comments

- Add a header with the repository-relative path and a one-line description to each non-generated, non-test file.
- Leave a blank line after the file header. In `doc.go`, put the package comment after that blank line.
- Use this package documentation layout only in `doc.go`. Place the package comment immediately before the `package` declaration.
- List at most five package-specific constraints. If there are none, write `none`.
- Put `Key files` last, with one line per file. Update it with `python3 scripts/doc_key_files.py`, not by hand.
- Until the script supports Go `doc.go` files, leave existing `Key files` entries unchanged.

```go
// internal/<package>/doc.go
// Documents the <package> package.

// Package <name> <describes what the package does in one to three lines>.
//
// # Constraints
//
//   - <package-specific constraint or "none">
//
// # Key files
//
//   - <file>: <one-line description>
package <name>
```

## Code style

- Limit files to 400 lines, functions to 50 lines, nesting to 2 levels, and functions to 5 parameters. Exclude tests from the line limits.
- Keep cyclomatic and cognitive complexity below 15.
- Limit each package folder to 10 Go files, excluding `doc.go`.
- Keep one main concern and at most one related concern per file. Put unrelated concerns in separate folders.
- Add an interface or factory only when two places need it now. Add a parameter or option only when a caller uses it in the same change.
- Check required values at the boundary that sets or accepts them. Avoid repeated guards for the same value.
- Handle errors. Return them, wrap them with `fmt.Errorf("read settings: %w", err)`, or log them where handled. Use `errors.Is` and `errors.As` to inspect wrapped errors.
- Return an error instead of using `panic` for normal failure paths.
- Keep SQL in `internal/database/queries/`. Load it with `go:embed`. Keep static JSON fixtures in `testdata/` and use `encoding/json` for runtime data.
- Keep file writes in functions that own persistence. Keep them out of read-only paths.
- Keep application logic under `internal/`. Define Cobra commands in `internal/cli/`.
- Write CLI output through its configured writers. Let `main.go` set the process exit code.
- Keep tests under `internal/tests/`, not next to production files. Follow the naming rules in `AGENTS.md`.

## Types and state

- Use concrete types in public signatures. Use a small interface or a generic only when a concrete type does not fit.
- Convert untyped third-party data at the boundary. Do not use `any` or `map[string]any` when a concrete type fits.
- Do not read configuration or open connections in package initialization. Pass runtime dependencies explicitly instead of storing them in mutable package state.

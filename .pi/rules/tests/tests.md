---
target: context
paths: ["internal/tests/**"]
---
# Tests

- Use the standard `testing` package. Do not add an assertion or mock library.
- Use a real DuckDB file under `t.TempDir()` for database tests. Never use the user's configuration or data directories.
- Check setup errors with `t.Fatal` or `t.Fatalf`. Register resource cleanup with `t.Cleanup`.

## Where a test goes

- Mirror production packages under `internal/tests/`. Put tests for `internal/database/` in `internal/tests/database/*_test.go`.
- For a bug that reached `main`, keep one regression test in the affected package's test folder. Name the wrong behavior and explain the bug in a comment.
- Keep temporary smoke tests out of commits. They do not prove a requirement. Replace useful smoke tests with permanent tests.
- Keep tests in the mirrored folder. Classify them by the first matching type:
  1. End-to-end: enters through a CLI command or HTTP route.
  2. Integration: uses a real database, subprocess, or network. A temporary file alone does not count.
  3. Property: checks an invariant across generated inputs. Use Go fuzz tests where appropriate.
  4. Snapshot: compares output with fixtures in `testdata/`.
  5. Unit: checks behavior without those dependencies.

## How to write a test

- Write the test first. Check that it fails for the expected reason before writing the fix.
- Test rejected inputs and failure paths, not only valid cases.
- Test through the public interface. Do not export a name only for a test.
- Check observable results: output, error code, exit code, or stored state. Do not check internal calls.
- Use test doubles only for dependencies outside the code's control, such as a clock or remote service.
- Keep assertions unchanged during a refactor. If one fails, fix the code or report the behavior change.

## Unit tests

- Keep tests that drove the change. Add a test only for an uncovered branch, error path, or boundary.
- If two tests fail for the same bug for the same reason, keep the one that best shows the cause.
- Group inputs that exercise the same rule in a table-driven test. Name each case with `t.Run`.

## Running tests

- Run one test with `go test -v -run '^TestName$' ./internal/tests/<package>`. Check for its `=== RUN` and `--- PASS` lines.
- Run the full suite with `task test`. A focused `go test` exit code of 0 does not prove a test matched.

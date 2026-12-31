---
trigger: glob
globs:
  - "internal/tests/**"
description: Testing rules
---
# Tests
- SQLite in tests is a real database in a `tempfile::TempDir`. Never use the user's own configuration or data directories.
- Use the standard `assert!`, `assert_eq!` and `assert_ne!`. Do not add another assertion or mock library.
- A test that uses `?` returns `Result`. `unwrap` and `expect` are allowed in tests.

## Where a test goes
- `tests/` mirrors `src/`: tests of `src/store/` go in `tests/store/`, with `tests/store/main.rs` declaring the modules. Never place a test next to production code.
- A bug that reached `main` gets one test in `tests/regression/<area>_<bug>.rs`, declared in `tests/regression/main.rs`, whatever type it is. Name the wrong behavior, describe the bug in a `//!` comment, and do not repeat the test in the area folder.
- A smoke test is temporary: a quick check while you work. Put it in `tests/smoke/main.rs`, never commit it, and delete the folder before the task is done. It never counts as proof that a requirement works. If it is worth keeping, rewrite it as one of the types below.
- Every other test goes in the mirrored folder. Pick the first type that matches:
  1. `e2e/`: enters through a CLI command or HTTP route, even if it compares output with `testdata/`.
  2. `integration/`: uses a real database, subprocess or network. A temporary file alone does not count.
  3. `property/`: uses `proptest` (add it to `[dev-dependencies]` with the first such test).
  4. `snapshot/`: compares output with a file in `testdata/`.
  5. No subfolder: unit test, none of the above.

## How to write a test
- Write the test first and see it fail because the behavior is missing. Then write the code.
- Test what must be rejected or fail, not only the valid case.
- Test through the public interface of the library crate. Never make an item `pub` only so that a test can reach it.
- Assert output, error code, exit code or stored state, never which internal function was called.
- Mock only what we do not control: the clock, the network, desktop notifications.
- A refactor does not change assertions. If one fails, fix the code or tell the user which behavior changed.

## Unit tests
- The TDD tests stay as permanent tests when the task is done. Unit tests supplement them and never repeat them.
- Before you add one, name the branch, error path or boundary that no existing test covers. If you cannot, do not add it.
- Two tests overlap when the same bug would make both fail for the same reason. Keep the one that shows the cause best.
- Put inputs that test the same rule in one table-driven test: a loop over an array of cases, with the case in the assert message.

## Running tests
- Run one test with `task test -- <filter>`. It prints nothing and exits `0` when the matched tests pass, and fails when no test matches.
- Do not use `cargo test <filter>` as proof: it exits `0` when no test matches.

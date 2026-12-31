---
trigger: glob
globs:
  - "**/*.go"
description: Basic coding rules
---
# Basic coding rules

## Code comments

- Every module folder in `src/` has its documentation as `//!` comments at the top of its `mod.rs`. `src/lib.rs` documents the crate.
- Only `mod.rs`, `lib.rs` and `main.rs` have the module documentation layout below.
- `# Key files` is always last. `task quick` does not generate it yet, so leave existing entries as they are.

```rust
// src/<module>/mod.rs

//! <what the module does, 1-3 lines depending on size>.
//!
//! # Constraints
//!
//! - <only what is specific to this folder, at most 5, or "none">
//!
//! # Key files
//!
//! - <one line per file>
```

# Codestyle

*Code quality*:
- Two valid designs trade latency against memory beyond sensible local defaults.
- File LOC: 400 - Function LOC: 50 - Nesting level: 2
- Cyclomatic/Cognitive Complexity: 15 - params: 5
- `mod.rs` and `lib.rs` hold only documentation, `mod` and `use` lines.
- File limit: 10 per folder. (`mod.rs` excluded)
- No tests next to production code. All tests go in `tests/`, which mirrors `src/`.
- Add a trait or factory only when two places use it today.
- Add a parameter or option only when something in the same change uses it.
- Max 2 concerns per file: 1 main concern + 1 related to it. Unrelated concerns placed in different folders.
- Never drop an error: no `let _ =` or `.ok()` that discards a `Result`, no match arm that ignores the error. Return, wrap or log it.
- Log an error only where it is not returned. The log has at least file, line, `error_code` and message.
- At most 4 guards such as `let Some(db) = self.db else { return };` for the same value in a file. Check it once where it is set.
- No SQL or JSON in Rust strings. Put it in a `.sql` or `.json` file and load it with `include_str!`.
- No `unwrap`, `expect`, `panic!`, `todo!` or `unimplemented!` in production code. Return an error.
- Calls that change files (`fs::write`, `fs::remove_file`, `File::create`, `OpenOptions` and similar) only in files named `*_write.rs`, for example `config_write.rs`. Read with `File::open` or `fs::read_to_string`.
- `print!` and `println!` only in `src/main.rs`.
- `main` returns the exit code as `std::process::ExitCode`.
- Define all `clap` commands, including the root command, in `src/main.rs`.
- Keep application logic in the library modules under `src/`.
- Library errors use `thiserror`. `anyhow` adds context: `.context("read config")?`.
- Function names follow `## Naming` in `AGENTS.md`.

*Types and state*:
- No `dyn Any`, and no `serde_json::Value` where a concrete type fits. Use a concrete type, a generic or a small trait. Wrap untyped third-party data where it is read.
- Public signatures use specific types.
- No global I/O: no config read or connection in a `static` or `LazyLock`.
- No `static mut` or global mutable state. Pass everything in as arguments.

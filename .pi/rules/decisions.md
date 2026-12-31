---
target: context
---
# Configuration decisions

This rule covers configuration values such as limits, timeouts, sizes, paths, retention, and switches.
It does not authorize changes to rules, checks, linters, skills, or `AGENTS.md`.

- If a configuration value needs a decision, make it configurable instead of asking the user during planning or implementation.
- Set a sensible default in `internal/config/`. Use snake_case JSON keys and allow overrides in `ots.json`.
- Add fields to `config.Settings` without separate approval. Validate overrides when loading settings.
- Use the safest default for bind addresses, authentication, and permissions. Examples: `127.0.0.1`, `0700` for directories, and `0600` for files.
- Follow `AGENTS.md` for project conventions. Read project-local configuration only with explicit opt-in.
- List new keys and their defaults in the plan or at the end of the turn.

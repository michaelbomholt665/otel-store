---
trigger: always_on
description: Configuration decisions without asking
---
# Configuration decisions

This rule is only about configuration values: limits, timeouts, sizes, paths, retention, on/off switches and similar. It gives no permission to change rules, checks, linters, skills or `AGENTS.md`.

- Do not ask the user about a configuration value, in planning or in implementation. If you feel the need to ask, the answer is already yes: make it configurable.
- Set a sensible default in `src/config/`. Use `snake_case` keys and allow overrides in the appropriate configuration file. Follow `ROADMAP.md` for the YAML layout.
- Adding a field to the config struct in `src/config/` needs no approval.
- A bind address, authentication or file permission gets the safest default, such as `127.0.0.1`, `0700` for directories and `0600` for files.
- Follow `AGENTS.md` for project conventions. Read project-local configuration only with explicit opt-in.
- List new keys and their defaults in the plan or at the end of the turn, not as questions.

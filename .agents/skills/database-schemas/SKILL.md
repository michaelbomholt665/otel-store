---
name: database-schemas
description: Write SQL and Cypher migrations, queries, and concern-separated full schemas from feature designs.
---

# Database Schemas

Start when the user explicitly invokes this skill for a bounded schema, migration, or query assignment. Resume within that agreed scope.

Translate feature design requirements into safe, efficient database structures and queries from the first implementation. Optimize for the stated workload and engine, with enforceable integrity and measured access paths.

## 1. Establish the database contract

For a design-stage or standalone assignment, read the supplied feature designs or equivalent behavior contract and relevant dependencies. For a component-plan assignment, read the [plan-consumption guide](../../references/plan-consumption.md) and selected shared/task contexts and task responsibilities; use upstream design links as provenance and return missing decisions to the caller. Read applicable project rules and existing database files in either branch. Read [query files and language tooling](references/QUERY_FILES_AND_TOOLING.md) for the locked SQL library choices, undecided TypeScript stack, external SQL/Cypher source ownership, and language-specific packaging. Identify:

- The engine, exact version, driver, migration runner, query tooling, and file/loading conventions.
- Requested deliverables: migrations, queries, full schemas, or a combination.
- Entities, relationships, invariants, tenant boundaries, retention/deletion rules, and public identifiers.
- Reads and writes, expected volumes, concurrency, ordering/pagination, and deployment/backfill constraints.

Resolve choices from repository evidence. Ask a focused question when a missing requirement changes identity, integrity, engine compatibility, or migration safety. Continue independent work while that decision is pending. Keep source designs unchanged unless updating them is part of the request.

Complete this step when every affected concern has a requirements source, known database baseline, and explicit acceptance conditions; identify any blocked concerns separately.

## 2. Apply the matching decision workflow

- **SQL:** Read [references/sql.md](references/sql.md) for the field manual's expanded golden rules, type ownership, and SQL checks. Follow its engine-guide and conditional-supplement loading rules before deciding affected DDL or queries.
- **Cypher:** Read [references/cypher.md](references/cypher.md) for the nine-step graph flow, graph quality gates, and Cypher checks. Follow its guide-loading conditions.
- **Both:** Run each workflow for its own store. Document cross-store identity and consistency responsibilities; a constraint in one store does not enforce the other store's data.

Finish the selected workflow before writing affected DDL. For query-only work, evaluate the existing model against the relevant decisions and report schema gaps outside the requested change.

## 3. Write the requested artifacts

Keep migrations ordered by dependency and split by feature design and concern. Preserve applied migration history; evolve it through new migrations. Include required data transformations, validation, transaction boundaries, and a truthful rollback or forward-recovery strategy. Record irreversible data loss explicitly. Authoring migrations does not authorize running them against a shared or production database.

Keep full schemas split by concern too: project creation belongs in a project schema file, while project tasks belong in a task schema file. Keep each concern's constraints and indexes with that concern unless dependency ordering requires a separate phase. Shared types have the SQL ownership rules in the SQL reference.

Derive full schemas from the final state of ordered migrations using the repository's replay/introspection or generation tooling. The result describes the current schema, not a concatenation of historical `ALTER` statements. Record a deterministic load order for all files, including shared prerequisites and cross-concern dependencies. Preserve this split even when the database dump tool emits one file. Query files follow the same concerns and the selected driver's parameter conventions.

Complete this step when every requested artifact maps to its requirements and dependencies, and both migration replay and fresh-schema creation have defined execution paths.

## 4. Verify and report

Use disposable databases of the target engine/version. Run the selected reference's checks and repository-required validation. For schema changes, compare the relevant catalog objects produced by migration replay with a separate database built from the full schema files. Include types, defaults, constraints, indexes, and other changed database objects; normalize only irrelevant dump formatting or environment metadata. Test upgrades from the supported prior state as well as clean creation.

Finish when every changed invariant and query contract has evidence, the two schema paths agree, and the concern split and load order are verified. If a runtime, fixture, or tool is unavailable, report the exact unverified checks and distinguish written artifacts from verified behavior. Return changed paths, requirement coverage, validation results, and any remaining decisions or migration risks. For plan-backed work, include qualified task links and affected consumers for the caller to reconcile responsibilities, the complete create/edit file list, prompt handovers, and session evidence. Include SQL/Cypher artifacts and their tests, maps, or fixtures in file-list routing.

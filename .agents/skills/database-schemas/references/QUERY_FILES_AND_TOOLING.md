# Query files and language tooling

Read before selecting SQL migration/query tools or authoring, loading, generating, or packaging SQL/Cypher files. This document records the user's library choices and the external-query-file contract. Engine schema decisions remain in [SQL](sql.md) and [Cypher](cypher.md).

## Source ownership

Author SQL in external `.sql` files and Cypher in external `.cypher` files. Keep executable query and migration text out of handwritten application source. Application code owns parameter binding, result mapping, transactions, and file/resource loading. Documentation snippets illustrate statements to place in those files.

Generated source may contain query strings derived from the external files; it is a build artifact, not a second editable query source. Regenerate it after changes. Compile-time embedding and assembly/package resources also preserve the external source contract: a deployed application need not ship loose query files when the build embeds their contents.

Keep migrations, current schemas, and application queries distinct. Historical migrations own immutable copies of their SQL/Cypher assets. Current schema files describe the replayed final state; current query files serve the application. Historical migrations must not load mutable current schemas or queries.

## SQL language matrix

The Rust, Go, Python, and C# rows are locked to the listed library choices. A slash denotes permitted alternatives, not a requirement to combine runners. Use the repository's established alternative; when starting a project, record which listed alternative owns its migration history. TypeScript's entire tooling row remains undecided. External `.sql` files are required in every row, including TypeScript.

| Language | Migration tool | Query tooling | Query source | Decision status |
| --- | --- | --- | --- | --- |
| Rust | `sqlx migrate` | `sqlx`, using `sqlx::query_file!` | External `.sql` files | Locked |
| Go | `goose` / `golang-migrate` | `sqlc` | External `.sql` files | Locked choices |
| Python | Alembic | `sqlc` with `sqlc-gen-python` | External `.sql` files | Locked |
| TypeScript | `goose` / `dbmate` / Prisma Migrate | `sqlc` with `sqlc-gen-typescript` | External `.sql` files | Candidates; not decided |
| C# | DbUp / FluentMigrator | Dapper + Embedded Resources / `sqlc` | External `.sql` files | Locked choices |

`sqlc` generates bindings; a generated binding's database client executes queries. Record the selected database driver, generator/plugin version, supported dialect, and sync/async mode separately. Do not interpret the matrix as a claim that every language/plugin supports every engine. The [sqlc support matrix](https://docs.sqlc.dev/en/latest/reference/language-support.html), checked 2026-10-04, lists SQLite as not implemented for `sqlc-gen-python` and `sqlc-gen-typescript`, and lists C# under community plugins. Verify the pinned versions for the target project. If a locked combination is unsupported, report the exact mismatch and seek a scoped user decision; do not substitute another library silently.

### Language-specific integration

- **Rust:** `sqlx::query_file!` reads a path relative to the Cargo project root, unlike `include_str!`, whose path is relative to the invoking source file. Preserve SQLx compile-time checking through the project's database/offline metadata workflow. Use SQLx's migration naming and packaging conventions. [SQLx query-file reference](https://docs.rs/sqlx/latest/sqlx/macro.query_file.html)
- **Go:** Let the selected runner own versioning and up/down annotations or files. Configure sqlc to read the actual schema input and named query files; verify that its parser understands the chosen migration format or provide the generated current schema. Generated bindings retain the project's selected driver.
- **Python:** Alembic revisions remain Python orchestration files with revision metadata and `upgrade`/`downgrade` functions. Put handwritten SQL bodies in revision-owned, packaged `.sql` assets and execute them through a tested helper on Alembic's migration connection. Keep the SQL immutable with its revision. Validate statement batching, transaction behavior, and online/offline modes when used; a raw multi-statement file is not universally accepted by drivers. Configure sqlc from SQL schema/query files, not Python revision code. [Alembic operations](https://alembic.sqlalchemy.org/en/latest/ops.html#alembic.operations.Operations.execute), [Python generator](https://github.com/sqlc-dev/sqlc-gen-python)
- **TypeScript:** Resolve the runner and query stack before producing stack-specific executable integration. The candidates do not imply Prisma Client adoption. If Prisma Migrate is selected, reconcile its schema/migration workflow with the skill's concern-separated SQL snapshot contract. Package external query assets or use the selected generator's output. [TypeScript generator](https://github.com/sqlc-dev/sqlc-gen-typescript)
- **C#:** DbUp can run embedded SQL scripts; FluentMigrator can execute scripts/resources from migration classes. With Dapper, load SQL from named embedded resources and bind values through the selected provider. If choosing sqlc, identify and pin the C# plugin and its runtime dependencies; C# generation is not built into sqlc. [DbUp usage](https://dbup.readthedocs.io/en/latest/usage/), [FluentMigrator scripts](https://fluentmigrator.github.io/operations/execute-sql.html)

## Cypher files and execution

Use engine-supported client APIs to execute loaded Cypher with bound parameters. File organization does not establish wire-protocol compatibility, and openCypher does not imply either the presence or absence of a driver. SQLx/sqlc SQL checks do not validate Cypher. Verify the selected Ladybug binding and release independently; other engines require their own driver and dialect checks.

Prefer feature/concern folders, with node and relationship operations together when they belong to the same feature. Adapt this illustrative layout to package embedding constraints:

```text
cypher/
  migrations/                 # ordered, immutable, runner-owned assets
  schema/
    users.cypher
    friendships.cypher
  queries/
    users/
      create_user.cypher
      get_user_graph.cypher
    friendships/
      connect_users.cypher
```

Use a small query catalog with fixed identifiers mapped to packaged paths/resources. Load and cache query text at initialization, or embed it at build time. Fail initialization when required runtime assets are absent or unreadable. Resolve files relative to the installed package/module or configured asset root, independently of the process working directory. Request input selects permitted query operations, never arbitrary filesystem paths.

| Language | Cypher asset loading | Packaging requirement |
| --- | --- | --- |
| Rust | `include_str!` for static assets | File path is relative to the source file; ensure assets enter crate/build inputs. Embedding checks file availability, not Cypher syntax. |
| Go | `//go:embed` with `string` or `embed.FS` | Keep assets in the embedding package or its descendants. Patterns cannot reach parents with `..`; put a small catalog package beside the asset tree. |
| Python | `importlib.resources.files(package).joinpath(...).read_text(encoding="utf-8")` | Include `.cypher` files as package data in built distributions. Resource APIs also work when resources are not ordinary loose files. |
| TypeScript | For Node.js ESM, read packaged assets using a module-relative URL and `node:fs`; a configured bundler may import raw text | Copy assets into the deployed layout. `import query from './query.cypher'` requires runtime/bundler support; a TypeScript declaration alone does not implement loading. Keep database execution on the server. |
| C# | `EmbeddedResource` and `Assembly.GetManifestResourceStream` through a helper | Use stable resource names, decode UTF-8, dispose streams, and fail on a missing resource. |

Loading references: [Rust](https://doc.rust-lang.org/std/macro.include_str.html), [Go](https://pkg.go.dev/embed), [Python](https://docs.python.org/3/library/importlib.resources.html), [Node.js](https://nodejs.org/api/fs.html), [.NET](https://learn.microsoft.com/en-us/dotnet/api/system.reflection.assembly.getmanifestresourcestream).

### Query and migration execution contracts

For each query, record its parameter names/types/nullability, result columns/types/cardinality, not-found behavior, tenant scope, and transaction/retry owner in its wrapper or existing query metadata. Pass values through the driver's parameter API. Select structural variants from reviewed files or allowlisted identifiers; string interpolation is not parameter binding. Return typed application results where practical, with runtime conversion checks for values such as 64-bit integers.

Prefer one executable query statement per application query file. Multi-step operations use ordered files on the same transaction/connection as required. Migration files can contain multiple statements only through a runner or parser verified for that engine. Splitting on semicolons is not a parser: literals and comments may contain them.

For Cypher migrations, first reuse a compatible existing runner. Where none exists, the adapter must record ordered versions/checksums, serialize migration execution, track successful application, and define recovery from partial DDL. Verify transactional DDL before promising atomicity. SQL migration tools in the matrix are not automatically Cypher migration runners. File loading alone does not supply migration safety.

## Completion checks

- The language's locked choices or TypeScript's unresolved decision are preserved; the exact engine/plugin/driver combination is supported or explicitly blocked.
- Handwritten executable SQL/Cypher lives in external files. Generated output is reproducible and is not hand-edited.
- The built artifact can locate its required resources when launched outside the repository; missing assets fail predictably. Test installed wheels, published assemblies, binaries, or deployed bundles as applicable.
- Queries execute against a disposable target engine with bound parameters, expected result shapes, and transaction behavior. Code generation/embedding alone does not prove runtime correctness.
- Migration replay uses its own immutable assets and has verified ordering, batching, failure recovery, and schema equivalence under the main skill's checks.

This reference records conventions and documentation checks. It does not claim that integrations for all five languages have been implemented or runtime-tested.

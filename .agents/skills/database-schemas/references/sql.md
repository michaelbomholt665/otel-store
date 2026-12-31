# SQL schema workflow

This is the SQL workflow authority for this skill. It expands the ten golden rules using `database/sql/THE_FIELD_MANUAL.md`, retaining its Step 0–10 decision sequence. The numbered steps implement the rules; they are not an additional set of eleven golden rules.

## Load the SQL references

For migration/query tooling and external `.sql` ownership, apply [query files and language tooling](QUERY_FILES_AND_TOOLING.md). Preserve its locked language choices and TypeScript decision status.

Use SQLFluff to format SQL migrations, queries, and full schemas with the project's configuration.

Read the [universal guide](sql/00_UNIVERSAL_GUIDE.md) and [exceptions and security guide](sql/04_EXCEPTIONS_AND_SECURITY.md). For PostgreSQL, also read the [PostgreSQL guide](sql/01_POSTGRESQL_GUIDE.md); for SQLite, read the [SQLite guide](sql/02_SQLITE_GUIDE.md).

Before deciding affected DDL or queries, load each supplement whose condition matches the task. These supplements target PostgreSQL 18 and SQLite; they extend the numbered workflow rather than adding another decision sequence.

| Task condition | Required supplement |
| --- | --- |
| Import explicit IDs, change generators, define business numbering, or persist SQLite rowids | [Identity lifecycle](sql/05_IDENTITY_LIFECYCLE.md) |
| Select FK actions, use nullable composite references/deferral, or design large cascades | [Referential action details](sql/06_REFERENTIAL_ACTION_DETAILS.md) |
| Define/query a partial index or reference conditionally unique values | [Partial index limits](sql/07_PARTIAL_INDEX_LIMITS.md) |
| Preserve external/legacy identifiers or allocate persistent scoped numbers | [External identifiers and codes](sql/08_EXTERNAL_IDENTIFIERS_AND_CODES.md) |
| Model trees, ASTs, subtree moves, or inherited permissions | [Hierarchy modeling](sql/09_HIERARCHY_MODELING.md) |
| Change keys on published PostgreSQL tables or design logical replication/CDC | [PostgreSQL replica identity](sql/10_POSTGRESQL_REPLICA_IDENTITY.md) |

The bundled universal guide omits its shorter golden flow so this document owns the sequence. The guides and supplements adapt the supplied research with engine-specific qualifications. Historical research links and unbundled dialect links inside the original guides are optional provenance, not required skill dependencies. Use the working links above to reach bundled guides. Source filenames in supplement extraction notes identify provenance only; the supplements are self-contained.

Confirm executable syntax and available capabilities against the target version's engine documentation and local tooling. Engine-specific rules and documented exceptions qualify the field manual's general recommendations. For another SQL engine, obtain its official documentation before authoring dialect-specific DDL; the bundle contains dedicated playbooks only for PostgreSQL and SQLite.

## Apply the golden rules in order

For each affected table, record the decisions beside its design notes or in the existing implementation handoff. Mark a conditional step inapplicable with a reason. For existing tables, distinguish established choices from changes justified by the feature design.

### Step 0 — Enumerate before declaring (rule 1)

List every minimal attribute set that uniquely identifies a row. Separate candidate keys from non-minimal super keys. Verify required non-nullability and record scope, normalization/collation, issuing authority, mutation/reissue policy, and byte width. Mutability affects primary-key suitability; it does not by itself disqualify a candidate key.

Complete when all candidate keys and conditional uniqueness rules are accounted for.

### Step 1 — Choose the primary key (rules 2, 3, and 5)

Give every table a primary key. Use a narrow natural key only when its governing standard and retirement/reissue policy make it stable for the required history. Otherwise use a narrow, immutable, meaningless surrogate. Declare every other candidate key as `UNIQUE NOT NULL`; represent subset-only uniqueness in Step 6.

Complete when the primary key and all alternate keys have explicit enforcement.

### Step 2 — Choose the surrogate generator (rule 4)

For database-local allocation, use the dialect's 64-bit identity mechanism; in SQLite use `INTEGER PRIMARY KEY`. For client-side, offline, or distributed allocation, prefer time-ordered UUIDv7 or ULID. Choose Snowflake only when coordinated worker IDs, clock rollback, restart, and counter overflow are addressed. Separate URL/display encoding from storage representation.

Assess public-ID enumeration and timestamp disclosure. A random public identifier can coexist with a locality-friendly internal key. Use UUIDv4 when its random, timestamp-free representation meets a real requirement; identifiers still require object authorization and are not secret tokens by default.

Complete when allocation ownership, collision handling, capacity, and public-ID requirements are settled.

### Step 3 — Store it correctly

Store UUIDs in the engine's native UUID or 16-byte binary representation. For SQLite, enforce BLOB storage class and length where that representation is chosen. Spell an integer rowid alias exactly `INTEGER PRIMARY KEY`. Consider `WITHOUT ROWID` for narrow tables with short text or composite keys; assess its limitations for wide rows and rowid-dependent APIs.

Complete when each key has an engine-supported representation and matching client binding.

### Step 4 — Add the partition or distribution dimension (rule 10)

Evaluate partitioning/sharding from the feature's scale and deployment requirements before fixing keys. When plausible under those requirements, lead distribution-scoped keys with the distribution column and align tenant-local unique keys, FKs, and joins. Preserve deliberately global identities separately. PostgreSQL partitioned primary/unique keys must include partition columns; column order remains an access-pattern decision. Specify shard co-location or the integrity mechanism for cross-shard references.

Complete when routing, uniqueness scope, and cross-tenant relationship prevention agree.

### Step 5 — Wire the referential fabric (rule 6)

Declare each supported FK with compatible referenced types/collations. Ensure an index has the referencing columns as a usable leading prefix; reuse existing coverage. PostgreSQL and SQLite need explicit coverage when none exists.

Choose delete/update actions by lifecycle: cascade genuinely owned children, restrict shared catalogs and independent history, and use `SET NULL` only for optional references whose columns permit it. Use supported deferral for cycles or swaps, distinguishing FK deferral from uniqueness deferral. For large live PostgreSQL tables, separate `NOT VALID` addition from validation, accounting for locks and transaction boundaries. Record any integrity responsibility the engine cannot enforce.

Complete when every relationship has enforcement, index coverage, lifecycle behavior, and a safe migration path.

### Step 6 — Apply conditional uniqueness (rule 7)

Use a unique constraint for an all-row invariant and a partial unique index for a subset in PostgreSQL/SQLite. Match upsert conflict targets to the index predicate. For overlap rules, use supported range/exclusion constraints. Other engines require verified dialect alternatives. Distinguish at-most-one from exactly-one: a unique index alone permits zero qualifying rows.

Complete when null, soft-deleted, restored, and concurrent conflicting rows have defined outcomes.

### Step 7 — Order composite keys by access pattern (rule 8)

Start with distribution columns, then equality predicates, the range predicate, and sort columns in the requested order. Use selectivity only as a tiebreaker. Check actual plans because ranges, sort direction, and non-leading predicates can change index usefulness. Skip scan is a possible engine optimization, not a replacement for a suitable access path.

Complete when each index supports a named query or integrity check without redundant coverage.

### Step 8 — Model junction tables

For a pure link, use a composite PK over endpoint keys and a reverse-direction index. When the link has attributes, independent lifecycle, or references from other tables, evaluate a surrogate PK plus the domain's unique endpoint combination. Include tenant dimensions and historical/active predicates where required by the design.

Complete when link identity, duplicate prevention, and both traversal directions are covered.

### Step 9 — Decompose smart keys (rule 9)

For internally assembled codes, store business-key components as atomic columns with their own constraints and FKs. Produce the human-readable code through a supported generated expression or presentation layer; index it when lookup requires it. Preserve externally authoritative and legacy identifiers in their original representation, with issuing scope, alongside parsed/normalized fields. Keep relationship identity on stable keys. Allocate permanent scoped numbers using the external-identifiers supplement's transaction contract.

Complete when a display-format change cannot invalidate persistent relationships.

### Step 10 — Tune the physical layer

Evaluate key/index width, write amplification, update churn, expected cardinalities, and representative query plans. For PostgreSQL, consider HOT eligibility and distinguish table fillfactor from index fillfactor. Benchmark changes to defaults; the field manual's SQL Server fillfactor recipes are not portable PostgreSQL settings. For SQLite, evaluate rowid layout and secondary-index cost. Treat published leaf-fill and throughput numbers as workload-specific evidence, not acceptance thresholds.

Complete when each physical optimization has a workload-based rationale and a verification method. Record measurements separately from hypotheses.

## Own shared types in `types.sql`

Centralize reusable user-defined database types in `types.sql` to limit scattered type declarations and maintenance complexity. Keep ordinary column types in their column definitions. Introduce a domain, enum, or composite type only when its semantics justify reuse; a lint finding alone does not justify a new abstraction.

- **Full schema:** `types.sql` owns current reusable type declarations and loads before dependent concerns. Record extension/schema prerequisites and any later dependency phases. Concern files reference those types rather than declaring them again.
- **Migrations:** Keep type creation/evolution in dedicated, ordered type migrations, separated from project/task table changes. When the runner supports migration directories, a versioned directory can contain `types.sql`; otherwise use its required versioned filename for the type migration. Each historical migration owns its immutable version of the required DDL. Never source a mutable current `types.sql` from an old migration. Generate the current type snapshot from replay, accepting necessary history/snapshot duplication.
- **Engine limits:** Verify that the target supports the intended reusable types. SQLite's [SQL syntax](https://www.sqlite.org/lang.html) and [type system](https://www.sqlite.org/datatype3.html) provide no PostgreSQL-style `CREATE TYPE`/domain facility: keep a `types.sql` file documenting that limitation with SQL comments, and enforce domains through supported column constraints or justified lookup tables. Use existing generation tooling to share definitions when available; do not invent executable type aliases or add a new generator solely to remove repetition.

Complete when each reusable type has one current-schema owner, reproducible migration history, and an executable dependency order. Address an available SonarQube finding according to its actual rule and location; do not claim that file separation alone clears it.

## Write and verify queries

Use the repository's query naming and parameter syntax. Bind values, allowlist dynamic identifiers, scope reads and writes to the required tenant/authorization boundary, and specify result columns, ordering, pagination, and not-found behavior. Tie every index to these access patterns or integrity operations. Define transaction and conflict/retry behavior for multi-statement writes and upserts.

In the disposable target databases, verify:

- Clean replay, upgrades with representative existing data, full-schema loading, and catalog equivalence, including types and constraints.
- Rejection of invalid nulls, duplicate identities, forbidden cross-tenant FKs, invalid domain values, and broken lifecycle operations; exercise relevant soft-delete/restore and concurrency cases.
- Query result shape and edge cases, deterministic pagination, and representative `EXPLAIN` plans. Run execution-based plan analysis for writes only against disposable data.
- Engine-specific requirements, including PostgreSQL concurrent-index transaction boundaries and SQLite per-connection FK enforcement, `foreign_key_check`, and integrity checks.
- Every loaded supplement's verification cases, including multi-connection behavior where allocation or topology changes depend on concurrency. For replication changes, distinguish catalog checks from publisher/subscriber or CDC verification.

Use existing checks where they cover these behaviors. Report unavailable runtime or workload evidence explicitly; static DDL review does not prove replay, concurrency safety, or performance.

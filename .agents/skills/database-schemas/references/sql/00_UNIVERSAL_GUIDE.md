# Universal Relational Schema Design Guide

A reference connecting logical relational modeling to physical storage mechanics for PostgreSQL 18, SQLite 3.45+, and MySQL 8.4 InnoDB.

Playbooks: [PostgreSQL](01_POSTGRESQL_GUIDE.md), [SQLite](02_SQLITE_GUIDE.md), [MySQL/InnoDB](03_MYSQL_INNODB_GUIDE.md), and [exceptions/security](04_EXCEPTIONS_AND_SECURITY.md). Research: [framework](../01_ARCHITECTURE_FRAMEWORK.md), [logical identity](../02_LOGICAL_IDENTITY.md), [domain semantics](../06_DOMAIN_SEMANTICS.md), and [physical substrate](../08_PHYSICAL_SUBSTRATE.md).

Engine documentation takes precedence where the research generalizes a dialect-specific rule. SQL fragments below describe patterns; use the dialect playbook for executable syntax.

---

## 1. The 7-Family Architecture Framework

Keys are often taught as a flat taxonomy of terms, obscuring the fact that a "primary key" decision stacks four independent decisions: logical, declarative, generational, and physical.

| Family                       | Layer              | Core Question                                                      | Owned Primitives                                            |
| :--------------------------- | :----------------- | :----------------------------------------------------------------- | :---------------------------------------------------------- |
| **F1 — Logical Identity**    | Relational algebra | What sets of attributes functionally determine a tuple?            | Super key, candidate key                                    |
| **F2 — Declared Identity**   | DDL / catalog      | Which candidate is promoted to the canonical row handle?           | Primary key, alternate key / unique constraint              |
| **F3 — Referential Fabric**  | Cross-relation     | How do relations point at each other and what happens on mutation? | Foreign key, referential actions, junction keys             |
| **F4 — Identity Generation** | Value supply       | Where do new key values physically come from, and in what order?   | Sequences/identity, UUIDv4, UUIDv7, ULID, Snowflake         |
| **F5 — Domain Semantics**    | Business meaning   | Does the key carry meaning from the outside world?                 | Natural/business key, smart/intelligent key                 |
| **F6 — Structural Shape**    | Index geometry     | How many columns, in what order, over which subset of rows?        | Composite key, partial/filtered unique key                  |
| **F7 — Physical Substrate**  | Storage engine     | How is the key laid out on engine-specific pages, and what does a write cost? | Clustering, B-tree splits, fill factor, write amplification |

> [!IMPORTANT]
> **The Governing Axiom: F7 taxes every choice made in F1–F6.** A key is not "correct" simply because it satisfies relational normalization; it is only correct when its logical validity survives contact with the physical page allocator and buffer pool.

---

## 2. Comprehensive Key Comparison Matrix

Footprints describe key or index payload as indicated, excluding general row/page overhead. Performance ratings describe common tendencies, not guarantees. PostgreSQL leaf-fill and ingest figures below are workload-specific observations; they are not ULID, SQLite, or InnoDB measurements.

| Primitive / Key Type                                           | Storage Footprint                                 | Read Performance                                              | Write Cost                                             | Fragmentation Risk                 | Refactor Safety                                              |
| :------------------------------------------------------------- | :------------------------------------------------ | :------------------------------------------------------------ | :----------------------------------------------------- | :--------------------------------- | :----------------------------------------------------------- |
| **Candidate Key** (Logical)                                    | 0 index bytes (design artifact until declared)         | N/A                                                           | N/A                                                    | N/A                                | **Highest** (costless before DDL)                            |
| **Primary Key (Clustered)** _(InnoDB, SQLite `WITHOUT ROWID`)_ | Replicated into every secondary index record      | **Excellent** (index points directly to leaf data page)       | Low if monotonic; high if random                       | Low if monotonic; severe if random | **Lowest** (altering rewrites table & all secondary indexes) |
| **Primary Key (Heap)** _(PostgreSQL)_                          | Separate B-tree index (stores 6-byte heap TIDs)   | Good (one index hop to heap tuple)                            | Low                                                    | Moderate                           | Moderate (table rewrite not required)                        |
| **Foreign Key**                                                | Referencing columns + supporting index (required by InnoDB)        | Neutral to positive (enables merge/nested joins)              | **High on parent mutation** (scans child if unindexed) | Low directly                       | Moderate (cascades couple table lifecycles)                  |
| **Surrogate: 8-byte Sequence**                                 | 8 bytes (`bigint`)                                | Very good (narrower than binary UUIDs)                | Very low (append-mostly right-edge inserts)                 | **Minimal** (~97.6% leaf fill)     | Moderate (leaks counts, collides on merge)                   |
| **Surrogate: UUIDv4**                                          | 16 bytes (122 random bits)                        | Potentially poor locality when working set exceeds cache                 | **Highest** (random inserts force mid-page splits)     | **Severe** (~79.1% leaf fill)      | **Highest** (client-generated, merge-safe, opaque)           |
| **Surrogate: UUIDv7 / ULID**                                   | 16 bytes binary (48-bit timestamp; remaining layout varies)          | Very good (near-sequential temporal locality)                 | Low (v7 benchmark: ~35% shorter insert time than v4)                       | Low (~90.1% leaf fill)             | **Highest** (minus creation time disclosure)                 |
| **Surrogate: Snowflake**                                       | 8 bytes (41-bit ts + 10-bit machine + 12-bit seq) | Excellent (`bigint` density + time ordering)                  | Very low                                               | Minimal                            | High (requires ID coordination infrastructure)               |
| **Natural / Business Key**                                     | Variable / Wide text                              | Good for covered lookups (eliminates join)                    | Moderate to high                                       | Moderate to high (lexical inserts) | **Lowest** (value changes can require child-key updates)     |
| **Composite Key**                                              | Sum of member columns (replicated into child FKs) | Excellent for leading-prefix queries; later columns may use skip scan | Moderate                                               | Governed by leading column         | Low (column order baked into queries)                        |
| **Alternate Key (`UNIQUE`)**                                   | One standalone unique B-tree index                | Positive (provides optimizer access path)                     | Moderate (extra index write; affects PostgreSQL HOT)       | Moderate                           | **High** (drop/add without altering row handle)              |
| **Smart / Encoded Key**                                        | Widest (multi-attribute string)                   | Poor (substring predicates non-sargable)                      | High                                                   | High (prefix hot-spotting)         | **Lowest** (format rule changes invalidate history)          |
| **Partial Unique Key**                                         | Smallest (subset of rows only)                    | Excellent (small, cache-resident)                             | Low (non-matching rows bypass index)                   | Very low                           | High (index-level change)                                    |
| **Junction Key**                                               | Two or more FK columns                            | Excellent in leading direction; needs reverse index           | Moderate                                               | Low                                | Moderate                                                     |

### Benchmark Reality: The Leaf Page Fill Gap

The [generation research](../05_IDENTITY_GENERATION.md) reports these results from a 10M-row PostgreSQL test with 1M updates, summarized by [Atkinson](https://andyatkinson.com/avoid-uuid-version-4-primary-keys):

- **`bigint` sequence**: **97.64%** average leaf page fill
- **UUIDv7**: **90.09%** average leaf page fill
- **UUIDv4**: **79.06%** average leaf page fill

The gap is **18.58 percentage points**. UUIDv7 recovers **11.03 points**, about **59%** of that gap. Free page space can be reused; leaf density does not directly measure disk reads or WAL volume. A separate PostgreSQL 16 test reported about **34.8% shorter insert time** for v7 than v4 ([Sinha](https://dev.to/umangsinha12/postgresql-uuid-performance-benchmarking-random-v4-and-time-based-v7-uuids-n9b)). These figures are illustrative, not universal tuning targets.

---

## 3. Master Decision Matrix: "If This > Not This > But This"

| Context / Need (**If this...**)                | Common Anti-Pattern (**Not this...**)                       | Recommended Pattern (**But this...**)                               | Physical / Engine Rationale                                                                                 |
| :--------------------------------------------- | :---------------------------------------------------------- | :------------------------------------------------------------------ | :---------------------------------------------------------------------------------------------------------- |
| **Internal Database-Only Row Handle**          | `int4` / `SERIAL` (overflow) or random UUIDv4 (page splits) | `bigint` auto-incrementing identity                                 | Narrow keys and append-mostly writes usually improve density; interleaved inserts and updates can still split pages.                       |
| **Client / Distributed / Multi-master ID**     | Random `UUIDv4` (`gen_random_uuid()`)                       | `UUIDv7` (or `ULID` if base32 URL/log safety needed)                | Improves temporal locality; clock skew, concurrency, and random low bits still allow mid-page inserts.                              |
| **Public / Client-Facing Row Handle**          | Exposing sequential `bigint` in APIs/URLs                   | Internal `bigint` PK + separate `public_id` column                  | Reduces guessability while keeping narrow joins. Object-level authorization is still required to prevent IDOR.                    |
| **Governed External Standard (ISO, currency)** | Surrogate `currency_id` requiring joins                     | Natural PK (`char(2)` / `char(3)`)                                  | Avoids joins when only the code is needed. Verify retirement, reissue, and historical-version policy.                                 |
| **Business Identifier (Email, Tax ID, SKU)**   | Mutable string as `PRIMARY KEY`                             | Surrogate PK + `UNIQUE NOT NULL` alternate key                      | PK updates may cascade or be rejected by FKs; stable surrogates isolate mutable business identifiers. |
| **Referencing Child Foreign Key**              | Leaving referencing column unindexed                        | Supporting index with referencing columns as a leading prefix                                | Avoids repeated child scans; reuse an existing suitable index. InnoDB creates one if absent.                                  |
| **Soft Delete with Unique Invariant**          | Global `UNIQUE (email)` (blocks re-registration)            | Partial `UNIQUE INDEX ... WHERE deleted_at IS NULL`                 | Allows historical duplicates; size savings depend on the active fraction. MySQL requires generated-column emulation.                      |
| **Pure Many-to-Many Bridge**                   | Artificial surrogate `id` on junction table                 | Composite `PRIMARY KEY (a_id, b_id)` + reverse index `(b_id, a_id)` | Avoids an extra surrogate index; prevents duplicate links. Clustering applies to InnoDB and SQLite WITHOUT ROWID.      |
| **Composite Key Column Order**                 | Ordering by selectivity or DDL definition                   | Start with `(Distribution, Equality, Range, Sort)`; verify query plans                   | Later columns may still filter or use skip scan. A range before a different sort key may require a sort.                |
| **Internally Assembled Multi-part Codes ("DE-PROD-2026-01")** | Encoded string as mutable relationship identity | Atomic components + supported generated/presentation code | Components support constraints and indexes. Preserve externally issued originals separately; see [external identifiers](08_EXTERNAL_IDENTIFIERS_AND_CODES.md). |
| **Sharded / Multi-Tenant Tables**              | Autonomous single-column surrogate PK                       | Leading tenant/partition key: `PRIMARY KEY (tenant_id, entity_id)`  | PostgreSQL partitioned unique keys include partition columns; shard co-location also requires compatible routing.                      |
| **Single Active / Default Flag**               | Unconstrained boolean column                                | Partial `UNIQUE INDEX ON tbl (parent_id) WHERE is_default`          | Enforces **at most one** default; existence needs a separate rule. MySQL uses generated-column emulation.                       |
| **Polymorphic Parent References**              | `target_type` + `target_id` (no FK possible)                | Exclusive Arc (nullable FKs + `CHECK`) or Junction                  | Preserves referential integrity; permitted delete actions differ by engine (see MySQL CHECK restrictions).                         |
| **Hierarchical Trees / ASTs**                  | Materialized path string as PK (`1.4.2.7`)                  | Surrogate PK + `parent_id` FK + non-key path                        | Moving subtrees rewrites keys and cascades if path is PK; non-key path isolates updates.                    |

---

## 5. The Physical Write Amplification Chain

These are categories of insert cost, not a fixed execution order. Clustered-table writes already maintain the PK tree; uniqueness checks occur during index insertion, and logging is interleaved.

```
[1. Heap / Clustered Write]
          ↓
[2. PK Index Maintenance]  ── (Separate from heap writes; part of clustered writes)
          ↓
[3. Secondary Index Updates] ── (Replicates PK bytes in InnoDB)
          ↓
[4. Uniqueness Probes]       ── (Descends index AM for every UNIQUE constraint)
          ↓
[5. Foreign Key Validations] ── (Engine-specific lookups and locking)
          ↓
[6. WAL / Redo / Journal]    ── (Depends on engine and durability mode)
```

### Universal Concurrency & Ingestion Invariants

1. **Deadlock Prevention via Batch Sorting**: In bulk inserts touching junction tables or foreign keys, sort batch payloads deterministically (e.g. by `(parent_id, child_id)`) before execution. Consistent ordering across all participating writes reduces deadlock risk; it does not eliminate the need to retry aborted transactions.
2. **Online Constraints (PostgreSQL)**: Add an FK with `NOT VALID`, commit, then `VALIDATE CONSTRAINT`. Addition still takes write-blocking table locks; validation permits ordinary writes. This syntax is not available in SQLite or MySQL. See the [PostgreSQL recipe](01_POSTGRESQL_GUIDE.md).
3. **HOT-Friendly Updates (PostgreSQL)**: Heap-Only Tuple optimization eliminates steps 2 and 3 on updates when no columns referenced by non-summarizing indexes change and same-page space exists (BRIN is an exception). Lower table fill factor (`70–85`) for high-churn update workloads.

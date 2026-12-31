# Context Exceptions and Security Playbook

Context-dependent design choices and security or availability risks in relational schemas.

Read with the [universal guide](00_UNIVERSAL_GUIDE.md) and the [PostgreSQL](01_POSTGRESQL_GUIDE.md), [SQLite](02_SQLITE_GUIDE.md), and [MySQL](03_MYSQL_INNODB_GUIDE.md) playbooks. Research: [generation](../05_IDENTITY_GENERATION.md), [domain semantics](../06_DOMAIN_SEMANTICS.md), and [referential integrity](../04_REFERENTIAL_FABRIC.md).

---

## 1. Context-Dependent Inversions ("When the Anti-Pattern IS the Solution")

A pattern that ruins one table is often optimal in another context. Evaluate using this situational inversion table:

| Pattern | Standard Anti-Pattern Label | Context Where It Inverts to the **Best Practice** | Why the Inversion Occurs |
| :--- | :--- | :--- | :--- |
| **Natural Primary Key** (e.g. `char(3)`) | Anti-pattern (causes cascade rewrites if mutable) | **ISO / Standards Reference Tables** (Currency, Country, Unit of Measure) | Narrow ASCII codes can avoid joins when only the code is needed; define retirement, reissue, and history policy rather than assuming immutable standards. |
| **Random UUIDv4** (`gen_random_uuid()`) | Anti-pattern (causes page splits, 79% fill) | **Public API Handles Where Timestamp Privacy Matters** | UUIDv4 from a secure generator has 122 random bits and no embedded timestamp. Public handles still require authorization; secret tokens need a dedicated security design. |
| **Monotonic `bigint` Sequence** | Best practice (97.6% leaf fill, fast append) | **Anti-pattern in High-Concurrency Multi-Master Clusters** | Can concentrate writes at the right edge; uncoordinated sequences can collide across writers. Use coordinated/disjoint allocations or distributed IDs. |
| **`WITHOUT ROWID` (SQLite)** | Anti-pattern on wide tables or large keys | **Key-Value Stores, M:N Junctions, Narrow Lookup Tables** | Eliminates the separate PK index; savings depend on row width and secondary indexes. Half the space/nearly twice the speed are favorable-case observations. |
| **Composite Primary Key** (`(a, b, c)`) | Anti-pattern if referenced by many child tables | **Partitioned Tables, Sharded Tenants, Entity Time-Series** | Partitioned unique keys may require partition columns; pruning itself uses partition bounds and predicates. Composite order supports tenant/entity range scans. |
| **Surrogate PK on Junction Table** | Anti-pattern on pure link tables (adds 3rd index) | **Associative Entities with Child Relationships** | When the link row has attributes (e.g. `enrolled_at`, `grade`) and is referenced by other child tables. |
| **`ON DELETE CASCADE`** | Anti-pattern on reference data (unbounded deletes) | **Genuinely Owned Aggregates** (Order Items, AST subtrees) | Lifecycle is strictly dependent on the parent; guarantees clean cascade without dangling child orphans. |
| **Deferrable Constraints** | Anti-pattern for standard OLTP (adds commit overhead) | **Row Swap Operations and Self-Referencing Cycles** | PostgreSQL can defer unique constraints for swaps; PostgreSQL and SQLite can defer FKs. SQLite uniqueness and InnoDB constraints are not deferrable. |
| **Closure Table** | Anti-pattern for write-heavy trees ($O(n \cdot d)$ row explosion) | **Deep Read-Dominant Hierarchies** (RBAC permission graphs, org charts) | Replaces recursive traversal with indexed ancestor/descendant queries; returning k matches still costs at least O(k), plus index lookup. |
| **Materialized Path** | Anti-pattern as primary key (subtree moves cascade) | **Non-Key Indexed Attribute** (paired with surrogate PK) | Supports indexed prefix subtree searches when collation/operator rules permit (`LIKE '1.4.%'`) while insulating keys and foreign keys from moves. |
| **Fixed-Width Binary Hash Index** | Anti-pattern for short keys (hash overhead) | **Extremely Wide Natural Keys** (URLs, file paths, certificates) | Bounds index width with a 32-byte digest. Compare original values and define collision handling; a hash alone is not collision-free natural-key enforcement. |
| **Denormalized Tenant Key** | Anti-pattern in classical 3NF | **Distributed / Sharded Schemas** (Citus, CockroachDB) | Co-locates child tables on the same physical shard as the parent, eliminating distributed network joins. |

---

## 2. The "X with Y" Security Vulnerabilities

Relational design affects security and availability, but several risks below require an additional application or concurrency failure. Constraints complement authorization and input handling.

### Risk 1: Public IDs Without Object Authorization (IDOR & BI Leakage)

- **The Toxic Pairing**: Monotonic `bigint IDENTITY` / `AUTO_INCREMENT` exposed directly in client APIs, URLs, or invoice numbers (`/api/invoices/1042`).
- **The Exploit**:
  1. **IDOR (Insecure Direct Object Reference)**: Without object-level authorization, attackers can access another user’s records by changing IDs. Sequential integers make discovery easier; UUIDs do not fix the missing check.
  2. **Business Intelligence Leakage**: Competitors monitor account creation rates and invoice numbers to calculate growth and order velocity.
- **The Fix**: Authorize every object access within the authenticated user/tenant scope. An internal `bigint` PK plus a separate opaque public ID reduces enumeration and count leakage. PostgreSQL can use `public_id uuid DEFAULT gen_random_uuid() UNIQUE NOT NULL` when timestamp privacy matters, or `uuidv7()` when disclosed time is acceptable. See [OWASP IDOR prevention](https://cheatsheetseries.owasp.org/cheatsheets/Insecure_Direct_Object_Reference_Prevention_Cheat_Sheet.html).

### Risk 2: Time-Ordered IDs as Secret Tokens (Timestamp Leakage & Reduced Entropy)

- **The Toxic Pairing**: `UUIDv7`, `ULID`, or `Snowflake` used as password reset tokens, session IDs, or secret API keys.
- **The Exploit**:
  - UUIDv7/ULID use a 48-bit Unix millisecond timestamp; classic Snowflake uses a 41-bit timestamp relative to a chosen epoch.
  - UUIDv7 has at most 74 remaining random bits, potentially fewer with counters/sub-millisecond fields; ULID has 80, while Snowflake is largely predictable. Actual entropy depends on the generator, not just the 128-bit storage width.
- **The Fix**: Generate dedicated tokens with a cryptographically secure RNG (for example, 32 random bytes), with expiry, scope, and single-use handling where appropriate. UUIDs are identifiers, not authorization capabilities by default. See [RFC 9562 security considerations](https://www.rfc-editor.org/rfc/rfc9562.html#section-8).

### Risk 3: Nullable Unique Columns Used as Required Identity

- **The Toxic Pairing**: `slug TEXT UNIQUE` or `invitation_code TEXT UNIQUE` without `NOT NULL`.
- **The Exploit**:
  - PostgreSQL, SQLite, and MySQL allow multiple nulls under default unique semantics; SQL leaves this behavior implementation-defined.
  - An application that assumes every row has a unique usable code can fail when several rows lack one. SQL equality with `NULL` does not match those rows; an authentication bypass is not automatic.
- **The Fix**: Use `NOT NULL UNIQUE` for required identity. PostgreSQL `UNIQUE NULLS NOT DISTINCT (col)` allows **one** null, so it is only suitable when absence is intentional; it does not replace `NOT NULL`.

### Risk 4: `ON DELETE CASCADE` with Shared Catalogs (Catastrophic Silent Deletions)

- **The Toxic Pairing**: Foreign key with `ON DELETE CASCADE` pointing to a shared reference table (e.g. `address.country_id -> country.id`).
- **The Exploit / Operational Disaster**:
  - Deleting a country row deletes directly referencing rows and any descendants reached through additional cascade edges.
- **The Fix**: Always use `ON DELETE RESTRICT` or `ON DELETE NO ACTION` on shared catalogs and dimension tables. Reserve `CASCADE` solely for strictly owned child records.

### Risk 5: Incorrect Tenant Scoping on Alternate Keys

- **The Toxic Pairing**: Tenant-local identity stored with global `UNIQUE (email)` or `UNIQUE (username)`.
- **The Exploit / Denial of Service**:
  - A user in Tenant A can block a user in Tenant B from signing up by claiming their email or company identifier first.
- **The Fix**: For tenant-local identities, use non-null columns and `UNIQUE (tenant_id, email)`; scope lookups and relationships by tenant too. A deliberately global account directory can legitimately require global uniqueness. The constraint alone neither causes nor prevents account takeover.

### Risk 6: Unindexed Child Foreign Key with Cascading Deletes (Denial of Service)

- **The Toxic Pairing**: Child table lacking an index on referencing FK columns + parent deletion under `CASCADE` or `RESTRICT`.
- **The Exploit / Denial of Service**:
  - PostgreSQL does not automatically index foreign keys. Deleting a parent row triggers a full sequential scan of the child table per deleted row.
  - An unprivileged user deleting their own account or resource can saturate database CPU and disk I/O, exhausting connection pools.
- **The Fix**: Ensure a suitable index starts with the referencing columns in PostgreSQL and SQLite; reuse an existing PK/unique index where it already covers them. InnoDB creates a child index automatically if needed.

### Risk 7: Polymorphic Associations with Dynamic Queries (SQL Injection & Orphan Accumulation)

- **The Toxic Pairing**: `target_type VARCHAR` + `target_id BIGINT` without foreign key enforcement.
- **The Exploit**:
  - No database engine can enforce foreign keys across dynamically named tables. Orphaned records accumulate silently.
  - Concatenating an untrusted table name into SQL can introduce injection. The schema pattern alone does not create injection; unsafe query construction does.
- **The Fix**: Use exclusive arcs or explicit junction tables. `num_nonnulls` is PostgreSQL-specific; SQLite/MySQL use boolean checks shown in their playbooks. Parameterize values and allowlist any dynamic identifiers. MySQL’s CHECK/FK restrictions prevent copying the PostgreSQL cascade recipe unchanged.

### Risk 8: Conflicting Lock Orders in Concurrent Bulk Ingestion

- **The Toxic Pairing**: High-concurrency worker threads inserting child rows referencing the same hot parent row in arbitrary or opposite ordering.
- **The Exploit / Concurrency Failure**:
  - In PostgreSQL, FK checks take key-share locks, which allow non-key parent updates but conflict with deletes/key changes; InnoDB uses shared record locks for FK checks. Shared locks alone do not imply deadlock, and SQLite does not use this row-lock model.
- **The Fix**: Use consistent lock ordering across all affected tables, keep transactions short, and retry deadlock victims. Sorting one batch is insufficient if another code path acquires locks in the opposite order. See [PostgreSQL locking](https://www.postgresql.org/docs/18/explicit-locking.html).

### Risk 9: Collation Drift and Incompatible FK Collations

- **The Toxic Pairing**: Operating system glibc updates or mismatched collations across foreign key columns.
- **The Exploit**:
  - MySQL/InnoDB rejects incompatible FK string collations at definition time; it does not silently disable index usage.
  - A libc or ICU upgrade can change PostgreSQL collation ordering, making existing text indexes inconsistent with current comparisons.
- **The Fix**: Match MySQL FK charsets/collations. For PostgreSQL collation-version changes, rebuild affected objects (for example, `REINDEX`), resolve conflicting data, then refresh the recorded collation version. A deterministic or ICU collation is not immune to version changes; refreshing metadata alone does not repair indexes. See [MySQL FKs](https://dev.mysql.com/doc/refman/8.4/en/create-table-foreign-keys.html) and [PostgreSQL collation upgrades](https://www.postgresql.org/docs/18/sql-altercollation.html).

### Risk 10: Clock Rollback in Distributed Generators (ID Collisions)

- **The Toxic Pairing**: A distributed generator without clock-rollback handling or safe worker-ID allocation.
- **The Exploit**:
  - A naive Snowflake generator can repeat timestamp/worker/sequence combinations after clock rollback or restart. A PK rejects duplicates, but ID generation or ingestion still fails. This does not by itself imply signature forgery; UUIDv7 rollback behavior depends on its algorithm.
- **The Fix**: Select a generator with tested rollback, restart, counter-overflow, and worker-allocation behavior. Pause or advance logical time according to its design and retain database uniqueness checks. NTP configuration alone is insufficient.

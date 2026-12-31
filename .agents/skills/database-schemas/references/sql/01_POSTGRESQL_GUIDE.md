# PostgreSQL Schema Design Playbook

Concrete PostgreSQL 18 DDL implementations and physical storage engine rules.

Read with the [universal guide](00_UNIVERSAL_GUIDE.md). Research: [declared identity](../03_DECLARED_IDENTITY.md), [foreign keys](../04_REFERENTIAL_FABRIC.md), and [index shape](../07_STRUCTURAL_SHAPE.md).

Create referenced parent tables first, with the named columns declared as compatible primary or unique keys. Quick-reference cells are DDL fragments. Patterns are separate recipes; the migration alternative in Pattern B assumes the FK does not yet exist.

---

## 1. Quick Reference: "If This > Not This > But This" (PostgreSQL)

| Scenario (**If this...**) | Anti-Pattern (**Not this...**) | Best Practice (**But this...**) | PostgreSQL DDL Recipe |
| :--- | :--- | :--- | :--- |
| **Internal Primary Key** | `SERIAL` or `int4` | 8-byte standard identity column | `id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY` |
| **Time-Ordered Surrogate** | Random `gen_random_uuid()` (UUIDv4) | Native `uuidv7()` (PG 18+) or extension | `id uuid PRIMARY KEY DEFAULT uuidv7()` |
| **Foreign Key Reference** | Declaring FK without indexing child col | Explicit child B-tree index | `CREATE INDEX child_parent_idx ON child (parent_id);` |
| **Live Foreign Key Addition** | Blocking `ALTER TABLE ... ADD CONSTRAINT` | Two-phase validation with shorter write blocking | `ALTER TABLE child ADD CONSTRAINT child_fk FOREIGN KEY (parent_id) REFERENCES parent (id) NOT VALID;`<br>`ALTER TABLE child VALIDATE CONSTRAINT child_fk;` |
| **Live Unique Constraint** | Blocking `ALTER TABLE ... ADD CONSTRAINT UNIQUE` | Concurrent index + constraint attachment | `CREATE UNIQUE INDEX CONCURRENTLY t_ak_idx ON t (col);`<br>`ALTER TABLE t ADD CONSTRAINT t_ak UNIQUE USING INDEX t_ak_idx;` |
| **Soft-Delete Unique Rule** | Full table `UNIQUE` constraint | Partial `UNIQUE INDEX` | `CREATE UNIQUE INDEX users_email_active_idx ON users (email) WHERE deleted_at IS NULL;` |
| **Single Default Row / Flag** | Application-level validation check | Partial `UNIQUE INDEX` | `CREATE UNIQUE INDEX addr_default_idx ON address (user_id) WHERE is_default;` |
| **Single Tree Root Invariant** | Unconstrained nullable parent | Partial `UNIQUE INDEX` on tree root | `CREATE UNIQUE INDEX tree_one_root_idx ON node (tree_id) WHERE parent_id IS NULL;` |
| **Temporal / Range Overlaps** | Manual query checks with race conditions | Exclusion constraint with `btree_gist` | `ALTER TABLE booking ADD CONSTRAINT booking_no_overlap EXCLUDE USING gist (room_id WITH =, booked_range WITH &&);` |
| **Nullable Unique Invariant** | Plain `UNIQUE (col)` (allows duplicate nulls) | `UNIQUE NULLS NOT DISTINCT` | `CONSTRAINT account_code_ak UNIQUE NULLS NOT DISTINCT (code)` |
| **Polymorphic Reference** | `target_type` + `target_id` (no FK) | Exclusive Arc with check constraint | `commentable_post_id bigint REFERENCES post(id), commentable_user_id bigint REFERENCES "user"(id), CHECK (num_nonnulls(commentable_post_id, commentable_user_id) = 1)` |
| **Row Reordering / Swaps** | Immediate unique constraint (fails on swap) | Deferrable unique constraint | `CONSTRAINT slot_ak UNIQUE (slot_no) DEFERRABLE INITIALLY IMMEDIATE;` |
| **Hot In-Place Updates** | Indexing high-churn status columns | Heap-Only Tuples (HOT) friendly design | Keep updated cols out of indexes; set `WITH (fillfactor = 80)` on table |

---

## 2. Canonical DDL Patterns

### Pattern A: Standard Entity Table

```sql
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE account (
    account_id   bigint GENERATED ALWAYS AS IDENTITY,
    public_id    uuid DEFAULT uuidv7() NOT NULL,
    email        citext NOT NULL,
    external_ref text NOT NULL,
    created_at   timestamptz DEFAULT now() NOT NULL,

    CONSTRAINT account_pk        PRIMARY KEY (account_id),
    CONSTRAINT account_public_ak UNIQUE (public_id),
    CONSTRAINT account_email_ak  UNIQUE (email),
    CONSTRAINT account_extref_ak UNIQUE (external_ref)
);
```

The `citext` extension supplies the case-insensitive email type; its comparison rules depend on locale. Choose and test an explicit normalization policy for international email addresses. See [citext](https://www.postgresql.org/docs/18/citext.html).

### Pattern B: Parent-Child Relationship & Online Migration

```sql
CREATE TABLE customer_order (
    order_id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id  bigint NOT NULL,
    total_cents bigint NOT NULL CHECK (total_cents >= 0),
    created_at  timestamptz DEFAULT now() NOT NULL,

    CONSTRAINT order_account_fk FOREIGN KEY (account_id)
        REFERENCES account (account_id)
        ON DELETE RESTRICT
        ON UPDATE NO ACTION
);

-- CRITICAL: PostgreSQL does NOT automatically index foreign keys.
-- Omitting this index causes sequential scans on the child table during parent mutations.
CREATE INDEX order_account_idx ON customer_order (account_id);
```

Alternatively, for an existing `customer_order` table **without** `order_account_fk`, run these statements in separate transactions. Do not run this addition after the fresh-table recipe above.

```sql
-- Phase 1: Enforces new writes, skipping the historical scan.
-- Takes SHARE ROW EXCLUSIVE locks on both tables until this transaction ends.
ALTER TABLE customer_order ADD CONSTRAINT order_account_fk
    FOREIGN KEY (account_id) REFERENCES account (account_id)
    ON DELETE RESTRICT ON UPDATE NO ACTION NOT VALID;

-- Phase 2: Validates historical data concurrently without blocking writes.
ALTER TABLE customer_order VALIDATE CONSTRAINT order_account_fk;
```

`NOT VALID` still blocks writes while its locks are held. Commit the addition before validation; use a lock timeout and retry policy. Validation permits ordinary writes. For a new index on a live table, use `CREATE INDEX CONCURRENTLY` outside a transaction block; attaching a unique constraint still requires a brief exclusive lock. Partial or expression indexes cannot be attached as unique constraints. See [ALTER TABLE](https://www.postgresql.org/docs/18/sql-altertable.html) and [CREATE INDEX](https://www.postgresql.org/docs/18/sql-createindex.html).

### Pattern C: Soft-Delete with Partial Unique Index & Upsert Target

```sql
CREATE TABLE workspace_member (
    member_id    bigint GENERATED ALWAYS AS IDENTITY,
    workspace_id bigint NOT NULL REFERENCES workspace (workspace_id),
    user_id      bigint NOT NULL REFERENCES "user" (user_id),
    role         text NOT NULL,
    deleted_at   timestamptz,

    CONSTRAINT member_pk PRIMARY KEY (member_id)
);

-- Enforce uniqueness only for currently active rows:
CREATE UNIQUE INDEX member_active_unique_idx
    ON workspace_member (workspace_id, user_id)
    WHERE deleted_at IS NULL;

-- Full indexes cover FK checks, including soft-deleted history:
CREATE INDEX member_workspace_idx ON workspace_member (workspace_id);
CREATE INDEX member_user_idx ON workspace_member (user_id);

-- Safe upsert targeting the partial index (parents 10 and 42 must exist):
INSERT INTO workspace_member (workspace_id, user_id, role)
VALUES (10, 42, 'admin')
ON CONFLICT (workspace_id, user_id) WHERE deleted_at IS NULL
DO UPDATE SET role = EXCLUDED.role;
```

The surrogate key identifies each historical membership. A full unique constraint on `(workspace_id, user_id)` would defeat this recipe. Restoring a deleted row can fail if an active membership already exists.

Partial indexes for defaults and tree roots enforce **at most one**, including the zero-row case. Requiring an existing default or root needs a separate invariant.

### Pattern D: Pure Many-to-Many Junction

```sql
CREATE TABLE user_role (
    user_id bigint NOT NULL REFERENCES "user" (user_id) ON DELETE CASCADE,
    role_id bigint NOT NULL REFERENCES role (role_id) ON DELETE RESTRICT,

    CONSTRAINT user_role_pk PRIMARY KEY (user_id, role_id)
);

-- Forward direction (WHERE user_id = ?) is covered by user_role_pk.
-- Reverse direction (WHERE role_id = ?) requires an explicit mirrored index:
CREATE INDEX user_role_reverse_idx ON user_role (role_id, user_id);
```

### Pattern E: Exclusive Arc (Polymorphic Association Alternative)

```sql
-- Solves polymorphic integrity holes: replaces unconstrained target_type + target_id
CREATE TABLE comment (
    comment_id  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    post_id     bigint REFERENCES post (post_id) ON DELETE CASCADE,
    photo_id    bigint REFERENCES photo (photo_id) ON DELETE CASCADE,
    content     text NOT NULL,
    created_at  timestamptz DEFAULT now() NOT NULL,

    -- Exactly one foreign key must be populated:
    CONSTRAINT comment_target_exclusive_arc CHECK (
        num_nonnulls(post_id, photo_id) = 1
    )
);

CREATE INDEX comment_post_idx  ON comment (post_id) WHERE post_id IS NOT NULL;
CREATE INDEX comment_photo_idx ON comment (photo_id) WHERE photo_id IS NOT NULL;
```

### Pattern F: Smart Key Decomposition

```sql
-- Decomposes multi-part codes ('US-PROD-2026-0042') into atomic columns
CREATE TABLE asset (
    asset_id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    country_code char(2)  NOT NULL REFERENCES country (alpha2),
    environment  text     NOT NULL REFERENCES environment (code),
    issue_year   smallint NOT NULL CHECK (issue_year BETWEEN 0 AND 9999),
    serial_no    integer  NOT NULL CHECK (serial_no BETWEEN 0 AND 9999),
    name         text     NOT NULL,

    -- Human display string derived deterministically:
    asset_code text GENERATED ALWAYS AS (
        country_code || '-' || environment || '-' ||
        issue_year::text || '-' || lpad(serial_no::text, 4, '0')
    ) STORED,

    CONSTRAINT asset_natural_ak UNIQUE (country_code, environment, issue_year, serial_no)
);

CREATE INDEX asset_code_idx    ON asset (asset_code);                 -- Lookup by printed code
-- asset_natural_ak already covers country_code and (country_code, environment).
CREATE INDEX asset_environment_idx ON asset (environment);           -- Other FK direction
```

The four-digit checks prevent `lpad` from truncating longer serials. Reference catalogs should constrain code spelling and delimiters; the generated code is a display value, not the authoritative identity.

### Pattern G: Self-Referencing AST Hierarchy & Sibling Ordering

```sql
CREATE TABLE ast_node (
    node_id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_id   bigint,
    ordinal     integer NOT NULL,
    node_type   text    NOT NULL,

    -- Deferrable constraint handles circular dependency during tree transforms:
    CONSTRAINT ast_node_parent_fk FOREIGN KEY (parent_id)
        REFERENCES ast_node (node_id) ON DELETE CASCADE
        DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT ast_node_sibling_ak UNIQUE (parent_id, ordinal)
        DEFERRABLE INITIALLY IMMEDIATE
);

-- ast_node_sibling_ak already indexes parent_id for traversal and FK checks.
```

For ordinal swaps, run `SET CONSTRAINTS ast_node_sibling_ak DEFERRED` inside the transaction. FK deferral alone does not defer uniqueness. The self-FK does not prevent cycles, and nullable parents allow multiple roots.

### Pattern H: Spatio-Temporal Range Exclusion

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE room_reservation (
    reservation_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id        bigint NOT NULL REFERENCES room (room_id),
    during         tstzrange NOT NULL CHECK (NOT isempty(during)),
    status         text NOT NULL DEFAULT 'confirmed',

    -- Prevents double-booking overlapping time ranges for non-cancelled reservations:
    CONSTRAINT reservation_no_overlap EXCLUDE USING gist (
        room_id WITH =,
        during WITH &&
    ) WHERE (status <> 'cancelled')
);

-- The partial exclusion index omits cancelled rows; FK checks must find them too.
CREATE INDEX reservation_room_idx ON room_reservation (room_id);
```

---

## 3. PostgreSQL 18 Modern Capabilities

1. **Native `uuidv7()` and Companion Functions**:
   - `uuidv7()`: Generates a temporally sortable UUID natively without extensions.
   - `uuid_extract_timestamp(uuid)`: Returns `timestamptz` for UUIDv1/v7, otherwise `NULL`; embedded time need not equal actual creation time.
   - `uuid_extract_version(uuid)`: Returns the UUID version (for example, 4 or 7), or `NULL` for an unsupported variant. See [UUID functions](https://www.postgresql.org/docs/18/functions-uuid.html).
2. **B-Tree Skip Scan**:
   - Allows multicolumn indexes `(A, B)` to satisfy queries on `(B)` alone or where `(A)` has non-equality conditions.
   - **Limit**: Only efficient when column `(A)` has low cardinality. Do not rely on skip scan as an excuse for poor column ordering.
3. **Temporal `WITHOUT OVERLAPS` & `PERIOD`**:
   - Native SQL-standard temporal primary keys: `PRIMARY KEY (id, valid_during WITHOUT OVERLAPS)`.
   - The last key column must be a range or multirange; empty values are rejected. Scalar equality types commonly require `btree_gist`. These use GiST indexes.
   - Referential integrity over time periods: `FOREIGN KEY (id, PERIOD valid_during) REFERENCES parent (id, PERIOD valid_during)`.
   - The referenced key must use `WITHOUT OVERLAPS`; matching parent periods must cover the child period. See [CREATE TABLE](https://www.postgresql.org/docs/18/sql-createtable.html).
4. **Deterministic Collation Pairing**:
   - Primary key and foreign key nonbinary text columns must share either deterministic collations or the identical nondeterministic collation.

---

## 4. Physical Storage Rules & Engine Traps

### 1. Heap-Only Tuples (HOT) Deep Dive

- In PostgreSQL, updates write a new tuple into the heap. Changing a column referenced by a non-summarizing index prevents HOT, requiring new ordinary index entries. This includes expression inputs, partial-index predicates, and included columns.
- **The HOT Optimization**: If no columns referenced by non-summarizing indexes change and there is free space on the page holding the old tuple, PostgreSQL creates the new tuple on the same page and chains it via an item pointer redirect. Ordinary index updates are skipped; summarizing indexes such as BRIN are an exception. See [HOT](https://www.postgresql.org/docs/18/storage-hot.html).
- **Monitoring HOT Ratio**:
  ```sql
  SELECT relname, n_tup_upd, n_tup_hot_upd,
         ROUND(n_tup_hot_upd::numeric / NULLIF(n_tup_upd, 0), 3) AS hot_ratio
  FROM pg_stat_all_tables
  WHERE schemaname = 'public' AND n_tup_upd > 1000;
  ```
- **Table Fillfactor Tuning**: Benchmark values from 70 to 85, for example `WITH (fillfactor = 80)` on high-update tables to reserve page space for HOT chains.

### 2. Foreign Key Sequential Scan Trap

PostgreSQL **never** automatically creates an index on child referencing columns. If `customer_order (account_id)` is not indexed, deleting an `account` forces PostgreSQL to perform a full sequential scan of `customer_order` to verify referential integrity. On large tables, this turns a millisecond delete into minutes of IO exhaustion.

### 3. Native Partitioning Constraint Discipline

- Any `PRIMARY KEY` or `UNIQUE` constraint on a partitioned table must include **every column** of the partition key:
  ```sql
  CREATE TABLE tenant_event (
      tenant_id bigint NOT NULL,
      event_id  bigint NOT NULL,
      payload   jsonb,
      CONSTRAINT tenant_event_pk PRIMARY KEY (tenant_id, event_id)
  ) PARTITION BY HASH (tenant_id);
  ```
- A partial unique index can be declared on the partitioned parent when its key includes all partition-key columns; PostgreSQL creates matching child indexes. An index declared on a child alone enforces only that partition. Partition pruning depends on partition bounds and query predicates, not PK column order. See [partitioning](https://www.postgresql.org/docs/18/ddl-partitioning.html).
- Create actual partitions before inserting into `tenant_event`; the parent definition alone cannot store rows.

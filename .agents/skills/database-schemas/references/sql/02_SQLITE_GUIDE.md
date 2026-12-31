# SQLite Schema Design Playbook

Concrete SQLite 3.45+ DDL implementations, rowid mechanics, and storage optimizations.

Read with the [universal guide](00_UNIVERSAL_GUIDE.md). Research: [declared identity](../03_DECLARED_IDENTITY.md), [foreign keys](../04_REFERENTIAL_FABRIC.md), and [index shape](../07_STRUCTURAL_SHAPE.md).

Enable foreign keys before starting transactions. Referenced parents (`permission`, `post`, `photo`) must exist with the named integer primary keys before using those recipes. Quick-reference cells are DDL fragments unless they contain a complete statement.

---

## 1. Quick Reference: "If This > Not This > But This" (SQLite)

| Scenario (**If this...**) | Anti-Pattern (**Not this...**) | Best Practice (**But this...**) | SQLite DDL Recipe |
| :--- | :--- | :--- | :--- |
| **Integer Primary Key** | `INT PRIMARY KEY` or `BIGINT PRIMARY KEY` | Exact spelling: `INTEGER PRIMARY KEY` | `id INTEGER PRIMARY KEY` |
| **Lookup / KV Table (Text PK, Narrow Row)** | Standard rowid table (stores key twice in two B-trees) | `WITHOUT ROWID` table | `CREATE TABLE kv (key TEXT PRIMARY KEY, val TEXT) WITHOUT ROWID;` |
| **UUID Storage** | `TEXT` (36 characters / 288 bits) | `BLOB` (16 bytes / 128 bits) | `id BLOB NOT NULL PRIMARY KEY CHECK (typeof(id) = 'blob' AND length(id) = 16)` |
| **Foreign Key Enforcement** | Assuming FKs are enforced by default | Explicit runtime pragma enable | Run on connection: `PRAGMA foreign_keys = ON;` |
| **Foreign Key Indexing** | Leaving referencing column unindexed | Explicit index on referencing column | `CREATE INDEX child_parent_idx ON child (parent_id);` |
| **Soft Delete Unique Check** | Global unique constraint | Partial unique index | `CREATE UNIQUE INDEX users_email_active_idx ON users (email) WHERE deleted_at IS NULL;` |
| **Single Default Invariant** | Application-level check | Partial unique index | `CREATE UNIQUE INDEX addr_default_idx ON address (user_id) WHERE is_default = 1;` |
| **Single Tree Root Invariant** | Unconstrained nullable parent | Partial unique index on root | `CREATE UNIQUE INDEX tree_root_idx ON node (tree_id) WHERE parent_id IS NULL;` |
| **Junction Table** | Surrogate `id` column | Composite PK on both FKs | `CREATE TABLE link (a_id INTEGER, b_id INTEGER, PRIMARY KEY (a_id, b_id)) WITHOUT ROWID;` |
| **Polymorphic Reference** | `target_type` + `target_id` (no FK) | Exclusive Arc with check constraint | `CHECK ((post_id IS NOT NULL AND photo_id IS NULL) OR (post_id IS NULL AND photo_id IS NOT NULL))` |
| **Self-Referencing Cycles** | Immediate constraint error | Deferrable foreign key | `REFERENCES node (id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED` |

---

## 2. Canonical DDL Patterns

Default/root partial indexes enforce **at most one** qualifying row, not existence.

### Pattern A: Standard Entity Table with Rowid Alias

```sql
-- SQLite requires exact syntax 'INTEGER PRIMARY KEY' to alias the internal 64-bit rowid.
-- AUTOINCREMENT prevents automatic reuse of committed rowids; it is NOT gapless.
PRAGMA foreign_keys = ON;
CREATE TABLE account (
    account_id   INTEGER PRIMARY KEY,
    public_id    BLOB NOT NULL UNIQUE
        CHECK (typeof(public_id) = 'blob' AND length(public_id) = 16),
    email        TEXT NOT NULL COLLATE NOCASE UNIQUE,
    created_at   INTEGER NOT NULL DEFAULT (unixepoch())
);
```

Supply `public_id` as 16 UUID bytes from the application; SQLite 3.45 has no built-in UUIDv7 generator. `BLOB` alone enforces neither storage class nor length. Built-in `NOCASE` folds only ASCII letters; international email needs an explicit normalization/collation policy. See [SQLite types and collations](https://www.sqlite.org/datatype3.html).

### Pattern B: High-Performance Lookup Table (`WITHOUT ROWID`)

```sql
-- Eliminates the separate primary-key index; measure savings on representative data:
CREATE TABLE country (
    code        TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    dial_code   TEXT NOT NULL
) WITHOUT ROWID;
```

### Pattern C: Parent-Child Relationship with Indexed FK

```sql
CREATE TABLE customer_order (
    order_id    INTEGER PRIMARY KEY,
    account_id  INTEGER NOT NULL,
    amount      INTEGER NOT NULL CHECK (amount >= 0),
    created_at  INTEGER NOT NULL DEFAULT (unixepoch()),

    CONSTRAINT order_account_fk FOREIGN KEY (account_id)
        REFERENCES account (account_id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
);

-- Crucial: SQLite does NOT index the referencing side of a foreign key automatically.
CREATE INDEX order_account_idx ON customer_order (account_id);
```

### Pattern D: Pure Many-to-Many Junction (`WITHOUT ROWID`)

```sql
CREATE TABLE user_permission (
    user_id       INTEGER NOT NULL REFERENCES account (account_id) ON DELETE CASCADE,
    permission_id INTEGER NOT NULL REFERENCES permission (permission_id) ON DELETE RESTRICT,

    PRIMARY KEY (user_id, permission_id)
) WITHOUT ROWID;

-- Mirrored index for reverse lookups (permission -> users):
CREATE INDEX user_permission_reverse_idx ON user_permission (permission_id, user_id);
```

### Pattern E: Exclusive Arc (Polymorphic Alternative)

```sql
CREATE TABLE comment (
    comment_id  INTEGER PRIMARY KEY,
    post_id     INTEGER REFERENCES post (post_id) ON DELETE CASCADE,
    photo_id    INTEGER REFERENCES photo (photo_id) ON DELETE CASCADE,
    content     TEXT NOT NULL,
    created_at  INTEGER NOT NULL DEFAULT (unixepoch()),

    CONSTRAINT comment_target_exclusive_arc CHECK (
        (post_id IS NOT NULL AND photo_id IS NULL) OR
        (post_id IS NULL AND photo_id IS NOT NULL)
    )
);

CREATE INDEX comment_post_idx  ON comment (post_id) WHERE post_id IS NOT NULL;
CREATE INDEX comment_photo_idx ON comment (photo_id) WHERE photo_id IS NOT NULL;
```

### Pattern F: Tree Hierarchy with Single-Root Invariant

```sql
CREATE TABLE tree_node (
    node_id   INTEGER PRIMARY KEY,
    tree_id   INTEGER NOT NULL,
    parent_id INTEGER,
    name      TEXT NOT NULL,

    -- The composite FK prevents cross-tree parenting.
    CONSTRAINT tree_node_identity_ak UNIQUE (tree_id, node_id),
    CONSTRAINT tree_node_parent_fk FOREIGN KEY (tree_id, parent_id)
        REFERENCES tree_node (tree_id, node_id) ON DELETE CASCADE,
    CONSTRAINT tree_node_sibling_ak UNIQUE (tree_id, parent_id, name),
    CONSTRAINT tree_node_not_self CHECK (parent_id IS NULL OR parent_id <> node_id)
);

-- tree_node_sibling_ak covers (tree_id, parent_id) for traversal and FK checks.

-- Enforce at most one root node per tree:
CREATE UNIQUE INDEX tree_one_root_idx ON tree_node (tree_id)
    WHERE parent_id IS NULL;
```

The root index allows zero roots. The self-reference check rejects direct self-parenting; longer cycles still require a transaction-safe application or trigger check. Queries should scope traversal by both `tree_id` and `parent_id`.

---

## 3. SQLite Storage Traps & Engine Mechanics

### 1. The Double-Storage Penalty & `WITHOUT ROWID`

- In a standard SQLite rowid table with a non-integer key (e.g. `TEXT PRIMARY KEY`), the engine creates **two B-trees**:
  1. The primary table B-tree, keyed by a hidden 64-bit `rowid` holding row data.
  2. A secondary unique index B-tree, keyed by `(text_key, rowid)`.
- A lookup needing non-indexed row data uses both trees; an index-covered lookup does not.
- **The `WITHOUT ROWID` Fix**: Creates a single index-organized B-tree where the primary key is the direct storage key. About half the space and nearly twice the speed are possible in favorable narrow-row examples, not general guarantees. See [SQLite’s comparison](https://www.sqlite.org/withoutrowid.html).

### 2. The Historic SQLite NULL-in-PK Preservation Bug

- In ordinary rowid tables, defining `col TEXT PRIMARY KEY` **does not enforce `NOT NULL`**. Early SQLite versions permitted `NULL` primary keys; fixing it would break legacy databases.
- Non-null primary keys are enforced by `INTEGER PRIMARY KEY`, `WITHOUT ROWID`, `STRICT` tables, or explicit `NOT NULL` on every PK column. For the rowid alias, inserting `NULL` generates an integer instead of rejecting it.
- The column declaration `INTEGER PRIMARY KEY DESC` is a historical exception: it does not alias rowid. See [CREATE TABLE](https://www.sqlite.org/lang_createtable.html).
- `AUTOINCREMENT` adds overhead and prevents automatic reuse of committed rowids; rollback values may be reused and gaps remain possible. See [AUTOINCREMENT](https://www.sqlite.org/autoinc.html).

### 3. `WITHOUT ROWID` Boundaries

- **Use when**: Keys are strings or composites and rows are narrow (e.g. lookup tables, junction tables, key-value caches).
- **Avoid when**: Rows contain large text or BLOBs, or a single integer key already aliases rowid.
- `WITHOUT ROWID` also disables automatic rowid allocation, `AUTOINCREMENT`, incremental BLOB I/O, and rowid-based update hooks; inserts do not update `last_insert_rowid()`.

### 4. Foreign Keys are Opt-In Per Connection

- Do not depend on a build’s default. Enable and verify foreign keys on **every connection**, outside any transaction (changing the setting inside one has no effect):
  ```sql
  PRAGMA foreign_keys = ON;
  PRAGMA foreign_keys; -- Must return 1.
  ```
- Run `PRAGMA foreign_key_check;` after bulk ingestion and inspect every returned violation; an empty result means success. Enabling checks does not validate old rows. Parent alternate keys must use the declared parent-column collations. See [foreign keys](https://www.sqlite.org/foreignkeys.html).
- SQLite supports deferred **foreign keys**, not deferred unique constraints. `RESTRICT` still acts immediately, even on a deferred FK.

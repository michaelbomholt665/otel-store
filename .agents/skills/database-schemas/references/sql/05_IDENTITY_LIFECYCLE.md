# Identity lifecycle

Read for explicit-ID imports, generator changes, business numbering, or persistent references to SQLite rowids. Apply alongside Steps 2–3 of the [SQL workflow](../sql.md).

## PostgreSQL 18: import and resume allocation

`GENERATED ALWAYS` requires `OVERRIDING SYSTEM VALUE` for explicit values in an `INSERT`; `BY DEFAULT` accepts them directly. Choose the mode from the write contract. `BY DEFAULT` is legitimate when callers intentionally own allocation; changing it to `ALWAYS` does not synchronize the sequence. Keep a PK or unique constraint: identity generation alone does not enforce uniqueness. See [identity columns](https://www.postgresql.org/docs/18/ddl-identity-columns.html).

After importing explicit IDs, establish the next generated value before resuming writers. Record sequence bounds, increment, existing reservations, and imported maximum. For an existing sequence, preserve its allocation high-water mark; a deleted maximum row is not permission to reuse issued IDs. Quiesce all allocators and account for cached values or reconnect their sessions. Sequence allocation order also differs from transaction commit order. See [sequence caching](https://www.postgresql.org/docs/18/sql-createsequence.html).

This standalone recipe uses a new table, positive IDs, increment 1, and no other allocators. The verified import maximum is 900, so the next value is 901. An operational migration must calculate and validate its own restart value while allocation is stopped.

```sql
CREATE TABLE imported_item (
    item_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    label text NOT NULL
);

BEGIN;
INSERT INTO imported_item (item_id, label)
    OVERRIDING SYSTEM VALUE VALUES (900, 'imported');
ALTER TABLE imported_item ALTER COLUMN item_id RESTART WITH 901;
COMMIT;

INSERT INTO imported_item (label) VALUES ('allocated') RETURNING item_id;
-- Expected: 901.
```

For an empty import, use the configured start and existing allocation state; `max(id)` is NULL. Check exhaustion before adding the increment. A sequence `RESTART` is transactional, whereas `setval` changes are not rolled back. Choose the mechanism together with the recovery plan. See [ALTER SEQUENCE](https://www.postgresql.org/docs/18/sql-altersequence.html) and [sequence functions](https://www.postgresql.org/docs/18/functions-sequence.html).

## Allocation is not business numbering

PostgreSQL sequences can leave gaps after aborts, conflicts, crashes, or unused cache reservations. Neither numeric IDs nor time-ordered UUIDs establish commit order. Define ordering explicitly in query contracts. For persistent scoped business numbers, use the [external identifiers and counters reference](08_EXTERNAL_IDENTIFIERS_AND_CODES.md); define issuance, retry, cancellation, and gap rules separately from row identity.

## SQLite: persistent row handles

Persist a declared key. Hidden `rowid` values without an `INTEGER PRIMARY KEY` alias can change during `VACUUM`; copying/rebuilding tables can also reassign them. Inventory consumers before migrating a database that exposed hidden rowids, and preserve an explicit old-to-new mapping when identities change. See [rowid tables](https://www.sqlite.org/rowidtable.html).

The [SQLite playbook](02_SQLITE_GUIDE.md#2-the-historic-sqlite-null-in-pk-preservation-bug) owns rowid reuse, `AUTOINCREMENT`, and null-in-PK behavior. Verify those choices against deletion and external-reference lifetimes. SQLite has no PostgreSQL sequence to restart.

## Verification

Test explicit import acceptance/rejection, duplicates, the first generated insert after import, empty imports, and rollback/retry behavior. For SQLite migrations, compare declared IDs before and after rebuild or `VACUUM`. Finish when existing references retain their meaning and normal allocation resumes without collisions; record any deliberately permitted reuse.

Source extraction: `database/sql/05_IDENTITY_GENERATION.md` and `08_PHYSICAL_SUBSTRATE.md`. Official engine documentation qualifies the source's monotonicity claims.

# Referential action details

Read when selecting FK actions, using nullable composite references or deferral, or designing large cascades. Apply alongside Step 5 of the [SQL workflow](../sql.md).

## Action timing and resulting values

| Choice | PostgreSQL 18 | SQLite |
| --- | --- | --- |
| `NO ACTION` | Checks the relationship at the applicable immediate/deferred constraint boundary. | Checks at the statement boundary, or commit for a deferred FK. |
| `RESTRICT` | Prevents the referenced change; also rejects a distinct replacement value that compares equal. | Rejects a referenced change immediately, even with a deferred FK. |
| `CASCADE` | Changes children during the parent command. | Changes children during the parent command. |
| `SET NULL` / `SET DEFAULT` | Changes child columns during the command; resulting values must satisfy other constraints and the FK. | Same requirement; actions apply to all columns of the FK. |

Deferral postpones eligible checks, not cascading work. Defaulted references need a matching parent unless the FK's null-matching rule exempts them; `SET DEFAULT` does not manufacture a parent. See [PostgreSQL actions](https://www.postgresql.org/docs/18/sql-createtable.html), [constraint timing](https://www.postgresql.org/docs/18/sql-set-constraints.html), and [SQLite actions](https://www.sqlite.org/foreignkeys.html#fk_actions).

## Optional composite references

Decide which null combinations mean absence. PostgreSQL's default `MATCH SIMPLE` exempts a reference if any component is null. `MATCH FULL` permits all-null absence but rejects partially null keys. SQLite always applies `MATCH SIMPLE`, even if a different MATCH clause is written; use an explicit all-null-or-all-present `CHECK` when that is the contract. See [PostgreSQL foreign keys](https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-FK) and [SQLite limits](https://www.sqlite.org/foreignkeys.html#limits_and_unsupported_features).

For `(tenant_id, parent_id)`, keep `tenant_id NOT NULL` and independently reference the tenant. A null `parent_id` can then mean no parent without permitting an invalid tenant.

### PostgreSQL: preserve the tenant on parent deletion

```sql
CREATE TABLE tenant (tenant_id bigint PRIMARY KEY);
CREATE TABLE scoped_parent (
    tenant_id bigint REFERENCES tenant ON DELETE RESTRICT,
    parent_id bigint,
    PRIMARY KEY (tenant_id, parent_id)
);
CREATE TABLE scoped_child (
    child_id bigint PRIMARY KEY,
    tenant_id bigint NOT NULL REFERENCES tenant ON DELETE RESTRICT,
    parent_id bigint,
    FOREIGN KEY (tenant_id, parent_id)
        REFERENCES scoped_parent (tenant_id, parent_id)
        ON DELETE SET NULL (parent_id)
);
CREATE INDEX scoped_child_parent_idx ON scoped_child (tenant_id, parent_id);
```

The column list is supported for `ON DELETE SET NULL` and `SET DEFAULT`, not their `ON UPDATE` forms. PostgreSQL temporal `PERIOD` FKs do not support `RESTRICT`, `CASCADE`, `SET NULL`, or `SET DEFAULT`; use their supported `NO ACTION` behavior. See [CREATE TABLE](https://www.postgresql.org/docs/18/sql-createtable.html).

### SQLite: detach explicitly in one write transaction

SQLite has no action column list. For the same shape, use integer columns, the same keys/index, and `ON DELETE NO ACTION` on the composite FK. Enable FKs on the connection first. With existing tenant 1 and parent 10, detach and delete atomically:

```sql
BEGIN IMMEDIATE;
UPDATE scoped_child SET parent_id = NULL
WHERE tenant_id = 1 AND parent_id = 10;
DELETE FROM scoped_parent WHERE tenant_id = 1 AND parent_id = 10;
COMMIT;
```

Bind the tenant and parent values in application code. On failure, roll back; retry the complete operation according to the connection's busy policy. All writers must follow this lifecycle, or a database trigger must own it. The FK still rejects a direct deletion that would leave references. See [SQLite write transactions](https://www.sqlite.org/lang_transaction.html).

## Bound cascade work

Estimate descendant count, depth, indexes touched, and transaction duration before choosing cascades for large aggregates. PostgreSQL row locks and SQLite's single-writer transaction model require different load tests. SQLite also limits recursive FK-action depth. If deletion must be batched, define a deletion state that prevents new descendants and an integrity-preserving child-first purge. Keep constraints active; dropping them is not a default bulk-load strategy.

## Verification

Test parent deletion, key updates, missing default parents, forbidden cross-tenant references, allowed/forbidden null combinations, and transaction-boundary checks. Observe cascade effects before commit even when the FK is deferred. Verify representative cascade volume and rollback. Finish when every action preserves the documented lifecycle and tenant invariant.

Source extraction: `database/sql/04_REFERENTIAL_FABRIC.md`. Its action table incorrectly labels cascading actions as deferrable; the timing above follows engine documentation.

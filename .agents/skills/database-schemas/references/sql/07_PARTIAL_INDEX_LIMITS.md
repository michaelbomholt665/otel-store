# Partial index limits

Read when defining a partial index, referencing a conditionally unique identity, or querying an indexed subset. Apply alongside Steps 6–7 of the [SQL workflow](../sql.md).

## Separate integrity from query planning

A unique partial index enforces its invariant even when a query cannot use it. For a read, the planner must establish that the query implies the index predicate. PostgreSQL recognizes some simple implications; SQLite uses narrower matching rules. Mathematical equivalence alone is not sufficient. See [PostgreSQL partial indexes](https://www.postgresql.org/docs/18/indexes-partial.html) and [SQLite predicate matching](https://www.sqlite.org/partialindex.html#queries_using_partial_indexes).

This standalone schema works in PostgreSQL 18 and SQLite. IDs are supplied explicitly; their generation is outside this example.

```sql
CREATE TABLE active_subscription (
    subscription_id INTEGER NOT NULL PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    external_ref TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'closed'))
);
CREATE UNIQUE INDEX subscription_active_ak
    ON active_subscription (tenant_id, external_ref)
    WHERE status = 'active';
```

For a query specifically requesting active rows, write the fixed domain predicate `status = 'active'` and bind tenant/ref values. For a query accepting arbitrary status, retain the parameter and verify its access path separately. A PostgreSQL generic plan for `status = $1` cannot assume `$1` is always `'active'`; a custom plan may use its supplied value. Inspect `EXPLAIN EXECUTE` under the actual driver/preparation mode and test generic/custom plans when both can occur. See [PREPARE](https://www.postgresql.org/docs/18/sql-prepare.html).

## Legal predicates and moving time windows

PostgreSQL index expressions and predicates require immutable functions. A predicate such as `created_at > now() - interval '30 days'` is invalid. See [CREATE INDEX](https://www.postgresql.org/docs/18/sql-createindex.html).

SQLite partial-index predicates exclude nondeterministic functions, subqueries, other-table references, and bound parameters. See [SQLite partial indexes](https://www.sqlite.org/partialindex.html).

Use a normal timestamp index for a moving-window query. If a persisted lifecycle flag defines membership, specify who updates it and how stale membership is prevented. Merely passing time does not update index membership.

## Identity and null boundaries

- A partial unique index cannot be a PK or the sole unique target of an ordinary FK. Reference an all-row stable key and enforce active-parent eligibility separately if required. PostgreSQL also requires eligible non-deferrable referenced uniqueness. See [PostgreSQL FK targets](https://www.postgresql.org/docs/18/sql-createtable.html) and [SQLite parent keys](https://www.sqlite.org/foreignkeys.html#required_and_suggested_database_indexes).
- The predicate does not change null equality. Required identity columns remain `NOT NULL`. In PostgreSQL, `NULLS NOT DISTINCT` can enforce intentional null equality; SQLite has no corresponding clause. For optional keys, specify the exact null combinations and use explicit subset constraints when needed. See [PostgreSQL uniqueness](https://www.postgresql.org/docs/18/ddl-constraints.html#DDL-CONSTRAINTS-UNIQUE) and [SQLite unique indexes](https://www.sqlite.org/lang_createindex.html#unique_indexes).
- Keep all-row FK lookup coverage when the partial index omits referenced history. The existing playbook's soft-delete recipe illustrates this.
- Partial indexes cannot be attached as unique constraints. PostgreSQL deferrable uniqueness cannot arbitrate `ON CONFLICT`; a deferrable swap constraint and an upsert arbiter have different contracts. See [PostgreSQL INSERT](https://www.postgresql.org/docs/18/sql-insert.html).

## Verification

Test duplicates inside/outside the subset, every allowed null combination, status changes, and conflicting restores. Reject attempted FKs supported only by partial uniqueness. Check representative plans for actual query predicates and prepared execution; small fixtures may legitimately choose a table scan. Finish when both the integrity rule and each claimed query benefit have separate evidence.

Source extraction: `database/sql/07_STRUCTURAL_SHAPE.md`. Retain the existing workflow's at-most-one distinction and partition-key rules; the source's stronger claims are not portable guarantees.

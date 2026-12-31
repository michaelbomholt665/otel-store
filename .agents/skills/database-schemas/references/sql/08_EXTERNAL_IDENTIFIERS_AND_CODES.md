# External identifiers and business codes

Read for externally assigned identifiers, legacy imports, or persistent numbers allocated within a tenant/category/year. Apply alongside Steps 0 and 9 of the [SQL workflow](../sql.md).

## Choose the authority before decomposing

| Identifier | Authoritative representation | Derived representation |
| --- | --- | --- |
| Internally assembled display code | Validated component columns and an explicit format/version | Generated column or presentation string |
| Externally issued code | Original received value, issuing namespace, and applicable version/history | Parsed components and a separately defined normalized lookup value |
| Legacy integration key | Original upstream identifier and source-system scope | Parsed fields for search or migration |

Preserve externally authoritative spelling, delimiters, leading zeros, and case when round trips require them. If exact bytes rather than decoded text are the contract, preserve the payload bytes and encoding. Apply uniqueness to the issuer/tenant/version scope the domain actually guarantees; historical aliases may need a separate mapping table. Keep raw values separate from normalization and parsing results so a parser revision cannot silently change identity.

Constrain parsed components used for relationships and filtering. Retain parse failures for explicit resolution rather than inventing replacement identifiers. A format/check-digit check validates only part of the contract; issuing authority and referential validity remain separate decisions. Internal relationships normally use the stable row key already selected by the workflow.

## Allocate persistent scoped numbers

Define the counter scope, start, maximum, rollover, cancellation, retry, and gap policies before DDL. Issue permanent numbers transactionally; read-time `row_number()` can renumber history and is suitable only for transient presentation. Uncoordinated `MAX(serial_no) + 1` does not reserve a value under concurrent writers.

This counter table and upsert work in both engines. The example allocates within tenant 1/year 2026; production callers bind those values. Scope parents and their FKs belong to the consuming schema.

```sql
CREATE TABLE document_counter (
    tenant_id BIGINT NOT NULL,
    issue_year INTEGER NOT NULL CHECK (issue_year BETWEEN 1 AND 9999),
    last_value BIGINT NOT NULL CHECK (last_value BETWEEN 1 AND 999999999),
    PRIMARY KEY (tenant_id, issue_year)
);
```

Begin a transaction with `BEGIN` in PostgreSQL or `BEGIN IMMEDIATE` in SQLite, then allocate:

```sql
INSERT INTO document_counter (tenant_id, issue_year, last_value)
VALUES (1, 2026, 1)
ON CONFLICT (tenant_id, issue_year)
DO UPDATE SET last_value = document_counter.last_value + 1
RETURNING last_value;
```

Use the returned number to insert the document in that same transaction, enforcing `UNIQUE (tenant_id, issue_year, serial_no)`, then commit. The CHECK rejects exhaustion. PostgreSQL serializes conflicting allocations on the scope row; SQLite permits one writer at a time, not one writer per scope. See [PostgreSQL upserts](https://www.postgresql.org/docs/18/sql-insert.html), [SQLite upserts](https://www.sqlite.org/lang_upsert.html), and [SQLite transactions](https://www.sqlite.org/lang_transaction.html).

Use a unique request/idempotency key to recover an already committed issuance after a lost response. On a failed transaction, roll back before retrying the whole operation. Deliver externally only after commit, using the application's durable delivery mechanism when needed. Retain issued/cancelled records if numbers must remain accounted for. The counter alone is not a guarantee of gapless business history.

## Verification

Round-trip original identifiers, including leading zeros and differing issuer scopes. Test parser revisions and invalid inputs without losing originals. For counters, use two competing connections, rollback after allocation, lost-response retry, independent scopes, and exhaustion. Finish when one logical issuance has one persistent number and preserved external identifiers remain resolvable.

Source extraction: `database/sql/06_DOMAIN_SEMANTICS.md` and `05_IDENTITY_GENERATION.md`. Preserve the external-code exceptions; do not port the suggestion to derive permanent serials with a window function or SQLite-inapplicable row locks.

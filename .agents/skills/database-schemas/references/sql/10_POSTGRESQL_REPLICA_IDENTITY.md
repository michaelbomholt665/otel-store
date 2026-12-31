# PostgreSQL 18 replica identity

Read when changing keys on published tables or designing logical replication/CDC. Apply alongside Step 1 of the [SQL workflow](../sql.md). This reference has no SQLite equivalent; SQLite persistent row handles are covered in [identity lifecycle](05_IDENTITY_LIFECYCLE.md).

## Separate row identity from replication identity

Published UPDATE/DELETE operations need enough old-row information to identify the corresponding subscriber row. A PK is the default, but not the only supported choice. INSERT-only publication does not require replica identity. See [publications](https://www.postgresql.org/docs/18/logical-replication-publication.html).

| Mode | Meaning and decision |
| --- | --- |
| `DEFAULT` | Uses the PK; without one, behaves like `NOTHING`. Prefer the established PK for ordinary entities. |
| `USING INDEX` | Selects an eligible unique index. It must be non-partial, non-deferrable, and use plain columns marked NOT NULL. |
| `FULL` | Logs the old row as identity. Evaluate WAL size, data-type support, and subscriber lookup cost before accepting this fallback. |
| `NOTHING` | Logs no old-row identity; unsuitable for a publication requiring UPDATE/DELETE. |

See [ALTER TABLE replica identity](https://www.postgresql.org/docs/18/sql-altertable.html#SQL-ALTERTABLE-REPLICA-IDENTITY). Connector requirements can be stricter than PostgreSQL's; inspect the actual CDC consumer contract.

This example demonstrates an alternative for an existing keyless table with a real alternate identity. It does not replace the workflow's PK requirement for newly designed tables.

```sql
CREATE TABLE replicated_legacy (
    tenant_id bigint NOT NULL,
    external_ref text NOT NULL,
    payload text
);
CREATE UNIQUE INDEX replicated_legacy_identity
    ON replicated_legacy (tenant_id, external_ref);
ALTER TABLE replicated_legacy
    REPLICA IDENTITY USING INDEX replicated_legacy_identity;
```

Inspect the configured identity:

```sql
SELECT c.relreplident, i.indexrelid::regclass AS identity_index
FROM pg_class AS c
LEFT JOIN pg_index AS i
    ON i.indrelid = c.oid AND i.indisreplident
WHERE c.oid = 'replicated_legacy'::regclass;
-- Expected for this example: i, replicated_legacy_identity.
```

## Migrate without losing identity

Before replacing/dropping an identity key, inventory publications, subscriber schema/indexes, and connector key assumptions. Establish the replacement and coordinate consumer changes before removing the old identity. Dropping the selected index leaves the table effectively without replica identity. `FULL` may permit operations but can increase logging and subscriber search work; it is not a free migration switch.

For `FULL`, check subscriber equality/index support for every relevant data type; types without a default B-tree/hash operator class can prevent apply unless the subscriber has a suitable key. Logical replication also does not synchronize sequence state. Before promoting a subscriber to a writer, apply the [identity lifecycle](05_IDENTITY_LIFECYCLE.md) allocation checks. See [logical replication restrictions](https://www.postgresql.org/docs/18/logical-replication-restrictions.html).

## Verification

Check catalog state and rejection of unsuitable indexes. In a disposable publisher/subscriber or actual CDC test setup, exercise INSERT, UPDATE, DELETE, identity-value changes, and key replacement. Confirm exactly the intended subscriber row changes, including duplicate non-key payloads. Verify column-list and row-filter compatibility when publications use them. Finish when both sides and the consumer agree on identity; catalog acceptance alone does not prove replication behavior.

Source extraction: `database/sql/03_DECLARED_IDENTITY.md` and `08_PHYSICAL_SUBSTRATE.md`. Their claim that logical replication requires a PK is too broad; the supported alternatives above qualify it.

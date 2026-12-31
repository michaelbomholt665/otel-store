# Ladybug relationship identity

Read when writing relationship upserts, modeling repeated facts, exporting relationship references, or reifying a connection.

## Choose what one fact means

| Fact | Identity and write pattern |
| --- | --- |
| One connection per source/type/target | Pre-bind both endpoint PKs, then match/merge that directed connection. |
| Multiple facts between the same endpoints | Add immutable distinguishing identity, such as an upstream employment-period ID. Match/merge by endpoints and that identity. |
| Fact independently referenced, audited, versioned, or linked to a third entity | Give the fact a node PK and connect participants through typed relationships. |

An engine relationship ID is not the exported business identity. Export endpoint types/keys, relationship type, and immutable distinguishing components, or export the reified fact's PK. Tenant scope must be part of the contract. An application edge-ID property may be useful for correlation; it does not itself acquire a uniqueness constraint.

Keep mutable attributes outside the merge identity. For example, correcting `role` must update an employment period rather than create a new one. If a date can be corrected, use a stable period ID instead of making that date the identity.

```cypher
-- Assumes Person, Company, and WorkedAt are already declared.
MATCH (p:Person {id:$person}), (c:Company {id:$company})
MERGE (p)-[w:WorkedAt {stint:$stint}]->(c)
ON CREATE SET w.role=$role
ON MATCH SET w.role=$role;
```

The [verified recipes](LADYBUG_VERIFIED_RECIPES.md) define the complete fixture. A missing endpoint makes this MATCH produce no write; the caller must detect and report that outcome. MERGE does not repair pre-existing duplicate edges. Detect duplicates before adopting a new uniqueness policy.

## Enforce cardinality separately

For `FROM A TO B`:

| Multiplicity | Enforced upper bound |
| --- | --- |
| `MANY_ONE` | Each A has at most one outgoing relationship of this table. |
| `ONE_MANY` | Each B has at most one incoming relationship of this table. |
| `ONE_ONE` | Both bounds. |
| `MANY_MANY` | Neither bound; parallel edges are permitted. |

These bounds do not require a relationship to exist. For a reified Employment, outward `MANY_ONE` links can constrain each participant role to at most one participant. Creation of every mandatory role needs a transaction/application protocol and a completeness check. An optional manager is a different invariant from a required person.

A many-to-many relation can require one edge per distinct pair while still allowing many neighbors. Tightening it to MANY_ONE would reject legitimate facts; use the explicit identity and a tested write protocol instead. Test cardinality across endpoint pairs separately for multi-pair tables on the selected release.

## Preserve identity across ingestion and change

For a reified fact, persist its allocated ID or derive a key from immutable fact identity. A fresh ULID on each retry creates another fact even though every PK is unique. Update participant links and attributes atomically when the domain permits corrections; retain history explicitly when a correction creates a new version.

For bulk loading, deduplicate according to the chosen fact identity within the batch, across batches, and against existing data. Retain intentional parallel facts. Define how conflicting payloads for one identity are rejected or reconciled.

For concurrent writes, name the owner of serialization, conflict handling, and retries. Confirm the target engine's writer model. A successful sequential MERGE example is not proof of concurrent uniqueness.

Complete when repeated facts, corrections, missing endpoints, replay, concurrent writers, and exported references preserve the intended identities.

Provenance: research chapters 06, 07, 11, 12, and 16. [Official multiplicities](https://docs.ladybugdb.com/cypher/data-definition/create-table/#relationship-multiplicities) and [MERGE](https://docs.ladybugdb.com/cypher/data-manipulation-clauses/merge/).

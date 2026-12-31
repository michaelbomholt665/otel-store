# Ladybug incremental ingestion and incomplete data

Read when imports can repeat, arrive out of order, contain unresolved references, or replace an earlier source snapshot.

## Separate node state from reference certainty

A stub means one known identity with incomplete properties. A proxy means an unresolved choice among candidate identities. Keep candidate confidence and dispatch evidence on candidate relationships or a separately keyed resolution fact. Do not hydrate an arbitrary candidate as if the choice were settled.

`resolved` describes whether the required definition is available; `external` describes whether the definition belongs outside the analyzed scope. Neither flag implies the other.

| Input event | Node and relationship transition |
| --- | --- |
| Reference only | Create the target stub if absent; preserve a resolved target's properties and flags. Create the reference using stable relationship identity. |
| Authoritative definition arrives | Set definition properties and resolved=true on the existing keyed node. Preserve incoming references. |
| Definition changes | Replace properties and relationships owned by that definition; preserve independently owned references. Track ownership/provenance so stale outgoing facts can be removed precisely. |
| Definition disappears | If independent references remain, demote to resolved=false and clear stale definition properties. Remove only facts owned by the removed definition. Re-evaluate external status from scope rules. |
| Definition returns | Hydrate the same node; retained callers still point to it. |
| Unreferenced stub | Delete only when no incident relationships remain, retention permits it, and there is no other domain reason to retain it. |

Perform a replacement or demotion under the target version's supported transaction/concurrency protocol. Reference retries must not mark a stub resolved or downgrade a resolved node. Detect resolver/key-version drift that would otherwise create a new real node beside an old stub.

## Choose the ingestion path

For an initial snapshot, build `definitions ∪ (referenced identities − definitions)` and load that node set before relationships. Real definitions take precedence over placeholder rows for the same key.

For incremental batches:

1. Canonicalize keys, reconcile repeated records, and deduplicate by node/fact identity. Account for existing data and earlier batches.
2. Load or update definitions and ensure missing reference targets exist as stubs.
3. Bind endpoints and load relationships using the selected replay policy. COPY appends; it is not an upsert or a deduplication protocol.
4. Reconcile stale source-owned facts, validate counts and invariants, and advance the checkpoint only after successful commit.

Batch by table and, for multi-pair relationship tables, by declared FROM/TO pair. Supply endpoint PKs in the required input columns. Choose batch size and ordering from measurements rather than hard-coded historical node-group constants.

For deferred edges, use an external staging store or ordinary staging node records containing endpoint keys. A native Ladybug relationship still requires both endpoints. Promote staged facts only after endpoint resolution and retain a stable retry key.

A cache of known keys must reflect committed data. A Bloom filter's positive result is not proof a target exists: confirm positives or use an exact authoritative cache. Otherwise false positives can skip required stub creation.

## Report failures and completeness

Pin import behavior by engine version, input format, and error class. The official import documentation checked on 2026-10-04 lists duplicate/null/missing-PK errors as skippable for CSV, JSON, NumPy, Parquet, PyArrow, DataFrames, and subqueries; parsing/casting skip support is CSV-specific in that matrix. Older Kùzu/Ladybug versions can differ. Skipping errors is an explicit data-loss policy, never endpoint resolution.

When skipping is authorized, inspect connection-scoped warnings, account for the warning limit, and reconcile attempted, accepted, rejected, and deduplicated records. Keep rejected input and its reason in a recoverable location. Test commit/rollback and replay after an injected failure; an error message alone does not establish the committed state of a multi-statement pipeline.

Audit unresolved internal and external targets separately, with source provenance and age where available. Garbage collection must check both incoming and outgoing relationships:

```cypher
MATCH (m:Method)
WHERE m.resolved=false AND NOT EXISTS { MATCH (m)-[]-() }
DELETE m;
```

This fixture assumes retention permits deleting every edgeless unresolved Method. Add domain retention predicates in production. The engine's connected-node deletion check remains the final integrity protection; handle concurrent changes explicitly.

Complete when retries, out-of-order arrival, definition removal/return, failed batches, ambiguous targets, and cleanup have verified outcomes without losing independent references.

Provenance: research chapters 04, 06, 07, 13, and 15. [Official import/error matrix](https://docs.ladybugdb.com/import/#skippable-errors-by-source) and [deletion](https://docs.ladybugdb.com/cypher/data-manipulation-clauses/delete/). Lifecycle examples are exercised by the [verified recipes](LADYBUG_VERIFIED_RECIPES.md).

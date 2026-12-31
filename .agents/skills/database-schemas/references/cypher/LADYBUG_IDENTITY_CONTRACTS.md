# Ladybug identity contracts

Read when designing node keys, integrating multiple producers, or changing key encodings. Apply the decision sequence in [the Cypher workflow](../cypher.md); this reference supplies the identity contract behind steps 2–4.

## Define the key before selecting its representation

Record the entity's identity scope, the attributes that may change without creating a new entity, and how a referrer obtains its key.

| Situation | Contract |
| --- | --- |
| Multiple producers describe the same entity | Agree on a canonical natural key or a shared identity mapping. Independently minted UUIDs prevent accidental identifier collisions, but do not prevent duplicate business entities. |
| Retries of an event or reified fact | Persist the first allocated ID in the source record, or derive it from immutable source identity. Reuse it on every retry. |
| Names or paths change | Keep the persistent entity key stable. Define alias/lookup maintenance where referrers still use the old or new name. |
| Both enduring and version-specific identity are needed | Use an enduring entity plus separately keyed versions connected by a version relationship. Include version in the version-node key, not automatically in the enduring key. |
| Only local allocation is required | Evaluate `SERIAL`; preserve exported IDs explicitly when rebuilding if other records depend on them. Regenerating IDs is not identity preservation. |

A surrogate plus a semantic property needs an actual lookup and uniqueness strategy. Confirm the target version's index/constraint support before assuming the semantic property can be indexed or made unique. A dedicated lookup-node model is an option, but its mapping, reassignment, and mandatory links need their own enforcement contract.

## Encode composite identity

Define one producer-independent encoding with these fields:

- Ordered component names and types; identity scope includes tenant/repository/package where necessary.
- Domain-specific normalization: case sensitivity, Unicode normalization, whitespace, path separators, and numeric formatting. Preserve distinctions the domain considers meaningful.
- Missing/null policy: reject incomplete identities, or use an explicitly tagged missing value when missingness is part of valid identity. Distinguish missing, empty, and literal sentinel text.
- Unambiguous framing: escaped delimiters or typed length prefixes. Define lengths in bytes or characters consistently across languages.
- Encoding version and migration policy. Changing component order, normalization, or hash inputs can rename every entity.

Retain original components required for filtering, diagnosis, or collision checks. For integer packing, validate each component's bounds and the complete signed/unsigned target range before encoding. A two-component 32-bit packing does not automatically fit a signed INT64.

For hashing, hash the canonical framed tuple. A 128-bit hash reduces collision probability; it does not eliminate collisions. On key reuse, compare canonical components and reject or resolve mismatches using a documented mapping. Referrers must be able to discover any alternate identity assigned during collision resolution.

Verify that all producers encode the same tuple identically and that distinct tuples remain distinct across delimiters, Unicode, null/empty values, numeric boundaries, and encoding upgrades. Treat an encoding change as a data migration with relationship preservation and reference compatibility.

## Choose storage for the workload

Separate entry lookup and endpoint resolution from traversal after nodes are bound. Ladybug's declared keys locate nodes; adjacency traversal uses engine identities. A shorter PK therefore does not automatically accelerate every graph hop.

Time ordering can help sorted column data and range pruning; hashing destroys key order, so B-tree right-edge insertion claims do not establish a benefit for a hash index. Benchmark the chosen key type and actual index. Confirm UUID/BLOB/INT128 PK and driver conversion support on the exact version; having a property type does not prove every key use is supported.

Complete when identity, producer interoperability, lookup, retry, and migration behavior all have explicit examples and acceptance checks.

Provenance: research chapters 04, 08–10, and 16 under `database/cypher/`. These are background, not required runtime dependencies. [Official indexes](https://docs.ladybugdb.com/cypher/indexes/) and [table definitions](https://docs.ladybugdb.com/cypher/data-definition/create-table/) govern target-version capabilities.

# Cypher schema workflow

This is the Cypher workflow authority for this skill. It implements section 2, “The 9-Step Golden Graph Decision Flow,” from the supplied `database/cypher/guide/00_UNIVERSAL_GUIDE.md`, including all ten pre-DDL quality gates.

## Load the graph references

For external `.cypher` organization, packaging, parameter binding, and migration adapters, apply [query files and language tooling](QUERY_FILES_AND_TOOLING.md).

Read the [universal guide](cypher/00_UNIVERSAL_GUIDE.md) and [exceptions and security guide](cypher/04_EXCEPTIONS_AND_SECURITY.md). For LadybugDB or Kùzu, also read the [LadybugDB/Kùzu guide](cypher/01_LADYBUG_KUZU_GUIDE.md).

This document owns the decision sequence. Bundled guides are curated adaptations; the original `database/cypher/` research stays unchanged. Historical absolute links and unbundled dialect links are optional provenance, not required skill dependencies.

For Ladybug work, load each applicable reference before deciding or writing the affected artifacts:

| Task condition | Required reference |
| --- | --- |
| Node keys, multiple producers, or encoding changes | [Identity contracts](cypher/LADYBUG_IDENTITY_CONTRACTS.md) |
| Relationship writes, repeated facts, exported edge references, or reification | [Relationship identity](cypher/LADYBUG_RELATIONSHIP_IDENTITY.md) |
| Imports, retries, unresolved targets, or source replacement/removal | [Incremental ingestion](cypher/LADYBUG_INCREMENTAL_INGESTION.md) |
| Recursive queries or graph algorithms | [Traversal and projections](cypher/LADYBUG_TRAVERSAL_AND_PROJECTIONS.md) |
| Schemas or queries for K-Core, Louvain, PageRank, shortest paths, SCC, WCC, or persisted algorithm results | [Native algorithm contracts](cypher/LADYBUG_ALGORITHM_CONTRACTS.md) |
| Adapting any executable Cypher example | [Verified recipes and capability checks](cypher/LADYBUG_VERIFIED_RECIPES.md) |

These references supply implementation detail and evidence, not another decision workflow.

Confirm the exact engine/version, supported types, constraints, path syntax, and transactional DDL against official engine documentation and local tooling before writing executable statements. LadybugDB and Kùzu versions may differ. For other Cypher engines, obtain the corresponding official documentation; their dedicated playbooks are not bundled.

Treat guide storage/performance numbers and degree thresholds as investigation signals. Verify engine-specific claims before using them as a design premise. In particular, confirm PK-compatible types, multiplicity semantics, and index support. Hash encodings require collision handling; opaque identifiers do not replace authorization; `MERGE` alone is not proof of concurrent uniqueness.

## Apply the nine-step graph decision flow

Apply the steps to every affected entity, relationship, and constraint. Record decisions against the feature design; conditional branches can be inapplicable with an explicit reason.

### Step 1 — Classify entity, connection, or hyperedge

Use a node for independent existence, audit history, or an object referenced by other entities. Use an edge for a direct binary connection with scalar qualifiers. Reify an n-ary fact, versioned fact, or connection that needs its own relationships into an intermediate node with a stable key. Keep wide payloads on nodes and traversal qualifiers on edges.

Complete when every domain fact has a representation that preserves its addressability and lifecycle.

### Step 2 — Determine referrer computability

Use a natural/semantic key when referrers can derive it upstream, such as a suitable FQN or URI. Use a composite identity when referrers hold a tuple such as tenant and code. Otherwise choose a surrogate, evaluating UUIDv7, ULID, or engine-supported local allocation such as `SERIAL` according to ingestion topology. Define a lookup path where referrers cannot compute the surrogate.

Complete when every node's callers can obtain or derive its declared key.

### Step 3 — Verify stability and immutability

Separate mutable file paths, line numbers, names, and other changing properties from persistent identity. Use a stable surrogate or symbol when natural identity changes. Location/version components belong in identity only when the entity represents that location/version. Define normalization and rename/update behavior.

Complete when normal domain changes preserve intended node identity and attached relationships.

### Step 4 — Align representation with the engine

For LadybugDB/Kùzu's single-column node PK, select a supported scalar key and encode composite components unambiguously. Specify escaping/length framing, numeric bounds, or collision detection, and retain components needed for queries. For Neo4j or Memgraph, verify the version/edition's available key, uniqueness, and existence constraints. Distinguish uniqueness from required presence; record any invariant the selected engine cannot declare and its race-safe enforcement owner.

Complete when each key/constraint has executable target syntax, a client encoding contract, and a tested enforcement path.

### Step 5 — Handle incomplete and out-of-order references

When references can precede targets, create a distinct ghost/stub node per unresolved identity and include `resolved` and `external` flags on referenceable tables. Set external status from domain meaning. Hydrate stubs in place when data arrives. Bind or create endpoints before loading edges and report unresolved references and rejected rows. Preserve edges through hydration and retries; suppressing missing-endpoint errors is not an integrity strategy.

Complete when delayed targets, retries, and hydration have defined outcomes without silent edge loss.

### Step 6 — Assess cardinality and supernodes

Estimate degree distributions and traversal fan-out from the workload. The source's 10,000–50,000-edge range is a prompt to investigate hubs before DDL freeze, not a universal engine limit. Evaluate date/category buckets or intermediate nodes when measurements and expected degree justify them. Assess how bucketing changes query semantics and graph algorithms.

Complete when expected hubs have a bounded traversal/ingestion strategy and a representative performance check.

### Step 7 — Declare multiplicity and direction

Store relationships in their semantic direction and declare endpoint types. Use supported `MANY_ONE`, `ONE_MANY`, or `ONE_ONE` multiplicities only when the domain permits them; verify which endpoint each bound constrains. Distinguish at-most-one from mandatory existence. Define edge identity, parallel-edge policy, deduplication under concurrent ingestion, and deletion behavior. Use a declarative constraint or a tested transaction/serialization strategy for uniqueness the engine cannot declare.

Complete when endpoint types, direction, allowed degree, duplicates, and deletion all match the design.

### Step 8 — Isolate internal and public identifiers

Persist and expose declared domain keys. Keep `id()`, `OFFSET()`, and `elementId()` confined to supported query-local operations. Choose public encodings according to privacy and client needs, enforce object/tenant authorization, and generate dedicated secret tokens independently from identity.

Complete when persistent references survive engine rebuilds and public access follows the authorization contract.

### Step 9 — Pass the pre-DDL quality gates

Every applicable gate needs evidence or an explicit unresolved dependency before affected DDL is finalized.

| Gate | Pass condition |
| --- | --- |
| Computable node PK | Every node has a referrer-computable key or a surrogate with an efficient, engine-supported lookup path. |
| Key stability | Volatile location/version properties are excluded from identity unless they define the entity itself. |
| Incomplete targets | Streaming/out-of-order referenceable tables have resolution/external flags and an in-place hydration path. |
| Thin edge payload | Edge properties are traversal qualifiers; wide payloads have a node owner. |
| Fact addressability | N-ary facts and independently addressable connections have keyed intermediate nodes. |
| Cardinality constraints | Supported multiplicities encode domain bounds; mandatory existence has separate enforcement where needed. |
| Recursion guardrails | Each variable-length query has a finite maximum depth and explicit, supported path semantics suitable for cycles. `TRAIL`/`ACYCLIC` do not replace the depth limit. |
| Internal ID isolation | Persistent records and API outputs use declared keys, with no engine-internal identity contract. |
| Bulk load alignment | Bulk loading uses the engine's supported batch path, with endpoints loaded first; incremental edge writes pre-bind endpoints and have tested idempotence. |
| Algorithm projections | Projections define direction, weights, duplicates, loops, and stub inclusion. When intermediate nodes are excluded, derived connections preserve required domain connectivity; validate counts and known results. |

## Write migrations, full schemas, and queries

Follow the main skill's concern split and migration-derived snapshot contract for graph files as well. Keep project node definitions separate from task definitions; place relationship definitions with their owning concern and load them after both endpoint tables. Use repository-native Cypher file extensions and runner conventions. Include property/type transformations and constraint changes in ordered migrations; verify the engine's support for each alteration or rebuild.

Keep reusable graph type definitions separate when supported, using the engine's own syntax and loading mechanism. SQL `types.sql` is governed by the SQL workflow; do not send SQL type DDL to a Cypher engine.

Parameterize query values and allowlist dynamic identifiers. Bind endpoints by declared identity before relationship writes. Scope every traversed node and endpoint to the required tenant boundary. Specify finite traversal depth, result columns, ordering/pagination, missing-node behavior, transaction boundaries, and retry behavior. Shared-node deletion must preserve independent relationships according to the feature's lifecycle contract.

In disposable target databases, verify clean migration replay, upgrades with data, full-schema creation, and catalog equivalence. Exercise duplicate keys/edges, absent endpoints, invalid multiplicity, out-of-order hydration, cross-tenant links, connected-node deletion, and bounded traversal on cycles. Test concurrent writers where idempotence depends on concurrency control. Validate query results and representative `EXPLAIN`/`PROFILE` plans, running mutating profiles only on disposable data. Report unavailable runtime and workload checks as unverified.

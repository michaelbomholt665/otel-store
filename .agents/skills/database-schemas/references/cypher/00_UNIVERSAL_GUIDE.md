# Universal Property Graph Schema Design Guide

A comprehensive, engine-agnostic reference connecting property graph semantics (openCypher, Cypher 5/25, ISO GQL) directly to physical storage mechanics across columnar CSR, native record blocks, and in-memory architectures.

---

## 1. Master Decision Matrix: "If This > Not This > But This"

| Context / Need (**If this...**) | Common Anti-Pattern (**Not this...**) | Recommended Pattern (**But this...**) | Physical / Engine Rationale |
| :--- | :--- | :--- | :--- |
| **Node Primary Key** | Auto-increment `SERIAL` on distributed or multi-source nodes | Domain/Natural Key (FQN/URI) or client-minted `UUIDv7` | `SERIAL` requires central lock coordination and cannot be computed upstream by referrers before insert. |
| **Volatile External References** | Persisting internal `id()`, `elementId()`, or offset across transactions | Immutable application PK stored as node property | Internal IDs change on compaction, format migration, or `COPY` rebuild; Neo4j reuses deleted IDs. |
| **Distributed / Client Ingest** | Independently allocating unrelated IDs for the same domain entity | Stable producer identity or a shared mapping; choose UUIDv7/ULID where ordering is useful | Collision resistance does not deduplicate business entities. Ordered-key B-tree benefits do not automatically apply to Ladybug hash indexes. |
| **URL & Public API Identifiers** | Exposing storage offsets as persistent references | Stable domain keys with a client-suitable encoding and object/tenant authorization | Opaque IDs do not prevent IDOR by themselves; timestamp-bearing keys may disclose creation time. |
| **Code / Knowledge Entities** | Opaque surrogate ID requiring lookup before linking | Reference-computable Natural Key (SCIP symbol, FQN, URI) | Enables direct edge loading without querying node table to resolve endpoints. |
| **Composite Uniqueness** | Concatenating arbitrary strings with weak delimiters (`a + "_" + b`) | Delimited string with escape, packed integer, or native composite constraint | Prevents collision ambiguities (`"a_b" + "c"` vs `"a" + "b_c"`) and minimizes hash index byte inflation. |
| **Edge Creation in Pipelines** | Blind `CREATE (a)-[:T]->(b)` | Pre-bound `MATCH (a {pk}), (b {pk}) MERGE (a)-[:T]->(b)` | Property graphs are multigraphs; blind `CREATE` creates duplicate edges and blows up degree. |
| **Edge Instance Identity** | Matching repeated facts only by endpoint pair, or including mutable payload in identity | Immutable distinguishing fact key or a keyed intermediate node | An application edge-ID property can aid correlation but does not itself enforce uniqueness. |
| **Edge Directionality** | Assuming undirected storage because queries traverse `(a)-(b)` | Explicit directed `FROM A TO B` with query-time undirected matching | Physical engines store directional adjacencies (CSR forward/backward lists or pointer chains); undirected storage does not exist. |
| **Heterogeneous Target Edges** | Proliferating duplicate rel tables for each target node type | Multi-pair relationship table (`FROM Doc TO User, FROM Doc TO Symbol`) | LadybugDB supports multiple `FROM/TO` pairs per rel table; shares CSR infrastructure and catalog metadata. |
| **N-ary Facts (3+ Entities)** | Multi-attribute edge with scalar references to third entities | Reified Intermediate Node ("Proxy Node") with `MANY_ONE` edges | Property graphs are strictly binary; edges cannot point to other edges or multiple targets. |
| **Node Existence & Uniqueness** | Enforcing non-null / uniqueness purely in application code | Declarative `PRIMARY KEY` (LadybugDB), `IS NODE KEY` (Neo4j EE), or dual constraint (Memgraph) | Application checks race under concurrent writes; declarative constraints prevent index corruption at storage engine level. |
| **Relationship Uniqueness** | Assuming CREATE or MERGE proves uniqueness under every writer topology | Bound endpoint identity plus a declarative constraint or tested serialization/retry protocol | Multiplicity restricts endpoint degree; pair/fact uniqueness is a separate invariant. |
| **Cardinality Bounds** | Treating at-most-one as mandatory existence | Declare supported multiplicities and enforce required participation separately | Use domain bounds; verify any storage savings on the selected engine/version. |
| **Dangling Edge Prevention** | Expecting automatic cascade delete on `DELETE n` | Explicit `DETACH DELETE n` or soft-delete tombstone | Connected-node deletion is rejected; detachment must be explicitly authorized by the domain lifecycle. |
| **Unresolved External Target** | Routing all missing endpoints to a global `"Unknown"` node | Individual Ghost / Stub Node per unresolved key (`resolved = false`) | Global sink creates a supernode (>100k degree) that serializes writes and destroys graph algorithms. |
| **Recursive / Self Traversal** | Relying on a default path mode or maximum | Explicit supported path semantics and a finite workload-specific depth | Cycles and branching can cause excessive expansion even within a finite bound. |
| **High-Degree Hubs** | Assuming a fixed degree threshold predicts failure in every engine | Measure expansion and write contention; evaluate selective queries or partitioned intermediate nodes | Bucketing changes path length and analytical meaning; thresholds and concurrency effects depend on engine and workload. |
| **Analytical Graph OLAP** | Running multi-hop vector traversals on row-based pointer chasing | Columnar CSR embedded engine (LadybugDB / Kùzu) | Vectorized columnar scans evaluate graph filters using SIMD and zone maps without random disk pointer dereferencing. |
| **Low-Latency Graph OLTP** | High-concurrency single-record updates on columnar CSR disk tables | In-memory skip-lists (Memgraph) or native record blocks (Neo4j) | Columnar CSR requires chunk rewrite on mutation; in-memory lock-free skip-lists provide sub-millisecond point updates. |
| **Bulk Edge Ingestion** | Row-by-row `CREATE` / `MERGE` in procedural loops | Vectorized batch `COPY FROM` (Parquet/Arrow/CSV) | Batch loaders bypass transaction overhead, sort CSR chunks in memory, and achieve orders-of-magnitude faster ingest. |

---

## 3. Engine Safety, Integrity & Constraint Matrix

A comparative evaluation of declarative vs procedural guarantees across major property graph engines:

> **Legend**: **D** = Declarative & engine-enforced | **P** = Procedural (query pattern required) | **—** = Unsupported

| Architectural Guarantee | LadybugDB / Kùzu | Neo4j Community (CE) | Neo4j Enterprise (EE) | Memgraph | ISO GQL Graph Types |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Node Key Uniqueness** | **D** (Mandatory PK) | **D** (`IS UNIQUE`) | **D** (`IS NODE KEY`) | **D** (`ASSERT u.id IS UNIQUE`) | **D** (`REQUIRE n.id IS KEY`) |
| **Node Key Non-Null** | **D** (PK inherently non-null) | **—** (Allows NULLs) | **D** (`IS NOT NULL`) | **D** (`ASSERT EXISTS`) | **D** (Mandatory `NOT NULL`) |
| **Composite Node Key** | **—** (Pack upstream) | **D** (`(a, b) IS UNIQUE`) | **D** (`(a, b) IS NODE KEY`) | **D** (`ASSERT a, b IS UNIQUE`) | **D** (`REQUIRE (a, b) IS KEY`) |
| **Secondary Unique Index** | **—** (Do not infer secondary uniqueness from PK index support; verify target version) | **D** (`CREATE CONSTRAINT`) | **D** (`CREATE CONSTRAINT`) | **D** (`ASSERT IS UNIQUE`) | **D** (Multiple keys allowed) |
| **Strict Property Types** | **D** (Typed table schema) | **—** (Schema-optional) | **D** (`REQUIRE n.prop IS :: TYPE`) | **D** (`ASSERT prop IS TYPED`) | **D** (`prop :: TYPE`) |
| **Edge Endpoint Types** | **D** (`FROM A TO B`) | **—** (Labels unconstrained) | **—** (Labels unconstrained) | **—** (Labels unconstrained) | **D** (Edge type families) |
| **Edge Multiplicity** | **D** (`MANY_ONE`, `ONE_ONE`) | **—** (Multigraph default) | **—** (Multigraph default) | **—** (Multigraph default) | **—** (openCypher multigraph) |
| **Edge Uniqueness / Key** | **P** (Bound `MERGE` plus tested writer protocol) | **P** (Pre-matched `MERGE`) | **D** (`IS RELATIONSHIP KEY`) | **—** (Throws `SemanticException`) | **P** (Pattern-based) |
| **Dangling Edge Prevention** | **D** (Rejects `DELETE`) | **D** (Rejects `DELETE`) | **D** (Rejects `DELETE`) | **D** (Rejects `DELETE`) | **D** (Rejects dangling edges) |
| **Stable External Element ID** | **P** (Store domain PK) | **P** (Store domain PK) | **P** (Store domain PK) | **P** (Store domain PK) | `ELEMENT_ID` (Query-scoped) |

---

## 4. Universal Graph Modeling Anti-Patterns Catalogue

| ID | Anti-Pattern | Primitive | Layer | Root Cause | Observable Symptom | Correct Architecture |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **A1** | **Internal ID Leaking** | 2 | F1, F5 | Persisting volatile storage addresses (`id()`, `OFFSET()`) across systems. | External references can break after rebuilds or other operations that remap engine identities. | Use declared keys for persistent references; reserve internal IDs for supported query-local operations. |
| **A2** | **Persisting `elementId()`** | 2 | F1 | Confusing transaction-scoped token with permanent persistent identifier. | Broken foreign links; Neo4j `elementId` is transaction-scoped. | Treat `elementId()` as query-local pagination token. |
| **A3** | **Unbound Edge `MERGE`** | 3 | F1, F6 | Failure to bind endpoint nodes before creating the relationship. | Duplicate parallel edges created between the same two nodes. | Always `MATCH` both endpoint nodes by PK before running `MERGE (a)-[r:T]->(b)`. |
| **A4** | **Row-by-Row Ingestion** | 1, 3 | F4, F7 | Executing individual transactional statements for mass entity loading. | Ingestion stalled at thousands of rows/sec; high transaction lock overhead. | Use vectorized `COPY FROM` from Parquet or Arrow RecordBatches. |
| **A5** | **Unmeasured Key Locality Assumptions** | 5 | F5, F6 | Applying B-tree insertion arguments to hash indexes. | Chosen key fails to improve the measured workload. | Separate lookup, append, range-pruning, and traversal costs; benchmark the actual index. |
| **A6** | **Location as Node Key** | 6, 7 | F2 | Coupling entity identity to volatile source code line coordinates. | Code edits cause massive node deletion, edge churn, and graph re-indexing. | Key on stable symbol/FQN; place line numbers in properties. |
| **A7** | **Flattened Hyperedges** | 8 | F1 | Forcing 3+ entity relationships into a binary edge via scalar properties. | Inability to query which manager approved which role assignment. | Reify ternary relationship into an intermediate node. |
| **A8** | **Over-Reification** | 9 | F4, F5 | Creating unnecessary intermediate nodes for simple binary facts. | Doubled traversal hop count; 2x memory usage; graph algorithms corrupted. | Keep simple 1-to-1 or 1-to-many binary facts as direct edges. |
| **A9** | **Global Sink Node** | 10 | F3, F4 | Collapsing all unresolved target references into a single `"Unknown"` node. | Traversals touching unresolved nodes hang; catastrophic lock contention. | Create individual stub nodes keyed by candidate identifier. |
| **A10** | **Stub Hydration by Delete** | 10 | F5, F7 | Deleting placeholder node to recreate it, invalidating attached edge pointers. | Node offsets change, CSR chunks rewritten, concurrent traversals fail. | Hydrate stubs in-place using `MERGE ... ON MATCH SET resolved = true`. |
| **A11** | **Uncontrolled Cyclic Expansion** | 11 | F1, F3 | Relying on default recursive semantics and bounds. | Excessive paths, memory, and CPU. | Select supported path semantics and an explicit finite maximum; test cycles and loops. |
| **A12** | **Oversized String PKs** | 1, 6 | F5, F6 | Long semantic keys can enlarge indexes and endpoint-resolution work. | Index memory or ingestion dominates. | Measure compact alternatives while retaining deterministic referrer lookup, semantic uniqueness, and collision handling. |
| **A13** | **Uncoordinated Node Deletion** | 4 | F1, F7 | Executing `DELETE n` on a node that still has connected edges. | `DeleteRefused` errors; dangling edge integrity violations. | Apply the lifecycle contract: preserve shared references, remove only owned relationships, or detach only when all incident-edge removal is authorized. |
| **A14** | **Hub Write Contention** | 3, 4 | F7 | Assuming one engine's locking model applies to another. | Conflicts or throughput collapse under the actual writer topology. | Verify engine-specific concurrency; batch or serialize writes where measurements require it. |
| **A15** | **Blind `IGNORE_ERRORS`** | 4, 10 | F6 | Suppressing ingestion errors to bypass missing foreign endpoint records. | Edges quietly dropped with missing endpoints; silent graph corruption. | Ingest in 2 passes: extract all referenced keys as stubs, then load edges. |

---

## 5. Cross-Reference Index

Ladybug implementation detail is routed through [the Cypher workflow](../cypher.md). Historical source links below are optional provenance.

### Dialect Playbooks
- **[01_LADYBUG_KUZU_GUIDE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/guide/01_LADYBUG_KUZU_GUIDE.md)**: Columnar storage, CSR indices, `CREATE NODE TABLE`, and Arrow integration.
- **[02_NEO4J_GUIDE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/guide/02_NEO4J_GUIDE.md)**: Cypher 5/25, node/relationship keys, pointer chasing, and fulltext/vector indexes.
- **[03_MEMGRAPH_GUIDE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/guide/03_MEMGRAPH_GUIDE.md)**: In-memory skip-lists, lock-free engine, and delta storage modes.
- **[04_EXCEPTIONS_AND_SECURITY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/guide/04_EXCEPTIONS_AND_SECURITY.md)**: Context inversions and toxic "X with Y" graph failure modes.

### Source Research Corpus
- Landscape & Framework: **[01_INTRODUCTION_AND_LANDSCAPE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/01_INTRODUCTION_AND_LANDSCAPE.md)**, **[02_COMPARISON_MATRIX.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/02_COMPARISON_MATRIX.md)**, **[03_ARCHITECTURE_FRAMEWORK.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/03_ARCHITECTURE_FRAMEWORK.md)**
- Node & Rel Primitives: **[04_NODE_PRIMARY_KEY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/04_NODE_PRIMARY_KEY.md)**, **[05_INTERNAL_NODE_ID.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/05_INTERNAL_NODE_ID.md)**, **[06_RELATIONSHIP_IDENTITY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/06_RELATIONSHIP_IDENTITY.md)**, **[07_RELATIONSHIP_ENDPOINTS_AND_INTEGRITY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/07_RELATIONSHIP_ENDPOINTS_AND_INTEGRITY.md)**
- Key Strategies: **[08_SURROGATE_NODE_KEY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/08_SURROGATE_NODE_KEY.md)**, **[09_NATURAL_SEMANTIC_NODE_KEY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/09_NATURAL_SEMANTIC_NODE_KEY.md)**, **[10_COMPOSITE_NODE_KEY.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/10_COMPOSITE_NODE_KEY.md)**
- Relationship Topologies: **[11_RICH_RELATIONSHIP_ATTRIBUTES.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/11_RICH_RELATIONSHIP_ATTRIBUTES.md)**, **[12_HYPEREDGE_INTERMEDIATE_NODE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/12_HYPEREDGE_INTERMEDIATE_NODE.md)**, **[13_DANGLING_GHOST_STUB_NODES.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/13_DANGLING_GHOST_STUB_NODES.md)**, **[14_SELF_LOOP_RELATIONSHIP.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/14_SELF_LOOP_RELATIONSHIP.md)**
- Synthesis & Cheat Sheet: **[15_CROSS_CUTTING_ANALYSIS.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/15_CROSS_CUTTING_ANALYSIS.md)**, **[17_APPENDIX_DDL_CHEAT_SHEET.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/17_APPENDIX_DDL_CHEAT_SHEET.md)**

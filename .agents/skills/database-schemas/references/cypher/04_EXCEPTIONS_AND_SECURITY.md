# Graph Context Exceptions and Security Playbook

When traditional "graph anti-patterns" invert into optimal architectural solutions, and the critical "X with Y" operational vulnerabilities in graph database systems.

---

## 1. Context-Dependent Inversions ("When the Anti-Pattern IS the Solution")

Evaluating schema rules strictly without domain context leads to suboptimal architectures. Use this situational inversion guide:

| Pattern | Standard Label | Context Where It Inverts to the **Best Practice** | Physical / Engine Rationale |
| :--- | :--- | :--- | :--- |
| **Natural String Key** (FQN / URI / SCIP) | Anti-pattern (string hash index bloat, key churn) | **Code Intelligence & Knowledge Graphs** | Referrers can compute key deterministically; eliminates pre-ingest endpoint resolution queries. |
| **Random UUIDv4 Keys** | Performance trade-off depends on the index | **Identifiers that should not embed creation time** | UUIDv4 has no timestamp field; UUIDv7 does. Generate authentication/session secrets independently with a suitable cryptographic generator and enforce authorization. |
| **Reifying Binary Edges** | Anti-pattern (doubles traversal hops and memory) | **Audited Facts & Engines Lacking Edge Constraints** | Useful when the fact needs independent identity, history, comments as linked entities, or multi-party approvals; a timestamp alone does not require reification. |
| **Self-Loop Relationship** | Anti-pattern (causes cycle traps & double degree count) | **State Machines & Direct Recursive AST References** | Natural representation of self-transitions and recursive function calls without synthetic proxy nodes. |
| **Ghost / Stub Nodes** (`NULL` attributes) | Anti-pattern (half-empty node rows, traversal dead ends) | **Streaming / Out-of-Order Graph Ingestion** | Prevents dropping edges when referenced targets have not arrived; enables eventual hydration. |
| **Rich Edge Properties** | Anti-pattern (cannot be referenced by other edges) | **Weighted Shortest Path & Algorithmic Traversals** | Engines scan parallel CSR property arrays sequentially; intermediate nodes change path length and weight placement; use a deliberate analytical projection. |
| **Single-Column Surrogate PK** | Anti-pattern for composite business keys | **Embedded Columnar Stores (LadybugDB/Kùzu)** | Engine strictly requires single PK column; packing composite keys preserves native hash indexing. |

---

## 2. The "X with Y" Graph Vulnerabilities & Failure Modes

Graph database architectures introduce failure modes distinct from relational engines. Never deploy the following combinations:

### Vulnerability 1: Supernodes with Traversal Expansion (Combinatorial OOM)
- **The Toxic Pairing**: An entity with extreme degree (>100k edges, e.g. a country or generic category) combined with a multi-hop traversal: `MATCH (a:Person)-[:LIVES_IN]->(c:Country)<-[:LIVES_IN]-(b:Person)`.
- **The Failure Mode**:
  1. The traversal expands through the country hub into millions of intermediate paths.
  2. Memory usage spikes exponentially, crashing the query coordinator with Out Of Memory (OOM).
- **The Fix**:
  - Partition supernodes using temporal or category buckets: `(:User)-[:IN]->(:UserYear)-[:OF]->(:Country)`.
  - In Neo4j, apply `USING JOIN ON c` or limit query directionality.

### Vulnerability 2: Cartesian Matches with Unbound Patterns (CPU Exhaustion)
- **The Toxic Pairing**: Disconnected node patterns without relationship constraints: `MATCH (u:User), (t:Transaction) WHERE u.city = t.location`.
- **The Failure Mode**:
  - An unselective plan can produce an N × M intermediate; an equality predicate may instead permit a hash join. Inspect EXPLAIN/PROFILE before diagnosing a Cartesian product.
  - CPU utilization pegs at 100%, starving concurrent client transactions.
- **The Fix**: Use selective predicates and relationship patterns that express the domain; verify join strategy and intermediate cardinalities on representative data.

### Vulnerability 3: Cycle Denial of Service (DoS) with `WALK` Semantics
- **The Toxic Pairing**: Cyclic graphs (or graphs with self-loops) queried without an explicit workload-specific depth limit: `MATCH (n)-[:CALLS*]->(m)`.
- **The Failure Mode**:
  - Under LadybugDB default `WALK` semantics, repeated visits to nodes and edges in cycles are permitted.
  - Repeated expansion can exceed memory or execution budgets. Ladybug documentation gives a configurable default maximum of 30 hops when omitted; a finite engine default does not make a branching workload safe.
- **The Fix**:
  - In Ladybug, place the mode after `*`: `MATCH (n)-[:CALLS* TRAIL 1..10]->(m)`. Select semantics using [the traversal reference](LADYBUG_TRAVERSAL_AND_PROJECTIONS.md), including its distinction between recursive ACYCLIC and whole-path acyclicity.
  - Always enforce a hard upper bound on path length (`*1..15`, for example), chosen from the workload rather than the configured default.

### Vulnerability 4: Internal Element ID Leakage (IDOR & Format Disclosure)
- **The Toxic Pairing**: Exposing `id(n)`, `elementId(n)`, or `OFFSET(ID(n))` in public REST APIs or microservice messages.
- **The Failure Mode**:
  1. **IDOR (Insecure Direct Object Reference)**: Attackers exploit predictable offsets or sequential IDs to harvest graph nodes.
  2. **Brittleness & Breakage**: In Neo4j, `id()` is reused after deletion; in LadybugDB, offsets renumber after `COPY` rebuilds, breaking external bookmarks.
- **The Fix**: Expose stable domain identifiers and enforce object/tenant authorization on every access. Generate secret tokens independently; identifier opacity alone does not prevent IDOR.

### Vulnerability 5: Blind `DETACH DELETE` on Hub Nodes (Graph Amputation)
- **The Toxic Pairing**: Issuing `MATCH (h:Hub {id: $id}) DETACH DELETE h` on shared categories or dependency anchors.
- **The Failure Mode**:
  - Silently destroys thousands of relationships connecting unrelated subgraphs, disconnecting the knowledge graph and invalidating reachability indices.
- **The Fix**: Apply the domain lifecycle: retain/archive the shared node, remove only owned relationships, or delete an edgeless node using a supported incident-edge check and plain DELETE. Check both directions and handle concurrent changes; use [the ingestion reference](LADYBUG_INCREMENTAL_INGESTION.md) for a tested stub cleanup shape.

### Vulnerability 6: Concurrent Ingestion Hammering Shared Hubs (Engine-Specific Contention)
- **The Toxic Pairing**: Parallel ingestion workers writing edges to the same central hub node (e.g., central root folder, default tenant).
- **The Failure Mode**:
  - Lock/conflict behavior depends on engine, version, and workload. Neo4j endpoint-lock behavior is not a Ladybug concurrency specification.
  - High concurrency against a single node causes thread convoying, lock timeouts, and `DeadlockDetected` transaction rollbacks.
- **The Fix**:
  - Confirm the supported writer topology and conflict/retry behavior. Sorting input keys alone does not prove the engine acquires locks in that order.
  - Batch writes to high-degree hubs into dedicated single-threaded queues.

### Vulnerability 7: Cypher Injection via Dynamic String Concatenation
- **The Toxic Pairing**: Building Cypher queries via dynamic string interpolation with untrusted user input: `"MATCH (u:User {name: '" + userInput + "'})"`.
- **The Failure Mode**:
  - Attackers inject quote delimiters and arbitrary clauses (`' OR 1=1 WITH u MATCH (secret:Secret) RETURN secret //`), bypassing authentication, altering graph topology, or reading sensitive node records.
- **The Fix**:
  - Mandate parameterized queries across all database drivers: `MATCH (u:User {name: $name})`.
  - For dynamic labels or relationship types, validate inputs against a strict, static enum allowlist before constructing queries.

### Vulnerability 8: Multi-Tenant Cross-Graph Edge Leakage
- **The Toxic Pairing**: Storing multiple tenants in a single property graph without strict tenant-scoped edge traversals.
- **The Failure Mode**:
  - A query filters the start node by tenant: `MATCH (u:User {tenant_id: $t})-[:OWNS*1..3]->(res) RETURN res`.
  - If a shared intermediate node (or stray edge) connects to another tenant's subgraph, the traversal crosses the tenant boundary and exposes foreign assets.
- **The Fix**:
  - Enforce tenant isolation predicates on **all** pattern nodes: `MATCH (u:User {tenant_id: $t})-[:OWNS]->(res:Resource {tenant_id: $t})`.
  - Include tenant scope in tenant-local identities using unambiguous encoding. Scope intermediate nodes in recursive queries as well as endpoints; shared global entities need an explicit access policy.

---

## 3. Cross-References

- Universal Modeling: **[00_UNIVERSAL_GUIDE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/guide/00_UNIVERSAL_GUIDE.md)**
- Research Details: **[05_INTERNAL_NODE_ID.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/05_INTERNAL_NODE_ID.md)**, **[11_RICH_RELATIONSHIP_ATTRIBUTES.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/11_RICH_RELATIONSHIP_ATTRIBUTES.md)**, **[12_HYPEREDGE_INTERMEDIATE_NODE.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/12_HYPEREDGE_INTERMEDIATE_NODE.md)**, **[13_DANGLING_GHOST_STUB_NODES.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/13_DANGLING_GHOST_STUB_NODES.md)**, **[14_SELF_LOOP_RELATIONSHIP.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/14_SELF_LOOP_RELATIONSHIP.md)**, **[15_CROSS_CUTTING_ANALYSIS.md](file:///mnt/storage/projects/rust/server/doorknob/docs/RESEARCH/schemas/cypher/15_CROSS_CUTTING_ANALYSIS.md)**

Ladybug traversal claims are qualified against [official MATCH documentation](https://docs.ladybugdb.com/cypher/query-clauses/match/), checked 2026-10-04. Engine-version validation remains required.

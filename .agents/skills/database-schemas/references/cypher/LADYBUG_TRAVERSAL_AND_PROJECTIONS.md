# Ladybug traversal and analytical projections

Read when writing recursive queries or running graph algorithms. Define the graph each query analyzes before selecting its syntax.

## Bound traversal and choose path semantics

Ladybug defaults to WALK semantics, allowing repeated nodes and relationships. TRAIL prevents repeated relationships within the recursive expansion; nodes may recur. ACYCLIC restricts repeated intermediate nodes, but the documented recursive mode does not include the source and destination in the same way as whole-path `is_acyclic(p)`.

```cypher
-- Bounded expansion; distinct relationships can revisit a node.
MATCH p=(a:Method)-[:Calls* TRAIL 1..3]->(b:Method)
WHERE a.symbol=$symbol
RETURN b.symbol;

-- Require acyclicity of the entire named path as well.
MATCH p=(a:Method)-[:Calls* ACYCLIC 1..3]->(b:Method)
WHERE a.symbol=$symbol AND is_acyclic(p)
RETURN b.symbol;
```

These shapes were executed in the [verified recipes](LADYBUG_VERIFIED_RECIPES.md). Test expected paths on a cycle and a self-loop: a syntax check alone does not establish that the mode expresses the requested semantics. Whole-path acyclicity deliberately excludes recursive cycles, so it cannot serve a query whose purpose is finding recursion.

Specify a finite maximum from the workload. Current documentation gives 30 as the configured default when omitted; this is not a workload safety guarantee. Bound result volume and execution resources too. DISTINCT on destinations changes result semantics and does not by itself bound the expansion cost.

For recursive filters, verify the target release's `(relationship, node | WHERE ...)` syntax and supported predicate combinations. Apply tenant/scope conditions to endpoints and intermediate nodes. Project only needed path properties when returning paths; projecting an entire path can carry every intermediate node and relationship payload.

## Define the analytical graph

Record selected node/relationship tables, node filters, relationship filters, direction, parallel-edge policy, self-loop policy, weights, and result identity mapping. Validate the projected node/edge counts and a small graph with known results.

| Modeling choice | Projection decision |
| --- | --- |
| Unresolved stubs | Usually exclude unresolved entities and incident edges; explicitly retain them when incomplete/external entities are part of the analytical question. |
| Reified facts | Retain fact nodes when their participation matters, or derive direct endpoint-to-endpoint edges before excluding them. Simply removing fact nodes loses the only connecting paths. |
| Multiple facts per endpoint pair | Choose whether to retain, deduplicate, count, or aggregate them; record what multiplicity means to the algorithm. |
| Self-loops | Decide whether they represent meaningful recursion/self-transition or ingestion artifacts. Check the algorithm's counting convention rather than inferring it from two storage directions. |
| Weights | Define meaning, units, type, null policy, valid range, and aggregation. Confirm the chosen algorithm actually reads the selected property. |
| Bucket nodes used for hubs | Retain or contract them deliberately; extra hops and vertices can change reachability, distances, ranks, and community structure. |

For derived direct edges, define source-fact provenance, deterministic identity, refresh/deletion rules, direction, and aggregation. For example, multiple Employment facts might become one Person-to-Company edge with a period count, or remain separate edges if the algorithm's multigraph semantics require it. Do not silently replace two hops with one without agreeing what a hop means.

Keep the authoritative detailed graph and any derived analytical relationships distinguishable. Prevent queries from counting both original and derived connections accidentally. Map algorithm results back to declared PKs; internal IDs may be used within the supported execution scope, not as exported persistent identities.

For schemas, queries, or persisted results involving native K-Core, Louvain, PageRank, shortest paths, SCC, or WCC, read [algorithm contracts](LADYBUG_ALGORITHM_CONTRACTS.md). That reference owns procedure signatures, projection lifetime, result identity, and algorithm-specific acceptance fixtures. Verify the project's pinned runtime before invoking the documented shapes.

Complete when the projection preserves the intended domain connectivity and tests cover stubs, reified facts, parallel edges, loops, weights, and result-key mapping where applicable.

Provenance: research chapters 05, 11, 12, 14, and 15. [Official recursive MATCH syntax and semantics](https://docs.ladybugdb.com/cypher/query-clauses/match/).

# Ladybug native algorithm contracts

Read when a schema must support K-Core, Louvain, PageRank, shortest paths, SCC, or WCC, or when authoring their queries or storing their results. Apply [traversal and projections](LADYBUG_TRAVERSAL_AND_PROJECTIONS.md) for shared modelling decisions and [query files](../QUERY_FILES_AND_TOOLING.md) for packaging. This reference covers Ladybug; verify compatibility separately for historical Kùzu or another Cypher engine.

Documentation checked 2026-10-04. The native signatures below are documented shapes, not runtime verification of the project's pinned engine/extension. The existing [verified recipes](LADYBUG_VERIFIED_RECIPES.md) cover identity, ingestion, and traversal; they do not establish algorithm correctness.

## Establish the analytical contract

Before finalizing affected schema/query files, record:

| Required field | Decision |
| --- | --- |
| Question and population | What a vertex and a connection mean; selected tables, tenant, time/version, and eligibility filters. |
| Topology | Direction, parallel-edge aggregation/deduplication, self-loops, unresolved stubs, and treatment of reified facts. |
| Weights | Whether the specific API consumes a property; meaning, units, type, valid range, null/non-finite handling, and aggregation. Mark unused weights explicitly. |
| Execution | Exact engine/extension/client versions, procedure, explicit parameters, connection owner, consistency boundary, and resource limits. |
| Results | Declared node key plus table/type where keys are table-local; output types, persistence owner, run identity, and refresh/invalidation rules. |
| Acceptance | Small graphs with known properties, tolerances for approximate results, and target-scale runtime/memory limits. |

The five extension algorithms require a selected graph, not predeclared `rank`, `group_id`, or `k_degree` columns. Add result tables/properties only when persistence is a requirement. Weighted shortest paths are the case here with an explicit relationship-weight property input.

## Projected graphs and connections

Install/load `ALGO` using the pinned release's supported extension mechanism. The five extension procedures operate on a named projected graph:

```cypher
CALL PROJECT_GRAPH('method_graph', ['Method'], ['Calls']);
```

Filtered projections accept maps from table names to predicate strings, using `n` for nodes and `r` for relationships. Each predicate may reference only its corresponding table; cross-table predicates are unsupported. Projections select existing topology, so create derived direct relationships separately when contracting reified facts or aggregating duplicates.

Projections belong to a connection, survive until dropped or that connection closes, and scan data when the algorithm runs rather than materializing a snapshot at creation. Create, execute, and drop on the same connection; a pooled async API may select another connection. Base and projected graphs are directed, with algorithm-specific undirected interpretation. [Official projection contract](https://docs.ladybugdb.com/extensions/algo/)

For schema design, ensure eligibility can be expressed using available properties. A predicate depending on another table may require a maintained derived property or analytical table; define its refresh ownership. For reproducibility, use a verified transaction/snapshot boundary or coordinate writes for the analysis window. A projection name is not a data-version identifier. Record the actual input version separately.

## Algorithm inputs and outputs

Use these documented default calls as starting shapes; set parameters deliberately for the workload. Aliases are optional conveniences, not separate algorithms.

| Algorithm | Documented call and result | Schema implications |
| --- | --- | --- |
| [K-Core](https://docs.ladybugdb.com/extensions/algo/kcore/) | `CALL k_core_decomposition('method_graph') RETURN node, k_degree` (`kcore`) | No required weight property or input `k`. The result assigns core degree per node. Define what an edge contributes to degree; verify directed-edge interpretation, duplicates, and loops on the selected release. |
| [Louvain](https://docs.ladybugdb.com/extensions/algo/louvain/) | `CALL louvain('method_graph', maxPhases := 20, maxIterations := 20) RETURN node, louvain_id` | Treats edges as undirected. No weight-property argument is documented. Choose relationships that represent the intended community structure; a stored `weight` is not evidence it is consumed. |
| [PageRank](https://docs.ladybugdb.com/extensions/algo/pagerank/) | `CALL page_rank('method_graph', dampingFactor := 0.85, maxIterations := 20, tolerance := 0.0000001, normalizeInitial := true) RETURN node, rank` (`pr`) | Rank flows through outgoing edges. No weight-property argument is documented. Define edge direction from the question, e.g. caller-to-callee and callee-to-caller answer different importance questions. |
| [SCC](https://docs.ladybugdb.com/extensions/algo/scc/) | `CALL strongly_connected_components('method_graph', maxIterations := 100) RETURN node, group_id` (`scc`); alternatively `CALL strongly_connected_components_kosaraju('method_graph') RETURN node, group_id` (`scc_ko`) | Directed mutual reachability. The parallel coloring and single-threaded Kosaraju implementations differ operationally; the docs recommend considering Kosaraju for sparse or high-diameter graphs. |
| [WCC](https://docs.ladybugdb.com/extensions/algo/wcc/) | `CALL weakly_connected_components('method_graph', maxIterations := 100) RETURN node, group_id` (`wcc`) | Ignores edge direction. A shared proxy can connect otherwise unrelated components. No weight property is required. |
| [Shortest paths](https://docs.ladybugdb.com/extensions/algo/path/) | Cypher `SHORTEST`, `ALL SHORTEST`, `WSHORTEST(property)`, or `ALL WSHORTEST(property)` | Native pattern matching; `ALGO` and `PROJECT_GRAPH` are not required. Specify the intended graph in the pattern and its filters. |

For SCC and WCC, documented `group_id` values derive from internal node offsets and cannot be selected from a node property. Persist membership through declared node keys and an analysis-run key. Treat group/community labels as run-scoped output, including Louvain labels; comparing raw labels across runs does not establish unchanged communities.

A singleton SCC alone does not establish a cycle: an isolated node is also strongly connected to itself by the usual zero-length reachability convention. If reporting recursion, require a component with multiple vertices or a verified self-loop on its singleton member.

The K-Core page does not fully specify degree conventions for directed multigraphs. The PageRank and Louvain pages do not establish every loop/duplicate or weighted variant. Resolve these cases with target-runtime fixtures; keep unsupported behavior explicitly unverified. Filtering out unwanted edges is an explicit topology choice; assigning zero weights is not a general way to exclude them.

## Shortest-path weight and hop contracts

Illustrative content for a `.cypher` query file, assuming `Road.km` exists:

```cypher
MATCH (a:City {id:$source})-[p:Road* WSHORTEST(km) 1..20]->(b:City {id:$target})
RETURN b.id AS destination, cost(p) AS total_km;
```

The [MATCH documentation](https://docs.ladybugdb.com/cypher/query-clauses/match/#shortest-path) requires the shortest-path lower bound to be 1 and demonstrates a `DOUBLE` relationship weight. Use a finite upper bound from the domain. One shortest path and all tied shortest paths have different output cardinality; account for parallel relationships in tied-path results.

Before accepting a weighted schema, test supported numeric types and engine behavior for null, zero, negative, NaN, and infinite values. The linked algorithm pages do not establish all those cases. Enforce the application's admitted range during ingestion; for distance-like costs, document the intended nonnegative/positive domain explicitly rather than silently coercing invalid data. Define compatible units and types across every selected relationship table.

For reified facts, specify whether an intermediate node counts as a real hop. A derived edge can preserve a business connection while changing hop counts or costs, so record the transformation. Shortest-path queries do not inherit an extension projection's filters: apply their own tenant, eligibility, and intermediate-node constraints with verified target syntax.

## Acceptance fixtures

These are required test designs for affected behavior, not claims that the tests have run. Store executable fixture/query statements in external `.cypher` files when implementing them.

| Fixture | Required assertion |
| --- | --- |
| Directed chain `A → B → C` plus isolated `D` | WCC groups A/B/C and leaves D separate; SCC returns four singleton memberships. Compare membership, not numeric group labels. |
| Directed cycle `A → B → C → A`, plus a one-way edge to D | A/B/C share an SCC; D is separate; WCC includes all four. Adding/removing a self-loop tests singleton recursion reporting separately. |
| Triangle, one leaf attached to it, and an isolate | Under the intended simple undirected K-Core interpretation, triangle core degrees are 2, leaf 1, isolate 0. Verify Ladybug's orientation convention before accepting this mapping. |
| PageRank: cycle A→B→C→A; then A→B, A→C, B→C, C→A and its edge-reversed copy | Use damping 0.85, normalization enabled, tolerance 1e-10, and an iteration cap of 1000. Cycle scores agree within 1e-8; asymmetric scores agree within 1e-8 with an independent PageRank calculation on each orientation. Increase the cap to check convergence. These fixtures have no dangling nodes; test sinks separately under the chosen convention. |
| Louvain: two four-node cliques A1–A4 and B1–B4, joined only by A4→B1; store each undirected pair once | With maxPhases=20 and maxIterations=20, compute modularity independently on the unweighted undirected graph. The two-clique partition has Q=11/26; require returned partition Q ≥ 11/26 − 1e-9 for this fixture. Compare memberships/modularity, not label numbers; investigate a failure without assuming a unique optimum. |
| Weighted edges A→B=2, B→C=3, A→C=9 | Weighted distance A→C is 5; unweighted shortest distance is one hop. Add a tied route to test one-path versus all-path results and duplicate-edge policy. |
| Stubs, shared proxies, reified facts, duplicate edges, and self-loops | Selected input population/connectivity matches the analytical contract; derived edges preserve intended connections; record algorithm-specific effects. |
| Same connection versus a second pooled connection; writes after projection creation | Confirm projection lifetime, input consistency boundary, and reproducible input-version recording; never rely on projection creation as snapshotting. |

Complete when all required contract fields are recorded, the selected APIs and asset loading execute on the pinned runtime, fixtures establish the intended semantics, persisted results use stable entity keys, and representative volume meets the declared limits. Report missing runtime, convergence, weight-edge-case, or performance evidence explicitly.

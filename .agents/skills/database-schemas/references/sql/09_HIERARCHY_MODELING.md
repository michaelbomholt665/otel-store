# Hierarchy modeling

Read for trees, ASTs, subtree moves, or inherited permissions. Apply alongside Steps 5 and 8 of the [SQL workflow](../sql.md). Start with the engine playbook's adjacency-list example and apply the tenant/tree scope required below; the PostgreSQL example itself is unscoped.

## Choose from traversal and mutation costs

| Model | Use when | Maintenance obligation |
| --- | --- | --- |
| Adjacency list: node plus parent FK | Moves/writes are frequent and recursive reads meet the workload | Validate cycles and tree scope; index parent traversal. |
| Closure table: ancestor, descendant, depth | Repeated deep ancestor/descendant reads justify extra writes/storage | Maintain all affected reachability rows transactionally on insert, move, and delete. |
| Materialized path alongside stable ID | Prefix/subtree queries dominate and path rewrites are affordable | Update every moved descendant's path; match index operators and collation to queries. |

For a deep tree with frequent moves, start by measuring adjacency traversal. Adopt closure/path materialization only if measured read gains justify the move cost. Preserve stable node IDs in every model. PostgreSQL offers [`ltree`](https://www.postgresql.org/docs/18/ltree.html) for indexed path operations; SQLite requires a defined encoding and compatible query/index rules.

## Preserve a tree under concurrent mutation

A self-FK proves parent existence, not acyclicity. A self-inequality CHECK rejects only one-node cycles. For a move, verify that the proposed parent is not in the moved node's subtree and belongs to the same tenant/tree.

Serialize mutations of each affected tree around the check and update. One PostgreSQL design locks a stable tree-owner row with `FOR UPDATE` before reading the topology in a subsequent statement at READ COMMITTED; every writer follows that protocol. Lock multiple tree owners in a consistent order for cross-tree work. With snapshot isolation stronger than READ COMMITTED, use a protocol that also detects stale snapshots, such as updating a tree version and retrying conflicts; an unchanged owner-row lock alone is insufficient. SQLite can acquire the write transaction with `BEGIN IMMEDIATE` before reading. Keep check and mutation in one transaction. Enforce the protocol through a controlled write path or database logic; a standalone preflight SELECT is insufficient. See [PostgreSQL isolation](https://www.postgresql.org/docs/18/transaction-iso.html) and [SQLite transactions](https://www.sqlite.org/lang_transaction.html).

Choose whether the structure permits multiple roots, an empty tree, and disconnected components. A partial root index proves at most one root. Exactly-one requires an existence invariant too, maintained across creation, deletion, and moves. A designated root reference must point within its own tree and agree with topology; it does not alone prove that every node is reachable.

## Maintain closure and paths

For a single-parent tree, a closure table typically uses `(tree_id, ancestor_id, descendant_id)` as PK, `depth >= 0`, and composite FKs from each endpoint to that tree's node key. Add a reverse index starting `(tree_id, descendant_id, ancestor_id)` and a depth-zero self-row for every node. FKs and uniqueness do not prove completeness or correct depths.

A move must remove old external-ancestor links, preserve internal subtree links, and insert links from new ancestors to every moved descendant with recalculated depth. Update adjacency and materialization atomically under the mutation protocol. A path move similarly rewrites all descendant paths. Scope these operations by tenant/tree; validate against recursive traversal after complex changes.

Closure storage is proportional to the sum of node depths (quadratic for a chain), and move work depends on affected ancestor/descendant combinations. Returning k descendants still costs at least O(k); closure queries are not constant-time operations. A DAG needs different semantics for multiple paths and depth, so this tree recipe must not be applied unchanged.

## Permission inheritance and verification

Define inheritance direction, deny/allow precedence, multiple grants, and revocation behavior separately from reachability. Authorization reads must see a consistent topology/grant version; define cache invalidation before using cached inherited permissions.

Test multi-node cycles, concurrent opposing moves, cross-tree parenting, root removal, subtree deletion, and inherited-grant revocation. Compare closure/path answers with adjacency traversal on deep and broad fixtures. Use cycle-safe traversal when inspecting untrusted existing data: PostgreSQL supports `CYCLE`; SQLite can use a visited-node representation or `UNION` over node identity alone. See [PostgreSQL recursive queries](https://www.postgresql.org/docs/18/queries-with.html) and [SQLite recursive queries](https://www.sqlite.org/lang_with.html). Finish when mutations preserve the chosen topology and authorization semantics with measured traversal/move costs.

Source extraction: hierarchy sections in `database/sql/03_DECLARED_IDENTITY.md`, `04_REFERENTIAL_FABRIC.md`, `06_DOMAIN_SEMANTICS.md`, and `07_STRUCTURAL_SHAPE.md`. Transaction protocols make the source's modeling choices actionable; they require workload-specific verification.

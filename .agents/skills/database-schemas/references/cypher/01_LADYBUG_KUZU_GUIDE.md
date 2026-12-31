# LadybugDB / Kùzu schema design playbook

Use with [the Cypher workflow](../cypher.md). Ladybug and historical Kùzu share a lineage, but capabilities, syntax, and storage details must be checked against the selected release. The specialist references are loaded by the workflow's task conditions.

## 1. Schema choices

| Requirement | Ladybug pattern | Qualification |
| --- | --- | --- |
| Node identity | Explicit single-column PRIMARY KEY | Verify supported PK types and driver conversions. |
| Local allocated identity | SERIAL | Rebuilds must preserve declared IDs when references depend on them. |
| Referrer-computable identity | Natural key or canonical encoded composite | Define normalization, nulls, component framing, and encoding evolution. |
| Many sources, at most one target per source | FROM A TO B, MANY_ONE | Does not require a target to exist. |
| At most one source per target | FROM A TO B, ONE_MANY | Does not require a source to exist. |
| At most one relationship in both directions | ONE_ONE | Does not prohibit a self-loop. |
| Parallel facts | MANY_MANY plus explicit fact identity | Deduplicate only facts that the domain considers identical. |
| Independently addressable or n-ary fact | Keyed intermediate node | Reuse its key on retries; enforce required participant links separately. |
| Bounded heterogeneous endpoint types | Enumerated FROM/TO pairs | Bulk import must select the pair; verify cardinality scope. |
| Missing target | Per-identity stub, or deferred staging | A native relationship cannot have a missing endpoint. |

## 2. Storage consequences

Node properties use columnar storage; relationship adjacency supports forward and backward traversal. PK lookup and bulk endpoint resolution are separate from adjacency traversal after nodes are bound. Measure each cost against the actual workload.

Historical Kùzu design documents describe node groups, CSR-aligned relationship property columns, forward/backward storage, and specialized storage for constrained multiplicities. These explain why narrow edges and batch loading can help. Exact group sizes, bytes per row, multi-pair overhead, growth-gap factors, and savings percentages are implementation details, not schema guarantees. Do not turn an old proposal into a current tuning instruction.

Declare multiplicity because the domain requires its bound. Any storage dividend is secondary and must be measured. Backward adjacency avoids creating a second business relationship merely to support reverse traversal; it does not make enumerating all neighbors constant time.

## 3. DDL and write patterns

These examples illustrate schema shapes. The exact executed fixtures and their limits are in [verified recipes](LADYBUG_VERIFIED_RECIPES.md).

```cypher
CREATE NODE TABLE Person(id STRING PRIMARY KEY);
CREATE NODE TABLE Company(id STRING PRIMARY KEY);
CREATE REL TABLE WorkedAt(
    FROM Person TO Company,
    stint STRING,
    role STRING
);

CREATE NODE TABLE Employment(id STRING PRIMARY KEY);
CREATE REL TABLE EmpPerson(FROM Employment TO Person, MANY_ONE);
CREATE REL TABLE EmpCompany(FROM Employment TO Company, MANY_ONE);
```

Choose either a rich relationship or a reified fact for the authoritative representation according to the design. If both are stored for analytics, define derivation and refresh rules to prevent double counting.

```cypher
CREATE NODE TABLE Method(
    symbol STRING PRIMARY KEY,
    file_path STRING,
    resolved BOOLEAN DEFAULT false,
    external BOOLEAN DEFAULT false
);
CREATE REL TABLE Calls(FROM Method TO Method, site STRING);

-- Reference arrival creates a stub only when the target is absent.
MATCH (caller:Method {symbol:$caller})
MERGE (callee:Method {symbol:$callee})
MERGE (caller)-[:Calls {site:$site}]->(callee);

-- Authoritative definition arrival hydrates the same node.
MERGE (m:Method {symbol:$symbol})
ON CREATE SET m.resolved=true, m.file_path=$path
ON MATCH SET m.resolved=true, m.file_path=$path;
```

The caller must exist; an absent caller yields no write and must be reported. `site` is stable occurrence identity within the chosen snapshot or lifecycle, not automatically a mutable line number. See [incremental ingestion](LADYBUG_INCREMENTAL_INGESTION.md) for removal, ambiguity, and cleanup.

For large initial loads, use the target version's supported COPY path, nodes before relationships. Incremental data requires a replay policy rather than repeating COPY blindly. For a multi-pair table, the import shape is:

```cypher
-- Assumes Doc, Person, and Method tables exist.
CREATE REL TABLE Mentions(FROM Doc TO Person, FROM Doc TO Method);
COPY Mentions FROM 'doc_method.parquet' (from='Doc', to='Method');
```

Validate input endpoint columns and supported syntax with representative files. For Arrow/DataFrame ingestion, confirm the binding's supported object registration and lifetime. Treat external attached storage separately from copying rows into native tables: validate its supported types, constraints, mutation behavior, and lifetime before adopting attachment examples.

## 4. Access paths and integrity

Confirm index capabilities on the exact release. Current [index documentation](https://docs.ladybugdb.com/cypher/indexes/) describes default hash PK indexes, manual HASH/ART PK indexes, and automatic zone maps. Those capabilities do not imply general secondary uniqueness.

For non-PK lookups, inspect EXPLAIN/PROFILE. Sorting imported columns can improve zone-map pruning when the data distribution permits it. A lookup-node model can turn a property search into a PK lookup followed by adjacency expansion; the latter still costs work proportional to matching neighbors and can create a high-degree hub. A compact surrogate with an unindexed semantic property does not solve semantic lookup by itself.

Use the [identity contract](LADYBUG_IDENTITY_CONTRACTS.md) for composite encoding and collisions. Use the [relationship contract](LADYBUG_RELATIONSHIP_IDENTITY.md) for fact identity and concurrent deduplication; pre-bound MERGE is a sequential write pattern, not a universal concurrency guarantee.

Plain DELETE rejects connected nodes. Use DETACH DELETE only when the lifecycle explicitly authorizes removing every incident relationship. For shared entities, retain/demote them or remove only owned relationships; safe stub cleanup checks both directions.

Import error handling depends on format, error class, and version. The [ingestion reference](LADYBUG_INCREMENTAL_INGESTION.md) owns the error matrix, warnings, and replay checks. Recursive queries and analytics use the [traversal/projection reference](LADYBUG_TRAVERSAL_AND_PROJECTIONS.md).

## 5. Provenance

Adapted from `database/cypher/guide/01_LADYBUG_KUZU_GUIDE.md` and research chapters 04–17, with current qualifications and separate execution evidence. The source corpus remains unchanged. [Official table definitions](https://docs.ladybugdb.com/cypher/data-definition/create-table/), [imports](https://docs.ladybugdb.com/import/), and [MATCH](https://docs.ladybugdb.com/cypher/query-clauses/match/) provide the current capability reference; the selected project version remains authoritative for execution.

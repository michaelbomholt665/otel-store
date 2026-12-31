# Ladybug verified recipes and capability checks

Read before adapting bundled Cypher examples into executable artifacts. Verification is scoped to an engine version, binding, fixture, and assertion; it does not certify every example in this skill.

## Recorded execution

On 2026-10-04, `ladybug==0.21.2` through its Python binding passed the checks in [scripts/verify_ladybug_recipes.py](../../scripts/verify_ladybug_recipes.py), using isolated in-memory databases, a 64 MiB buffer pool, two execution threads, and sequential writes.

| Fixture | Observed result |
| --- | --- |
| Repeated employment periods | Two immutable stint IDs produce two relationships; retrying one stint updates its role without adding another relationship. |
| MANY_ONE | A fact with no participant is permitted; assigning a second participant to the same source is rejected. |
| Node integrity | Duplicate PK insertion and plain deletion of a connected node are rejected. |
| Stub lifecycle | Reference replay, hydration, demotion, and rehydration preserve one incoming reference. |
| Stub cleanup | An edgeless stub is deleted; an unresolved node with only an outgoing relationship is retained. |
| Recursive queries | Bounded TRAIL and recursive ACYCLIC plus whole-path `is_acyclic(p)` execute on a graph containing a self-loop. |

The script provides complete table definitions, fixture data, statements, and assertions. To reproduce in a disposable environment:

```sh
uv venv /tmp/ladybug-recipes
uv pip install --python /tmp/ladybug-recipes/bin/python 'ladybug==0.21.2'
/tmp/ladybug-recipes/bin/python scripts/verify_ladybug_recipes.py
```

Run the final command from this skill's directory. For a project using another version, install that exact version and record its result separately. The script creates no persistent database and uses no production data.

## Checks still owned by the target project

| Feature used by the change | Required evidence |
| --- | --- |
| Key types and encodings | PK acceptance, driver round trips, boundary values, normalization agreement, collision handling. |
| Concurrent idempotence | Supported writer topology, transactional conflict/retry behavior, and no duplicate business facts under concurrent attempts. |
| COPY / LOAD | Real input format, endpoint column mapping, cross-batch replay, error classes, warnings, and committed state after failure. |
| Multi-pair relationships | Accepted DDL, explicit pair selection on import, and intended cardinality scope. |
| Recursive semantics | Expected path/result sets, endpoint and intermediate tenant isolation, execution/resource bounds. |
| Projections and algorithms | Installed extension/version, supported signatures, known-result fixtures, direction/weights/loop/duplicate policies. |
| Migrations and snapshots | Data-bearing upgrade, full-schema creation, catalog equivalence, rollback or forward recovery. |
| Attached Arrow/Parquet/DuckDB storage | Actual supported attachment syntax, lifetime, mutation permissions, identity, and constraint behavior. |

These checks are not covered by the recorded sequential recipe run. Other guide code blocks are illustrative until executed on the selected target. In particular, reconstructed research DDL and historical Kùzu storage-design proposals are not proof of current Ladybug behavior.

Treat storage byte estimates, node-group sizes, and gap-allocation factors as version-dependent investigation inputs. Index support and PK support must be checked separately from general property-type availability. Current [index documentation](https://docs.ladybugdb.com/cypher/indexes/) describes manual HASH/ART primary-key index creation and a default-index switch; do not infer secondary uniqueness or `offset == PK` from those features.

Provenance: research chapter 17, especially its open uncertainties, plus the accompanying executable fixture. The original research documents remain unchanged.

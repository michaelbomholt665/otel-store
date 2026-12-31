# System map record templates

Use these layouts when creating records. Replace placeholders and retain stable IDs. The [diagram contract](diagram-contract.md) owns paths, meaning, and update rules. Empty maps should say which scope is uninspected; create view records only when there is a supported view to record.

## System index — index.md

```markdown
# System map

- Element registry: [elements](elements.md)
- Coverage: <mapped scope; uninspected scope>

| View ID / link | Scope / question answered | Current or target | Revision | Parent / counterpart |
| --- | --- | --- | --- | --- |
| <record link> | <scope and purpose> | <state> | <revision> | <links or none> |

## Pending map impacts

| Source change / evidence | Affected views / elements | Missing check or decision | Next owner / plan impact |
| --- | --- | --- | --- |
| <link or none> | <IDs> | <exact gap> | <task/workflow and link> |
```

## Element registry — elements.md

```markdown
# Architectural elements

| Stable ID | Name / responsibility | Kind / parent ID | Logical entity ID | Code paths | View records | Active / retired |
| --- | --- | --- | --- | --- | --- | --- |
| <unique ID> | <meaning> | <system/container/component/store/actor/external/deployment-node/instance; parent> | <registered logical ID for an instance; otherwise n/a> | <verified paths, not implemented, unknown, or n/a> | <links> | <state; replacement if retired> |
```

## View record — inside diagram source or Markdown-only view

For system drawings, prefix every line of the record below with the native comment marker and put it
near the start of the `.puml` / `.mmd` source. Omit the diagram-source field: this file owns the drawing.
Condense evidence to supported claims, decision links and remaining gaps; link shared validation results.
Keep revision history and consumer dispositions. Do not reproduce a render log in every source.
For a table-only view, keep this record as Markdown without a companion drawing.

Visible infoboard fields: `<view ID> | <current/target> | r<revision>`, `Purpose: <question>`,
`Edges: <meaning>`, `Limits: <important unknowns or intermediate-scope distinction>`.
Use a PlantUML legend, Mermaid flowchart annotation node, sequence note or state note.
Merge existing legends with the infoboard so one annotation explains each view.

Populate `tags` using the contract's retrieval-tag guidance; the empty list below is a placeholder, not a default classification.

```markdown
---
tags: []
---

# <View title>

- View ID / revision: <stable ID / integer>
- State / scope: <current or target; global/system/container/component>
- Purpose: <one concrete question answered>
- Authority: <descriptive current / normative target / illustrative target; rule or decision link; omissions>
- Parent / children / related views / counterpart: <relative links; none where absent>
- Elements: <registry links/IDs; alias mapping where source aliases differ>
- Edge semantics: <direction and meaning; runtime/import/data/event distinctions>
- State legend: <verified, partial, unverified, proposed, unknown; as applicable>
- Baseline: <code revision or working-tree scope; target decision IDs/revisions>

## Evidence and limitations

| Element / relationship | Implementation state or agreed intent | Evidence / decision | Gap / follow-up |
| --- | --- | --- | --- |
| <IDs> | <supported claim> | <code/check result or final decision link> | <unknown portions; owner or none> |

- Validation: <identity/link/scope/semantic/evidence/placeholder results; actual tool commands and outcomes; distinguish unavailable optional tools from required checks still pending>
- Maintenance status: <complete or pending; exact blocking checks/work>
- Target departures: <temporary/permanent/undecided; decision and follow-up owner, or none>
- Consuming plans: <links, or none known; inspect for new consumers when changing>
- Consumer reconciliation: <resolved, pending, or none; impact links with owner and exact next action>

## Change history

| Revision / date | Change and rationale | Evidence / decision | Affected plans / map impacts |
| --- | --- | --- | --- |
| <revision/date> | <old → new relationships or evidence> | <links> | <links or none> |
```

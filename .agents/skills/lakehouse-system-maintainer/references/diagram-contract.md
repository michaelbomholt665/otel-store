# Shared system diagram contract

## Authority and state

`docs/rules/system/` holds the maintained system map. Location under `docs/rules/` does not make every pictured relationship a rule. Current views are descriptive evidence; target views express agreed direction. Only an explicitly normative contract with a decision/rule source governs implementation. Mark feature diagrams normative or illustrative; identify the relationship semantics and, for illustrative views, what they omit or do not guarantee. Resolve diagram/prose/rule conflicts through the owning decision workflow before affected work proceeds.

Current means implemented at the recorded code baseline, not necessarily deployed. Target means agreed final architecture, not delivered functionality. Feature diagrams describe a scoped change or intermediate state between them. Label proposed, partial, unverified, and unknown elements/edges explicitly using text or a legend, rather than color alone. Planned connections must never appear operational in current views.

## Locations and navigation

Use this layout, creating only views justified by the scope:

```text
docs/rules/system/
  index.md
  elements.md
  global/current/<view-id>.puml or .mmd
  global/target/<view-id>.puml or .mmd
  systems/<system-id>/current/<view-id>.puml or .mmd
  systems/<system-id>/target/<view-id>.puml or .mmd
```

Each diagram source is its authoritative view record: use native comments (`'` for PlantUML,
`%%` for Mermaid) for the record metadata, navigation, evidence, consumer reconciliation and change history.
Do not create a companion Markdown record. A small visible infoboard summarizes the purpose, view ID,
revision, current/target state, edge meaning and important limitations. Its values are a projection of the
commented record; update and check both together. Infoboards are annotations, not registered architecture entities.
Retain a Markdown-only view when prose or a table answers the question better than a drawing.
Keep shared validation commands/results in `validation.md`; sources link to that evidence rather than copying logs.
Do not persist SVG/PNG exports unless explicitly requested; use temporary rendering output for validation.
Feature diagrams may remain inline in their owning document; standalone feature sources identify that owner.
Global is a scope, not a third implementation state. Use C4 context, container, and component views as needed; finer component views stay under their owning system. Link to children instead of embedding their internals into parent views.

Keep `index.md` compact: global entry points, system/view paths, scope and purpose, current/target state, revision, and unresolved map impacts. Each view record links its parent, children, related views, and current/target counterpart when present. Load the index and relevant records only. Shared visible IDs provide correlation in image exports; relative Markdown links in records provide navigation.

Feature sources belong inline in their owning document or under `docs/tasks/design/{design_name}/{numbered-task}/diagrams/` and `docs/tasks/plan/{design_name}/{numbered-task}/diagrams/`. Preserve existing feature-level paths for older artifacts. Their owner records purpose, view/element IDs, normative/illustrative status, consumed map revisions, and relation to current and target state. Each diagram has one owner; other artifacts link to it rather than maintaining identical copies.

## Identity and revisions

`elements.md` registers repository-unique architecture IDs, such as `sys_billing` and `cmp_billing_ledger`, with scope/parent, responsibility, code paths when known, and view links. Reuse the same ID for the same entity across all states and views. Reserve new IDs before use, checking existing and retired entries; retain retired IDs as tombstones. Reconcile concurrent allocations before publishing. Task IDs remain qualified by their plan path; architecture IDs do not replace them.

Registry IDs identify architectural entities, including actors, stores, deployment nodes, and separately depicted instances. Diagram-local action, decision, and lifecycle-state IDs need no registry entry. Reuse an entity’s registry ID as its source alias where syntax permits; otherwise record the alias-to-ID mapping in the owner. Display architectural IDs in labels or a keyed legend so exported images retain correlation. For deployment instances, register a distinct instance ID and its logical entity ID; a deployment node is placement, not a replacement identity for the hosted entity.

Views have distinct stable IDs (including scope/state), paths, and monotonic revisions. Preserve IDs when labels change. Register and update references for relocations. Increment a view revision when its content, evidence baseline, or semantics change. Consumers record the exact view ID/revision and execution-relevant assumptions they consumed. A later revision triggers impact assessment, not automatic adoption. Retain decision/change history with old/new revision references so earlier consumption remains interpretable.

## Retrieval tags

Store `tags` as a YAML list of strings in each source's native-commented YAML frontmatter (or a prose-only record's frontmatter); feature diagrams use their owning document's metadata. Tags describe substantive topics for discovery across files or a future database. Keep a small, deduplicated set of lowercase kebab-case terms. Reuse terms from relevant existing records before introducing a new spelling; tag what the view actually explains, not every technology or entity it mentions.

Use concern labels such as `import-boundaries`, `data-ownership`, `async-processing`, `failure-recovery`, or `deployment-topology`, and domain labels such as `billing` when useful. These are examples, not mandatory tags. An authoring reference can use `diagram-authoring`, `system-architecture`, `c4`, `plantuml`, and `mermaid`; generated views select their own topics instead of inheriting reference tags.

Keep identity, current/target state, scope, authority, revision, and trace relationships in their dedicated fields. Tags help find candidate records; they do not establish dependencies, permissions, or evidence and cannot replace IDs or links. Review tags when a view's purpose changes and remove stale topics. This convention does not prescribe a database schema or indexing technology.

## Diagram selection

Create a diagram only when it answers a named question more clearly than concise prose or a table. Reuse a suitable existing view. Feature work need not produce a fixed C4 set.

| Question / trigger | Template / tool | Usual stage |
| --- | --- | --- |
| External actors or system boundaries change | [System context](../assets/diagrams/plantuml/TEMPLATE.system-context.puml) / PlantUML | Design |
| Service/container connections change | [Architecture container](../assets/diagrams/plantuml/TEMPLATE.architecture-container.puml) / PlantUML | Design |
| Ownership or storage access needs clarification | [Data ownership](../assets/diagrams/plantuml/TEMPLATE.data-ownership-boundary.puml) / PlantUML | Design |
| Deployment/network placement affects correctness | [Deployment topology](../assets/diagrams/plantuml/TEMPLATE.deployment-topology.puml) / PlantUML | Design |
| Component responsibilities or integration boundaries are difficult to follow | [Component topology](../assets/diagrams/plantuml/TEMPLATE.component-topology.puml) / PlantUML | Design or planning |
| Source import permissions, prohibitions, or composition exceptions need clarification | [Source dependencies](../assets/diagrams/plantuml/TEMPLATE.source-dependency-boundary.puml) / PlantUML | Design or planning |
| Untrusted input, protected material, or public disclosure crosses a boundary | [Trust-boundary data flow](../assets/diagrams/plantuml/TEMPLATE.trust-boundary-data-flow.puml) / PlantUML | Design |
| Overlapping requests, cancellation, shutdown, or resource release can race | [Concurrent resource lifecycle](../assets/diagrams/mermaid/TEMPLATE.concurrent-resource-lifecycle.mmd) / Mermaid | Design or planning |
| Call order, cross-system handoffs, or transaction boundaries matter | [Primary runtime](../assets/diagrams/mermaid/TEMPLATE.primary-runtime-workflow.mmd) or [cross-backend sequence](../assets/diagrams/mermaid/TEMPLATE.cross-backend-sequence.mmd) / Mermaid | Design; local detail in planning |
| Queues, scheduling, concurrency, or async handoffs matter | Background workflow: [vertical](../assets/diagrams/mermaid/TEMPLATE.background-async-workflow.mmd) or [horizontal](../assets/diagrams/mermaid/TEMPLATE.background-async-workflow-horizontal.mmd) / Mermaid | Design or planning |
| Retry, rollback, compensation, or terminal outcomes branch | [Failure recovery](../assets/diagrams/mermaid/TEMPLATE.failure-recovery-flow.mmd) / Mermaid | Planning; shared policy in design |
| Valid actions depend on lifecycle state | [State transition](../assets/diagrams/mermaid/TEMPLATE.state-transition.mmd) / Mermaid | Design for shared contracts; planning for local behavior |

Structural diagrams use PlantUML; temporal diagrams use Mermaid. Keep each view at one declared scope with direct collaborators as external boundaries. Separate import permission, runtime calls, ownership, and events when their arrows would be ambiguous; always define edge direction and meaning. Runtime connectivity does not imply permission to import. Establish storage ownership from code responsibilities or explicit decisions, independently of access paths. Depict observed direct and mediated access, including cross-owner access; mark a policy violation only against an identified rule and record its disposition. Access alone does not establish ownership. Carry enforceable import/ownership rules into plan obligations with explicit allowed/prohibited dependencies and suitable checks.

Use the linked templates as examples, replacing their entities, ownership, and transports with repository evidence or decisions. This contract owns selection, identity, scope, storage, and semantics. When adjusting layout or diagnosing rendering, read only the relevant [PlantUML](../assets/diagrams/diagram-authoring-reference.md#plantuml) or [Mermaid](../assets/diagrams/diagram-authoring-reference.md#mermaid) guidance. Split crowded views at natural boundaries.

## Workflow handoffs

- **Project rules:** Consume the completed rules handoff, accepted concern ADRs, affected rule paths, and the named questions diagrams should answer. Project-rules owns project policy decisions. Publish initial target views in a subsequent session; code/check evidence is required for current views. Return unresolved policy choices to project-rules and keep unrelated supported mapping moving.
- **Design:** Read this contract and the system index when present; inspect only relevant current/target views. Record consumed revisions and scoped changes, including temporary departures. Missing maps are an explicit evidence gap, not permission to invent architecture or a requirement to map the whole repository. Invoke `$lakehouse-system-maintainer` for a needed baseline or to publish settled target decisions. Design owns those decisions.
- **Planning:** Invoke `$lakehouse-system-maintainer` when the selected work needs a missing or stale current baseline, supplying the exact scope and code evidence. Preserve focused-repair reading boundaries. Carry architectural IDs, consumed revisions, boundary obligations, and necessary diagrams into self-contained component plans. Add local views when useful. Required execution diagrams live inline or in plan-owned files, so implementation need not open design documents. List relevant map records as project-rule context and provenance, with read conditions. Record map publication work and affected views in an owning task; retain appropriate code/integration checks separately.
- **Implementation:** Read required plan-local diagrams with the task. Compare relevant recorded map revisions through the index/record metadata; load changed views only when needed to assess impact, then repair stale plan contracts before affected execution. This is scoped project-rule context, not permission for broader brief/design lookup. After verified changes to depicted structure/behavior, invoke `$lakehouse-system-maintainer` with code baseline, affected IDs, plan/task links, actual check evidence, and remaining partial states. Do this for new systems and updates alike, including verified partial deliveries. At interruption preserve pending maintenance in the plan index/session checkpoint; at handoff report it separately from code and review status.

Map changes and feature-diagram changes participate in the existing plan change-propagation process. Record the affected producer/consumers, repair assumptions and checks, and revalidate invalidated evidence. Keep independent work moving while affected work is blocked. A diagram is never a substitute for an actionable execution contract or passing verification.

---
name: system-maintainer
description: Use when a workflow needs a missing or stale system baseline, publishes settled architecture decisions, or updates current system maps after verified implementation.
---

# System Maintainer

Maintain navigable, evidence-backed system views. Diagram sources own their records and visible infoboards;
retain Markdown-only views where a drawing adds no value. Do not create companion records or unrequested exports. Current views describe implemented behavior; target views describe agreed architectural direction. Global views provide entry points into smaller views. This skill records architecture and its implementation state; project rules own project-level policy decisions and feature designs own feature architecture decisions.

Read the [diagram contract](references/diagram-contract.md) before selecting or changing views. Read the [record templates](references/record-templates.md) when creating an index, element registry, or view record. Select only the needed example through the contract’s [diagram-selection table](references/diagram-contract.md#diagram-selection). Consult the tool-specific rendering reference linked there when adjusting layout or diagnosing rendering.

## 1. Locate the affected map

Read applicable project rules and `docs/rules/system/index.md`, then only relevant view records and their parent/directly related views. Start from the supplied feature, plan, change, or system scope. Record the requested operation: establish a baseline, update current state, or publish an agreed target decision.

For initial maps after a project-rules interview, read its handoff in `docs/rules/index.md` and the linked accepted rules and concern ADRs under `docs/rules/adr/`. Publish target views for those settled choices; establish current views only from inspected implementation evidence. Read Q&A records only when the decision source leaves a relevant ambiguity, preserving their historical answers.

If the map is absent, create its index and element registry using the templates. Inspect repository entry points, packages, imports, configuration, callers, and checks to establish only the requested scope. Mark uninspected areas unknown; a partial map is acceptable. Create target views only where explicit decisions exist. For missing project policy decisions, record them as open policy decisions; record missing feature architecture decisions separately. Continue independently supported current-state mapping.

Done when the affected scope, existing evidence, and missing decisions are identified without loading unrelated system internals.

## 2. Establish state and authority

For current updates, inspect changed code, callers, imports, wiring, and relevant observed checks from the implementation handoff. Verify the baseline still matches the evidence. Separate implemented and verified relationships from partial, unverified, absent, or unknown ones. A task marked complete is not sufficient evidence. Code evidence does not establish production deployment; deployment claims require deployment evidence.

For target updates, require an accepted decision record with its scope and rationale, consistent with applicable project rules. Feature implementation alone does not authorize changing the target. Record feature architecture conflicts as unresolved decisions. When a project policy decision is missing or an established project rule may need revision, document the affected scope, rule, and decision evidence; preserve existing rules while the choice remains unresolved.

Identify affected element IDs, views, parent relationships, and consuming plans. Distinguish runtime calls, source imports, data access/ownership, and events. Record temporary departures from the target with their disposition and follow-up owner.

Done when every proposed relationship has evidence or an explicit uncertainty, and every target change has a settled decision source.

## 3. Update the smallest useful views

Apply the contract's identity, storage, and diagram-selection rules. Reuse registered element IDs across current, target, and feature views. Split at system/container/component boundaries and connect views through their records. Update a parent/global view only when its depicted boundary, element, connection, or navigation changes.

For current updates, reflect verified delivered portions even when the feature is incomplete. Label remaining partial/unverified work explicitly. Update affected feature-owned diagrams when required for consistency, preserving their intended-change meaning. Keep target views separate and unchanged unless step 2 established a target decision.

Increment changed view revisions, preserve stable paths, and record sources, limitations, and change rationale. Update the registry, index, and affected reverse links together. For maps referenced by active plans, add the change and affected plan links to their plan-index impact records. Document carried-contract impacts for affected plans; a map revision cannot silently rewrite an active task.

Done when affected views and navigation agree, partial states are visible, and every consumer impact has a recorded disposition or an open impact entry with an owner and exact next action. Open impacts remain pending through step 4.

## 4. Verify and report

Check unique view/element identities, resolving links, parent/child scope consistency, edge semantics, and current/target separation. Compare depicted relationships with the code/checks or decision records supporting them. Verify copied template examples have been replaced with actual entities and relationships.

For changed sources, run the repository’s available local syntax checker or renderer and inspect readability when rendered output is available. A failed check blocks completion. An unavailable tool is a recorded limitation unless project rules require that check; a required but unavailable check leaves maintenance pending. Use temporary rendering output; retain exports only when explicitly requested and keep those exports fresh. Rendering validates presentation, not architectural truth.

Save evidence and validation results in the view records. Link the result from the invoking handoff when present; for standalone maintenance, use the system index as the handoff. Report updated view IDs/revisions, coverage, target departures, pending impacts, and exact next actions.

Done when every identity, link, scope, semantic, evidence, and placeholder check above passes, applicable tool/project checks pass, and the saved index, records, sources, exports, and handoff agree. Explicitly bounded unknown or unverified areas may remain if they are labeled and excluded from verified claims. Report map maintenance and consumer reconciliation separately: a checked map may be complete while tracked consumer work remains pending; affected execution resumes only under the plan coordination contract. Preserve implementation-review as a separate outcome.

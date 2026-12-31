# Diagram assets

Choose an example through the [diagram-selection table](../../references/diagram-contract.md#diagram-selection), which links directly to each structural and temporal template. The shared contract governs selection, identity, scope, storage, and semantics.

When adjusting layout or diagnosing rendering, read the relevant tool guidance:

- [PlantUML](diagram-authoring-reference.md#plantuml)
- [Mermaid](diagram-authoring-reference.md#mermaid)

Keep each system view record inside its diagram source, with a visible infoboard and native-commented evidence.
Do not create companion Markdown or persist unrequested exports. Record generated views using the [record templates](../../references/record-templates.md).

## Specialized boundary and lifecycle examples

- [Source dependency boundaries](plantuml/TEMPLATE.source-dependency-boundary.puml): import permissions,
  prohibitions, and composition exceptions; arrows are source references.
- [Trust-boundary data flow](plantuml/TEMPLATE.trust-boundary-data-flow.puml): validation, protected references,
  sanitization, and approved public projection; arrows are data transfers.
- [Concurrent resource lifecycle](mermaid/TEMPLATE.concurrent-resource-lifecycle.mmd): overlapping work,
  cancellation, late completion, and owned-resource release; arrows are calls or lifecycle notifications.

Use the selection table above to choose a template; these examples do not establish project architecture.

---
id: LAKEHOUSE-DIAGRAM-AUTHORING-REFERENCE
title: "Diagram Rendering Reference"
doc_type: reference
status: active
owner: lakehouse-system-maintainer
created_at: "2026-03-09"
updated_at: "2026-10-04"
version: "0.3.0"
tags: ["diagram-authoring", "system-architecture", "c4", "plantuml", "mermaid"]
trace:
  governed_by: "../../references/diagram-contract.md"
  used_by: "../../SKILL.md"
  view_record_schema: "../../references/record-templates.md"
  template_directories:
    - "plantuml/"
    - "mermaid/"
change_summary: "Retain tool-specific rendering advice; shared policy lives in the diagram contract."
---

# Diagram rendering reference

Read the relevant tool section when adjusting layout or diagnosing rendering. The [diagram contract](../../references/diagram-contract.md) owns selection, identity, scope, storage, and semantics; [source-owned view records](../../references/record-templates.md) own project evidence and link shared validation results.
Render to temporary files unless the user requests saved exports.

## PlantUML

Start with the selected template’s layout settings and adjust them against rendered output. Use `left to right direction` for compact arrangements and `top to bottom direction` when breadth makes labels or relationships difficult to follow.

For crowded topologies, adjust `NodeSep`, `RankSep`, and `Padding`; use `BoxPadding` where grouped elements need room. Template values are starting points, not minimum requirements. Declare elements before relations, keep one relation per line, and separate logical groups with blank lines to simplify source inspection.

The C4 examples use `!include <C4/...>`; use the repository’s renderer configuration to resolve those includes. Record an unavailable include/library as a rendering limitation and apply the skill’s completion criteria.

Use distinct shapes and a legend when storage kinds need visual distinction. Label relationships with their actual operation and transport; preserve a specific protocol name such as `Arrow Flight` when that distinction matters to the depicted contract.

## Mermaid

Sequence diagrams place participants across the page and time down the page. When the result is too wide, split at a phase or boundary; use a flowchart when stage/handoff flow answers the question without lifeline timing.

For flowcharts, start with `flowchart LR` for compact handoffs and `flowchart TD` for deeper branching or long labels. Judge size by the rendered result, splitting where labels or edges become difficult to follow rather than applying fixed node counts.

Use visible plain-text placeholder labels in examples. HTML-like placeholders such as `<Backend Name>` can be interpreted as tags by renderers. Keep node declarations separate from relations, with one relation per line and blank lines between logical groups.

Inspect the actual supported renderer’s output after changing orientation, labels, or branching. Successful parsing alone does not establish readability.

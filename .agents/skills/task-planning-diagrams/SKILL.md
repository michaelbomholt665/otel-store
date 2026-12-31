---
name: task-planning-diagrams
description: >-
  Generate visual planning diagrams using Mermaid for task breakdowns, task dependency DAGs,
  sequence diagrams for IPC/API flows, state diagrams for entity lifecycles, and ER/class diagrams
  for schema and trait contracts. Always use this skill when planning tasks, creating diagrams in plan folders
  (such as diagrams/DIAG-03-*.md), designing workflows, visualizing task dependencies, or mapping out fallible
  logic before code implementation. Includes 3 distinctive color themes (Vibrant Coral/Teal, Forest Sage/Amber,
  Slate Indigo/Cyan) while enforcing solid black connection lines across all diagrams.
---

# Task Planning Diagrams

Create clear, visual planning diagrams using Mermaid syntax to map dependencies, component protocols,
state machines, and data contracts before implementing code.

---

## 1. Non-Negotiable Invariants

- **Solid Black Lines Rule**: All connection lines, arrows, signal paths, state transitions, and node borders
  must **ALWAYS** be solid black (`#000000`). Never use light gray, colored, or low-contrast line styles.
- **Standalone Files**: In plan folders (such as those created by `lakehouse-planner`), store each diagram
  in its own file under `diagrams/` named `DIAG-03-<task-slug>.md` (incrementing to `DIAG-04`, `DIAG-05`, etc.).
  Never inline raw Mermaid blocks directly inside task checklists or fragment files.
- **Title and Rationale**: Every diagram file must begin with a clear `# DIAG-XX: <Title>` header and a brief
  description of what the diagram proves or models.

---

## 2. Choosing a Color Theme

Select one of 3 standardized themes based on the feature context. In all themes, lines remain solid black (`#000000`):

| Theme | Best For | Key Colors | Lines |
| :--- | :--- | :--- | :--- |
| **Theme 1: Vibrant** | Task DAGs | Coral `#ff6b6b`, Teal `#4ecdc4`, Gold `#ffe66d` | `#000000` (Black) |
| **Theme 2: Forest** | State machines | Sage `#a7f3d0`, Sky `#bae6fd`, Amber `#fde68a` | `#000000` (Black) |
| **Theme 3: Slate** | Contracts, schemas | Indigo `#818cf8`, Cyan `#67e8f9`, Amber `#fbbf24` | `#000000` (Black) |

See [`references/color-themes.md`](references/color-themes.md) for full color tokens and class definition blocks.

---

## 3. Diagram Types for Task Planning

### A. Flowcharts (`flowchart TD` / `flowchart LR`)
- **Use for**: Task dependency graphs (DAGs), execution order, parallel tracks, and implementation decision trees.
- **Core Pattern**: Predecessors point to successors (`TASK-01 --> TASK-02 & TASK-03 --> TASK-04`). Group phases
  into subgraphs (`subgraph Phase1["Phase 1: Database"] ... end`).
- **Guidance**: See [`references/task-flowcharts.md`](references/task-flowcharts.md).

### B. Sequence Diagrams (`sequenceDiagram`)
- **Use for**: Tauri IPC command flows, backend-frontend boundary interactions, error branches, and async jobs.
- **Core Pattern**: Always include `autonumber`. Show activations (`+`/`-`). Use `alt`/`else` for fallible branches
  and `par` for parallel background tasks (e.g. telemetry flushing).
- **Guidance**: See [`references/sequence-planning.md`](references/sequence-planning.md).

### C. State Diagrams (`stateDiagram-v2`)
- **Use for**: Entity lifecycles (`Draft` -> `Active` -> `Archived`), daemon connection states, and worker tasks.
- **Core Pattern**: Use `[*]` for start/stop. Annotate transitions with events and guards:
  `StateA --> StateB: Event [Guard]`.
- **Guidance**: See [`references/state-lifecycles.md`](references/state-lifecycles.md).

### D. Entity Relationship Diagrams (`erDiagram`)
- **Use for**: SQLite database migrations, table foreign keys, indexes, and schema updates.
- **Core Pattern**: Uppercase entity names (`USER`, `PROJECT`), explicit primary keys (`PK`) and foreign keys (`FK`).
- **Guidance**: See [`references/data-and-contracts.md`](references/data-and-contracts.md).

### E. Class Diagrams (`classDiagram`)
- **Use for**: Rust trait hierarchies, repository contracts, and TypeScript interface models.
- **Core Pattern**: Mark traits with `<<trait>>` or `<<interface>>`, realization with `<|..`, composition with `*--`.
- **Guidance**: See [`references/data-and-contracts.md`](references/data-and-contracts.md).

---

## 4. Standard Frontmatter Template (Black Lines)

Add this frontmatter block to the top of every diagram code fence:

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    edgeColor: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
    transitionColor: "#000000"
    stateBorder: "#000000"
    classBorderColor: "#000000"
    attributeBorderColor: "#000000"
    nodeBorder: "#000000"
    primaryBorderColor: "#000000"
    primaryColor: "#4ecdc4"
    primaryTextColor: "#111827"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
    background: "#ffffff"
    mainBkg: "#ffffff"
    textColor: "#111827"
    clusterBkg: "#f8fafc"
    clusterBorder: "#000000"
---
flowchart TD
    T01["TASK-01: Schema Setup"]:::done --> T02["TASK-02: IPC Handler"]:::ready
    classDef done fill:#00b894,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef ready fill:#4ecdc4,stroke:#000000,stroke-width:2px,color:#111827
    linkStyle default stroke:#000000,stroke-width:2px
```

---

## 5. Reference Index

| Document | Focus |
| :--- | :--- |
| [`color-themes.md`](references/color-themes.md) | 3 color themes, hex tokens, classDef snippets |
| [`task-flowcharts.md`](references/task-flowcharts.md) | Task DAGs, phase subgraphs, decision matrices |
| [`sequence-planning.md`](references/sequence-planning.md) | IPC protocols, error paths, parallel execution |
| [`state-lifecycles.md`](references/state-lifecycles.md) | State machine diagrams, guards, nested states |
| [`data-and-contracts.md`](references/data-and-contracts.md) | ER diagrams for migrations, class traits |
| [`planning-diagram-template.md`](assets/planning-diagram-template.md) | Template for `DIAG-03-*` planning diagrams |
| [`theme-vibrant.mmd`](assets/theme-vibrant.mmd) | Theme 1 snippet (Coral & Teal) |
| [`theme-forest.mmd`](assets/theme-forest.mmd) | Theme 2 snippet (Sage & Amber) |
| [`theme-slate.mmd`](assets/theme-slate.mmd) | Theme 3 snippet (Indigo & Cyan) |

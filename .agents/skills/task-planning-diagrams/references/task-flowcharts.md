# Task Flowcharts and Dependency Graphs

Flowcharts are the primary planning tool for mapping task execution order, dependency prerequisites,
parallelization opportunities, and architectural decision trees.

---

## Key Planning Use Cases

1. **Task Dependency DAGs**: Direct acyclic graphs showing predecessor and successor tasks (`TASK-01 --> TASK-02`).
2. **Phase Subgraphs**: Grouping tasks into sequential development milestones (e.g., Schema, Backend, Frontend).
3. **Execution Tracks**: Separating tasks that can be performed in parallel by different workers or subagents.
4. **Decision Trees**: Mapping implementation forks and fallback choices prior to coding.

---

## Syntax Rules for Planning Flowcharts

- Always specify `flowchart TD` (Top-to-Bottom) or `flowchart LR` (Left-to-Right).
- Every node must use an explicit identifier matching the task slug or ID (e.g., `T01["TASK-01: Schema Migration"]`).
- Put double quotes around node labels containing colons, dashes, or parentheses to prevent parse failures.
- Group related work into subgraphs with clear labels.
- Apply status styling (`ready`, `inProgress`, `done`, `blocked`).
- Maintain black lines: `linkStyle default stroke:#000000,stroke-width:2px`.

---

## Example 1: Task Dependency DAG (Theme 1: Vibrant Coral & Teal)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    edgeColor: "#000000"
    clusterBkg: "#f8fafc"
    clusterBorder: "#000000"
---
flowchart TD
    subgraph Phase1["Phase 1: Contracts & Storage"]
        T01["TASK-01: SQLite Migration"]:::done
        T02["TASK-02: SQLx Entity Queries"]:::done
    end

    subgraph Phase2["Phase 2: Core Domain & IPC"]
        T03["TASK-03: Domain Service Trait"]:::inProgress
        T04["TASK-04: Tauri IPC Command"]:::ready
    end

    subgraph Phase3["Phase 3: Frontend & E2E"]
        T05["TASK-05: React Query Hook"]:::blocked
        T06["TASK-06: Task View UI"]:::blocked
    end

    T01 --> T02
    T02 --> T03
    T03 --> T04
    T04 --> T05
    T05 --> T06

    classDef done fill:#00b894,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef inProgress fill:#ffe66d,stroke:#000000,stroke-width:2px,color:#111827
    classDef ready fill:#4ecdc4,stroke:#000000,stroke-width:2px,color:#111827
    classDef blocked fill:#ff6b6b,stroke:#000000,stroke-width:2px,color:#ffffff
    linkStyle default stroke:#000000,stroke-width:2px
```

---

## Example 2: Parallel Work Streams (Theme 2: Forest Sage & Amber)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    edgeColor: "#000000"
    clusterBkg: "#f0fdf4"
    clusterBorder: "#000000"
---
flowchart LR
    Start(["Start Feature Implementation"]):::active --> T01["TASK-01: Shared Contracts"]:::done

    subgraph BackendTrack["Track A: Rust Backend"]
        T02["TASK-02: Database Repository"]:::active
        T03["TASK-03: IPC Handler & Validation"]:::pending
    end

    subgraph FrontendTrack["Track B: UI Components"]
        T04["TASK-04: Mock API & Store"]:::active
        T05["TASK-05: Form View & State"]:::pending
    end

    T01 --> T02
    T01 --> T04
    T02 --> T03
    T04 --> T05

    T03 & T05 --> Integration["TASK-06: Integration Verification"]:::pending
    Integration --> Complete(["Feature Verification Complete"]):::done

    classDef done fill:#a7f3d0,stroke:#000000,stroke-width:2px,color:#064e3b
    classDef active fill:#bae6fd,stroke:#000000,stroke-width:2px,color:#0c4a6e
    classDef pending fill:#fde68a,stroke:#000000,stroke-width:2px,color:#78350f
    classDef blocked fill:#fecdd3,stroke:#000000,stroke-width:2px,color:#881337
    linkStyle default stroke:#000000,stroke-width:2px
```

---

## Example 3: Implementation Decision Tree (Theme 3: Slate Indigo & Cyan)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    edgeColor: "#000000"
    clusterBkg: "#f1f5f9"
    clusterBorder: "#000000"
---
flowchart TD
    D01{"Data Storage Requirement?"}:::primary

    D01 -->|"Session Only (< 1 MB)"| OptA["Memory Cache (DashMap)"]:::dataFlow
    D01 -->|"Persisted Structured Data"| OptB["SQLite / SQLx Engine"]:::primary
    D01 -->|"Large Unstructured Blob"| OptC["Host Filesystem Storage"]:::dataFlow

    OptB --> D02{"Requires Full-Text Search?"}:::primary
    D02 -->|"Yes"| FTS["TASK-04: Add FTS5 Virtual Table"]:::verified
    D02 -->|"No"| StdIdx["TASK-04: Add Standard B-Tree Index"]:::verified

    OptA --> MemTask["TASK-03: In-Memory State Manager"]:::verified
    OptC --> BlobTask["TASK-05: Local Storage Abstraction"]:::warning

    classDef primary fill:#818cf8,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef dataFlow fill:#67e8f9,stroke:#000000,stroke-width:2px,color:#083344
    classDef warning fill:#fbbf24,stroke:#000000,stroke-width:2px,color:#451a03
    classDef critical fill:#f43f5e,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef verified fill:#34d399,stroke:#000000,stroke-width:2px,color:#064e3b
    linkStyle default stroke:#000000,stroke-width:2px
```

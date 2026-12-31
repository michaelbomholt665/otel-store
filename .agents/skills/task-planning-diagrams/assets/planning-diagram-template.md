# DIAG-03: {{TITLE}}

{{BRIEF_DESCRIPTION}}

---

## Diagram

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    edgeColor: "#000000"
    primaryColor: "#4ecdc4"
    primaryTextColor: "#111827"
    primaryBorderColor: "#000000"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
    clusterBkg: "#f8fafc"
    clusterBorder: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
---
flowchart TD
    T01["TASK-01: {{TASK_1_NAME}}"]:::done
    T02["TASK-02: {{TASK_2_NAME}}"]:::inProgress
    T03["TASK-03: {{TASK_3_NAME}}"]:::ready
    T04["TASK-04: {{TASK_4_NAME}}"]:::blocked

    T01 --> T02
    T02 --> T03
    T03 --> T04

    classDef done fill:#00b894,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef inProgress fill:#ffe66d,stroke:#000000,stroke-width:2px,color:#111827
    classDef ready fill:#4ecdc4,stroke:#000000,stroke-width:2px,color:#111827
    classDef blocked fill:#ff6b6b,stroke:#000000,stroke-width:2px,color:#ffffff
    linkStyle default stroke:#000000,stroke-width:2px
```

---

## Key Invariants & Notes

- **Line Invariant**: All connections and boundary lines must remain `#000000` (solid black).
- **Primary Flow**: {{NOTE_ABOUT_MAIN_FLOW}}
- **Error Recovery**: {{NOTE_ABOUT_ERROR_OR_RETRY}}

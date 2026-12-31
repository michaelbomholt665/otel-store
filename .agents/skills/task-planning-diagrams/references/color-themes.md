# Color Themes for Planning Diagrams

Standardized Mermaid color palettes for software task planning diagrams. All themes enforce the strict invariant
that connection lines, arrows, and borders are always solid black (`#000000`).

---

## Universal Black Line Invariant

In all diagrams, connections and relationship lines must be clearly visible and high-contrast:
- `lineColor: "#000000"` in frontmatter `themeVariables`
- `edgeColor: "#000000"` in frontmatter `themeVariables`
- `actorLineColor: "#000000"` and `signalColor: "#000000"` in sequence diagrams
- `stroke: #000000, stroke-width: 2px` across all explicit node styles and classes
- `linkStyle default stroke:#000000,stroke-width:2px` in flowcharts

---

## Theme 1: Vibrant Coral & Teal

Dynamic, energetic palette based on Mermaid's modern color specs. Ideal for task DAGs with clear status indicators.

### Color Tokens
- **Blocker / Error / Critical**: Coral (`#ff6b6b`) | Text: `#ffffff`
- **In-Progress / Review**: Warm Gold (`#ffe66d`) | Text: `#111827`
- **Ready / Unblocked**: Teal (`#4ecdc4`) | Text: `#111827`
- **Completed / Done**: Mint Green (`#00b894`) | Text: `#ffffff`
- **Cluster / Phase Box**: Ice Slate (`#f8fafc`) | Border: `#000000`
- **Line / Arrow / Border**: Solid Black (`#000000`)

### Frontmatter Snippet
```yaml
---
config:
  theme: base
  themeVariables:
    primaryColor: "#4ecdc4"
    primaryTextColor: "#111827"
    primaryBorderColor: "#000000"
    lineColor: "#000000"
    edgeColor: "#000000"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
    background: "#ffffff"
    mainBkg: "#ffffff"
    textColor: "#111827"
    nodeBorder: "#000000"
    clusterBkg: "#f8fafc"
    clusterBorder: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
---
```

### Visual Palette Preview
```mermaid
flowchart LR
    A["Blocked"]:::blocked --> B["In Progress"]:::inProgress
    B --> C["Ready"]:::ready --> D["Done"]:::done

    classDef blocked fill:#ff6b6b,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef inProgress fill:#ffe66d,stroke:#000000,stroke-width:2px,color:#111827
    classDef ready fill:#4ecdc4,stroke:#000000,stroke-width:2px,color:#111827
    classDef done fill:#00b894,stroke:#000000,stroke-width:2px,color:#ffffff
    linkStyle default stroke:#000000,stroke-width:2px
```

### Flowchart Class Snippet (To Copy Into Diagrams)
```text
classDef blocked fill:#ff6b6b,stroke:#000000,stroke-width:2px,color:#ffffff
classDef inProgress fill:#ffe66d,stroke:#000000,stroke-width:2px,color:#111827
classDef ready fill:#4ecdc4,stroke:#000000,stroke-width:2px,color:#111827
classDef done fill:#00b894,stroke:#000000,stroke-width:2px,color:#ffffff
linkStyle default stroke:#000000,stroke-width:2px
```

---

## Theme 2: Forest Sage & Amber

Calm, natural palette with soft pastel fills. Ideal for complex multi-component sequences and state machines.

### Color Tokens
- **Completed / Primary**: Sage Green (`#a7f3d0`) | Text: `#064e3b`
- **Active / Transition**: Sky Blue (`#bae6fd`) | Text: `#0c4a6e`
- **Pending / Warning**: Warm Amber (`#fde68a`) | Text: `#78350f`
- **Blocked / Exception**: Soft Rose (`#fecdd3`) | Text: `#881337`
- **Cluster / Container**: Pale Mint (`#f0fdf4`) | Border: `#000000`
- **Line / Arrow / Border**: Solid Black (`#000000`)

### Frontmatter Snippet
```yaml
---
config:
  theme: base
  themeVariables:
    primaryColor: "#a7f3d0"
    primaryTextColor: "#064e3b"
    primaryBorderColor: "#000000"
    lineColor: "#000000"
    edgeColor: "#000000"
    secondaryColor: "#bae6fd"
    tertiaryColor: "#fde68a"
    background: "#ffffff"
    mainBkg: "#ffffff"
    textColor: "#111827"
    nodeBorder: "#000000"
    clusterBkg: "#f0fdf4"
    clusterBorder: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
---
```

### Visual Palette Preview
```mermaid
flowchart LR
    A["Blocked"]:::blocked --> B["Pending"]:::pending
    B --> C["Active"]:::active --> D["Done"]:::done

    classDef done fill:#a7f3d0,stroke:#000000,stroke-width:2px,color:#064e3b
    classDef active fill:#bae6fd,stroke:#000000,stroke-width:2px,color:#0c4a6e
    classDef pending fill:#fde68a,stroke:#000000,stroke-width:2px,color:#78350f
    classDef blocked fill:#fecdd3,stroke:#000000,stroke-width:2px,color:#881337
    linkStyle default stroke:#000000,stroke-width:2px
```

### Flowchart Class Snippet (To Copy Into Diagrams)
```text
classDef done fill:#a7f3d0,stroke:#000000,stroke-width:2px,color:#064e3b
classDef active fill:#bae6fd,stroke:#000000,stroke-width:2px,color:#0c4a6e
classDef pending fill:#fde68a,stroke:#000000,stroke-width:2px,color:#78350f
classDef blocked fill:#fecdd3,stroke:#000000,stroke-width:2px,color:#881337
linkStyle default stroke:#000000,stroke-width:2px
```

---

## Theme 3: Slate Indigo & Cyan

High-contrast technical palette designed for architectural interfaces, data contracts, and database schemas.

### Color Tokens
- **Primary / Entity / Service**: Indigo (`#818cf8`) | Text: `#ffffff`
- **Secondary / Data Flow**: Soft Cyan (`#67e8f9`) | Text: `#083344`
- **Warning / Review**: Bright Amber (`#fbbf24`) | Text: `#451a03`
- **Critical / Blocker**: Crimson (`#f43f5e`) | Text: `#ffffff`
- **Success / Passed**: Emerald (`#34d399`) | Text: `#064e3b`
- **Cluster / Boundary**: Slate Tint (`#f1f5f9`) | Border: `#000000`
- **Line / Arrow / Border**: Solid Black (`#000000`)

### Frontmatter Snippet
```yaml
---
config:
  theme: base
  themeVariables:
    primaryColor: "#818cf8"
    primaryTextColor: "#ffffff"
    primaryBorderColor: "#000000"
    lineColor: "#000000"
    edgeColor: "#000000"
    secondaryColor: "#67e8f9"
    tertiaryColor: "#fbbf24"
    background: "#ffffff"
    mainBkg: "#ffffff"
    textColor: "#111827"
    nodeBorder: "#000000"
    clusterBkg: "#f1f5f9"
    clusterBorder: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
---
```

### Visual Palette Preview
```mermaid
flowchart LR
    A["Critical"]:::critical --> B["Warning"]:::warning
    B --> C["Primary"]:::primary --> D["Verified"]:::verified

    classDef primary fill:#818cf8,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef dataFlow fill:#67e8f9,stroke:#000000,stroke-width:2px,color:#083344
    classDef warning fill:#fbbf24,stroke:#000000,stroke-width:2px,color:#451a03
    classDef critical fill:#f43f5e,stroke:#000000,stroke-width:2px,color:#ffffff
    classDef verified fill:#34d399,stroke:#000000,stroke-width:2px,color:#064e3b
    linkStyle default stroke:#000000,stroke-width:2px
```

### Flowchart Class Snippet (To Copy Into Diagrams)
```text
classDef primary fill:#818cf8,stroke:#000000,stroke-width:2px,color:#ffffff
classDef dataFlow fill:#67e8f9,stroke:#000000,stroke-width:2px,color:#083344
classDef warning fill:#fbbf24,stroke:#000000,stroke-width:2px,color:#451a03
classDef critical fill:#f43f5e,stroke:#000000,stroke-width:2px,color:#ffffff
classDef verified fill:#34d399,stroke:#000000,stroke-width:2px,color:#064e3b
linkStyle default stroke:#000000,stroke-width:2px
```

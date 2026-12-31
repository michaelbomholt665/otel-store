# Data Schemas and Interface Contracts

Data modeling diagrams plan database tables, entity relationships, migration scripts, and typed code contracts
(Rust traits/structs and TypeScript interfaces) prior to implementation.

---

## Part 1: Entity Relationship Diagrams (ERD)

Use ERDs to design relational schemas and plan SQL migrations.

### Key Planning Elements
- Define entity names in uppercase (`USER`, `TASK`, `WORKSPACE`).
- Specify primary keys (`PK`), foreign keys (`FK`), and unique constraints (`UK`).
- Express accurate cardinality (`||` exactly one, `|o` zero or one, `}o` zero or many, `}|` one or many).
- Maintain black lines: `lineColor: "#000000"`, `attributeBorderColor: "#000000"`.

### Example 1: Database Migration Schema (Theme 1: Vibrant Coral & Teal)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    attributeBorderColor: "#000000"
    primaryColor: "#4ecdc4"
    primaryTextColor: "#111827"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
---
erDiagram
    WORKSPACE ||--o{ PROJECT : contains
    PROJECT ||--o{ TASK_ITEM : tracks
    TASK_ITEM ||--o{ TASK_TAG : tagged_with
    TAG ||--o{ TASK_TAG : categorizes

    WORKSPACE {
        uuid id PK
        varchar slug UK "NOT NULL"
        varchar name "NOT NULL"
        timestamp created_at "DEFAULT CURRENT_TIMESTAMP"
    }

    PROJECT {
        uuid id PK
        uuid workspace_id FK "NOT NULL"
        varchar name "NOT NULL"
        varchar status "NOT NULL DEFAULT 'active'"
    }

    TASK_ITEM {
        uuid id PK
        uuid project_id FK "NOT NULL"
        varchar title "NOT NULL"
        text description
        varchar status "NOT NULL DEFAULT 'todo'"
        int priority "DEFAULT 1"
        timestamp updated_at
    }

    TAG {
        uuid id PK
        varchar label UK "NOT NULL"
        varchar color_hex "NOT NULL"
    }

    TASK_TAG {
        uuid task_id PK,FK
        uuid tag_id PK,FK
    }
```

---

## Part 2: Class Diagrams for Trait and Type Contracts

Use class diagrams to design Rust trait hierarchies, data transfer structs, and frontend interfaces.

### Key Planning Elements
- Mark trait interfaces with stereotype `<<interface>>` or `<<trait>>`.
- Use realization (`<|..`) when a struct implements a trait.
- Use composition (`*--`) for strong ownership and association (`-->`) for references.
- Document visibility: `+` public, `-` private, `#` protected/crate.
- Maintain black lines: `lineColor: "#000000"`, `classBorderColor: "#000000"`.

### Example 2: Rust Trait Hierarchy & Repository Contract (Theme 3: Slate Indigo & Cyan)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    classBorderColor: "#000000"
    primaryColor: "#818cf8"
    primaryTextColor: "#ffffff"
    secondaryColor: "#67e8f9"
    tertiaryColor: "#fbbf24"
---
classDiagram
    class TaskRepository {
        <<trait>>
        +find_by_id(id: Uuid) Result~Task, RepoError~*
        +save(task: Task) Result~Uuid, RepoError~*
        +list_by_project(project_id: Uuid) Result~Vec~Task~, RepoError~*
        +delete(id: Uuid) Result~bool, RepoError~*
    }

    class SqliteTaskRepository {
        -SqlitePool pool
        +new(pool: SqlitePool) Self
        +find_by_id(id: Uuid) Result~Task, RepoError~
        +save(task: Task) Result~Uuid, RepoError~
        +list_by_project(project_id: Uuid) Result~Vec~Task~, RepoError~
        +delete(id: Uuid) Result~bool, RepoError~
    }

    class TaskService {
        -Arc~dyn TaskRepository~ repo
        -TelemetrySink telemetry
        +create_task(cmd: CreateTaskCommand) Result~TaskDto, ServiceError~
        +complete_task(id: Uuid) Result~(), ServiceError~
    }

    class Task {
        +Uuid id
        +String title
        +TaskStatus status
        +DateTime created_at
        +mark_completed() Result~(), DomainError~
    }

    TaskRepository <|.. SqliteTaskRepository : implements
    TaskService --> TaskRepository : delegates persistence
    TaskRepository ..> Task : returns / persists
```

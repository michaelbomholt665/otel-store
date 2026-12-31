# Sequence Diagrams for Interaction Planning

Sequence diagrams plan temporal interactions, communication protocols, and boundary crossings between frontend,
backend, database, and background workers before implementing fallible code.

---

# Key Planning Use Cases

1. **IPC & API Boundary Planning**: Request-response protocols across application layers (e.g. Tauri IPC command flows).
2. **Failure Modes & Fallbacks**: Branching error handling paths using `alt`, `else`, and `break` blocks.
3. **Concurrent Background Work**: Mapping parallel operations and non-blocking tasks using `par` blocks.
4. **Lifecycle Sequencing**: Order of initialization, migration execution, and cleanup hooks.

---

## Syntax Rules for Planning Sequences

- Always include `autonumber` to make step discussion explicit during reviews.
- Order participants logically from caller to target (e.g. `actor User`, `participant UI`, `participant Backend`).
- Explicitly mark active processing windows with activations (`+` and `-`).
- Document payload shapes and error codes directly on arrows or notes.
- Use `par` blocks for async background tasks (e.g., telemetry emission, cache warming).
- Maintain black lines: `actorLineColor: "#000000"`, `signalColor: "#000000"`, `actorBorder: "#000000"`.

---

## Example 1: IPC Command Flow with Validation (Theme 1: Vibrant Coral & Teal)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
    actorBorder: "#000000"
    labelBoxBorderColor: "#000000"
    primaryColor: "#f3f6f5"
    primaryTextColor: "#bdbdbd"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
---
sequenceDiagram
    autonumber
    actor User
    participant UI as React View
    participant IPC as Tauri IPC Handler
    participant Svc as TaskService (Rust)
    participant DB as SQLite DB

    User->>+UI: Submit New Task Form
    UI->>+IPC: invoke('create_task', { title, priority })

    IPC->>IPC: Validate input parameters
    alt Input Validation Fails
        IPC-->>UI: Err(IpcError::InvalidInput { details })
        UI-->>User: Display Form Error Message
    else Input Is Valid
        IPC->>+Svc: TaskService::create(cmd)
        Svc->>+DB: BEGIN TRANSACTION; INSERT INTO tasks
        DB-->>-Svc: Task Record Created
        Svc-->>-IPC: Ok(TaskRecord)
        IPC-->>-UI: Ok(TaskResponse)
        UI-->>-User: Show Success Toast & Refresh List
    end
```

---

## Example 2: Fallible Background Task & Retry (Theme 2: Forest Sage & Amber)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
    actorBorder: "#000000"
    labelBoxBorderColor: "#000000"
    primaryColor: "#f4f7f6"
    primaryTextColor: "#d9dddc"
    secondaryColor: "#bae6fd"
    tertiaryColor: "#fde68a"
---
sequenceDiagram
    autonumber
    participant Daemon as Lakehouse Daemon
    participant Queue as Task Queue
    participant Worker as Execution Worker
    participant OTel as Telemetry Pipeline

    Daemon->>+Queue: Poll Next Available Job
    Queue-->>-Daemon: JobPayload(id, retry_count)

    Daemon->>+Worker: Execute Job Asynchronously
    alt Job Executes Successfully
        Worker-->>Daemon: ExecutionResult::Success
        par Emit Telemetry
            Daemon->>OTel: Record metric (job_duration_ms)
        and Acknowledge Queue
            Daemon->>Queue: Acknowledge & Remove Job
        end
    else Transient Job Failure (retry_count < 3)
        Worker-->>Daemon: ExecutionResult::TransientError
        Daemon->>Queue: Re-enqueue with Exponential Backoff
        Daemon->>OTel: Increment retry_counter
    else Fatal Error (retry_count >= 3)
        Worker-->>-Daemon: ExecutionResult::FatalError
        Daemon->>Queue: Move to Dead-Letter Queue
        Daemon->>OTel: Log critical diagnostic error
    end
```

---

## Example 3: Multi-Actor Broadcast & Coordination (Theme 3: Slate Indigo & Cyan)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    actorLineColor: "#000000"
    signalColor: "#000000"
    actorBorder: "#000000"
    labelBoxBorderColor: "#000000"
    primaryColor: "#b9b9b9"
    primaryTextColor: "#ffffff"
    secondaryColor: "#67e8f9"
    tertiaryColor: "#fbbf24"
---
sequenceDiagram
    autonumber
    actor Client as Desktop Client
    participant Core as Lakehouse Core
    participant Bus as Internal Event Bus
    participant Storage as Storage Engine
    participant Mirror as Peer Replica

    Client->>+Core: Synchronize State Request
    Core->>+Storage: Acquire Write Lock & Fetch Delta
    Storage-->>-Core: StateDelta(rev_id: 42)

    par Local Broadcast
        Core->>Bus: Publish(StateUpdated { rev_id: 42 })
    and Remote Replication
        Core->>Mirror: POST /replicate/v1 (payload)
        Mirror-->>Core: 200 OK (ACK rev_id: 42)
    end

    Core-->>-Client: SyncResult::Complete(rev_id: 42)
```

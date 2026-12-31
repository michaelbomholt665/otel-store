# State Diagrams for Lifecycle and State Machine Planning

State diagrams model entity lifecycles, connection handshakes, daemon task states, and transitions before
writing stateful application code. They prevent invalid state transitions and make test cases obvious.

---

## Key Planning Use Cases

1. **Entity Lifecycle Planning**: Tracking lifecycle stages (e.g. `Draft` -> `Pending` -> `Active` -> `Archived`).
2. **Connection & Daemon Status**: Modeling network/socket or background process states
   (e.g. `Disconnected`, `Connecting`, `Connected`, `Reconnecting`).
3. **Invalid Transition Guards**: Clarifying transitions that must be rejected and tested with error assertions.
4. **Composite State Hierarchies**: Breaking complex subsystems into nested sub-states.

---

## Syntax Rules for Planning State Diagrams

- Always declare `stateDiagram-v2` for modern layout and cleaner syntax.
- Use `[*]` for entry and terminal exit states.
- Annotate arrows with clear trigger events or guard conditions: `StateA --> StateB: Event [Guard]`.
- Use composite states (`state ParentState { ... }`) to encapsulate sub-state lifecycles.
- Maintain black lines: `transitionColor: "#000000"`, `lineColor: "#000000"`, `stateBorder: "#000000"`.

---

## Example 1: Task Execution Lifecycle (Theme 1: Vibrant Coral & Teal)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    transitionColor: "#000000"
    stateBorder: "#000000"
    primaryColor: "#4ecdc4"
    primaryTextColor: "#111827"
    secondaryColor: "#ffe66d"
    tertiaryColor: "#ff6b6b"
---
stateDiagram-v2
    [*] --> Pending: Task Enqueued

    state Pending {
        [*] --> Validating
        Validating --> Ready: Schema Checks Passed
        Validating --> Rejected: Invalid Parameters
    }

    Ready --> InProgress: Worker Claims Task
    InProgress --> Paused: User Pause Command
    Paused --> InProgress: Resume Command

    InProgress --> Completed: Execution Succeeded
    InProgress --> Failed: Uncaught Exception

    Failed --> Ready: Retry (attempts < max_retries)
    Failed --> DeadLetter: Retry Limit Exceeded

    Rejected --> [*]
    Completed --> [*]
    DeadLetter --> [*]
```

---

## Example 2: Client Connection State Machine (Theme 2: Forest Sage & Amber)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    transitionColor: "#000000"
    stateBorder: "#000000"
    primaryColor: "#a7f3d0"
    primaryTextColor: "#064e3b"
    secondaryColor: "#bae6fd"
    tertiaryColor: "#fde68a"
---
stateDiagram-v2
    [*] --> Disconnected

    Disconnected --> Connecting: Connect Request
    Connecting --> Connected: Handshake Verified & Authenticated
    Connecting --> ConnectionFailed: Timeout or Bad Credentials

    state Connected {
        [*] --> Idle
        Idle --> Synchronizing: New Delta Received
        Synchronizing --> Idle: Sync Flushed
        Idle --> HeartbeatPending: Ping Sent
        HeartbeatPending --> Idle: Pong Received
    }

    Connected --> Reconnecting: Socket Dropped
    Reconnecting --> Connected: Re-established
    Reconnecting --> Disconnected: Backoff Expired (30s)
    ConnectionFailed --> Disconnected: Clean Up

    Connected --> Disconnecting: Explicit Disconnect
    Disconnecting --> Disconnected: Resources Released
    Disconnected --> [*]
```

---

## Example 3: Document Revision Workflow (Theme 3: Slate Indigo & Cyan)

```mermaid
---
config:
  theme: base
  themeVariables:
    lineColor: "#000000"
    transitionColor: "#000000"
    stateBorder: "#000000"
    primaryColor: "#818cf8"
    primaryTextColor: "#ffffff"
    secondaryColor: "#67e8f9"
    tertiaryColor: "#fbbf24"
---
stateDiagram-v2
    [*] --> Draft: Initial Creation

    Draft --> InReview: Submit for Approval
    InReview --> ChangesRequested: Reviewer Rejection
    ChangesRequested --> Draft: Author Revises

    InReview --> Approved: Quorum Approval Met
    Approved --> Publishing: Trigger Publish Pipeline

    state Publishing {
        [*] --> GeneratingStaticAssets
        GeneratingStaticAssets --> WritingToStorage: Assets Built
        WritingToStorage --> InvalidingCache: Write Confirmed
        InvalidingCache --> [*]
    }

    Publishing --> Published: Publication Confirmed
    Publishing --> PublicationFailed: Storage Error
    PublicationFailed --> Approved: Rollback & Retry

    Published --> Archived: Deprecation Notice
    Archived --> [*]
```

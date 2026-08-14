# System Architecture

Hegemon is engineered following strict Clean Architecture and Domain-Driven Design principles in Go. The architecture guarantees complete independence between the user interface and the headless simulation engine.

```
+-------------------------------------------------------------+
|                  Presentation Layer (TUI)                   |
|   Bubble Tea v2, Lip Gloss v2, Custom Terminal Widgets      |
+-------------------------------------------------------------+
                              |
                              v
+-------------------------------------------------------------+
|                  Application Layer (Engine)                 |
|       Session, Command Handling, State Orchestration        |
+-------------------------------------------------------------+
                              |
                              v
+-------------------------------------------------------------+
|                  Simulation Layer (Sim)                     |
|  Time Cadence, Causal Subsystems, AI Decisions, Invariants   |
+-------------------------------------------------------------+
                              |
                              v
+-------------------------------------------------------------+
|                    Domain Layer (Core)                      |
| World, Person, Family, Corp, Market, Tech, Politics, Intel  |
+-------------------------------------------------------------+
                              |
                              v
+-------------------------------------------------------------+
|                  Data & Infrastructure                      |
|  go:embed JSON Loader, Save/Load Serializer, State PRNG     |
+-------------------------------------------------------------+
```

## Layer Descriptions

### 1. Presentation Layer (`internal/tui`)
- Implements Bubble Tea v2 `tea.Model` pattern.
- Renders responsive full-screen terminal views with Lip Gloss v2 styling.
- Purely consumes snapshots of `domain.World` and dispatches `app.Command` actions.
- Never directly mutates simulation state or performs game calculations.

### 2. Application Layer (`internal/app`)
- Coordinates player inputs into structured commands (`InvestCommand`, `ResearchCommand`, `LobbyCommand`, `EspionageCommand`, `NextTurnCommand`).
- Manages save/load lifecycle, scenario bootstrap, and high-level game session flow.

### 3. Simulation Layer (`internal/sim`)
- Governs time advancement across weekly, monthly, quarterly, and annual intervals.
- Coordinates autonomous sub-system loops:
  - Macroeconomic cycles & central bank rates
  - Market competition & market share calculations
  - Corporate financial bookkeeping & debt servicing
  - Autonomous AI megacorporation decision evaluations
  - Political legislative voting & election polling
  - Intelligence operations & counterespionage rolls
  - Dynastic life events, aging, fertility, and succession
  - Procedural and narrative event triggers
- Executes rigorous invariant verification on every tick.

### 4. Domain Layer (`internal/domain`)
- Rich domain models with business validation methods.
- Free of external UI dependencies and standard I/O.
- Deterministic data structures with stable identity keys.

### 5. Data Layer (`internal/data`)
- Embedded JSON content bundles using `go:embed`.
- Versioned JSON save file serialization with backwards-compatibility hooks.
- Deterministic PRNG (`internal/rng`) state persistence.

# AGENTS.md — Hegemon Engineering & Agent Architecture Guide

## Project Overview
**Hegemon** is an original emergent strategy, economic simulation, political statecraft, intelligence, dynastic management and corporate career game played entirely in the terminal. It is a single, supported **Go** implementation.

The simulation includes career mobility (resign, assume another company, found a new one), self-dealing with forensic audit and criminal justice risk, a hidden family slush fund, intercompany service contracts, a living legislative pipeline, and elections shaped by the economy and corporate influence.

---

## Architectural Manifesto

The codebase strictly enforces a unidirectional five-layer architecture:
```
TUI (Bubble Tea v2 / Lip Gloss v2)
 ↓
Application (App orchestrator, session state, command dispatcher, save/load)
 ↓
Simulation (Deterministic engine, time progression, causal sub-systems, invariants)
 ↓
Domain (Entities: World, Person, Family, Corp, Market, Economy, Politics, Intel, Media, Tech, Narrative)
 ↓
Data (Embedded JSON content, Save/Load serializer, Schema versioning, Validation)
```

### Core Invariant Rules
1. **Zero TUI Leaks**: The Simulation and Domain packages MUST NEVER import or reference TUI, terminal, or styling packages. The TUI MUST NOT mutate world state directly; every player action goes through an `app.Command`. Everything in Simulation runs 100% headlessly.
2. **Deterministic PRNG**: All randomness derives from a seeded, serializable PRNG (`internal/rng`). Identical seed + initial state + player actions MUST yield identical world states. No PRNG call or order-sensitive state write may happen inside a Go map iteration: use the `sorted*` accessors in `internal/sim`.
3. **No Arbitrary Modifiers**: Prefer systemic causality over artificial modifiers. Market share is a conserved quantity recomputed from power, never an additive buff.
4. **Finite, Balanced Accounting**: All capital, shares, market percentages, and debt observe strict conservation laws (e.g., total market share per sector = 100.0% ± 1.5%, corporate shareholding sum = total shares, no NaNs).
5. **Entity Integrity**: Deceased persons cannot hold active executive seats, board directorships, or cabinet portfolios. A division belongs to exactly one corporation.
6. **Content Is Data**: Dilemmas, events, arcs, rumors and scenario lore live in embedded JSON. Every declared effect key must map to a domain field and be applied by the resolver; the content linter enforces this.
7. **Bounded Memory**: Every history/queue/ring buffer has an explicit cap. Saves must stay loadable and deterministic.

---

## Directory Structure

- `cmd/game/`: Application entry point supporting interactive TUI (`go run ./cmd/game`) and headless simulation benchmark (`go run ./cmd/game --headless --years 100 --seed 424242`).
- `internal/rng/`: Deterministic stateful pseudo-random number generator with snapshot serialization.
- `internal/calendar/`: Game time management (1 turn = 1 game week; 4-4-5 weekly/monthly/quarterly/annual cadence).
- `internal/domain/`: Pure domain models and entity definitions, including `narrative` (arcs, chapters, scheduled triggers).
- `internal/data/`: Static content loader, `go:embed` asset bundles, savegame encoder/decoder, content validation.
- `internal/sim/`: Simulation execution loop, causal sub-systems, narrative director, AI decision engine, headless validation suite, sanity invariant checks. Includes `career_engine.go`, `corruption_engine.go` and `intercompany_engine.go` for the self-dealing and career layer.
- `internal/app/`: Game state manager, command execution, scenario bootstrap.
- `internal/tui/`: Bubble Tea v2 user interface, Lip Gloss themes, custom widgets, views, and modal dialogs.
- `content/`: Embedded JSON assets (countries, companies, technologies, laws, events, names, scenarios, situations, arcs).

---

## Build, Test & Benchmark Commands

```bash
# Formatting & linting
gofmt -s -w .
go vet ./...

# Run the test suite
go test ./...

# Run 100-year century headless simulation benchmark
go run ./cmd/game --headless --years 100 --seed 424242

# Launch interactive Bubble Tea terminal game
go run ./cmd/game
```

---

## Current Status & Definition of Done (DoD)
- All unit and integration tests pass (`go test ./...`); the 100-year headless benchmark is verified.
- Full save/load roundtrip fidelity with zero data drift, including the full-world determinism diff tests.
- Responsive TUI verified at 80×24, 120×36 and 160×40 for every renderer.
- Economy invariants: startup market share is scale-based, capex expands capacity/share, supply contracts renew, and tier progression starts at Tier I.
- Content linter passes: no orphan effect keys, no unresolved actor or situation types.

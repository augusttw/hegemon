# AGENTS.md — Hegemon Engineering & Agent Architecture Guide

## Project Overview
**Hegemon** is an original emergent strategy, economic simulation, political statecraft, intelligence, and dynastic management game written in Go. The player commands a protagonist who creates corporations, founds dynasties, influences governments, directs covert intelligence networks, manipulates media salience, and competes against utility-driven AI megacorporations over decades.

## Architectural Manifesto

The codebase strictly enforces a unidirectional five-layer architecture:
```
TUI (Bubble Tea v2, Lip Gloss v2, Bubbles v2)
 ↓
Application (App orchestrator, session state, command dispatcher)
 ↓
Simulation (Deterministic engine, time progression, causal sub-systems, invariants)
 ↓
Domain (Entities: World, Person, Family, Corp, Market, Economy, Politics, Intel, Media, Tech)
 ↓
Data (Embedded JSON content, Save/Load serializer, Schema versioning, Validation)
```

### Core Invariant Rules
1. **Zero TUI Leaks**: The Simulation and Domain packages MUST NEVER import or reference TUI, Bubble Tea, Lip Gloss, or terminal packages. Everything in Simulation must run 100% headlessly.
2. **Deterministic PRNG**: All randomness derives from a seeded, serializable PRNG (`internal/rng`). Identical seed + initial state + player actions MUST yield bit-for-bit identical world states.
3. **No Arbitrary Modifiers**: Prefer systemic causality over artificial "+5 influence" buttons.
   - Example: Investments stimulate regional employment → boosts tax revenue & median income → raises incumbent approval → prompts antitrust pushback from rival lobby → affects market share.
4. **Finite, Balanced Accounting**: All capital, shares, market percentages, and debt must observe strict conservation laws (e.g. Total market share per sector = 100.0%, corporate shareholding sum = 100.0%, no negative cash without debt lines, no NaNs).
5. **Entity Integrity**: Deceased persons cannot hold active executive seats, board directorships, or cabinet portfolios. All relationships, debts, and parentage graphs must point to valid entity IDs.

## Directory Structure

- `cmd/game/`: Application entry point supporting interactive TUI (`go run ./cmd/game`) and headless simulation benchmark (`go run ./cmd/game --headless --years 100 --seed 12345`).
- `internal/rng/`: Deterministic stateful pseudo-random number generator with snapshot serialization.
- `internal/calendar/`: Game time management (1 turn = 1 week; weekly, monthly, quarterly, and annual cadence).
- `internal/domain/`: Pure domain models and entity definitions (person, family, corp, division, product, tech, market, economy, politics, media, intelligence, international, AI).
- `internal/data/`: Static content loader, `go:embed` asset bundles, savegame encoder/decoder.
- `internal/sim/`: Simulation execution loop, causal sub-systems, AI decision engine, headless validation suite, sanity invariant checks.
- `internal/app/`: Game state manager, command execution, scenario bootstrap.
- `internal/tui/`: Bubble Tea v2 user interface, Lip Gloss themes, custom widgets, views, and modal dialogs.
- `content/`: Embedded JSON assets (countries, companies, technologies, laws, events, names, scenarios).
- `docs/`: Comprehensive design, simulation, architecture, and data format specifications.

## Build, Test & Validation Commands

### Formatting & Linting
```bash
gofmt -s -w .
go vet ./...
```

### Running Test Suite
```bash
go test -v -race ./...
```

### Running Headless Simulation Benchmark (Decade Scale)
```bash
go run ./cmd/game --headless --years 100 --seed 424242
```

### Launching the Interactive Terminal Game
```bash
go run ./cmd/game
```

## Definition of Done (DoD)
- Zero build errors, zero vet warnings, formatted with `gofmt`.
- 100% passing test suite across all sub-packages.
- Headless simulation runs 100 years (5,200 weeks) without panics, deadlocks, NaNs, or invariant violations.
- Full save/load roundtrip fidelity with zero data drift.
- All game mechanics are fully playable with genuine systemic consequences, not mock structs or stubbed TODOs.

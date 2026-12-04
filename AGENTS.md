# AGENTS.md — Hegemon Engineering & Agent Architecture Guide

## Project Overview
**Hegemon** is an original emergent strategy, economic simulation, political statecraft, intelligence, and dynastic management game with dual-engine architecture:
1. **Go Engine**: Reference high-performance implementation (`internal/`, `cmd/game`).
2. **Python Engine**: Native Python 3.12+ implementation (`hegemon/`, `tests/`) using Pydantic, Textual, and Rich.

Both implementations observe identical unidirectional 5-layer architecture, deterministic PRNG statefulness, finite balanced accounting laws, and 100% headless simulation capability.

---

## Architectural Manifesto

The codebase strictly enforces a unidirectional five-layer architecture:
```
TUI (Bubble Tea v2 in Go / Textual in Python)
 ↓
Application (App orchestrator, session state, command dispatcher, save/load)
 ↓
Simulation (Deterministic engine, time progression, causal sub-systems, invariants)
 ↓
Domain (Entities: World, Person, Family, Corp, Market, Economy, Politics, Intel, Media, Tech)
 ↓
Data (Embedded JSON content, Save/Load serializer, Schema versioning, Validation)
```

### Core Invariant Rules
1. **Zero TUI Leaks**: The Simulation and Domain packages MUST NEVER import or reference TUI, terminal, or styling packages. Everything in Simulation runs 100% headlessly.
2. **Deterministic PRNG**: All randomness derives from a seeded, serializable PRNG (`internal/rng` in Go, `hegemon.core.rng.PRNG` in Python). Identical seed + initial state + player actions MUST yield bit-for-bit identical world states.
3. **No Arbitrary Modifiers**: Prefer systemic causality over artificial modifiers.
4. **Finite, Balanced Accounting**: All capital, shares, market percentages, and debt observe strict conservation laws (e.g., Total market share per sector = 100.0% ± 1.5%, corporate shareholding sum = total shares, no negative cash without debt lines, no NaNs).
5. **Entity Integrity**: Deceased persons cannot hold active executive seats, board directorships, or cabinet portfolios.

---

## Directory Structure

### Python Engine (`hegemon/`)
- `hegemon/core/`: Deterministic PRNG (`rng.py`), Game time calendar (`calendar.py`), Static content asset loader (`loader.py`).
- `hegemon/domain/`: Pure domain models (`models.py`, `world.py`, `situation.py`).
- `hegemon/sim/`:
  - `generator.py`: Deterministic initial world bootstrap and cap table distribution.
  - `invariants.py`: Strict invariant validator across all entities and conservation laws.
  - `ticks.py`: Cadence ticks (weekly operations, monthly finance, quarterly tax/dividends, annual mortality/succession/elections).
  - `engine.py`: Top-level step coordinator `step(world, cal, prng, content)`.
  - `capital_markets.py`: Price discovery, limit orders, institutional funds rebalancing.
  - `situations.py`: Multi-turn emergent dilemma generator and effect application.
  - `rivalry.py`: Nemesis arch-rival dynamic schemes and retaliations.
  - `meetings.py`: Bilateral personal dialogues and topic negotiations.
  - `corporate.py`: Executive market, M&A mergers, corporate solvency.
  - `dynasty.py`: Heir mentoring, family branches, holding vehicle cohesion.
  - `intelligence.py`: Rumors investigation and covert intelligence.
  - `market_warfare.py`: Supply chains and price warfare.
  - `procurement.py`: Public procurement tenders auction and contract awarding.
  - `media.py`: Media narrative campaigns and issue salience dynamics.
  - `npcs.py`: Autonomous NPC life goals and initiatives.
  - `campaign.py`: Scenario victory conditions, Hegemon Tier progression, and player guidance alerts.
  - `ai.py`: AI megacorporation strategic utility decisions.
  - `headless.py`: Multi-decade and century headless benchmark runner.
- `hegemon/app/`: Session orchestrator (`app.py`), Command hierarchy (`commands.py`).
- `hegemon/tui/`: Interactive Textual TUI (`app.py`).
- `hegemon/cli.py`: CLI entry point supporting both TUI (`hegemon`) and headless benchmark (`hegemon --headless`).
- `tests/`: Comprehensive Pytest test suite (`test_invariants.py`, `test_simulation.py`, `test_save_load.py`, `test_commands.py`).

### Go Engine (`internal/`, `cmd/`)
- `cmd/game/`: Application entry point supporting interactive TUI (`go run ./cmd/game`) and headless simulation benchmark (`go run ./cmd/game --headless --years 100 --seed 424242`).
- `internal/rng/`: Deterministic stateful pseudo-random number generator with snapshot serialization.
- `internal/calendar/`: Game time management (1 turn = 1 week; weekly, monthly, quarterly, and annual cadence).
- `internal/domain/`: Pure domain models and entity definitions.
- `internal/data/`: Static content loader, `go:embed` asset bundles, savegame encoder/decoder.
- `internal/sim/`: Simulation execution loop, causal sub-systems, AI decision engine, headless validation suite, sanity invariant checks.
- `internal/app/`: Game state manager, command execution, scenario bootstrap.
- `internal/tui/`: Bubble Tea v2 user interface, Lip Gloss themes, custom widgets, views, and modal dialogs.
- `content/`: Embedded JSON assets (countries, companies, technologies, laws, events, names, scenarios).

---

## Build, Test & Benchmark Commands

### Python Engine
```bash
# Activate virtual environment
source .venv/bin/activate

# Run complete test suite
pytest -v

# Run 100-year century headless simulation benchmark
hegemon --headless --years 100 --seed 424242

# Launch interactive Textual terminal game
hegemon
```

### Go Engine
```bash
# Formatting & Linting
gofmt -s -w .
go vet ./...

# Run Go test suite
go test -v ./...

# Run 100-year century headless simulation benchmark
go run ./cmd/game --headless --years 100 --seed 424242

# Launch interactive Bubble Tea terminal game
go run ./cmd/game
```

---

## Current Status & Definition of Done (DoD)
- **Go Engine**: supported game. All unit and integration tests pass (`go test ./...`); the 100-year headless benchmark is verified.
- **Python Engine**: legacy experiment. It is not part of the supported build and may not start without recreating its virtualenv.
- Full save/load roundtrip fidelity with zero data drift.
- Responsive TUI verified at 80×24, 120×36 and 160×40.
- Economy invariants: startup market share is scale-based, capex expands capacity/share, supply contracts renew, and tier progression starts at Tier I.

# HEGEMON // Dynasty, Capital & Statecraft

**HEGEMON** is a grand strategy, political-economic simulation, intelligence, and dynastic management game played entirely in the terminal.

Written from scratch in **Go**, powered by **Bubble Tea v2** and **Lip Gloss v2**, Hegemon places you at the helm of an ambitious individual striving to build a generational empire across decades and centuries.

---

## Core Pillars

1. **Systemic Causality**: Every decision triggers a cascade of real consequences across markets, public opinion, legislative chambers, rival boardrooms, and dynastic heirs.
2. **Autonomous AI Megacorporations**: Rival enterprises act according to personality profiles and multi-factor utility scoring—investing, acquiring, poaching, lobbying, and restructuring.
3. **Incomplete Information & Espionage**: Operate in the fog of economic and political war. Allocate intelligence networks to uncover competitor secrets, anticipate regulatory shifts, and counter industrial espionage.
4. **Dynasties & Succession**: Build a bloodline. Arrange marriages, raise heirs with distinct traits and ambitions, manage family trust funds, and transition control across generations.
5. **Macroeconomic & Political Engine**: Navigate interest rate cycles, inflation, supply chain chokepoints, parliament elections, antitrust probes, government defense contracts, and global trade wars.
6. **Scenario-Specific Dilemmas**: Each campaign opens with its own named startup, founder and signature crisis. The garage has a runway emergency, the fallen dynasty faces a creditor covenant, the prodigy confronts founder dilution, and the orbital hegemon survives a launch failure. No copy-pasted opening arcs.
7. **Executive Terminal TUI**: High-density, cyberpunk-infused corporate executive interface designed for intuitive navigation and deep command.

---

## Quick Start

### Prerequisites
- Go 1.22+ installed on your system.

### Build & Run
```bash
# Clone the repository
cd hegemon

# Run the interactive game
make run
# or: go run ./cmd/game

# Build a standalone binary
make build

# Run headless 100-year simulation benchmark
make benchmark
# or: go run ./cmd/game --headless --years 100 --seed 98765
```

### Run Tests
```bash
go test -v ./...
```

---

## Controls
- `Tab` / `Shift+Tab`: Cycle through primary navigation tabs (Dashboard, Corp, Markets, Intel, Politics, Dynasty, etc.)
- `1` - `9`: Jump directly to screen tabs
- `Up` / `Down` / `j` / `k`: Navigate lists and data tables
- `Enter` / `Space`: Select, inspect, or execute actions
- `n`: Advance 1 week (Next Turn)
- `N`: Advance 4 weeks (Fast Forward Month)
- `s`: Save game menu
- `B` / `Enter` na aba Política: Preparar proposta para a licitação selecionada
- `U` na aba Corporação: Emitir novas ações (diluição)
- `K` na aba Corporação: Articular moção de destituição do CEO / proxy fight (CTO, conselheiro ou ≥10%)
- `Z` / `M` na aba Corporação: Programa de segurança / campanha de marca corporativa
- `T` na aba Corporação: Contrato intercompany (consultoria, chips, componentes, marketing, segurança ou IP)
- `Y` na aba Corporação: Renegociar o pacote salarial do CEO
- `J` na aba Visão Geral: Sala de carreira (renunciar, assumir outra empresa ou fundar uma nova)
- `G` / `L` / `V` na aba Dinastia: Desviar caixa / lavar caixa dois / subornar conselheiro
- `U` na Visão Geral: Sala de defesa criminal (advogado, delação, provas, exílio, perdão)
- `[` / `]` na aba Política: Selecionar projeto de lei
- `O` / `P` na aba Política: Financiar apoio / oposição ao projeto selecionado
- `C` na aba Política: Doar ao partido no poder
- `X` / `x` na aba Visão Geral: Ciclar / executar contra-medida contra o arqui-rival
- `R` na aba Inteligência: Ciclar o rumor selecionado antes de investigar
- `?`: Abrir/fechar o manual de ajuda
- `q` / `Ctrl+C`: Sair do jogo

---

## Architecture Overview
```text
TUI (Bubble Tea v2, Lip Gloss v2)
  │
  ▼
Application Layer (Session, Command Bus)
  │
  ▼
Simulation Engine (Weekly, Monthly, Quarterly, Annual ticks)
  │
  ▼
Domain Models (Entities, Relations, World Graph)
  │
  ▼
Data & Storage (Embedded JSON, Save Game Manager, Deterministic RNG)
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [docs/SIMULATION.md](docs/SIMULATION.md) for in-depth technical documentation.

> **Interface:** the terminal UI is responsive from 80×24 to very wide terminals. Every screen uses the same display-width-aware layout system, with compact panels at 80 columns and multi-column dashboards at 120+.

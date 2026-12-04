# Simulation Engine Specification

## Time & Cadence
- **1 Turn = 1 Game Week**
- **Weekly Tick**: Operations processing, project progress, market share adjustments, intelligence surveillance, news generation.
- **Monthly Tick (4-4-5 fiscal cadence)**: Salary payroll, division revenue collection, interest payment deductions, inflation/macro adjustments. The third month of each quarter has five weeks, yielding exactly 52 weeks per year.
- **Quarterly Tick (every 13 weeks)**: Corporate tax filing, shareholder dividend distributions, board approval checks, credit rating reviews, sector demand re-indexing.
- **Annual Tick (every 52 weeks)**: Dynastic aging, child development, career progression, election simulation, GDP growth computation, technological paradigm shifts.

## Government Procurement

Governments issue deterministic quarterly tenders with finite annual budgets, deadlines, technical thresholds, and political-access requirements. Corporations submit binding bids under one of three strategies: lowest price, balanced technical/price, or technical excellence.

Adjudication scores observable systemic capacity:

$$S = 0.35T + 0.20G + 0.15C + 0.20P + L + E$$

Where $T$ is the combined corporate and proposed technical capability, $G$ is government access, $C$ is security/compliance capacity, $P$ is price competitiveness, $L$ is local sector presence, and $E$ is funded bid preparation. Falling below an edital threshold applies a proportional penalty rather than an artificial hard lock.

Winning creates a serialized multi-year government contract. Its annual value enters corporate revenue weekly and expires through the annual cadence.

## Mathematical Models & Formulations

### 1. Market Share Dynamics
Market share is never modified by arbitrary additive modifiers. Scale is the dominant term: a startup cannot capture the same share as a global conglomerate simply because its ratings are good.

$$\text{Scale}_i = \max(\text{TrailingRevenue}_i, \text{AnnualCapacity}_i)$$

$$\text{Competitive}_i = \left(\frac{\text{Quality}_i}{\text{Price}_i \cdot 70}\right)^{0.35} \times \left(\frac{\text{TechLevel}_i}{70}\right)^{0.25} \times \left(\frac{\text{Brand}_i}{70}\right)^{0.20} \times \left(\frac{\text{Distribution}_i}{70}\right)^{0.20}$$

$$\text{Power}_i = \text{Scale}_i \times \text{Competitive}_i$$

$$\text{MarketShare}_i = \frac{\text{Power}_i}{\sum_{j=1}^N \text{Power}_j} \times 100\%$$

Weekly revenue is the division's share of the country-sector demand pool multiplied by supply utilization, then capped by its annual production capacity. This means:

- a startup with a tiny revenue base gets a tiny share even in a huge market;
- capex that expands capacity is a real growth lever, because the company can serve more of its addressable demand;
- entering an empty market gives a high share but revenue is still capped by production capacity, so it cannot print money without investment.

### 2. Macroeconomic Cycle State Machine
Each nation operates on an economic cycle:
$$\text{Boom} \longleftrightarrow \text{Expansion} \longleftrightarrow \text{Stagnation} \longleftrightarrow \text{Recession} \longleftrightarrow \text{Depression} \longleftrightarrow \text{Recovery}$$

- **Interest Rates**: Adjusted by Central Banks using a Taylor-rule approximation balancing inflation and unemployment.
- **GDP Growth**: Influenced by capital investment, sector productivity, and global supply chain health.

### 3. AI Utility Scoring
Autonomous megacorporations make strategic decisions using a weighted multi-factor utility function:

$$U(\text{Action}) = w_{\text{profit}} \cdot \mathbb{E}[\Delta \text{Profit}] + w_{\text{growth}} \cdot \mathbb{E}[\Delta \text{Revenue}] + w_{\text{tech}} \cdot \Delta \text{TechAdvantage} - w_{\text{risk}} \cdot \text{RiskFactor} - w_{\text{debt}} \cdot \text{DebtRatio}$$

Coefficients $w$ vary dynamically based on the AI CEO's personality traits (e.g. *Aggressive*, *Cautious*, *Technocrat*, *Opportunist*).

### 4. Intelligence & Incomplete Information
Information is subject to confidence intervals and fog of war:
- Network budget allocation determines the width of estimation bands (e.g. $72\% \pm 15\%$ vs $72\% \pm 2\%$).
- High counterintelligence reduces foreign surveillance clarity and detects moles within your organization.

### 5. Capital Market Price Discovery

Every public corporation retains a bounded weekly OHLC/volume series. Price change combines the gap to fundamental value, macro cycle, market sentiment, deterministic noise and quarterly earnings surprise. Institutional funds own finite cash and shares; every fill transfers shares through the corporate cap table. Short positions retain collateral and aggregate exactly to reported short interest.

### 6. Physical Production

Sector definitions form a dependency graph. Long-term contracts consume a finite weekly supply-node capacity, transfer cash from buyer to supplier, and add delivered units to division inventory. Contracts renew automatically before expiry when a viable supplier exists. Missing or unreliable supply is covered by a cash-limited spot market, so a lost supplier cannot freeze a division forever. Inputs are consumed before revenue; the scarcest required input sets capacity utilization. Shocks alter supply indices and spot prices, then recover gradually.

### 7. State-Dependent Crisis Hazard

Procedural hazard rates are zero unless their causal precondition exists. Once eligible, the serialized PRNG determines whether pressure breaks in a given week. Choices settle cash, debt, ownership, trust, margins and board approval through application commands; risky options perform a reproducible roll and archive the outcome.

### 8. Strategic Guidance

Saved alert rules evaluate leverage, voting control, operating capacity, market/fundamental divergence, security, cash runway and insider exposure after weekly systems settle. Repeated alerts have an eight-week cooldown and a bounded 40-item history. Tutorial progression affects presentation only.

### 9. Narrative Director

Weekly dilemma selection is deterministic and state-aware:

- Each archetype has a 120-week novelty cooldown tracked in `SituationHistory`.
- Global pacing allows at most one new multi-stage prompt per week and caps prompts per 20-week window.
- Events are chosen by one weighted PRNG draw over eligible candidates: base probability × novelty (time since last run) × category diversity × contextual relevance (cash stress, tech lag).
- Scheduled triggers materialize consequences after a fixed delay and wait rather than being lost while another dilemma is pending.
- Missed deadlines escalate a multi-stage situation; only the final stage expires with a priced penalty.

### 10. Narrative Arcs

Six serialized arcs advance in chapters. Each chapter is a full `Situation` with the shared option/effect schema, linked by `ArcID`/`ArcChapter`. Resolving a chapter advances the arc state and schedules the next chapter after a gap; completion writes a chronicle entry and a strategic alert. Arc state, chapter history and scheduled triggers are part of the save format (version 5).

### 11. Self-Dealing & Governance Risk

`RelatedPartyRisk` is a conserved exposure score. Covert cash diversions add risk proportional to the amount relative to the company's revenue; disclosed transfers add less. Risk decays by one point every four weeks. Once exposure is high, `TickCorporateGovernance` draws a deterministic audit from the seeded PRNG and surfaces `SitEmbezzlementAudit`. Choices can repay from family cash, scapegoat the CFO, bribe with slush cash, or force the protagonist to resign. Ignoring the deadline produces a fine and forced resignation.

### 12. Intercompany Contracts

`IntercompanyContract` transfers a fixed weekly amount from buyer to seller for a service. The seller must be able to deliver (chips require a semiconductor division, marketing a media division, IP a technology base). The engine applies the real operational benefit (quality, inventory, brand, security, tech) and, for related parties, feeds governance risk. Fair value scales with buyer revenue; overpricing is the corruption surface. Contracts are serialized and settle weekly.

### 13. Legislative Pipeline

`ProcessLegislation` runs weekly. Every bill advances through proposed (8 weeks), committee (8) and floor (4). Floor support combines public/business support, targeted player lobbying, ruling-party corporate affinity, government access, macro conditions and media salience. At 50%+ the bill passes into `PassedLaws`; otherwise it is rejected. Passed laws are aggregated by `LawTotalsFor` and modify quarterly tax, monthly labor cost, R&D project cost and international expansion barriers. Empty chambers introduce new bills from content templates every 26 weeks.

### 14. Criminal Justice

`OpenCriminalCase` creates an investigation with evidence derived from embezzled value and governance risk. `TickJustice` advances investigation (8 weeks), prosecution (6) and trial (4), growing or reducing evidence through defense quality. A verdict at evidence-minus-defense/2 ≥ 55 produces a personal fine, a prison sentence and forced resignation; below it, acquittal. Commands cover defense counsel, plea bargains, evidence destruction, prosecutorial lobbying, exile and political pardon. Jail blocks executive actions; exile moves the protagonist and closes the case for 520 weeks.

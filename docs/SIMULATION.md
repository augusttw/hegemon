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
Market share is never modified by arbitrary additive modifiers. It is calculated by normalizing the competitive power of all active participants in a country-sector market:

$$\text{Power}_i = \left(\frac{\text{Quality}_i}{\text{Price}_i}\right)^{1.2} \times \text{TechLevel}_i^{1.4} \times \text{Brand}_i^{0.8} \times \text{Distribution}_i^{0.7}$$

$$\text{MarketShare}_i = \frac{\text{Power}_i}{\sum_{j=1}^N \text{Power}_j} \times 100\%$$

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

Sector definitions form a dependency graph. Long-term contracts consume a finite weekly supply-node capacity, transfer cash from buyer to supplier, and add delivered units to division inventory. Inputs are consumed before revenue; the scarcest required input sets capacity utilization. Shocks alter supply indices and spot prices, then recover gradually.

### 7. State-Dependent Crisis Hazard

Procedural hazard rates are zero unless their causal precondition exists. Once eligible, the serialized PRNG determines whether pressure breaks in a given week. Choices settle cash, debt, ownership, trust, margins and board approval through application commands; risky options perform a reproducible roll and archive the outcome.

### 8. Strategic Guidance

Saved alert rules evaluate leverage, voting control, operating capacity, market/fundamental divergence, security, cash runway and insider exposure after weekly systems settle. Repeated alerts have an eight-week cooldown and a bounded 40-item history. Tutorial progression affects presentation only.

# Simulation Engine Specification

## Time & Cadence
- **1 Turn = 1 Game Week**
- **Weekly Tick**: Operations processing, project progress, market share adjustments, intelligence surveillance, news generation.
- **Monthly Tick (every 4 weeks)**: Salary payroll, division revenue collection, interest payment deductions, inflation/macro adjustments.
- **Quarterly Tick (every 13 weeks)**: Corporate tax filing, shareholder dividend distributions, board approval checks, credit rating reviews, sector demand re-indexing.
- **Annual Tick (every 52 weeks)**: Dynastic aging, child development, career progression, election simulation, GDP growth computation, technological paradigm shifts.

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

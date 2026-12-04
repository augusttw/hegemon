# Game Design Document

## 1. High Concept & Fantasy
**Hegemon** is a sandbox of emergent power. You embody a single individual starting in a rapidly evolving world. Over decades and across generations of heirs, you build a financial empire, seed multi-generational family dynastic trusts, acquire rival companies, orchestrate corporate takeovers, direct political lobbying, steer media agendas, manage corporate espionage networks, and survive global crises.

## 2. Core Pillars

### I. The Cycle of Power
- **Money Buys Capacity**: Capital enables hiring prodigies, financing breakthrough R&D labs, and expanding distribution networks.
- **Capacity Produces Options**: Technical and organizational strength allows swift product pivots, M&A acquisitions, and global expansion.
- **Relationships Produce Access**: Cultivating contacts in ministries and banks yields low-interest debt, public procurement contracts, and advance regulatory intelligence.
- **Information Reduces Uncertainty**: Covert intelligence networks uncover competitor R&D pipelines, hostile bids, and impending interest rate shifts before they hit the press.
- **Technology Shifts Markets**: Breakthrough inventions disrupt mature sectors, creating new market opportunities and rendering legacy operations obsolete.
- **Markets Shift Politics**: Mass layoffs or economic booms tilt parliamentary elections and shape regulatory climates.
- **Politics Alters Markets**: Antitrust legislation, corporate tax reforms, and tariffs fundamentally alter profit margins and competitive barriers.
- **Families Anchor Dynasties**: Heirs inherit your empire, but bring distinct ambitions, competencies, and rivalries.

### II. The Five Spheres of Influence
1. **Corporate & Financial**: Megacorporation divisions, product development, debt structuring, M&A takeovers, stock issuance, board control.
2. **Dynastic & Personal**: Marriage, raising children, trait inheritance, family trust funds, internal succession disputes, retirement, and legacy wills.
3. **Intelligence & Espionage**: 5-pillar intelligence network, early-warning estimation intervals, counterespionage audits, and security operations.
4. **Politics & Statecraft**: Parliamentary seat distribution, election polling, legislative lobbying, campaign donations, state contracts, and regulatory capture.
5. **Media & Public Agenda**: Ownership of press outlets, manipulation of *issue salience* (directing public focus toward cost of living, tech regulation, national defense, or jobs).

## 3. Playable Scenarios
- **The Garage Startup (2032)**: Young engineer/entrepreneur, $80k starting capital, 2 employees, intense market competition.
- **The Fallen Dynasty (2030)**: Heir to an aging conglomerate weighed down by debt, fractured family board members, and legacy technology.
- **Corporate Prodigy (2035)**: Brilliant minority shareholder in a high-growth AI firm seeking to overthrow the founder in a board coup.
- **Hostile World (2038)**: Navigating global stagflation, mineral embargoes, and international sanctions.
- **Technological Frontier (2031)**: Racing to pioneer quantum computing and synthetic biology ahead of rival giants.
- **Small Nation Titan (2033)**: Dominating the domestic market of a small nation and expanding internationally against global behemoths.
- **Open Sandbox**: Full customization of country, initial background, traits, wealth, and starting year.

## 4. Campaign Mandates

Every scenario carries three persistent mandates. They are executable design rules, not flavor text: each requirement reads a conserved or causally simulated world value such as valuation, debt repaid, voting ownership, consecutive positive-cash weeks, international divisions, technology, market leadership, or dynastic generations.

- Progress is evaluated after every weekly simulation step and immediately after player commands.
- Multi-part mandates require every condition to be true; for example, an IPO mandate can require both public listing and a minimum valuation.
- Completion is permanent, recorded in the dynasty chronicle, published to the news archive, and preserved by save/load.
- Mandates grant no arbitrary attribute bonuses. Their reward is strategic recognition and eventual scenario completion; the player must create the required state through the underlying systems.
- Scenario-specific initial conditions are authoritative. A minority-shareholder scenario, for example, initializes the cap table with the declared minority stake while preserving exactly 100% of outstanding shares.

## 5. Scenario Identity

Scenarios alter the actual starting world rather than merely changing their introductory text. Initial sector, executive role, ownership, revenue, margin, workforce, technology, brand, security, political access, and unlocked research are content-driven. The Corporate Prodigy begins as a 28% minority CTO opposed by a founder-CEO; Biotech begins with a scientific patent base; Aerospace begins with orbital capability; the Fallen Dynasty carries an old logistics operation and weak technology.

## 6. Public Procurement

The political sphere produces open government tenders that connect statecraft to operating economics. Bid strategy creates a real trade-off among margin, price score, technical ambition, and preparation cost. Rival corporations bid according to their strategic personalities. Awards become finite multi-year revenue contracts, are visible in the political interface, and can satisfy scenario mandates across sovereign countries.

## 7. Dynastic Continuity

Succession follows the will when a qualified adult heir exists, otherwise selects the strongest living adult family member deterministically. If only a minor remains, the House enters a council regency instead of ending immediately; full authority transfers at age 18. Succession is triggered by the protagonist's death regardless of their current corporate office, preventing board politics or migrated saves from breaking the dynasty chain.

## 8. Living Empire Systems

The exchange separates fundamental value from price. Earnings surprises, macro conditions, sentiment, institutional mandates, limit orders and short interest produce a deterministic weekly tape. Intelligence can improve a trade thesis, but material informed trades leave a regulatory footprint.

Operations require physical inputs. Supplier reliability, inventory and sanctions determine capacity utilization before revenue is earned. Media outlets likewise have price, cash flow, reach and credibility: ownership buys agenda-setting capacity, not guaranteed public obedience. Four outlets compete per media market instead of two identical wire services.

Executives are persistent people with salaries, equity, morale and outside options. Acquisitions pass through diligence, finance, antitrust and shareholder approval, then spend a year integrating cultures and realizing synergies. Dynastic holdings protect control from succession fragmentation while creating family blocs capable of dissent.

Procedural crises are conditional pressure releases. A breach requires weak security; a recall requires poor quality; a liquidity run requires leverage and inadequate cash. The seeded PRNG controls timing and uncertain outcomes, while the player's prior decisions create the underlying exposure.

The command center exposes these systems through saved early-warning rules, contextual onboarding and comparison with the strongest rival. Alerts observe state and never grant modifiers.

## 9. Narrative Director & Multi-Chapter Arcs

Content is not selected by a flat per-week coin flip. A deterministic narrative director scores eligible dilemmas by causal preconditions, novelty (per-archetype cooldown and global prompt pacing), actor continuity and state relevance. The same archetype cannot grind the player every few weeks, and events are weighted toward the player's actual situation.

Six serialized arcs (nemesis ascension, state capture, the bubble, succession war, tech race, foreign shadow) advance through chapters over decades. Choices write into the world, schedule follow-up consequences and end in a permanent chronicle outcome. A content linter enforces that every declared effect key maps to a domain field and is applied by the resolver, so choices can no longer silently do nothing.

## 10. Consequence Chains

Situations and events can schedule future triggers (`rival_acquired_startup`, regulator escalation, nemesis retaliation). Multi-stage dilemmas escalate when a deadline is missed instead of expiring with a generic message. Declining an opportunity has a follow-up; ignoring a crisis has a priced outcome; risk consequences are specific to each option.

## 11. Self-Dealing, Careers & Intercompany Commerce

The protagonist is not permanently welded to one company. A career room allows resigning the CEO seat while retaining shares and a board chair, taking over another company through majority control or a funded board vote, or founding a new private company with personal capital.

Corporate cash can be moved to the dynasty through disclosed related-party transfers or covert diversions into a slush fund. Disclosed transfers require board support and create a paper trail; covert ones build forensic exposure. High governance risk triggers a forensic audit with real choices: repay, scapegoat the CFO, bribe the auditor, or resign before the regulator arrives. The slush fund can be laundered into personal wealth or used to buy board loyalty without corporate minutes.

Companies can also contract each other for consulting, industrial components, chips, marketing, security and IP licensing. Each contract transfers real cash weekly and delivers a physical or operational benefit. When the seller is under player influence, the contract becomes a related-party transaction: disclosed deals need board approval, covert deals can drain a company into another one you own, and prices far above the arm's-length rate feed the same audit system.

## 12. Living Legislature & Elections

Bills are no longer decorative content. Each parliament copies authored law templates into a live pipeline: proposed → committee → floor → vote. Support is a function of public and business backing, the ruling party's corporate affinity, your government access, macro conditions (growth, unemployment, inflation), media salience and targeted lobbying. Passing a law writes it into the statute book and changes effective tax, R&D subsidy, market barriers and labor costs for every company in that country. Empty chambers introduce new bills over time from the authored templates.

Elections are no longer a random walk. Incumbents are rewarded for growth and punished for unemployment, inflation and corruption salience; challengers gain when the economy deteriorates. Corporate government access and party donations shift the result. The winning party changes the government that decides bill support and pardons.

## 13. Criminal Justice, Exile & Pardon

A serious audit failure can become a criminal case. The prosecution builds evidence over investigation, formal charges and trial. The player can fund a defense, negotiate a plea bargain, destroy evidence with slush cash, lobby the prosecutor, flee into political exile or seek a pardon from a friendly government. Conviction produces a personal fine, a prison sentence, forced resignation and lasting reputational damage. While jailed, executive actions (assuming a company, founding one, signing contracts, renegotiating pay) are blocked. Exile closes the case but strips government access and moves the dynasty abroad for a decade.

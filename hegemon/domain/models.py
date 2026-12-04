"""Core domain models for Hegemon."""
import math
from typing import Any
from pydantic import BaseModel, Field
from hegemon.domain.situation import SituationOptionEffects


class AttributeSet(BaseModel):
    """Core competencies (0 to 100)."""
    intelligence: int = 50
    charisma: int = 50
    ambition: int = 50
    discipline: int = 50
    creativity: int = 50
    leadership: int = 50
    negotiation: int = 50
    finance: int = 50
    administration: int = 50
    technology: int = 50
    politics: int = 50
    network: int = 50

    def clamp(self) -> None:
        for field in self.model_fields:
            val = getattr(self, field)
            setattr(self, field, max(0, min(100, val)))

    def overall_score(self) -> int:
        vals = [getattr(self, f) for f in self.model_fields]
        return sum(vals) // len(vals)


class PersonalGoal(BaseModel):
    """Personal ambition or life goal."""
    type: str = "Acumular Fortuna Pessoal"
    target_id: str = ""
    target_name: str = ""
    description: str = ""
    progress_pct: float = 0.0
    urgency: int = 5  # 1 to 10
    is_completed: bool = False


class MemoryFact(BaseModel):
    """Biographical memory and relationship consequences."""
    id: str
    type: str  # Promovido, Demitido, Ajudado em Crise, Traído, etc.
    description: str
    year: int
    week: int
    with_person_id: str = ""
    with_corp_id: str = ""
    impact_trust: int = 0
    impact_loyalty: int = 0
    impact_rivalry: int = 0
    impact_respect: int = 0


class EmploymentContract(BaseModel):
    """Executive employment terms."""
    corp_id: str
    role: str
    annual_salary: int = 500_000
    target_bonus_pct: float = 0.20
    signing_bonus: int = 0
    equity_grant_shares: int = 0
    remaining_weeks: int = 156
    morale: int = 75  # 0 to 100
    performance_rating: int = 70  # 0 to 100


class Person(BaseModel):
    """Persistent individual with personality, memory, and agency."""
    id: str
    first_name: str
    last_name: str
    gender: str = "M"
    birth_year: int = 2000
    age: int = 30
    country_id: str = "country_aethelgard"
    family_id: str = ""
    spouse_id: str = ""
    father_id: str = ""
    mother_id: str = ""
    children_ids: list[str] = Field(default_factory=list)
    wealth: int = 100_000
    salary: int = 100_000
    health: int = 90  # 0 to 100
    energy: int = 85  # 0 to 100
    public_trust: int = 60  # 0 to 100
    role: str = "Operador Independente"
    employer_corp_id: str = ""
    position_title: str = ""
    is_alive: bool = True
    death_year: int | None = None
    death_cause: str = ""
    traits: list[str] = Field(default_factory=list)
    attributes: AttributeSet = Field(default_factory=AttributeSet)
    biography: str = ""
    secrets: list[str] = Field(default_factory=list)
    goal: PersonalGoal = Field(default_factory=PersonalGoal)
    memories: list[MemoryFact] = Field(default_factory=list)
    contract: EmploymentContract | None = None

    @property
    def full_name(self) -> str:
        if not self.last_name:
            return self.first_name
        if not self.first_name:
            return self.last_name
        return f"{self.first_name} {self.last_name}"

    def has_trait(self, trait: str) -> bool:
        return trait in self.traits

    def add_child(self, child_id: str) -> None:
        if child_id not in self.children_ids:
            self.children_ids.append(child_id)

    def add_memory(self, fact: MemoryFact) -> None:
        self.memories.insert(0, fact)
        if len(self.memories) > 20:
            self.memories = self.memories[:20]


class SuccessionWill(BaseModel):
    """Will defining succession and distribution of assets."""
    primary_heir_id: str = ""
    trust_pct: float = 20.0
    heir_share_pct: float = 80.0


class HoldingCompany(BaseModel):
    """Dynastic holding vehicle to centralize voting power."""
    id: str
    name: str
    chair_person_id: str
    voting_policy: str = "Unânime"
    jurisdiction_id: str = "country_aethelgard"
    governance_cohesion: int = 80
    founded_year: int = 2030


class FamilyBranch(BaseModel):
    """Internal branch of the dynasty."""
    id: str
    name: str
    founder_person_id: str
    member_ids: list[str] = Field(default_factory=list)
    loyalty: int = 70
    ambition: int = 50
    voting_stance: str = "Alinhado"


class MarriageContract(BaseModel):
    """Prenuptial dynastic agreement."""
    person_a_id: str
    person_b_id: str
    spouse_inheritance_pct: float = 0.50
    family_asset_lock: bool = True


class HeirTraining(BaseModel):
    """Active mentoring curriculum for an heir."""
    heir_id: str
    focus_attribute: str
    mentor_person_id: str = ""
    progress_weeks: int = 0
    total_weeks: int = 52


class DynasticMarriageOffer(BaseModel):
    """Alliance proposal between prominent families."""
    id: str
    from_family_id: str
    from_family_name: str
    offered_person_id: str
    target_person_id: str
    dowry_cash: int = 0
    prestige_gain: int = 15
    expires_weeks: int = 8


class DynastyScandal(BaseModel):
    """Active dynastic scandal eroding prestige and public trust."""
    id: str
    title: str
    description: str
    involved_person_id: str
    severity: int = 50  # 0 to 100
    weeks_remaining: int = 12
    is_suppressed: bool = False


class Family(BaseModel):
    """Dynastic house and bloodline."""
    id: str
    surname: str
    origin_country_id: str
    head_person_id: str
    prestige: int = 50  # 0 to 100
    trust_fund_cash: int = 1_000_000
    member_ids: list[str] = Field(default_factory=list)
    founding_year: int = 2030
    generations_count: int = 1
    estate_taxes_paid: int = 0
    will: SuccessionWill = Field(default_factory=SuccessionWill)
    holding: HoldingCompany | None = None
    branches: list[FamilyBranch] = Field(default_factory=list)
    marriage_contracts: list[MarriageContract] = Field(default_factory=list)

    def add_member(self, person_id: str) -> None:
        if person_id not in self.member_ids:
            self.member_ids.append(person_id)

    def deposit_trust(self, amount: int) -> None:
        if amount > 0:
            self.trust_fund_cash += amount
            self.prestige = min(100, self.prestige + int(amount // 50_000_000))


class BankInstitution(BaseModel):
    """Commercial / merchant lending institution."""
    id: str
    name: str
    country_id: str
    base_rate: float
    min_rating: str
    max_loan_cap: int
    description: str


def get_available_banks() -> list[BankInstitution]:
    return [
        BankInstitution(
            id="bank_vanguard",
            name="Vanguard Sovereign Bancorp",
            country_id="country_seraphis",
            base_rate=0.038,
            min_rating="AA",
            max_loan_cap=500_000_000,
            description="Banco mercante soberano de primeira linha; exige balanço sólido e rating AA.",
        ),
        BankInstitution(
            id="bank_seraphis",
            name="Seraphis Merchant Credit",
            country_id="country_seraphis",
            base_rate=0.048,
            min_rating="A",
            max_loan_cap=250_000_000,
            description="Crédito corporativo ágil para P&D e expansão industrial.",
        ),
        BankInstitution(
            id="bank_oryx",
            name="Oryx Sovereign Wealth Fund",
            country_id="country_oryx",
            base_rate=0.062,
            min_rating="BBB",
            max_loan_cap=400_000_000,
            description="Fundo soberano petroquímico; financia grandes obras de capital intensivo.",
        ),
        BankInstitution(
            id="bank_vandoria",
            name="Vandoria Syndicate Capital",
            country_id="country_vandoria",
            base_rate=0.089,
            min_rating="B",
            max_loan_cap=150_000_000,
            description="Crédito emergencial sem exigência de garantias reais; juros elevados.",
        ),
    ]


class DebtLine(BaseModel):
    """Formal credit obligation."""
    id: str
    creditor_name: str
    creditor_id: str
    principal: int
    interest_rate: float
    maturity_weeks: int
    credit_rating: str = "A"
    is_family_loan: bool = False


class Product(BaseModel):
    """A marketable product created by a division."""
    id: str
    division_id: str
    name: str
    category: str
    quality: float = 60.0  # 0 to 100
    unit_cost: float = 100.0
    unit_price: float = 150.0
    innovation: float = 60.0
    reputation: float = 50.0
    lifespan_weeks: int = 104


class Division(BaseModel):
    """Operational business division within a country & sector."""
    id: str
    corp_id: str
    name: str
    country_id: str
    sector_id: str
    revenue: int = 0
    operating_expense: int = 0
    profit_margin: float = 0.20
    quality_rating: float = 60.0
    tech_advantage: float = 50.0
    brand_power: float = 50.0
    distribution_reach: float = 50.0
    employee_count: int = 50
    manager_person_id: str = ""
    pricing_strategy: str = "Competitivo (Equilibrado)"
    products: list[Product] = Field(default_factory=list)
    input_inventory: dict[str, float] = Field(default_factory=dict)
    input_requirements: dict[str, float] = Field(default_factory=dict)
    capacity_utilization: float = 100.0
    supply_risk: float = 0.0


class EquityQuote(BaseModel):
    """Weekly market price quote on the exchange."""
    total_week: int
    year: int
    week_of_year: int
    open: float
    high: float
    low: float
    close: float
    fundamental_price: float
    volume: int
    sentiment: float


class EarningsReport(BaseModel):
    """Fiscal quarter earnings report."""
    year: int
    quarter: int
    revenue: int
    net_income: int
    expected_income: int
    surprise_pct: float
    post_market_move: float
    management_guidance: int = 0


class InstitutionalFund(BaseModel):
    """Autonomous institutional investment fund."""
    id: str
    name: str
    country_id: str
    strategy: str = "Valor & Dividendos"
    cash: int = 50_000_000
    holdings: dict[str, int] = Field(default_factory=dict)  # corp_id -> shares
    risk_tolerance: float = 0.5
    activism: int = 50


class StockOrder(BaseModel):
    """Resting limit order on the capital exchange."""
    id: str
    owner_id: str
    corp_id: str
    side: str  # buy or sell
    shares: int
    limit_price: float
    created_week: int
    expires_week: int
    status: str = "Active"


class ShortPosition(BaseModel):
    """Short equity position against a corporation."""
    owner_id: str
    corp_id: str
    shares: int
    entry_price: float
    collateral: int
    opened_week: int
    borrow_fee_pct: float = 0.03


class MergerDeal(BaseModel):
    """Multi-week corporate acquisition deal."""
    id: str
    acquirer_corp_id: str
    target_corp_id: str
    offer_value: int
    cash_portion: int
    debt_portion: int
    offer_premium_pct: float
    stage: str = "Due Diligence"
    stage_weeks_remaining: int = 4
    diligence_quality: int = 60
    hidden_liabilities: int = 0
    antitrust_risk: int = 20
    culture_compatibility: int = 70
    integration_progress: float = 0.0
    target_synergy_annual: int = 0
    realized_synergy_annual: int = 0
    required_divest_sector: str = ""
    failure_reason: str = ""
    created_week: int = 0


class HostileTenderOffer(BaseModel):
    """Hostile takeover bid bypassing management."""
    id: str
    acquirer_corp_id: str
    target_corp_id: str
    offer_price_per_share: float
    target_shares: int
    acquired_shares: int = 0
    weeks_remaining: int = 8
    is_active: bool = True
    board_resistance_pct: float = 50.0


class BoardMember(BaseModel):
    """Director on the corporate board."""
    person_id: str
    seat_title: str = "Diretor Executivo"
    shares_owned: int = 0
    loyalty: int = 60  # 0 to 100
    approval: int = 60  # 0 to 100
    is_player: bool = False
    preference: str = "Crescimento & M&A Agressivo"
    personality: str = "Technocrat"
    demands: str = ""
    last_vote_rationale: str = ""
    representing_id: str = ""
    is_activist: bool = False


class BoardProposal(BaseModel):
    """Formal resolution submitted to the Board of Directors."""
    id: str
    type: str
    title: str
    description: str
    cost: int = 0
    expected_benefit: str = ""
    target_id: str = ""
    target_name: str = ""
    passed: bool = False
    votes_for: int = 0
    votes_against: int = 0
    total_weight_for: float = 0.0
    total_weight_agst: float = 0.0
    director_decisions: dict[str, str] = Field(default_factory=dict)
    director_reasons: dict[str, str] = Field(default_factory=dict)


class RDProject(BaseModel):
    """Active research project."""
    id: str = ""
    tech_id: str
    tech_name: str
    sector_id: str
    total_weeks: int
    remaining_weeks: int
    weekly_funding: int
    total_invested: int = 0
    progress_pct: float = 0.0


class Corporation(BaseModel):
    """Corporate entity with balance sheet, cap table, and governance."""
    id: str
    name: str
    ticker: str
    country_id: str
    ceo_id: str = ""
    coo_id: str = ""
    cfo_id: str = ""
    cto_id: str = ""
    is_publicly_traded: bool = False
    is_bankrupt: bool = False
    valuation: int = 10_000_000
    share_price: float = 10.0
    fundamental_value: int = 10_000_000
    previous_close: float = 10.0
    weekly_volume: int = 0
    volatility: float = 0.05
    market_sentiment: float = 50.0
    total_shares: int = 1_000_000
    short_interest_shares: int = 0
    cap_table: dict[str, int] = Field(default_factory=dict)  # entity_id -> shares
    cash: int = 2_000_000
    total_debt: int = 0
    debt_facilities: list[DebtLine] = Field(default_factory=list)
    weekly_revenue: int = 100_000
    weekly_opex: int = 80_000
    weekly_net_income: int = 20_000
    annual_revenue: int = 0
    annual_net_income: int = 0
    quarter_revenue: int = 0
    quarter_net_income: int = 0
    dividends_paid: int = 0
    dividend_payout_pct: float = 0.0
    expected_quarterly_income: int = 0
    public_trust: int = 60
    gov_access: int = 50
    brand_rating: int = 50
    tech_rating: int = 60
    security_rating: int = 50
    counter_intel_rating: int = 50
    credit_rating: str = "A"
    personality: str = "Technocrat"
    description: str = ""
    parent_corp_id: str = ""
    poison_pill_active: bool = False
    white_knight_corp_id: str = ""
    golden_parachute_cost: int = 0
    insolvency_weeks: int = 0
    under_judicial_recovery: bool = False
    divisions: list[Division] = Field(default_factory=list)
    active_rd_projects: list[RDProject] = Field(default_factory=list)
    unlocked_tech_ids: list[str] = Field(default_factory=list)
    board: list[BoardMember] = Field(default_factory=list)
    price_history: list[EquityQuote] = Field(default_factory=list)
    earnings_history: list[EarningsReport] = Field(default_factory=list)

    def add_division(self, d: Division) -> None:
        if not d.country_id:
            d.country_id = self.country_id
        self.divisions.append(d)

    def find_division_by_sector(self, sector_id: str) -> Division | None:
        for d in self.divisions:
            if d.sector_id == sector_id:
                return d
        return None

    def find_division_by_sector_and_country(self, sector_id: str, country_id: str) -> Division | None:
        for d in self.divisions:
            if d.sector_id == sector_id:
                if d.country_id == country_id or (not d.country_id and self.country_id == country_id):
                    return d
        return None

    def has_unlocked_tech(self, tech_id: str) -> bool:
        return tech_id in self.unlocked_tech_ids

    def calculate_total_employees(self) -> int:
        return sum(d.employee_count for d in self.divisions)

    def recalculate_debt_total(self) -> None:
        self.total_debt = sum(d.principal for d in self.debt_facilities)

    def recalculate_valuation(self) -> None:
        self.recalculate_debt_total()
        base_multiple = 12.0
        tech_bonus = float(self.tech_rating) * 0.1
        brand_bonus = float(self.brand_rating) * 0.05
        multiple = base_multiple + tech_bonus + brand_bonus

        if self.annual_net_income != 0:
            annualized_net = self.annual_net_income
        elif self.weekly_net_income != 0:
            annualized_net = self.weekly_net_income * 52
        else:
            annualized_net = int(self.weekly_revenue * 52 * 0.20)

        raw_val = int(annualized_net * multiple)
        book_value = self.cash - self.total_debt
        for d in self.divisions:
            book_value += int(d.revenue * 1.5)

        final_val = max(raw_val, book_value, 500_000)
        self.fundamental_value = final_val

        if self.total_shares > 0:
            fundamental_price = float(self.fundamental_value) / float(self.total_shares)
            if not self.is_publicly_traded or self.share_price <= 0:
                self.share_price = fundamental_price
            if math.isnan(self.share_price) or self.share_price < 0.01:
                self.share_price = 0.01
            if self.is_publicly_traded:
                self.valuation = int(self.share_price * self.total_shares)
            else:
                self.valuation = self.fundamental_value
        else:
            self.valuation = self.fundamental_value

    def get_shareholder_pct(self, entity_id: str) -> float:
        if self.total_shares <= 0:
            return 0.0
        shares = self.cap_table.get(entity_id, 0)
        return (shares / self.total_shares) * 100.0

    def evaluate_credit_rating(self) -> str:
        if self.valuation <= 0:
            return "CCC"
        leverage = float(self.total_debt) / float(self.valuation)
        annual_rev = float(self.weekly_revenue * 52)
        if leverage > 0.80 or (annual_rev > 0 and float(self.total_debt) / annual_rev > 4.0):
            return "CCC"
        if leverage > 0.60 or (annual_rev > 0 and float(self.total_debt) / annual_rev > 3.0):
            return "B"
        if leverage > 0.40 or (annual_rev > 0 and float(self.total_debt) / annual_rev > 2.0):
            return "BBB"
        if leverage > 0.20 or (annual_rev > 0 and float(self.total_debt) / annual_rev > 1.0):
            return "A"
        if leverage > 0.05:
            return "AA"
        return "AAA"

    def max_borrowing_capacity(self) -> int:
        cap_val = int(self.valuation * 0.55)
        cap_rev = int(self.weekly_revenue * 52 * 1.5)
        return max(cap_val, cap_rev, 10_000_000)

    def transfer_shares(self, from_id: str, to_id: str, shares: int) -> None:
        if shares <= 0:
            raise ValueError(f"Quantidade de ações transferidas deve ser positiva: {shares}")
        current = self.cap_table.get(from_id, 0)
        if current < shares:
            raise ValueError(f"Saldo insuficiente de ações: tem {current}, solicitado {shares}")
        self.cap_table[from_id] -= shares
        if self.cap_table[from_id] == 0 and from_id not in (self.ceo_id, "Public Float", "Institutional"):
            del self.cap_table[from_id]
        self.cap_table[to_id] = self.cap_table.get(to_id, 0) + shares

    def issue_new_shares(self, to_id: str, shares: int, capital_raised: int) -> None:
        if shares <= 0:
            raise ValueError("Quantidade de ações emitidas deve ser positiva")
        self.total_shares += shares
        self.cap_table[to_id] = self.cap_table.get(to_id, 0) + shares
        self.cash += capital_raised
        self.recalculate_valuation()

    def buyback_shares(self, from_id: str, shares: int, total_cost: int) -> None:
        if shares <= 0:
            raise ValueError("Quantidade para recompra deve ser positiva")
        if self.cap_table.get(from_id, 0) < shares:
            raise ValueError(f"Ações insuficientes em {from_id}")
        if self.cash < total_cost:
            raise ValueError(f"Caixa insuficiente: tem ${self.cash}, necessário ${total_cost}")
        self.cap_table[from_id] -= shares
        if self.cap_table[from_id] == 0 and from_id not in (self.ceo_id, "Public Float", "Institutional"):
            del self.cap_table[from_id]
        self.total_shares -= shares
        self.cash -= total_cost
        self.recalculate_valuation()

    def evaluate_board_proposal(self, p: BoardProposal) -> None:
        p.director_decisions = {}
        p.director_reasons = {}
        p.votes_for = 0
        p.votes_against = 0
        p.total_weight_for = 0.0
        p.total_weight_agst = 0.0

        total_shares = sum(m.shares_owned for m in self.board)
        if total_shares <= 0:
            total_shares = max(1, len(self.board))

        for m in self.board:
            weight = (m.shares_owned / total_shares) * 100.0 if m.shares_owned > 0 else (100.0 / max(1, len(self.board)))

            if m.is_player:
                p.director_decisions[m.person_id] = "A FAVOR"
                p.director_reasons[m.person_id] = "Voto afirmativo do Fundador/Patriarca."
                p.votes_for += 1
                p.total_weight_for += weight
                m.last_vote_rationale = "Apoiou resolução autoral."
                continue

            score = (m.approval - 50) + (m.loyalty - 50) // 2

            if p.type == "Grande Aquisição Corporativa / M&A":
                if m.preference in ("Crescimento & M&A Agressivo", "Guerra de Preços & Domínio de Mercado"):
                    score += 35
                elif m.preference == "Conservadorismo & Desalavancagem":
                    score -= 30
                if self.cash < p.cost:
                    score -= 40
            elif p.type == "Emissão de Grande Linha de Dívida":
                if m.preference == "Conservadorismo & Desalavancagem":
                    score -= 45
                elif m.preference == "Crescimento & M&A Agressivo":
                    score += 20
                if (self.total_debt + p.cost) / (self.valuation + 1) > 0.60:
                    score -= 40
            elif p.type == "Expansão para Novo Setor / País":
                if m.preference in ("Crescimento & M&A Agressivo", "Inovação Tecnológica & P&D"):
                    score += 30
                elif m.preference == "Conservadorismo & Desalavancagem":
                    score -= 20
            elif p.type == "Abertura de Capital na Bolsa (IPO)":
                if m.preference in ("Dividendos & Liquidez aos Acionistas", "Crescimento & M&A Agressivo"):
                    score += 40
            elif p.type == "Alteração da Política de Dividendos":
                if m.preference == "Dividendos & Liquidez aos Acionistas":
                    score += 45
                else:
                    score += 10
            elif p.type == "Emissão Primária de Ações (Aumento de Capital)":
                if m.preference in ("Crescimento & M&A Agressivo", "Inovação Tecnológica & P&D"):
                    score += 35
                elif m.preference == "Conservadorismo & Desalavancagem":
                    score -= 20
            elif p.type == "Autorização de Recompra de Ações (Buyback)":
                if m.preference in ("Dividendos & Liquidez aos Acionistas", "Conservadorismo & Desalavancagem"):
                    score += 40
                if self.cash < p.cost:
                    score -= 40
            elif p.type == "Adoção de Poison Pill (Defesa Anti-Takeover)":
                if m.approval >= 50:
                    score += 30
                else:
                    score -= 15
            elif p.type == "Venda / Desinvestimento de Subsidiária":
                if m.preference == "Conservadorismo & Desalavancagem" or self.cash < 0:
                    score += 35
                else:
                    score -= 20
            elif p.type == "Destituição / Mudança na Diretoria Executiva":
                score += (50 - m.approval)

            if score >= 0:
                p.director_decisions[m.person_id] = "A FAVOR"
                reason = f"Aprovado com base em {m.preference} (Aprovação: {m.approval}%)."
                p.director_reasons[m.person_id] = reason
                m.last_vote_rationale = reason
                p.votes_for += 1
                p.total_weight_for += weight
            else:
                p.director_decisions[m.person_id] = "CONTRA"
                reason = f"Rejeitado: Conflito com diretriz de {m.preference} (Aprovação: {m.approval}%)."
                p.director_reasons[m.person_id] = reason
                m.last_vote_rationale = reason
                p.votes_against += 1
                p.total_weight_agst += weight

        p.passed = p.total_weight_for > 50.0


class CompetitorProfile(BaseModel):
    """Operational profile of a competitor in a market."""
    corp_id: str
    price_level: float = 1.0
    quality_rating: float = 60.0
    tech_advantage: float = 50.0
    brand_power: float = 50.0
    distribution_reach: float = 50.0


class Market(BaseModel):
    """Specific sector market in a given country."""
    country_id: str
    sector_id: str
    annual_market_size: int = 1_000_000_000
    growth_rate: float = 0.05
    competition_intensity: float = 0.5
    regulatory_barrier: float = 0.2
    tax_rate: float = 0.25
    labor_cost_index: float = 1.0
    market_shares: dict[str, float] = Field(default_factory=dict)  # corp_id -> percentage

    def recalculate_market_shares(self, competitors: list[CompetitorProfile]) -> None:
        if not competitors:
            self.market_shares = {}
            return

        power_map = {}
        total_power = 0.0

        for c in competitors:
            price = max(0.05, c.price_level)
            quality = max(1.0, c.quality_rating)
            tech = max(1.0, c.tech_advantage)
            brand = max(1.0, c.brand_power)
            dist = max(1.0, c.distribution_reach)

            qp_ratio = quality / price
            power = (qp_ratio ** 1.2) * ((tech / 10.0) ** 1.4) * ((brand / 10.0) ** 0.8) * ((dist / 10.0) ** 0.7)
            power = max(0.001, power)
            power_map[c.corp_id] = power
            total_power += power

        new_shares = {}
        if total_power <= 0:
            equal_share = 100.0 / len(competitors)
            for c in competitors:
                new_shares[c.corp_id] = equal_share
        else:
            assigned_sum = 0.0
            for c in competitors:
                share = round((power_map[c.corp_id] / total_power) * 100.0, 2)
                new_shares[c.corp_id] = share
                assigned_sum += share

            diff = round(100.0 - assigned_sum, 2)
            first_id = competitors[0].corp_id
            new_shares[first_id] = round(new_shares[first_id] + diff, 2)

        self.market_shares = new_shares


class Economy(BaseModel):
    """Macroeconomic conditions for a country."""
    country_id: str
    gdp: int = 5_000_000_000_000
    gdp_growth_rate: float = 0.028
    inflation_rate: float = 0.024
    central_bank_rate: float = 0.035
    unemployment_rate: float = 0.045
    public_debt_to_gdp: float = 0.75
    consumer_confidence: float = 70.0
    macro_cycle: str = "Expansão"

    def update_central_bank_rate(self) -> None:
        target_inflation = 0.020
        neutral_rate = 0.025
        natural_unemployment = 0.045

        inflation_gap = self.inflation_rate - target_inflation
        unemployment_gap = natural_unemployment - self.unemployment_rate

        policy_rate = neutral_rate + self.inflation_rate + 0.5 * inflation_gap + 0.5 * unemployment_gap
        policy_rate = max(0.005, min(0.18, policy_rate))
        self.central_bank_rate = round(0.85 * self.central_bank_rate + 0.15 * policy_rate, 4)

    def progress_macro_cycle(self) -> None:
        if self.macro_cycle == "Superaquecimento (Boom)":
            if self.inflation_rate > 0.055 or self.central_bank_rate > 0.07:
                self.macro_cycle = "Estagnação"
        elif self.macro_cycle == "Expansão":
            if self.gdp_growth_rate > 0.04 and self.consumer_confidence > 75:
                self.macro_cycle = "Superaquecimento (Boom)"
            elif self.gdp_growth_rate < 0.005:
                self.macro_cycle = "Estagnação"
        elif self.macro_cycle == "Estagnação":
            if self.gdp_growth_rate < -0.005:
                self.macro_cycle = "Recessão"
            elif self.gdp_growth_rate > 0.025:
                self.macro_cycle = "Expansão"
        elif self.macro_cycle == "Recessão":
            if self.gdp_growth_rate < -0.04 and self.unemployment_rate > 0.09:
                self.macro_cycle = "Depressão Severa"
            elif self.gdp_growth_rate > 0.005:
                self.macro_cycle = "Recuperação"
        elif self.macro_cycle == "Depressão Severa":
            if self.gdp_growth_rate > 0.0:
                self.macro_cycle = "Recuperação"
        elif self.macro_cycle == "Recuperação":
            if self.gdp_growth_rate > 0.025 and self.consumer_confidence > 60:
                self.macro_cycle = "Expansão"
        else:
            self.macro_cycle = "Expansão"


class SupplyChainNode(BaseModel):
    """Global strategic resource supply chain."""
    sector_id: str
    name: str
    global_supply_index: float = 1.0  # 0.0 to 1.0+
    spot_price_per_unit: float = 100.0
    available_units: float = 10000.0
    controlling_country_id: str = ""
    chokepoint_active: bool = False


class SupplyContract(BaseModel):
    """Bilateral supply contract."""
    id: str
    buyer_corp_id: str
    supplier_corp_id: str
    input_sector_id: str
    weekly_units: float
    unit_price: float
    remaining_weeks: int
    reliability: float = 0.95


class DiplomaticRelation(BaseModel):
    """Bilateral relations between sovereign nations."""
    country_a_id: str
    country_b_id: str
    relation_score: int = 50  # -100 to 100
    trade_tariff_pct: float = 0.05
    has_sanctions: bool = False
    has_free_trade: bool = False


class Country(BaseModel):
    """Sovereign nation in the world."""
    id: str
    name: str
    tag: str
    capital: str
    population: int
    gdp: int
    base_tax_rate: float
    base_interest_rate: float
    inflation: float
    unemployment: float
    public_debt_gdp: float
    culture: str
    stability: int = 80
    description: str = ""
    key_sectors: list[str] = Field(default_factory=list)


class Law(BaseModel):
    """Statutory law or legislative bill."""
    id: str
    name: str
    category: str
    description: str
    tax_delta: float = 0.0
    rd_subsidy_delta: float = 0.0
    market_barrier_delta: float = 0.0
    labor_cost_delta: float = 0.0
    public_support: int = 50
    business_support: int = 50
    is_passed: bool = False
    passed_year: int | None = None


class LobbyCampaign(BaseModel):
    """Corporate lobbying campaign targeting legislation."""
    id: str
    corp_id: str
    target_law_id: str
    weekly_funding: int = 100_000
    progress: float = 0.0
    is_active: bool = True


class TenderBid(BaseModel):
    """Bid proposal in a government tender."""
    corp_id: str
    corp_name: str
    strategy: str = "Menor Preço"
    annual_price: int
    preparation_spend: int
    technical_offer: int
    final_score: float = 0.0
    won: bool = False


class GovTender(BaseModel):
    """Open public procurement tender auction."""
    id: str
    title: str
    sector_id: str
    country_id: str
    annual_budget: int = 50_000_000
    annual_value: int = 50_000_000
    duration_years: int = 3
    required_tech_rating: int = 50
    status: str = "Aberta"  # Aberta, Adjudicada, Encerrada
    deadline_weeks: int = 6
    bids: list[TenderBid] = Field(default_factory=list)
    player_bid: TenderBid | None = None
    winner_corp_id: str = ""
    winning_score: float = 0.0


class GovContract(BaseModel):
    """Awarded state procurement contract."""
    id: str
    title: str
    sector_id: str
    country_id: str
    annual_value: int
    required_tech_rating: int = 50
    winner_corp_id: str
    remaining_years: int = 3


class PoliticalParty(BaseModel):
    """Parliamentary party."""
    id: str
    country_id: str
    name: str
    ideology: str
    popularity: float = 20.0
    seats: int = 50
    leader_person_id: str = ""
    corporate_affinity: float = 50.0
    in_power: bool = False


class Parliament(BaseModel):
    """Legislative parliament of a country."""
    id: str
    country_id: str
    total_seats: int = 200
    prime_minister_person_id: str = ""
    weeks_until_election: int = 208
    parties: list[PoliticalParty] = Field(default_factory=list)
    active_bills: list[Law] = Field(default_factory=list)
    enacted_laws: list[Law] = Field(default_factory=list)


class MediaHouse(BaseModel):
    """Mass media outlet."""
    id: str
    name: str
    country_id: str
    owner_corp_id: str = ""
    owner_person_id: str = ""
    reach: int = 60
    audience_reach: int = 60
    credibility: int = 70
    bias: str = "Neutro"
    valuation: int = 500_000_000
    cash: int = 10_000_000
    weekly_cash_flow: int = 500_000


class MediaCampaign(BaseModel):
    """Corporate PR and media narrative campaign."""
    id: str
    corp_id: str
    media_house_id: str
    target_topic: str
    weekly_budget: int
    remaining_weeks: int
    desired_sentiment: str = "Positivo"


class IssueSalience(BaseModel):
    """Public issue agenda priorities (0 to 100)."""
    country_id: str
    living_costs: int = 50
    job_security: int = 50
    tech_monopolies: int = 50
    national_defense: int = 50
    healthcare: int = 50
    corruption: int = 50
    green_transition: int = 50


class Rumor(BaseModel):
    """Intelligence rumor with confidence rating."""
    id: str
    category: str
    headline: str
    details: str
    confidence_pct: int = 50
    true_fact: bool = True
    target_entity_id: str = ""
    target_name: str = ""
    week_generated: int = 0
    expires_weeks: int = 12
    status: str = "Não Verificado"
    investigation_progress: int = 0


class IntelAgency(BaseModel):
    """Corporate intelligence agency."""
    corp_id: str
    weekly_budget: int = 200_000
    gov_regulatory: int = 20
    competitor_corp: int = 30
    macro_economic: int = 15
    tech_discovery: int = 20
    counter_intel: int = 15
    counter_intel_rating: int = 65


class IntelOperation(BaseModel):
    """Covert intelligence mission."""
    id: str
    corp_id: str
    type: str
    target_id: str
    target_name: str
    weekly_cost: int = 250_000
    progress_weeks: int = 0
    duration_weeks: int = 8
    success_rate: int = 65
    exposure_risk: int = 20
    is_completed: bool = False
    result_summary: str = ""


class CovertHeistResult(BaseModel):
    """Outcome report from a covert tactical operation."""
    id: str
    week: int
    op_type: str
    target_corp_id: str
    target_corp_name: str
    success: bool
    detected: bool
    intel_gained: str
    tech_stolen_id: str = ""
    cash_stolen: int = 0


class AgendaTopic(BaseModel):
    """Topic selectable in a bilateral meeting."""
    id: str
    title: str
    description: str
    cost: int = 0
    success_rate: int = 60
    effects_summary: str = ""
    effects: SituationOptionEffects = Field(default_factory=SituationOptionEffects)
    success_narrative: str = ""
    fail_narrative: str = ""


class Meeting(BaseModel):
    """Bilateral meeting with an NPC."""
    id: str
    target_person_id: str
    target_person_name: str
    target_role: str
    target_corp_name: str
    relationship_score: int = 50
    trust: int = 50
    respect: int = 50
    loyalty: int = 50
    location: str = "Gabinete Reservado"
    context: str = ""
    topics: list[AgendaTopic] = Field(default_factory=list)
    max_selectable: int = 2
    selected_topic_ids: list[str] = Field(default_factory=list)
    is_concluded: bool = False
    outcome_narrative: list[str] = Field(default_factory=list)


class NewsArticle(BaseModel):
    """Press report in the historical archive."""
    week: int
    year: int
    date_str: str
    category: str
    headline: str
    body: str
    publisher: str = "Global Financial Herald"


class ChronicleEntry(BaseModel):
    """Historical dynasty chronicle milestone."""
    year: int
    week: int
    date_str: str
    title: str
    description: str
    category: str = "Marcos"


class NemesisProfile(BaseModel):
    """Arch-rival corporation CEO dynamics."""
    arch_rival_corp_id: str
    arch_rival_corp_name: str
    ceo_person_id: str
    ceo_name: str
    rivalry_score: int = 50
    hostility_level: str = "Adversário Comercial"
    scheme_progress_weeks: int = 0
    scheme_total_weeks: int = 24
    active_scheme_title: str = "Aquisição de Fornecedores Estratégicos"
    active_scheme_desc: str = "O rival está mobilizando fundos para cortar canais de suprimento."
    weeks_active: int = 0
    is_defeated: bool = False


class StockHolding(BaseModel):
    """Stock holding representation for portfolio displays."""
    corp_id: str
    corp_name: str
    ticker: str
    shares: int
    percentage: float
    current_price: float
    market_value: int
    annual_dividend_yield: float = 0.0
    annual_dividend_total: int = 0
    is_public: bool
    is_controlling: bool


class Relationship(BaseModel):
    """Bilateral relationship between two individuals."""
    person_a_id: str
    person_b_id: str
    trust: int = 50
    respect: int = 50
    loyalty: int = 50
    rivalry: int = 0
    notes: list[str] = Field(default_factory=list)


class EventOption(BaseModel):
    """Option for random narrative game event."""
    id: str
    label: str
    description: str
    effects: SituationOptionEffects = Field(default_factory=SituationOptionEffects)


class GameEvent(BaseModel):
    """Narrative random event."""
    id: str
    title: str
    category: str
    description: str
    options: list[EventOption] = Field(default_factory=list)
    base_probability: float = 0.1
    cooldown_weeks: int = 26
    last_triggered_week: int = -999
    condition_min_age: int = 0
    condition_max_age: int = 0
    condition_unmarried: bool = False
    condition_has_adult_children: bool = False
    condition_has_corp: bool = False
    condition_publicly_traded: bool = False
    condition_min_cash: int = 0


class HegemonStatus(BaseModel):
    """Dynasty global power progression."""
    current_tier: int = 1  # 1 to 5
    tier_title: str = "Operador de Venture"
    power_score: int = 100
    financial_score: int = 20
    market_power_score: int = 20
    political_clout: int = 20
    intel_power_score: int = 20
    dynastic_score: int = 20
    unlocked_perks: list[str] = Field(default_factory=lambda: ["Acesso ao Crédito Comercial Básico"])
    achieved_victories: list[str] = Field(default_factory=list)
    is_global_victory: bool = False
    victory_reason: str = ""

    def format_tier_badge(self) -> str:
        return f"★ TIER {self.current_tier}: {self.tier_title} (Score: {self.power_score})"


class CampaignObjective(BaseModel):
    """Specific scenario win requirement."""
    id: str
    title: str
    description: str
    target_metric: str
    target_value: float
    current_value: float = 0.0
    is_completed: bool = False


class Campaign(BaseModel):
    """Active scenario objectives and victory trackers."""
    scenario_id: str
    title: str
    difficulty: str
    starting_debt: int = 0
    objectives: list[CampaignObjective] = Field(default_factory=list)
    is_won: bool = False
    is_lost: bool = False
    win_loss_reason: str = ""


class AlertRule(BaseModel):
    """Executive early warning threshold."""
    id: str
    label: str
    metric: str
    above: float | None = None
    below: float | None = None
    enabled: bool = True
    severity: str = "Aviso"
    last_triggered_week: int = 0


class StrategicAlert(BaseModel):
    """Active operational warning."""
    id: str
    rule_id: str = ""
    week: int
    severity: str
    message: str
    current_value: float = 0.0
    read: bool = False


class TutorialState(BaseModel):
    """Onboarding guide state."""
    enabled: bool = True
    step: int = 0
    completed: bool = False

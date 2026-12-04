package corporation

import (
	"fmt"
	"math"
)

// PricingStrategy defines how a division positions its unit prices in the market.
type PricingStrategy string

const (
	PricingPremium     PricingStrategy = "Premium (Alta Margem)"
	PricingCompetitive PricingStrategy = "Competitivo (Equilibrado)"
	PricingPredatory   PricingStrategy = "Agressivo (Guerra de Preços)"
)

// BankInstitution represents a commercial/merchant lending institution.
type BankInstitution struct {
	ID          string
	Name        string
	CountryID   string
	BaseRate    float64
	MinRating   string
	MaxLoanCap  int64
	Description string
}

// AvailableBanks returns the 4 major international banking institutions.
func AvailableBanks() []BankInstitution {
	return []BankInstitution{
		{
			ID:          "bank_vanguard",
			Name:        "Vanguard Sovereign Bancorp",
			CountryID:   "country_seraphis",
			BaseRate:    0.038, // 3.8% lowest interest
			MinRating:   "AA",
			MaxLoanCap:  500000000,
			Description: "Banco mercante soberano de primeira linha; exige balanço sólido e rating AA.",
		},
		{
			ID:          "bank_seraphis",
			Name:        "Seraphis Merchant Credit",
			CountryID:   "country_seraphis",
			BaseRate:    0.048, // 4.8%
			MinRating:   "A",
			MaxLoanCap:  250000000,
			Description: "Crédito corporativo ágil para P&D e expansão industrial.",
		},
		{
			ID:          "bank_oryx",
			Name:        "Oryx Sovereign Wealth Fund",
			CountryID:   "country_oryx",
			BaseRate:    0.062, // 6.2%
			MinRating:   "BBB",
			MaxLoanCap:  400000000,
			Description: "Fundo soberano petroquímico; financia grandes obras de capital intensivo.",
		},
		{
			ID:          "bank_vandoria",
			Name:        "Vandoria Syndicate Capital",
			CountryID:   "country_vandoria",
			BaseRate:    0.089, // 8.9% high yield
			MinRating:   "B",
			MaxLoanCap:  150000000,
			Description: "Crédito emergencial sem exigência de garantias reais; juros elevados.",
		},
	}
}

// DebtLine represents a formal credit obligation.
type DebtLine struct {
	ID            string  `json:"id"`
	CreditorName  string  `json:"creditor_name"`
	CreditorID    string  `json:"creditor_id"`
	Principal     int64   `json:"principal"`
	InterestRate  float64 `json:"interest_rate"`
	MaturityWeeks int     `json:"maturity_weeks"`
	CreditRating  string  `json:"credit_rating"`
	IsFamilyLoan  bool    `json:"is_family_loan"`
}

// Product represents a marketable good produced by a division.
type Product struct {
	ID            string  `json:"id"`
	DivisionID    string  `json:"division_id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	Quality       float64 `json:"quality"`
	UnitCost      float64 `json:"unit_cost"`
	UnitPrice     float64 `json:"unit_price"`
	Innovation    float64 `json:"innovation"`
	Reputation    float64 `json:"reputation"`
	LifeSpanWeeks int     `json:"lifespan_weeks"`
}

// Division represents an operational business segment within a specific country & sector.
type Division struct {
	ID               string `json:"id"`
	CorpID           string `json:"corp_id"`
	Name             string `json:"name"`
	SectorID         string `json:"sector_id"`
	CountryID        string `json:"country_id"` // Country where division operates
	Revenue          int64  `json:"revenue"`
	OperatingExpense int64  `json:"operating_expense"`
	// AnnualCapacity is the maximum annual revenue this division can physically
	// serve. Revenue is always capped by capacity, so entering a large empty
	// market never creates money out of thin air.
	AnnualCapacity int64 `json:"annual_capacity"`
	// TrailingRevenue is an annualized revenue estimate used for market-share
	// weight. It is stable across the monthly accounting reset.
	TrailingRevenue     int64              `json:"trailing_revenue"`
	ProfitMargin        float64            `json:"profit_margin"`
	QualityRating       float64            `json:"quality_rating"`
	TechAdvantage       float64            `json:"tech_advantage"`
	BrandPower          float64            `json:"brand_power"`
	DistributionReach   float64            `json:"distribution_reach"`
	EmployeeCount       int                `json:"employee_count"`
	ManagerPersonID     string             `json:"manager_person_id"`
	PricingStrategy     PricingStrategy    `json:"pricing_strategy"`
	Products            []Product          `json:"products"`
	InputInventory      map[string]float64 `json:"input_inventory"`
	InputRequirements   map[string]float64 `json:"input_requirements"`
	CapacityUtilization float64            `json:"capacity_utilization"`
	SupplyRisk          float64            `json:"supply_risk"`
}

// DirectorPreference models what a board member prioritizes.
type DirectorPreference string

const (
	DirectorPrefGrowth       DirectorPreference = "Crescimento & M&A Agressivo"
	DirectorPrefDividends    DirectorPreference = "Dividendos & Liquidez aos Acionistas"
	DirectorPrefInnovation   DirectorPreference = "Inovação Tecnológica & P&D"
	DirectorPrefConservative DirectorPreference = "Conservadorismo & Desalavancagem"
	DirectorPrefAggressive   DirectorPreference = "Guerra de Preços & Domínio de Mercado"
)

// ShareholderType classifies the nature of the entity holding equity.
type ShareholderType string

const (
	ShareholderPlayer        ShareholderType = "Protagonista"
	ShareholderFamily        ShareholderType = "Dinastia / Família"
	ShareholderExecutive     ShareholderType = "Executivo / Diretor"
	ShareholderCorporation   ShareholderType = "Corporação Externa"
	ShareholderInstitutional ShareholderType = "Fundo Institucional"
	ShareholderGovernment    ShareholderType = "Governo / Fundo Soberano"
	ShareholderPublicFloat   ShareholderType = "Público (Free Float)"
)

// ShareholderInfo encapsulates a single shareholder position in the cap table.
type ShareholderInfo struct {
	EntityID     string          `json:"entity_id"`
	Name         string          `json:"name"`
	Type         ShareholderType `json:"type"`
	Shares       int64           `json:"shares"`
	Percentage   float64         `json:"percentage"`
	VotingShares int64           `json:"voting_shares"`
	VotingPower  float64         `json:"voting_power"`
	MarketValue  int64           `json:"market_value"`
}

// StockHolding represents an asset in a person or corporate investment portfolio.
type StockHolding struct {
	CorpID              string  `json:"corp_id"`
	CorpName            string  `json:"corp_name"`
	Ticker              string  `json:"ticker"`
	Shares              int64   `json:"shares"`
	Percentage          float64 `json:"percentage"`
	CurrentPrice        float64 `json:"current_price"`
	MarketValue         int64   `json:"market_value"`
	AnnualDividendYield float64 `json:"annual_dividend_yield"`
	AnnualDividendTotal int64   `json:"annual_dividend_total"`
	IsPublic            bool    `json:"is_public"`
	IsControlling       bool    `json:"is_controlling"`
}

// EquityQuote is an immutable weekly market tape entry. Fundamental value and
// traded price are intentionally separate: sentiment can misprice a company,
// but cash flows eventually exert pressure toward fundamentals.
type EquityQuote struct {
	TotalWeek        uint32  `json:"total_week"`
	Year             int     `json:"year"`
	WeekOfYear       int     `json:"week_of_year"`
	Open             float64 `json:"open"`
	High             float64 `json:"high"`
	Low              float64 `json:"low"`
	Close            float64 `json:"close"`
	FundamentalPrice float64 `json:"fundamental_price"`
	Volume           int64   `json:"volume"`
	Sentiment        float64 `json:"sentiment"`
}

// EarningsReport records one fiscal quarter and the market's prior estimate.
type EarningsReport struct {
	Year               int     `json:"year"`
	Quarter            int     `json:"quarter"`
	Revenue            int64   `json:"revenue"`
	NetIncome          int64   `json:"net_income"`
	ExpectedIncome     int64   `json:"expected_income"`
	SurprisePct        float64 `json:"surprise_pct"`
	PostMarketMove     float64 `json:"post_market_move"`
	ManagementGuidance int64   `json:"management_guidance"`
}

// FundStrategy drives autonomous, deterministic institutional allocation.
type FundStrategy string

const (
	FundValue     FundStrategy = "Valor & Dividendos"
	FundGrowth    FundStrategy = "Crescimento & Tecnologia"
	FundActivist  FundStrategy = "Ativismo & Governança"
	FundSovereign FundStrategy = "Soberano & Estratégico"
)

// InstitutionalFund is a finite pool of cash and shares acting independently.
type InstitutionalFund struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	CountryID     string           `json:"country_id"`
	Strategy      FundStrategy     `json:"strategy"`
	Cash          int64            `json:"cash"`
	Holdings      map[string]int64 `json:"holdings"`
	RiskTolerance float64          `json:"risk_tolerance"`
	Activism      int              `json:"activism"`
}

// StockOrder is a resting limit order. Cash or shares are only transferred
// when it crosses the weekly market price, preserving finite accounting.
type StockOrder struct {
	ID          string  `json:"id"`
	OwnerID     string  `json:"owner_id"`
	CorpID      string  `json:"corp_id"`
	Side        string  `json:"side"` // buy or sell
	Shares      int64   `json:"shares"`
	LimitPrice  float64 `json:"limit_price"`
	CreatedWeek uint32  `json:"created_week"`
	ExpiresWeek uint32  `json:"expires_week"`
	Status      string  `json:"status"`
}

// ShortPosition represents borrowed stock sold into the public market.
type ShortPosition struct {
	OwnerID      string  `json:"owner_id"`
	CorpID       string  `json:"corp_id"`
	Shares       int64   `json:"shares"`
	EntryPrice   float64 `json:"entry_price"`
	Collateral   int64   `json:"collateral"`
	OpenedWeek   uint32  `json:"opened_week"`
	BorrowFeePct float64 `json:"borrow_fee_pct"`
}

// MergerStage represents the enforceable lifecycle of a control transaction.
type MergerStage string

const (
	MergerDueDiligence MergerStage = "Due Diligence"
	MergerFinancing    MergerStage = "Financiamento"
	MergerRegulatory   MergerStage = "Análise Antitruste"
	MergerShareholder  MergerStage = "Aprovação Acionária"
	MergerIntegration  MergerStage = "Integração Pós-Fusão"
	MergerCompleted    MergerStage = "Concluída"
	MergerFailed       MergerStage = "Fracassada"
)

// MergerDeal keeps acquisition risk and integration causal and persistent.
type MergerDeal struct {
	ID                    string      `json:"id"`
	AcquirerCorpID        string      `json:"acquirer_corp_id"`
	TargetCorpID          string      `json:"target_corp_id"`
	OfferValue            int64       `json:"offer_value"`
	CashPortion           int64       `json:"cash_portion"`
	DebtPortion           int64       `json:"debt_portion"`
	OfferPremiumPct       float64     `json:"offer_premium_pct"`
	Stage                 MergerStage `json:"stage"`
	StageWeeksRemaining   int         `json:"stage_weeks_remaining"`
	DiligenceQuality      int         `json:"diligence_quality"`
	HiddenLiabilities     int64       `json:"hidden_liabilities"`
	AntitrustRisk         int         `json:"antitrust_risk"`
	CultureCompatibility  int         `json:"culture_compatibility"`
	IntegrationProgress   float64     `json:"integration_progress"`
	TargetSynergyAnnual   int64       `json:"target_synergy_annual"`
	RealizedSynergyAnnual int64       `json:"realized_synergy_annual"`
	RequiredDivestSector  string      `json:"required_divest_sector,omitempty"`
	FailureReason         string      `json:"failure_reason,omitempty"`
	CreatedWeek           uint32      `json:"created_week"`
}

// BoardMember represents a seat on the board of directors with governance power.
type BoardMember struct {
	PersonID          string             `json:"person_id"`
	SeatTitle         string             `json:"seat_title"`
	SharesOwned       int64              `json:"shares_owned"`
	Loyalty           int                `json:"loyalty"`
	Approval          int                `json:"approval"`
	IsPlayer          bool               `json:"is_player"`
	Preference        DirectorPreference `json:"preference"`
	Personality       string             `json:"personality"`
	Demands           string             `json:"demands,omitempty"`
	LastVoteRationale string             `json:"last_vote_rationale,omitempty"`
	RepresentingID    string             `json:"representing_id,omitempty"`
	IsActivist        bool               `json:"is_activist,omitempty"`
}

// BoardProposalType defines critical corporate maneuvers requiring board resolution.
type BoardProposalType string

const (
	ProposalLargeAcquisition      BoardProposalType = "Grande Aquisição Corporativa / M&A"
	ProposalIssueDebt             BoardProposalType = "Emissão de Grande Linha de Dívida"
	ProposalNewSector             BoardProposalType = "Expansão para Novo Setor / País"
	ProposalReplaceExecutive      BoardProposalType = "Destituição / Mudança na Diretoria Executiva"
	ProposalSellDivision          BoardProposalType = "Venda / Desinvestimento de Subsidiária"
	ProposalIPO                   BoardProposalType = "Abertura de Capital na Bolsa (IPO)"
	ProposalDividendChange        BoardProposalType = "Alteração da Política de Dividendos"
	ProposalIssueEquity           BoardProposalType = "Emissão Primária de Ações (Aumento de Capital)"
	ProposalShareBuyback          BoardProposalType = "Autorização de Recompra de Ações (Buyback)"
	ProposalPoisonPill            BoardProposalType = "Adoção de Poison Pill (Defesa Anti-Takeover)"
	ProposalExecutiveCompensation BoardProposalType = "Pacote de Remuneração Executiva"
)

// BoardProposal models a formal resolution submitted to the Board of Directors.
type BoardProposal struct {
	ID                string            `json:"id"`
	Type              BoardProposalType `json:"type"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Cost              int64             `json:"cost"`
	ExpectedBenefit   string            `json:"expected_benefit"`
	TargetID          string            `json:"target_id,omitempty"`
	TargetName        string            `json:"target_name,omitempty"`
	Passed            bool              `json:"passed"`
	VotesFor          int               `json:"votes_for"`
	VotesAgainst      int               `json:"votes_against"`
	TotalWeightFor    float64           `json:"total_weight_for"`
	TotalWeightAgst   float64           `json:"total_weight_agst"`
	DirectorDecisions map[string]string `json:"director_decisions"`
	DirectorReasons   map[string]string `json:"director_reasons"`
}

// RDProject represents an ongoing technology initiative.
type RDProject struct {
	TechID         string  `json:"tech_id"`
	TechName       string  `json:"tech_name"`
	SectorID       string  `json:"sector_id"`
	TotalWeeks     int     `json:"total_weeks"`
	RemainingWeeks int     `json:"remaining_weeks"`
	WeeklyFunding  int64   `json:"weekly_funding"`
	TotalInvested  int64   `json:"total_invested"`
	ProgressPct    float64 `json:"progress_pct"`
}

// Corporation represents a multi-division megacorporation.
type Corporation struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Ticker          string `json:"ticker"`
	CountryID       string `json:"country_id"`
	CEO_ID          string `json:"ceo_id"`
	COO_ID          string `json:"coo_id"`
	CFO_ID          string `json:"cfo_id"`
	CTO_ID          string `json:"cto_id"`
	Valuation       int64  `json:"valuation"`
	Cash            int64  `json:"cash"`
	TotalDebt       int64  `json:"total_debt"`
	WeeklyRevenue   int64  `json:"weekly_revenue"`
	WeeklyOpEx      int64  `json:"weekly_opex"`
	WeeklyNetIncome int64  `json:"weekly_net_income"`
	AnnualRevenue   int64  `json:"annual_revenue"`
	AnnualNetIncome int64  `json:"annual_net_income"`
	// TrailingAnnualRevenue/TrailingAnnualNet are smoothed 12-month run-rates.
	// They keep valuation and market power stable even early in the fiscal year.
	TrailingAnnualRevenue int64   `json:"trailing_annual_revenue"`
	TrailingAnnualNet     int64   `json:"trailing_annual_net"`
	QuarterRevenue        int64   `json:"quarter_revenue"`
	QuarterNetIncome      int64   `json:"quarter_net_income"`
	DividendsPaid         int64   `json:"dividends_paid"`
	DividendPayoutPct     float64 `json:"dividend_payout_pct"` // 0.0, 0.10, 0.25, 0.50
	PublicTrust           int     `json:"public_trust"`
	GovAccess             int     `json:"gov_access"`
	BrandRating           int     `json:"brand_rating"`
	TechRating            int     `json:"tech_rating"`
	SecurityRating        int     `json:"security_rating"`
	CounterIntelRating    int     `json:"counter_intel_rating"`
	MAEdge                int     `json:"ma_edge"`
	CreditRating          string  `json:"credit_rating,omitempty"`
	IsPubliclyTraded      bool    `json:"is_publicly_traded"`
	IsBankrupt            bool    `json:"is_bankrupt"`
	TotalShares           int64   `json:"total_shares"`
	SharePrice            float64 `json:"share_price"`
	FundamentalValue      int64   `json:"fundamental_value"`
	// InvestmentValue is the market value of minority/majority stakes held in
	// other corporations. It is refreshed by the simulation before valuation.
	InvestmentValue         int64            `json:"investment_value"`
	PreviousClose           float64          `json:"previous_close"`
	WeeklyVolume            int64            `json:"weekly_volume"`
	Volatility              float64          `json:"volatility"`
	MarketSentiment         float64          `json:"market_sentiment"`
	ExpectedQuarterlyIncome int64            `json:"expected_quarterly_income"`
	PriceHistory            []EquityQuote    `json:"price_history"`
	EarningsHistory         []EarningsReport `json:"earnings_history"`
	ShortInterestShares     int64            `json:"short_interest_shares"`
	CapTable                map[string]int64 `json:"cap_table"`
	Board                   []BoardMember    `json:"board"`
	Divisions               []Division       `json:"divisions"`
	DebtFacilities          []DebtLine       `json:"debt_facilities"`
	ActiveRDProjects        []RDProject      `json:"active_rd_projects"`
	UnlockedTechIDs         []string         `json:"unlocked_tech_ids"`
	Personality             string           `json:"personality"`
	Description             string           `json:"description"`
	ParentCorpID            string           `json:"parent_corp_id,omitempty"`
	PoisonPillActive        bool             `json:"poison_pill_active"`
	WhiteKnightCorpID       string           `json:"white_knight_corp_id,omitempty"`
	GoldenParachuteCost     int64            `json:"golden_parachute_cost,omitempty"`
	InsolvencyWeeks         int              `json:"insolvency_weeks,omitempty"`
	UnderJudicialRecovery   bool             `json:"under_judicial_recovery,omitempty"`
}

// ServiceType classifies an intercompany commercial contract.
type ServiceType string

const (
	ServiceConsulting ServiceType = "Consultoria Estratégica"
	ServiceComponents ServiceType = "Componentes Industriais"
	ServiceChips      ServiceType = "Chips & Semicondutores"
	ServiceMarketing  ServiceType = "Marketing & Distribuição"
	ServiceSecurity   ServiceType = "Segurança & Cibersegurança"
	ServiceIP         ServiceType = "Licenciamento de Propriedade Intelectual"
)

// IntercompanyContract moves real cash from a buyer to a seller every week in
// exchange for a service. Related-party contracts are the legal surface of
// self-dealing: they can be disclosed to the board or kept off the minutes.
type IntercompanyContract struct {
	ID             string      `json:"id"`
	BuyerCorpID    string      `json:"buyer_corp_id"`
	SellerCorpID   string      `json:"seller_corp_id"`
	Service        ServiceType `json:"service"`
	WeeklyAmount   int64       `json:"weekly_amount"`
	TotalWeeks     int         `json:"total_weeks"`
	RemainingWeeks int         `json:"remaining_weeks"`
	Disclosed      bool        `json:"disclosed"`
	RelatedParty   bool        `json:"related_party"`
	OverpricePct   float64     `json:"overprice_pct"`
	StartedWeek    int         `json:"started_week"`
	CreatedBy      string      `json:"created_by,omitempty"`
}

// FairWeeklyServiceRate estimates an arm's-length weekly fee for a service,
// scaled by the buyer's revenue. Amounts far above this are audit bait.
func FairWeeklyServiceRate(service ServiceType, buyer *Corporation) int64 {
	revenue := int64(10_000_000)
	if buyer != nil && buyer.TrailingAnnualRevenue > revenue {
		revenue = buyer.TrailingAnnualRevenue
	}
	var fair int64
	switch service {
	case ServiceConsulting:
		fair = revenue / 1500
	case ServiceComponents:
		fair = revenue / 1200
	case ServiceChips:
		fair = revenue / 900
	case ServiceMarketing:
		fair = revenue / 2000
	case ServiceSecurity:
		fair = revenue / 2500
	case ServiceIP:
		fair = revenue / 1400
	default:
		fair = revenue / 1500
	}
	if fair < 250_000 {
		fair = 250_000
	}
	if fair > 25_000_000 {
		fair = 25_000_000
	}
	return fair
}

// ServiceRequiresSellerSector reports whether the seller must operate in a
// specific sector to deliver the service.
func ServiceRequiresSellerSector(service ServiceType) string {
	switch service {
	case ServiceChips:
		return "semiconductors"
	case ServiceComponents:
		return "robotics"
	case ServiceMarketing:
		return "media"
	default:
		return ""
	}
}

// SellerCanDeliver validates that the seller has the physical or intellectual
// capacity to provide the service.
func SellerCanDeliver(seller *Corporation, service ServiceType) bool {
	if seller == nil || seller.IsBankrupt {
		return false
	}
	if sector := ServiceRequiresSellerSector(service); sector != "" {
		for _, div := range seller.Divisions {
			if div.SectorID == sector {
				return true
			}
		}
		return false
	}
	if service == ServiceIP {
		return seller.TechRating >= 55 || len(seller.UnlockedTechIDs) > 0
	}
	return true
}

// AddDivision appends a new division.
func (c *Corporation) AddDivision(d Division) {
	if d.CountryID == "" {
		d.CountryID = c.CountryID
	}
	if d.PricingStrategy == "" {
		d.PricingStrategy = PricingCompetitive
	}
	c.Divisions = append(c.Divisions, d)
}

// RemoveDivisionByID detaches a division from this corporation and returns it.
// The division is physically unique: it must never remain in the seller's
// portfolio after an acquisition.
func (c *Corporation) RemoveDivisionByID(divisionID string) (Division, bool) {
	for i := range c.Divisions {
		if c.Divisions[i].ID == divisionID {
			div := c.Divisions[i]
			c.Divisions = append(c.Divisions[:i], c.Divisions[i+1:]...)
			return div, true
		}
	}
	return Division{}, false
}

// FindDivisionBySector finds a division matching sector and country.
func (c *Corporation) FindDivisionBySector(sectorID string) *Division {
	for i := range c.Divisions {
		if c.Divisions[i].SectorID == sectorID {
			return &c.Divisions[i]
		}
	}
	return nil
}

// FindDivisionInCountry finds a division matching sector and specific country.
func (c *Corporation) FindDivisionInCountry(sectorID, countryID string) *Division {
	for i := range c.Divisions {
		if c.Divisions[i].SectorID == sectorID && c.Divisions[i].CountryID == countryID {
			return &c.Divisions[i]
		}
	}
	return nil
}

// HasUnlockedTech checks if technology is researched.
func (c *Corporation) HasUnlockedTech(techID string) bool {
	for _, id := range c.UnlockedTechIDs {
		if id == techID {
			return true
		}
	}
	return false
}

// CalculateTotalEmployees sums workforce across all divisions.
func (c *Corporation) CalculateTotalEmployees() int {
	total := 0
	for _, d := range c.Divisions {
		total += d.EmployeeCount
	}
	return total
}

// RecalculateDebtTotal recalculates the total debt principal.
func (c *Corporation) RecalculateDebtTotal() {
	var total int64
	for _, d := range c.DebtFacilities {
		total += d.Principal
	}
	c.TotalDebt = total
}

// BlendTrailingFinancials folds one month of results into the smoothed annual
// run-rate used by valuation and market-share weighting.
func (c *Corporation) BlendTrailingFinancials(monthRevenue, monthNet int64) {
	const alpha = 0.20
	if c.TrailingAnnualRevenue == 0 {
		c.TrailingAnnualRevenue = monthRevenue * 12
	} else {
		c.TrailingAnnualRevenue = int64((1-alpha)*float64(c.TrailingAnnualRevenue) + alpha*float64(monthRevenue*12))
	}
	if c.TrailingAnnualNet == 0 {
		c.TrailingAnnualNet = monthNet * 12
	} else {
		c.TrailingAnnualNet = int64((1-alpha)*float64(c.TrailingAnnualNet) + alpha*float64(monthNet*12))
	}
}

// BlendTrailingRevenue updates the division's annualized revenue estimate.
func (d *Division) BlendTrailingRevenue(monthRevenue int64) {
	const alpha = 0.20
	if d.TrailingRevenue == 0 {
		d.TrailingRevenue = monthRevenue * 12
	} else {
		d.TrailingRevenue = int64((1-alpha)*float64(d.TrailingRevenue) + alpha*float64(monthRevenue*12))
	}
}

// RecalculateValuation updates corporate market capitalization and share price.
func (c *Corporation) RecalculateValuation() {
	c.RecalculateDebtTotal()

	baseMultiple := 12.0
	techBonus := float64(c.TechRating) * 0.1
	brandBonus := float64(c.BrandRating) * 0.05
	multiple := baseMultiple + techBonus + brandBonus

	var annualizedNet int64
	switch {
	case c.TrailingAnnualNet != 0:
		annualizedNet = c.TrailingAnnualNet
	case c.AnnualNetIncome != 0:
		annualizedNet = c.AnnualNetIncome
	case c.WeeklyNetIncome != 0:
		annualizedNet = c.WeeklyNetIncome * 52
	default:
		annualizedNet = int64(float64(c.WeeklyRevenue*52) * 0.20)
	}

	rawVal := int64(float64(annualizedNet) * multiple)
	bookValue := c.Cash - c.TotalDebt + c.InvestmentValue
	for _, d := range c.Divisions {
		// Operating book value follows realized commerce, not capacity that has
		// never produced revenue. This prevents capex from minting valuation.
		scale := d.TrailingRevenue
		if scale <= 0 {
			scale = d.AnnualCapacity / 4
		}
		if scale > 0 {
			bookValue += scale
		}
	}

	finalVal := rawVal
	if bookValue > finalVal {
		finalVal = bookValue
	}
	if finalVal < 500000 {
		finalVal = 500000
	}

	c.FundamentalValue = finalVal
	if c.TotalShares > 0 {
		fundamentalPrice := float64(c.FundamentalValue) / float64(c.TotalShares)
		if !c.IsPubliclyTraded || c.SharePrice <= 0 {
			c.SharePrice = fundamentalPrice
		}
		if math.IsNaN(c.SharePrice) || c.SharePrice < 0.01 {
			c.SharePrice = 0.01
		}
		if c.IsPubliclyTraded {
			c.Valuation = int64(c.SharePrice * float64(c.TotalShares))
		} else {
			c.Valuation = c.FundamentalValue
		}
	} else {
		c.Valuation = c.FundamentalValue
	}
}

// PlayerOwnershipPercentage returns percentage of shares owned by person.
func (c *Corporation) PlayerOwnershipPercentage(personID string) float64 {
	if c.TotalShares <= 0 {
		return 0.0
	}
	owned := c.CapTable[personID]
	return (float64(owned) / float64(c.TotalShares)) * 100.0
}

// EvaluateCreditRating calculates the corporate credit rating based on solvency and debt coverage.
func (c *Corporation) EvaluateCreditRating() string {
	if c.Valuation <= 0 {
		return "CCC"
	}
	leverage := float64(c.TotalDebt) / float64(c.Valuation)
	annualRev := float64(c.WeeklyRevenue * 52)

	if leverage > 0.80 || (annualRev > 0 && float64(c.TotalDebt)/annualRev > 4.0) {
		return "CCC" // High default risk
	}
	if leverage > 0.60 || (annualRev > 0 && float64(c.TotalDebt)/annualRev > 3.0) {
		return "B"
	}
	if leverage > 0.40 || (annualRev > 0 && float64(c.TotalDebt)/annualRev > 2.0) {
		return "BBB" // Investment grade threshold
	}
	if leverage > 0.20 || (annualRev > 0 && float64(c.TotalDebt)/annualRev > 1.0) {
		return "A"
	}
	if leverage > 0.05 {
		return "AA"
	}
	return "AAA" // Top tier pristine balance sheet
}

// RatingScore converts a letter rating into a numeric rank for comparison.
func RatingScore(rating string) int {
	switch rating {
	case "AAA":
		return 6
	case "AA":
		return 5
	case "A":
		return 4
	case "BBB":
		return 3
	case "BB":
		return 2
	case "B":
		return 1
	default:
		return 0
	}
}

// MaxBorrowingCapacity calculates the maximum sustainable debt load under commercial banking covenants.
func (c *Corporation) MaxBorrowingCapacity() int64 {
	capVal := int64(float64(c.Valuation) * 0.55)
	capRev := int64(float64(c.WeeklyRevenue*52) * 1.5)
	maxCap := capVal
	if capRev > maxCap {
		maxCap = capRev
	}
	if maxCap < 10000000 {
		maxCap = 10000000 // Minimum baseline facility
	}
	return maxCap
}

// EvaluateBoardProposal tallies votes across all directors based on preferences, shares, and approval.
func (c *Corporation) EvaluateBoardProposal(p *BoardProposal) {
	p.DirectorDecisions = make(map[string]string)
	p.DirectorReasons = make(map[string]string)
	p.VotesFor = 0
	p.VotesAgainst = 0
	p.TotalWeightFor = 0
	p.TotalWeightAgst = 0

	totalBoardShares := int64(0)
	for _, m := range c.Board {
		totalBoardShares += m.SharesOwned
	}
	if totalBoardShares <= 0 {
		totalBoardShares = int64(len(c.Board))
	}

	for i := range c.Board {
		m := &c.Board[i]
		weight := float64(m.SharesOwned) / float64(totalBoardShares) * 100.0
		if m.SharesOwned <= 0 {
			weight = 100.0 / float64(len(c.Board))
		}

		if m.IsPlayer {
			p.DirectorDecisions[m.PersonID] = "A FAVOR"
			p.DirectorReasons[m.PersonID] = "Voto afirmativo do Fundador/Patriarca."
			p.VotesFor++
			p.TotalWeightFor += weight
			m.LastVoteRationale = "Apoiou resolução autoral."
			continue
		}

		// Calculate propensity score (-100 to +100)
		score := (m.Approval - 50) + (m.Loyalty-50)/2

		switch p.Type {
		case ProposalLargeAcquisition:
			if m.Preference == DirectorPrefGrowth || m.Preference == DirectorPrefAggressive {
				score += 35
			} else if m.Preference == DirectorPrefConservative {
				score -= 30
			}
			if c.Cash < p.Cost {
				score -= 40
			}
		case ProposalIssueDebt:
			if m.Preference == DirectorPrefConservative {
				score -= 45
			} else if m.Preference == DirectorPrefGrowth {
				score += 20
			}
			debtRatio := float64(c.TotalDebt+p.Cost) / float64(c.Valuation+1)
			if debtRatio > 0.60 {
				score -= 40
			}
		case ProposalNewSector:
			if m.Preference == DirectorPrefGrowth || m.Preference == DirectorPrefInnovation {
				score += 30
			} else if m.Preference == DirectorPrefConservative {
				score -= 20
			}
		case ProposalIPO:
			if m.Preference == DirectorPrefDividends || m.Preference == DirectorPrefGrowth {
				score += 40
			}
		case ProposalDividendChange:
			if m.Preference == DirectorPrefDividends {
				score += 45
			} else {
				score += 10
			}
		case ProposalIssueEquity:
			if m.Preference == DirectorPrefGrowth || m.Preference == DirectorPrefInnovation {
				score += 35
			} else if m.Preference == DirectorPrefConservative {
				score -= 20
			}
		case ProposalShareBuyback:
			if m.Preference == DirectorPrefDividends || m.Preference == DirectorPrefConservative {
				score += 40
			} else if m.Preference == DirectorPrefGrowth {
				score -= 10
			}
			if c.Cash < p.Cost {
				score -= 40
			}
		case ProposalPoisonPill:
			if m.Approval >= 50 {
				score += 30
			} else {
				score -= 15
			}
		case ProposalSellDivision:
			if m.Preference == DirectorPrefConservative || c.Cash < 0 {
				score += 35
			} else {
				score -= 20
			}
		case ProposalReplaceExecutive:
			if p.TargetID != "" && m.PersonID == p.TargetID {
				score -= 100 // The incumbent CEO opposes their own removal.
			} else if p.Cost > 0 {
				score += 20 // Funded proxy campaign builds support among independents.
			}
		case ProposalExecutiveCompensation:
			if m.Preference == DirectorPrefDividends || m.Preference == DirectorPrefConservative {
				score -= 35
			}
			if p.Cost > int64(float64(c.QuarterRevenue)*0.05) {
				score -= 30
			}
			if p.Cost > int64(float64(c.TrailingAnnualNet)*0.10) {
				score -= 25
			}
		}

		if score >= 0 {
			p.DirectorDecisions[m.PersonID] = "A FAVOR"
			reason := fmt.Sprintf("Aprovado com base em %s (Aprovação: %d%%).", m.Preference, m.Approval)
			p.DirectorReasons[m.PersonID] = reason
			m.LastVoteRationale = reason
			p.VotesFor++
			p.TotalWeightFor += weight
		} else {
			p.DirectorDecisions[m.PersonID] = "CONTRA"
			reason := fmt.Sprintf("Rejeitado: Conflito com diretriz de %s (Aprovação: %d%%).", m.Preference, m.Approval)
			p.DirectorReasons[m.PersonID] = reason
			m.LastVoteRationale = reason
			p.VotesAgainst++
			p.TotalWeightAgst += weight
		}
	}

	p.Passed = p.TotalWeightFor > 50.0
}

// GetOwnershipPercentage returns percentage of shares owned by any entity ID.
func (c *Corporation) GetOwnershipPercentage(entityID string) float64 {
	if c.TotalShares <= 0 {
		return 0.0
	}
	owned := c.CapTable[entityID]
	return (float64(owned) / float64(c.TotalShares)) * 100.0
}

// GetVotingPower returns the effective voting percentage of an entity.
func (c *Corporation) GetVotingPower(entityID string) float64 {
	return c.GetOwnershipPercentage(entityID)
}

// TransferShares executes an exact share transfer from one shareholder to another.
func (c *Corporation) TransferShares(fromID, toID string, shares int64) error {
	if shares <= 0 {
		return fmt.Errorf("quantidade de ações transferidas deve ser positiva: %d", shares)
	}
	if c.CapTable == nil {
		c.CapTable = make(map[string]int64)
	}
	if c.CapTable[fromID] < shares {
		return fmt.Errorf("saldo insuficiente de ações do vendedor %s: %d (solicitado %d)", fromID, c.CapTable[fromID], shares)
	}
	c.CapTable[fromID] -= shares
	if c.CapTable[fromID] == 0 && fromID != c.CEO_ID && fromID != "Public Float" && fromID != "Institutional" {
		delete(c.CapTable, fromID)
	}
	c.CapTable[toID] += shares
	return nil
}

// IssueNewShares creates and assigns new equity, raising capital and diluting other holders.
func (c *Corporation) IssueNewShares(toID string, shares int64, capitalRaised int64) error {
	if shares <= 0 {
		return fmt.Errorf("quantidade de ações emitidas deve ser positiva: %d", shares)
	}
	if c.CapTable == nil {
		c.CapTable = make(map[string]int64)
	}
	c.TotalShares += shares
	c.CapTable[toID] += shares
	c.Cash += capitalRaised
	c.RecalculateValuation()
	return nil
}

// BuybackShares repurchases and extinguishes shares from circulation using corporate cash.
func (c *Corporation) BuybackShares(fromID string, shares int64, totalCost int64) error {
	if shares <= 0 {
		return fmt.Errorf("quantidade de ações para recompra deve ser positiva: %d", shares)
	}
	if c.CapTable == nil || c.CapTable[fromID] < shares {
		return fmt.Errorf("ações insuficientes na fonte %s para recompra", fromID)
	}
	if c.Cash < totalCost {
		return fmt.Errorf("caixa corporativo insuficiente para recompra: $%d (requerido $%d)", c.Cash, totalCost)
	}
	c.CapTable[fromID] -= shares
	if c.CapTable[fromID] == 0 && fromID != c.CEO_ID && fromID != "Public Float" && fromID != "Institutional" {
		delete(c.CapTable, fromID)
	}
	c.TotalShares -= shares
	c.Cash -= totalCost
	c.RecalculateValuation()
	return nil
}

// FindDivisionBySectorAndCountry returns division operating in specific country and sector.
func (c *Corporation) FindDivisionBySectorAndCountry(sectorID, countryID string) *Division {
	for i := range c.Divisions {
		if c.Divisions[i].SectorID == sectorID {
			if c.Divisions[i].CountryID == countryID || (c.Divisions[i].CountryID == "" && c.CountryID == countryID) {
				return &c.Divisions[i]
			}
		}
	}
	return nil
}

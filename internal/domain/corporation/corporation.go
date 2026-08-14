package corporation

import (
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
	ID                string          `json:"id"`
	CorpID            string          `json:"corp_id"`
	Name              string          `json:"name"`
	SectorID          string          `json:"sector_id"`
	CountryID         string          `json:"country_id"` // Country where division operates
	Revenue           int64           `json:"revenue"`
	OperatingExpense  int64           `json:"operating_expense"`
	ProfitMargin      float64         `json:"profit_margin"`
	QualityRating     float64         `json:"quality_rating"`
	TechAdvantage     float64         `json:"tech_advantage"`
	BrandPower        float64         `json:"brand_power"`
	DistributionReach float64         `json:"distribution_reach"`
	EmployeeCount     int             `json:"employee_count"`
	ManagerPersonID   string          `json:"manager_person_id"`
	PricingStrategy   PricingStrategy `json:"pricing_strategy"`
	Products          []Product       `json:"products"`
}

// BoardMember represents a seat on the board of directors.
type BoardMember struct {
	PersonID    string `json:"person_id"`
	SeatTitle   string `json:"seat_title"`
	SharesOwned int64  `json:"shares_owned"`
	Loyalty     int    `json:"loyalty"`
	Approval    int    `json:"approval"`
	IsPlayer    bool   `json:"is_player"`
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
	ID                 string           `json:"id"`
	Name               string           `json:"name"`
	Ticker             string           `json:"ticker"`
	CountryID          string           `json:"country_id"`
	CEO_ID             string           `json:"ceo_id"`
	COO_ID             string           `json:"coo_id"`
	CFO_ID             string           `json:"cfo_id"`
	CTO_ID             string           `json:"cto_id"`
	Valuation          int64            `json:"valuation"`
	Cash               int64            `json:"cash"`
	TotalDebt          int64            `json:"total_debt"`
	WeeklyRevenue      int64            `json:"weekly_revenue"`
	WeeklyOpEx         int64            `json:"weekly_opex"`
	WeeklyNetIncome    int64            `json:"weekly_net_income"`
	AnnualRevenue      int64            `json:"annual_revenue"`
	AnnualNetIncome    int64            `json:"annual_net_income"`
	DividendsPaid      int64            `json:"dividends_paid"`
	DividendPayoutPct  float64          `json:"dividend_payout_pct"` // 0.0, 0.10, 0.25, 0.50
	PublicTrust        int              `json:"public_trust"`
	GovAccess          int              `json:"gov_access"`
	BrandRating        int              `json:"brand_rating"`
	TechRating         int              `json:"tech_rating"`
	SecurityRating     int              `json:"security_rating"`
	CounterIntelRating int              `json:"counter_intel_rating"`
	IsPubliclyTraded   bool             `json:"is_publicly_traded"`
	IsBankrupt         bool             `json:"is_bankrupt"`
	TotalShares        int64            `json:"total_shares"`
	SharePrice         float64          `json:"share_price"`
	CapTable           map[string]int64 `json:"cap_table"`
	Board              []BoardMember    `json:"board"`
	Divisions          []Division       `json:"divisions"`
	DebtFacilities     []DebtLine       `json:"debt_facilities"`
	ActiveRDProjects   []RDProject      `json:"active_rd_projects"`
	UnlockedTechIDs    []string         `json:"unlocked_tech_ids"`
	Personality        string           `json:"personality"`
	Description        string           `json:"description"`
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

// RecalculateValuation updates corporate market capitalization and share price.
func (c *Corporation) RecalculateValuation() {
	c.RecalculateDebtTotal()

	baseMultiple := 12.0
	techBonus := float64(c.TechRating) * 0.1
	brandBonus := float64(c.BrandRating) * 0.05
	multiple := baseMultiple + techBonus + brandBonus

	var annualizedNet int64
	if c.AnnualNetIncome != 0 {
		annualizedNet = c.AnnualNetIncome
	} else if c.WeeklyNetIncome != 0 {
		annualizedNet = c.WeeklyNetIncome * 52
	} else {
		annualizedNet = int64(float64(c.WeeklyRevenue*52) * 0.20)
	}

	rawVal := int64(float64(annualizedNet) * multiple)
	bookValue := c.Cash - c.TotalDebt
	for _, d := range c.Divisions {
		bookValue += int64(float64(d.Revenue) * 1.5)
	}

	finalVal := rawVal
	if bookValue > finalVal {
		finalVal = bookValue
	}
	if finalVal < 500000 {
		finalVal = 500000
	}

	c.Valuation = finalVal
	if c.TotalShares > 0 {
		c.SharePrice = float64(c.Valuation) / float64(c.TotalShares)
		if math.IsNaN(c.SharePrice) || c.SharePrice < 0.01 {
			c.SharePrice = 0.01
		}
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

package corporation

import (
	"fmt"
	"math"
)

// BoardMember represents a seat on the corporate board of directors.
type BoardMember struct {
	PersonID    string `json:"person_id"`
	SeatTitle   string `json:"seat_title"`
	SharesOwned int64  `json:"shares_owned"`
	Loyalty     int    `json:"loyalty"`  // 0 - 100
	Approval    int    `json:"approval"` // 0 - 100
	IsPlayer    bool   `json:"is_player"`
}

// Product represents a commercially marketed good or service line.
type Product struct {
	ID            string  `json:"id"`
	DivisionID    string  `json:"division_id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	Quality       float64 `json:"quality"` // 0.0 - 100.0
	UnitCost      float64 `json:"unit_cost"`
	UnitPrice     float64 `json:"unit_price"`
	Innovation    float64 `json:"innovation"`     // 0.0 - 100.0
	Reputation    float64 `json:"reputation"`     // 0.0 - 100.0
	LifeSpanWeeks int     `json:"lifespan_weeks"` // Age of product in market
}

// Division represents an operating business unit within a megacorporation.
type Division struct {
	ID                string    `json:"id"`
	CorpID            string    `json:"corp_id"`
	Name              string    `json:"name"`
	SectorID          string    `json:"sector_id"`
	Revenue           int64     `json:"revenue"`
	OperatingExpense  int64     `json:"operating_expense"`
	ProfitMargin      float64   `json:"profit_margin"`
	QualityRating     float64   `json:"quality_rating"`     // 0 - 100
	TechAdvantage     float64   `json:"tech_advantage"`     // 0 - 100
	BrandPower        float64   `json:"brand_power"`        // 0 - 100
	DistributionReach float64   `json:"distribution_reach"` // 0 - 100
	EmployeeCount     int       `json:"employee_count"`
	ManagerPersonID   string    `json:"manager_person_id,omitempty"`
	Products          []Product `json:"products"`
}

// DebtLine represents an outstanding institutional credit facility or bond issue.
type DebtLine struct {
	ID            string  `json:"id"`
	CreditorName  string  `json:"creditor_name"`
	Principal     int64   `json:"principal"`
	InterestRate  float64 `json:"interest_rate"` // e.g. 0.045 = 4.5% annual
	MaturityWeeks int     `json:"maturity_weeks"`
	CreditRating  string  `json:"credit_rating"` // AAA, AA, A, BBB, BB, B, CCC, D
}

// RDProject represents an ongoing technological research initiative.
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

// Corporation represents a full megacorporation enterprise.
type Corporation struct {
	ID                 string           `json:"id"`
	Name               string           `json:"name"`
	Ticker             string           `json:"ticker"`
	CountryID          string           `json:"country_id"`
	CEO_ID             string           `json:"ceo_id"`
	Valuation          int64            `json:"valuation"`
	Cash               int64            `json:"cash"`
	TotalDebt          int64            `json:"total_debt"`
	WeeklyRevenue      int64            `json:"weekly_revenue"`
	WeeklyOpEx         int64            `json:"weekly_op_ex"`
	WeeklyNetIncome    int64            `json:"weekly_net_income"`
	AnnualRevenue      int64            `json:"annual_revenue"`
	AnnualNetIncome    int64            `json:"annual_net_income"`
	DividendsPaid      int64            `json:"dividends_paid"`
	PublicTrust        int              `json:"public_trust"`    // 0 - 100
	GovAccess          int              `json:"gov_access"`      // 0 - 100
	BrandRating        int              `json:"brand_rating"`    // 0 - 100
	TechRating         int              `json:"tech_rating"`     // 0 - 100
	SecurityRating     int              `json:"security_rating"` // 0 - 100
	CounterIntelRating int              `json:"counter_intel"`   // 0 - 100
	IsPubliclyTraded   bool             `json:"is_publicly_traded"`
	TotalShares        int64            `json:"total_shares"`
	SharePrice         float64          `json:"share_price"`
	CapTable           map[string]int64 `json:"cap_table"` // Shareholder ID/Name -> shares owned
	Board              []BoardMember    `json:"board"`
	Divisions          []Division       `json:"divisions"`
	DebtFacilities     []DebtLine       `json:"debt_facilities"`
	ActiveRDProjects   []RDProject      `json:"active_rd_projects"`
	UnlockedTechIDs    []string         `json:"unlocked_tech_ids"`
	Personality        string           `json:"personality"` // Visionary, Aggressive, Cautious, Technocrat, Opportunist
	IsBankrupt         bool             `json:"is_bankrupt"`
	Description        string           `json:"description"`
}

// CalculateTotalEmployees sums workforce across all operating divisions.
func (c Corporation) CalculateTotalEmployees() int {
	total := 0
	for _, div := range c.Divisions {
		total += div.EmployeeCount
	}
	return total
}

// PlayerOwnershipPercentage returns percentage of equity owned by playerID.
func (c Corporation) PlayerOwnershipPercentage(playerID string) float64 {
	if c.TotalShares <= 0 {
		return 100.0
	}
	owned := c.CapTable[playerID]
	return (float64(owned) / float64(c.TotalShares)) * 100.0
}

// RecalculateValuation updates share price and enterprise market cap.
func (c *Corporation) RecalculateValuation() {
	// P/E multiple heuristic modulated by tech, trust, growth, and cash
	baseAnnualEarnings := float64(c.AnnualNetIncome)
	if baseAnnualEarnings < 0 {
		baseAnnualEarnings = float64(c.AnnualRevenue) * 0.05
	}
	if baseAnnualEarnings < 1000000 {
		baseAnnualEarnings = 1000000
	}

	peMultiple := 15.0 + (float64(c.TechRating)-50.0)*0.15 + (float64(c.BrandRating)-50.0)*0.10
	if peMultiple < 5.0 {
		peMultiple = 5.0
	} else if peMultiple > 45.0 {
		peMultiple = 45.0
	}

	val := int64(baseAnnualEarnings * peMultiple)
	if val < 500000 {
		val = 500000
	}
	c.Valuation = val

	if c.TotalShares > 0 {
		c.SharePrice = math.Round((float64(c.Valuation)/float64(c.TotalShares))*100) / 100
	}
}

// HasUnlockedTech checks if tech is researched.
func (c Corporation) HasUnlockedTech(techID string) bool {
	for _, t := range c.UnlockedTechIDs {
		if t == techID {
			return true
		}
	}
	return false
}

// AddDivision adds a new operating division.
func (c *Corporation) AddDivision(div Division) {
	c.Divisions = append(c.Divisions, div)
}

// FindDivisionBySector returns pointer to division in sector if exists.
func (c *Corporation) FindDivisionBySector(sectorID string) *Division {
	for i := range c.Divisions {
		if c.Divisions[i].SectorID == sectorID {
			return &c.Divisions[i]
		}
	}
	return nil
}

// RecalculateDebtTotal sums all debt lines.
func (c *Corporation) RecalculateDebtTotal() {
	var total int64
	for _, d := range c.DebtFacilities {
		total += d.Principal
	}
	c.TotalDebt = total
}

// String provides summary.
func (c Corporation) String() string {
	return fmt.Sprintf("%s (%s) | Val: $%dB | Cash: $%dM | Debt: $%dM | CEO: %s",
		c.Name, c.Ticker, c.Valuation/1000000000, c.Cash/1000000, c.TotalDebt/1000000, c.CEO_ID)
}

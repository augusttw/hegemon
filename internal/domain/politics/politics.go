package politics

import "fmt"

// Ideology defines economic and political orientation.
type Ideology string

const (
	IdeologyFreeMarket  Ideology = "Liberal de Livre Mercado"
	IdeologyTechnocrat  Ideology = "Centro Tecnocrático"
	IdeologyProgressive Ideology = "Social Progressista"
	IdeologyNationalist Ideology = "Nacionalista Industrial"
	IdeologyGreen       Ideology = "União Ecológica"
)

// PoliticalParty represents an active parliamentary party.
type PoliticalParty struct {
	ID                string   `json:"id"`
	CountryID         string   `json:"country_id"`
	Name              string   `json:"name"`
	Ideology          Ideology `json:"ideology"`
	Popularity        float64  `json:"popularity"` // 0.0 - 100.0
	Seats             int      `json:"seats"`      // Number of parliamentary seats
	LeaderPersonID    string   `json:"leader_person_id"`
	CorporateAffinity float64  `json:"corporate_affinity"` // 0.0 - 100.0 (high = pro-business)
	InPower           bool     `json:"in_power"`
}

// Law represents a legislative bill or statutory regulation.
type Law struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Category           string  `json:"category"`
	Description        string  `json:"description"`
	TaxDelta           float64 `json:"tax_delta"`
	RDSubsidyDelta     float64 `json:"rd_subsidy_delta"`
	MarketBarrierDelta float64 `json:"market_barrier_delta"`
	LaborCostDelta     float64 `json:"labor_cost_delta"`
	PublicSupport      int     `json:"public_support"`   // 0 - 100
	BusinessSupport    int     `json:"business_support"` // 0 - 100
	IsPassed           bool    `json:"is_passed"`
	PassedYear         int     `json:"passed_year,omitempty"`
}

// LobbyCampaign represents an active corporate lobbying initiative.
type LobbyCampaign struct {
	ID            string  `json:"id"`
	CorpID        string  `json:"corp_id"`
	TargetLawID   string  `json:"target_law_id"`
	WeeklyFunding int64   `json:"weekly_funding"`
	Progress      float64 `json:"progress"` // 0.0 - 100.0
	IsActive      bool    `json:"is_active"`
}

// GovContract represents a multi-million/billion state procurement deal.
type GovContract struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	SectorID           string `json:"sector_id"`
	CountryID          string `json:"country_id"`
	AnnualValue        int64  `json:"annual_value"`
	RequiredTechRating int    `json:"required_tech_rating"`
	WinnerCorpID       string `json:"winner_corp_id,omitempty"`
	RemainingYears     int    `json:"remaining_years"`
}

// Parliament represents the legislative chamber of a nation.
type Parliament struct {
	CountryID             string           `json:"country_id"`
	TotalSeats            int              `json:"total_seats"`
	Parties               []PoliticalParty `json:"parties"`
	PrimeMinisterPersonID string           `json:"prime_minister_person_id"`
	WeeksUntilElection    int              `json:"weeks_until_election"`
	ActiveBills           []Law            `json:"active_bills"`
	PassedLaws            []Law            `json:"passed_laws"`
}

// GetRulingParty returns the party currently leading government.
func (p Parliament) GetRulingParty() *PoliticalParty {
	for i := range p.Parties {
		if p.Parties[i].InPower {
			return &p.Parties[i]
		}
	}
	if len(p.Parties) > 0 {
		return &p.Parties[0]
	}
	return nil
}

// Summary returns parliament overview.
func (p Parliament) Summary() string {
	ruling := "None"
	if rp := p.GetRulingParty(); rp != nil {
		ruling = fmt.Sprintf("%s (%d seats)", rp.Name, rp.Seats)
	}
	return fmt.Sprintf("Ruling: %s | Next Election: %d weeks | Total Seats: %d",
		ruling, p.WeeksUntilElection, p.TotalSeats)
}

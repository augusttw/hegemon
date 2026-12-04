package media

import "fmt"

// IssueSalience tracks the relative public importance (0 to 100) of political topics.
type IssueSalience struct {
	LivingCosts     int `json:"living_costs"`
	JobSecurity     int `json:"job_security"`
	TechMonopolies  int `json:"tech_monopolies"`
	NationalDefense int `json:"national_defense"`
	Healthcare      int `json:"healthcare"`
	Corruption      int `json:"corruption"`
	GreenTransition int `json:"green_transition"`
}

// DefaultIssueSalience creates a balanced baseline agenda.
func DefaultIssueSalience() IssueSalience {
	return IssueSalience{
		LivingCosts:     65,
		JobSecurity:     55,
		TechMonopolies:  40,
		NationalDefense: 35,
		Healthcare:      50,
		Corruption:      45,
		GreenTransition: 38,
	}
}

// MediaHouse represents an influential broadcasting or journalism company.
type MediaHouse struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	CountryID          string  `json:"country_id"`
	OwnerCorpID        string  `json:"owner_corp_id,omitempty"`
	AudienceReach      int     `json:"audience_reach"`    // 0 - 100
	Credibility        int     `json:"credibility"`       // 0 - 100
	IdeologyBias       string  `json:"ideology_bias"`     // Pro-Business, Progressive, Nationalist, Centrist
	PublicReputation   int     `json:"public_reputation"` // 0 - 100
	Valuation          int64   `json:"valuation"`
	Cash               int64   `json:"cash"`
	WeeklyRevenue      int64   `json:"weekly_revenue"`
	WeeklyCost         int64   `json:"weekly_cost"`
	EditorialAgenda    string  `json:"editorial_agenda"`
	InvestigativePower int     `json:"investigative_power"`
	ScandalRisk        float64 `json:"scandal_risk"`
}

// Campaign is a finite, time-bound attempt to move public attention. Reach
// creates exposure while credibility limits whether audiences believe it.
type Campaign struct {
	ID             string  `json:"id"`
	CorpID         string  `json:"corp_id"`
	MediaHouseID   string  `json:"media_house_id"`
	CountryID      string  `json:"country_id"`
	TargetIssue    string  `json:"target_issue"`
	Tone           string  `json:"tone"`
	WeeklyBudget   int64   `json:"weekly_budget"`
	RemainingWeeks int     `json:"remaining_weeks"`
	TotalReach     int64   `json:"total_reach"`
	BacklashRisk   float64 `json:"backlash_risk"`
}

// String returns formatted media house string.
func (m MediaHouse) String() string {
	owner := "Independent"
	if m.OwnerCorpID != "" {
		owner = m.OwnerCorpID
	}
	return fmt.Sprintf("%s (%s) — Reach: %d%% | Credibility: %d%% | Owner: %s",
		m.Name, m.CountryID, m.AudienceReach, m.Credibility, owner)
}

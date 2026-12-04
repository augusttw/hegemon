package campaign

// Metric identifies a systemic world value used by a campaign requirement.
type Metric string

const (
	MetricValuation            Metric = "valuation"
	MetricSurvivedWeeks        Metric = "survived_weeks"
	MetricPositiveCashWeeks    Metric = "positive_cash_weeks"
	MetricDebtRepaid           Metric = "debt_repaid"
	MetricBoardApproval        Metric = "board_approval"
	MetricPlayerOwnership      Metric = "player_ownership"
	MetricPublicCompany        Metric = "public_company"
	MetricOperatingCountries   Metric = "operating_countries"
	MetricLeadingMarkets       Metric = "leading_markets"
	MetricDynastyGenerations   Metric = "dynasty_generations"
	MetricTechRating           Metric = "tech_rating"
	MetricSecurityRating       Metric = "security_rating"
	MetricCounterIntelRating   Metric = "counter_intel_rating"
	MetricUnlockedTechnologies Metric = "unlocked_technologies"
	MetricGovernmentCountries  Metric = "government_contract_countries"
	MetricResolvedAcquisitions Metric = "resolved_acquisitions"
	MetricLargestCorpInSector  Metric = "largest_corp_in_sector"
)

// Operator defines how a current value is compared with its target.
type Operator string

const (
	AtLeast Operator = "at_least"
	AtMost  Operator = "at_most"
)

// Requirement is a measurable condition within a campaign objective.
// Current and Met are derived by the simulation and serialized for exact save fidelity.
type Requirement struct {
	Metric   Metric   `json:"metric"`
	Operator Operator `json:"operator"`
	Target   float64  `json:"target"`
	TargetID string   `json:"target_id,omitempty"`
	Label    string   `json:"label"`
	Current  float64  `json:"current,omitempty"`
	Met      bool     `json:"met,omitempty"`
}

// Objective is a long-term mandate whose requirements are all systemic facts.
type Objective struct {
	ID            string        `json:"id"`
	Title         string        `json:"title"`
	Description   string        `json:"description"`
	Requirements  []Requirement `json:"requirements"`
	Completed     bool          `json:"completed,omitempty"`
	CompletedWeek uint32        `json:"completed_week,omitempty"`
}

// Campaign tracks the scenario mandate without granting arbitrary stat bonuses.
type Campaign struct {
	ScenarioID        string      `json:"scenario_id"`
	Title             string      `json:"title"`
	Difficulty        string      `json:"difficulty"`
	InitialDebt       int64       `json:"initial_debt"`
	PositiveCashWeeks int         `json:"positive_cash_weeks"`
	Objectives        []Objective `json:"objectives"`
	Completed         bool        `json:"completed,omitempty"`
	CompletedWeek     uint32      `json:"completed_week,omitempty"`
}

// New creates an independent, mutable campaign state from immutable content definitions.
func New(scenarioID, title, difficulty string, initialDebt int64, definitions []Objective) *Campaign {
	objectives := make([]Objective, len(definitions))
	for i, definition := range definitions {
		objectives[i] = definition
		objectives[i].Completed = false
		objectives[i].CompletedWeek = 0
		objectives[i].Requirements = append([]Requirement(nil), definition.Requirements...)
		for j := range objectives[i].Requirements {
			objectives[i].Requirements[j].Current = 0
			objectives[i].Requirements[j].Met = false
		}
	}
	return &Campaign{
		ScenarioID:  scenarioID,
		Title:       title,
		Difficulty:  difficulty,
		InitialDebt: initialDebt,
		Objectives:  objectives,
	}
}

// CompletionCount returns completed and total objective counts.
func (c *Campaign) CompletionCount() (completed, total int) {
	if c == nil {
		return 0, 0
	}
	for _, objective := range c.Objectives {
		if objective.Completed {
			completed++
		}
	}
	return completed, len(c.Objectives)
}

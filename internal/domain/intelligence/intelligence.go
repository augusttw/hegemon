package intelligence

import "fmt"

// ConfidenceLevel describes report accuracy.
type ConfidenceLevel string

const (
	ConfidenceLow      ConfidenceLevel = "LOW"
	ConfidenceMedium   ConfidenceLevel = "MEDIUM"
	ConfidenceHigh     ConfidenceLevel = "HIGH"
	ConfidenceVerified ConfidenceLevel = "VERIFIED"
)

// NetworkAllocation distributes intelligence budget across the 5 pillars (sum to 100%).
type NetworkAllocation struct {
	GovRegulatory  int `json:"gov_regulatory"`  // %
	CompetitorCorp int `json:"competitor_corp"` // %
	MacroEconomic  int `json:"macro_economic"`  // %
	TechDiscovery  int `json:"tech_discovery"`  // %
	CounterIntel   int `json:"counter_intel"`   // %
}

// DefaultAllocation provides a balanced baseline.
func DefaultAllocation() NetworkAllocation {
	return NetworkAllocation{
		GovRegulatory:  25,
		CompetitorCorp: 30,
		MacroEconomic:  15,
		TechDiscovery:  15,
		CounterIntel:   15,
	}
}

// IntelReport represents an actionable intelligence dossier with incomplete estimation intervals.
type IntelReport struct {
	ID               string          `json:"id"`
	DateStr          string          `json:"date_str"`
	Category         string          `json:"category"` // Gov, Competitor, Econ, Tech, Security
	Title            string          `json:"title"`
	Summary          string          `json:"summary"`
	EstimatedProbMin int             `json:"estimated_prob_min"` // e.g. 55%
	EstimatedProbMax int             `json:"estimated_prob_max"` // e.g. 78%
	Confidence       ConfidenceLevel `json:"confidence"`
	TargetEntityID   string          `json:"target_entity_id,omitempty"`
	ExpiresWeeks     int             `json:"expires_weeks"`
	IsRead           bool            `json:"is_read"`
}

// OperationType defines a strategic intelligence operation.
type OperationType string

const (
	OpIndustrialEspionage    OperationType = "Espionagem Industrial"
	OpRegulatorySurveillance OperationType = "Vigilância Regulatória"
	OpFinancialForensics     OperationType = "Auditoria Forense de Concorrente"
	OpDisinformation         OperationType = "Campanha de Desinformação"
	OpCounterIntelAudit      OperationType = "Varredura de Contrainteligência"
)

// IntelOperation represents an active covert corporate initiative.
type IntelOperation struct {
	ID            string        `json:"id"`
	CorpID        string        `json:"corp_id"`
	Type          OperationType `json:"type"`
	TargetID      string        `json:"target_id"`
	WeeklyCost    int64         `json:"weekly_cost"`
	ProgressWeeks int           `json:"progress_weeks"`
	DurationWeeks int           `json:"duration_weeks"`
	SuccessRate   int           `json:"success_rate"`  // 0 - 100%
	ExposureRisk  int           `json:"exposure_risk"` // 0 - 100%
	IsComplete    bool          `json:"is_complete"`
}

// IntelAgency represents an organization's intelligence apparatus.
type IntelAgency struct {
	CorpID             string            `json:"corp_id"`
	WeeklyBudget       int64             `json:"weekly_budget"`
	Allocation         NetworkAllocation `json:"allocation"`
	ActiveOperations   []IntelOperation  `json:"active_operations"`
	Dossiers           []IntelReport     `json:"dossiers"`
	CounterIntelRating int               `json:"counter_intel_rating"`
}

// AddReport appends a new intelligence report.
func (ia *IntelAgency) AddReport(report IntelReport) {
	ia.Dossiers = append([]IntelReport{report}, ia.Dossiers...)
	if len(ia.Dossiers) > 20 {
		ia.Dossiers = ia.Dossiers[:20] // retain 20 most recent
	}
}

// Summary returns brief status.
func (ia IntelAgency) Summary() string {
	return fmt.Sprintf("Budget: $%dK/wk | Active Reports: %d | Active Ops: %d | CI Rating: %d",
		ia.WeeklyBudget/1000, len(ia.Dossiers), len(ia.ActiveOperations), ia.CounterIntelRating)
}

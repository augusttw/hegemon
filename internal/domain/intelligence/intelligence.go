package intelligence

import "fmt"

// ConfidenceLevel defines accuracy of intelligence estimates.
type ConfidenceLevel string

const (
	ConfidenceLow      ConfidenceLevel = "BAIXA (RUMOR)"
	ConfidenceMedium   ConfidenceLevel = "MÉDIA (FONTE ÚNICA)"
	ConfidenceHigh     ConfidenceLevel = "ALTA (VERIFICADA)"
	ConfidenceVerified ConfidenceLevel = "CERTIFICADA (GRAVAÇÃO)"
)

// RumorStatus tracks whether a market/political rumor is unverified, under probe, confirmed or refuted.
type RumorStatus string

const (
	RumorUnverified    RumorStatus = "Não Verificado"
	RumorInvestigating RumorStatus = "Em Investigação"
	RumorConfirmed     RumorStatus = "Confirmado (Fato Real)"
	RumorRefuted       RumorStatus = "Desmentido (Boato Falso)"
	RumorExploited     RumorStatus = "Explorado Estrategicamente"
)

// Rumor represents imperfect, noisy intelligence circulating in boardrooms and corridors of power.
type Rumor struct {
	ID                    string      `json:"id"`
	Category              string      `json:"category"` // Corporativo, Político, Tech, Bancário, Dinástico
	Headline              string      `json:"headline"`
	Details               string      `json:"details"`
	ConfidencePct         int         `json:"confidence_pct"` // e.g. 15% to 95%
	TrueFact              bool        `json:"true_fact"`      // Objective truth in the simulation
	TargetEntityID        string      `json:"target_entity_id"`
	TargetName            string      `json:"target_name"`
	WeekGenerated         int         `json:"week_generated"`
	ExpiresWeeks          int         `json:"expires_weeks"`
	Status                RumorStatus `json:"status"`
	InvestigationProgress int         `json:"investigation_progress"` // 0 to 100
}

// AgencyAllocation tracks budget distribution across strategic intelligence pillars.
type AgencyAllocation struct {
	GovRegulatory  int `json:"gov_regulatory"`
	CompetitorCorp int `json:"competitor_corp"`
	MacroEconomic  int `json:"macro_economic"`
	TechDiscovery  int `json:"tech_discovery"`
	CounterIntel   int `json:"counter_intel"`
}

// DefaultAllocation returns balanced allocation across 5 pillars.
func DefaultAllocation() AgencyAllocation {
	return AgencyAllocation{
		GovRegulatory:  20,
		CompetitorCorp: 30,
		MacroEconomic:  15,
		TechDiscovery:  20,
		CounterIntel:   15,
	}
}

// IntelReport represents a classified dossier or strategic early warning.
type IntelReport struct {
	ID               string          `json:"id"`
	DateStr          string          `json:"date_str"`
	Category         string          `json:"category"`
	Title            string          `json:"title"`
	Summary          string          `json:"summary"`
	EstimatedProbMin int             `json:"estimated_prob_min"`
	EstimatedProbMax int             `json:"estimated_prob_max"`
	Confidence       ConfidenceLevel `json:"confidence"`
	TargetEntityID   string          `json:"target_entity_id"`
	TargetName       string          `json:"target_name"`
	ExpiresWeeks     int             `json:"expires_weeks"`
	IsClassified     bool            `json:"is_classified"`
}

// OperationType defines a covert corporate intelligence action.
type OperationType string

const (
	OpIndustrialEspionage    OperationType = "Espionagem Industrial & Roubo de P&D"
	OpRegulatorySurveillance OperationType = "Vigilância de Bastidores em Ministérios"
	OpFinancialForensics     OperationType = "Auditoria Forense de Balanço Rival"
	OpDisinformation         OperationType = "Campanha de Desinformação na Mídia"
	OpCounterIntelAudit      OperationType = "Varredura de Contrainteligência & Caça a Toupeiras"
	OpCyberSabotage          OperationType = "Ataque Cibernético & Sabotagem Fabril"
	OpExecutiveBlackmail     OperationType = "Chantagem & Coleta de Escândalos de CEO"
)

// IntelOperation represents an active covert corporate initiative.
type IntelOperation struct {
	ID            string        `json:"id"`
	CorpID        string        `json:"corp_id"`
	Type          OperationType `json:"type"`
	TargetID      string        `json:"target_id"`
	TargetName    string        `json:"target_name"`
	WeeklyCost    int64         `json:"weekly_cost"`
	ProgressWeeks int           `json:"progress_weeks"`
	DurationWeeks int           `json:"duration_weeks"`
	SuccessRate   int           `json:"success_rate"`
	ExposureRisk  int           `json:"exposure_risk"`
	IsComplete    bool          `json:"is_complete"`
}

// IntelligenceAgency tracks a corporation's intelligence operations.
type IntelligenceAgency struct {
	CorpID             string           `json:"corp_id"`
	WeeklyBudget       int64            `json:"weekly_budget"`
	Allocation         AgencyAllocation `json:"allocation"`
	ActiveOperations   []IntelOperation `json:"active_operations"`
	Dossiers           []IntelReport    `json:"dossiers"`
	CounterIntelRating int              `json:"counter_intel_rating"`
}

// IntelAgency is an alias for IntelligenceAgency.
type IntelAgency = IntelligenceAgency

// NewAgency creates an active corporate intelligence department.
func NewAgency(corpID string, weeklyBudget int64) IntelligenceAgency {
	return IntelligenceAgency{
		CorpID:       corpID,
		WeeklyBudget: weeklyBudget,
		Allocation:   DefaultAllocation(),
	}
}

// AddReport appends a new intelligence dossier.
func (ia *IntelligenceAgency) AddReport(rep IntelReport) {
	ia.Dossiers = append([]IntelReport{rep}, ia.Dossiers...)
	if len(ia.Dossiers) > 25 {
		ia.Dossiers = ia.Dossiers[:25]
	}
}

// ValidateAllocation ensures budget distribution sums to 100%.
func (ia *IntelligenceAgency) ValidateAllocation() error {
	sum := ia.Allocation.GovRegulatory + ia.Allocation.CompetitorCorp +
		ia.Allocation.MacroEconomic + ia.Allocation.TechDiscovery + ia.Allocation.CounterIntel
	if sum != 100 {
		return fmt.Errorf("alocação de inteligência deve somar exatamente 100%% (atual: %d%%)", sum)
	}
	return nil
}

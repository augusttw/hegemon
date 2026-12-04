package campaign

import "fmt"

// HegemonTier defines the macro progression of player's empire.
type HegemonTier int

const (
	TierVentureOperator        HegemonTier = iota + 1 // Tier I
	TierMarketDisruptor                               // Tier II
	TierNationalTitan                                 // Tier III
	TierTransnationalSyndicate                        // Tier IV
	TierShadowHegemon                                 // Tier V
)

// TierTitle returns the flavorful Portuguese designation for a power tier.
func (t HegemonTier) Title() string {
	switch t {
	case TierVentureOperator:
		return "Operador de Risco (Tier I)"
	case TierMarketDisruptor:
		return "Desafiante de Mercado (Tier II)"
	case TierNationalTitan:
		return "Titã Corporativo Nacional (Tier III)"
	case TierTransnationalSyndicate:
		return "Sindicato Transnacional (Tier IV)"
	case TierShadowHegemon:
		return "Hegemon Global das Sombras (Tier V)"
	default:
		return "Operador Independente"
	}
}

// VictoryType defines the 4 distinct grand victory paths.
type VictoryType string

const (
	VictoryMonopoly       VictoryType = "Hegemonia Monopolista Global"
	VictoryDynasty        VictoryType = "Soberania Dinástica Perpétua"
	VictorySingularity    VictoryType = "Singularidade Tecnológica"
	VictoryShadowOligarch VictoryType = "Oligarquia Total & Estado Paralelo"
)

// HegemonStatus stores live power score metrics and victory tracking.
type HegemonStatus struct {
	CurrentTier       HegemonTier   `json:"current_tier"`
	PowerScore        int           `json:"power_score"` // 0 to 10,000
	FinancialScore    int           `json:"financial_score"`
	MarketPowerScore  int           `json:"market_power_score"`
	PoliticalClout    int           `json:"political_clout"`
	IntelPowerScore   int           `json:"intel_power_score"`
	DynasticScore     int           `json:"dynastic_score"`
	UnlockedPerks     []string      `json:"unlocked_perks"`
	AchievedVictories []VictoryType `json:"achieved_victories"`
	IsGlobalVictory   bool          `json:"is_global_victory"`
	VictoryReason     string        `json:"victory_reason,omitempty"`
}

// DefaultHegemonStatus initializes fresh tier 1 progression.
func DefaultHegemonStatus() HegemonStatus {
	return HegemonStatus{
		CurrentTier:       TierVentureOperator,
		PowerScore:        100,
		FinancialScore:    20,
		MarketPowerScore:  20,
		PoliticalClout:    20,
		IntelPowerScore:   20,
		DynasticScore:     20,
		UnlockedPerks:     []string{"Acesso ao Crédito Comercial Básico"},
		AchievedVictories: make([]VictoryType, 0),
	}
}

// FormatTierBadge returns a formatted visual tag.
func (h HegemonStatus) FormatTierBadge() string {
	return fmt.Sprintf("★ TIER %d: %s (Score: %d)", int(h.CurrentTier), h.CurrentTier.Title(), h.PowerScore)
}

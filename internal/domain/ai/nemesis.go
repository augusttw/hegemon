package ai

// HostilityLevel defines intensity of rival animosity.
type HostilityLevel string

const (
	HostilityCompetitive HostilityLevel = "Concorrência Áspera"
	HostilityAggressive  HostilityLevel = "Hostilidade Declarada"
	HostilityVendetta    HostilityLevel = "Vendeta Pessoal"
	HostilityTotalWar    HostilityLevel = "Guerra Corporativa Total"
)

// NemesisProfile represents a primary executive antagonist.
type NemesisProfile struct {
	ArchRivalCorpID           string         `json:"arch_rival_corp_id"`
	ArchRivalCorpName         string         `json:"arch_rival_corp_name"`
	CEO_PersonID              string         `json:"ceo_person_id"`
	CEO_Name                  string         `json:"ceo_name"`
	RivalryScore              int            `json:"rivalry_score"` // 0 to 100
	HostilityLevel            HostilityLevel `json:"hostility_level"`
	Archetype                 string         `json:"archetype"`
	CurrentScheme             string         `json:"current_scheme"`
	CurrentSchemeID           string         `json:"current_scheme_id"`
	SchemeDisrupted           bool           `json:"scheme_disrupted"`
	SchemeProgressWeeks       int            `json:"scheme_progress_weeks"`
	SchemeTotalWeeks          int            `json:"scheme_total_weeks"`
	RecentHostileAction       string         `json:"recent_hostile_action"`
	RecentPlayerCounterAction string         `json:"recent_player_counter_action"`
	TauntQuote                string         `json:"taunt_quote"`
	WeeksActive               int            `json:"weeks_active"`
	IsDefeated                bool           `json:"is_defeated"`
}

// GetHostilityLevel maps numeric score to tier.
func GetHostilityLevel(score int) HostilityLevel {
	if score >= 80 {
		return HostilityTotalWar
	}
	if score >= 55 {
		return HostilityVendetta
	}
	if score >= 30 {
		return HostilityAggressive
	}
	return HostilityCompetitive
}

// RecommendedCounter returns the counter-action that disrupts a given scheme.
// Mismatched counters still have an effect but do not stop the scheme.
func RecommendedCounter(schemeID string) string {
	switch schemeID {
	case "price_war":
		return "PriceWar"
	case "bear_raid", "blitz":
		return "MediaSmear"
	case "poach_cto", "talent_war":
		return "RetentionBonus"
	case "lobbying", "regulatory_capture":
		return "LobbyCounter"
	case "espionage":
		return "IntelligenceAudit"
	case "hostile_opa", "short_attack":
		return "FinancialDefense"
	case "supply_squeeze":
		return "PriceWar"
	case "board_infiltration":
		return "MediaSmear"
	}
	return "IntelligenceAudit"
}

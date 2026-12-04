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

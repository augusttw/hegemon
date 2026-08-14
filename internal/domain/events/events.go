package events

// EventChoice represents a selectable decision option in an event.
type EventChoice struct {
	ID                   string  `json:"id"`
	Label                string  `json:"label"`
	Cost                 int64   `json:"cost"`
	CashGain             int64   `json:"cash_gain"`
	PrestigeGain         int     `json:"prestige_gain"`
	PublicTrustGain      int     `json:"public_trust_gain"`
	GovAccessGain        int     `json:"gov_access_gain"`
	HealthGain           int     `json:"health_gain"`
	NetworkGain          int     `json:"network_gain"`
	TechBonus            int     `json:"tech_bonus"`
	MarginDelta          float64 `json:"margin_delta"`
	BoardTension         int     `json:"board_tension"`
	CounterIntelGain     int     `json:"counter_intel_gain"`
	RegulatoryRiskDelta  float64 `json:"regulatory_risk_reduction"`
	ContractRevenueGain  int64   `json:"contract_revenue_gain"`
	ValuationDelta       float64 `json:"valuation_delta"`
	DebtReduction        int64   `json:"debt_reduction"`
	SupplyResilienceGain int     `json:"supply_resilience_gain"`
	Marry                bool    `json:"marry"`
}

// GameEvent represents a story or systemic event presented to the player.
type GameEvent struct {
	ID                        string        `json:"id"`
	Title                     string        `json:"title"`
	Category                  string        `json:"category"` // personal, corporate, economic, political, intelligence, international
	Description               string        `json:"description"`
	ConditionMinAge           int           `json:"condition_min_age,omitempty"`
	ConditionMaxAge           int           `json:"condition_max_age,omitempty"`
	ConditionUnmarried        bool          `json:"condition_unmarried,omitempty"`
	ConditionHasAdultChildren bool          `json:"condition_has_adult_children,omitempty"`
	ConditionHasCorp          bool          `json:"condition_has_corp,omitempty"`
	ConditionPubliclyTraded   bool          `json:"condition_publicly_traded,omitempty"`
	ConditionMinCash          int64         `json:"condition_min_cash,omitempty"`
	CooldownWeeks             int           `json:"cooldown_weeks"`
	LastTriggeredWeek         int           `json:"last_triggered_week,omitempty"`
	BaseProbability           float64       `json:"base_probability"`
	Choices                   []EventChoice `json:"choices"`
}

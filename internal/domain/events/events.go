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

	// Expanded effect surface. Every key used by content JSON must have a
	// corresponding field here, be applied by the resolver and be validated by
	// the content linter.
	BrandGain            int     `json:"brand_gain"`
	ExecutiveLoyaltyGain int     `json:"executive_loyalty_gain"`
	BoardLoyaltyGain     int     `json:"board_loyalty_gain"`
	ProductivityGain     int     `json:"productivity_gain"`
	IntelRisk            int     `json:"intel_risk"`
	MarginBonus          float64 `json:"margin_bonus"`
	PlayerSharesGain     float64 `json:"player_shares_gain"`
	RivalRDSabotage      int     `json:"rival_rd_sabotage"`
	MarketShareOffensive float64 `json:"market_share_offensive"`
	RivalCashDamage      int64   `json:"rival_cash_damage"`
	MALeverageGain       int     `json:"ma_leverage_gain"`
	OperationalPenalty   float64 `json:"operational_penalty"`
	InternationalBoost   float64 `json:"international_revenue_boost"`
	CreditRatingBoost    bool    `json:"credit_rating_boost"`
	BoardApprovalDelta   int     `json:"board_approval_delta"`
	CapacityBoostPct     float64 `json:"capacity_boost_pct"`
	TargetRivalryDelta   int     `json:"target_rivalry_delta"`
	DilutePlayerPct      float64 `json:"dilute_player_pct"`

	NarrativeOutcome string `json:"narrative_outcome,omitempty"`
	RiskPct          int    `json:"risk_pct,omitempty"`
	RiskConsequence  string `json:"risk_consequence,omitempty"`
	RequirementsText string `json:"requirements_text,omitempty"`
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

package intelligence

// CovertHeistResult stores deep outcome details of high-stakes covert missions.
type CovertHeistResult struct {
	ID                       string  `json:"id"`
	DateStr                  string  `json:"date_str"`
	OperationType            string  `json:"operation_type"`
	TargetCorpID             string  `json:"target_corp_id"`
	TargetName               string  `json:"target_name"`
	Success                  bool    `json:"success"`
	Exposed                  bool    `json:"exposed"`
	StolenTechID             string  `json:"stolen_tech_id,omitempty"`
	StolenTechName           string  `json:"stolen_tech_name,omitempty"`
	BlackmailLeverageSummary string  `json:"blackmail_leverage_summary,omitempty"`
	SabotageImpactPct        float64 `json:"sabotage_impact_pct,omitempty"`
	DoubleAgentFlipped       bool    `json:"double_agent_flipped,omitempty"`
	Headline                 string  `json:"headline"`
	Details                  string  `json:"details"`
}

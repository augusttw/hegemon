package corporation

// TakeoverStatus tracks lifecycle of a hostile takeover bid.
type TakeoverStatus string

const (
	TakeoverPending  TakeoverStatus = "Oferta Aberta aos Acionistas"
	TakeoverSuccess  TakeoverStatus = "OPA Bem-Sucedida (Controle Adquirido)"
	TakeoverFailed   TakeoverStatus = "OPA Fracassada (Oferta Rejeitada)"
	TakeoverDefended TakeoverStatus = "Ataque Neutralizado por Defesa Societária"
)

// HostileTenderOffer models an aggressive public takeover bid on the open market.
type HostileTenderOffer struct {
	ID                  string         `json:"id"`
	AttackerCorpID      string         `json:"attacker_corp_id"`
	AttackerCorpName    string         `json:"attacker_corp_name"`
	TargetCorpID        string         `json:"target_corp_id"`
	TargetCorpName      string         `json:"target_corp_name"`
	OfferPricePerShare  float64        `json:"offer_price_per_share"`
	PremiumPct          float64        `json:"premium_pct"`
	TotalSharesSought   int64          `json:"total_shares_sought"`
	SharesTendered      int64          `json:"shares_tendered"`
	TenderPct           float64        `json:"tender_pct"`
	MinimumThresholdPct float64        `json:"minimum_threshold_pct"` // e.g. 50.1%
	WeeksRemaining      int            `json:"weeks_remaining"`
	TotalDurationWeeks  int            `json:"total_duration_weeks"`
	Status              TakeoverStatus `json:"status"`
	PoisonPillTriggered bool           `json:"poison_pill_triggered"`
	WhiteKnightCorpID   string         `json:"white_knight_corp_id,omitempty"`
	WhiteKnightStakePct float64        `json:"white_knight_stake_pct,omitempty"`
	NarrativeLog        []string       `json:"narrative_log"`
}

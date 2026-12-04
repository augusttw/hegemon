package family

// HeirMentorshipTrack defines the vocational focus for grooming dynastic successors.
type HeirMentorshipTrack string

const (
	TrackFinanceWallStreet HeirMentorshipTrack = "Mercado de Capitais & M&A"
	TrackNeuralTech        HeirMentorshipTrack = "P&D Tecnológico & Engenharia"
	TrackStatecraft        HeirMentorshipTrack = "Articulação Política & Lobbying"
	TrackBlackOps          HeirMentorshipTrack = "Inteligência Estratégica & Defesa"
	TrackCorporateLaw      HeirMentorshipTrack = "Governança Corporativa & Direito"
)

// HeirTraining records the ongoing educational development of an heir.
type HeirTraining struct {
	Track          HeirMentorshipTrack `json:"track"`
	ProgressPct    float64             `json:"progress_pct"`
	WeeksRemaining int                 `json:"weeks_remaining"`
	WeeklyCost     int64               `json:"weekly_cost"`
	MentorPersonID string              `json:"mentor_person_id,omitempty"`
	MentorName     string              `json:"mentor_name,omitempty"`
}

// DynasticMarriageOffer represents an arranged alliance proposal with another powerful House.
type DynasticMarriageOffer struct {
	ID                      string `json:"id"`
	HeirPersonID            string `json:"heir_person_id"`
	HeirName                string `json:"heir_name"`
	CandidatePersonID       string `json:"candidate_person_id"`
	CandidateName           string `json:"candidate_name"`
	CandidateDynastyName    string `json:"candidate_dynasty_name"`
	CandidatePosition       string `json:"candidate_position"`
	DowryCash               int64  `json:"dowry_cash"`
	PoliticalAffinityBonus  int    `json:"political_affinity_bonus"`
	CorporateAllianceCorpID string `json:"corporate_alliance_corp_id,omitempty"`
	Description             string `json:"description"`
	ExpiryWeeks             int    `json:"expiry_weeks"`
	IsPending               bool   `json:"is_pending"`
}

// DynastyScandal represents a damaging personal crisis involving a family member.
type DynastyScandal struct {
	ID              string `json:"id"`
	HeirPersonID    string `json:"heir_person_id"`
	HeirName        string `json:"heir_name"`
	ScandalType     string `json:"scandal_type"`
	Details         string `json:"details"`
	BribeCoverCost  int64  `json:"bribe_cover_cost"`
	PrestigePenalty int    `json:"prestige_penalty"`
	TrustPenalty    int    `json:"trust_penalty"`
	ExpiryWeeks     int    `json:"expiry_weeks"`
	IsActive        bool   `json:"is_active"`
}

package politics

import "fmt"

// Ideology defines economic and political orientation.
type Ideology string

const (
	IdeologyFreeMarket  Ideology = "Liberal de Livre Mercado"
	IdeologyTechnocrat  Ideology = "Centro Tecnocrático"
	IdeologyProgressive Ideology = "Social Progressista"
	IdeologyNationalist Ideology = "Nacionalista Industrial"
	IdeologyGreen       Ideology = "União Ecológica"
)

// PoliticalParty represents an active parliamentary party.
type PoliticalParty struct {
	ID                string   `json:"id"`
	CountryID         string   `json:"country_id"`
	Name              string   `json:"name"`
	Ideology          Ideology `json:"ideology"`
	Popularity        float64  `json:"popularity"` // 0.0 - 100.0
	Seats             int      `json:"seats"`      // Number of parliamentary seats
	LeaderPersonID    string   `json:"leader_person_id"`
	CorporateAffinity float64  `json:"corporate_affinity"` // 0.0 - 100.0 (high = pro-business)
	InPower           bool     `json:"in_power"`
}

// LawStage tracks the lifecycle of a bill.
type LawStage string

const (
	LawProposed  LawStage = "Proposta"
	LawCommittee LawStage = "Comissão"
	LawFloor     LawStage = "Plenário"
	LawPassed    LawStage = "Aprovada"
	LawRejected  LawStage = "Rejeitada"
)

// Law represents a legislative bill or statutory regulation.
type Law struct {
	ID                 string   `json:"id"`
	TemplateID         string   `json:"template_id,omitempty"`
	Name               string   `json:"name"`
	Category           string   `json:"category"`
	Description        string   `json:"description"`
	TaxDelta           float64  `json:"tax_delta"`
	RDSubsidyDelta     float64  `json:"rd_subsidy_delta"`
	MarketBarrierDelta float64  `json:"market_barrier_delta"`
	LaborCostDelta     float64  `json:"labor_cost_delta"`
	PublicSupport      int      `json:"public_support"`   // 0 - 100
	BusinessSupport    int      `json:"business_support"` // 0 - 100
	IsPassed           bool     `json:"is_passed"`
	PassedYear         int      `json:"passed_year,omitempty"`
	Stage              LawStage `json:"stage,omitempty"`
	WeeksInStage       int      `json:"weeks_in_stage,omitempty"`
	SupportScore       int      `json:"support_score,omitempty"`
	PlayerSupport      int      `json:"player_support,omitempty"`
	VotesFor           int      `json:"votes_for,omitempty"`
	VotesAgainst       int      `json:"votes_against,omitempty"`
	IntroducedYear     int      `json:"introduced_year,omitempty"`
	SponsorPartyID     string   `json:"sponsor_party_id,omitempty"`
	DecidedYear        int      `json:"decided_year,omitempty"`
}

// LobbyCampaign represents an active corporate lobbying initiative.
type LobbyCampaign struct {
	ID            string  `json:"id"`
	CorpID        string  `json:"corp_id"`
	TargetLawID   string  `json:"target_law_id"`
	WeeklyFunding int64   `json:"weekly_funding"`
	Progress      float64 `json:"progress"` // 0.0 - 100.0
	IsActive      bool    `json:"is_active"`
}

// GovContract represents a multi-million/billion state procurement deal.
type GovContract struct {
	ID                 string `json:"id"`
	Title              string `json:"title"`
	SectorID           string `json:"sector_id"`
	CountryID          string `json:"country_id"`
	AnnualValue        int64  `json:"annual_value"`
	RequiredTechRating int    `json:"required_tech_rating"`
	WinnerCorpID       string `json:"winner_corp_id,omitempty"`
	RemainingYears     int    `json:"remaining_years"`
}

// TenderStatus tracks the public procurement lifecycle.
type TenderStatus string

const (
	TenderOpen    TenderStatus = "Aberta"
	TenderAwarded TenderStatus = "Adjudicada"
	TenderExpired TenderStatus = "Encerrada sem Propostas"
)

// BidStrategy represents a real procurement trade-off between price and execution capacity.
type BidStrategy string

const (
	BidLean     BidStrategy = "Menor Preço"
	BidBalanced BidStrategy = "Técnica & Preço"
	BidPremium  BidStrategy = "Excelência Técnica"
)

// TenderBid is a binding proposal submitted by one corporation.
type TenderBid struct {
	CorpID           string      `json:"corp_id"`
	Strategy         BidStrategy `json:"strategy"`
	AnnualPrice      int64       `json:"annual_price"`
	PreparationSpend int64       `json:"preparation_spend"`
	TechnicalOffer   int         `json:"technical_offer"`
	FinalScore       float64     `json:"final_score,omitempty"`
	SubmittedWeek    uint32      `json:"submitted_week"`
	Won              bool        `json:"won,omitempty"`
}

// GovTender is an open, scored competition for a finite public contract.
type GovTender struct {
	ID                 string       `json:"id"`
	Title              string       `json:"title"`
	SectorID           string       `json:"sector_id"`
	CountryID          string       `json:"country_id"`
	AnnualBudget       int64        `json:"annual_budget"`
	ContractYears      int          `json:"contract_years"`
	RequiredTechRating int          `json:"required_tech_rating"`
	RequiredGovAccess  int          `json:"required_gov_access"`
	CreatedWeek        uint32       `json:"created_week"`
	DeadlineWeek       uint32       `json:"deadline_week"`
	Status             TenderStatus `json:"status"`
	PlayerBid          *TenderBid   `json:"player_bid,omitempty"`
	WinnerCorpID       string       `json:"winner_corp_id,omitempty"`
	WinningScore       float64      `json:"winning_score,omitempty"`
	Summary            string       `json:"summary"`
}

// Parliament represents the legislative chamber of a nation.
type Parliament struct {
	CountryID             string           `json:"country_id"`
	TotalSeats            int              `json:"total_seats"`
	Parties               []PoliticalParty `json:"parties"`
	PrimeMinisterPersonID string           `json:"prime_minister_person_id"`
	WeeksUntilElection    int              `json:"weeks_until_election"`
	ActiveBills           []Law            `json:"active_bills"`
	PassedLaws            []Law            `json:"passed_laws"`
}

// GetRulingParty returns the party currently leading government.
func (p Parliament) GetRulingParty() *PoliticalParty {
	for i := range p.Parties {
		if p.Parties[i].InPower {
			return &p.Parties[i]
		}
	}
	if len(p.Parties) > 0 {
		return &p.Parties[0]
	}
	return nil
}

// Summary returns parliament overview.
func (p Parliament) Summary() string {
	ruling := "None"
	if rp := p.GetRulingParty(); rp != nil {
		ruling = fmt.Sprintf("%s (%d seats)", rp.Name, rp.Seats)
	}
	return fmt.Sprintf("Ruling: %s | Next Election: %d weeks | Total Seats: %d",
		ruling, p.WeeksUntilElection, p.TotalSeats)
}

// LawDeltas aggregates the economic effect of all statutes passed by a
// parliament. It is the bridge between legislation and operating economics.
type LawDeltas struct {
	TaxDelta           float64 `json:"tax_delta"`
	RDSubsidyDelta     float64 `json:"rd_subsidy_delta"`
	MarketBarrierDelta float64 `json:"market_barrier_delta"`
	LaborCostDelta     float64 `json:"labor_cost_delta"`
}

// PassedDeltas sums every passed law in the parliament.
func (p Parliament) PassedDeltas() LawDeltas {
	deltas := LawDeltas{}
	for _, law := range p.PassedLaws {
		deltas.TaxDelta += law.TaxDelta
		deltas.RDSubsidyDelta += law.RDSubsidyDelta
		deltas.MarketBarrierDelta += law.MarketBarrierDelta
		deltas.LaborCostDelta += law.LaborCostDelta
	}
	return deltas
}

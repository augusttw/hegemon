package domain

import (
	"fmt"
	"hegemon/internal/domain/ai"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/economy"
	"hegemon/internal/domain/events"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/history"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/international"
	"hegemon/internal/domain/justice"
	"hegemon/internal/domain/market"
	"hegemon/internal/domain/media"
	"hegemon/internal/domain/meeting"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/domain/relations"
	"hegemon/internal/domain/research"
	"hegemon/internal/domain/situation"
	"sort"
)

// AlertRule is a persistent executive early-warning threshold. The simulation
// evaluates it from real world state rather than fabricating notifications.
type AlertRule struct {
	ID                string  `json:"id"`
	Label             string  `json:"label"`
	Metric            string  `json:"metric"`
	Above             float64 `json:"above,omitempty"`
	Below             float64 `json:"below,omitempty"`
	Enabled           bool    `json:"enabled"`
	Severity          string  `json:"severity"`
	LastTriggeredWeek uint32  `json:"last_triggered_week"`
}

// StrategicAlert is a saved, auditable warning shown in the command center.
type StrategicAlert struct {
	ID           string  `json:"id"`
	RuleID       string  `json:"rule_id"`
	Week         uint32  `json:"week"`
	Severity     string  `json:"severity"`
	Message      string  `json:"message"`
	CurrentValue float64 `json:"current_value"`
	Read         bool    `json:"read"`
}

// TutorialState keeps onboarding inside the savegame and out of simulation
// internals. It is deliberately dismissible and never grants bonuses.
type TutorialState struct {
	Enabled   bool `json:"enabled"`
	Step      int  `json:"step"`
	Completed bool `json:"completed"`
}

// World represents the comprehensive state of the simulation universe.
type World struct {
	Seed           uint64 `json:"seed"`
	ScenarioID     string `json:"scenario_id"`
	PlayerPersonID string `json:"player_person_id"`
	PlayerCorpID   string `json:"player_corp_id"`
	PlayerFamilyID string `json:"player_family_id"`

	People                map[string]*person.Person                    `json:"people"`
	Families              map[string]*family.Family                    `json:"families"`
	Corporations          map[string]*corporation.Corporation          `json:"corporations"`
	Markets               map[string]*market.Market                    `json:"markets"`
	Economies             map[string]*economy.Economy                  `json:"economies"`
	Countries             map[string]*international.Country            `json:"countries"`
	Diplomacy             map[string]*international.DiplomaticRelation `json:"diplomacy"`
	Parliaments           map[string]*politics.Parliament              `json:"parliaments"`
	MediaHouses           map[string]*media.MediaHouse                 `json:"media_houses"`
	MediaCampaigns        []media.Campaign                             `json:"media_campaigns"`
	IssueSalience         map[string]*media.IssueSalience              `json:"issue_salience"`
	IntelAgencies         map[string]*intelligence.IntelAgency         `json:"intel_agencies"`
	TechTree              *research.TechTree                           `json:"tech_tree"`
	RelGraph              *relations.Graph                             `json:"rel_graph"`
	Archive               *history.Archive                             `json:"archive"`
	Campaign              *campaign.Campaign                           `json:"campaign,omitempty"`
	GovContracts          []politics.GovContract                       `json:"gov_contracts"`
	GovTenders            []politics.GovTender                         `json:"gov_tenders"`
	InstitutionalFunds    map[string]*corporation.InstitutionalFund    `json:"institutional_funds"`
	StockOrders           []corporation.StockOrder                     `json:"stock_orders"`
	ShortPositions        []corporation.ShortPosition                  `json:"short_positions"`
	SupplyChains          map[string]*international.SupplyChainNode    `json:"supply_chains"`
	SupplyContracts       []international.SupplyContract               `json:"supply_contracts"`
	ExecutiveMarket       []string                                     `json:"executive_market"`
	MergerDeals           map[string]*corporation.MergerDeal           `json:"merger_deals"`
	IntercompanyContracts []corporation.IntercompanyContract           `json:"intercompany_contracts"`
	AlertRules            []AlertRule                                  `json:"alert_rules"`
	StrategicAlerts       []StrategicAlert                             `json:"strategic_alerts"`
	Tutorial              TutorialState                                `json:"tutorial"`
	InsiderTradingRisk    int                                          `json:"insider_trading_risk"`
	RelatedPartyRisk      int                                          `json:"related_party_risk"`
	EmbezzledTotal        int64                                        `json:"embezzled_total"`
	CriminalCase          *justice.CriminalCase                        `json:"criminal_case,omitempty"`

	ActiveSituations   map[string]*situation.Situation `json:"active_situations"`
	ResolvedSituations []*situation.Situation          `json:"resolved_situations"`
	SituationHistory   []narrative.SituationRecord     `json:"situation_history"`
	EventHistory       []narrative.SituationRecord     `json:"event_history"`
	EventCooldowns     map[string]int                  `json:"event_cooldowns"`
	ScheduledTriggers  []narrative.ScheduledTrigger    `json:"scheduled_triggers"`
	ActiveArcs         []narrative.ArcState            `json:"active_arcs"`
	Rumors             []intelligence.Rumor            `json:"rumors"`

	HegemonStatus      campaign.HegemonStatus           `json:"hegemon_status"`
	Nemesis            *ai.NemesisProfile               `json:"nemesis,omitempty"`
	HostileTakeovers   []corporation.HostileTenderOffer `json:"hostile_takeovers"`
	HeirTrainings      map[string]family.HeirTraining   `json:"heir_trainings"`
	MarriageOffers     []family.DynasticMarriageOffer   `json:"marriage_offers"`
	ActiveScandals     []family.DynastyScandal          `json:"active_scandals"`
	CovertHeistReports []intelligence.CovertHeistResult `json:"covert_heist_reports"`

	PendingEvent     *events.GameEvent          `json:"pending_event,omitempty"`
	PendingSituation *situation.Situation       `json:"pending_situation,omitempty"`
	PendingMeeting   *meeting.Meeting           `json:"pending_meeting,omitempty"`
	PendingBoardVote *corporation.BoardProposal `json:"pending_board_vote,omitempty"`
	GameOver         bool                       `json:"game_over"`
	GameOverReason   string                     `json:"game_over_reason,omitempty"`
}

// NewWorld allocates an initialized empty world state container.
func NewWorld(seed uint64) *World {
	return &World{
		Seed:               seed,
		People:             make(map[string]*person.Person),
		Families:           make(map[string]*family.Family),
		Corporations:       make(map[string]*corporation.Corporation),
		Markets:            make(map[string]*market.Market),
		Economies:          make(map[string]*economy.Economy),
		Countries:          make(map[string]*international.Country),
		Diplomacy:          make(map[string]*international.DiplomaticRelation),
		Parliaments:        make(map[string]*politics.Parliament),
		MediaHouses:        make(map[string]*media.MediaHouse),
		MediaCampaigns:     make([]media.Campaign, 0),
		IssueSalience:      make(map[string]*media.IssueSalience),
		IntelAgencies:      make(map[string]*intelligence.IntelAgency),
		TechTree:           research.NewTechTree(),
		RelGraph:           relations.NewGraph(),
		Archive:            history.NewArchive(),
		GovContracts:       make([]politics.GovContract, 0),
		GovTenders:         make([]politics.GovTender, 0),
		InstitutionalFunds: make(map[string]*corporation.InstitutionalFund),
		StockOrders:        make([]corporation.StockOrder, 0),
		ShortPositions:     make([]corporation.ShortPosition, 0),
		SupplyChains:       make(map[string]*international.SupplyChainNode),
		SupplyContracts:    make([]international.SupplyContract, 0),
		ExecutiveMarket:    make([]string, 0),
		MergerDeals:        make(map[string]*corporation.MergerDeal),
		AlertRules:         make([]AlertRule, 0),
		StrategicAlerts:    make([]StrategicAlert, 0),
		Tutorial:           TutorialState{Enabled: true},
		ActiveSituations:   make(map[string]*situation.Situation),
		ResolvedSituations: make([]*situation.Situation, 0),
		EventCooldowns:     make(map[string]int),
		Rumors:             make([]intelligence.Rumor, 0),
		HegemonStatus:      campaign.DefaultHegemonStatus(),
		HostileTakeovers:   make([]corporation.HostileTenderOffer, 0),
		HeirTrainings:      make(map[string]family.HeirTraining),
		MarriageOffers:     make([]family.DynasticMarriageOffer, 0),
		ActiveScandals:     make([]family.DynastyScandal, 0),
		CovertHeistReports: make([]intelligence.CovertHeistResult, 0),
	}
}

// GetPlayer returns the player's active protagonist.
func (w *World) GetPlayer() *person.Person {
	if w.PlayerPersonID == "" {
		return nil
	}
	return w.People[w.PlayerPersonID]
}

// GetPlayerCorp returns the player's primary corporation.
func (w *World) GetPlayerCorp() *corporation.Corporation {
	if w.PlayerCorpID == "" {
		return nil
	}
	return w.Corporations[w.PlayerCorpID]
}

// GetPlayerFamily returns the player's family house.
func (w *World) GetPlayerFamily() *family.Family {
	if w.PlayerFamilyID == "" {
		return nil
	}
	return w.Families[w.PlayerFamilyID]
}

// GetPlayerIntel returns the player's intelligence agency.
func (w *World) GetPlayerIntel() *intelligence.IntelAgency {
	if w.PlayerCorpID == "" {
		return nil
	}
	if agency, exists := w.IntelAgencies[w.PlayerCorpID]; exists {
		return agency
	}
	agency := &intelligence.IntelAgency{
		CorpID:             w.PlayerCorpID,
		WeeklyBudget:       10_000,
		Allocation:         intelligence.DefaultAllocation(),
		ActiveOperations:   nil,
		Dossiers:           nil,
		CounterIntelRating: 65,
	}
	if corp := w.GetPlayerCorp(); corp != nil {
		annual := corp.TrailingAnnualRevenue
		if annual <= 0 {
			annual = corp.WeeklyRevenue * 52
		}
		if annual > 0 {
			// A lean intelligence desk costs roughly 2% of revenue.
			agency.WeeklyBudget = annual / 52 / 50
			if agency.WeeklyBudget < 5_000 {
				agency.WeeklyBudget = 5_000
			}
			if agency.WeeklyBudget > 5_000_000 {
				agency.WeeklyBudget = 5_000_000
			}
		}
	}
	w.IntelAgencies[w.PlayerCorpID] = agency
	return agency
}

// Summary returns high-level diagnostic string.
func (w World) Summary() string {
	player := w.GetPlayer()
	pName := "None"
	pAge := 0
	if player != nil {
		pName = player.FullName()
		pAge = player.Age
	}
	corp := w.GetPlayerCorp()
	cName := "None"
	cVal := int64(0)
	if corp != nil {
		cName = corp.Name
		cVal = corp.Valuation
	}
	return fmt.Sprintf("Player: %s (Age %d) | Corp: %s (%s) | World Corps: %d | People: %d",
		pName, pAge, cName, shortMoney(cVal), len(w.Corporations), len(w.People))
}

// GetHoldingsForEntity returns all corporate equity stakes held by a given entity ID.
func (w *World) GetHoldingsForEntity(entityID string) []corporation.StockHolding {
	var holdings []corporation.StockHolding
	corpIDs := make([]string, 0, len(w.Corporations))
	for k := range w.Corporations {
		corpIDs = append(corpIDs, k)
	}
	sort.Strings(corpIDs)

	for _, cID := range corpIDs {
		c := w.Corporations[cID]
		if c == nil || c.IsBankrupt || c.TotalShares <= 0 {
			continue
		}
		shares := c.CapTable[entityID]
		if shares > 0 {
			pct := (float64(shares) / float64(c.TotalShares)) * 100.0
			mktVal := int64(float64(shares) * c.SharePrice)
			divYield := 0.0
			if c.Valuation > 0 && c.DividendsPaid > 0 {
				divYield = (float64(c.DividendsPaid) / float64(c.Valuation)) * 100.0
			}
			divTotal := int64(float64(c.DividendsPaid) * (float64(shares) / float64(c.TotalShares)))
			holdings = append(holdings, corporation.StockHolding{
				CorpID:              c.ID,
				CorpName:            c.Name,
				Ticker:              c.Ticker,
				Shares:              shares,
				Percentage:          pct,
				CurrentPrice:        c.SharePrice,
				MarketValue:         mktVal,
				AnnualDividendYield: divYield,
				AnnualDividendTotal: divTotal,
				IsPublic:            c.IsPubliclyTraded,
				IsControlling:       pct >= 50.0,
			})
		}
	}
	return holdings
}

// GetNetWorth returns total net worth of a person (liquid cash + market value of all stock holdings).
func (w *World) GetNetWorth(personID string) int64 {
	p := w.People[personID]
	if p == nil {
		return 0
	}
	total := p.Wealth
	holdings := w.GetHoldingsForEntity(personID)
	for _, h := range holdings {
		total += h.MarketValue
	}
	return total
}

// AddStrategicAlert appends an operational warning or strategic notification to the command center queue.
func (w *World) AddStrategicAlert(severity, message string, week int) {
	if w.StrategicAlerts == nil {
		w.StrategicAlerts = make([]StrategicAlert, 0)
	}
	w.StrategicAlerts = append([]StrategicAlert{{
		ID:       fmt.Sprintf("alert_%d_%d", week, len(w.StrategicAlerts)+1),
		Severity: severity,
		Message:  message,
		Week:     uint32(week),
	}}, w.StrategicAlerts...)

	if len(w.StrategicAlerts) > 40 {
		w.StrategicAlerts = w.StrategicAlerts[:40]
	}
}

// shortMoney is a compact money formatter for diagnostics and summaries.
func shortMoney(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	switch {
	case v >= 1_000_000_000_000:
		return fmt.Sprintf("%s$%.2fT", sign, float64(v)/1_000_000_000_000)
	case v >= 1_000_000_000:
		return fmt.Sprintf("%s$%.2fB", sign, float64(v)/1_000_000_000)
	case v >= 1_000_000:
		return fmt.Sprintf("%s$%.2fM", sign, float64(v)/1_000_000)
	default:
		return fmt.Sprintf("%s$%d", sign, v)
	}
}

// IsPlayerJailed reports whether the protagonist is serving a criminal
// sentence and therefore cannot hold executive office.
func (w *World) IsPlayerJailed() bool {
	return w != nil && w.CriminalCase != nil && w.CriminalCase.JailedWeeksRemain > 0
}

// IsPlayerExiled reports whether the protagonist is in political exile.
func (w *World) IsPlayerExiled() bool {
	return w != nil && w.CriminalCase != nil && w.CriminalCase.ExileWeeksRemain > 0
}

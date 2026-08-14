package domain

import (
	"fmt"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/economy"
	"hegemon/internal/domain/events"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/history"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/international"
	"hegemon/internal/domain/market"
	"hegemon/internal/domain/media"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/domain/relations"
	"hegemon/internal/domain/research"
)

// World represents the comprehensive state of the simulation universe.
type World struct {
	Seed           uint64 `json:"seed"`
	ScenarioID     string `json:"scenario_id"`
	PlayerPersonID string `json:"player_person_id"`
	PlayerCorpID   string `json:"player_corp_id"`
	PlayerFamilyID string `json:"player_family_id"`

	People        map[string]*person.Person                    `json:"people"`
	Families      map[string]*family.Family                    `json:"families"`
	Corporations  map[string]*corporation.Corporation          `json:"corporations"`
	Markets       map[string]*market.Market                    `json:"markets"`
	Economies     map[string]*economy.Economy                  `json:"economies"`
	Countries     map[string]*international.Country            `json:"countries"`
	Diplomacy     map[string]*international.DiplomaticRelation `json:"diplomacy"`
	Parliaments   map[string]*politics.Parliament              `json:"parliaments"`
	MediaHouses   map[string]*media.MediaHouse                 `json:"media_houses"`
	IssueSalience map[string]*media.IssueSalience              `json:"issue_salience"`
	IntelAgencies map[string]*intelligence.IntelAgency         `json:"intel_agencies"`
	TechTree      *research.TechTree                           `json:"tech_tree"`
	RelGraph      *relations.Graph                             `json:"rel_graph"`
	Archive       *history.Archive                             `json:"archive"`
	GovContracts  []politics.GovContract                       `json:"gov_contracts"`

	PendingEvent   *events.GameEvent `json:"pending_event,omitempty"`
	GameOver       bool              `json:"game_over"`
	GameOverReason string            `json:"game_over_reason,omitempty"`
}

// NewWorld allocates an initialized empty world state container.
func NewWorld(seed uint64) *World {
	return &World{
		Seed:          seed,
		People:        make(map[string]*person.Person),
		Families:      make(map[string]*family.Family),
		Corporations:  make(map[string]*corporation.Corporation),
		Markets:       make(map[string]*market.Market),
		Economies:     make(map[string]*economy.Economy),
		Countries:     make(map[string]*international.Country),
		Diplomacy:     make(map[string]*international.DiplomaticRelation),
		Parliaments:   make(map[string]*politics.Parliament),
		MediaHouses:   make(map[string]*media.MediaHouse),
		IssueSalience: make(map[string]*media.IssueSalience),
		IntelAgencies: make(map[string]*intelligence.IntelAgency),
		TechTree:      research.NewTechTree(),
		RelGraph:      relations.NewGraph(),
		Archive:       history.NewArchive(),
		GovContracts:  make([]politics.GovContract, 0),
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
		WeeklyBudget:       500000,
		Allocation:         intelligence.DefaultAllocation(),
		ActiveOperations:   nil,
		Dossiers:           nil,
		CounterIntelRating: 65,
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
		cVal = corp.Valuation / 1000000000
	}
	return fmt.Sprintf("Player: %s (Age %d) | Corp: %s ($%dB) | World Corps: %d | People: %d",
		pName, pAge, cName, cVal, len(w.Corporations), len(w.People))
}

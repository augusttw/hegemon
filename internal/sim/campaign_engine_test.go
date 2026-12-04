package sim_test

import (
	"math"
	"testing"

	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func generateCampaignWorld(t *testing.T, scenarioID string) (*data.ContentBundle, *rng.PRNG, worldState) {
	t.Helper()
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(77123)
	w, cal, err := sim.GenerateWorld(content, prng, scenarioID, "Ari Vance", "Vance Systems", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	return content, prng, worldState{world: w, calendar: cal}
}

func TestDynasticSuccessionUsesRegencyAndRemainsChainable(t *testing.T) {
	_, prng, state := generateCampaignWorld(t, "scenario_sandbox")
	w := state.world
	oldPlayer := w.GetPlayer()
	family := w.GetPlayerFamily()
	corp := w.GetPlayerCorp()

	minor := &person.Person{
		ID:        "heir_minor",
		FirstName: "Nova",
		LastName:  family.Surname,
		Age:       12,
		FamilyID:  family.ID,
		FatherID:  oldPlayer.ID,
		IsAlive:   true,
		Role:      person.RoleHeir,
	}
	w.People[minor.ID] = minor
	family.AddMember(minor.ID)
	family.Will.PrimaryHeirID = minor.ID
	oldPlayer.IsAlive = false

	sim.ExecuteDynasticSuccession(w, &state.calendar, prng)
	if w.PlayerPersonID != minor.ID || w.GameOver {
		t.Fatalf("minor regency did not preserve the dynasty: player=%s gameOver=%v", w.PlayerPersonID, w.GameOver)
	}
	if minor.EmployerCorpID != corp.ID || corp.CEO_ID != minor.ID {
		t.Fatalf("regent heir was not connected to corporation leadership")
	}

	adult := &person.Person{
		ID:        "heir_adult",
		FirstName: "Orion",
		LastName:  family.Surname,
		Age:       30,
		FamilyID:  family.ID,
		IsAlive:   true,
		Role:      person.RoleHeir,
	}
	w.People[adult.ID] = adult
	family.AddMember(adult.ID)
	minor.IsAlive = false
	sim.ExecuteDynasticSuccession(w, &state.calendar, prng)
	if w.PlayerPersonID != adult.ID || adult.EmployerCorpID != corp.ID || w.GameOver {
		t.Fatalf("second succession failed: player=%s employer=%s gameOver=%v", w.PlayerPersonID, adult.EmployerCorpID, w.GameOver)
	}
}

// worldState keeps this test's setup compact without exposing simulation internals.
type worldState struct {
	world    *domain.World
	calendar calendar.Date
}

func TestCampaignUsesScenarioOwnershipAndConservesShares(t *testing.T) {
	_, _, state := generateCampaignWorld(t, "scenario_corporate_prodigy")
	corp := state.world.GetPlayerCorp()
	player := state.world.GetPlayer()

	if got := corp.PlayerOwnershipPercentage(player.ID); math.Abs(got-28.0) > 0.001 {
		t.Fatalf("player ownership = %.3f%%, want 28%%", got)
	}
	var capTableTotal int64
	for _, shares := range corp.CapTable {
		capTableTotal += shares
	}
	if capTableTotal != corp.TotalShares {
		t.Fatalf("cap table sum = %d, total shares = %d", capTableTotal, corp.TotalShares)
	}
	if state.world.Campaign == nil || len(state.world.Campaign.Objectives) != 3 {
		t.Fatalf("structured campaign was not initialized")
	}
	if player.Role != person.RoleCTO || corp.CTO_ID != player.ID || corp.CEO_ID == player.ID {
		t.Fatalf("corporate prodigy roles are not differentiated: role=%s CEO=%s CTO=%s", player.Role, corp.CEO_ID, corp.CTO_ID)
	}
}

func TestScenariosStartInTheirSignatureSectors(t *testing.T) {
	cases := map[string]string{
		"scenario_garage_startup":    "ai",
		"scenario_fallen_dynasty":    "logistics",
		"scenario_hostile_world":     "energy",
		"scenario_biotech_emperor":   "biotech",
		"scenario_aerospace_hegemon": "aerospace",
	}
	for scenarioID, wantSector := range cases {
		t.Run(scenarioID, func(t *testing.T) {
			_, _, state := generateCampaignWorld(t, scenarioID)
			corp := state.world.GetPlayerCorp()
			if len(corp.Divisions) == 0 || corp.Divisions[0].SectorID != wantSector {
				t.Fatalf("starting sector = %v, want %s", corp.Divisions, wantSector)
			}
			if corp.Divisions[0].CountryID == "" {
				t.Fatalf("starting division has no country")
			}
		})
	}
}

func TestCampaignTracksConsecutiveCashAndRecordsMilestoneOnce(t *testing.T) {
	_, _, state := generateCampaignWorld(t, "scenario_garage_startup")
	corp := state.world.GetPlayerCorp()
	corp.Cash = 1

	initialChronicle := len(state.world.Archive.Chronicle)
	for i := 0; i < 52; i++ {
		state.calendar.Advance()
		sim.EvaluateCampaign(state.world, &state.calendar, true)
	}

	objective := state.world.Campaign.Objectives[1]
	if !objective.Completed || objective.CompletedWeek != 52 {
		t.Fatalf("cash mandate not completed at week 52: %+v", objective)
	}
	if state.world.Campaign.PositiveCashWeeks != 52 {
		t.Fatalf("positive cash streak = %d, want 52", state.world.Campaign.PositiveCashWeeks)
	}
	if got := len(state.world.Archive.Chronicle); got != initialChronicle+1 {
		t.Fatalf("chronicle entries = %d, want %d", got, initialChronicle+1)
	}

	state.calendar.Advance()
	sim.EvaluateCampaign(state.world, &state.calendar, true)
	if got := len(state.world.Archive.Chronicle); got != initialChronicle+1 {
		t.Fatalf("completed milestone was recorded twice; chronicle entries = %d", got)
	}

	corp.Cash = -1
	state.calendar.Advance()
	sim.EvaluateCampaign(state.world, &state.calendar, true)
	if state.world.Campaign.PositiveCashWeeks != 0 {
		t.Fatalf("cash streak did not reset after negative cash")
	}
	if requirement := state.world.Campaign.Objectives[1].Requirements[0]; !requirement.Met || requirement.Current != 52 {
		t.Fatalf("completed mandate snapshot regressed: %+v", requirement)
	}
}

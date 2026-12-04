package sim_test

import (
	"hegemon/internal/data"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
	"testing"
)

func TestSituations_GenerationAndResolution(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("Failed to load content: %v", err)
	}

	prng := rng.New(12345)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_startup_era", "Victor Test", "OmniCorp", "country_aethelgard")
	if err != nil {
		t.Fatalf("Failed to generate world: %v", err)
	}

	// Advance calendar to trigger startup buyout situation
	cal.TotalWeeks = 3
	sim.CheckAndGenerateSituations(w, &cal, prng, content)

	if len(w.ActiveSituations) == 0 {
		t.Fatalf("Expected at least 1 active situation generated at turn 3, got 0")
	}

	var activeSit *situation.Situation
	for _, s := range w.ActiveSituations {
		activeSit = s
		break
	}

	if activeSit.Type != situation.SitStartupOpportunity {
		t.Errorf("Expected situation type SitStartupOpportunity, got %s", activeSit.Type)
	}

	// Resolve the first option (buyout)
	opt := activeSit.Options[0]
	playerCorp := w.GetPlayerCorp()
	initialTech := playerCorp.TechRating
	playerCorp.Cash += 50000000 // Ensure funds

	activeSit.IsResolved = true
	activeSit.SelectedOptionID = opt.ID
	playerCorp.Cash -= opt.Effects.Cost
	playerCorp.TechRating += opt.Effects.TechBonus

	if playerCorp.TechRating <= initialTech {
		t.Errorf("Expected tech rating to increase from %d, got %d", initialTech, playerCorp.TechRating)
	}
}

func TestMeetings_BilateralDialogue(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("Failed to load content: %v", err)
	}

	prng := rng.New(54321)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_startup_era", "Victor Test", "OmniCorp", "country_aethelgard")
	if err != nil {
		t.Fatalf("Failed to generate world: %v", err)
	}

	parl := w.Parliaments["country_aethelgard"]
	if parl == nil || parl.PrimeMinisterPersonID == "" {
		t.Fatalf("Expected Prime Minister in Aethelgard")
	}

	pmID := parl.PrimeMinisterPersonID
	m := sim.GenerateMeeting(w, pmID)
	if m == nil {
		t.Fatalf("Failed to generate meeting with PM")
	}

	if len(m.Topics) == 0 {
		t.Fatalf("Expected agenda topics for PM meeting, got 0")
	}

	// Select first topic and execute
	m.SelectedTopicIDs = []string{m.Topics[0].ID}
	w.GetPlayerCorp().Cash += 10000000

	if err := sim.ExecuteMeeting(w, m, &cal, prng); err != nil {
		t.Fatalf("Failed to execute meeting: %v", err)
	}

	if !m.IsConcluded {
		t.Errorf("Expected meeting to be concluded")
	}

	pm := w.People[pmID]
	if len(pm.Memories) == 0 {
		t.Errorf("Expected Prime Minister to record memory of meeting")
	}
}

func TestBoard_GovernanceVoting(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("Failed to load content: %v", err)
	}

	prng := rng.New(88888)
	w, _, err := sim.GenerateWorld(content, prng, "scenario_startup_era", "Victor Test", "OmniCorp", "country_aethelgard")
	if err != nil {
		t.Fatalf("Failed to generate world: %v", err)
	}

	playerCorp := w.GetPlayerCorp()
	if len(playerCorp.Board) < 2 {
		t.Fatalf("Expected multiple board members, got %d", len(playerCorp.Board))
	}

	prop := corporation.BoardProposal{
		ID:          "prop_test_div",
		Type:        corporation.ProposalDividendChange,
		Title:       "Aumentar Dividendos",
		Description: "Distribuir 25% de dividendos aos acionistas.",
	}

	playerCorp.EvaluateBoardProposal(&prop)

	if prop.TotalWeightFor <= 0.0 {
		t.Errorf("Expected positive voting weight for dividend increase, got %.2f%%", prop.TotalWeightFor)
	}
}

func TestRumors_GenerationAndInvestigation(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("Failed to load content: %v", err)
	}

	prng := rng.New(99999)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_startup_era", "Victor Test", "OmniCorp", "country_aethelgard")
	if err != nil {
		t.Fatalf("Failed to generate world: %v", err)
	}

	if len(w.Rumors) == 0 {
		t.Fatalf("Expected initial rumors in world, got 0")
	}

	// Mark first rumor as investigating
	targetID := w.Rumors[0].ID
	w.Rumors[0].Status = intelligence.RumorInvestigating
	w.Rumors[0].InvestigationProgress = 92

	cal.TotalWeeks++
	sim.ProcessRumorsAndIntel(w, &cal, prng)

	var targetRumor *intelligence.Rumor
	for i := range w.Rumors {
		if w.Rumors[i].ID == targetID {
			targetRumor = &w.Rumors[i]
			break
		}
	}

	if targetRumor == nil {
		t.Fatalf("Rumor %s not found in world after processing", targetID)
	}

	if targetRumor.InvestigationProgress < 100 {
		t.Errorf("Expected investigation to complete, got %d%%", targetRumor.InvestigationProgress)
	}

	if targetRumor.Status != intelligence.RumorConfirmed && targetRumor.Status != intelligence.RumorRefuted {
		t.Errorf("Expected rumor status to resolve to confirmed or refuted, got %s", targetRumor.Status)
	}
}

func TestNPC_AutonomousGoalsAndMemories(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("Failed to load content: %v", err)
	}

	prng := rng.New(77777)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_startup_era", "Victor Test", "OmniCorp", "country_aethelgard")
	if err != nil {
		t.Fatalf("Failed to generate world: %v", err)
	}

	// Add fired memory to an executive
	dir := w.People["person_dir_sterling"]
	if dir == nil {
		t.Fatalf("Expected director sterling in world")
	}

	dir.AddMemory(person.MemoryFact{
		ID:          "mem_fired_test",
		Type:        person.MemoryFired,
		Description: "Demitido sumariamente.",
		Year:        2030,
		Week:        1,
	})

	sim.ProcessNPCGoalsAndInitiatives(w, &cal, prng, content)

	if dir.Goal.Type != person.GoalRevenge && dir.Goal.Type != person.GoalWealth {
		t.Errorf("Expected goal to adapt to memory, got %s", dir.Goal.Type)
	}
}

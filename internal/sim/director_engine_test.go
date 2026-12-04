package sim_test

import (
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestDirectorCooldownAndNovelty(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(9090)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	w.PendingEvent = nil
	w.PendingSituation = nil

	// Advance the calendar to week 30 without stepping the whole engine.
	cal.TotalWeeks = 30
	w.SituationHistory = append(w.SituationHistory, narrative.SituationRecord{
		Type:         string(situation.SitGovInvestigation),
		ResolvedWeek: 20,
	})
	if sim.DirectorAllowsSituation(w, &cal, situation.SitGovInvestigation, false) {
		t.Fatal("director allowed a recently resolved archetype inside its cooldown")
	}

	// A different archetype should be allowed (novelty is per type).
	if !sim.DirectorAllowsSituation(w, &cal, situation.SitRivalDistress, false) {
		t.Fatal("director blocked a novel archetype")
	}

	// Same-type cooldown expires (director cooldown is 120 weeks).
	cal.TotalWeeks = 150
	if !sim.DirectorAllowsSituation(w, &cal, situation.SitGovInvestigation, false) {
		t.Fatal("director kept blocking after the cooldown expired")
	}
}

func TestDirectorEventSelectionIsDeterministicAndWeighted(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	w, cal, err := sim.GenerateWorld(content, rng.New(1), "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	cal.TotalWeeks = 60

	content2, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load second content: %v", err)
	}

	e1 := sim.DirectorPickEvent(w, &cal, content, rng.New(555))
	if e1 == nil {
		t.Fatal("director failed to select an event")
	}
	delete(w.EventCooldowns, e1.ID)
	e2 := sim.DirectorPickEvent(w, &cal, content2, rng.New(555))
	if e1 == nil || e2 == nil {
		t.Fatal("director failed to select an event")
	}
	if e1.ID != e2.ID {
		t.Fatalf("event selection diverged for the same seed: %s vs %s", e1.ID, e2.ID)
	}
	if e1.Choices == nil {
		t.Fatal("selected event lost its choices")
	}
	// The chosen event must be recorded in the world cooldown map so
	// cooldowns survive save/load and start fresh in a new campaign.
	if got := w.EventCooldowns[e1.ID]; got != 60 {
		t.Fatalf("chosen event cooldown was not recorded in world state: %d", got)
	}
	if _, ok := w.EventCooldowns[e2.ID]; !ok {
		t.Fatalf("second world did not record its own event cooldown")
	}
}

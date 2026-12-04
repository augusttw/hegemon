package sim_test

import (
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestScheduledTriggerMaterializesConsequence(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(777001)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_garage_startup", "Rafael Kim", "Kade Systems", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	w.PendingEvent = nil
	w.PendingSituation = nil

	sim.ScheduleTrigger(w, int(cal.TotalWeeks), "rival_acquired_startup", "sit_test", "opt_pass_startup", 1, "Startup recusada", "", "")
	if len(w.ScheduledTriggers) != 1 {
		t.Fatalf("expected one scheduled trigger, got %d", len(w.ScheduledTriggers))
	}
	for i := 0; i < 8 && len(w.ScheduledTriggers) > 0; i++ {
		w.PendingSituation = nil
		w.PendingEvent = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if len(w.ScheduledTriggers) != 0 {
		t.Fatalf("trigger was not consumed: %+v", w.ScheduledTriggers)
	}
	if w.PendingSituation == nil {
		t.Fatal("scheduled consequence did not surface as a pending situation")
	}
	if len(w.PendingSituation.Options) < 2 {
		t.Fatal("consequence situation has no meaningful choices")
	}
}

func TestMultiStageSituationEscalatesInsteadOfExpiring(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(777002)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	w.PendingEvent = nil
	w.PendingSituation = nil

	sit := &situation.Situation{
		ID:            "sit_escalation_test",
		Type:          situation.SitExecutiveDispute,
		Title:         "Disputa pelo Comando Executivo",
		Category:      "Corporativo",
		Stage:         1,
		MaxStages:     2,
		CreatedWeek:   int(cal.TotalWeeks),
		DeadlineWeeks: 1,
		Options:       []situation.SituationOption{{ID: "only", Label: "Aceitar", NarrativeOutcome: "aceito"}},
	}
	w.ActiveSituations[sit.ID] = sit

	if err := sim.Step(w, &cal, prng, content); err != nil {
		t.Fatalf("step: %v", err)
	}
	if sit.Stage != 2 {
		t.Fatalf("expected escalation to stage 2, got stage %d (resolved=%v)", sit.Stage, sit.IsResolved)
	}
	if len(sit.Options) < 2 {
		t.Fatal("escalated stage should present new choices")
	}
	if sit.ResolutionSummary != "" {
		t.Fatal("situation should not be resolved at an intermediate stage")
	}

	// Let the second stage expire; now it must resolve with a real penalty.
	sit.DeadlineWeeks = 1
	w.PendingSituation = nil
	w.PendingEvent = nil
	if err := sim.Step(w, &cal, prng, content); err != nil {
		t.Fatalf("second step: %v", err)
	}
	if !sit.IsResolved {
		t.Fatal("final stage did not resolve on expiry")
	}
	if sit.ResolutionSummary == "" {
		t.Fatal("expiry should record a consequence narrative")
	}
	if len(w.SituationHistory) == 0 {
		t.Fatal("resolved situation was not recorded in the narrative history")
	}
}

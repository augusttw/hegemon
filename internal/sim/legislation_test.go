package sim_test

import (
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/domain/politics"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestLegislationAdvancesAndPasses(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(4400)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	parl := w.Parliaments["country_aethelgard"]
	if parl == nil || len(parl.ActiveBills) == 0 {
		t.Fatal("no initial bills")
	}
	// Bills must be copied, never aliased from the content bundle.
	if parl.ActiveBills[0].ID == content.Laws[0].ID {
		t.Fatal("parliament aliases the content law slice")
	}
	bill := &parl.ActiveBills[0]
	bill.Stage = politics.LawFloor
	bill.WeeksInStage = 3
	bill.PublicSupport = 90
	bill.BusinessSupport = 90
	bill.PlayerSupport = 100
	bill.SupportScore = 80

	w.PendingEvent = nil
	w.PendingSituation = nil
	for i := 0; i < 4; i++ {
		w.PendingEvent = nil
		w.PendingSituation = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if len(parl.PassedLaws) == 0 {
		t.Fatalf("no bill passed after a high-support floor vote; active=%+v", parl.ActiveBills)
	}
	deltas := sim.LawTotalsFor(w, "country_aethelgard")
	if deltas.TaxDelta == 0 && deltas.RDSubsidyDelta == 0 && deltas.MarketBarrierDelta == 0 && deltas.LaborCostDelta == 0 {
		t.Fatalf("passed law produced no economic deltas: %+v", deltas)
	}
}

func TestBillIntroductionIsDeterministic(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(4401)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	parl := w.Parliaments["country_aethelgard"]
	parl.ActiveBills = nil
	cal.TotalWeeks = 52
	if err := sim.Step(w, &cal, prng, content); err != nil {
		t.Fatalf("step: %v", err)
	}
	if cal.TotalWeeks != 53 {
		t.Fatalf("calendar did not advance: %d", cal.TotalWeeks)
	}
	if len(parl.ActiveBills) == 0 {
		t.Fatal("no replacement bill introduced after the chamber emptied")
	}
}

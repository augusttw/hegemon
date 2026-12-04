package sim_test

import (
	"hegemon/internal/data"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
	"testing"
)

func TestAdvancedSystemsInitializeAndRemainConsistent(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatal(err)
	}
	prng := rng.New(8675309)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Mara Voss", "Voss Meridian", "country_aethelgard")
	if err != nil {
		t.Fatal(err)
	}
	if len(w.InstitutionalFunds) < 4 || len(w.MediaHouses) == 0 || len(w.SupplyChains) == 0 || len(w.ExecutiveMarket) < 10 || len(w.AlertRules) < 7 {
		t.Fatalf("advanced systems not initialized: funds=%d media=%d supply=%d executives=%d rules=%d",
			len(w.InstitutionalFunds), len(w.MediaHouses), len(w.SupplyChains), len(w.ExecutiveMarket), len(w.AlertRules))
	}
	if len(w.SupplyContracts) == 0 {
		t.Fatal("supply economy initialized without finite contracts")
	}

	for week := 0; week < 260; week++ {
		// Headless policy: unresolved presentation events do not halt the world.
		w.PendingEvent = nil
		w.PendingSituation = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("week %d: %v", week, err)
		}
	}
	if err := sim.ValidateInvariants(w); err != nil {
		t.Fatal(err)
	}
	quoted := 0
	for _, corp := range w.Corporations {
		if corp.IsPubliclyTraded && len(corp.PriceHistory) > 0 {
			quoted++
		}
	}
	if quoted == 0 {
		t.Fatal("capital market produced no price tape")
	}
}

func TestGuidanceAlertsAreRateLimited(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatal(err)
	}
	prng := rng.New(444)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Nia Vale", "Vale Group", "country_aethelgard")
	if err != nil {
		t.Fatal(err)
	}
	corp := w.GetPlayerCorp()
	corp.TotalDebt = corp.FundamentalValue
	cal.TotalWeeks = 1
	sim.TickPlayerGuidance(w, &cal)
	first := len(w.StrategicAlerts)
	if first == 0 {
		t.Fatal("expected a systemic warning from critical leverage")
	}
	sim.TickPlayerGuidance(w, &cal)
	if len(w.StrategicAlerts) != first {
		t.Fatal("same alert was emitted twice in the cooldown window")
	}
}

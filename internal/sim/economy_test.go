package sim_test

import (
	"math"
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestEconomyStartsSmallAndGrowsThroughCapex(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(98765)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	corp := w.GetPlayerCorp()
	if corp == nil || len(corp.Divisions) == 0 {
		t.Fatal("player corporation/division missing")
	}
	div := &corp.Divisions[0]
	market := w.Markets["country_aethelgard:ai"]
	if market == nil {
		t.Fatal("player market missing")
	}
	if share := market.MarketShares[corp.ID]; share > 0.10 {
		t.Fatalf("startup starts with unrealistic share %.4f%%", share)
	}
	if div.AnnualCapacity <= 0 || div.TrailingRevenue <= 0 {
		t.Fatalf("division capacity/trailing revenue not initialized: cap=%d trail=%d", div.AnnualCapacity, div.TrailingRevenue)
	}

	// Give the player room to invest, then build capacity. Share and revenue
	// should react to the investment instead of remaining frozen.
	corp.Cash += 100_000_000
	beforeShare := market.MarketShares[corp.ID]
	div.AnnualCapacity += 50_000_000
	sim.RefreshMarketShares(w)
	afterShare := market.MarketShares[corp.ID]
	if afterShare <= beforeShare {
		t.Fatalf("capacity investment did not improve share: before=%.5f after=%.5f", beforeShare, afterShare)
	}

	for i := 0; i < 52; i++ {
		w.PendingEvent = nil
		w.PendingSituation = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("step failed at week %d: %v", i, err)
		}
	}

	if corp.Valuation < 0 {
		t.Fatalf("negative valuation: %d", corp.Valuation)
	}
	if corp.TrailingAnnualRevenue <= 0 {
		t.Fatalf("expected positive trailing revenue after capex, got %d", corp.TrailingAnnualRevenue)
	}
	if div.CapacityUtilization < 50 {
		t.Fatalf("division starved by supply chain: utilization %.0f", div.CapacityUtilization)
	}
	if math.IsNaN(div.ProfitMargin) || math.IsInf(div.ProfitMargin, 0) {
		t.Fatalf("invalid profit margin: %v", div.ProfitMargin)
	}

	// Market shares must still conserve ~100% after a full year.
	var sum float64
	for _, share := range market.MarketShares {
		sum += share
	}
	if math.Abs(sum-100) > 1.5 {
		t.Fatalf("market shares sum to %.2f%%, expected 100%%", sum)
	}
}

func TestTierProgressionStartsAtTierOne(t *testing.T) {
	content, _ := data.LoadAllContent()
	prng := rng.New(4242)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	for i := 0; i < 8; i++ {
		w.PendingEvent = nil
		w.PendingSituation = nil
		_ = sim.Step(w, &cal, prng, content)
	}
	if int(w.HegemonStatus.CurrentTier) != 1 {
		t.Fatalf("expected tier 1 after two months, got %d (score %d)", int(w.HegemonStatus.CurrentTier), w.HegemonStatus.PowerScore)
	}
	if w.HegemonStatus.PowerScore >= 2000 {
		t.Fatalf("power score rose too fast: %d", w.HegemonStatus.PowerScore)
	}
}

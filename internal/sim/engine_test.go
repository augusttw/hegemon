package sim_test

import (
	"encoding/json"
	"hegemon/internal/data"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
	"testing"
)

func TestSimulation_Deterministic(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("failed to load content: %v", err)
	}

	seed := uint64(54321)

	// Run 1
	p1 := rng.New(seed)
	w1, cal1, err := sim.GenerateWorld(content, p1, "scenario_sandbox", "Julian Vance", "Apex Dynamics", "country_aethelgard")
	if err != nil {
		t.Fatalf("run 1 generate world failed: %v", err)
	}
	for i := 0; i < 50; i++ {
		w1.PendingEvent = nil
		if err := sim.Step(w1, &cal1, p1, content); err != nil {
			t.Fatalf("run 1 step failed at %d: %v", i, err)
		}
	}

	// Run 2
	p2 := rng.New(seed)
	w2, cal2, err := sim.GenerateWorld(content, p2, "scenario_sandbox", "Julian Vance", "Apex Dynamics", "country_aethelgard")
	if err != nil {
		t.Fatalf("run 2 generate world failed: %v", err)
	}
	for i := 0; i < 50; i++ {
		w2.PendingEvent = nil
		if err := sim.Step(w2, &cal2, p2, content); err != nil {
			t.Fatalf("run 2 step failed at %d: %v", i, err)
		}
	}

	// Verify exact match across the entire world, not just cash and valuation.
	// Any divergence in market shares, rumors, salience, supply chains or the
	// archive would indicate an order-dependent map iteration or hidden state.
	raw1, err := json.Marshal(w1)
	if err != nil {
		t.Fatalf("marshal world 1: %v", err)
	}
	raw2, err := json.Marshal(w2)
	if err != nil {
		t.Fatalf("marshal world 2: %v", err)
	}
	if string(raw1) != string(raw2) {
		t.Fatalf("full world diverged for identical seed and actions (%d vs %d bytes)", len(raw1), len(raw2))
	}
}

func TestSimulation_DecadeHeadlessRun(t *testing.T) {
	if err := sim.RunHeadless(10, 99999); err != nil {
		t.Fatalf("10-year headless run failed: %v", err)
	}
}

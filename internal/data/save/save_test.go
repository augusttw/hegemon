package save_test

import (
	"encoding/json"
	"hegemon/internal/data"
	"hegemon/internal/data/save"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadRoundtrip(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("failed to load content: %v", err)
	}

	seed := uint64(888123)
	prng := rng.New(seed)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Rowan Sterling", "Sterling Global", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world failed: %v", err)
	}

	// Advance 12 turns
	for i := 0; i < 12; i++ {
		w.PendingEvent = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("step %d failed: %v", i, err)
		}
	}

	tempSaveName := "test_save_roundtrip.json"
	saveDir, err := save.GetSaveDir()
	if err != nil {
		t.Fatalf("get save dir failed: %v", err)
	}
	defer os.Remove(filepath.Join(saveDir, tempSaveName))

	// Save
	if err := save.SaveGame(tempSaveName, w, cal, prng, "Sandbox"); err != nil {
		t.Fatalf("save game failed: %v", err)
	}

	// Load
	loadedWorld, loadedCal, loadedPRNG, meta, err := save.LoadGame(tempSaveName)
	if err != nil {
		t.Fatalf("load game failed: %v", err)
	}

	if meta == nil || meta.PlayerName != "Rowan Sterling" {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
	if loadedCal.TotalWeeks != cal.TotalWeeks {
		t.Fatalf("calendar mismatch: %d != %d", loadedCal.TotalWeeks, cal.TotalWeeks)
	}
	if loadedWorld.GetPlayerCorp().Cash != w.GetPlayerCorp().Cash {
		t.Fatalf("cash mismatch: %d != %d", loadedWorld.GetPlayerCorp().Cash, w.GetPlayerCorp().Cash)
	}
	if loadedWorld.Campaign == nil || w.Campaign == nil {
		t.Fatalf("campaign mandate state missing after save/load")
	}
	if loadedWorld.Campaign.PositiveCashWeeks != w.Campaign.PositiveCashWeeks {
		t.Fatalf("campaign streak mismatch: %d != %d", loadedWorld.Campaign.PositiveCashWeeks, w.Campaign.PositiveCashWeeks)
	}
	if len(loadedWorld.Campaign.Objectives) != len(w.Campaign.Objectives) {
		t.Fatalf("campaign objectives drifted after save/load")
	}

	// Step loaded world and original world 10 more turns -> should stay identical!
	for i := 0; i < 10; i++ {
		w.PendingEvent = nil
		loadedWorld.PendingEvent = nil
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("orig step %d failed: %v", i, err)
		}
		if err := sim.Step(loadedWorld, &loadedCal, loadedPRNG, content); err != nil {
			t.Fatalf("loaded step %d failed: %v", i, err)
		}
	}

	if loadedWorld.GetPlayerCorp().Cash != w.GetPlayerCorp().Cash {
		t.Fatalf("divergence after load step: %d != %d", loadedWorld.GetPlayerCorp().Cash, w.GetPlayerCorp().Cash)
	}

	rawOrig, err := json.Marshal(w)
	if err != nil {
		t.Fatalf("marshal original world: %v", err)
	}
	rawLoaded, err := json.Marshal(loadedWorld)
	if err != nil {
		t.Fatalf("marshal loaded world: %v", err)
	}
	if string(rawOrig) != string(rawLoaded) {
		t.Fatalf("full world diverged after save/load + 10 weeks (%d vs %d bytes)", len(rawOrig), len(rawLoaded))
	}
}

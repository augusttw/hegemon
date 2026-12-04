package sim_test

import (
	"strings"
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestEachScenarioGetsItsOwnSignatureSituation(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	expected := map[string]situation.SituationType{
		"scenario_sandbox":           situation.SitSandboxFirstDeal,
		"scenario_garage_startup":    situation.SitGarageRunway,
		"scenario_fallen_dynasty":    situation.SitDynastyCovenant,
		"scenario_corporate_prodigy": situation.SitProdigyDilution,
		"scenario_hostile_world":     situation.SitHostileEmbargo,
		"scenario_biotech_emperor":   situation.SitBiotechTrial,
		"scenario_aerospace_hegemon": situation.SitAerospaceLaunch,
	}

	for scenarioID, wantType := range expected {
		prng := rng.New(12345)
		w, cal, err := sim.GenerateWorld(content, prng, scenarioID, "Test Player", "Test Corp", "country_aethelgard")
		if err != nil {
			t.Fatalf("%s generate: %v", scenarioID, err)
		}
		cal.TotalWeeks = 5
		sim.CheckAndGenerateSituations(w, &cal, prng, content)
		found := false
		for _, sit := range w.ActiveSituations {
			if sit.Type == wantType {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s did not create signature situation %s", scenarioID, wantType)
		}
	}
}

func TestScenarioStartupNamesAreNotCopied(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	cases := map[string]string{
		"scenario_garage_startup":    "Lumen Garage Labs",
		"scenario_fallen_dynasty":    "Aethelgard Freight Systems",
		"scenario_biotech_emperor":   "Helix Genesis Bio",
		"scenario_aerospace_hegemon": "Kestrel Orbital Works",
	}
	for scenarioID, startupName := range cases {
		prng := rng.New(9876)
		w, cal, err := sim.GenerateWorld(content, prng, scenarioID, "Test Player", "Test Corp", "country_aethelgard")
		if err != nil {
			t.Fatalf("%s generate: %v", scenarioID, err)
		}
		cal.TotalWeeks = 3
		sim.CheckAndGenerateSituations(w, &cal, prng, content)
		if w.PendingSituation == nil {
			t.Fatalf("%s did not create startup situation", scenarioID)
		}
		if !strings.Contains(w.PendingSituation.Title, startupName) {
			t.Fatalf("%s startup title %q does not contain %q", scenarioID, w.PendingSituation.Title, startupName)
		}
	}
}

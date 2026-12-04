package app_test

import (
	"encoding/json"
	"hegemon/internal/app"
	"hegemon/internal/domain/corporation"
	"testing"
)

// TestApp_FullWorldDeterminismWithPlayerActions runs an identical scripted
// sequence twice and compares the entire serialized world. This covers the
// command path (which also consumes PRNG state) and catches order-dependent
// map iteration anywhere in the simulation.
func TestApp_FullWorldDeterminismWithPlayerActions(t *testing.T) {
	run := func() []byte {
		t.Helper()
		application, err := app.NewApp()
		if err != nil {
			t.Fatalf("new app: %v", err)
		}
		if err := application.NewGame("scenario_sandbox", "Rowan Sterling", "Sterling Global", "country_aethelgard", 424242); err != nil {
			t.Fatalf("new game: %v", err)
		}

		// Equalize treasury so capital commands are exercisable in both runs.
		application.World.GetPlayerCorp().Cash = 250_000_000

		steps := []app.Command{
			app.AdvanceTurnCommand{Weeks: 8},
			app.InvestDivisionCommand{DivisionIndex: 0, Amount: 20_000_000, Focus: "Quality"},
			app.InvestDivisionCommand{DivisionIndex: 0, Amount: 10_000_000, Focus: "Distribution"},
			app.SetPricingStrategyCommand{DivisionIndex: 0, Strategy: corporation.PricingCompetitive},
			app.IssueDebtCommand{Amount: 10_000_000, InterestRate: 0.06, MaturityWks: 156, CreditorName: "Vanguard Sovereign Bancorp"},
			app.CourtBoardDirectorCommand{DirectorIndex: 1, Amount: 5_000_000},
			app.AdvanceTurnCommand{Weeks: 12},
			app.SetPricingStrategyCommand{DivisionIndex: 0, Strategy: corporation.PricingPredatory},
			app.AdvanceTurnCommand{Weeks: 8},
		}
		for i, cmd := range steps {
			if err := application.ExecuteCommand(cmd); err != nil {
				t.Fatalf("script step %d failed: %v", i, err)
			}
			application.World.PendingEvent = nil
			application.World.PendingSituation = nil
		}

		raw, err := json.Marshal(application.World)
		if err != nil {
			t.Fatalf("marshal world: %v", err)
		}
		return raw
	}

	a := run()
	b := run()
	if string(a) != string(b) {
		t.Fatalf("full world diverged under identical seed and player actions (%d vs %d bytes)", len(a), len(b))
	}
}

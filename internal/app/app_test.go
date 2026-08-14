package app_test

import (
	"hegemon/internal/app"
	"testing"
)

func TestApp_LifecycleAndCommands(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	if err := application.NewGame("scenario_sandbox", "Julian Vance", "Apex Global", "country_aethelgard", 12345); err != nil {
		t.Fatalf("failed to start new game: %v", err)
	}

	if application.World == nil {
		t.Fatalf("world is nil after NewGame")
	}

	// Advance turn command
	if err := application.ExecuteCommand(app.AdvanceTurnCommand{Weeks: 4}); err != nil {
		t.Fatalf("advance turn command failed: %v", err)
	}

	if application.Calendar.TotalWeeks != 4 {
		t.Errorf("expected 4 total weeks, got %d", application.Calendar.TotalWeeks)
	}

	// Issue debt command
	initialCash := application.World.GetPlayerCorp().Cash
	if err := application.ExecuteCommand(app.IssueDebtCommand{
		Amount:       50000000,
		InterestRate: 0.05,
		MaturityWks:  156,
	}); err != nil {
		t.Fatalf("issue debt failed: %v", err)
	}

	if application.World.GetPlayerCorp().Cash != initialCash+50000000 {
		t.Errorf("cash did not increase by debt amount: before=%d after=%d",
			initialCash, application.World.GetPlayerCorp().Cash)
	}

	// Division capex command
	if err := application.ExecuteCommand(app.InvestDivisionCommand{
		DivisionIndex: 0,
		Amount:        10000000,
		Focus:         "Quality",
	}); err != nil {
		t.Fatalf("invest division failed: %v", err)
	}
}

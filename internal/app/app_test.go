package app_test

import (
	"hegemon/internal/app"
	"hegemon/internal/domain/corporation"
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
		CreditorName: "Vanguard Sovereign Bancorp",
	}); err != nil {
		t.Fatalf("issue debt failed: %v", err)
	}

	if application.World.GetPlayerCorp().Cash != initialCash+50000000 {
		t.Errorf("cash did not increase by debt amount: before=%d after=%d",
			initialCash, application.World.GetPlayerCorp().Cash)
	}

	// Borrow Family Loan (2.0% interest)
	initialFamCash := application.World.GetPlayerFamily().TrustFundCash
	loanAmt := int64(100000)
	if loanAmt > initialFamCash {
		loanAmt = initialFamCash
	}
	if loanAmt > 0 {
		if err := application.ExecuteCommand(app.BorrowFamilyLoanCommand{Amount: loanAmt}); err != nil {
			t.Fatalf("family loan failed: %v", err)
		}
	}

	// Deposit to Family Trust
	if err := application.ExecuteCommand(app.DepositFamilyTrustCommand{Amount: 500000, IsPlayer: true}); err != nil {
		t.Fatalf("deposit trust fund failed: %v", err)
	}

	// Division capex command
	if err := application.ExecuteCommand(app.InvestDivisionCommand{
		DivisionIndex: 0,
		Amount:        10000000,
		Focus:         "Quality",
	}); err != nil {
		t.Fatalf("invest division failed: %v", err)
	}

	// Set pricing strategy
	if err := application.ExecuteCommand(app.SetPricingStrategyCommand{
		DivisionIndex: 0,
		Strategy:      corporation.PricingPremium,
	}); err != nil {
		t.Fatalf("set pricing strategy failed: %v", err)
	}

	// Expand International Division
	if err := application.ExecuteCommand(app.ExpandInternationalDivisionCommand{
		CountryID: "country_seraphis",
		SectorID:  "biotech",
		Name:      "Apex Bio Labs Seraphis",
		Capex:     25000000,
	}); err != nil {
		t.Fatalf("international expansion failed: %v", err)
	}

	if len(application.World.GetPlayerCorp().Divisions) < 2 {
		t.Errorf("expected at least 2 divisions after international expansion, got %d",
			len(application.World.GetPlayerCorp().Divisions))
	}
}

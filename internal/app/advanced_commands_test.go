package app_test

import (
	"hegemon/internal/app"
	"hegemon/internal/domain/intelligence"
	"testing"
)

func TestTutorialAndInformedTradeExposure(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatal(err)
	}
	if err := application.NewGame("scenario_sandbox", "Ada Moreau", "Moreau Capital", "country_aethelgard", 91234); err != nil {
		t.Fatal(err)
	}
	if !application.World.Tutorial.Enabled {
		t.Fatal("new campaign should start with contextual guidance")
	}
	if err := application.ExecuteCommand(app.AdvanceTutorialCommand{}); err != nil {
		t.Fatal(err)
	}
	if application.World.Tutorial.Step != 1 {
		t.Fatalf("tutorial step = %d, want 1", application.World.Tutorial.Step)
	}

	var targetID string
	for id, corp := range application.World.Corporations {
		if id != application.World.PlayerCorpID && corp.IsPubliclyTraded && corp.CapTable["Public Float"] > 0 {
			targetID = id
			break
		}
	}
	if targetID == "" {
		t.Fatal("scenario has no public rival")
	}
	target := application.World.Corporations[targetID]
	application.World.Rumors = append(application.World.Rumors, intelligence.Rumor{
		ID: "material_test", TargetEntityID: targetID, TargetName: target.Name,
		TrueFact: true, ConfidencePct: 95, Status: intelligence.RumorConfirmed,
	})
	application.World.GetPlayerCorp().Cash = 10_000_000_000_000
	shares := target.TotalShares / 500 // 0.2%, large enough to be material.
	if shares < 1 {
		shares = 1
	}
	if err := application.ExecuteCommand(app.BuyStockCommand{BuyerType: "corporate", TargetCorpID: targetID, Shares: shares}); err != nil {
		t.Fatal(err)
	}
	if application.World.InsiderTradingRisk == 0 {
		t.Fatal("material informed trade should create regulatory exposure")
	}
	if application.World.Rumors[len(application.World.Rumors)-1].Status != intelligence.RumorExploited {
		t.Fatal("used intelligence was not marked as exploited")
	}
}

func TestCreditUnderwritingAndCapacityLimits(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatal(err)
	}
	if err := application.NewGame("scenario_garage_startup", "Elena Rostova", "Rostova Nano", "country_aethelgard", 7777); err != nil {
		t.Fatal(err)
	}

	playerCorp := application.World.GetPlayerCorp()
	if playerCorp == nil {
		t.Fatal("player corp is nil")
	}

	// A small startup with limited valuation cannot borrow $500M from a top-tier AA bank
	err = application.ExecuteCommand(app.IssueDebtCommand{
		Amount:       500_000_000,
		InterestRate: 0.038,
		MaturityWks:  208,
		CreditorName: "Vanguard Sovereign Bancorp",
		CreditorID:   "bank_vanguard",
	})
	if err == nil {
		t.Fatal("expected loan to be rejected due to rating requirement or capacity limit, but it succeeded")
	}

	// But a moderate loan within capacity should succeed with an appropriate bank
	maxCap := playerCorp.MaxBorrowingCapacity()
	if maxCap > 0 {
		reasonableLoan := maxCap / 4
		if reasonableLoan < 1_000_000 {
			reasonableLoan = 1_000_000
		}
		err = application.ExecuteCommand(app.IssueDebtCommand{
			Amount:       reasonableLoan,
			InterestRate: 0.089,
			MaturityWks:  208,
			CreditorName: "Vandoria Syndicate Capital",
			CreditorID:   "bank_vandoria",
		})
		if err != nil {
			t.Fatalf("expected reasonable loan to succeed, got: %v", err)
		}
	}
}

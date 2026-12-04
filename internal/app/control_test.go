package app_test

import (
	"testing"

	"hegemon/internal/app"
)

func TestSharePurchasesGrantBoardSeatAndControl(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 424242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	player := application.World.GetPlayer()
	player.Wealth = 1_000_000_000_000

	var targetID string
	for id, corp := range application.World.Corporations {
		if id != application.World.PlayerCorpID && corp.IsPubliclyTraded && !corp.IsBankrupt {
			targetID = id
			break
		}
	}
	if targetID == "" {
		t.Fatal("no public target found")
	}
	target := application.World.Corporations[targetID]

	tenPct := target.TotalShares / 10
	if err := application.ExecuteCommand(app.BuyStockCommand{
		BuyerType: "personal", TargetCorpID: targetID, Shares: tenPct,
	}); err != nil {
		t.Fatalf("buy 10%%: %v", err)
	}
	if target.GetOwnershipPercentage(player.ID) < 10 {
		t.Fatalf("expected >=10%% ownership, got %.2f%%", target.GetOwnershipPercentage(player.ID))
	}
	seatFound := false
	for _, member := range target.Board {
		if member.PersonID == player.ID || member.RepresentingID == player.ID {
			seatFound = true
			break
		}
	}
	if !seatFound {
		t.Fatal("expected a board seat at 10% ownership")
	}

	// Reach a combined 50% and verify CEO control.
	remaining := target.TotalShares/2 - target.CapTable[player.ID]
	if remaining > 0 {
		if err := application.ExecuteCommand(app.BuyStockCommand{
			BuyerType: "personal", TargetCorpID: targetID, Shares: remaining,
		}); err != nil {
			t.Fatalf("buy to 50%%: %v", err)
		}
	}
	if target.CEO_ID != player.ID {
		t.Fatalf("expected player CEO after 50%%, got %s", target.CEO_ID)
	}
}

func TestCorporateMajorityCreatesSubsidiaryAndSaleReleasesIt(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 424242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	corp := application.World.GetPlayerCorp()
	corp.Cash = 1_000_000_000_000

	var targetID string
	for id, target := range application.World.Corporations {
		if id != application.World.PlayerCorpID && target.IsPubliclyTraded && !target.IsBankrupt {
			targetID = id
			break
		}
	}
	if targetID == "" {
		t.Fatal("no public target found")
	}
	target := application.World.Corporations[targetID]
	half := target.TotalShares / 2
	if err := application.ExecuteCommand(app.BuyStockCommand{
		BuyerType: "corporate", TargetCorpID: targetID, Shares: half,
	}); err != nil {
		t.Fatalf("corporate buy: %v", err)
	}
	if target.ParentCorpID != corp.ID {
		t.Fatalf("expected subsidiary of %s, got parent %q", corp.ID, target.ParentCorpID)
	}

	sell := target.CapTable[corp.ID] - target.TotalShares/10
	if sell > 0 {
		if err := application.ExecuteCommand(app.SellStockCommand{
			SellerType: "corporate", TargetCorpID: targetID, Shares: sell,
		}); err != nil {
			t.Fatalf("sell down: %v", err)
		}
	}
	if target.ParentCorpID == corp.ID {
		t.Fatal("expected subsidiary link to be cleared below 50%")
	}
}

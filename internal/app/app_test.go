package app_test

import (
	"hegemon/internal/app"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/politics"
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

	if application.Calendar.TotalWeeks < 1 || application.Calendar.TotalWeeks > 4 {
		t.Errorf("expected fast-forward to stop between 1 and 4 weeks, got %d", application.Calendar.TotalWeeks)
	}

	// Issue debt command
	initialCash := application.World.GetPlayerCorp().Cash
	debtAmount := int64(20000000)
	if err := application.ExecuteCommand(app.IssueDebtCommand{
		Amount:       debtAmount,
		InterestRate: 0.05,
		MaturityWks:  156,
		CreditorName: "Vanguard Sovereign Bancorp",
	}); err != nil {
		t.Fatalf("issue debt failed: %v", err)
	}

	if application.World.GetPlayerCorp().Cash != initialCash+debtAmount {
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
	// The leverage cap intentionally limits debt for a $15M company; top up
	// the test treasury so the expansion command itself is exercised.
	application.World.GetPlayerCorp().Cash += 20000000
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

	// Test Court Board Director Command
	if err := application.ExecuteCommand(app.CourtBoardDirectorCommand{
		DirectorIndex: 1,
		Amount:        5000000,
	}); err != nil {
		t.Fatalf("court board director failed: %v", err)
	}

	// Test Propose Board Action Command
	if err := application.ExecuteCommand(app.ProposeBoardActionCommand{
		Type:    corporation.ProposalDividendChange,
		Amount:  0,
		Details: "Ajustar dividendos para 25%.",
	}); err != nil {
		t.Fatalf("propose board action failed: %v", err)
	}

	// Test Investigate Rumor Command
	if len(application.World.Rumors) > 0 {
		rumorID := application.World.Rumors[0].ID
		if err := application.ExecuteCommand(app.InvestigateRumorCommand{RumorID: rumorID}); err != nil {
			t.Fatalf("investigate rumor failed: %v", err)
		}
	}

	// Test Plant Disinformation Command
	if err := application.ExecuteCommand(app.PlantDisinformationCommand{
		Category: "Mercado",
		Headline: "Crise na concorrência",
		Details:  "Vazamento aponta auditoria fiscal na rival.",
		TargetID: "corp_aegis_dynamics",
	}); err != nil {
		t.Fatalf("plant disinformation failed: %v", err)
	}

	// Test Start Meeting and Resolve Meeting Commands
	pmID := application.World.Parliaments["country_aethelgard"].PrimeMinisterPersonID
	if err := application.ExecuteCommand(app.StartMeetingCommand{TargetPersonID: pmID}); err != nil {
		t.Fatalf("start meeting failed: %v", err)
	}
	if application.World.PendingMeeting == nil {
		t.Fatalf("expected pending meeting to be non-nil")
	}
	if len(application.World.PendingMeeting.Topics) > 0 {
		firstTopicID := application.World.PendingMeeting.Topics[0].ID
		if err := application.ExecuteCommand(app.ResolveMeetingCommand{
			SelectedTopicIDs: []string{firstTopicID},
		}); err != nil {
			t.Fatalf("resolve meeting failed: %v", err)
		}
	}

	// Test Set Dividend Policy Command
	if err := application.ExecuteCommand(app.SetDividendPolicyCommand{
		PayoutPct: 0.25,
	}); err != nil {
		t.Fatalf("set dividend policy failed: %v", err)
	}
	if application.World.GetPlayerCorp().DividendPayoutPct != 0.25 {
		t.Errorf("expected dividend payout 0.25, got %f", application.World.GetPlayerCorp().DividendPayoutPct)
	}

	// Test Execute IPO Command
	if err := application.ExecuteCommand(app.ExecuteIPOCommand{
		FloatPct: 0.20,
	}); err != nil {
		t.Fatalf("execute IPO failed: %v", err)
	}
	if !application.World.GetPlayerCorp().IsPubliclyTraded {
		t.Errorf("expected player corp to be publicly traded after IPO")
	}

	// Test Issue Equity Command (Follow-on)
	initialShares := application.World.GetPlayerCorp().TotalShares
	if err := application.ExecuteCommand(app.IssueEquityCommand{
		SharesToIssue: 500000,
	}); err != nil {
		t.Fatalf("issue equity failed: %v", err)
	}
	if application.World.GetPlayerCorp().TotalShares <= initialShares {
		t.Errorf("expected total shares to increase after equity issue")
	}

	// Test Buy Stock Command (buying shares of a public rival)
	var publicRivalID string
	for id, c := range application.World.Corporations {
		if id != application.World.PlayerCorpID && c.IsPubliclyTraded && !c.IsBankrupt {
			publicRivalID = id
			break
		}
	}
	if publicRivalID != "" {
		if err := application.ExecuteCommand(app.BuyStockCommand{
			BuyerType:    "corporate",
			TargetCorpID: publicRivalID,
			Shares:       2000,
		}); err != nil {
			t.Fatalf("buy stock command failed: %v", err)
		}
		holdingShares := application.World.Corporations[publicRivalID].CapTable[application.World.PlayerCorpID]
		if holdingShares < 2000 {
			t.Errorf("expected at least 2000 holding shares, got %d", holdingShares)
		}

		// Test Sell Stock Command
		if err := application.ExecuteCommand(app.SellStockCommand{
			SellerType:   "corporate",
			TargetCorpID: publicRivalID,
			Shares:       1000,
		}); err != nil {
			t.Fatalf("sell stock command failed: %v", err)
		}
		remShares := application.World.Corporations[publicRivalID].CapTable[application.World.PlayerCorpID]
		if remShares != holdingShares-1000 {
			t.Errorf("expected %d remaining shares, got %d", holdingShares-25000, remShares)
		}
	}

	// Test Negotiate Private Investment Command
	var privateTargetID string
	for id, c := range application.World.Corporations {
		if id != application.World.PlayerCorpID && !c.IsPubliclyTraded && !c.IsBankrupt {
			privateTargetID = id
			break
		}
	}
	if privateTargetID != "" {
		_ = application.ExecuteCommand(app.NegotiatePrivateInvestmentCommand{
			InvestorType:    "corporate",
			TargetCorpID:    privateTargetID,
			CashOffer:       25000000,
			RequestedShares: 100000,
		})
	}
}

func TestGovernmentTenderBidLifecycle(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_aerospace_hegemon", "Mara Voss", "Astra Voss", "country_aethelgard", 91234); err != nil {
		t.Fatalf("new game: %v", err)
	}
	if len(application.World.GovTenders) == 0 {
		t.Fatalf("expected seeded government tenders")
	}
	tender := &application.World.GovTenders[0]
	corp := application.World.GetPlayerCorp()
	corp.Cash = 500000000
	corp.TechRating, corp.GovAccess, corp.SecurityRating = 100, 100, 100

	if err := application.ExecuteCommand(app.SubmitTenderBidCommand{TenderID: tender.ID, Strategy: politics.BidBalanced}); err != nil {
		t.Fatalf("submit tender bid: %v", err)
	}
	if tender.PlayerBid == nil || tender.PlayerBid.PreparationSpend <= 0 {
		t.Fatalf("binding player bid was not stored")
	}
	deadline := tender.DeadlineWeek
	for application.Calendar.TotalWeeks < deadline {
		application.World.PendingEvent = nil
		if err := application.StepWeek(); err != nil {
			t.Fatalf("advance to adjudication: %v", err)
		}
	}
	if tender.Status != politics.TenderAwarded || tender.PlayerBid.FinalScore <= 0 {
		t.Fatalf("tender was not adjudicated: %+v", tender)
	}
	if tender.WinnerCorpID != corp.ID || !tender.PlayerBid.Won {
		t.Fatalf("max-capability local bid should win, winner=%s score=%.1f", tender.WinnerCorpID, tender.WinningScore)
	}
	foundContract := false
	for _, contract := range application.World.GovContracts {
		if contract.ID == tender.ID+"_contract" && contract.WinnerCorpID == corp.ID {
			foundContract = true
		}
	}
	if !foundContract {
		t.Fatalf("winning tender did not create a revenue contract")
	}
}

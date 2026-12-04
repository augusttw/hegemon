package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"hegemon/internal/app"
	"hegemon/internal/data/save"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/justice"
	"hegemon/internal/domain/situation"
	"hegemon/internal/sim"
)

func newSandbox(t *testing.T) *app.App {
	t.Helper()
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 20261204); err != nil {
		t.Fatalf("new game: %v", err)
	}
	return application
}

func alignBoard(corp *corporation.Corporation) {
	for i := range corp.Board {
		corp.Board[i].Approval = 95
		corp.Board[i].Loyalty = 90
	}
}

func giveControl(t *testing.T, application *app.App, target *corporation.Corporation, pct float64) {
	t.Helper()
	player := application.World.GetPlayer()
	shares := int64(float64(target.TotalShares) * pct)
	current := target.CapTable[player.ID]
	delta := shares - current
	if delta > 0 {
		if target.CapTable["Public Float"] < delta {
			delta = target.CapTable["Public Float"]
		}
		if err := target.TransferShares("Public Float", player.ID, delta); err != nil {
			t.Fatalf("give control: %v", err)
		}
	}
}

func TestCorruptionCycle(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	corp := w.GetPlayerCorp()
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	corp.Cash = 100_000_000
	player.Wealth = 100_000_000
	alignBoard(corp)

	if err := application.ExecuteCommand(app.DivertCorporateFundsCommand{Amount: 10_000_000, Disclosed: false}); err != nil {
		t.Fatalf("covert diversion: %v", err)
	}
	if fam.SlushFundCash != 10_000_000 {
		t.Fatalf("slush fund mismatch: %d", fam.SlushFundCash)
	}
	if corp.Cash != 90_000_000 {
		t.Fatalf("corp cash mismatch: %d", corp.Cash)
	}
	if w.RelatedPartyRisk <= 0 || w.EmbezzledTotal != 10_000_000 {
		t.Fatalf("risk/embezzled not tracked: risk=%d total=%d", w.RelatedPartyRisk, w.EmbezzledTotal)
	}

	if err := application.ExecuteCommand(app.LaunderSlushFundCommand{Amount: 5_000_000}); err != nil {
		t.Fatalf("launder: %v", err)
	}
	if fam.SlushFundCash != 5_000_000 {
		t.Fatalf("slush after laundering: %d", fam.SlushFundCash)
	}
	if player.Wealth != 104_000_000 {
		t.Fatalf("laundered wealth mismatch: %d", player.Wealth)
	}

	if err := application.ExecuteCommand(app.DivertCorporateFundsCommand{Amount: 5_000_000, Disclosed: true}); err != nil {
		t.Fatalf("disclosed diversion: %v", err)
	}
	if fam.TrustFundCash < 5_000_000 {
		t.Fatalf("trust did not receive disclosed transfer: %d", fam.TrustFundCash)
	}

	before := corp.Board[1].Loyalty
	if err := application.ExecuteCommand(app.BribeBoardMemberCommand{DirectorIndex: 1, Amount: 2_000_000}); err != nil {
		t.Fatalf("bribe: %v", err)
	}
	if corp.Board[1].Loyalty <= before {
		t.Fatalf("bribe did not raise loyalty: %d -> %d", before, corp.Board[1].Loyalty)
	}
}

func TestIntercompanyContractMovesRealCash(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	buyer := w.GetPlayerCorp()
	player := w.GetPlayer()
	buyer.Cash = 100_000_000
	alignBoard(buyer)

	var seller *corporation.Corporation
	for _, c := range w.Corporations {
		if c != nil && c.ID != buyer.ID && !c.IsBankrupt {
			seller = c
			break
		}
	}
	if seller == nil {
		t.Fatal("no seller")
	}
	sellerCash := seller.Cash
	buyerCash := buyer.Cash

	if err := application.ExecuteCommand(app.SignIntercompanyContractCommand{
		SellerCorpID: seller.ID, Service: corporation.ServiceConsulting,
		WeeklyAmount: 1_000_000, Weeks: 4, Disclosed: false,
	}); err != nil {
		t.Fatalf("sign contract: %v", err)
	}
	if len(w.IntercompanyContracts) != 1 {
		t.Fatalf("contract not created")
	}
	sim.TickIntercompanyContracts(w, &application.Calendar, application.PRNG)
	if buyer.Cash != buyerCash-1_000_000 {
		t.Fatalf("buyer cash did not fall by weekly amount: %d", buyer.Cash)
	}
	if seller.Cash != sellerCash+1_000_000 {
		t.Fatalf("seller cash did not rise by weekly amount: %d", seller.Cash)
	}

	// Related-party flag must trigger when the player owns the seller.
	giveControl(t, application, seller, 0.30)
	player.Wealth = 50_000_000
	if err := application.ExecuteCommand(app.SignIntercompanyContractCommand{
		SellerCorpID: seller.ID, Service: corporation.ServiceConsulting,
		WeeklyAmount: 5_000_000, Weeks: 4, Disclosed: true,
	}); err != nil {
		t.Fatalf("sign related contract: %v", err)
	}
	last := w.IntercompanyContracts[len(w.IntercompanyContracts)-1]
	if !last.RelatedParty || !last.Disclosed {
		t.Fatalf("related-party disclosure not recorded: %+v", last)
	}

	// A covert, overpriced related-party contract must raise audit exposure
	// immediately and again when it settles.
	riskBefore := w.RelatedPartyRisk
	if err := application.ExecuteCommand(app.SignIntercompanyContractCommand{
		SellerCorpID: seller.ID, Service: corporation.ServiceConsulting,
		WeeklyAmount: 25_000_000, Weeks: 4, Disclosed: false,
	}); err != nil {
		t.Fatalf("sign covert related contract: %v", err)
	}
	if w.RelatedPartyRisk <= riskBefore {
		t.Fatalf("covert related contract did not raise governance risk: %d -> %d", riskBefore, w.RelatedPartyRisk)
	}
	sim.TickIntercompanyContracts(w, &application.Calendar, application.PRNG)
	if w.RelatedPartyRisk <= riskBefore {
		t.Fatalf("weekly settlement did not feed governance risk")
	}
}

func TestResignAssumeAndFoundCompany(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	player := w.GetPlayer()
	oldCorp := w.GetPlayerCorp()
	alignBoard(oldCorp)
	player.Wealth = 100_000_000

	if err := application.ExecuteCommand(app.ResignAsCEOCommand{}); err != nil {
		t.Fatalf("resign: %v", err)
	}
	if oldCorp.CEO_ID == player.ID {
		t.Fatal("player still CEO after resignation")
	}
	if player.Salary != 0 || player.EmployerCorpID != "" {
		t.Fatalf("player retained executive package: salary=%d employer=%s", player.Salary, player.EmployerCorpID)
	}

	var target *corporation.Corporation
	for _, c := range w.Corporations {
		if c != nil && c.ID != oldCorp.ID && !c.IsBankrupt {
			target = c
			break
		}
	}
	if target == nil {
		t.Fatal("no target company")
	}
	alignBoard(target)
	giveControl(t, application, target, 0.50)
	if err := application.ExecuteCommand(app.AssumeCEOCommand{TargetCorpID: target.ID}); err != nil {
		t.Fatalf("assume: %v", err)
	}
	if w.PlayerCorpID != target.ID || target.CEO_ID != player.ID {
		t.Fatalf("player did not assume target: primary=%s ceo=%s", w.PlayerCorpID, target.CEO_ID)
	}
	if player.EmployerCorpID != target.ID || player.Salary <= 0 {
		t.Fatalf("employment not updated: %s salary=%d", player.EmployerCorpID, player.Salary)
	}

	alignBoard(target)
	if err := application.ExecuteCommand(app.ResignAsCEOCommand{}); err != nil {
		t.Fatalf("second resign: %v", err)
	}
	beforeCorps := len(w.Corporations)
	if err := application.ExecuteCommand(app.FoundNewCompanyCommand{
		SectorID: "ai", CountryID: "country_aethelgard", Capital: 25_000_000,
	}); err != nil {
		t.Fatalf("found company: %v", err)
	}
	if len(w.Corporations) != beforeCorps+1 {
		t.Fatalf("company not created")
	}
	founded := w.GetPlayerCorp()
	if founded.ID == target.ID || founded.CEO_ID != player.ID {
		t.Fatalf("primary company was not switched to the founded company")
	}
	if len(founded.Divisions) != 1 {
		t.Fatalf("founded company divisions: %d", len(founded.Divisions))
	}
	if player.Wealth != 70_000_000 {
		t.Fatalf("founding cost not deducted: %d", player.Wealth)
	}

	if err := application.ExecuteCommand(app.SetOwnCompensationCommand{AnnualSalary: 2_000_000}); err != nil {
		t.Fatalf("compensation: %v", err)
	}
	if player.Salary != 2_000_000 {
		t.Fatalf("salary not updated: %d", player.Salary)
	}
}

func TestEmbezzlementAuditCanForceResignation(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	corp := w.GetPlayerCorp()
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	corp.Cash = 100_000_000
	player.Wealth = 100_000_000
	alignBoard(corp)

	if err := application.ExecuteCommand(app.DivertCorporateFundsCommand{Amount: 20_000_000, Disclosed: false}); err != nil {
		t.Fatalf("diversion: %v", err)
	}
	fam.SlushFundCash = 20_000_000

	// Force the audit by directly raising exposure and stepping governance.
	w.RelatedPartyRisk = 100
	cal := application.Calendar
	prng := application.PRNG
	created := false
	for i := 0; i < 300; i++ {
		w.PendingSituation = nil
		w.PendingEvent = nil
		cal.TotalWeeks++
		sim.TickCorporateGovernance(w, &cal, prng)
		if w.PendingSituation != nil && w.PendingSituation.Type == situation.SitEmbezzlementAudit {
			created = true
			break
		}
	}
	if !created {
		t.Fatal("audit never fired at maximum exposure")
	}
	audit := w.PendingSituation
	if err := application.ExecuteCommand(app.ResolveSituationOptionCommand{
		SituationID: audit.ID, OptionID: "opt_audit_resign",
	}); err != nil {
		t.Fatalf("resolve audit: %v", err)
	}
	if corp.CEO_ID == player.ID {
		t.Fatal("player kept the CEO seat after audit resignation")
	}
}

func TestOldCompanyCanPayNewCompanyConsulting(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	player := w.GetPlayer()
	oldCorp := w.GetPlayerCorp()
	player.Wealth = 120_000_000
	alignBoard(oldCorp)
	giveControl(t, application, oldCorp, 0.60)

	if err := application.ExecuteCommand(app.ResignAsCEOCommand{}); err != nil {
		t.Fatalf("resign: %v", err)
	}
	if err := application.ExecuteCommand(app.FoundNewCompanyCommand{SectorID: "ai", Capital: 25_000_000}); err != nil {
		t.Fatalf("found: %v", err)
	}
	newCorp := w.GetPlayerCorp()
	oldCorp.Cash = 50_000_000
	alignBoard(oldCorp)
	oldCash := oldCorp.Cash
	newCash := newCorp.Cash

	if err := application.ExecuteCommand(app.SignIntercompanyContractCommand{
		BuyerCorpID: oldCorp.ID, SellerCorpID: newCorp.ID,
		Service: corporation.ServiceConsulting, WeeklyAmount: 2_000_000, Weeks: 8, Disclosed: true,
	}); err != nil {
		t.Fatalf("sign old->new consulting: %v", err)
	}
	sim.TickIntercompanyContracts(w, &application.Calendar, application.PRNG)
	if oldCorp.Cash != oldCash-2_000_000 {
		t.Fatalf("old company did not pay: %d -> %d", oldCash, oldCorp.Cash)
	}
	if newCorp.Cash != newCash+2_000_000 {
		t.Fatalf("new company did not receive: %d -> %d", newCash, newCorp.Cash)
	}
}

func TestCareerAndCorruptionStateSurviveSaveLoad(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	fam := w.GetPlayerFamily()
	w.RelatedPartyRisk = 42
	w.EmbezzledTotal = 12_000_000
	fam.SlushFundCash = 7_000_000
	w.IntercompanyContracts = append(w.IntercompanyContracts, corporation.IntercompanyContract{
		ID: "test_interco", BuyerCorpID: w.PlayerCorpID, SellerCorpID: w.PlayerCorpID,
		Service: corporation.ServiceConsulting, WeeklyAmount: 1_000_000, TotalWeeks: 8, RemainingWeeks: 8, RelatedParty: true,
	})
	name := "test_career_state.json"
	if err := application.SaveGame(name); err != nil {
		t.Fatalf("save: %v", err)
	}
	defer func() {
		if dir, err := save.GetSaveDir(); err == nil {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}()

	loaded, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := loaded.LoadGame(name); err != nil {
		t.Fatalf("load: %v", err)
	}
	lw := loaded.World
	if lw.RelatedPartyRisk != 42 || lw.EmbezzledTotal != 12_000_000 {
		t.Fatalf("governance state lost: risk=%d total=%d", lw.RelatedPartyRisk, lw.EmbezzledTotal)
	}
	if lf := lw.GetPlayerFamily(); lf == nil || lf.SlushFundCash != 7_000_000 {
		t.Fatalf("slush fund lost after save/load")
	}
	if len(lw.IntercompanyContracts) != 1 {
		t.Fatalf("intercompany contracts lost after save/load")
	}
}

func TestLegislativeLobbyingAndPartyDonations(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	corp := w.GetPlayerCorp()
	corp.Cash = 100_000_000
	parl := w.Parliaments[corp.CountryID]
	if parl == nil || len(parl.ActiveBills) == 0 {
		t.Fatal("no active bills")
	}
	billID := parl.ActiveBills[0].ID
	before := parl.ActiveBills[0].PlayerSupport
	if err := application.ExecuteCommand(app.LobbyBillCommand{BillID: billID, Support: true, Amount: 10_000_000}); err != nil {
		t.Fatalf("lobby bill: %v", err)
	}
	updated, _ := sim.FindBill(w, billID)
	if updated == nil || updated.PlayerSupport <= before {
		t.Fatalf("bill support did not rise: %d", before)
	}
	if corp.Cash != 90_000_000 {
		t.Fatalf("lobby cash not deducted: %d", corp.Cash)
	}

	ruling := parl.GetRulingParty()
	if ruling == nil {
		t.Fatal("no ruling party")
	}
	popularity := ruling.Popularity
	if err := application.ExecuteCommand(app.DonateToPartyCommand{PartyID: ruling.ID, Amount: 10_000_000}); err != nil {
		t.Fatalf("donation: %v", err)
	}
	if ruling.Popularity <= popularity {
		t.Fatalf("party popularity did not rise: %.1f -> %.1f", popularity, ruling.Popularity)
	}
	if corp.Cash != 80_000_000 {
		t.Fatalf("donation cash not deducted: %d", corp.Cash)
	}
}

func TestJusticeCommandsAndJailBlocksExecutiveActions(t *testing.T) {
	application := newSandbox(t)
	w := application.World
	player := w.GetPlayer()
	player.Wealth = 50_000_000
	w.CriminalCase = &justice.CriminalCase{
		ID: "case_test", Charge: "Desvio de caixa", Stage: justice.StageProsecution,
		Evidence: 60, WeeksInStage: 0,
	}
	if err := application.ExecuteCommand(app.HireDefenseLawyerCommand{Amount: 10_000_000}); err != nil {
		t.Fatalf("hire lawyer: %v", err)
	}
	if w.CriminalCase.DefenseQuality == 0 {
		t.Fatal("defense quality did not improve")
	}
	if err := application.ExecuteCommand(app.NegotiatePleaCommand{}); err != nil {
		t.Fatalf("plea: %v", err)
	}
	if w.CriminalCase.Stage != justice.StagePlea || w.CriminalCase.JailedWeeksRemain > 0 {
		t.Fatalf("plea did not close the case without prison: %+v", w.CriminalCase)
	}

	w.CriminalCase = &justice.CriminalCase{
		ID: "case_jail", Charge: "Condenação", Stage: justice.StageConvicted, JailedWeeksRemain: 20,
	}
	if err := application.ExecuteCommand(app.FoundNewCompanyCommand{Capital: 25_000_000}); err == nil {
		t.Fatal("jailed player was allowed to found a company")
	}
	if err := application.ExecuteCommand(app.AssumeCEOCommand{TargetCorpID: w.Corporations["corp_aegis_dynamics"].ID}); err == nil {
		t.Fatal("jailed player was allowed to assume a company")
	}
}

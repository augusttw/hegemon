package app_test

import (
	"testing"

	"hegemon/internal/app"
	"hegemon/internal/sim"
)

func TestStartupBuyoutAddsControllableDivision(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 424242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	corp := application.World.GetPlayerCorp()
	corp.Cash += 50_000_000
	application.Calendar.TotalWeeks = 3
	sim.CheckAndGenerateSituations(application.World, &application.Calendar, application.PRNG, application.Content)
	sit := application.World.PendingSituation
	if sit == nil {
		t.Fatal("expected startup situation")
	}
	before := len(corp.Divisions)
	if err := application.ExecuteCommand(app.ResolveSituationOptionCommand{
		SituationID: sit.ID,
		OptionID:    "opt_buyout_controlling",
	}); err != nil {
		t.Fatalf("resolve startup buyout: %v", err)
	}
	if len(corp.Divisions) != before+1 {
		t.Fatalf("expected startup division, before=%d after=%d", before, len(corp.Divisions))
	}
	division := corp.Divisions[len(corp.Divisions)-1]
	if division.AnnualCapacity <= 0 {
		t.Fatalf("startup division has no capacity: %+v", division)
	}
	if division.ManagerPersonID == "" || application.World.People[division.ManagerPersonID] == nil {
		t.Fatal("startup division has no founder/manager")
	}
	count := len(corp.Divisions)
	application.World.PendingEvent = nil
	application.World.PendingSituation = nil
	if err := application.StepWeek(); err != nil {
		t.Fatalf("step after buyout: %v", err)
	}
	if len(corp.Divisions) != count {
		t.Fatalf("startup migration duplicated division: before=%d after=%d", count, len(corp.Divisions))
	}
}

func TestCorporateProdigyCanLaunchBoardCoup(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_corporate_prodigy", "Helena Voss", "Voss Strategic", "country_aethelgard", 424242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	corp := application.World.GetPlayerCorp()
	player := application.World.GetPlayer()
	corp.Cash += 20_000_000
	if corp.CEO_ID == player.ID {
		t.Fatal("test scenario should start with a founder CEO")
	}
	if err := application.ExecuteCommand(app.LaunchBoardCoupCommand{}); err != nil {
		t.Fatalf("coup failed: %v", err)
	}
	if corp.CEO_ID != player.ID {
		t.Fatalf("expected player CEO, got %s", corp.CEO_ID)
	}
	if application.World.PendingBoardVote == nil || !application.World.PendingBoardVote.Passed {
		t.Fatal("expected a passed board vote record")
	}
}

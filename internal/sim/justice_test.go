package sim_test

import (
	"testing"

	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/justice"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func justiceWorld(t *testing.T) (*domain.World, *calendar.Date, *rng.PRNG) {
	t.Helper()
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(6120)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	w.PendingEvent = nil
	w.PendingSituation = nil
	return w, &cal, prng
}

func TestCriminalConvictionRemovesCEOAndJails(t *testing.T) {
	w, cal, _ := justiceWorld(t)
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	corp.Cash = 50_000_000
	player.Wealth = 50_000_000
	w.RelatedPartyRisk = 80
	w.EmbezzledTotal = 40_000_000
	sim.OpenCriminalCase(w, cal, "Desvio de caixa e fraude")
	if w.CriminalCase == nil {
		t.Fatal("case not opened")
	}
	w.CriminalCase.Stage = justice.StageTrial
	w.CriminalCase.Evidence = 90
	w.CriminalCase.WeeksInStage = 3
	sim.TickJustice(w, cal, rng.New(1))
	if w.CriminalCase.Stage != justice.StageConvicted {
		t.Fatalf("expected conviction, got %s (evidence %d)", w.CriminalCase.Stage, w.CriminalCase.Evidence)
	}
	if w.CriminalCase.JailedWeeksRemain <= 0 || !w.IsPlayerJailed() {
		t.Fatal("conviction did not produce jail time")
	}
	if corp.CEO_ID == player.ID {
		t.Fatal("convicted CEO kept office")
	}
	if w.CriminalCase.Fine <= 0 {
		t.Fatal("conviction did not fine the player")
	}
}

func TestCriminalAcquittalClearsCase(t *testing.T) {
	w, cal, _ := justiceWorld(t)
	w.CriminalCase = &justice.CriminalCase{
		ID: "case_acquit", Charge: "Teste", Stage: justice.StageTrial,
		Evidence: 25, DefenseQuality: 90, WeeksInStage: 3,
	}
	sim.TickJustice(w, cal, rng.New(2))
	if w.CriminalCase.Stage != justice.StageAcquitted {
		t.Fatalf("expected acquittal, got %s", w.CriminalCase.Stage)
	}
	if w.IsPlayerJailed() {
		t.Fatal("acquitted player is jailed")
	}
}

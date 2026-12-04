package sim_test

import (
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

func TestNarrativeArcStartsAndAdvancesChapters(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	if len(content.Arcs) < 6 {
		t.Fatalf("expected at least 6 narrative arcs, got %d", len(content.Arcs))
	}
	prng := rng.New(3210)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}
	w.PendingEvent = nil
	w.PendingSituation = nil
	cal.TotalWeeks = 70
	w.GetPlayerCorp().Valuation = 500_000_000

	sim.ProcessActiveArcs(w, &cal, prng, content)
	if len(w.ActiveArcs) == 0 {
		t.Fatal("no eligible arc started")
	}
	if w.PendingSituation == nil {
		t.Fatal("arc did not surface its first chapter")
	}
	if w.PendingSituation.ArcID == "" {
		t.Fatal("arc situation is missing its arc link")
	}
	if len(w.PendingSituation.Options) < 2 {
		t.Fatal("arc chapter must offer meaningful choices")
	}

	sit := w.PendingSituation
	chapterBefore := w.ActiveArcs[0].Chapter
	sim.AdvanceArc(w, &cal, content, sit, sit.Options[0].ID)
	state := w.ActiveArcs[0]
	if state.Chapter != chapterBefore+1 {
		t.Fatalf("arc chapter did not advance: %d -> %d", chapterBefore, state.Chapter)
	}
	if state.NextWeek <= int(cal.TotalWeeks) {
		t.Fatalf("next chapter was not scheduled in the future: %d", state.NextWeek)
	}
}

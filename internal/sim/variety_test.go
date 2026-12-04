package sim_test

import (
	"testing"

	"hegemon/internal/data"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

// TestTwentyYearVariety is the anti-repetition contract: over two decades the
// director must surface a broad set of dilemmas, never grind the same
// archetype, and still advance multi-chapter arcs.
func TestTwentyYearVariety(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	prng := rng.New(20261204)
	w, cal, err := sim.GenerateWorld(content, prng, "scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard")
	if err != nil {
		t.Fatalf("generate world: %v", err)
	}

	for week := 0; week < 20*52; week++ {
		sim.AutoResolveEvent(w, &cal)
		sim.AutoResolveSituation(w, &cal, content)
		if err := sim.Step(w, &cal, prng, content); err != nil {
			t.Fatalf("week %d: %v", week, err)
		}
	}

	// 1. Situation archetypes must be diverse and not grind.
	typeCounts := map[string]int{}
	for _, record := range w.SituationHistory {
		typeCounts[record.Type]++
	}
	if len(typeCounts) < 8 {
		t.Errorf("only %d distinct situation archetypes in 20 years: %v", len(typeCounts), typeCounts)
	}
	for archetype, count := range typeCounts {
		if archetype == "Capítulo de Arco Narrativo" {
			continue
		}
		if count > 10 {
			t.Errorf("archetype %q repeated %d times in 20 years", archetype, count)
		}
	}

	// 2. Events must not repeat inside their own cooldown window.
	lastSeen := map[string]int{}
	for _, record := range w.EventHistory {
		if prev, ok := lastSeen[record.ID]; ok {
			if gap := record.ResolvedWeek - prev; gap < 60 {
				t.Errorf("event %q repeated after only %d weeks", record.ID, gap)
			}
		}
		lastSeen[record.ID] = record.ResolvedWeek
	}
	if len(lastSeen) < 8 {
		t.Errorf("only %d distinct events in 20 years", len(lastSeen))
	}

	// 3. Arcs must start, advance and complete.
	completed := 0
	for _, arc := range w.ActiveArcs {
		if arc.Status == "completed" {
			completed++
		}
	}
	if len(w.ActiveArcs) < 2 {
		t.Errorf("expected multiple narrative arcs, got %d", len(w.ActiveArcs))
	}
	if completed == 0 {
		t.Errorf("no narrative arc reached its ending in 20 years: %+v", w.ActiveArcs)
	}

	// 4. History must stay bounded.
	if len(w.SituationHistory) > 60 || len(w.EventHistory) > 40 || len(w.ScheduledTriggers) > 40 {
		t.Errorf("unbounded narrative memory: situations=%d events=%d triggers=%d",
			len(w.SituationHistory), len(w.EventHistory), len(w.ScheduledTriggers))
	}

	t.Logf("20y variety: %d situation types, %d events, %d arcs (%d completed), history=%d",
		len(typeCounts), len(lastSeen), len(w.ActiveArcs), completed, len(w.SituationHistory))
}

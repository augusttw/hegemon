package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

const (
	arcChapterGapWeeks = 10
	maxConcurrentArcs  = 2
)

// ProcessActiveArcs starts eligible storylines and surfaces the next chapter
// of each active arc. Arcs are serialized and survive save/load.
func ProcessActiveArcs(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	if w == nil || cal == nil || content == nil || len(content.Arcs) == 0 {
		return
	}
	if w.PendingSituation != nil || w.PendingEvent != nil {
		return
	}
	now := int(cal.TotalWeeks)
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return
	}

	activeCount := 0
	for _, state := range w.ActiveArcs {
		if state.Status == "active" {
			activeCount++
		}
	}

	for i := range content.Arcs {
		def := &content.Arcs[i]
		state := findArcState(w, def.ID)
		if state == nil {
			if activeCount >= maxConcurrentArcs || now < def.StartWeek {
				continue
			}
			if def.MinValuation > 0 && playerCorp.Valuation < def.MinValuation {
				continue
			}
			if def.RequiresNemesis && (w.Nemesis == nil || w.Nemesis.IsDefeated) {
				continue
			}
			if def.RequiresPublic && !playerCorp.IsPubliclyTraded {
				continue
			}
			if arcCompleted(w, def.ID) {
				continue
			}
			w.ActiveArcs = append(w.ActiveArcs, narrative.ArcState{
				ID:          def.ID,
				Chapter:     0,
				StartedWeek: now,
				LastWeek:    now,
				NextWeek:    now,
				Status:      "active",
			})
			state = &w.ActiveArcs[len(w.ActiveArcs)-1]
			activeCount++
		}
		if state.Status != "active" || state.NextWeek > now {
			continue
		}
		if state.Chapter >= len(def.Chapters) {
			completeArc(w, cal, def, state)
			continue
		}
		createArcSituation(w, cal, def, state)
		return // at most one new chapter per week
	}
}

func findArcState(w *domain.World, id string) *narrative.ArcState {
	for i := range w.ActiveArcs {
		if w.ActiveArcs[i].ID == id {
			return &w.ActiveArcs[i]
		}
	}
	return nil
}

func arcCompleted(w *domain.World, id string) bool {
	for _, state := range w.ActiveArcs {
		if state.ID == id && state.Status == "completed" {
			return true
		}
	}
	return false
}

func createArcSituation(w *domain.World, cal *calendar.Date, def *narrative.ArcDefinition, state *narrative.ArcState) {
	chapter := def.Chapters[state.Chapter]
	deadline := chapter.DeadlineWeeks
	if deadline <= 0 {
		deadline = 5
	}
	sitID := fmt.Sprintf("sit_arc_%s_%d_%d", def.ID, state.Chapter, cal.TotalWeeks)
	sit := &situation.Situation{
		ID:            sitID,
		Type:          situation.SitArcChapter,
		Title:         fmt.Sprintf("%s — %s", def.Title, chapter.Title),
		Category:      def.Category,
		Stage:         state.Chapter + 1,
		MaxStages:     len(def.Chapters),
		CreatedWeek:   int(cal.TotalWeeks),
		DeadlineWeeks: deadline,
		ArcID:         def.ID,
		ArcChapter:    state.Chapter,
		KnownInfo:     chapter.KnownInfo,
		UncertainInfo: chapter.UncertainInfo,
		Context:       chapter.Context,
	}
	if w.Nemesis != nil {
		sit.Actors = append(sit.Actors, situation.SituationActor{
			PersonName: w.Nemesis.CEO_Name,
			RoleTitle:  "Arqui-rival",
			Stance:     string(w.Nemesis.HostilityLevel),
		})
	}
	if playerCorp := w.GetPlayerCorp(); playerCorp != nil {
		sit.Actors = append(sit.Actors, situation.SituationActor{
			CorpID:    playerCorp.ID,
			CorpName:  playerCorp.Name,
			RoleTitle: "Sua corporação",
			Stance:    "No centro do arco",
		})
	}
	for _, option := range chapter.Options {
		sit.Options = append(sit.Options, situation.SituationOption{
			ID:               option.ID,
			Label:            option.Label,
			Description:      option.Description,
			RiskPct:          option.RiskPct,
			RiskConsequence:  option.RiskConsequence,
			MinCash:          option.MinCash,
			MinGovAccess:     option.MinGovAccess,
			MinCounterIntel:  option.MinCounterIntel,
			Effects:          option.Effects,
			NarrativeOutcome: option.NarrativeOutcome,
		})
	}
	w.ActiveSituations[sitID] = sit
	w.PendingSituation = sit
}

// AdvanceArc records the player's choice and schedules the next chapter.
func AdvanceArc(w *domain.World, cal *calendar.Date, content *data.ContentBundle, sit *situation.Situation, optionID string) {
	if w == nil || cal == nil || content == nil || sit == nil || sit.ArcID == "" {
		return
	}
	state := findArcState(w, sit.ArcID)
	if state == nil || state.Status != "active" {
		return
	}
	now := int(cal.TotalWeeks)
	state.LastWeek = now
	state.Chapter = sit.ArcChapter + 1
	state.NextWeek = now + arcChapterGapWeeks
	if state.Flags == nil {
		state.Flags = make(map[string]string)
	}
	state.Flags[fmt.Sprintf("chapter_%d", sit.ArcChapter)] = optionID

	var def *narrative.ArcDefinition
	for i := range content.Arcs {
		if content.Arcs[i].ID == sit.ArcID {
			def = &content.Arcs[i]
			break
		}
	}
	if def == nil {
		return
	}
	if state.Chapter >= len(def.Chapters) {
		completeArc(w, cal, def, state)
	} else {
		w.Archive.AddNews(cal.String(), "Crônica", fmt.Sprintf("%s: novo capítulo", def.Title),
			"Os desdobramentos da sua decisão abriram um novo capítulo nesta disputa.", "Crônica Dinástica")
	}
}

func completeArc(w *domain.World, cal *calendar.Date, def *narrative.ArcDefinition, state *narrative.ArcState) {
	state.Status = "completed"
	state.LastWeek = int(cal.TotalWeeks)
	state.NextWeek = 0
	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(),
		fmt.Sprintf("Arco Concluído: %s", def.Title),
		"A disputa chegou ao desfecho final e deixou marcas permanentes no império.", def.Category)
	w.Archive.AddNews(cal.String(), "Crônica", fmt.Sprintf("Desfecho: %s", def.Title),
		"O arco narrativo foi concluído; o resultado está registrado na crônica da dinastia.", "Gazeta Estratégica")
	if fam := w.GetPlayerFamily(); fam != nil {
		fam.Prestige += 5
		if fam.Prestige > 100 {
			fam.Prestige = 100
		}
	}
	w.AddStrategicAlert("alto", fmt.Sprintf("Arco concluído: %s. O desfecho já produz efeitos no mundo.", def.Title), cal.Week)
}

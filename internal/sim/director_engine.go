package sim

import (
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/events"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

const (
	directorTypeCooldownWeeks = 120
	directorMinPromptGapWeeks = 1
	directorPromptWindowWeeks = 20
	directorMaxPromptsWindow  = 6
)

// DirectorAllowsSituation is the anti-repetition gate. Scripted openings
// bypass novelty but never pacing while another dilemma is pending.
func DirectorAllowsSituation(w *domain.World, cal *calendar.Date, sitType situation.SituationType, scripted bool) bool {
	if w == nil || cal == nil {
		return false
	}
	if w.PendingSituation != nil || w.PendingEvent != nil {
		return false
	}
	now := int(cal.TotalWeeks)

	// Global pacing: never machine-gun prompts into the same week.
	recentPrompts := 0
	lastPrompt := -1
	for _, record := range w.SituationHistory {
		if now-record.ResolvedWeek <= directorPromptWindowWeeks {
			recentPrompts++
		}
		if record.ResolvedWeek > lastPrompt {
			lastPrompt = record.ResolvedWeek
		}
	}
	if recentPrompts >= directorMaxPromptsWindow {
		return false
	}
	if !scripted && lastPrompt >= 0 && now-lastPrompt < directorMinPromptGapWeeks {
		return false
	}

	// Novelty: the same archetype cannot return for a long cooldown.
	for _, record := range w.SituationHistory {
		if record.Type == string(sitType) && now-record.ResolvedWeek < directorTypeCooldownWeeks {
			return false
		}
	}
	return true
}

// DirectorPickEvent replaces the flat per-event coin flip with a weighted,
// state-aware and novelty-aware selection. Exactly one PRNG draw is consumed.
func DirectorPickEvent(w *domain.World, cal *calendar.Date, content *data.ContentBundle, prng *rng.PRNG) *events.GameEvent {
	if w == nil || cal == nil || content == nil || prng == nil || len(content.Events) == 0 {
		return nil
	}
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	now := int(cal.TotalWeeks)

	type candidate struct {
		event *events.GameEvent
		score float64
	}
	candidates := make([]candidate, 0, len(content.Events))

	for i := range content.Events {
		ev := &content.Events[i]
		lastTriggered := 0
		if w.EventCooldowns != nil {
			lastTriggered = w.EventCooldowns[ev.ID]
		}
		if ev.CooldownWeeks > 0 && lastTriggered > 0 && now-lastTriggered < ev.CooldownWeeks {
			continue
		}
		if ev.ConditionMinAge > 0 && (player == nil || player.Age < ev.ConditionMinAge) {
			continue
		}
		if ev.ConditionMaxAge > 0 && (player == nil || player.Age > ev.ConditionMaxAge) {
			continue
		}
		if ev.ConditionUnmarried && (player == nil || player.SpouseID != "") {
			continue
		}
		if ev.ConditionHasAdultChildren {
			hasAdult := false
			if player != nil {
				for _, childID := range player.ChildrenIDs {
					if child, ok := w.People[childID]; ok && child.Age >= 18 {
						hasAdult = true
						break
					}
				}
			}
			if !hasAdult {
				continue
			}
		}
		if ev.ConditionHasCorp && playerCorp == nil {
			continue
		}
		if ev.ConditionPubliclyTraded && (playerCorp == nil || !playerCorp.IsPubliclyTraded) {
			continue
		}
		if ev.ConditionMinCash > 0 && (player == nil || player.Wealth < ev.ConditionMinCash) {
			continue
		}

		base := ev.BaseProbability * 0.15
		if base < 0.01 {
			base = 0.01
		}
		novelty := 1.8
		if lastTriggered > 0 {
			weeks := now - lastTriggered
			novelty = 0.25 + float64(weeks)/104.0*0.75
			if novelty > 1.5 {
				novelty = 1.5
			}
		}
		// Category diversity: avoid two personal/corporate beats in a row.
		for _, record := range w.EventHistory {
			if record.Category == ev.Category && now-record.ResolvedWeek < 10 {
				novelty *= 0.35
				break
			}
		}
		// Contextual relevance: cash-strapped players see financing dilemmas,
		// tech-lagging players see research dilemmas.
		if playerCorp != nil {
			if playerCorp.Cash < 5_000_000 {
				for _, choice := range ev.Choices {
					if choice.CashGain > 0 {
						novelty *= 1.4
						break
					}
				}
			}
			if playerCorp.TechRating < 50 {
				for _, choice := range ev.Choices {
					if choice.TechBonus > 0 {
						novelty *= 1.3
						break
					}
				}
			}
		}

		score := base * novelty
		if score > 0 {
			candidates = append(candidates, candidate{event: ev, score: score})
		}
	}
	if len(candidates) == 0 {
		return nil
	}

	total := 0.0
	for _, c := range candidates {
		total += c.score
	}
	roll := prng.Float64() * total
	for _, c := range candidates {
		roll -= c.score
		if roll <= 0 {
			if w.EventCooldowns == nil {
				w.EventCooldowns = make(map[string]int)
			}
			w.EventCooldowns[c.event.ID] = now
			copyEvent := *c.event
			return &copyEvent
		}
	}
	last := candidates[len(candidates)-1]
	if w.EventCooldowns == nil {
		w.EventCooldowns = make(map[string]int)
	}
	w.EventCooldowns[last.event.ID] = now
	copyEvent := *last.event
	return &copyEvent
}

// RecordEventOutcome stores the category/title of a resolved event so the
// director can avoid immediate category repeats.
func RecordEventOutcome(w *domain.World, currentWeek int, ev *events.GameEvent, optionID, summary string) {
	if w == nil || ev == nil {
		return
	}
	w.EventHistory = append(w.EventHistory, narrative.SituationRecord{
		ID:           ev.ID,
		Type:         "event",
		Title:        ev.Title,
		Category:     ev.Category,
		ResolvedWeek: currentWeek,
		OptionID:     optionID,
		Summary:      summary,
	})
	if len(w.EventHistory) > 40 {
		w.EventHistory = w.EventHistory[len(w.EventHistory)-40:]
	}
}

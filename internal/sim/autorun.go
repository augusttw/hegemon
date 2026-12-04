package sim

import (
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
)

// AutoResolveSituation performs one deterministic choice for autonomous
// benchmarks. It applies the core conserved effects (cash, trust, margin,
// capacity) so the headless world keeps evolving instead of deadlocking on the
// first pending dilemma.
func AutoResolveSituation(w *domain.World, cal *calendar.Date, content *data.ContentBundle) bool {
	if w == nil || w.PendingSituation == nil {
		return false
	}
	sit := w.PendingSituation
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()

	available := int64(0)
	if player != nil {
		available += player.Wealth
	}
	if playerCorp != nil {
		available += playerCorp.Cash
	}

	chosen := sit.Options[0]
	affordable := false
	cheapest := sit.Options[0]
	for _, option := range sit.Options {
		if option.Effects.Cost < cheapest.Effects.Cost {
			cheapest = option
		}
		if option.Effects.Cost <= available {
			chosen = option
			affordable = true
			break
		}
	}
	if !affordable {
		chosen = cheapest
	}
	eff := chosen.Effects
	if eff.Cost > 0 && !affordable {
		// A benchmark cannot pay an unaffordable price; resolve the narrative
		// without minting negative cash.
		eff.Cost = 0
	}
	if eff.Cost > 0 {
		if player != nil && player.Wealth >= eff.Cost {
			player.Wealth -= eff.Cost
		} else if playerCorp != nil {
			playerCorp.Cash -= eff.Cost
		}
	}
	if eff.CashGain > 0 && playerCorp != nil {
		playerCorp.Cash += eff.CashGain
	}
	if eff.PublicTrustDelta != 0 {
		if player != nil {
			player.PublicTrust += eff.PublicTrustDelta
		}
		if playerCorp != nil {
			playerCorp.PublicTrust += eff.PublicTrustDelta
			if playerCorp.PublicTrust < 0 {
				playerCorp.PublicTrust = 0
			} else if playerCorp.PublicTrust > 100 {
				playerCorp.PublicTrust = 100
			}
		}
	}
	if eff.MarginDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += eff.MarginDelta
		}
	}
	if eff.BoardApprovalDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Board {
			playerCorp.Board[i].Approval += eff.BoardApprovalDelta
		}
	}
	if eff.PrestigeDelta != 0 && playerFam != nil {
		playerFam.Prestige += eff.PrestigeDelta
	}
	if eff.CapacityBoostPct != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			boost := int64(float64(playerCorp.Divisions[i].AnnualCapacity) * eff.CapacityBoostPct)
			playerCorp.Divisions[i].AnnualCapacity += boost
			if playerCorp.Divisions[i].AnnualCapacity < 1_000_000 {
				playerCorp.Divisions[i].AnnualCapacity = 1_000_000
			}
		}
	}
	if eff.TechBonus != 0 && playerCorp != nil {
		playerCorp.TechRating += eff.TechBonus
	}
	if playerFam != nil {
		if eff.FamilyCashDelta > 0 {
			playerFam.TrustFundCash += eff.FamilyCashDelta
		} else if eff.FamilyCashDelta < 0 {
			need := -eff.FamilyCashDelta
			fromSlush := need
			if fromSlush > playerFam.SlushFundCash {
				fromSlush = playerFam.SlushFundCash
			}
			playerFam.SlushFundCash -= fromSlush
			need -= fromSlush
			if need <= playerFam.TrustFundCash {
				playerFam.TrustFundCash -= need
			}
		}
		if eff.SlushFundDelta != 0 {
			playerFam.SlushFundCash += eff.SlushFundDelta
			if playerFam.SlushFundCash < 0 {
				playerFam.SlushFundCash = 0
			}
		}
	}
	if eff.RelatedPartyRiskDelta != 0 {
		w.RelatedPartyRisk += eff.RelatedPartyRiskDelta
		if w.RelatedPartyRisk < 0 {
			w.RelatedPartyRisk = 0
		} else if w.RelatedPartyRisk > 100 {
			w.RelatedPartyRisk = 100
		}
	}
	if eff.ForcePlayerResign && playerCorp != nil {
		VacateCEOSpot(w, cal, playerCorp.ID, sit.Title)
	}

	sit.SelectedOptionID = chosen.ID
	sit.IsResolved = true
	sit.ResolutionSummary = chosen.NarrativeOutcome
	w.ResolvedSituations = append(w.ResolvedSituations, sit)
	if len(w.ResolvedSituations) > 40 {
		w.ResolvedSituations = w.ResolvedSituations[len(w.ResolvedSituations)-40:]
	}
	delete(w.ActiveSituations, sit.ID)
	w.PendingSituation = nil
	RecordSituation(w, int(cal.TotalWeeks), sit, chosen.ID, false)
	if sit.ArcID != "" {
		AdvanceArc(w, cal, content, sit, chosen.ID)
	}
	return true
}

// AutoResolveEvent performs the first affordable event choice so long
// benchmarks do not stall on a modal.
func AutoResolveEvent(w *domain.World, cal *calendar.Date) bool {
	if w == nil || w.PendingEvent == nil {
		return false
	}
	ev := w.PendingEvent
	player := w.GetPlayer()
	chosen := ev.Choices[0]
	affordable := false
	cheapest := ev.Choices[0]
	available := int64(0)
	if player != nil {
		available = player.Wealth
	}
	for _, option := range ev.Choices {
		if option.Cost < cheapest.Cost {
			cheapest = option
		}
		if option.Cost <= available {
			chosen = option
			affordable = true
			break
		}
	}
	if !affordable {
		chosen = cheapest
	}
	if player != nil {
		if !affordable {
			chosen.Cost = 0
		}
		player.Wealth += chosen.CashGain - chosen.Cost
		player.Health += chosen.HealthGain
		player.PublicTrust += chosen.PublicTrustGain
		if player.PublicTrust > 100 {
			player.PublicTrust = 100
		} else if player.PublicTrust < 0 {
			player.PublicTrust = 0
		}
	}
	RecordEventOutcome(w, int(cal.TotalWeeks), ev, chosen.ID, chosen.NarrativeOutcome)
	w.PendingEvent = nil
	return true
}

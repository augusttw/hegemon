package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/rng"
)

// ProcessMarketWarfare updates active hostile takeover bids, poison pills, and short positions.
func ProcessMarketWarfare(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	var activeOffers []corporation.HostileTenderOffer

	for i := range w.HostileTakeovers {
		offer := &w.HostileTakeovers[i]
		if offer.Status != corporation.TakeoverPending {
			activeOffers = append(activeOffers, *offer)
			continue
		}

		target := w.Corporations[offer.TargetCorpID]
		attacker := w.Corporations[offer.AttackerCorpID]

		if target == nil || target.IsBankrupt || attacker == nil || attacker.IsBankrupt {
			offer.Status = corporation.TakeoverFailed
			activeOffers = append(activeOffers, *offer)
			continue
		}

		// 1. Poison Pill Defense Check
		if target.PoisonPillActive && !offer.PoisonPillTriggered {
			offer.PoisonPillTriggered = true
			offer.NarrativeLog = append(offer.NarrativeLog, "O Conselho acionou a Pílula de Veneno (Poison Pill), diluindo a fatia do atacante.")
			w.Archive.AddNews(cal.String(), "Governança Corporativa",
				fmt.Sprintf("%s Ativa Pílula de Veneno Contra OPA Hostil de %s", target.Name, attacker.Name),
				"Emissão com desconto para acionistas fiéis aumentou expressivamente o custo da aquisição hostil.", "Bolsa de Valores")
		}

		// 2. Weekly Minority Shareholder Tender Simulation
		floatShares := target.CapTable["Public Float"]
		if floatShares > 0 {
			baseTenderPctPerWeek := 0.15
			if offer.PremiumPct >= 0.30 {
				baseTenderPctPerWeek = 0.25
			} else if offer.PremiumPct < 0.15 {
				baseTenderPctPerWeek = 0.08
			}

			if offer.PoisonPillTriggered {
				baseTenderPctPerWeek *= 0.35 // Poison pill dramatically curbs minority enthusiasm
			}

			weeklyTendered := int64(float64(floatShares) * baseTenderPctPerWeek * prng.Float64Range(0.8, 1.2))
			if weeklyTendered > floatShares-offer.SharesTendered {
				weeklyTendered = floatShares - offer.SharesTendered
			}
			if weeklyTendered > 0 {
				offer.SharesTendered += weeklyTendered
			}

			if target.TotalShares > 0 {
				attackerCurrentShares := target.CapTable[attacker.ID]
				totalAttackerBloc := attackerCurrentShares + offer.SharesTendered
				offer.TenderPct = (float64(totalAttackerBloc) / float64(target.TotalShares)) * 100.0
			}
		}

		offer.WeeksRemaining--
		offer.NarrativeLog = append(offer.NarrativeLog, fmt.Sprintf("Semana %d/%d: %.1f%% de ações aderiram à oferta.",
			offer.TotalDurationWeeks-offer.WeeksRemaining, offer.TotalDurationWeeks, offer.TenderPct))

		// 3. Final Settlement when time expires
		if offer.WeeksRemaining <= 0 {
			if offer.TenderPct >= offer.MinimumThresholdPct {
				// TAKEOVER SUCCEEDS
				offer.Status = corporation.TakeoverSuccess
				totalCost := int64(float64(offer.SharesTendered) * offer.OfferPricePerShare)

				if attacker.Cash >= totalCost {
					attacker.Cash -= totalCost
				} else {
					attacker.TotalDebt += totalCost - attacker.Cash
					attacker.Cash = 0
				}

				// Transfer tendered shares
				_ = target.TransferShares("Public Float", attacker.ID, offer.SharesTendered)

				w.Archive.AddNews(cal.String(), "Bolsa de Valores & Fusões",
					fmt.Sprintf("OPA Concluída: %s Assume Controle Acionário da %s", attacker.Name, target.Name),
					fmt.Sprintf("Com %.1f%% das ações votantes adquiridas em mercado, o novo controlador destituiu o conselho anterior.", offer.TenderPct),
					"Financial Times Wire")

				if target.ID == w.PlayerCorpID {
					w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Golpe Acionário",
						fmt.Sprintf("A empresa foi alvo de OPA hostil bem-sucedida pela %s.", attacker.Name), "Crise")
				} else if attacker.ID == w.PlayerCorpID {
					w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Conquista Corporativa",
						fmt.Sprintf("OPA Hostil triunfante! Seu grupo assumiu o controle de %s.", target.Name), "Vitória")
				}
			} else {
				// TAKEOVER FAILS
				offer.Status = corporation.TakeoverFailed
				w.Archive.AddNews(cal.String(), "Bolsa de Valores",
					fmt.Sprintf("OPA Hostil Fracassa: %s Falha em Tomar o Controle de %s", attacker.Name, target.Name),
					fmt.Sprintf("A oferta alcançou apenas %.1f%% de adesão, insuficiente para destituir o conselho de administração.", offer.TenderPct),
					"Financial Times Wire")
			}
		}

		activeOffers = append(activeOffers, *offer)
	}

	w.HostileTakeovers = activeOffers
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/ai"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/rng"
	"sort"
)

// ProcessAIMegacorps executes autonomous strategic decisions for non-player corporations.
func ProcessAIMegacorps(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	corpIDs := make([]string, 0, len(w.Corporations))
	for k := range w.Corporations {
		corpIDs = append(corpIDs, k)
	}
	sort.Strings(corpIDs)

	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		if corp.ID == w.PlayerCorpID || corp.IsBankrupt {
			continue
		}

		profile := ai.GetProfile(corp.Personality)

		// 1. Evaluate R&D Investments
		if len(corp.ActiveRDProjects) == 0 && corp.Cash > 50000000 {
			for _, tech := range content.Technologies {
				if w.TechTree.CanResearch(tech.ID, corp.UnlockedTechIDs) {
					matchesSector := false
					for _, div := range corp.Divisions {
						if div.SectorID == tech.SectorID {
							matchesSector = true
							break
						}
					}

					if matchesSector {
						costFactor := float64(tech.Cost) / float64(corp.Cash)
						util := ai.EvaluateUtility(profile, 0.20, 0.15, tech.QualityBonus*100, costFactor*50, 0.2)
						if util > 1.0 {
							weeklyCost := tech.Cost / int64(tech.DurationWeeks)
							corp.ActiveRDProjects = append(corp.ActiveRDProjects, corporation.RDProject{
								TechID:         tech.ID,
								TechName:       tech.Name,
								SectorID:       tech.SectorID,
								TotalWeeks:     tech.DurationWeeks,
								RemainingWeeks: tech.DurationWeeks,
								WeeklyFunding:  weeklyCost,
								TotalInvested:  0,
								ProgressPct:    0.0,
							})
							break
						}
					}
				}
			}
		}

		// 2. Evaluate Division Quality & Brand Capex
		if corp.Cash > 30000000 {
			for i := range corp.Divisions {
				div := &corp.Divisions[i]
				if div.QualityRating < 85.0 && prng.Chance(0.20) {
					capex := int64(10000000)
					corp.Cash -= capex
					div.QualityRating += 2.5
					if div.QualityRating > 100 {
						div.QualityRating = 100
					}
					div.TechAdvantage += 1.5
					if div.TechAdvantage > 100 {
						div.TechAdvantage = 100
					}
					div.AnnualCapacity += int64(float64(capex) * 1.5)
				}
			}
		}

		// 3. Debt Management
		debtRatio := float64(corp.TotalDebt) / float64(corp.Valuation)
		if debtRatio > 0.60 && corp.Cash > 50000000 {
			repayAmount := int64(30000000)
			if repayAmount > corp.Cash/2 {
				repayAmount = corp.Cash / 2
			}
			if len(corp.DebtFacilities) > 0 {
				facility := &corp.DebtFacilities[0]
				if facility.Principal > repayAmount {
					facility.Principal -= repayAmount
					corp.Cash -= repayAmount
				}
			}
			corp.RecalculateDebtTotal()
		}

		// 4. Stock Market Investments & Creeping Takeover Stakes
		if profile.M_A_Appetite > 1.0 && corp.Cash > 60000000 && prng.Chance(0.12) {
			for _, targetID := range corpIDs {
				target := w.Corporations[targetID]
				if target.ID == corp.ID || target.IsBankrupt || !target.IsPubliclyTraded || target.TotalShares <= 0 {
					continue
				}

				floatShares := target.CapTable["Public Float"]
				if floatShares > 50000 {
					sharesToBuy := int64(float64(target.TotalShares) * prng.Float64Range(0.005, 0.025))
					if sharesToBuy > floatShares {
						sharesToBuy = floatShares
					}
					cost := int64(float64(sharesToBuy) * target.SharePrice)
					if cost > 0 && cost < corp.Cash/3 {
						corp.Cash -= cost
						_ = target.TransferShares("Public Float", corp.ID, sharesToBuy)
						target.SharePrice = target.SharePrice * (1.0 + float64(sharesToBuy)/float64(target.TotalShares)*0.20)
						target.Valuation = int64(target.SharePrice * float64(target.TotalShares))

						currentHoldingShares := target.CapTable[corp.ID]
						currentPct := (float64(currentHoldingShares) / float64(target.TotalShares)) * 100.0

						if target.ID == w.PlayerCorpID && currentPct >= 7.0 && prng.Chance(0.50) {
							w.Archive.AddNews(cal.String(), "Mercado de Capitais",
								fmt.Sprintf("Alerta: %s Aumenta Participação em %s para %.1f%%", corp.Name, target.Name, currentPct),
								fmt.Sprintf("Movimentação agressiva de compras de ações em bolsa sugere posicionamento estratégico e risco iminente de disputa societária."),
								"Financial Intelligence Review")
						}
						break
					}
				}
			}
		}

		// 5. Strategic Share Buybacks
		if corp.Cash > 80000000 && corp.IsPubliclyTraded && float64(corp.TotalDebt)/float64(corp.Valuation) < 0.25 && prng.Chance(0.08) {
			buybackBudget := int64(float64(corp.Cash) * 0.15)
			if floatShares, ok := corp.CapTable["Public Float"]; ok && floatShares > 0 && corp.SharePrice > 0 {
				sharesToRepurchase := int64(float64(buybackBudget) / corp.SharePrice)
				if sharesToRepurchase > floatShares/3 {
					sharesToRepurchase = floatShares / 3
				}
				if sharesToRepurchase > 0 {
					actualCost := int64(float64(sharesToRepurchase) * corp.SharePrice)
					_ = corp.BuybackShares("Public Float", sharesToRepurchase, actualCost)
				}
			}
		}

		// 6. M&A Direct Division Acquisition
		if profile.M_A_Appetite > 1.2 && corp.Cash > 100000000 && prng.Chance(0.04) {
			for _, targetID := range corpIDs {
				target := w.Corporations[targetID]
				if target.ID != corp.ID && !target.IsBankrupt && target.Valuation < corp.Valuation/4 {
					// Rivals may buy a division from the player, but never the
					// last one: losing the final operating unit is a game-over
					// event and must be triggered elsewhere.
					if target.ID == w.PlayerCorpID && len(target.Divisions) <= 1 {
						continue
					}
					if len(target.Divisions) > 0 {
						price := int64(float64(target.Valuation) * 0.35)
						if corp.Cash >= price {
							if acquiredDiv, ok := target.RemoveDivisionByID(target.Divisions[0].ID); ok {
								corp.Cash -= price
								target.Cash += price
								acquiredDiv.CorpID = corp.ID
								corp.AddDivision(acquiredDiv)

								w.Archive.AddNews(cal.String(), "Companies",
									fmt.Sprintf("%s Completes Strategic Acquisition from %s", corp.Name, target.Name),
									"Consolidation wave continues across enterprise markets.", "Mergers & Acquisitions Journal")
								break
							}
						}
					}
				}
			}
		}
	}
}

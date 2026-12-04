package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/rng"
	"sort"
)

// ProcessRumorsAndIntel simulates imperfect intelligence, market whispers, and dossier investigations.
func ProcessRumorsAndIntel(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	agency := w.GetPlayerIntel()
	turn := int(cal.TotalWeeks)

	// 1. Advance Ongoing Investigations & Expirations
	var validRumors []intelligence.Rumor
	for _, r := range w.Rumors {
		if r.Status == intelligence.RumorInvestigating {
			// Rate of investigation progress depends on intel agency funding & counterintel
			speed := 15
			if agency != nil {
				speed = int(agency.WeeklyBudget/200000) + (agency.CounterIntelRating / 10)
			}
			if speed < 10 {
				speed = 10
			}
			r.InvestigationProgress += speed

			if r.InvestigationProgress >= 100 {
				r.InvestigationProgress = 100
				if r.TrueFact {
					r.Status = intelligence.RumorConfirmed
					r.ConfidencePct = 95

					// Add formal verified intelligence dossier
					if agency != nil {
						agency.AddReport(intelligence.IntelReport{
							ID:               fmt.Sprintf("dossier_rumor_%d", turn),
							DateStr:          cal.String(),
							Category:         r.Category,
							Title:            fmt.Sprintf("Confirmado: %s", r.Headline),
							Summary:          fmt.Sprintf("Investigação forense de inteligência confirmou a veracidade do rumor: %s", r.Details),
							EstimatedProbMin: 90,
							EstimatedProbMax: 99,
							Confidence:       intelligence.ConfidenceVerified,
							TargetEntityID:   r.TargetEntityID,
							TargetName:       r.TargetName,
							ExpiresWeeks:     20,
							IsClassified:     true,
						})
					}
				} else {
					r.Status = intelligence.RumorRefuted
					r.ConfidencePct = 5
				}
			}
		}

		r.ExpiresWeeks--
		if r.ExpiresWeeks > 0 {
			validRumors = append(validRumors, r)
		}
	}
	w.Rumors = validRumors

	// 2. Procedurally Generate Periodic Rumors (if below cap of 6)
	if len(w.Rumors) < 6 && (turn%6 == 1 || len(w.Rumors) == 0) {
		rivalIDs := make([]string, 0)
		for id, c := range w.Corporations {
			if id != w.PlayerCorpID && !c.IsBankrupt {
				rivalIDs = append(rivalIDs, id)
			}
		}
		sort.Strings(rivalIDs)

		if len(rivalIDs) > 0 {
			rCorp := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
			rumorType := prng.IntRange(0, 4)

			var r intelligence.Rumor
			switch rumorType {
			case 0:
				// Rival Takeover Rumor
				isTrue := prng.Chance(0.60)
				conf := prng.IntRange(30, 65)
				r = intelligence.Rumor{
					ID:             fmt.Sprintf("rumor_%d_%s", turn, rCorp.Ticker),
					Category:       "Corporativo",
					Headline:       fmt.Sprintf("%s pode estar preparando aquisição hostil no mercado", rCorp.Name),
					Details:        fmt.Sprintf("Fontes em mesas de operações reportam acumulação atípica de ações intermediadas por %s.", rCorp.Name),
					ConfidencePct:  conf,
					TrueFact:       isTrue,
					TargetEntityID: rCorp.ID,
					TargetName:     rCorp.Name,
					WeekGenerated:  turn,
					ExpiresWeeks:   16,
					Status:         intelligence.RumorUnverified,
				}
			case 1:
				// Tech Breakthrough Rumor
				isTrue := prng.Chance(0.50)
				conf := prng.IntRange(25, 55)
				r = intelligence.Rumor{
					ID:             fmt.Sprintf("rumor_tech_%d", turn),
					Category:       "Tecnologia",
					Headline:       fmt.Sprintf("Laboratórios de %s teriam alcançado marco de eficiência em computação", rCorp.Name),
					Details:        "Vazamento em conferência acadêmica sugere ganhos de 30% em densidade computacional.",
					ConfidencePct:  conf,
					TrueFact:       isTrue,
					TargetEntityID: rCorp.ID,
					TargetName:     rCorp.Name,
					WeekGenerated:  turn,
					ExpiresWeeks:   16,
					Status:         intelligence.RumorUnverified,
				}
			case 2:
				// Bank Credit Distress Rumor
				isTrue := prng.Chance(0.55)
				conf := prng.IntRange(35, 70)
				r = intelligence.Rumor{
					ID:             fmt.Sprintf("rumor_bank_%d", turn),
					Category:       "Bancário",
					Headline:       "Comitê de risco de bancos estaria revisando linhas de crédito do setor industrial",
					Details:        "Analistas preveem elevação de spreads e exigência de garantias reais adicionais.",
					ConfidencePct:  conf,
					TrueFact:       isTrue,
					TargetEntityID: "bank_vanguard",
					TargetName:     "Vanguard Sovereign Bancorp",
					WeekGenerated:  turn,
					ExpiresWeeks:   14,
					Status:         intelligence.RumorUnverified,
				}
			default:
				// Political / Legislative Rumor
				isTrue := prng.Chance(0.65)
				conf := prng.IntRange(40, 75)
				r = intelligence.Rumor{
					ID:             fmt.Sprintf("rumor_pol_%d", turn),
					Category:       "Político",
					Headline:       "Ministro de Estado estaria preparando marco regulatório mais rígido para IA e Defesa",
					Details:        "Reuniões reservadas entre lideranças governistas e reguladores indicam texto com novas salvaguardas.",
					ConfidencePct:  conf,
					TrueFact:       isTrue,
					TargetEntityID: "ministry_tech",
					TargetName:     "Ministério da Tecnologia & Inovação",
					WeekGenerated:  turn,
					ExpiresWeeks:   18,
					Status:         intelligence.RumorUnverified,
				}
			}

			w.Rumors = append(w.Rumors, r)
		}
	}
}

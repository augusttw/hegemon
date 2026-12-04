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

	// 2. Procedurally Generate Referential Rumors (if below cap of 6)
	if len(w.Rumors) < 6 && (turn%6 == 1 || len(w.Rumors) == 0) {
		rivalIDs := make([]string, 0)
		for id, c := range w.Corporations {
			if id != w.PlayerCorpID && !c.IsBankrupt {
				rivalIDs = append(rivalIDs, id)
			}
		}
		sort.Strings(rivalIDs)
		if len(rivalIDs) == 0 {
			return
		}
		rCorp := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		playerCorp := w.GetPlayerCorp()

		type rumorSpec struct {
			category string
			kind     string // rival, player, bank, ministry, supply, media
			headline string
			details  string
			expires  int
			trueFn   func() bool
		}
		specs := []rumorSpec{
			{
				"Corporativo", "rival",
				"%s estaria montando posição para uma aquisição hostil",
				"Mesas de operações relatam acumulação atípica de ações intermediada por veículos offshore.",
				16,
				func() bool { return rCorp.Cash > 150_000_000 && len(rCorp.Divisions) >= 2 },
			},
			{
				"Tecnologia", "rival",
				"Laboratórios de %s teriam alcançado um marco tecnológico",
				"Vazamento em conferência acadêmica sugere um salto de eficiência que o rival tenta manter em segredo.",
				16,
				func() bool { return len(rCorp.ActiveRDProjects) > 0 },
			},
			{
				"Bancário", "bank",
				"Bancos estariam revisando linhas de crédito do setor industrial",
				"Analistas preveem spreads maiores e exigência de garantias reais adicionais.",
				14,
				func() bool {
					for _, economy := range w.Economies {
						if economy != nil && (economy.CentralBankRate > 0.08 || economy.InflationRate > 0.05) {
							return true
						}
					}
					return false
				},
			},
			{
				"Político", "ministry",
				"Marco regulatório mais rígido estaria sendo redigido para o setor",
				"Reuniões reservadas entre lideranças governistas e reguladores indicam novas salvaguardas.",
				18,
				func() bool {
					for _, parliament := range w.Parliaments {
						if parliament == nil {
							continue
						}
						for _, law := range parliament.ActiveBills {
							if law.MarketBarrierDelta > 0.03 {
								return true
							}
						}
					}
					return false
				},
			},
			{
				"Corporativo", "rival",
				"%s estaria com problemas de liquidez e negociando dívida em sigilo",
				"Credores teriam contratado assessores para reestruturar vencimentos fora do radar do mercado.",
				15,
				func() bool { return rCorp.TotalDebt > rCorp.FundamentalValue/2 || rCorp.Cash < 20_000_000 },
			},
			{
				"Corporativo", "rival",
				"%s estaria tentando roubar executivos do seu time",
				"Headhunters ligados ao rival sondaram diretores de tecnologia e operações com pacotes agressivos.",
				12,
				func() bool { return rCorp.Cash > 100_000_000 },
			},
			{
				"Supply Chain", "supply",
				"Insumo crítico de %s estaria prestes a entrar em escassez",
				"Estoques globais caíram e compradores estão pagando prêmio no mercado spot.",
				14,
				func() bool {
					for _, node := range w.SupplyChains {
						if node != nil && (node.GlobalSupplyIndex < 0.85 || node.DisruptionWeeks > 0) {
							return true
						}
					}
					return false
				},
			},
			{
				"Mídia", "media",
				"%s estaria preparando uma investigação contra o setor",
				"Fontes na redação falam em dossiês e entrevistas reservadas com ex-funcionários.",
				14,
				func() bool {
					for _, house := range w.MediaHouses {
						if house != nil && house.ScandalRisk > 50 && house.InvestigativePower > 60 {
							return true
						}
					}
					return false
				},
			},
			{
				"Bolsa", "rival",
				"%s estaria sendo alvo de acúmulo hostil por um fundo estrangeiro",
				"Participações cruzadas em subsidiárias offshore sugerem uma posição coordenada acima de 5%.",
				16,
				func() bool {
					for _, c := range w.Corporations {
						if c != nil && c.ID != rCorp.ID {
							if c.CapTable[rCorp.ID] > 0 {
								return true
							}
						}
					}
					return false
				},
			},
			{
				"Bolsa", "rival",
				"%s pode cortar dividendos para preservar caixa",
				"Analistas apontam deterioração de fluxo livre e pressão de credores sobre a política de distribuição.",
				12,
				func() bool { return rCorp.Cash < 25_000_000 && rCorp.TotalDebt > 50_000_000 },
			},
			{
				"M&A", "rival",
				"%s estaria em negociações avançadas para adquirir um concorrente",
				"Banqueiros de M&A foram vistos em reuniões com o conselho do alvo; due diligence já teria começado.",
				14,
				func() bool {
					for _, deal := range w.MergerDeals {
						if deal != nil && deal.AcquirerCorpID == rCorp.ID {
							return true
						}
					}
					return false
				},
			},
			{
				"Dinastia", "player",
				"Ramos da sua família estariam insatisfeitos com a sucessão",
				"Conversas reservadas em jantares de família indicam disputa sobre o testamento e o veículo de controle.",
				18,
				func() bool {
					fam := w.GetPlayerFamily()
					if fam == nil {
						return false
					}
					for _, branch := range fam.Branches {
						if branch.Loyalty < 45 {
							return true
						}
					}
					return false
				},
			},
			{
				"Macro", "bank",
				"Banco central estaria inclinado a um aperto monetário surpresa",
				"Comitê de política monetária vê inflação de serviços acima do teto e discute antecipar a alta de juros.",
				14,
				func() bool {
					for _, economy := range w.Economies {
						if economy != nil && economy.InflationRate > 0.045 {
							return true
						}
					}
					return false
				},
			},
			{
				"Político", "ministry",
				"Uma eleição antecipada estaria sendo articulada nos bastidores",
				"Lideranças partidárias discutem dissolução do parlamento após queda de popularidade da coalizão.",
				18,
				func() bool {
					for _, parliament := range w.Parliaments {
						if parliament != nil && parliament.WeeksUntilElection < 30 {
							return true
						}
					}
					return false
				},
			},
			{
				"Executivos", "rival",
				"CEO de %s estaria de saída por conflito com o conselho",
				"Fontes próximas à diretoria relatam negociação de saída e disputa sobre bônus e vesting.",
				14,
				func() bool {
					ceo := w.People[rCorp.CEO_ID]
					return ceo != nil && ceo.Contract != nil && ceo.Contract.Morale < 45
				},
			},
			{
				"Tecnologia", "rival",
				"Patentes de %s estariam bloqueando o lançamento de concorrentes",
				"Pedidos de licenciamento e notificações extrajudiciais teriam sido enviados a três empresas do setor.",
				16,
				func() bool {
					return playerCorp != nil && len(rCorp.UnlockedTechIDs) > len(playerCorp.UnlockedTechIDs)
				},
			},
			{
				"Commodities", "supply",
				"Preço de insumo crítico de %s pode disparar nas próximas semanas",
				"Contratos futuros e estoques de segurança mostram pressão incomum de compradores asiáticos.",
				12,
				func() bool {
					for _, node := range w.SupplyChains {
						if node != nil && node.DisruptionWeeks > 0 && node.PriceVolatility > 0.12 {
							return true
						}
					}
					return false
				},
			},
			{
				"Regulatório", "player",
				"Órgãos de controle estariam cruzando dados sobre negociações suspeitas",
				"Relatórios de inteligência apontam monitoramento de trades corporativos e vínculos com dossiês privados.",
				15,
				func() bool { return w.InsiderTradingRisk > 35 },
			},
			{
				"Corporativo", "rival",
				"%s estaria perto de uma onda de demissões para proteger margem",
				"Sindicatos e executivos regionais relatam plano de reestruturação com corte de turnos e fechamento de unidades.",
				14,
				func() bool {
					employees := 0
					for _, div := range rCorp.Divisions {
						employees += div.EmployeeCount
					}
					return employees > 5000 && rCorp.TrailingAnnualNet < 0
				},
			},
		}

		spec := specs[prng.Intn(len(specs))]
		targetID, targetName := rCorp.ID, rCorp.Name
		switch spec.kind {
		case "player":
			if playerCorp != nil {
				targetID, targetName = playerCorp.ID, playerCorp.Name
			}
		case "bank":
			targetID, targetName = "bank_vanguard", "Vanguard Sovereign Bancorp"
		case "ministry":
			targetID, targetName = "ministry_tech", "Ministério da Tecnologia & Inovação"
		case "supply":
			nodeIDs := make([]string, 0, len(w.SupplyChains))
			for id := range w.SupplyChains {
				nodeIDs = append(nodeIDs, id)
			}
			sort.Strings(nodeIDs)
			if len(nodeIDs) > 0 {
				targetID = nodeIDs[prng.Intn(len(nodeIDs))]
				targetName = targetID
			}
		case "media":
			houseIDs := make([]string, 0, len(w.MediaHouses))
			for id := range w.MediaHouses {
				houseIDs = append(houseIDs, id)
			}
			sort.Strings(houseIDs)
			if len(houseIDs) > 0 {
				targetID = houseIDs[prng.Intn(len(houseIDs))]
				if house := w.MediaHouses[targetID]; house != nil {
					targetName = house.Name
				}
			}
		}

		truth := spec.trueFn()
		confidence := prng.IntRange(25, 75)
		if truth {
			confidence += 10
		}
		if confidence > 92 {
			confidence = 92
		}
		r := intelligence.Rumor{
			ID:             fmt.Sprintf("rumor_%d_%d", turn, prng.Intn(1_000_000)),
			Category:       spec.category,
			Headline:       fmt.Sprintf(spec.headline, targetName),
			Details:        spec.details,
			ConfidencePct:  confidence,
			TrueFact:       truth,
			TargetEntityID: targetID,
			TargetName:     targetName,
			WeekGenerated:  turn,
			ExpiresWeeks:   spec.expires,
			Status:         intelligence.RumorUnverified,
		}
		w.Rumors = append(w.Rumors, r)
	}
}

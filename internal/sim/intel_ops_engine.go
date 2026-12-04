package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/person"
)

// resolveIntelSuccess applies the real effect of a completed covert operation
// and returns the dossier title/summary. Different operations now produce
// different world changes instead of the same boilerplate string.
func resolveIntelSuccess(w *domain.World, cal *calendar.Date, op intelligence.IntelOperation, agency *intelligence.IntelligenceAgency) (string, string) {
	owner := w.Corporations[op.CorpID]
	target := w.Corporations[op.TargetID]

	switch op.Type {
	case intelligence.OpIndustrialEspionage:
		if target != nil && len(target.ActiveRDProjects) > 0 {
			proj := &target.ActiveRDProjects[0]
			if proj.RemainingWeeks > 5 {
				proj.RemainingWeeks -= 5
			}
			return "Roubo de P&D Bem-Sucedido",
				fmt.Sprintf("Agentes extraíram marcos do projeto %s de %s. O cronograma rival foi atrasado e o avanço foi mapeado.", proj.TechName, target.Name)
		}
		return "Mapa de P&D Rival", fmt.Sprintf("Não havia projeto ativo em %s, mas a estrutura de laboratórios e patentes foi mapeada.", op.TargetName)
	case intelligence.OpCyberSabotage:
		if target != nil && len(target.Divisions) > 0 {
			cut := int64(float64(target.Divisions[0].AnnualCapacity) * 0.03)
			target.Divisions[0].AnnualCapacity -= cut
			if target.Divisions[0].AnnualCapacity < 1_000_000 {
				target.Divisions[0].AnnualCapacity = 1_000_000
			}
			target.Cash -= 1_000_000
			if target.Cash < 0 {
				target.Cash = 0
			}
			return "Sabotagem Fabril Executada",
				fmt.Sprintf("Controladores lógicos corromperam a linha de %s. A capacidade rival caiu temporariamente e houve perda de caixa.", target.Divisions[0].Name)
		}
		return "Reconhecimento Cibernético", "A rede do alvo foi mapeada, mas não havia infraestrutura crítica exposta."
	case intelligence.OpExecutiveBlackmail:
		if target != nil {
			for i := range target.Board {
				if target.Board[i].PersonID == target.CEO_ID {
					target.Board[i].Approval -= 8
					if target.Board[i].Approval < 0 {
						target.Board[i].Approval = 0
					}
				}
			}
			if ceo := w.People[target.CEO_ID]; ceo != nil {
				withCorp := ""
				if owner != nil {
					withCorp = owner.ID
				}
				ceo.AddMemory(person.MemoryFact{
					ID:            fmt.Sprintf("mem_blackmail_%d_%s", cal.TotalWeeks, ceo.ID),
					Type:          person.MemoryHumiliated,
					Description:   "Dossiê comprometedor usado por um rival em negociação.",
					Year:          cal.Year,
					Week:          cal.Week,
					WithCorpID:    withCorp,
					ImpactRivalry: 15,
				})
			}
			return "Dossiê Comprometedor do CEO",
				fmt.Sprintf("Material sensível sobre a liderança de %s foi obtido. O apoio do conselho rival ficou mais frágil.", op.TargetName)
		}
		return "Dossiê Inconclusivo", "A coleta não produziu material utilizável contra a liderança rival."
	case intelligence.OpFinancialForensics:
		if owner != nil {
			owner.MAEdge += 8
			if owner.MAEdge > 100 {
				owner.MAEdge = 100
			}
		}
		if target != nil {
			return "Passivos Ocultos Expostos",
				fmt.Sprintf("A auditoria forense de %s revelou dívida total de $%d e obrigações fora do balanço. Sua próxima aquisição começa com vantagem.", target.Name, target.TotalDebt)
		}
		return "Auditoria Forense", "Os demonstrativos foram reconstruídos e as margens reais do alvo estimadas."
	case intelligence.OpCounterIntelAudit:
		if owner != nil {
			owner.CounterIntelRating += 4
			owner.SecurityRating += 2
			if owner.CounterIntelRating > 100 {
				owner.CounterIntelRating = 100
			}
			if owner.SecurityRating > 100 {
				owner.SecurityRating = 100
			}
		}
		return "Varredura Interna Concluída",
			"Toupeiras e escutas foram mapeadas. Contrainteligência e segurança corporativa subiram."
	case intelligence.OpRegulatorySurveillance:
		if owner != nil {
			owner.GovAccess += 3
			if owner.GovAccess > 100 {
				owner.GovAccess = 100
			}
		}
		nextBill := "a próxima pauta regulatória"
		if len(w.Parliaments) > 0 {
			for _, parliament := range w.Parliaments {
				if len(parliament.ActiveBills) > 0 {
					nextBill = parliament.ActiveBills[0].Name
					break
				}
			}
		}
		return "Antecipação Regulatória",
			fmt.Sprintf("Fontes em ministérios indicam movimentação em torno de %s. Há tempo para se posicionar.", nextBill)
	case intelligence.OpDisinformation:
		if target != nil {
			target.MarketSentiment -= 8
			if target.MarketSentiment < 0 {
				target.MarketSentiment = 0
			}
			target.SharePrice *= 0.98
			if target.IsPubliclyTraded {
				target.Valuation = int64(target.SharePrice * float64(target.TotalShares))
			}
			return "Operação de Desinformação Plantada",
				fmt.Sprintf("Narrativa adversa contra %s ganhou as mesas de operações. Sentimento e cotação recuaram.", target.Name)
		}
		return "Campanha Plantada", "A narrativa foi distribuída, mas o alvo não tinha exposição de mercado relevante."
	}

	return "Operação Concluída", fmt.Sprintf("Missão contra %s produziu inteligência acionável.", op.TargetName)
}

// applyIntelExposure converts detection into a real cost: public trust,
// regulatory footprint and a rivalry escalation.
func applyIntelExposure(w *domain.World, cal *calendar.Date, op intelligence.IntelOperation, agency *intelligence.IntelligenceAgency) {
	owner := w.Corporations[op.CorpID]
	if owner == nil {
		return
	}
	owner.PublicTrust -= 4
	if owner.PublicTrust < 0 {
		owner.PublicTrust = 0
	}
	if op.CorpID == w.PlayerCorpID {
		w.InsiderTradingRisk += 8
		if w.InsiderTradingRisk > 100 {
			w.InsiderTradingRisk = 100
		}
	}
	if w.Nemesis != nil && w.Nemesis.ArchRivalCorpID == op.TargetID {
		w.Nemesis.RivalryScore += 4
		if w.Nemesis.RivalryScore > 100 {
			w.Nemesis.RivalryScore = 100
		}
	}
	w.Archive.AddNews(cal.String(), "Inteligência",
		fmt.Sprintf("Operação Encoberta de %s Exposta", owner.Name),
		"Contrainteligência rival identificou a operação. O custo político e regulatório recaiu sobre o mandante.",
		"Sentinela de Inteligência")
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

// CheckProceduralCorporateCrises turns real weaknesses into varied, uncertain
// dilemmas. Randomness decides when pressure breaks, never whether weakness
// existed in the first place.
func CheckProceduralCorporateCrises(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	corp := w.GetPlayerCorp()
	if corp == nil || corp.IsBankrupt || w.PendingSituation != nil || len(w.ActiveSituations) >= 3 || cal.TotalWeeks < 8 {
		return
	}
	active := func(kind situation.SituationType) bool {
		for _, existing := range w.ActiveSituations {
			if existing.Type == kind {
				return true
			}
		}
		// State-driven crises may recur while the underlying weakness persists,
		// but not every few weeks. One fiscal year between repeats keeps the
		// pressure legible without turning it into the same modal on a loop.
		for _, record := range w.SituationHistory {
			if record.Type == string(kind) && int(cal.TotalWeeks)-record.ResolvedWeek < 52 {
				return true
			}
		}
		return false
	}

	if !active(situation.SitGovInvestigation) && w.InsiderTradingRisk >= 35 && prng.Chance(float64(w.InsiderTradingRisk)/1200) {
		exposure := w.InsiderTradingRisk
		w.InsiderTradingRisk = 12
		openCrisis(w, cal, &situation.Situation{
			Type: situation.SitGovInvestigation, Title: "Regulador Cruza Operações com Informação Privilegiada", Category: "Regulação",
			Context:       fmt.Sprintf("Padrões de negociação anteriores a fatos relevantes elevaram a exposição investigativa para %d/100.", exposure),
			KnownInfo:     []string{"Ordens, mensagens e relatórios de inteligência podem ser intimados.", "Cooperação reduz sanções, mas torna a apuração pública."},
			UncertainInfo: []string{"O regulador pode ainda não ter prova da origem da informação (Confiança: 52%)."},
			Options: []situation.SituationOption{
				{ID: "insider_cooperate", Label: "Cooperar e criar barreira de informação ($14M)", Description: "Entrega registros, afasta envolvidos e reforça compliance.", MinCash: 14_000_000, RiskPct: 12, Effects: situation.SituationOptionEffects{Cost: 14_000_000, PublicTrustDelta: 2, BoardApprovalDelta: -4, CounterIntelGain: 8}, NarrativeOutcome: "A cooperação limitou a sanção e institucionalizou controles de informação."},
				{ID: "insider_contest", Label: "Contestar nexo e preservar sigilo ($6M)", Description: "Aciona defesa agressiva e assume risco de obstrução.", MinCash: 6_000_000, RiskPct: 55, RiskConsequence: "Uma trilha documental completa ampliaria multas e dano reputacional.", Effects: situation.SituationOptionEffects{Cost: 6_000_000, BoardApprovalDelta: 2}, NarrativeOutcome: "A companhia contestou a interpretação do regulador e manteve seus registros sob sigilo."},
			},
		})
		return
	}

	securityRisk := float64(100-corp.SecurityRating) / 4500
	if !active(situation.SitDataBreach) && corp.SecurityRating < 78 && prng.Chance(securityRisk) {
		openCrisis(w, cal, &situation.Situation{Type: situation.SitDataBreach, Title: "Dados de Clientes Aparecem em Fórum Clandestino", Category: "Cibercrise", Context: "A equipe de segurança confirmou exfiltração parcial. A extensão do vazamento e a identidade do invasor ainda são incertas.", KnownInfo: []string{fmt.Sprintf("Segurança corporativa: %d/100.", corp.SecurityRating), "A notificação pública pode preservar credibilidade, mas aciona reguladores."}, UncertainInfo: []string{"O invasor pode manter acesso persistente (Confiança: 55%)."}, Options: []situation.SituationOption{{ID: "breach_disclose", Label: "Notificar, indenizar e reconstruir sistemas ($12M)", Description: "Resposta transparente e forense completa.", MinCash: 12_000_000, RiskPct: 8, Effects: situation.SituationOptionEffects{Cost: 12_000_000, CounterIntelGain: 14, PublicTrustDelta: 4}, NarrativeOutcome: "A resposta rápida conteve o acesso e transformou transparência em confiança."}, {ID: "breach_quiet", Label: "Conter silenciosamente ($3M)", Description: "Evita manchetes agora, assumindo risco de descoberta posterior.", MinCash: 3_000_000, RiskPct: 48, RiskConsequence: "A imprensa pode revelar a omissão.", Effects: situation.SituationOptionEffects{Cost: 3_000_000, CounterIntelGain: 5}, NarrativeOutcome: "A operação foi isolada sem comunicação pública imediata."}}})
		return
	}

	debtRatio := float64(corp.TotalDebt) / float64(maxInt64(corp.FundamentalValue, 1))
	if !active(situation.SitAccountingFraud) && corp.IsPubliclyTraded && (corp.QuarterNetIncome < 0 || debtRatio > 0.65) && prng.Chance(0.004+debtRatio*0.006) {
		openCrisis(w, cal, &situation.Situation{Type: situation.SitAccountingFraud, Title: "Auditor Questiona Reconhecimento de Receitas", Category: "Governança", Context: "Divergências entre contratos, recebíveis e resultados levaram o auditor independente a exigir documentação adicional.", KnownInfo: []string{"Uma republicação pode violar covenants de dívida.", "O CFO e o comitê de auditoria discordam sobre materialidade."}, UncertainInfo: []string{"Uma denúncia interna pode chegar ao regulador (Confiança: 40%)."}, Options: []situation.SituationOption{{ID: "fraud_restate", Label: "Republicar balanços e cooperar ($8M)", Description: "Assume a perda e protege a licença social da companhia.", RiskPct: 12, Effects: situation.SituationOptionEffects{Cost: 8_000_000, PublicTrustDelta: 3, BoardApprovalDelta: -3, MarginDelta: -0.01}, NarrativeOutcome: "A republicação expôs perdas, mas preservou a companhia de acusações de obstrução."}, {ID: "fraud_pressure", Label: "Pressionar auditor e sustentar números ($4M)", Description: "Defende o resultado e aposta contra uma investigação.", RiskPct: 58, RiskConsequence: "Fraude comprovada provocaria queda de confiança e ação regulatória.", Effects: situation.SituationOptionEffects{Cost: 4_000_000, BoardApprovalDelta: 3}, NarrativeOutcome: "A administração manteve sua interpretação contábil sob contestação."}}})
		return
	}

	for _, div := range corp.Divisions {
		if !active(situation.SitProductRecall) && div.QualityRating < 68 && prng.Chance(float64(70-int(div.QualityRating))/1800) {
			openCrisis(w, cal, &situation.Situation{Type: situation.SitProductRecall, Title: "Falhas em Campo Exigem Decisão de Recall", Category: "Operações", Context: fmt.Sprintf("Clientes da divisão %s relataram falhas acima dos limites contratuais.", div.Name), KnownInfo: []string{fmt.Sprintf("Qualidade atual: %.0f/100.", div.QualityRating), "Continuar vendendo amplia a responsabilidade jurídica."}, UncertainInfo: []string{"O defeito pode estar limitado a um lote (Confiança: 62%)."}, Options: []situation.SituationOption{{ID: "recall_full", Label: "Recall preventivo integral ($15M)", Description: "Retira lotes, substitui unidades e preserva relações.", RiskPct: 5, Effects: situation.SituationOptionEffects{Cost: 15_000_000, PublicTrustDelta: 5, MarginDelta: -0.02}, NarrativeOutcome: "O recall conteve o defeito antes de acidentes graves."}, {ID: "recall_limited", Label: "Recall somente do lote confirmado ($5M)", Description: "Reduz custo assumindo risco residual.", RiskPct: 38, Effects: situation.SituationOptionEffects{Cost: 5_000_000, PublicTrustDelta: -2}, NarrativeOutcome: "A retirada limitada preservou caixa, mas manteve dúvidas sobre outros lotes."}}})
			return
		}
		if !active(situation.SitSupplierCollapse) && div.SupplyRisk > 25 && prng.Chance(div.SupplyRisk/2800) {
			openCrisis(w, cal, &situation.Situation{Type: situation.SitSupplierCollapse, Title: "Fornecedor Crítico Suspende Entregas", Category: "Cadeia de Suprimentos", Context: fmt.Sprintf("A filial %s está operando a %.0f%% após quebra de um elo logístico.", div.Name, div.CapacityUtilization), KnownInfo: []string{"Estoque disponível é insuficiente para manter produção normal.", "Fornecedores alternativos exigem prêmio spot."}, UncertainInfo: []string{"A recuperação do fornecedor pode levar de 4 a 16 semanas."}, Options: []situation.SituationOption{{ID: "supply_spot", Label: "Comprar estoque emergencial no mercado spot ($10M)", Description: "Protege entregas e aceita custo extraordinário.", RiskPct: 12, Effects: situation.SituationOptionEffects{Cost: 10_000_000, MarginDelta: -0.01, BoardApprovalDelta: 3}, NarrativeOutcome: "Compras emergenciais mantiveram as linhas críticas em funcionamento."}, {ID: "supply_ration", Label: "Racionar produção e preservar caixa", Description: "Prioriza contratos de maior margem.", RiskPct: 30, Effects: situation.SituationOptionEffects{BoardApprovalDelta: -2, MarginDelta: 0.01}, NarrativeOutcome: "A produção foi concentrada nos clientes estratégicos enquanto os estoques eram reconstruídos."}}})
			return
		}
	}

	if !active(situation.SitLaborStrike) && corp.CalculateTotalEmployees() > 1000 && prng.Chance(0.0025) {
		openCrisis(w, cal, &situation.Situation{Type: situation.SitLaborStrike, Title: "Paralisação Coordenada Atinge Plantas do Grupo", Category: "Trabalho", Context: "Sindicatos exigem participação nos ganhos de produtividade e garantias contra automação.", KnownInfo: []string{fmt.Sprintf("Força de trabalho: %d pessoas.", corp.CalculateTotalEmployees()), "Uma greve longa destrói estoque e contratos."}, UncertainInfo: []string{"Uma ala sindical aceitaria acordo de longo prazo (Confiança: 70%)."}, Options: []situation.SituationOption{{ID: "strike_agree", Label: "Acordo plurianual e bônus ($18M)", Description: "Compra estabilidade com participação dos trabalhadores.", RiskPct: 8, Effects: situation.SituationOptionEffects{Cost: 18_000_000, PublicTrustDelta: 5, MarginDelta: -0.015}, NarrativeOutcome: "O acordo encerrou a paralisação e criou previsibilidade operacional."}, {ID: "strike_resist", Label: "Resistir e contratar contingência ($7M)", Description: "Protege autoridade gerencial, mas amplia conflito.", RiskPct: 45, Effects: situation.SituationOptionEffects{Cost: 7_000_000, PublicTrustDelta: -6, BoardApprovalDelta: -2}, NarrativeOutcome: "Equipes temporárias reduziram a perda de produção enquanto o conflito continuava."}}})
		return
	}

	if !active(situation.SitLiquidityRun) && debtRatio > 0.55 && corp.Cash < corp.TotalDebt/12 && prng.Chance(0.006+debtRatio*0.006) {
		openCrisis(w, cal, &situation.Situation{Type: situation.SitLiquidityRun, Title: "Credores Exigem Garantias e Antecipação de Caixa", Category: "Finanças", Context: "A deterioração de liquidez levou bancos e fornecedores a reduzir prazos simultaneamente.", KnownInfo: []string{fmt.Sprintf("Dívida/valor fundamental: %.0f%%.", debtRatio*100), "Venda apressada de ativos cristaliza perdas."}, UncertainInfo: []string{"O banco central pode estabilizar funding em poucas semanas (Confiança: 45%)."}, Options: []situation.SituationOption{{ID: "run_raise", Label: "Linha emergencial garantida ($5M de taxas)", Description: "Obtém liquidez cara e ganha tempo.", RiskPct: 18, Effects: situation.SituationOptionEffects{Cost: 5_000_000, CashGain: 40_000_000, DebtDelta: 40_000_000, BoardApprovalDelta: -3}, NarrativeOutcome: "A linha emergencial interrompeu a corrida, elevando a dívida futura."}, {ID: "run_sell", Label: "Liquidar carteira e reduzir operações", Description: "Preserva solvência sem nova dívida.", RiskPct: 28, Effects: situation.SituationOptionEffects{CashGain: 20_000_000, MarginDelta: -0.03, PublicTrustDelta: -3}, NarrativeOutcome: "A venda de ativos restaurou liquidez ao custo de capacidade e crescimento."}}})
	}
}

func openCrisis(w *domain.World, cal *calendar.Date, crisis *situation.Situation) {
	crisis.ID = fmt.Sprintf("procedural_%d_%s", cal.TotalWeeks, crisis.Type)
	crisis.Stage, crisis.MaxStages = 1, 1
	crisis.CreatedWeek = int(cal.TotalWeeks)
	crisis.DeadlineWeeks = 3
	w.ActiveSituations[crisis.ID] = crisis
	w.PendingSituation = crisis
}

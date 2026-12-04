package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
	"sort"
)

func fmtMoney(amount int64) string {
	if amount >= 1000000000 || amount <= -1000000000 {
		return fmt.Sprintf("$%.2fB", float64(amount)/1000000000.0)
	}
	if amount >= 1000000 || amount <= -1000000 {
		return fmt.Sprintf("$%.2fM", float64(amount)/1000000.0)
	}
	if amount >= 1000 || amount <= -1000 {
		return fmt.Sprintf("$%.1fK", float64(amount)/1000.0)
	}
	return fmt.Sprintf("$%d", amount)
}

// CheckAndGenerateSituations monitors systemic triggers and instantiates multi-turn situations.
func CheckAndGenerateSituations(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()
	if player == nil || playerCorp == nil {
		return
	}

	// Limit active concurrent situations to avoid overwhelming the player
	if len(w.ActiveSituations) >= 3 {
		return
	}

	// Helper to check if situation type is already active
	isTypeActive := func(t situation.SituationType) bool {
		for _, s := range w.ActiveSituations {
			if s.Type == t {
				return true
			}
		}
		return false
	}

	// Sorted list of rival corps for determinism
	rivalIDs := make([]string, 0)
	for id, c := range w.Corporations {
		if id != playerCorp.ID && !c.IsBankrupt {
			rivalIDs = append(rivalIDs, id)
		}
	}
	sort.Strings(rivalIDs)

	turn := int(cal.TotalWeeks)
	lore := scenarioLoreFor(w)

	// --- 1. Startup Buyout Opportunity (Turn 3-12 or periodic) ---
	if (turn == 3 || (turn >= 12 && prng.Chance(0.012))) && !isTypeActive(situation.SitStartupOpportunity) &&
		DirectorAllowsSituation(w, cal, situation.SitStartupOpportunity, turn == 3) {
		startupName := lore.StartupName
		techName := lore.StartupTech
		startupCost := lore.StartupCost
		if startupCost <= 0 {
			startupCost = 15_000_000
		}
		minorityCost := lore.StartupValuation / 5
		if minorityCost < 250_000 {
			minorityCost = 250_000
		}
		sitID := fmt.Sprintf("sit_startup_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitStartupOpportunity,
			Title:         fmt.Sprintf("Oportunidade: Aquisição da Startup %s", startupName),
			Category:      "Oportunidade",
			Stage:         1,
			MaxStages:     1,
			CreatedWeek:   turn,
			DeadlineWeeks: 4,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{PersonName: lore.StartupFounder, RoleTitle: "Fundadora & Pesquisadora-Chefe", Stance: "Buscando Capital"},
				{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Investidor Potencial", Stance: "Avaliador"},
			},
			Context: fmt.Sprintf("A startup acadêmica %s patenteou uma promissora '%s'. Concorrentes já começaram a sondar a empresa, mas a fundadora deu preferência ao seu grupo.", startupName, techName),
			KnownInfo: []string{
				fmt.Sprintf("Valuation da rodada: %s por 80%% do controle societário.", fmtMoney(lore.StartupValuation)),
				"A tecnologia concede +12 em P&D e eleva a qualidade fabril.",
				"Se você recusar, concorrentes tentarão adquirir a tecnologia em até 4 semanas.",
			},
			UncertainInfo: []string{
				"A fundadora pode trazer patentes adicionais ainda em segredo (Confiança: 70%).",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_buyout_controlling",
					Label:            fmt.Sprintf("Aquisição Integral: Comprar 80%% da Startup (%s)", fmtMoney(startupCost)),
					Description:      "Incorpora o laboratório e as patentes como uma nova divisão controlável da sua corporação.",
					MinCash:          startupCost,
					RiskPct:          10,
					Effects:          situation.SituationOptionEffects{Cost: startupCost, TechBonus: 12, MarginDelta: 0.03, BoardApprovalDelta: 5, StartupName: startupName, StartupFounder: lore.StartupFounder, StartupSector: lore.StartupSector, StartupCapacity: lore.StartupCapacity},
					NarrativeOutcome: fmt.Sprintf("A equipe da %s foi incorporada ao seu conglomerado como divisão operacional.", startupName),
				},
				{
					ID:               "opt_angel_investment",
					Label:            fmt.Sprintf("Aporte Minoritário de Apoio: Investir %s (20%%)", fmtMoney(minorityCost)),
					Description:      "Garante participação nos lucros futuros e direitos de preferência sem assumir custos operacionais.",
					MinCash:          minorityCost,
					RiskPct:          25,
					Effects:          situation.SituationOptionEffects{Cost: minorityCost, TechBonus: 5, BoardApprovalDelta: 2},
					NarrativeOutcome: "Seu aporte minoritário garantiu royalties e transferência de tecnologia sem onerar o fluxo de caixa.",
				},
				{
					ID:               "opt_pass_startup",
					Label:            "Declinar Oportunidade (Não Investir)",
					Description:      "Preserva reservas de caixa. A startup buscará capital com seus rivais de mercado.",
					RiskPct:          60,
					Effects:          situation.SituationOptionEffects{TriggerSituationType: "rival_acquired_startup"},
					NarrativeOutcome: fmt.Sprintf("Você declinou a proposta. %s buscou capital com outros investidores.", lore.StartupFounder),
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 1b. Scenario-specific signature dilemma ---
	if lore.Signature != nil && turn >= 5 && !hasResolvedType(w, lore.Signature.Type) &&
		!isTypeActive(lore.Signature.Type) && !isTypeActive(situation.SitStartupOpportunity) &&
		DirectorAllowsSituation(w, cal, lore.Signature.Type, true) {
		signature := *lore.Signature
		signature.ID = fmt.Sprintf("sit_signature_%s_%d", w.ScenarioID, turn)
		signature.CreatedWeek = turn
		signature.Stage = 1
		signature.MaxStages = 1
		signature.WeeksElapsed = 0
		if signature.DeadlineWeeks <= 0 {
			signature.DeadlineWeeks = 5
		}
		w.ActiveSituations[signature.ID] = &signature
		w.PendingSituation = &signature
		return
	}

	// --- 2. Executive Power Struggle / Dispute (Turn 8 or periodic) ---
	if (turn == 8 || (turn >= 20 && prng.Chance(0.01))) && !isTypeActive(situation.SitExecutiveDispute) && len(rivalIDs) > 0 &&
		DirectorAllowsSituation(w, cal, situation.SitExecutiveDispute, turn == 8) {
		cfoName := "o Diretor Financeiro"
		if cfo := w.People[playerCorp.CFO_ID]; cfo != nil && cfo.IsAlive {
			cfoName = cfo.FullName()
		}
		sitID := fmt.Sprintf("sit_exec_dispute_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitExecutiveDispute,
			Title:         fmt.Sprintf("Disputa Interna: O Diretor Financeiro %s Exige Maior Poder", cfoName),
			Category:      "Corporativo",
			Stage:         1,
			MaxStages:     2,
			CreatedWeek:   turn,
			DeadlineWeeks: 4,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{PersonName: cfoName, RoleTitle: "Diretor Financeiro (CFO)", Stance: "Ambicioso / Conspiratório"},
				{PersonID: player.ID, PersonName: player.FullName(), RoleTitle: "Fundador & CEO", Stance: "Liderança"},
			},
			Context: fmt.Sprintf("Seu CFO, %s, articulou apoio reservado com conselheiros independentes e exige a criação de uma vice-presidência executiva com assento no Conselho e bônus de ações.", cfoName),
			KnownInfo: []string{
				"Ele possui forte rede com fundos de investimento institucionais.",
				"Caso seja demitido com desdém, buscará ingressar imediatamente em uma concorrente rival.",
			},
			UncertainInfo: []string{
				"Há rumores de que um concorrente já ofereceu o cargo de CEO a ele caso ele rompa com você.",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_appease_cfo",
					Label:            "Acomodar Demandas: Conceder Vice-Presidência e Ações ($5M)",
					Description:      "Atende parcialmente os pleitos, preservando a estabilidade e apoio dos investidores.",
					MinCash:          5000000,
					RiskPct:          15,
					Effects:          situation.SituationOptionEffects{Cost: 5000000, BoardApprovalDelta: 8, TargetTrustDelta: 20, TriggerMemoryType: string(person.MemoryPromoted)},
					NarrativeOutcome: fmt.Sprintf("%s agradeceu a confiança e consolidou as relações institucionais com os bancos parceiros.", cfoName),
				},
				{
					ID:               "opt_dismiss_cfo",
					Label:            "Demitir Sumariamente por Insubordinação (Custo Rescisório: $8M)",
					Description:      "Expulsa o executivo imediatamente para demonstrar controle absoluto, mas cria um inimigo declarado.",
					MinCash:          8000000,
					RiskPct:          40,
					Effects:          situation.SituationOptionEffects{Cost: 8000000, BoardApprovalDelta: -10, TargetRivalryDelta: 50, TriggerMemoryType: string(person.MemoryFired)},
					NarrativeOutcome: fmt.Sprintf("%s foi escoltado para fora da sede. Ele jurou vingança contra o seu império e prometeu usar seu conhecimento do negócio contra você.", cfoName),
				},
				{
					ID:               "opt_investigate_cfo",
					Label:            "Contraespionagem: Auditar Comunicações & Neutralizar Influência",
					Description:      "Usa o departamento de inteligência para coletar dossiês comprometedores sobre ele.",
					MinCounterIntel:  50,
					RiskPct:          20,
					Effects:          situation.SituationOptionEffects{BoardApprovalDelta: 5, CounterIntelGain: 5, TargetTrustDelta: -15, TriggerMemoryType: string(person.MemoryHumiliated)},
					NarrativeOutcome: "Seus agentes levantaram irregularidades financeiras. Enquadrado a portas fechadas, o executivo recuou de suas exigências e se submeteu à sua autoridade.",
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 3. Government Anti-Trust / Regulatory Investigation ---
	if (playerCorp.Valuation > 100000000 || playerCorp.GovAccess < 45) && turn >= 24 && prng.Chance(0.035) &&
		!isTypeActive(situation.SitGovInvestigation) && DirectorAllowsSituation(w, cal, situation.SitGovInvestigation, false) {
		sitID := fmt.Sprintf("sit_antitrust_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitGovInvestigation,
			Title:         "Inquérito Regulatório: Conselho de Defesa Econômica Abre Investigação",
			Category:      "Político",
			Stage:         1,
			MaxStages:     2,
			CreatedWeek:   turn,
			DeadlineWeeks: 6,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{PersonName: "Ministro da Economia & Autoridade Concorrencial", RoleTitle: "Regulador Estatal", Stance: "Fiscalizador Rigoroso"},
				{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Investigado", Stance: "Defesa"},
			},
			Context: "Reguladores do governo abriram procedimento formal para investigar suposta prática predatória de preços e concentração excessiva de mercado em suas filiais.",
			KnownInfo: []string{
				"Abertura de inquérito formal pode resultar em multas de até $30M se não administrado.",
				"Apoio político em alta (>70) ou forte atuação de lobbying pode arquivar o processo.",
			},
			UncertainInfo: []string{
				"Suspeita-se que um grupo concorrente financiou dossiês para induzir o Ministério a agir.",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_hire_lobbyists",
					Label:            "Mobilizar Assessoria Jurídica de Elite & Lobbying ($12M)",
					Description:      "Contrata bancas de advocacia de ponta e dialoga com relatores parlamentares para arquivar o caso.",
					MinCash:          12000000,
					RiskPct:          15,
					Effects:          situation.SituationOptionEffects{Cost: 12000000, GovAccessDelta: 10, PublicTrustDelta: 5},
					NarrativeOutcome: "O trabalho técnico e político desmontou as acusações. A comissão julgadora arquivou o processo com louvor.",
				},
				{
					ID:               "opt_settle_fine",
					Label:            "Celebrar Termo de Ajustamento de Conduta (TAC) ($6M)",
					Description:      "Aceita pagar compromisso pecuniário menor e compromete-se a publicar relatórios de compliance.",
					MinCash:          6000000,
					RiskPct:          5,
					Effects:          situation.SituationOptionEffects{Cost: 6000000, MarginDelta: -0.01, PublicTrustDelta: 10},
					NarrativeOutcome: "O acordo foi homologado. A empresa encerrou a investigação rapidamente sem escândalos maiores.",
				},
				{
					ID:               "opt_defy_probe",
					Label:            "Contestar Judicialmente e Atacar Reguladores na Imprensa",
					Description:      "Recusa qualquer concessão e trava batalha de relações públicas contra o abuso burocrático.",
					RiskPct:          45,
					RiskConsequence:  "Risco de multa judicial de $25M e perda de acesso a licitações públicas.",
					Effects:          situation.SituationOptionEffects{GovAccessDelta: -15, PublicTrustDelta: -5},
					NarrativeOutcome: "A ofensiva midiática gerou polarização intensa. Os reguladores intensificaram a fiscalização sobre suas contas.",
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 4. Distressed Rival Fire Sale (Turn 20+ when rival is struggling) ---
	if turn >= 24 && prng.Chance(0.03) && !isTypeActive(situation.SitRivalDistress) && len(rivalIDs) > 0 &&
		DirectorAllowsSituation(w, cal, situation.SitRivalDistress, false) {
		targetRival := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		if targetRival != nil && len(targetRival.Divisions) > 0 {
			divTarget := targetRival.Divisions[0]
			priceBase := divTarget.TrailingRevenue
			if priceBase <= 0 {
				priceBase = divTarget.AnnualCapacity
			}
			discountPrice := int64(float64(priceBase) * 0.90)
			if discountPrice < 10000000 {
				discountPrice = 10000000
			}
			// A fire sale must be a plausible, strategic purchase, not a
			// fraction of a multi-billion-dollar conglomerate.
			if playerCorp.Valuation > 0 && discountPrice > playerCorp.Valuation/2 {
				discountPrice = playerCorp.Valuation / 2
			}
			if discountPrice < 10000000 {
				discountPrice = 10000000
			}

			sitID := fmt.Sprintf("sit_distress_%d", turn)
			sit := &situation.Situation{
				ID:            sitID,
				Type:          situation.SitRivalDistress,
				Title:         fmt.Sprintf("Oportunidade M&A: %s em Crise Vende Filial de %s", targetRival.Name, divTarget.SectorID),
				Category:      "Mercado",
				Stage:         1,
				MaxStages:     1,
				CreatedWeek:   turn,
				DeadlineWeeks: 4,
				WeeksElapsed:  0,
				Actors: []situation.SituationActor{
					{CorpID: targetRival.ID, CorpName: targetRival.Name, RoleTitle: "Concorrente em Dificuldade", Stance: "Necessidade de Liquidez"},
					{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Adquirente Potencial", Stance: "Comprador Oportunista"},
				},
				Context: fmt.Sprintf("Afetada por dívidas acumuladas, a %s foi pressionada por credores a alienar sua divisão de '%s' por valor abaixo do custo de reposição.", targetRival.Name, divTarget.Name),
				KnownInfo: []string{
					fmt.Sprintf("Preço de liquidação rápida: %s (Avaliação normal: %s).", fmtMoney(discountPrice), fmtMoney(discountPrice*2)),
					"A aquisição transfere imediatamente a carteira de clientes e receita setorial para seu grupo.",
				},
				UncertainInfo: []string{
					"A fábrica pode requerer modernização de maquinário ($5M) nos próximos 6 meses.",
				},
				Options: []situation.SituationOption{
					{
						ID:               "opt_acquire_distressed_div",
						Label:            fmt.Sprintf("Adquirir Divisão à Vista por %s", fmtMoney(discountPrice)),
						Description:      "Transfere a divisão para seu conglomerado, expandindo imediatamente sua participação de mercado.",
						MinCash:          discountPrice,
						RiskPct:          10,
						Effects:          situation.SituationOptionEffects{Cost: discountPrice, AcquireDivisionID: divTarget.ID, MarginDelta: 0.02, BoardApprovalDelta: 10},
						NarrativeOutcome: fmt.Sprintf("Contrato de transferência assinado! A filial '%s' agora opera sob a bandeira de %s.", divTarget.Name, playerCorp.Name),
					},
					{
						ID:               "opt_debt_takeover",
						Label:            "Comprar Dívida da Rival nos Bancos para Forçar Concessões",
						Description:      "Adquire créditos podres para chantagear o conselho da rival e tomar assento no comitê de credores.",
						MinCash:          discountPrice / 2,
						RiskPct:          30,
						Effects:          situation.SituationOptionEffects{Cost: discountPrice / 2, TargetRivalryDelta: 40, BoardApprovalDelta: 5},
						NarrativeOutcome: "Sua manobra financeira encurralou o conselho da rival, subordinando as decisões deles aos seus interesses.",
					},
					{
						ID:               "opt_pass_distress",
						Label:            "Não Intervir (Deixar Outros Fundos Disputarem os Ativos)",
						Description:      "Preserva recursos em caixa para iniciativas internas.",
						RiskPct:          0,
						NarrativeOutcome: "Você não participou do leilão privado. Outros consórcios internacionais assumiram os ativos.",
					},
				},
			}
			w.ActiveSituations[sitID] = sit
			w.PendingSituation = sit
			return
		}
	}

	// --- 5. Family Dynastic Conflict / Succession Request (Turn 15+ if family active) ---
	if turn >= 20 && prng.Chance(0.03) && playerFam != nil && len(playerFam.MemberIDs) > 1 && !isTypeActive(situation.SitFamilyCrisis) &&
		DirectorAllowsSituation(w, cal, situation.SitFamilyCrisis, false) {
		var relative *person.Person
		for _, mID := range playerFam.MemberIDs {
			if mID != player.ID {
				if cand, ok := w.People[mID]; ok && cand.IsAlive {
					relative = cand
					break
				}
			}
		}

		if relative != nil {
			sitID := fmt.Sprintf("sit_fam_crisis_%d", turn)
			sit := &situation.Situation{
				ID:            sitID,
				Type:          situation.SitFamilyCrisis,
				Title:         fmt.Sprintf("Assunto Dinástico: %s Solicita Alocação de Cargo Executivo", relative.FullName()),
				Category:      "Dinastia",
				Stage:         1,
				MaxStages:     1,
				CreatedWeek:   turn,
				DeadlineWeeks: 4,
				WeeksElapsed:  0,
				Actors: []situation.SituationActor{
					{PersonID: relative.ID, PersonName: relative.FullName(), RoleTitle: "Membro da Família", Stance: "Reivindicando Espaço"},
					{PersonID: player.ID, PersonName: player.FullName(), RoleTitle: "Patriarca/Matriarca", Stance: "Decisor"},
				},
				Context: fmt.Sprintf("%s concluiu seus estudos e agora exige ser nomeado diretor executivo de uma subsidiária do conglomerado ou receber $10M do fundo familiar para empreendimento próprio.", relative.FullName()),
				KnownInfo: []string{
					fmt.Sprintf("Atributos de %s: Inteligência %d, Liderança %d, Finanças %d.", relative.FullName(), relative.Attributes.Intelligence, relative.Attributes.Leadership, relative.Attributes.Finance),
					"Recusar terminantemente gerará rancor familiar e abalará o prestígio da Casa.",
				},
				UncertainInfo: []string{
					"Se nomeado para gerência sem qualificação alta, a margem da filial pode oscilar temporariamente.",
				},
				Options: []situation.SituationOption{
					{
						ID:               "opt_grant_division_leadership",
						Label:            "Nomear como Diretor de Subsidiária Corporativa",
						Description:      "Integra o herdeiro no alto escalão da empresa, preparando a próxima geração da dinastia.",
						RiskPct:          15,
						Effects:          situation.SituationOptionEffects{PrestigeDelta: 5, TargetTrustDelta: 30, TriggerMemoryType: string(person.MemoryPromoted)},
						NarrativeOutcome: fmt.Sprintf("%s assumiu funções executivas com entusiasmo, estreitando os laços dinásticos.", relative.FullName()),
					},
					{
						ID:               "opt_seed_venture",
						Label:            "Aportar $10M do Fundo Fiduciário em Venture Independente",
						Description:      "Financia a independência do herdeiro, evitando nepotismo na empresa principal.",
						MinCash:          10000000,
						RiskPct:          20,
						Effects:          situation.SituationOptionEffects{Cost: 10000000, PrestigeDelta: 8, TargetTrustDelta: 20, TriggerMemoryType: string(person.MemoryGifted)},
						NarrativeOutcome: fmt.Sprintf("%s fundou uma nova iniciativa independente sob o patrocínio da Casa %s.", relative.FullName(), playerFam.Surname),
					},
					{
						ID:               "opt_refuse_heir",
						Label:            "Recusar: Exigir que Comece por Baixo na Hierarquia",
						Description:      "Mantém rigor meritocrático estrito. Causa insatisfação imediata ao herdeiro.",
						RiskPct:          35,
						Effects:          situation.SituationOptionEffects{PrestigeDelta: -3, TargetTrustDelta: -35, TargetRivalryDelta: 25, TriggerMemoryType: string(person.MemoryRefused)},
						NarrativeOutcome: fmt.Sprintf("%s deixou o gabinete inconformado com a recusa e procurou aliados fora do círculo familiar.", relative.FullName()),
					},
				},
			}
			w.ActiveSituations[sitID] = sit
			w.PendingSituation = sit
			return
		}
	}

	// --- 6. Rare World Event: Sudden Banking Liquidity Shock (Periodic rare) ---
	if turn >= 30 && prng.Chance(0.006) && !isTypeActive(situation.SitBankingCrisis) &&
		DirectorAllowsSituation(w, cal, situation.SitBankingCrisis, false) {
		sitID := fmt.Sprintf("sit_bank_crisis_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitBankingCrisis,
			Title:         "Crise Financeira Global: Estresse de Liquidez nos Mercados Interbancários",
			Category:      "Raro",
			Stage:         1,
			MaxStages:     2,
			CreatedWeek:   turn,
			DeadlineWeeks: 4,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{PersonName: "Consórcio Bancário Internacional", RoleTitle: "Credores Globais", Stance: "Pânico de Liquidez"},
				{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Tomador de Crédito", Stance: "Defesa de Balanço"},
			},
			Context: "Uma repentina quebra de pagamentos no mercado internacional congelou o crédito interbancário. Os grandes bancos exigem garantias adicionais e estão elevando os spreads de juros.",
			KnownInfo: []string{
				"Empresas muito alavancadas estão quebrando em efeito dominó.",
				"Possuir caixa líquido elevado concede enorme poder de barganha para adquirir concorrentes falidos.",
			},
			UncertainInfo: []string{
				"O Banco Central pode socorrer as instituições em até 8 semanas (Confiança: 65%).",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_fortify_cash",
					Label:            "Postura Defensiva: Cortar Capex e Reter 100% dos Dividendos",
					Description:      "Garante máxima blindagem do caixa até a poeira assentar.",
					RiskPct:          5,
					Effects:          situation.SituationOptionEffects{CashGain: 10000000, BoardApprovalDelta: -5},
					NarrativeOutcome: "A austeridade preservou as reservas do conglomerado enquanto competidores enfrentam insolvência.",
				},
				{
					ID:               "opt_predatory_liquidity",
					Label:            "Ofensiva Agressiva: Oferecer Liquidez a Fornecedores em Troca de Exclusividade ($20M)",
					Description:      "Usa suas reservas para sufocar rivais e capturar cadeias de suprimentos essenciais.",
					MinCash:          20000000,
					RiskPct:          15,
					Effects:          situation.SituationOptionEffects{Cost: 20000000, CapacityBoostPct: 0.06, MarginDelta: 0.04},
					NarrativeOutcome: "Sua intervenção garantiu exclusividade total de matérias-primas, consolidando sua liderança absoluta no setor.",
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 6. Hostile Takeover Crisis (Triggered when rival holds >= 10% in player corp) ---
	var threateningRival *corporation.Corporation
	var rivalStakePct float64
	for _, rID := range rivalIDs {
		if playerCorp.CapTable != nil && playerCorp.CapTable[rID] > 0 {
			pct := playerCorp.GetOwnershipPercentage(rID)
			if pct >= 10.0 {
				threateningRival = w.Corporations[rID]
				rivalStakePct = pct
				break
			}
		}
	}

	if threateningRival != nil && !isTypeActive(situation.SitHostileTakeover) && playerCorp.IsPubliclyTraded &&
		DirectorAllowsSituation(w, cal, situation.SitHostileTakeover, true) {
		sitID := fmt.Sprintf("sit_takeover_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitHostileTakeover,
			Title:         fmt.Sprintf("Ameaça de Aquisição Hostil por %s", threateningRival.Name),
			Category:      "Corporativo",
			Stage:         1,
			MaxStages:     2,
			CreatedWeek:   turn,
			DeadlineWeeks: 4,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{CorpID: threateningRival.ID, CorpName: threateningRival.Name, RoleTitle: "Megacorporação Predadora", Stance: "Hostil"},
				{CorpID: playerCorp.ID, CorpName: playerCorp.Name, RoleTitle: "Empresa Alvo", Stance: "Defensiva"},
				{PersonName: "Consórcio de Minoritários", RoleTitle: "Acionistas Públicos", Stance: "Oscilante"},
			},
			Context: fmt.Sprintf("O conglomerado rival %s acumulou agressivamente %.1f%% das ações votantes de %s em pregões na bolsa e notificou a mesa diretora exigindo assentos estratégicos e reestruturação do comando.", threateningRival.Name, rivalStakePct, playerCorp.Name),
			KnownInfo: []string{
				fmt.Sprintf("O rival detém %.1f%% e está negociando a compra de mais 15%% de fundos institucionais.", rivalStakePct),
				"Se atingirem >50%, convocarão assembleia extraordinária para destituir o fundador do cargo de CEO.",
				"A mesa de negociação exige uma resposta coordenada em até 4 semanas.",
			},
			UncertainInfo: []string{
				"Fundos soberanos estrangeiros podem aceitar atuar como Cavaleiro Branco se ofertadas condições preferenciais (Confiança: 75%).",
				"O CADE / órgãos antitruste podem emitir liminar de bloqueio se houver influência governamental suficiente (Confiança: 80%).",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_poison_pill",
					Label:            "Ativar Plano Poison Pill: Diluição Defensiva do Atacante ($12M)",
					Description:      "Emite lote maciço de ações com 50% de desconto para todos os acionistas exceto o atacante, diluindo sua fatia pela metade.",
					MinCash:          12000000,
					RiskPct:          10,
					Effects:          situation.SituationOptionEffects{Cost: 12000000, DiluteRivalPct: 0.50, TargetCorpID: playerCorp.ID, StockTransferFrom: threateningRival.ID, BoardApprovalDelta: 10},
					NarrativeOutcome: fmt.Sprintf("A Poison Pill foi executada com sucesso! A participação de %s foi drasticamente diluída, inviabilizando a tentativa de controle hostil.", threateningRival.Name),
				},
				{
					ID:               "opt_white_knight",
					Label:            "Convidar Cavaleiro Branco (White Knight): Fundo Soberano Aliado",
					Description:      "Traz um fundo soberano parceiro para subscrever 20% de novas ações com acordo de votos vinculado à presidência.",
					RiskPct:          15,
					Effects:          situation.SituationOptionEffects{CashGain: 25000000, BoardApprovalDelta: 15, PrestigeDelta: 5},
					NarrativeOutcome: "O Fundo Soberano subscreveu o bloco acionário estratégico, formando uma blindagem impenetrável contra a investida hostil.",
				},
				{
					ID:               "opt_antitrust_defense",
					Label:            "Representação Antitruste & Bloqueio Regulatório Governamental ($10M)",
					Description:      "Utiliza seu acesso político para provocar intervenção imediata da autoridade antitruste, suspendendo as compras do rival.",
					MinCash:          10000000,
					MinGovAccess:     50,
					RiskPct:          10,
					Effects:          situation.SituationOptionEffects{Cost: 10000000, GovAccessDelta: -5, BoardApprovalDelta: 5},
					NarrativeOutcome: fmt.Sprintf("O órgão antitruste acatou a denúncia e emitiu medida cautelar bloqueando a aquisição de novas ações por %s.", threateningRival.Name),
				},
				{
					ID:               "opt_defensive_buyback",
					Label:            "Recompra Defensiva Agressiva de Ações ($25M)",
					Description:      "Usa as reservas da companhia para varrer o float da bolsa, retirando ações disponíveis e blindando a base societária.",
					MinCash:          25000000,
					RiskPct:          5,
					Effects:          situation.SituationOptionEffects{Cost: 25000000, BoardApprovalDelta: 12},
					NarrativeOutcome: "A recompra massiva secou a liquidez no mercado, forçando o rival a recuar da investida predatória.",
				},
				{
					ID:               "opt_golden_parachute",
					Label:            "Golden Parachute: Vender Participação Pessoal com Prêmio de 35%",
					Description:      "Aceita a compra das ações pessoais do fundador pelo rival, embolsando uma fortuna bilionária e cedendo o controle da empresa.",
					RiskPct:          0,
					Effects:          situation.SituationOptionEffects{CashGain: int64(float64(playerCorp.Valuation) * 0.35), OustCEO: true, NewCEO_ID: threateningRival.CEO_ID},
					NarrativeOutcome: fmt.Sprintf("O acordo de Golden Parachute foi assinado. Você transferiu o comando executivo para %s e embolsou um pagamento multibilionário em sua conta pessoal.", threateningRival.Name),
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 7. Board Revolt & Activist Shareholder Threat ---
	founderPct := playerCorp.GetOwnershipPercentage(player.ID)
	avgApproval := 0
	if len(playerCorp.Board) > 0 {
		sum := 0
		for _, m := range playerCorp.Board {
			sum += m.Approval
		}
		avgApproval = sum / len(playerCorp.Board)
	}

	if founderPct < 50.0 && avgApproval < 50 && turn >= 24 && prng.Chance(0.03) && !isTypeActive(situation.SitBoardRevolt) &&
		DirectorAllowsSituation(w, cal, situation.SitBoardRevolt, false) {
		sitID := fmt.Sprintf("sit_board_revolt_%d", turn)
		sit := &situation.Situation{
			ID:            sitID,
			Type:          situation.SitBoardRevolt,
			Title:         "Revolta de Acionistas e Crise de Governança no Conselho",
			Category:      "Corporativo",
			Stage:         1,
			MaxStages:     1,
			CreatedWeek:   turn,
			DeadlineWeeks: 4,
			WeeksElapsed:  0,
			Actors: []situation.SituationActor{
				{PersonName: "Liderança Dissidente dos Conselheiros", RoleTitle: "Bloco de Acionistas Minoritários", Stance: "Exigente"},
				{PersonID: player.ID, PersonName: player.FullName(), RoleTitle: "Presidente Executivo (CEO)", Stance: "Contestado"},
			},
			Context: fmt.Sprintf("Como sua participação direta em %s está em %.1f%% (abaixo da maioria absoluta), um grupo de investidores e diretores dissidentes ameaça votar a destituição da sua liderança caso não haja concessões imediatas.", playerCorp.Name, founderPct),
			KnownInfo: []string{
				fmt.Sprintf("Aprovação média atual da diretoria: %d%%.", avgApproval),
				"Conselheiros exigem aumento de proventos ou assento executivo sob pena de convocarem assembleia de destituição.",
			},
			UncertainInfo: []string{
				"Aporte de bônus extraordinário pode restaurar o alinhamento de ao menos 2 diretores-chave (Confiança: 85%).",
			},
			Options: []situation.SituationOption{
				{
					ID:               "opt_dividend_compromise",
					Label:            "Pactuar Compromisso: Elevar Dividendos para 25% e Distribuir Bônus ($10M)",
					Description:      "Atende à exigência dos acionistas, restaurando a aprovação da diretoria e mantendo o comando inalterado.",
					MinCash:          10000000,
					RiskPct:          5,
					Effects:          situation.SituationOptionEffects{Cost: 10000000, BoardApprovalDelta: 25},
					NarrativeOutcome: "O compromisso de dividendos aplacou a revolta no Conselho. Os diretores confirmaram seu voto de confiança na presidência.",
				},
				{
					ID:               "opt_proxy_fight_campaign",
					Label:            "Lançar Campanha de Procuração (Proxy Fight) nos Meios de Comunicação ($15M)",
					Description:      "Gasta recursos em relações com investidores e imprensa para isolar os dissidentes e derrotar a moção no voto.",
					MinCash:          15000000,
					RiskPct:          20,
					Effects:          situation.SituationOptionEffects{Cost: 15000000, BoardApprovalDelta: 15, PublicTrustDelta: 5},
					NarrativeOutcome: "Sua campanha pública de procuração conquistou o apoio de investidores institucionais, esmagando a rebelião interna.",
				},
				{
					ID:               "opt_buyout_dissident",
					Label:            "Comprar Pessoalmente as Ações do Conselheiro Dissidente ($20M)",
					Description:      "Usa sua fortuna pessoal para adquirir o bloco de ações do líder dissidente, eliminando sua cadeira e aumentando seu controle.",
					MinCash:          20000000,
					RiskPct:          0,
					Effects:          situation.SituationOptionEffects{Cost: 20000000, BoardApprovalDelta: 20},
					NarrativeOutcome: "Você comprou a participação do dissidente, expulsando-o da governança corporativa e aumentando seu controle acionário.",
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 10. Research breakthrough (state-driven: strong tech base) ---
	if turn >= 30 && playerCorp.TechRating >= 60 && prng.Chance(0.015) &&
		DirectorAllowsSituation(w, cal, situation.SitTechBreakthrough, false) {
		sitID := fmt.Sprintf("sit_tech_breakthrough_%d", turn)
		sit := &situation.Situation{
			ID: sitID, Type: situation.SitTechBreakthrough,
			Title:    "Descoberta Disruptiva no Seu Laboratório",
			Category: "Tecnologia", Stage: 1, MaxStages: 1,
			CreatedWeek: turn, DeadlineWeeks: 4,
			Context: "Sua equipe de P&D alcançou um resultado que pode redefinir o padrão do setor. O achado ainda não foi patenteado e três concorrentes já perguntaram sobre rumores.",
			KnownInfo: []string{
				"O avanço pode gerar uma família inteira de produtos proprietários.",
				"Patentear cedo expõe a direção da pesquisa; manter em segredo atrasa a proteção.",
			},
			UncertainInfo: []string{"O resultado pode ser difícil de replicar em escala industrial (Confiança: 60%)."},
			Options: []situation.SituationOption{
				{ID: "opt_tech_patent", Label: "Patentear agressivamente e proteger o segredo ($5M)", Description: "Registra a família de patentes e compartimenta o laboratório.", MinCash: 5_000_000, RiskPct: 10, RiskConsequence: "um examinador encontrou anterioridade e reduziu o escopo da patente.", Effects: situation.SituationOptionEffects{Cost: 5_000_000, TechBonus: 6, BoardApprovalDelta: 4}, NarrativeOutcome: "As patentes foram registradas e o laboratório virou um cofre de propriedade intelectual."},
				{ID: "opt_tech_license", Label: "Licenciar para o mercado e padronizar a tecnologia", Description: "Troca exclusividade por adoção rápida e receita de licenciamento.", RiskPct: 20, RiskConsequence: "o licenciamento commoditizou a tecnologia e comprimiu a margem.", Effects: situation.SituationOptionEffects{CashGain: 20_000_000, TechBonus: 2, GovAccessDelta: 4, MarginDelta: -0.01}, NarrativeOutcome: "O licenciamento transformou o achado em padrão de mercado e receita recorrente."},
				{ID: "opt_tech_sell", Label: "Vender o achado para o maior concorrente ($40M)", Description: "Monetiza agora e evita a corrida tecnológica.", MinCash: 0, RiskPct: 15, RiskConsequence: "o comprador usou a tecnologia para atacar seu mercado principal.", Effects: situation.SituationOptionEffects{CashGain: 40_000_000, TechBonus: -4, PrestigeDelta: -3}, NarrativeOutcome: "A venda capitalizou o laboratório, mas entregou ao rival uma arma que era sua."},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 11. Key talent poaching (rival targets your CTO) ---
	if turn >= 20 && playerCorp.CTO_ID != "" && len(rivalIDs) > 0 && prng.Chance(0.02) &&
		DirectorAllowsSituation(w, cal, situation.SitPoachTalent, false) {
		rival := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		ctoName := "seu Diretor de Tecnologia"
		if cto := w.People[playerCorp.CTO_ID]; cto != nil {
			ctoName = cto.FullName()
		}
		sitID := fmt.Sprintf("sit_poach_%d", turn)
		sit := &situation.Situation{
			ID: sitID, Type: situation.SitPoachTalent,
			Title:    fmt.Sprintf("Guerra de Talentos: %s Corteja %s", rival.Name, ctoName),
			Category: "Executivo", Stage: 1, MaxStages: 1,
			CreatedWeek: turn, DeadlineWeeks: 3,
			Actors: []situation.SituationActor{
				{PersonID: playerCorp.CTO_ID, PersonName: ctoName, RoleTitle: "Diretor de Tecnologia", Stance: "Cortejado"},
				{CorpID: rival.ID, CorpName: rival.Name, RoleTitle: "Predador de talentos", Stance: "Agressivo"},
			},
			Context: fmt.Sprintf("O %s recebeu uma proposta agressiva de %s: duplicação de salário, equity e comando de um novo laboratório. Ele ainda não respondeu.", ctoName, rival.Name),
			KnownInfo: []string{
				"O CTO conhece o roadmap tecnológico dos próximos três anos.",
				"O rival está disposto a pagar acima do mercado para acelerar o próprio programa.",
			},
			UncertainInfo: []string{"Ele pode estar usando a proposta apenas para negociar internamente (Confiança: 55%)."},
			Options: []situation.SituationOption{
				{ID: "opt_poach_match", Label: "Igualar o pacote e dar mais autonomia ($10M)", Description: "Retém o executivo com dinheiro e poder real de decisão.", MinCash: 10_000_000, RiskPct: 10, RiskConsequence: "o pacote criou ciúme entre os outros diretores e gerou pedidos de saída.", Effects: situation.SituationOptionEffects{Cost: 10_000_000, BoardApprovalDelta: 3, TechBonus: 3, TargetTrustDelta: 15}, NarrativeOutcome: "O CTO ficou, com laboratório próprio e orçamento ampliado."},
				{ID: "opt_poach_let_go", Label: "Deixá-lo sair e promover internamente", Description: "Aceita a perda e aposta na próxima geração.", RiskPct: 30, RiskConsequence: "a promoção interna não cobriu a lacuna e o roadmap atrasou.", Effects: situation.SituationOptionEffects{TechBonus: -3, CapacityBoostPct: -0.02, MarginDelta: 0.01}, NarrativeOutcome: "A saída abriu espaço para uma nova liderança e reduziu custos."},
				{ID: "opt_poach_legal", Label: "Acionar a cláusula de não concorrência ($3M)", Description: "Leva a disputa para o judiciário e desgasta o rival.", MinCash: 3_000_000, RiskPct: 35, RiskConsequence: "a cláusula foi considerada abusiva e o tribunal liberou o executivo.", Effects: situation.SituationOptionEffects{Cost: 3_000_000, CounterIntelGain: 4, TargetRivalryDelta: 15}, NarrativeOutcome: "A ação judicial preservou o conhecimento interno e expôs as práticas do rival."},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 12. Regulatory bill (real parliament content) ---
	if turn >= 25 && prng.Chance(0.02) && DirectorAllowsSituation(w, cal, situation.SitRegulatoryBill, false) {
		countryID := playerCorp.CountryID
		var bill *politics.Law
		if parliament := w.Parliaments[countryID]; parliament != nil {
			for i := range parliament.ActiveBills {
				if parliament.ActiveBills[i].MarketBarrierDelta != 0 || parliament.ActiveBills[i].TaxDelta != 0 {
					bill = &parliament.ActiveBills[i]
					break
				}
			}
		}
		if bill != nil {
			sitID := fmt.Sprintf("sit_reg_bill_%d", turn)
			sit := &situation.Situation{
				ID: sitID, Type: situation.SitRegulatoryBill,
				Title:    fmt.Sprintf("Projeto de Lei: %s", bill.Name),
				Category: "Político", Stage: 1, MaxStages: 1,
				CreatedWeek: turn, DeadlineWeeks: 4,
				Context:       fmt.Sprintf("O projeto '%s' entrou em votação. Ele muda barreiras de entrada, tributos e custo laboral do setor. Os dois lados já procuram sua empresa.", bill.Name),
				KnownInfo:     []string{"A proposta tem apoio público moderado e oposição empresarial organizada.", "Sua posição pode decidir a margem da votação."},
				UncertainInfo: []string{"O relator pode aceitar emendas de última hora (Confiança: 60%)."},
				Options: []situation.SituationOption{
					{ID: "opt_bill_support", Label: "Apoiar o projeto e negociar emendas ($8M)", Description: "Financia a articulação e tenta moldar o texto.", MinCash: 8_000_000, RiskPct: 20, RiskConsequence: "as emendas foram rejeitadas e a lei saiu pior que o texto original.", Effects: situation.SituationOptionEffects{Cost: 8_000_000, GovAccessDelta: 6, PublicTrustDelta: -3, MarginDelta: 0.01}, NarrativeOutcome: "As emendas passaram e a lei criou uma barreira favorável à sua escala."},
					{ID: "opt_bill_oppose", Label: "Financiar a oposição ao projeto ($8M)", Description: "Mobiliza associações empresariais contra o texto.", MinCash: 8_000_000, RiskPct: 25, RiskConsequence: "a oposição perdeu a votação e você ficou marcado como bloqueador.", Effects: situation.SituationOptionEffects{Cost: 8_000_000, GovAccessDelta: -2, PublicTrustDelta: 4, MarginDelta: -0.01}, NarrativeOutcome: "O projeto foi derrubado e o setor manteve as regras atuais."},
					{ID: "opt_bill_adapt", Label: "Não se envolver e adaptar a operação ($5M)", Description: "Aceita o resultado e prepara a empresa para qualquer cenário.", MinCash: 5_000_000, RiskPct: 10, RiskConsequence: "a adaptação custou mais que o esperado e a margem sofreu.", Effects: situation.SituationOptionEffects{Cost: 5_000_000, MarginDelta: 0.01, BoardApprovalDelta: 2}, NarrativeOutcome: "A operação se adaptou ao novo marco legal sem entrar na briga política."},
				},
			}
			w.ActiveSituations[sitID] = sit
			w.PendingSituation = sit
			return
		}
	}

	// --- 13. Investigative leak (insider risk becomes a story) ---
	if turn >= 20 && w.InsiderTradingRisk >= 15 && prng.Chance(0.03) &&
		DirectorAllowsSituation(w, cal, situation.SitInvestigativeLeak, false) {
		sitID := fmt.Sprintf("sit_leak_%d", turn)
		sit := &situation.Situation{
			ID: sitID, Type: situation.SitInvestigativeLeak,
			Title:    "Vazamento Investigativo na Imprensa",
			Category: "Inteligência", Stage: 1, MaxStages: 1,
			CreatedWeek: turn, DeadlineWeeks: 3,
			Context:       "Uma jornalista investigativa recebeu documentos internos ligando suas negociações a informações privilegiadas. Ela pediu comentário antes de publicar.",
			KnownInfo:     []string{"O material é verossímil e inclui datas e valores corretos.", "A publicação pode abrir uma investigação regulatória."},
			UncertainInfo: []string{"A fonte pode ser um executivo insatisfeito dentro da empresa (Confiança: 50%)."},
			Options: []situation.SituationOption{
				{ID: "opt_leak_cooperate", Label: "Cooperar e abrir os registros de negociação ($2M)", Description: "Assume o erro e tenta enquadrar a conduta como caso isolado.", MinCash: 2_000_000, RiskPct: 10, RiskConsequence: "os registros revelaram mais operações do que o esperado.", Effects: situation.SituationOptionEffects{Cost: 2_000_000, PublicTrustDelta: 5, RegulatoryRiskDelta: 0.1}, NarrativeOutcome: "A cooperação conteve a investigação e a matéria perdeu força."},
				{ID: "opt_leak_legal", Label: "Ameaçar a jornalista e a redação", Description: "Usa a estrutura jurídica para tentar bloquear a publicação.", RiskPct: 45, RiskConsequence: "a ameaça virou a manchete e o regulador abriu processo.", Effects: situation.SituationOptionEffects{PublicTrustDelta: -5, GovAccessDelta: -3}, NarrativeOutcome: "A pressão jurídica adiou a matéria e comprou tempo para negociar."},
				{ID: "opt_leak_discredit", Label: "Desacreditar a fonte e plantar uma versão alternativa", Description: "Usa a agência de inteligência para mudar a narrativa.", RiskPct: 50, RiskConsequence: "a fonte era real e a contra-narrativa expôs sua agência.", Effects: situation.SituationOptionEffects{IntelRisk: 0, CounterIntelGain: 3, PublicTrustDelta: -3}, NarrativeOutcome: "A narrativa alternativa dividiu a opinião pública e reduziu o dano imediato."},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 14. Bank credit squeeze (leverage becomes a knife) ---
	debtRatio := 0.0
	if playerCorp.Valuation > 0 {
		debtRatio = float64(playerCorp.TotalDebt) / float64(playerCorp.Valuation)
	}
	if turn >= 25 && debtRatio > 0.5 && prng.Chance(0.02) &&
		DirectorAllowsSituation(w, cal, situation.SitBankCreditSqueeze, false) {
		sitID := fmt.Sprintf("sit_credit_squeeze_%d", turn)
		sit := &situation.Situation{
			ID: sitID, Type: situation.SitBankCreditSqueeze,
			Title:    "Corte de Linhas de Crédito",
			Category: "Bancário", Stage: 1, MaxStages: 1,
			CreatedWeek: turn, DeadlineWeeks: 3,
			Context:       fmt.Sprintf("Seu endividamento equivale a %.0f%% do valuation. O comitê de risco do banco principal sinalizou corte de 30%% nas linhas rotativas e revisão de covenants.", debtRatio*100),
			KnownInfo:     []string{"O caixa cobre poucas semanas se as linhas forem cortadas.", "Outros bancos estão mais seletivos com o setor."},
			UncertainInfo: []string{"Um banco secundário pode assumir parte da linha (Confiança: 45%)."},
			Options: []situation.SituationOption{
				{ID: "opt_squeeze_repay", Label: "Amortizar dívida e reduzir alavancagem ($15M)", Description: "Usa caixa para reconquistar confiança do comitê.", MinCash: 15_000_000, RiskPct: 5, RiskConsequence: "a amortização consumiu o colchão e o caixa ficou curto.", Effects: situation.SituationOptionEffects{Cost: 15_000_000, DebtDelta: -15_000_000, BoardApprovalDelta: 3}, NarrativeOutcome: "A amortização reduziu o risco e o banco manteve as linhas."},
				{ID: "opt_squeeze_refinance", Label: "Aceitar covenants mais duros e manter a linha", Description: "Troca liberdade por liquidez.", RiskPct: 25, RiskConsequence: "um covenant foi violado e o banco acelerou o vencimento.", Effects: situation.SituationOptionEffects{MarginDelta: -0.01, BoardApprovalDelta: -2, DebtDelta: 5_000_000}, NarrativeOutcome: "Os covenants apertaram a gestão, mas a liquidez foi preservada."},
				{ID: "opt_squeeze_asset", Label: "Vender um ativo não estratégico ($15M)", Description: "Reduz a exposição vendendo algo que não é o núcleo.", RiskPct: 15, RiskConsequence: "o ativo vendido era mais importante que o previsto.", Effects: situation.SituationOptionEffects{CashGain: 15_000_000, CapacityBoostPct: -0.03, BoardApprovalDelta: 2}, NarrativeOutcome: "A venda aliviou o balanço e afastou o risco de corte."},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 15. Unicorn surge (a rival accelerates) ---
	if turn >= 35 && len(rivalIDs) > 0 && prng.Chance(0.015) &&
		DirectorAllowsSituation(w, cal, situation.SitUnicornSurge, false) {
		target := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		if target != nil && target.Valuation < playerCorp.Valuation {
			sitID := fmt.Sprintf("sit_unicorn_%d", turn)
			sit := &situation.Situation{
				ID: sitID, Type: situation.SitUnicornSurge,
				Title:    fmt.Sprintf("Ascensão Meteórica de %s", target.Name),
				Category: "Mercado", Stage: 1, MaxStages: 1,
				CreatedWeek: turn, DeadlineWeeks: 4,
				Context:       fmt.Sprintf("%s cresceu 70%% em um ano com uma tese agressiva de produto e capital. Agora busca escala e pode se tornar um problema estrutural.", target.Name),
				KnownInfo:     []string{"O crescimento veio de preço agressivo e capital de risco, não de margem.", "A empresa ainda tem governança frágil."},
				UncertainInfo: []string{"O modelo pode ser insustentável (Confiança: 55%)."},
				Options: []situation.SituationOption{
					{ID: "opt_unicorn_stake", Label: "Comprar uma participação estratégica ($25M)", Description: "Entra no capital antes que o preço fique proibitivo.", MinCash: 25_000_000, RiskPct: 25, RiskConsequence: "a rodada seguinte precificou a empresa para baixo e sua posição perdeu valor.", Effects: situation.SituationOptionEffects{Cost: 25_000_000, MALeverageGain: 15, GovAccessDelta: 2}, NarrativeOutcome: "A participação garantiu assento e visão privilegiada da nova ameaça."},
					{ID: "opt_unicorn_partner", Label: "Propor uma parceria comercial e distribuição", Description: "Captura o crescimento deles sem comprar o risco.", RiskPct: 20, RiskConsequence: "a parceria fortaleceu o rival e criou dependência sua.", Effects: situation.SituationOptionEffects{CashGain: 10_000_000, CapacityBoostPct: 0.02}, NarrativeOutcome: "A parceria transformou o unicórnio em canal e não em ameaça."},
					{ID: "opt_unicorn_compete", Label: "Atacar o modelo deles com sua escala ($10M)", Description: "Usa distribuição e caixa para sufocar o crescimento.", MinCash: 10_000_000, RiskPct: 30, RiskConsequence: "o ataque validou o modelo do unicórnio e atraiu ainda mais capital para ele.", Effects: situation.SituationOptionEffects{Cost: 10_000_000, CapacityBoostPct: 0.03, TargetRivalryDelta: 10}, NarrativeOutcome: "A ofensiva conteve o avanço do unicórnio e defendeu sua base."},
				},
			}
			w.ActiveSituations[sitID] = sit
			w.PendingSituation = sit
			return
		}
	}

	// --- 16. Defense tender (state capital meets industry) ---
	if turn >= 30 && playerCorp.TechRating >= 55 && prng.Chance(0.012) &&
		DirectorAllowsSituation(w, cal, situation.SitDefenseTender, false) {
		sitID := fmt.Sprintf("sit_defense_tender_%d", turn)
		sit := &situation.Situation{
			ID: sitID, Type: situation.SitDefenseTender,
			Title:    "Licitação Estratégica de Defesa",
			Category: "Político", Stage: 1, MaxStages: 1,
			CreatedWeek: turn, DeadlineWeeks: 4,
			Context:       "O ministério da Defesa abriu uma licitação plurianual de infraestrutura crítica. O contrato exige tecnologia própria, segurança e acesso político — e o rival está na disputa.",
			KnownInfo:     []string{"O contrato garante receita previsível por cinco anos.", "A comissão valoriza tecnologia nacional e compliance."},
			UncertainInfo: []string{"O rival pode ter infiltrado a comissão (Confiança: 40%)."},
			Options: []situation.SituationOption{
				{ID: "opt_defense_bid", Label: "Disputar o contrato com proposta técnica ($8M)", Description: "Mobiliza engenharia e compliance para vencer por mérito.", MinCash: 8_000_000, RiskPct: 30, RiskConsequence: "a proposta foi desclassificada por detalhe de segurança e o rival levou o contrato.", Effects: situation.SituationOptionEffects{Cost: 8_000_000, ContractRevenueGain: 200_000_000, BoardApprovalDelta: 5}, NarrativeOutcome: "A proposta venceu e garantiu um contrato-âncora de cinco anos."},
				{ID: "opt_defense_consortium", Label: "Formar consórcio com um parceiro local ($5M)", Description: "Divide o risco e amplia o acesso político.", MinCash: 5_000_000, RiskPct: 20, RiskConsequence: "o parceiro absorveu o crédito político e deixou você como fornecedor secundário.", Effects: situation.SituationOptionEffects{Cost: 5_000_000, ContractRevenueGain: 100_000_000, GovAccessDelta: 4}, NarrativeOutcome: "O consórcio garantiu uma fatia relevante do contrato e uma nova rede política."},
				{ID: "opt_defense_pass", Label: "Não disputar e focar no mercado civil", Description: "Evita o custo político e operacional da defesa.", RiskPct: 5, RiskConsequence: "o rival consolidou uma relação estratégica com o Estado.", Effects: situation.SituationOptionEffects{BoardApprovalDelta: 2}, NarrativeOutcome: "A disciplina manteve o foco no mercado civil, enquanto o rival entrava no Estado."},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 17. Rival CEO demise (entity integrity handled by succession) ---
	if turn >= 40 && len(rivalIDs) > 0 && prng.Chance(0.01) &&
		DirectorAllowsSituation(w, cal, situation.SitCEODemise, false) {
		target := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		if target != nil {
			ceoName := "o CEO rival"
			if ceo := w.People[target.CEO_ID]; ceo != nil {
				ceoName = ceo.FullName()
			}
			sitID := fmt.Sprintf("sit_ceo_demise_%d", turn)
			sit := &situation.Situation{
				ID: sitID, Type: situation.SitCEODemise,
				Title:    fmt.Sprintf("Vácuo de Comando em %s", target.Name),
				Category: "Executivo", Stage: 1, MaxStages: 1,
				CreatedWeek: turn, DeadlineWeeks: 3,
				Context:       fmt.Sprintf("%s deixou o comando de %s de forma abrupta. O conselho está dividido e a empresa está sem liderança estável.", ceoName, target.Name),
				KnownInfo:     []string{"Há uma janela de influência antes que o conselho escolha o substituto.", "A empresa está vulnerável a aquisições e poaching."},
				UncertainInfo: []string{"Um executivo interno pode assumir e estabilizar a situação rapidamente (Confiança: 50%)."},
				Options: []situation.SituationOption{
					{ID: "opt_demise_ally", Label: "Articular a indicação de um CEO aliado ($20M)", Description: "Compra influência no conselho rival e instala alguém próximo.", MinCash: 20_000_000, RiskPct: 35, RiskConsequence: "o conselho rejeitou a ingerência e escolheu um CEO hostil.", Effects: situation.SituationOptionEffects{Cost: 20_000_000, GovAccessDelta: 5, MALeverageGain: 15}, NarrativeOutcome: "Seu aliado assumiu o comando e o rival passou a operar em uma frequência mais amigável."},
					{ID: "opt_demise_poach", Label: "Aproveitar o caos para contratar os melhores executivos ($5M)", Description: "Usa a instabilidade para roubar talento.", MinCash: 5_000_000, RiskPct: 20, RiskConsequence: "os executivos usaram sua oferta para negociar internamente e ficaram.", Effects: situation.SituationOptionEffects{Cost: 5_000_000, TechBonus: 3, CounterIntelGain: 3}, NarrativeOutcome: "A janela de caos rendeu contratações que reforçaram seu time."},
					{ID: "opt_demise_watch", Label: "Observar e esperar a poeira assentar", Description: "Evita se expor e mantém opções abertas.", RiskPct: 5, RiskConsequence: "o rival se reorganizou rapidamente e ficou mais forte.", Effects: situation.SituationOptionEffects{BoardApprovalDelta: 2}, NarrativeOutcome: "Você preservou capital e evitou se comprometer com um conselho instável."},
				},
			}
			w.ActiveSituations[sitID] = sit
			w.PendingSituation = sit
			return
		}
	}
}

// ProcessActiveSituations advances turn counters on ongoing situations and checks resolutions.
func ProcessActiveSituations(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	sitKeys := make([]string, 0, len(w.ActiveSituations))
	for k := range w.ActiveSituations {
		sitKeys = append(sitKeys, k)
	}
	sort.Strings(sitKeys)

	for _, k := range sitKeys {
		sit := w.ActiveSituations[k]
		if sit == nil {
			continue
		}

		if sit.IsResolved {
			w.ResolvedSituations = append(w.ResolvedSituations, sit)
			delete(w.ActiveSituations, k)
			continue
		}

		// Advance elapsed weeks
		expired := sit.ProgressAdvances()

		// A deadline breach escalates a multi-stage arc instead of silently
		// ending it. Only the final stage expires with a real penalty.
		if expired && sit.SelectedOptionID == "" {
			if escalateSituation(w, cal, sit) {
				w.Archive.AddNews(cal.String(), "Situações",
					fmt.Sprintf("Escalada de Crise: %s", sit.Title),
					fmt.Sprintf("A situação avançou para a etapa %d de %d.", sit.Stage, sit.MaxStages), "Gazeta Estratégica")
				continue
			}
			sit.IsResolved = true
			if sit.Type == situation.SitEmbezzlementAudit {
				resolveEmbezzlementExpiry(w, cal, sit)
			} else {
				expiryPenalty(w, sit)
			}
			w.ResolvedSituations = append(w.ResolvedSituations, sit)
			delete(w.ActiveSituations, k)
			RecordSituation(w, int(cal.TotalWeeks), sit, "", true)
			if sit.ArcID != "" {
				AdvanceArc(w, cal, content, sit, "expired")
			}
			if len(w.ResolvedSituations) > 40 {
				w.ResolvedSituations = w.ResolvedSituations[len(w.ResolvedSituations)-40:]
			}

			w.Archive.AddNews(cal.String(), "Situações",
				fmt.Sprintf("Conclusão de Situação Crítica: %s", sit.Title),
				sit.ResolutionSummary, "Gazeta Estratégica")
		}
	}
}

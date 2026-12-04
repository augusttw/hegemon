package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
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
	if (turn == 3 || (turn%48 == 16 && prng.Chance(0.40))) && !isTypeActive(situation.SitStartupOpportunity) {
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
					Effects:          situation.SituationOptionEffects{Cost: startupCost, TechBonus: 12, MarginDelta: 0.03, BoardApprovalDelta: 5, StartupName: startupName, StartupSector: lore.StartupSector, StartupCapacity: lore.StartupCapacity},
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
		!isTypeActive(lore.Signature.Type) && !isTypeActive(situation.SitStartupOpportunity) && w.PendingSituation == nil {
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
	if (turn == 8 || (turn%52 == 24 && prng.Chance(0.35))) && !isTypeActive(situation.SitExecutiveDispute) && len(rivalIDs) > 0 {
		cfoName := "Marcus Vance-Sterling"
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
				"Marcus possui forte rede com fundos de investimento institucionais.",
				"Caso seja demitido com desdém, ele buscará ingressar imediatamente em uma concorrente rival.",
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
					NarrativeOutcome: "Seus agentes levantaram irregularidades financeiras de Marcus. Enquadrado a portas fechadas, o CFO recuou de suas exigências e se submeteu à sua autoridade.",
				},
			},
		}
		w.ActiveSituations[sitID] = sit
		w.PendingSituation = sit
		return
	}

	// --- 3. Government Anti-Trust / Regulatory Investigation ---
	if (playerCorp.Valuation > 100000000 || playerCorp.GovAccess < 45) && turn%36 == 12 && !isTypeActive(situation.SitGovInvestigation) {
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
	if turn >= 20 && turn%40 == 0 && !isTypeActive(situation.SitRivalDistress) && len(rivalIDs) > 0 {
		targetRival := w.Corporations[rivalIDs[prng.Intn(len(rivalIDs))]]
		if targetRival != nil && len(targetRival.Divisions) > 0 {
			divTarget := targetRival.Divisions[0]
			discountPrice := int64(float64(targetRival.Valuation) * 0.20)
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
	if turn >= 15 && turn%44 == 20 && playerFam != nil && len(playerFam.MemberIDs) > 1 && !isTypeActive(situation.SitFamilyCrisis) {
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
	if turn >= 30 && turn%75 == 45 && prng.Chance(0.25) && !isTypeActive(situation.SitBankingCrisis) {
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
					Effects:          situation.SituationOptionEffects{Cost: 20000000, MarketShareDelta: 5.0, MarginDelta: 0.04},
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

	if threateningRival != nil && !isTypeActive(situation.SitHostileTakeover) && playerCorp.IsPubliclyTraded {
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

	if founderPct < 50.0 && avgApproval < 50 && turn >= 24 && turn%36 == 18 && !isTypeActive(situation.SitBoardRevolt) {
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
}

// ProcessActiveSituations advances turn counters on ongoing situations and checks resolutions.
func ProcessActiveSituations(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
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

		// If player did not choose and time expired, auto-escalate with default consequence
		if expired && sit.SelectedOptionID == "" {
			sit.IsResolved = true
			sit.ResolutionSummary = "O prazo da situação expirou sem decisão deliberada, resultando em consequências autônomas de mercado."
			w.ResolvedSituations = append(w.ResolvedSituations, sit)
			delete(w.ActiveSituations, k)

			w.Archive.AddNews(cal.String(), "Situações",
				fmt.Sprintf("Conclusão de Situação Crítica: %s", sit.Title),
				sit.ResolutionSummary, "Gazeta Estratégica")
		}
	}
}

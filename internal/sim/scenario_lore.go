package sim

import (
	"hegemon/internal/domain"
	"hegemon/internal/domain/situation"
)

// scenarioLore gives each campaign its own named startup, founder and opening
// dilemma. The generic engine still supplies systemic crises, but the first
// memorable choices are authored per scenario instead of copy-pasted.
type scenarioLore struct {
	StartupName      string
	StartupTech      string
	StartupFounder   string
	StartupSector    string
	StartupValuation int64
	StartupCapacity  int64
	StartupCost      int64
	Signature        *situation.Situation
}

func scenarioLoreFor(w *domain.World) scenarioLore {
	pcID := ""
	if w != nil {
		pcID = w.PlayerCorpID
	}
	switch {
	case w != nil && w.ScenarioID == "scenario_garage_startup":
		return scenarioLore{
			StartupName:      "Lumen Garage Labs",
			StartupTech:      "Compressão Neural em Edge",
			StartupFounder:   "Rafael Kim",
			StartupSector:    "ai",
			StartupValuation: 2_000_000,
			StartupCapacity:  6_000_000,
			StartupCost:      1_600_000,
			Signature: &situation.Situation{
				Type:          situation.SitGarageRunway,
				Title:         "Runway de Oito Semanas",
				Category:      "Sobrevivência",
				DeadlineWeeks: 4,
				Actors: []situation.SituationActor{
					{PersonName: "Marina Kade", RoleTitle: "Investidora-anjo", Stance: "Exigente"},
					{PersonName: "Rafael Kim", RoleTitle: "Cofundador & Engenheiro-Chefe", Stance: "Leal"},
				},
				Context: "O caixa cobre apenas oito semanas de folha. Um cliente enterprise oferece um contrato de serviços que paga as contas, mas desvia a equipe do produto. Marina Kade condiciona um cheque-ponte a metas agressivas.",
				KnownInfo: []string{
					"O contrato de serviços vale $600K e cobre seis meses de operação.",
					"A versão 1.0 do produto está a três meses de distância.",
					"Rafael Kim ameaça sair se a empresa virar uma consultoria.",
				},
				UncertainInfo: []string{"Marina pode dobrar o cheque se o contrato for assinado (Confiança: 55%)."},
				Options: []situation.SituationOption{
					{ID: "opt_garage_services", Label: "Assinar o contrato de serviços ($600K)", Description: "Caixa imediato, mas a equipe entra em modo consultoria.", RiskPct: 10, Effects: situation.SituationOptionEffects{CashGain: 600_000, MarginDelta: -0.03, BoardApprovalDelta: 5, PublicTrustDelta: -2}, NarrativeOutcome: "O contrato manteve as luzes acesas, mas o roadmap atrasou."},
					{ID: "opt_garage_burn", Label: "Queimar o caixa no produto", Description: "Aposta tudo na versão 1.0 antes do dinheiro acabar.", RiskPct: 40, Effects: situation.SituationOptionEffects{Cost: 60_000, TechBonus: 8, MarginDelta: 0.02}, NarrativeOutcome: "A equipe entregou um protótipo impressionante, mas o runway ficou ainda menor."},
					{ID: "opt_garage_fire_cofounder", Label: "Demitir Rafael e enxugar a folha", Description: "Corta o custo mais alto, mas destrói a confiança do time técnico.", RiskPct: 15, Effects: situation.SituationOptionEffects{CashGain: 80_000, MarginDelta: 0.02, BoardApprovalDelta: -8, PublicTrustDelta: -3}, NarrativeOutcome: "A folha ficou menor; a mágica de engenharia, também."},
				},
			},
		}

	case w != nil && w.ScenarioID == "scenario_fallen_dynasty":
		return scenarioLore{
			StartupName:      "Aethelgard Freight Systems",
			StartupTech:      "Roteamento Autônomo de Carga",
			StartupFounder:   "Klaus Voss",
			StartupSector:    "logistics",
			StartupValuation: 40_000_000,
			StartupCapacity:  30_000_000,
			StartupCost:      18_000_000,
			Signature: &situation.Situation{
				Type:          situation.SitDynastyCovenant,
				Title:         "O Covenant dos Credores",
				Category:      "Dinastia",
				DeadlineWeeks: 5,
				Actors: []situation.SituationActor{
					{PersonName: "Consórcio Vanguard", RoleTitle: "Sindicato de Credores", Stance: "Hostil"},
					{PersonName: "Tia Beatrice", RoleTitle: "Conselheira Familiar", Stance: "Exigente"},
				},
				Context: "$480M em dívida e um covenant violado. O sindicato exige venda de ativos ou capital novo em cinco semanas. A família se divide entre preservar o legado e aceitar a reestruturação.",
				KnownInfo: []string{
					"Vender a divisão histórica de logística pode levantar $90M.",
					"Os bancos aceitam prazo adicional mediante $8M de taxa e garantias.",
					"Um aumento de capital diluiria a família, mas evitaria a execução das garantias.",
				},
				UncertainInfo: []string{"Tia Beatrice pode votar contra qualquer venda do ativo fundador (Confiança: 70%)."},
				Options: []situation.SituationOption{
					{ID: "opt_dynasty_sell", Label: "Vender o ativo histórico de logística", Description: "Caixa alto e alívio imediato, mas a família perde o símbolo do império.", RiskPct: 20, Effects: situation.SituationOptionEffects{CashGain: 90_000_000, DebtDelta: -60_000_000, PrestigeDelta: -8, BoardApprovalDelta: -4}, NarrativeOutcome: "O ativo centenário foi vendido; o balanço respirou, a dinastia sangrou."},
					{ID: "opt_dynasty_renegotiate", Label: "Renegociar prazo com os bancos", Description: "Paga a taxa, oferece garantias e compra tempo para a reestruturação.", RiskPct: 25, Effects: situation.SituationOptionEffects{Cost: 8_000_000, DebtDelta: -20_000_000, MarginDelta: -0.01, BoardApprovalDelta: 4}, NarrativeOutcome: "Os credores concederam prazo adicional em troca de garantias e disciplina."},
					{ID: "opt_dynasty_dilute", Label: "Aumento de capital de emergência", Description: "Capta $80M no mercado, diluindo a família e enfurecendo os patriarcas.", RiskPct: 30, Effects: situation.SituationOptionEffects{CashGain: 80_000_000, PrestigeDelta: -4, PublicTrustDelta: -5, BoardApprovalDelta: -6}, NarrativeOutcome: "O capital chegou, mas a família deixou de ser dona absoluta do próprio destino."},
				},
			},
		}

	case w != nil && w.ScenarioID == "scenario_corporate_prodigy":
		return scenarioLore{
			StartupName:      "Aetheria Synapse Labs",
			StartupTech:      "Arquitetura Neural de Baixa Latência",
			StartupFounder:   "Dra. Elena Rostova",
			StartupSector:    "ai",
			StartupValuation: 18_750_000,
			StartupCapacity:  12_000_000,
			StartupCost:      15_000_000,
			Signature: &situation.Situation{
				Type:          situation.SitProdigyDilution,
				Title:         "O Fundador Quer Diluir Você",
				Category:      "Governança",
				DeadlineWeeks: 4,
				Actors: []situation.SituationActor{
					{PersonName: "Adrian Vale", RoleTitle: "Fundador & CEO", Stance: "Hostil"},
					{PersonName: "Harrison Sterling", RoleTitle: "Conselheiro Independente", Stance: "Neutro"},
				},
				Context: "Adrian Vale propõe uma emissão primária que reduziria sua participação de 28% para perto de 18%. O conselho vê a captação como necessária, mas o fundador quer usar a diluição para consolidar o próprio controle.",
				KnownInfo: []string{
					"Adrian controla 42% e quer emitir novas ações para o mercado.",
					"Comprar 1M de ações dele custaria cerca de $20M e elevaria sua fatia.",
					"Bloquear a emissão sem alternativa pode quebrar o caixa da empresa.",
				},
				UncertainInfo: []string{"Sterling pode apoiar você se a proposta preservar o balanço (Confiança: 60%)."},
				Options: []situation.SituationOption{
					{ID: "opt_prodigy_buy", Label: "Comprar 1M de ações do fundador ($20M)", Description: "Aumenta sua fatia e reduz o poder de Adrian no conselho.", RiskPct: 15, Effects: situation.SituationOptionEffects{Cost: 20_000_000, TargetCorpID: pcID, StockTransferFrom: "person_scenario_founder", StockTransferTo: "player_protagonist", StockTransferShares: 1_000_000, BoardApprovalDelta: 5}, NarrativeOutcome: "Você comprou uma fatia do próprio fundador e chegou mais perto do controle."},
					{ID: "opt_prodigy_accept", Label: "Aceitar a diluição em troca de caixa", Description: "A empresa capta capital, mas você perde poder de voto.", RiskPct: 20, Effects: situation.SituationOptionEffects{DilutePlayerPct: 0.12, BoardApprovalDelta: 2, PublicTrustDelta: 2}, NarrativeOutcome: "A captação fortaleceu o caixa e enfraqueceu sua posição no cap table."},
					{ID: "opt_prodigy_block", Label: "Bloquear a proposta no conselho", Description: "Gasta capital político para impedir a manobra do fundador.", RiskPct: 30, Effects: situation.SituationOptionEffects{Cost: 5_000_000, BoardApprovalDelta: 3}, NarrativeOutcome: "A emissão foi barrada, mas o fundador prometeu retaliação."},
				},
			},
		}

	case w != nil && w.ScenarioID == "scenario_hostile_world":
		return scenarioLore{
			StartupName:      "Oryx Desert Geothermal",
			StartupTech:      "Poço Geotérmico de Gradiente Profundo",
			StartupFounder:   "Samira Qadir",
			StartupSector:    "energy",
			StartupValuation: 25_000_000,
			StartupCapacity:  18_000_000,
			StartupCost:      15_000_000,
			Signature: &situation.Situation{
				Type:          situation.SitHostileEmbargo,
				Title:         "Embargo Mineral & Estagflação",
				Category:      "Crise Global",
				DeadlineWeeks: 5,
				Actors: []situation.SituationActor{
					{PersonName: "Comitê de Recursos Oryxiano", RoleTitle: "Cartel Mineral", Stance: "Hostil"},
					{PersonName: "Diretora Nadia Volkov", RoleTitle: "Chefe de Suprimentos", Stance: "Exigente"},
				},
				Context: "Um embargo de terras raras corta sua cadeia de suprimentos justo quando os juros disparam. Produzir exige prêmio no mercado negro, um fornecedor alternativo caro ou pressão diplomática.",
				KnownInfo: []string{
					"O mercado negro entrega em duas semanas, com prêmio de $20M.",
					"Um fornecedor alternativo custa $8M e leva um mês para homologar.",
					"O governo pode retaliar o cartel, mas exige alinhamento público.",
				},
				UncertainInfo: []string{"O cartel pode suspender o embargo se perder clientes (Confiança: 40%)."},
				Options: []situation.SituationOption{
					{ID: "opt_hostile_blackmarket", Label: "Comprar no mercado negro ($20M)", Description: "Mantém a produção agora, aceitando risco regulatório e margem pior.", RiskPct: 35, Effects: situation.SituationOptionEffects{Cost: 20_000_000, MarginDelta: -0.02, BoardApprovalDelta: -2}, NarrativeOutcome: "A produção continuou; a auditoria de compliance abriu um novo flanco."},
					{ID: "opt_hostile_alternative", Label: "Homologar fornecedor alternativo ($8M)", Description: "Solução mais lenta e cara, porém legítima e duradoura.", RiskPct: 20, Effects: situation.SituationOptionEffects{Cost: 8_000_000, MarginDelta: 0.01, TechBonus: 3}, NarrativeOutcome: "A nova rota de suprimentos reduziu a dependência do cartel."},
					{ID: "opt_hostile_government", Label: "Pressionar o governo por retaliação", Description: "Usa capital político para abrir uma frente diplomática.", RiskPct: 15, Effects: situation.SituationOptionEffects{GovAccessDelta: -6, PublicTrustDelta: 6, BoardApprovalDelta: 3}, NarrativeOutcome: "O governo abriu negociação com o cartel, mas cobrou sua contrapartida."},
				},
			},
		}

	case w != nil && w.ScenarioID == "scenario_biotech_emperor":
		return scenarioLore{
			StartupName:      "Helix Genesis Bio",
			StartupTech:      "Reprogramação Epigenética Celular",
			StartupFounder:   "Dr. Elias Vane",
			StartupSector:    "biotech",
			StartupValuation: 30_000_000,
			StartupCapacity:  20_000_000,
			StartupCost:      24_000_000,
			Signature: &situation.Situation{
				Type:          situation.SitBiotechTrial,
				Title:         "Ensaio Clínico de Fase III",
				Category:      "Ciência & Regulação",
				DeadlineWeeks: 5,
				Actors: []situation.SituationActor{
					{PersonName: "Dra. Ingrid Sato", RoleTitle: "Diretora Médica", Stance: "Exigente"},
					{PersonName: "Ministro Aurelio Vance", RoleTitle: "Regulador Nacional", Stance: "Hostil"},
				},
				Context: "Um efeito adverso raro aparece no ensaio de fase III. Acelerar a aprovação pode salvar o cronograma; uma auditoria independente protege a reputação, mas atrasa o lançamento.",
				KnownInfo: []string{
					"Acelerar com lobby custa $30M e aumenta o risco regulatório.",
					"Uma auditoria independente custa $10M e preserva a credibilidade.",
					"Vender a licença para uma rival rende $100M, mas entrega o mercado.",
				},
				UncertainInfo: []string{"O ministro pode estatizar a patente se houver novo evento adverso (Confiança: 45%)."},
				Options: []situation.SituationOption{
					{ID: "opt_biotech_accelerate", Label: "Acelerar a aprovação com lobby ($30M)", Description: "Mais velocidade, mais exposição política e científico.", RiskPct: 45, Effects: situation.SituationOptionEffects{Cost: 30_000_000, TechBonus: 6, PublicTrustDelta: -5, GovAccessDelta: 4}, NarrativeOutcome: "A aprovação saiu antes do previsto; a imprensa científica pediu explicações."},
					{ID: "opt_biotech_audit", Label: "Auditoria independente ($10M)", Description: "Atrasa o lançamento, mas blinda o processo e a patente.", RiskPct: 10, Effects: situation.SituationOptionEffects{Cost: 10_000_000, TechBonus: 3, BoardApprovalDelta: 5, MarginDelta: -0.01}, NarrativeOutcome: "A auditoria confirmou a segurança e fortaleceu a defesa da patente."},
					{ID: "opt_biotech_license", Label: "Vender a licença para uma rival ($100M)", Description: "Caixa imediato em troca do controle do mercado de rejuvenescimento.", RiskPct: 20, Effects: situation.SituationOptionEffects{CashGain: 100_000_000, PublicTrustDelta: -4, MarginDelta: -0.02}, NarrativeOutcome: "O caixa entrou; a rival agora controla a próxima fronteira da medicina."},
				},
			},
		}

	case w != nil && w.ScenarioID == "scenario_aerospace_hegemon":
		return scenarioLore{
			StartupName:      "Kestrel Orbital Works",
			StartupTech:      "Reabastecimento Orbital Autônomo",
			StartupFounder:   "Mira Volkov",
			StartupSector:    "aerospace",
			StartupValuation: 45_000_000,
			StartupCapacity:  30_000_000,
			StartupCost:      36_000_000,
			Signature: &situation.Situation{
				Type:          situation.SitAerospaceLaunch,
				Title:         "Falha no Lançamento Orbital",
				Category:      "Fronteira Tecnológica",
				DeadlineWeeks: 4,
				Actors: []situation.SituationActor{
					{PersonName: "Comandante Ilya Petrov", RoleTitle: "Diretor de Lançamento", Stance: "Leal"},
					{PersonName: "Consórcio de Seguros Orbital", RoleTitle: "Seguradora", Stance: "Exigente"},
				},
				Context: "Um foguete de carga explode na ignição com satélites de três clientes soberanos. A investigação pode salvar a tecnologia; o seguro pode salvar o caixa; culpar o fornecedor pode salvar o contrato.",
				KnownInfo: []string{
					"Relançar e investigar custa $40M, mas pode transformar a falha em vantagem técnica.",
					"O seguro paga $35M e encerra o programa atual.",
					"Processar o fornecedor rende $15M e desvia a culpa publicamente.",
				},
				UncertainInfo: []string{"A seguradora pode cancelar a apólice se houver novo incidente (Confiança: 65%)."},
				Options: []situation.SituationOption{
					{ID: "opt_aero_investigate", Label: "Investigar e relançar ($40M)", Description: "Aposta na engenharia e na reputação de longo prazo.", RiskPct: 30, Effects: situation.SituationOptionEffects{Cost: 40_000_000, TechBonus: 10, PublicTrustDelta: 5, BoardApprovalDelta: 3}, NarrativeOutcome: "A investigação encontrou a causa e o novo lançamento virou um marco do setor."},
					{ID: "opt_aero_insurance", Label: "Acionar o seguro e cancelar ($35M)", Description: "Protege o caixa agora, mas abandona o contrato orbital.", RiskPct: 10, Effects: situation.SituationOptionEffects{CashGain: 35_000_000, PublicTrustDelta: -6, BoardApprovalDelta: -4}, NarrativeOutcome: "O caixa foi preservado; os clientes soberanos migraram para a concorrência."},
					{ID: "opt_aero_blame", Label: "Culpar o fornecedor e processar ($15M)", Description: "Desvia a crise, mas expõe a empresa a uma guerra de reputação.", RiskPct: 35, Effects: situation.SituationOptionEffects{CashGain: 15_000_000, PublicTrustDelta: -8, GovAccessDelta: 2}, NarrativeOutcome: "O fornecedor virou o vilão; a imprensa apontou a fragilidade da sua cadeia."},
				},
			},
		}
	}

	// Sandbox and unknown campaigns get a broad, non-repetitive first deal.
	return scenarioLore{
		StartupName:      "Aetheria Synapse Labs",
		StartupTech:      "Arquitetura Neural de Baixa Latência",
		StartupFounder:   "Dra. Elena Rostova",
		StartupSector:    "ai",
		StartupValuation: 18_750_000,
		StartupCapacity:  12_000_000,
		StartupCost:      15_000_000,
		Signature: &situation.Situation{
			Type:          situation.SitSandboxFirstDeal,
			Title:         "O Primeiro Grande Contrato",
			Category:      "Oportunidade",
			DeadlineWeeks: 5,
			Actors: []situation.SituationActor{
				{PersonName: "Diretor Mateus Rios", RoleTitle: "Consórcio Meridian", Stance: "Exigente"},
				{PersonName: "Gerente Celia Vance", RoleTitle: "Vanguard Sovereign Bancorp", Stance: "Neutro"},
			},
			Context: "Um consórcio industrial oferece um contrato âncora que pode dobrar sua receita. A margem é apertada, os prazos são brutais e o banco quer garantias. É a primeira chance real de sair do anonimato.",
			KnownInfo: []string{
				"O contrato pode gerar $80M/ano, mas exige margem menor.",
				"Recusar e investir em P&D mantém a liberdade estratégica.",
				"Um acordo equilibrado custa $5M de preparação e reduz o risco.",
			},
			UncertainInfo: []string{"O consórcio pode renovar por mais três anos se a entrega for impecável (Confiança: 50%)."},
			Options: []situation.SituationOption{
				{ID: "opt_sandbox_accept", Label: "Aceitar o contrato âncora ($80M/ano)", Description: "Receita imediata e escala, com margem comprimida.", RiskPct: 15, Effects: situation.SituationOptionEffects{CashGain: 20_000_000, MarginDelta: -0.03, BoardApprovalDelta: 5, CapacityBoostPct: 0.04}, NarrativeOutcome: "O contrato colocou sua empresa no mapa e encheu a fábrica."},
				{ID: "opt_sandbox_research", Label: "Recusar e investir em P&D ($10M)", Description: "Mantém a margem e a liberdade, mas adia a escala.", RiskPct: 30, Effects: situation.SituationOptionEffects{Cost: 10_000_000, TechBonus: 8, MarginDelta: 0.02}, NarrativeOutcome: "A empresa manteve o foco no produto e ganhou uma vantagem técnica."},
				{ID: "opt_sandbox_balance", Label: "Negociar um contrato equilibrado ($5M)", Description: "Preparação cara, mas prazo e margem realistas.", RiskPct: 10, Effects: situation.SituationOptionEffects{Cost: 5_000_000, CashGain: 10_000_000, MarginDelta: 0.01, BoardApprovalDelta: 2}, NarrativeOutcome: "O acordo equilibrado virou a base de uma relação de longo prazo."},
			},
		},
	}
}

func hasResolvedType(w *domain.World, t situation.SituationType) bool {
	if w == nil {
		return false
	}
	for _, sit := range w.ResolvedSituations {
		if sit != nil && sit.Type == t {
			return true
		}
	}
	return false
}

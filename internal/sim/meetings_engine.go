package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/meeting"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/situation"
	"hegemon/internal/rng"
)

// GenerateMeeting creates a structured agenda for personal bilateral dialogue.
func GenerateMeeting(w *domain.World, targetPersonID string) *meeting.Meeting {
	target := w.People[targetPersonID]
	if target == nil {
		return nil
	}
	player := w.GetPlayer()
	if player == nil {
		return nil
	}

	rel := w.RelGraph.GetRelationship(player.ID, target.ID)
	trust := 0
	respect := 50
	loyalty := 50
	if rel != nil {
		trust = rel.Trust
		respect = rel.Respect
		loyalty = rel.Loyalty
	}

	targetCorpName := "Governo / Independente"
	if target.EmployerCorpID != "" {
		if c, ok := w.Corporations[target.EmployerCorpID]; ok {
			targetCorpName = c.Name
		}
	}

	m := &meeting.Meeting{
		ID:                fmt.Sprintf("meet_%s_%s", player.ID, target.ID),
		TargetPersonID:    target.ID,
		TargetPersonName:  target.FullName(),
		TargetRole:        string(target.Role),
		TargetCorpID:      target.EmployerCorpID,
		TargetCorpName:    targetCorpName,
		RelationshipScore: trust,
		Trust:             trust,
		Respect:           respect,
		Loyalty:           loyalty,
		Location:          "Gabinete Executivo Reservado",
		Context:           fmt.Sprintf("Encontro reservado a portas fechadas com %s (%s).", target.FullName(), target.PositionTitle),
		MaxSelectable:     2,
		SelectedTopicIDs:  nil,
		IsConcluded:       false,
		OutcomeNarrative:  nil,
	}

	switch target.Role {
	case person.RoleMinister, person.RolePrimeMinister, person.RolePolitician:
		m.Category = meeting.MeetMinister
		m.Topics = []meeting.AgendaTopic{
			{
				ID:             "top_pol_reg",
				Title:          "Marco Regulatório & Salvaguardas para o Setor",
				Description:    "Pleiteia regras concorrenciais equilibradas e proteção contra interferências excessivas.",
				Cost:           2000000,
				SuccessRate:    65 + (trust / 4),
				EffectsSummary: "+10 Acesso Governamental, +5 Confiança Política",
				Effects: situation.SituationOptionEffects{
					Cost:           2000000,
					GovAccessDelta: 10,
				},
				SuccessNarrative: fmt.Sprintf("%s acolheu seus apontamentos técnicos e prometeu revisar a redação da minuta legislativa.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s manteve postura cética e afirmou que o interesse público prevalecerá sobre pleitos privados.", target.FullName()),
			},
			{
				ID:             "top_pol_contract",
				Title:          "Contratos Governamentais & Parcerias Estratégicas",
				Description:    "Apresenta soluções tecnológicas do grupo para suprir demandas de infraestrutura estatal.",
				Cost:           5000000,
				SuccessRate:    60 + (respect / 4),
				EffectsSummary: "+$20M em Receita de Contratos Públicos",
				Effects: situation.SituationOptionEffects{
					Cost:     5000000,
					CashGain: 20000000,
				},
				SuccessNarrative: fmt.Sprintf("Apresentação bem-sucedida! %s sinalizou prioridade para seu grupo na próxima concorrência.", target.FullName()),
				FailNarrative:    "A solicitação foi remetida à comissão burocrática sem qualquer prioridade de tramitação.",
			},
			{
				ID:             "top_pol_alliance",
				Title:          "Alinhamento Pessoal & Contribuição Institucional",
				Description:    "Oferece suporte à base política do ministro em troca de acesso direto e reciprocidade.",
				Cost:           3000000,
				SuccessRate:    70 + (trust / 3),
				EffectsSummary: "+25 Confiança Bilateral, Registro de Aliança Mútua",
				Effects: situation.SituationOptionEffects{
					Cost:              3000000,
					TargetTrustDelta:  25,
					GovAccessDelta:    5,
					TriggerMemoryType: string(person.MemorySupported),
				},
				SuccessNarrative: fmt.Sprintf("%s apertou sua mão calorosamente, selando uma aliança política de longo prazo.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s agradeceu a oferta, mas evitou compromissos formais no momento.", target.FullName()),
			},
			{
				ID:             "top_pol_intel",
				Title:          "Sondagem de Bastidores sobre Futuras Leis",
				Description:    "Busca informações privilegiadas sobre projetos de lei em formulação secreta.",
				Cost:           1000000,
				SuccessRate:    55 + (trust / 3),
				EffectsSummary: "+1 Dossiê de Inteligência Política Verificado",
				Effects: situation.SituationOptionEffects{
					Cost:             1000000,
					CounterIntelGain: 5,
				},
				SuccessNarrative: fmt.Sprintf("%s revelou detalhes confidenciais sobre os planos da bancada governista.", target.FullName()),
				FailNarrative:    "O interlocutor esquivou-se das perguntas e mudou de assunto imediatamente.",
			},
		}

	case person.RoleCEO:
		m.Category = meeting.MeetRivalCEO
		m.Topics = []meeting.AgendaTopic{
			{
				ID:             "top_ceo_truce",
				Title:          "Pacto de Não Agressão & Estabilidade de Preços",
				Description:    "Propõe cessar guerras predatórias de preços para recompor margens em setores compartilhados.",
				Cost:           1000000,
				SuccessRate:    55 + (respect / 4),
				EffectsSummary: "+2.5% de Margem de Lucro Operacional para ambos os grupos",
				Effects: situation.SituationOptionEffects{
					Cost:        1000000,
					MarginDelta: 0.025,
				},
				SuccessNarrative: fmt.Sprintf("%s concordou que a guerra de preços prejudica ambos e aceitou estabilizar valores de mercado.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s zombou da proposta e prometeu intensificar a disputa pelo consumidor.", target.FullName()),
			},
			{
				ID:             "top_ceo_joint_rd",
				Title:          "Consórcio de Cooperação em P&D e Patentes",
				Description:    "Compartilhamento mútuo de pesquisas de base para reduzir custos de laboratório.",
				Cost:           4000000,
				SuccessRate:    60 + (trust / 4),
				EffectsSummary: "+8 Pontos de Tecnologia para o Conglomerado",
				Effects: situation.SituationOptionEffects{
					Cost:      4000000,
					TechBonus: 8,
				},
				SuccessNarrative: "Protocolo de cooperação tecnológica assinado com sucesso entre as equipes de engenharia.",
				FailNarrative:    fmt.Sprintf("%s teme roubo de propriedade intelectual e recusou o consórcio de pesquisa.", target.FullName()),
			},
			{
				ID:             "top_ceo_respect",
				Title:          "Alinhamento Pessoal de Liderança Corporativa",
				Description:    "Conversa reservada entre magnatas para estabelecer respeito mútuo e canais de diálogo.",
				Cost:           500000,
				SuccessRate:    75,
				EffectsSummary: "+20 Respeito Mútuo, Redução de Hostilidades",
				Effects: situation.SituationOptionEffects{
					Cost:               500000,
					TargetTrustDelta:   15,
					TargetRivalryDelta: -15,
					TriggerMemoryType:  string(person.MemoryPraised),
				},
				SuccessNarrative: fmt.Sprintf("%s reconheceu a força de sua liderança e concordou em manter canal direto de diálogo.", target.FullName()),
				FailNarrative:    "A conversa permaneceu fria e formal sem gerar conexão genuína.",
			},
		}

	case person.RoleBanker:
		m.Category = meeting.MeetBankChief
		m.Topics = []meeting.AgendaTopic{
			{
				ID:             "top_bank_rate",
				Title:          "Renegociação de Spreads & Taxa de Juros",
				Description:    "Utiliza a solidez do balanço para exigir redução nas taxas de juros cobradas.",
				Cost:           500000,
				SuccessRate:    65 + (respect / 4),
				EffectsSummary: "Redução de Taxas em Dívidas Bancárias Ativas",
				Effects: situation.SituationOptionEffects{
					Cost:        500000,
					MarginDelta: 0.015,
				},
				SuccessNarrative: "O comitê de crédito aprovou redução de spreads em reconhecimento ao rating da sua empresa.",
				FailNarrative:    "O banco alegou cenário macroeconômico adverso e manteve as taxas vigentes inalteradas.",
			},
			{
				ID:             "top_bank_liquidity",
				Title:          "Abertura de Linha de Crédito Emergencial Standby ($50M)",
				Description:    "Garante linha pré-aprovada para compras de oportunidade ou proteção de liquidez.",
				Cost:           2000000,
				SuccessRate:    70 + (trust / 3),
				EffectsSummary: "+$50M em Linha de Crédito Pré-Aprovada",
				Effects: situation.SituationOptionEffects{
					Cost:      2000000,
					CashGain:  50000000,
					DebtDelta: 50000000,
				},
				SuccessNarrative: "Linha de crédito de $50M subscrita com sucesso com taxa preferencial.",
				FailNarrative:    "O banco exigiu garantias reais adicionais que inviabilizaram a concessão imediata.",
			},
		}

	case person.RoleHeir, person.RoleFounder:
		m.Category = meeting.MeetFamilyMember
		m.Topics = []meeting.AgendaTopic{
			{
				ID:             "top_fam_mentor",
				Title:          "Mentoria Estratégica & Formação de Herdeiro",
				Description:    "Dedica tempo pessoal transmitindo princípios de liderança, disciplina e negócios.",
				Cost:           0,
				SuccessRate:    85,
				EffectsSummary: "+15 Lealdade, +5 em Todas as Competências do Herdeiro",
				Effects: situation.SituationOptionEffects{
					TargetTrustDelta:  20,
					PrestigeDelta:     3,
					TriggerMemoryType: string(person.MemoryPraised),
				},
				SuccessNarrative: fmt.Sprintf("%s demonstrou grande maturidade e absorveu seus ensinamentos dinásticos com dedicação.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s mostrou-se distraído e resistente à disciplina exigida.", target.FullName()),
			},
			{
				ID:             "top_fam_legacy",
				Title:          "Alinhamento Dinástico & Compromisso de Sucessão",
				Description:    "Discute o futuro da Casa e os papéis de cada herdeiro no império familiar.",
				Cost:           1000000,
				SuccessRate:    75 + (loyalty / 4),
				EffectsSummary: "+25 Lealdade Familiar, Fortalecimento do Testamento",
				Effects: situation.SituationOptionEffects{
					Cost:              1000000,
					PrestigeDelta:     5,
					TargetTrustDelta:  25,
					TriggerMemoryType: string(person.MemorySupported),
				},
				SuccessNarrative: fmt.Sprintf("%s jurou lealdade absoluta ao legado da família e às suas diretrizes.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s expressou dúvidas sobre as preferências testamentárias da família.", target.FullName()),
			},
		}

	default:
		m.Category = meeting.MeetBoardMember
		m.Topics = []meeting.AgendaTopic{
			{
				ID:             "top_board_loyalty",
				Title:          "Garantir Apoio Incondicional nas Próximas Votações",
				Description:    "Apresenta visão de futuro para alinhar o voto do conselheiro com suas resoluções.",
				Cost:           1000000,
				SuccessRate:    70 + (trust / 3),
				EffectsSummary: "+20 Aprovação no Conselho de Administração",
				Effects: situation.SituationOptionEffects{
					Cost:               1000000,
					BoardApprovalDelta: 20,
					TargetTrustDelta:   20,
					TriggerMemoryType:  string(person.MemorySupported),
				},
				SuccessNarrative: fmt.Sprintf("%s confirmou alinhamento total e votará com a liderança.", target.FullName()),
				FailNarrative:    fmt.Sprintf("%s manteve ressalvas e disse que avaliará caso a caso.", target.FullName()),
			},
		}
	}

	return m
}

// ExecuteMeeting resolves selected topics and applies causal consequences.
func ExecuteMeeting(w *domain.World, m *meeting.Meeting, cal *calendar.Date, prng *rng.PRNG) error {
	if m == nil || len(m.SelectedTopicIDs) == 0 {
		return fmt.Errorf("nenhum tema de reunião selecionado")
	}

	player := w.GetPlayer()
	target := w.People[m.TargetPersonID]
	if player == nil || target == nil {
		return fmt.Errorf("participantes da reunião inválidos")
	}

	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()
	rel := w.RelGraph.GetRelationship(player.ID, target.ID)

	m.OutcomeNarrative = make([]string, 0)

	for _, topicID := range m.SelectedTopicIDs {
		var topic *meeting.AgendaTopic
		for i := range m.Topics {
			if m.Topics[i].ID == topicID {
				topic = &m.Topics[i]
				break
			}
		}
		if topic == nil {
			continue
		}

		// Cost deduction
		if topic.Cost > 0 {
			if player.Wealth >= topic.Cost {
				player.Wealth -= topic.Cost
			} else if playerCorp != nil && playerCorp.Cash >= topic.Cost {
				playerCorp.Cash -= topic.Cost
			}
		}

		success := prng.IntRange(0, 100) < topic.SuccessRate
		if success {
			m.OutcomeNarrative = append(m.OutcomeNarrative, topic.SuccessNarrative)

			eff := topic.Effects
			if eff.CashGain > 0 && playerCorp != nil {
				playerCorp.Cash += eff.CashGain
			}
			if eff.GovAccessDelta != 0 && playerCorp != nil {
				playerCorp.GovAccess += eff.GovAccessDelta
				if playerCorp.GovAccess > 100 {
					playerCorp.GovAccess = 100
				}
			}
			if eff.TechBonus != 0 && playerCorp != nil {
				playerCorp.TechRating += eff.TechBonus
				if playerCorp.TechRating > 100 {
					playerCorp.TechRating = 100
				}
			}
			if eff.MarginDelta != 0 && playerCorp != nil {
				for i := range playerCorp.Divisions {
					playerCorp.Divisions[i].ProfitMargin += eff.MarginDelta
				}
			}
			if eff.BoardApprovalDelta != 0 && playerCorp != nil {
				for i := range playerCorp.Board {
					if playerCorp.Board[i].PersonID == target.ID {
						playerCorp.Board[i].Approval += eff.BoardApprovalDelta
						if playerCorp.Board[i].Approval > 100 {
							playerCorp.Board[i].Approval = 100
						}
					}
				}
			}
			if eff.PrestigeDelta != 0 && playerFam != nil {
				playerFam.Prestige += eff.PrestigeDelta
				if playerFam.Prestige > 100 {
					playerFam.Prestige = 100
				}
			}
			if eff.CounterIntelGain != 0 && playerCorp != nil {
				playerCorp.CounterIntelRating += eff.CounterIntelGain
			}

			if rel != nil {
				rel.RecordInteraction(cal.Year, eff.TargetTrustDelta, 10, 10, 10, eff.TargetRivalryDelta)
			}

			// Add memories
			memType := person.MemoryPraised
			if eff.TriggerMemoryType != "" {
				memType = person.MemoryType(eff.TriggerMemoryType)
			}
			target.AddMemory(person.MemoryFact{
				ID:            fmt.Sprintf("mem_%d_%s", cal.TotalWeeks, player.ID),
				Type:          memType,
				Description:   fmt.Sprintf("Acordo bilateral bem-sucedido sobre %s.", topic.Title),
				Year:          cal.Year,
				Week:          cal.Week,
				WithPersonID:  player.ID,
				ImpactTrust:   15,
				ImpactLoyalty: 10,
			})
		} else {
			m.OutcomeNarrative = append(m.OutcomeNarrative, topic.FailNarrative)
			if rel != nil {
				rel.RecordInteraction(cal.Year, -5, -5, 0, 0, 5)
			}
			target.AddMemory(person.MemoryFact{
				ID:            fmt.Sprintf("mem_fail_%d_%s", cal.TotalWeeks, player.ID),
				Type:          person.MemoryRefused,
				Description:   fmt.Sprintf("Divergência e recusa em pauta bilateral sobre %s.", topic.Title),
				Year:          cal.Year,
				Week:          cal.Week,
				WithPersonID:  player.ID,
				ImpactTrust:   -10,
				ImpactLoyalty: -5,
			})
			player.AddMemory(person.MemoryFact{
				ID:           fmt.Sprintf("mem_p_fail_%d_%s", cal.TotalWeeks, target.ID),
				Type:         person.MemoryRefused,
				Description:  fmt.Sprintf("Encontro tenso com %s sem consenso sobre %s.", target.FullName(), topic.Title),
				Year:         cal.Year,
				Week:         cal.Week,
				WithPersonID: target.ID,
				ImpactTrust:  -10,
			})
		}
	}

	m.IsConcluded = true
	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Reunião Estratégica",
		fmt.Sprintf("Encontro bilateral reservado com %s.", target.FullName()), "Pessoal")

	return nil
}

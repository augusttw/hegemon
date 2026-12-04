package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/ai"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
)

// ProcessNemesisAndRivalries updates nemesis dynamics and triggers active retaliations.
func ProcessNemesisAndRivalries(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	if player == nil || playerCorp == nil {
		return
	}

	// 1. Maintain or assign the primary Arch-Rival (Nemesis)
	if w.Nemesis == nil || w.Nemesis.IsDefeated {
		w.Nemesis = findOrSpawnNemesis(w, playerCorp, prng)
	}

	nemesis := w.Nemesis
	if nemesis == nil {
		return
	}

	rivalCorp := w.Corporations[nemesis.ArchRivalCorpID]
	if rivalCorp == nil || rivalCorp.IsBankrupt {
		nemesis.IsDefeated = true
		w.Archive.AddNews(cal.String(), "Império Corporativo",
			fmt.Sprintf("Queda do Rival: %s é Derrotada pelo Grupo %s", nemesis.ArchRivalCorpName, playerCorp.Name),
			fmt.Sprintf("O CEO %s perdeu o controle dos seus ativos após sucessivas derrotas no mercado financeiro.", nemesis.CEO_Name),
			"Global Financial Herald")
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Rival Derrotado",
			fmt.Sprintf("Vitória definitiva sobre a nêmesis %s (%s).", nemesis.ArchRivalCorpName, nemesis.CEO_Name),
			"Conquista")
		w.Nemesis = findOrSpawnNemesis(w, playerCorp, prng)
		return
	}

	nemesis.WeeksActive++
	nemesis.HostilityLevel = ai.GetHostilityLevel(nemesis.RivalryScore)

	// 2. Dynamic Rivalry Score calculation
	// Friction from overlapping sectors and relative valuation
	overlapCount := 0
	for _, pDiv := range playerCorp.Divisions {
		if rDiv := rivalCorp.FindDivisionBySector(pDiv.SectorID); rDiv != nil {
			overlapCount++
		}
	}

	friction := overlapCount * 5
	if playerCorp.Valuation > rivalCorp.Valuation {
		friction += 8 // Envy and threat
	}
	if rivalCorp.Valuation > playerCorp.Valuation*2 {
		friction -= 5 // Contempt
	}

	nemesis.RivalryScore += (friction - 10) / 10
	if nemesis.RivalryScore < 15 {
		nemesis.RivalryScore = 15
	} else if nemesis.RivalryScore > 100 {
		nemesis.RivalryScore = 100
	}

	// 3. Autonomous Nemesis Hostile Schemes
	if nemesis.SchemeDisrupted {
		nemesis.SchemeDisrupted = false
		nemesis.SchemeProgressWeeks = 0
		planNextNemesisScheme(nemesis, playerCorp, rivalCorp, prng)
	} else if nemesis.SchemeProgressWeeks < nemesis.SchemeTotalWeeks {
		nemesis.SchemeProgressWeeks++
	} else {
		// Scheme completes or rolls a new offensive action
		executeNemesisScheme(w, nemesis, playerCorp, rivalCorp, cal, prng)
		planNextNemesisScheme(nemesis, playerCorp, rivalCorp, prng)
	}

	// The taunt is part of the character: rotate it as hostility evolves.
	if nemesis.WeeksActive%12 == 1 {
		nemesis.TauntQuote = tauntForHostility(nemesis.HostilityLevel, prng)
	}
}

func findOrSpawnNemesis(w *domain.World, playerCorp *corporation.Corporation, prng *rng.PRNG) *ai.NemesisProfile {
	var bestCorp *corporation.Corporation
	highestOverlap := -1
	bestValuationDiff := int64(^uint64(0) >> 1)

	sortedIDs := sortedCorpIDs(w)
	for _, cID := range sortedIDs {
		c := w.Corporations[cID]
		if c.ID == playerCorp.ID || c.IsBankrupt {
			continue
		}

		overlap := 0
		for _, pDiv := range playerCorp.Divisions {
			if c.FindDivisionBySector(pDiv.SectorID) != nil {
				overlap++
			}
		}

		diff := c.Valuation - playerCorp.Valuation
		if diff < 0 {
			diff = -diff
		}

		if overlap > highestOverlap || (overlap == highestOverlap && diff < bestValuationDiff) {
			highestOverlap = overlap
			bestValuationDiff = diff
			bestCorp = c
		}
	}

	if bestCorp == nil {
		return nil
	}

	ceoName := "Executivo-Chefe Desconhecido"
	ceoID := bestCorp.CEO_ID
	if ceo := w.People[ceoID]; ceo != nil {
		ceoName = ceo.FullName()
	}

	taunts := []string{
		"O mercado não tem espaço para diletantes. Seu império será absorvido.",
		"Seus balanços são castelos de cartas. Nós dominaremos seus setores.",
		"Você pode ter ambição, mas nós controlamos o capital e a influência política.",
		"Cada cliente que você perde é uma vitória da nossa hegemonia industrial.",
	}

	taunt := taunts[prng.Intn(len(taunts))]

	return &ai.NemesisProfile{
		ArchRivalCorpID:     bestCorp.ID,
		ArchRivalCorpName:   bestCorp.Name,
		CEO_PersonID:        ceoID,
		CEO_Name:            ceoName,
		RivalryScore:        45,
		HostilityLevel:      ai.HostilityCompetitive,
		Archetype:           bestCorp.Personality,
		CurrentScheme:       "Articulando ofensiva comercial em praças estratégicas",
		SchemeProgressWeeks: 0,
		SchemeTotalWeeks:    8,
		RecentHostileAction: "Início de monitoramento agressivo de mercado",
		TauntQuote:          taunt,
		WeeksActive:         1,
		IsDefeated:          false,
	}
}

func planNextNemesisScheme(nemesis *ai.NemesisProfile, playerCorp, rivalCorp *corporation.Corporation, prng *rng.PRNG) {
	schemes := []struct {
		id    string
		desc  string
		weeks int
	}{
		{"price_war", "Guerra de Preços Predatória no Setor Principal", 6},
		{"bear_raid", "Campanha de Desinformação & Bear Raid na Bolsa", 8},
		{"poach_cto", "Assédio e Tentativa de Poaching do seu Diretor de Tecnologia", 5},
		{"lobbying", "Lobbying Parlamentar para Imposição de Barreiras Regulatórias", 10},
		{"espionage", "Infiltração de Espionagem para Roubo de Segredos Industriais", 7},
		{"hostile_opa", "Preparando OPA Hostil para Tomada de Controle Societário", 12},
		{"talent_war", "Operação de Caça Generalizada aos Seus Executivos", 6},
		{"supply_squeeze", "Bloqueio de Insumos via Compra de Capacidade de Fornecedores", 8},
		{"short_attack", "Ataque Coordenado de Vendas a Descoberto e Pressão na Bolsa", 5},
		{"board_infiltration", "Infiltração no Seu Conselho para Bloquear Decisões", 9},
	}

	if nemesis.RivalryScore >= 85 {
		schemes = append(schemes, struct {
			id    string
			desc  string
			weeks int
		}{"blitz", "Confronto Final de Hegemonia: Blitz Total de Mercado", 4})
	}

	choice := schemes[prng.Intn(len(schemes))]
	nemesis.CurrentScheme = choice.desc
	nemesis.CurrentSchemeID = choice.id
	nemesis.SchemeProgressWeeks = 0
	nemesis.SchemeTotalWeeks = choice.weeks
}

// tauntForHostility rotates the rival's voice as the relationship escalates.
func tauntForHostility(level ai.HostilityLevel, prng *rng.PRNG) string {
	quotes := map[ai.HostilityLevel][]string{
		ai.HostilityCompetitive: {
			"Você é um adversário interessante. Não se acostume.",
			"O mercado aplaude sua audácia. Nós cobramos por ela.",
			"Aproveite o momento; ele não vai durar.",
		},
		ai.HostilityAggressive: {
			"Já deixei claro que seu espaço aqui é alugado. O aluguel venceu.",
			"Cada movimento seu está sendo precificado por gente que não torce por você.",
			"Você confunde sorte com capacidade. Nós corrigimos esse erro.",
		},
		ai.HostilityVendetta: {
			"Seu império é uma anedota contada em mesas que eu controlo.",
			"Eu não quero vencer você. Quero que seu nome seja um aviso.",
			"Ainda tem gente disposta a trabalhar com você? Isso será resolvido.",
		},
		ai.HostilityTotalWar: {
			"Não há mais mercado para os dois. Só vai sobrar um.",
			"Você declarou guerra ao capital. O capital aceitou.",
			"Seu conselho já está negociando a rendição. Você ainda não sabe.",
		},
	}
	options := quotes[level]
	if len(options) == 0 {
		options = quotes[ai.HostilityCompetitive]
	}
	return options[prng.Intn(len(options))]
}

func executeNemesisScheme(w *domain.World, nemesis *ai.NemesisProfile, playerCorp, rivalCorp *corporation.Corporation, cal *calendar.Date, prng *rng.PRNG) {
	switch {
	case nemesis.CurrentScheme == "Confronto Final de Hegemonia: Blitz Total de Mercado":
		if playerCorp.Valuation >= rivalCorp.Valuation {
			// Player defeats the nemesis completely!
			nemesis.IsDefeated = true
			if fam := w.GetPlayerFamily(); fam != nil {
				fam.Prestige = min(100, fam.Prestige+25)
			}
			nemesis.RecentHostileAction = fmt.Sprintf("Capitulação total: %s foi destituído do comando da %s após derrota épica.", nemesis.CEO_Name, rivalCorp.Name)
			w.Archive.AddNews(cal.String(), "Bolsa de Valores & Manchetes",
				fmt.Sprintf("CAPITULAÇÃO DA NÊMESE: %s Renuncia à Liderança de %s", nemesis.CEO_Name, rivalCorp.Name),
				fmt.Sprintf("Após perder a guerra hegemônica contra o conglomerado %s, o CEO rival foi forçado pelo conselho a entregar sua renúncia irrevogável.", playerCorp.Name),
				"Global Financial Times")
			w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Triunfo sobre a Nêmese",
				fmt.Sprintf("Vitória definitiva no confronto hegemônico contra %s (%s).", rivalCorp.Name, nemesis.CEO_Name), "Conquista")
			w.AddStrategicAlert("normal", fmt.Sprintf("VITÓRIA HEGEMÔNICA: %s foi derrotado e renunciou ao cargo!", nemesis.CEO_Name), cal.Week)
		} else {
			// Rival inflicts a market share and brand blow
			if len(playerCorp.Divisions) > 0 {
				playerCorp.Divisions[0].BrandPower = max(5.0, playerCorp.Divisions[0].BrandPower-8.0)
				playerCorp.Divisions[0].Revenue = int64(float64(playerCorp.Divisions[0].Revenue) * 0.90)
			}
			nemesis.RecentHostileAction = "Ofensiva de blitz rival consumou redução de 10% na receita da sua divisão principal."
		}

	case nemesis.CurrentScheme == "Guerra de Preços Predatória no Setor Principal":
		if len(playerCorp.Divisions) > 0 && len(rivalCorp.Divisions) > 0 {
			rDiv := &rivalCorp.Divisions[0]
			rDiv.PricingStrategy = corporation.PricingPredatory
			nemesis.RecentHostileAction = fmt.Sprintf("Corte predatório de preços deflagrado na divisão de %s.", rDiv.SectorID)
			w.Archive.AddNews(cal.String(), "Guerra Comercial",
				fmt.Sprintf("%s Inicia Guerra de Preços Agressiva Contra %s", rivalCorp.Name, playerCorp.Name),
				"A concorrência derrubou suas margens operacionais para forçar perda de market share.", "Valor Econômico Global")
		}

	case nemesis.CurrentScheme == "Campanha de Desinformação & Bear Raid na Bolsa":
		if playerCorp.IsPubliclyTraded && playerCorp.SharePrice > 5.0 {
			dropPct := prng.Float64Range(0.06, 0.14)
			playerCorp.SharePrice *= (1.0 - dropPct)
			playerCorp.Valuation = int64(playerCorp.SharePrice * float64(playerCorp.TotalShares))
			nemesis.RecentHostileAction = fmt.Sprintf("Bear raid orquestrado na bolsa: desvalorização de %.1f%% nas ações.", dropPct*100)
			w.Archive.AddNews(cal.String(), "Mercado Financeiro",
				fmt.Sprintf("Ataque Especulativo Derruba Cotações da %s (%s)", playerCorp.Name, playerCorp.Ticker),
				"Relatórios apócrifos e vendas a descoberto em bloco geraram volatilidade nas ações do grupo.", "Financial Times Wire")
		}

	case nemesis.CurrentScheme == "Assédio e Tentativa de Poaching do seu Diretor de Tecnologia":
		if playerCorp.CTO_ID != "" {
			if cto := w.People[playerCorp.CTO_ID]; cto != nil {
				cto.AddMemory(person.MemoryFact{
					ID:            fmt.Sprintf("mem_poach_%d", cal.TotalWeeks),
					Type:          person.MemoryPoached,
					Description:   fmt.Sprintf("Recebeu proposta tentadora de bônus da rival %s.", rivalCorp.Name),
					Year:          cal.Year,
					Week:          cal.Week,
					WithCorpID:    rivalCorp.ID,
					ImpactLoyalty: -15,
				})
				nemesis.RecentHostileAction = fmt.Sprintf("Tentativa de aliciamento do CTO %s com oferta de bônus.", cto.FullName())
				w.Archive.AddNews(cal.String(), "Recursos Humanos & Mercado",
					fmt.Sprintf("Guerra de Talentos: %s Tenta Seduzir Lideranças Técnicas de %s", rivalCorp.Name, playerCorp.Name),
					"Propostas agressivas de remuneração e ações sacodem os bastidores da diretoria.", "Tech Executive Insider")
			}
		}

	case nemesis.CurrentScheme == "Lobbying Parlamentar para Imposição de Barreiras Regulatórias":
		if playerCorp.GovAccess > 15 {
			playerCorp.GovAccess -= 12
			nemesis.RecentHostileAction = "Articulação parlamentar hostil reduziu seu acesso governamental em -12."
			w.Archive.AddNews(cal.String(), "Bastidores do Poder",
				fmt.Sprintf("%s Intensifica Lobbying Político Contra Monopólios", rivalCorp.Name),
				"Articulações no Parlamento buscam impor fiscalizações e travas sobre concorrentes em ascensão.", "Diário do Congresso")
		}

	case nemesis.CurrentScheme == "Infiltração de Espionagem para Roubo de Segredos Industriais":
		if playerCorp.SecurityRating < 75 && prng.Chance(0.50) {
			nemesis.RecentHostileAction = "Agentes rivais infiltraram arquivos confidenciais de P&D."
			w.Archive.AddNews(cal.String(), "Segurança Corporativa",
				fmt.Sprintf("Suspeita de Vazamento de Segredos Industriais em %s", playerCorp.Name),
				"Auditorias apontam acesso não autorizado a bancos de patentes e protótipos industriais.", "Sentinel Intelligence Review")
		} else {
			nemesis.RecentHostileAction = "Tentativa de espionagem rival foi repelida pela sua segurança."
		}

	case nemesis.CurrentScheme == "Preparando OPA Hostil para Tomada de Controle Societário":
		if playerCorp.IsPubliclyTraded && !playerCorp.PoisonPillActive && playerCorp.GetOwnershipPercentage(w.PlayerPersonID) < 45.0 && rivalCorp.Cash > 50000000 {
			// Trigger a hostile takeover offer against player!
			takeoverID := fmt.Sprintf("takeover_nemesis_%d", cal.TotalWeeks)
			premium := 0.25
			offerPrice := playerCorp.SharePrice * (1.0 + premium)
			sharesSought := int64(float64(playerCorp.TotalShares) * 0.35)

			offer := corporation.HostileTenderOffer{
				ID:                  takeoverID,
				AttackerCorpID:      rivalCorp.ID,
				AttackerCorpName:    rivalCorp.Name,
				TargetCorpID:        playerCorp.ID,
				TargetCorpName:      playerCorp.Name,
				OfferPricePerShare:  offerPrice,
				PremiumPct:          premium,
				TotalSharesSought:   sharesSought,
				SharesTendered:      0,
				TenderPct:           0,
				MinimumThresholdPct: 50.1,
				WeeksRemaining:      4,
				TotalDurationWeeks:  4,
				Status:              corporation.TakeoverPending,
				NarrativeLog: []string{
					fmt.Sprintf("%s lançou uma OPA Hostil a $%.2f/ação (+25%% prêmio) buscando assumir o controle.", rivalCorp.Name, offerPrice),
				},
			}
			w.HostileTakeovers = append(w.HostileTakeovers, offer)
			nemesis.RecentHostileAction = fmt.Sprintf("OPA Hostil lançada formalmente contra %s a $%.2f/ação!", playerCorp.Name, offerPrice)
			w.Archive.AddNews(cal.String(), "Bolsa de Valores & M&A",
				fmt.Sprintf("BOMBA NO MERCADO: %s Lança OPA Hostil Sobre %s", rivalCorp.Name, playerCorp.Name),
				fmt.Sprintf("Oferta pública com prêmio de 25%% visa comprar o controle societário diretamente dos acionistas minoritários."),
				"Financial Times Wire")
		} else {
			nemesis.RecentHostileAction = "OPA hostil abortada devido a defesas societárias e controle acionário sólido."
		}

	case nemesis.CurrentScheme == "Operação de Caça Generalizada aos Seus Executivos":
		poached := 0
		for _, execID := range []string{playerCorp.CFO_ID, playerCorp.COO_ID, playerCorp.CTO_ID} {
			if exec := w.People[execID]; exec != nil && exec.Contract != nil && prng.Chance(0.45) {
				exec.Contract.Morale -= 18
				if exec.Contract.Morale < 0 {
					exec.Contract.Morale = 0
				}
				poached++
			}
		}
		nemesis.RecentHostileAction = fmt.Sprintf("Caça generalizada a executivos: %d diretores receberam propostas agressivas.", poached)
		w.Archive.AddNews(cal.String(), "Executivos", fmt.Sprintf("%s Tenta Desmontar a Diretoria de %s", rivalCorp.Name, playerCorp.Name),
			"Headhunters ligados ao rival abordaram múltiplos diretores na mesma semana.", "Executive Wire")

	case nemesis.CurrentScheme == "Bloqueio de Insumos via Compra de Capacidade de Fornecedores":
		edges := 0
		for _, node := range w.SupplyChains {
			if node != nil && node.GlobalSupplyIndex > 0.6 {
				node.GlobalSupplyIndex *= 0.94
				edges++
			}
		}
		if edges > 0 {
			nemesis.RecentHostileAction = "O rival travou capacidade de fornecedores e elevou seu risco de insumo."
			w.Archive.AddNews(cal.String(), "Supply Chain", fmt.Sprintf("%s Compra Capacidade e Sufoca Fornecedores", rivalCorp.Name),
				"Contratos de exclusividade e compras antecipadas reduziram a oferta disponível para concorrentes.", "Logistics Daily")
		}

	case nemesis.CurrentScheme == "Ataque Coordenado de Vendas a Descoberto e Pressão na Bolsa":
		if playerCorp.IsPubliclyTraded && playerCorp.SharePrice > 2 {
			drop := prng.Float64Range(0.03, 0.08)
			playerCorp.SharePrice *= (1 - drop)
			playerCorp.ShortInterestShares += int64(float64(playerCorp.TotalShares) * 0.01)
			if playerCorp.ShortInterestShares > playerCorp.TotalShares {
				playerCorp.ShortInterestShares = playerCorp.TotalShares
			}
			playerCorp.MarketSentiment -= 8
			if playerCorp.MarketSentiment < 0 {
				playerCorp.MarketSentiment = 0
			}
			nemesis.RecentHostileAction = fmt.Sprintf("Ataque de shorts derrubou a ação em %.1f%% e elevou o interesse vendido.", drop*100)
			w.Archive.AddNews(cal.String(), "Mercado", fmt.Sprintf("Pressão Baixista Coordenada Atinge %s", playerCorp.Ticker),
				"Fundos ligados ao rival ampliaram posições vendidas e forçaram realização de lucros.", "Market Wire")
		}

	case nemesis.CurrentScheme == "Infiltração no Seu Conselho para Bloquear Decisões":
		if len(playerCorp.Board) > 0 {
			target := &playerCorp.Board[prng.Intn(len(playerCorp.Board))]
			target.Loyalty -= 15
			if target.Loyalty < 0 {
				target.Loyalty = 0
			}
			target.Approval -= 10
			if target.Approval < 0 {
				target.Approval = 0
			}
			nemesis.RecentHostileAction = fmt.Sprintf("Conselheiro %s foi cortejado pelo rival e passou a bloquear pautas.", target.SeatTitle)
			w.Archive.AddNews(cal.String(), "Governança", fmt.Sprintf("Ruído no Conselho de %s", playerCorp.Name),
				"Votos dissonantes e vazamentos internos indicam infiltração de interesse rival na governança.", "Corporate Governance Review")
		}
	}
}

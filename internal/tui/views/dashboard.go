package views

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
	"strings"
)

// RenderDashboard renders the executive overview command center.
func RenderDashboard(w *domain.World, cal calendar.Date, width int) string {
	if width > 0 && width < 96 {
		return renderCompactDashboard(w, cal, width)
	}
	var b strings.Builder

	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()

	pName := "Desconhecido"
	pAge := 0
	pWealth := int64(0)
	pTrust := 0
	pHealth := 100
	if player != nil {
		pName = player.FullName()
		pAge = player.Age
		pWealth = player.Wealth
		pTrust = player.PublicTrust
		pHealth = player.Health
	}

	cName := "Nenhuma"
	cVal := int64(0)
	cCash := int64(0)
	cDebt := int64(0)
	cRev := int64(0)
	cNet := int64(0)
	cMargin := 0.0
	cTech := 0
	cGov := 0
	cSecurity := 0
	if corp != nil {
		cName = corp.Name
		cVal = corp.Valuation
		cCash = corp.Cash
		cDebt = corp.TotalDebt
		cRev = corp.WeeklyRevenue * 4
		cNet = corp.WeeklyNetIncome * 4
		if cRev > 0 {
			cMargin = (float64(cNet) / float64(cRev)) * 100.0
		}
		cTech = corp.TechRating
		cGov = corp.GovAccess
		cSecurity = corp.SecurityRating
	}

	famSurname := "Dinastia"
	famPrestige := 0
	famTrustCash := int64(0)
	if fam != nil {
		famSurname = fam.Surname
		famPrestige = fam.Prestige
		famTrustCash = fam.TrustFundCash
	}

	cashColor := StyleGreen
	if cCash < 0 {
		cashColor = StyleRed
	}

	netColor := StyleGreen
	if cNet < 0 {
		netColor = StyleRed
	}

	netWorth := pWealth
	if player != nil {
		netWorth = w.GetNetWorth(player.ID)
	}

	// 1. Top Executive Banner & Hegemon Tier
	b.WriteString("╭─ " + StyleTitle.Render("◈ CENTRO DE COMANDO EXECUTIVO // VISÃO GERAL ESTRATÉGICA") + " ─────────────────────────╮\n")
	tierBadge := RenderBadge(fmt.Sprintf("★ TIER %d: %s", int(w.HegemonStatus.CurrentTier), strings.ToUpper(w.HegemonStatus.CurrentTier.Title())), "dark")
	b.WriteString(fmt.Sprintf("│  %s  Score de Hegemonia: %-8s  [Fin:%d Mkt:%d Pol:%d Int:%d Dyn:%d] │\n",
		tierBadge, StyleText.Render(fmt.Sprintf("%d/10.000", w.HegemonStatus.PowerScore)),
		w.HegemonStatus.FinancialScore, w.HegemonStatus.MarketPowerScore,
		w.HegemonStatus.PoliticalClout, w.HegemonStatus.IntelPowerScore, w.HegemonStatus.DynasticScore))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	b.WriteString(fmt.Sprintf("│  %s %-25s  %s: %-3d  %s: %-18s │\n",
		StyleSlate.Render("PROTAGONISTA:"), StyleText.Render(pName),
		StyleSlate.Render("IDADE"), pAge,
		StyleSlate.Render("PATRIMÔNIO LÍQUIDO"), StyleText.Render(FormatMoney(netWorth))))

	b.WriteString(fmt.Sprintf("│  %s %-25s  %s: %-14s  %s: %-18s │\n",
		StyleSlate.Render("CORPORAÇÃO:  "), StyleText.Render(cName),
		StyleSlate.Render("VALUATION"), StyleText.Render(FormatMoney(cVal)),
		StyleSlate.Render("RESERVAS DE CAIXA"), cashColor.Render(FormatMoney(cCash))))

	b.WriteString(fmt.Sprintf("│  %s %-25s  %s: %-14s  %s: %-18s │\n",
		StyleSlate.Render("DÍVIDA TOTAL:"), StyleRed.Render(FormatMoney(cDebt)),
		StyleSlate.Render("RECEITA/MÊS"), StyleGreen.Render(FormatMoney(cRev)),
		StyleSlate.Render("LUCRO/MÊS (MARGEM)"), netColor.Render(fmt.Sprintf("%s (%+.1f%%)", FormatMoney(cNet), cMargin))))

	b.WriteString(fmt.Sprintf("│  %s Casa %-20s  %s: %-3d/100  %s: %-18s │\n",
		StyleSlate.Render("DINASTIA:   "), StyleText.Render(famSurname),
		StyleSlate.Render("PRESTÍGIO"), famPrestige,
		StyleSlate.Render("FUNDO FIDUCIÁRIO"), StyleText.Render(FormatMoney(famTrustCash))))

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 2. High-Resolution Strategic Health & Power Gauges (Consistent Tonal Palette)
	hGauge := RenderSmoothGauge(float64(pHealth), 100, 5, "#34D399")
	tGauge := RenderSmoothGauge(float64(cTech), 100, 5, "#38BDF8")
	trGauge := RenderSmoothGauge(float64(pTrust), 100, 5, "#38BDF8")
	gGauge := RenderSmoothGauge(float64(cGov), 100, 5, "#38BDF8")
	sGauge := RenderSmoothGauge(float64(cSecurity), 100, 5, "#38BDF8")

	b.WriteString(fmt.Sprintf("│  %s %s  %s %s │\n",
		StyleSlate.Render("SAÚDE:    "), hGauge,
		StyleSlate.Render("TECNOLOGIA:"), tGauge))
	b.WriteString(fmt.Sprintf("│  %s %s  %s %s  %s %s │\n",
		StyleSlate.Render("CONFIANÇA:"), trGauge,
		StyleSlate.Render("ACESSO GOV:"), gGauge,
		StyleSlate.Render("SEGURANÇA:"), sGauge))

	// 3. Active Nemesis Confrontation Card
	if w.Nemesis != nil && !w.Nemesis.IsDefeated {
		nem := w.Nemesis
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
		hostBadge := RenderBadge(string(nem.HostilityLevel), "red")
		if nem.RivalryScore < 50 {
			hostBadge = RenderBadge(string(nem.HostilityLevel), "dark")
		}
		nemSchemeGauge := RenderSmoothGauge(float64(nem.SchemeProgressWeeks), float64(nem.SchemeTotalWeeks), 5, "#F87171")
		b.WriteString(fmt.Sprintf("│  %s  %-23s (%s)  %s  Score: %-3d │\n",
			StyleTitle.Render("⚔ ARQUI-RIVAL & NÊMESE:"), StyleText.Render(nem.CEO_Name), StyleSlate.Render(nem.ArchRivalCorpName), hostBadge, nem.RivalryScore))
		b.WriteString(fmt.Sprintf("│  Esquema Rival: %-38s  Progresso: %s  %s │\n",
			StyleRed.Render(truncateText(nem.CurrentScheme, 38)), nemSchemeGauge, StyleCyan.Render("[X: Contra-Atacar]")))
		if nem.TauntQuote != "" {
			b.WriteString(fmt.Sprintf("│  Taunt: %-82s │\n", StyleSlate.Render(truncateText(nem.TauntQuote, 82))))
		}
	}

	// 4. Action Radar: Immediate Threats & Opportunities
	var radarItems []string
	for _, to := range w.HostileTakeovers {
		if to.Status == corporation.TakeoverPending {
			radarItems = append(radarItems, fmt.Sprintf("OPA HOSTIL: %s sobre %s (Adesão: %.1f%%)", to.AttackerCorpName, to.TargetCorpName, to.TenderPct))
		}
	}
	for _, mo := range w.MarriageOffers {
		if mo.IsPending {
			radarItems = append(radarItems, fmt.Sprintf("PACTO MATRIMONIAL: %s propõe aliança com dote de %s [Tab 6: Dinastia]", mo.CandidateName, FormatMoney(mo.DowryCash)))
		}
	}
	for _, sc := range w.ActiveScandals {
		if sc.IsActive {
			radarItems = append(radarItems, fmt.Sprintf("ESCÂNDALO DINÁSTICO: %s (%s) - Acordo de %s necessário [X para resolver]", sc.HeirName, sc.ScandalType, FormatMoney(sc.BribeCoverCost)))
		}
	}

	if len(radarItems) > 0 {
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
		b.WriteString("│  " + StylePillDark.Render("⚡ RADAR DE AÇÃO & OPORTUNIDADES IMEDIATAS") + "                                                   │\n")
		for _, item := range radarItems {
			b.WriteString(fmt.Sprintf("│  ► %-86s │\n", StyleText.Render(truncateText(item, 86))))
		}
	}

	// 3. Campaign mandate: a persistent answer to "what am I building toward?"
	if w.Campaign != nil && len(w.Campaign.Objectives) > 0 {
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
		completed, total := w.Campaign.CompletionCount()
		campaignBadge := RenderBadge(fmt.Sprintf("%d/%d MARCOS", completed, total), "dark")
		if w.Campaign.Completed {
			campaignBadge = RenderBadge("HEGEMONIA CONSOLIDADA", "green")
		}
		b.WriteString(fmt.Sprintf("│  %s  %-22s  %s │\n",
			StyleTitle.Render("◆ MANDATO DA CAMPANHA"), campaignBadge, StyleSlate.Render(w.Campaign.Title)))
		for _, objective := range w.Campaign.Objectives {
			status := StyleSlate.Render("○")
			pill := RenderBadge("EM CURSO", "dark")
			if objective.Completed {
				status = StyleGreen.Render("✓")
				pill = RenderBadge("CONCLUÍDO", "green")
			}
			requirement := primaryCampaignRequirement(objective)
			progress := campaignRequirementProgress(requirement)
			gauge := RenderSmoothGauge(progress, 100, 6, "#38BDF8")
			value := formatCampaignRequirement(requirement)
			b.WriteString(fmt.Sprintf("│  %s %-39s  %s  %s %-17s │\n",
				status, StyleText.Render(truncateText(objective.Title, 39)), gauge, pill, StyleSlate.Render(value)))
		}
	}

	// 4. Active Situations Urgent Action Banner
	if len(w.ActiveSituations) > 0 {
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
		b.WriteString("│  " + StylePillRed.Render("⚡ SITUAÇÕES CRÍTICAS & OPORTUNIDADES EM ANDAMENTO") + "  " + StyleSlate.Render("[Pressione 'e' para deliberar]") + "       │\n")
		for _, s := range w.ActiveSituations {
			rem := s.RemainingWeeks()
			remStr := StyleRed.Render(fmt.Sprintf("%d sem", rem))
			if rem > 3 {
				remStr = StyleGold.Render(fmt.Sprintf("%d sem", rem))
			}
			b.WriteString(fmt.Sprintf("│  ► %-44s  %s  Prazo: %-16s │\n",
				StyleGold.Render(s.Title), RenderBadge(s.Category, "purple"), remStr))
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 5. Operating Divisions Performance Grid
	b.WriteString("│  " + StyleTitle.Render("🏢 FILIAIS & SUBSIDIÁRIAS OPERACIONAIS EM ATIVIDADE") + "                                     │\n")
	if corp != nil && len(corp.Divisions) > 0 {
		for i, div := range corp.Divisions {
			stratBadge := RenderBadge("Competitivo", "dark")
			if strings.Contains(string(div.PricingStrategy), "Predatório") || strings.Contains(string(div.PricingStrategy), "Agressivo") {
				stratBadge = RenderBadge("Predatório", "red")
			} else if strings.Contains(string(div.PricingStrategy), "Premium") {
				stratBadge = RenderBadge("Premium", "gold")
			}

			qGauge := RenderSmoothGauge(div.QualityRating, 100, 5, "#34D399")
			b.WriteString(fmt.Sprintf("│  [%d] %-26s  %s  Qualidade: %s  Margem: %-6s │\n",
				i+1, StyleCyan.Render(div.Name), stratBadge, qGauge, StyleGreen.Render(fmt.Sprintf("%5.1f%%", div.ProfitMargin*100))))
		}
	} else {
		b.WriteString("│      Nenhuma divisão ativa. Acesse [3: Divisões] para fundar sua primeira operação.        │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 6. Active R&D Projects
	b.WriteString("│  " + StylePurple.Render("🔬 LABORATÓRIOS & DESCOBERTAS TECNOLÓGICAS EM P&D") + "                                      │\n")
	if corp != nil && len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			pGauge := RenderSmoothGauge(proj.ProgressPct, 100, 7, "#C084FC")
			b.WriteString(fmt.Sprintf("│  • %-26s  Progresso: %s  [%2d sem]  Aporte: %-9s/sem │\n",
				StylePurple.Render(proj.TechName), pGauge, proj.RemainingWeeks, FormatMoney(proj.WeeklyFunding)))
		}
	} else {
		b.WriteString("│      Nenhuma pesquisa ativa. Abra [4: P&D Tech] para financiar inovações disruptivas.       │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 7. Classified Rumors & Market Wire
	b.WriteString("│  " + StyleGold.Render("👁 BASTIDORES, RUMORES & INTELIGÊNCIA COMPETITIVA") + "                                        │\n")
	if len(w.Rumors) > 0 {
		for i, r := range w.Rumors {
			if i >= 2 {
				break
			}
			confBadge := RenderBadge(fmt.Sprintf("%d%% Confiança", r.ConfidencePct), "gold")
			if r.ConfidencePct >= 70 {
				confBadge = RenderBadge(fmt.Sprintf("%d%% Verificado", r.ConfidencePct), "green")
			} else if r.ConfidencePct <= 35 {
				confBadge = RenderBadge(fmt.Sprintf("%d%% Suspeito", r.ConfidencePct), "red")
			}

			b.WriteString(fmt.Sprintf("│  • %-46s  %s  Validade: %2d sem │\n",
				StyleSlate.Render(r.Headline), confBadge, r.ExpiresWeeks))
		}
	} else {
		b.WriteString("│      Nenhum rumor no radar. Acesse [7: Inteligência] para infiltrar agentes em campo.       │\n")
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

func renderCompactDashboard(w *domain.World, cal calendar.Date, width int) string {
	var b strings.Builder
	player, corp, family := w.GetPlayer(), w.GetPlayerCorp(), w.GetPlayerFamily()
	playerName := "Sem protagonista"
	playerPosition := "Dinastia sem liderança ativa"
	wealth := int64(0)
	health, trust := 0, 0
	if player != nil {
		playerName, playerPosition, wealth = player.FullName(), player.PositionTitle, w.GetNetWorth(player.ID)
		health, trust = player.Health, player.PublicTrust
	}
	corpName := "Sem corporação"
	valuation, cash, debt, weeklyNet := int64(0), int64(0), int64(0), int64(0)
	if corp != nil {
		corpName, valuation, cash, debt, weeklyNet = corp.Name, corp.Valuation, corp.Cash, corp.TotalDebt, corp.WeeklyNetIncome
	}
	familyName := "Sem Casa"
	prestige, generations := 0, 0
	if family != nil {
		familyName, prestige, generations = family.Surname, family.Prestige, family.GenerationsCount
	}

	b.WriteString(StyleTitle.Render("◈ CENTRO DE COMANDO") + "  " + StyleGold.Render(cal.ShortString()) + "\n")
	b.WriteString(fmt.Sprintf("%s  %s\n", StyleCyan.Render(playerName), StyleSlate.Render(playerPosition)))
	b.WriteString(fmt.Sprintf("Patrimônio %s  Saúde %d  Confiança %d\n", StyleGold.Render(FormatMoney(wealth)), health, trust))
	b.WriteString("────────────────────────────────────────\n")
	b.WriteString(StyleCyan.Render(corpName) + "\n")
	b.WriteString(fmt.Sprintf("Valuation %s  Caixa %s\n", StyleGold.Render(FormatMoney(valuation)), StyleGreen.Render(FormatMoney(cash))))
	b.WriteString(fmt.Sprintf("Dívida %s  Resultado/sem %s\n", StyleRed.Render(FormatMoney(debt)), StyleGreen.Render(FormatMoney(weeklyNet))))
	b.WriteString(fmt.Sprintf("Casa %s  Prestígio %d  Gerações %d\n", StylePurple.Render(familyName), prestige, generations))
	if w.Tutorial.Enabled && !w.Tutorial.Completed {
		title, lesson := tutorialLesson(w.Tutorial.Step)
		b.WriteString("\n" + StyleCyan.Render("◆ GUIA: "+title) + "\n")
		b.WriteString(truncateText(lesson, 46) + "  " + StylePurple.Render("[Y próximo]") + "\n")
	}
	if len(w.StrategicAlerts) > 0 {
		b.WriteString("\n" + StyleGold.Render("⚠ ALERTAS") + "\n")
		for i, alert := range w.StrategicAlerts {
			if i >= 2 {
				break
			}
			b.WriteString(fmt.Sprintf("! %s\n", truncateText(alert.Message, 46)))
		}
	}
	if rival := leadingRival(w); corp != nil && rival != nil {
		b.WriteString(fmt.Sprintf("\nRival: %s  %s  Tech %d\n", truncateText(rival.Name, 20), FormatMoney(rival.Valuation), rival.TechRating))
	}

	if w.Campaign != nil {
		completed, total := w.Campaign.CompletionCount()
		b.WriteString("\n" + StyleTitle.Render(fmt.Sprintf("◆ MANDATO DA CAMPANHA  %d/%d", completed, total)) + "\n")
		for _, objective := range w.Campaign.Objectives {
			mark := StyleGold.Render("○")
			if objective.Completed {
				mark = StyleGreen.Render("✓")
			}
			requirement := primaryCampaignRequirement(objective)
			b.WriteString(fmt.Sprintf("%s %s  %s\n", mark, truncateText(objective.Title, 34), StyleSlate.Render(formatCampaignRequirement(requirement))))
		}
	}

	b.WriteString("\n" + StyleTitle.Render("PULSO DA SEMANA") + "\n")
	b.WriteString(fmt.Sprintf("Situações %d  Divisões %d  Pesquisas %d  Rumores %d\n",
		len(w.ActiveSituations), divisionCount(corp), rdCount(corp), len(w.Rumors)))
	if len(w.ActiveSituations) > 0 {
		for _, situation := range w.ActiveSituations {
			b.WriteString(fmt.Sprintf("%s %s (%d sem)\n", StyleRed.Render("!"), truncateText(situation.Title, 42), situation.RemainingWeeks()))
			break
		}
	}
	return b.String()
}

func divisionCount(corp *corporation.Corporation) int {
	if corp == nil {
		return 0
	}
	return len(corp.Divisions)
}

func rdCount(corp *corporation.Corporation) int {
	if corp == nil {
		return 0
	}
	return len(corp.ActiveRDProjects)
}

func leadingRival(w *domain.World) *corporation.Corporation {
	var best *corporation.Corporation
	for id, corp := range w.Corporations {
		if id == w.PlayerCorpID || corp == nil || corp.IsBankrupt {
			continue
		}
		if best == nil || corp.Valuation > best.Valuation || (corp.Valuation == best.Valuation && corp.ID < best.ID) {
			best = corp
		}
	}
	return best
}

func tutorialLesson(step int) (string, string) {
	lessons := [][2]string{
		{"Leia o pulso antes de agir", "O painel reúne caixa, dívida, mandato e crises. Avance uma semana com N somente após revisar alertas."},
		{"Construa um motor de caixa", "Abra Divisões [3], invista em capacidade, qualidade e tecnologia; fornecedores limitam produção real."},
		{"Proteja o controle", "Em Corporação [2], acompanhe cap table, dívida e conselho. Capital barato pode custar a companhia."},
		{"Use a bolsa com tese", "Mercados [5] têm fundamentos, volatilidade, ordens limitadas e short. Informação privilegiada cria risco regulatório."},
		{"Transforme informação em vantagem", "Inteligência [7] reduz incerteza; mídia e política [8] mudam agenda, fiscalização e contratos."},
		{"Planeje além do fundador", "Dinastia [6] consolida ações em holding, organiza herdeiros, ramos familiares e sucessão tributária."},
		{"Busque hegemonia sistêmica", "Aquisições, executivos e P&D funcionam juntos. Crescimento sem caixa, integração ou legitimidade cobra seu preço."},
	}
	if step < 0 {
		step = 0
	}
	if step >= len(lessons) {
		step = len(lessons) - 1
	}
	return lessons[step][0], lessons[step][1]
}

func primaryCampaignRequirement(objective campaign.Objective) campaign.Requirement {
	for _, requirement := range objective.Requirements {
		if !requirement.Met {
			return requirement
		}
	}
	if len(objective.Requirements) > 0 {
		return objective.Requirements[len(objective.Requirements)-1]
	}
	return campaign.Requirement{}
}

func campaignRequirementProgress(requirement campaign.Requirement) float64 {
	if requirement.Met || requirement.Target <= 0 {
		return 100
	}
	progress := requirement.Current / requirement.Target * 100
	if requirement.Operator == campaign.AtMost && requirement.Current > 0 {
		progress = requirement.Target / requirement.Current * 100
	}
	if progress < 0 {
		return 0
	}
	if progress > 100 {
		return 100
	}
	return progress
}

func formatCampaignRequirement(requirement campaign.Requirement) string {
	switch requirement.Metric {
	case campaign.MetricValuation, campaign.MetricDebtRepaid:
		return fmt.Sprintf("%s / %s", FormatMoney(int64(requirement.Current)), FormatMoney(int64(requirement.Target)))
	case campaign.MetricBoardApproval, campaign.MetricPlayerOwnership, campaign.MetricTechRating,
		campaign.MetricSecurityRating, campaign.MetricCounterIntelRating:
		return fmt.Sprintf("%.0f / %.0f", requirement.Current, requirement.Target)
	case campaign.MetricPublicCompany, campaign.MetricLargestCorpInSector:
		if requirement.Met {
			return "condição atendida"
		}
		return "condição pendente"
	default:
		return fmt.Sprintf("%.0f / %.0f", requirement.Current, requirement.Target)
	}
}

func truncateText(value string, maxRunes int) string {
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}

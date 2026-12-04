package views

import (
	"fmt"
	"strings"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
)

// RenderDashboard renders the responsive command center.
func RenderDashboard(w *domain.World, cal calendar.Date, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()

	pName := "Sem protagonista"
	pPosition := "Dinastia sem liderança ativa"
	pAge := 0
	pHealth, pTrust := 0, 0
	netWorth := int64(0)
	if player != nil {
		pName = player.FullName()
		pPosition = player.PositionTitle
		pAge = player.Age
		pHealth = player.Health
		pTrust = player.PublicTrust
		netWorth = w.GetNetWorth(player.ID)
	}

	cName, cTicker := "Sem corporação", "—"
	var cash, debt, val, trailingRev, trailingNet int64
	var divisions []corporation.Division
	var rdProjects []corporation.RDProject
	if corp != nil {
		cName, cTicker = corp.Name, corp.Ticker
		cash, debt, val = corp.Cash, corp.TotalDebt, corp.Valuation
		trailingRev, trailingNet = corp.TrailingAnnualRevenue, corp.TrailingAnnualNet
		divisions = corp.Divisions
		rdProjects = corp.ActiveRDProjects
		if trailingRev == 0 {
			trailingRev = corp.AnnualRevenue
			trailingNet = corp.AnnualNetIncome
		}
	}
	margin := 0.0
	if trailingRev > 0 {
		margin = float64(trailingNet) / float64(trailingRev) * 100
	}
	monthRevenue := trailingRev / 12
	monthNet := trailingNet / 12

	monthTitle := cal.ShortString()
	famName, famPrestige, famTrust, famGens := "Sem Casa", 0, int64(0), 0
	if fam != nil {
		famName, famPrestige, famTrust = fam.Surname, fam.Prestige, fam.TrustFundCash
		famGens = fam.GenerationsCount
	}

	status := w.HegemonStatus
	tierName := status.CurrentTier.Title()
	if idx := strings.Index(tierName, " (Tier"); idx >= 0 {
		tierName = tierName[:idx]
	}
	tierLine := fmt.Sprintf("TIER %d · %s", int(status.CurrentTier), tierName)
	scorePct := float64(status.PowerScore) / 10000 * 100

	// ---- Left column -----------------------------------------------------
	leftWidth := width
	rightWidth := width
	stacked := width < 112
	if !stacked {
		gap := 2
		leftWidth = (width - gap) * 58 / 100
		rightWidth = width - gap - leftWidth
	}

	commandBody := []string{
		StyleText.Bold(true).Render(pName) + StyleMuted.Render("  ·  "+pPosition),
		StyleFaint.Render(fmt.Sprintf("Idade %d", pAge)),
		"",
	}
	commandBody = append(commandBody, StatGrid(leftWidth-4, statCols(leftWidth), [][2]string{
		{"Patrimônio líquido", FormatMoney(netWorth)},
		{"Caixa corporativo", FormatMoney(cash)},
		{"Valuation", FormatMoney(val)},
		{"Receita/mês", FormatMoney(monthRevenue)},
		{"Lucro/mês", fmt.Sprintf("%s  %s", FormatMoney(monthNet), StyleFaint.Render(fmt.Sprintf("(%+.1f%%)", margin)))},
		{"Dívida total", FormatMoney(debt)},
		{"Saúde", fmt.Sprintf("%d/100", pHealth)},
		{"Confiança pública", fmt.Sprintf("%d/100", pTrust)},
	})...)
	commandBody = append(commandBody,
		"",
		StyleBorder.Render(strings.Repeat("─", leftWidth-4)),
		fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(cName), StyleFaint.Render(cTicker)),
		fmt.Sprintf("%s %s", StyleGold.Bold(true).Render(tierLine), StyleMuted.Render(fmt.Sprintf("· score %d/10.000", status.PowerScore))),
		Bar(scorePct, 24, fmt.Sprintf("%.0f%%", scorePct)),
		fmt.Sprintf("%s  %s  %s %d", StyleFaint.Render("Casa"), StyleText.Render(famName), StyleFaint.Render("prestígio"), famPrestige),
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("Fundo fiduciário"), FormatMoney(famTrust), StyleFaint.Render("gerações"), fmt.Sprintf("%d", famGens)),
	)
	monthWeeks := 4
	if cal.Month%3 == 0 {
		monthWeeks = 5
	}
	commandBody = append(commandBody,
		StyleMuted.Render(fmt.Sprintf("Ciclo mensal: semana %d/%d · a receita entra no caixa no fechamento (N)", cal.Week, monthWeeks)),
	)
	if w.Tutorial.Enabled && !w.Tutorial.Completed {
		title, lesson := tutorialLesson(w.Tutorial.Step)
		commandBody = append(commandBody, "", StyleGold.Bold(true).Render("GUIA · "+title))
		for _, line := range Wrap(lesson, leftWidth-8) {
			commandBody = append(commandBody, StyleMuted.Render(line))
		}
		commandBody = append(commandBody, StyleKey.Render("Y")+StyleMuted.Render("  próximo passo do guia"))
	}
	left := Panel("COMANDO EXECUTIVO  ·  "+monthTitle, leftWidth, commandBody...)

	// Operations
	opsBody := []string{}
	if corp == nil || len(divisions) == 0 {
		opsBody = append(opsBody, StyleMuted.Render("Nenhuma divisão ativa. Abra 3:Divisões para fundar a primeira operação."))
	} else {
		for i, div := range divisions {
			revenueWeek := div.TrailingRevenue / 52
			if revenueWeek == 0 {
				revenueWeek = div.AnnualCapacity / 52
			}
			opsBody = append(opsBody,
				fmt.Sprintf("%s %s  %s", StyleGold.Bold(true).Render(fmt.Sprintf("[%d]", i+1)), StyleText.Bold(true).Render(div.Name), StyleMuted.Render(string(div.PricingStrategy))),
				fmt.Sprintf("  %s %s   %s %s", StyleFaint.Render("Qualidade"), MiniGauge(div.QualityRating, 7), StyleFaint.Render("Tech"), MiniGauge(div.TechAdvantage, 7)),
				fmt.Sprintf("  %s %s   %s %s", StyleFaint.Render("Marca    "), MiniGauge(div.BrandPower, 7), StyleFaint.Render("Alcance"), MiniGauge(div.DistributionReach, 7)),
				fmt.Sprintf("  %s %s   %s %s   %s %s", StyleFaint.Render("Receita/sem"), FormatMoney(revenueWeek), StyleFaint.Render("Utilização"), Pct(div.CapacityUtilization), StyleFaint.Render("Margem"), Pct(div.ProfitMargin*100)),
			)
		}
	}
	left = append(left, Panel("OPERAÇÕES", leftWidth, opsBody...)...)

	// R&D
	rdBody := []string{}
	if len(rdProjects) == 0 {
		rdBody = append(rdBody, StyleMuted.Render("Nenhuma pesquisa ativa. Abra 4:P&D Tech para financiar uma inovação."))
	} else {
		for _, proj := range rdProjects {
			rdBody = append(rdBody,
				fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(proj.TechName), StyleMuted.Render(fmt.Sprintf("%d semanas restantes", proj.RemainingWeeks))),
				Bar(proj.ProgressPct, 24, fmt.Sprintf("%.0f%%", proj.ProgressPct)),
			)
		}
	}
	left = append(left, Panel("LABORATÓRIO & P&D", leftWidth, rdBody...)...)

	// ---- Right column ----------------------------------------------------
	right := []string{}
	powerBody := []string{
		StyleText.Bold(true).Render(tierLine),
		Bar(scorePct, 24, fmt.Sprintf("%d / 10.000", status.PowerScore)),
		"",
	}
	powerBody = append(powerBody, scoreRow("Financeiro", status.FinancialScore, rightWidth-4))
	powerBody = append(powerBody, scoreRow("Mercado", status.MarketPowerScore, rightWidth-4))
	powerBody = append(powerBody, scoreRow("Política", status.PoliticalClout, rightWidth-4))
	powerBody = append(powerBody, scoreRow("Inteligência", status.IntelPowerScore, rightWidth-4))
	powerBody = append(powerBody, scoreRow("Dinastia", status.DynasticScore, rightWidth-4))

	if w.Campaign != nil && len(w.Campaign.Objectives) > 0 {
		completed, total := w.Campaign.CompletionCount()
		powerBody = append(powerBody, "", StyleBorder.Render(strings.Repeat("─", rightWidth-4)),
			StyleGold.Bold(true).Render(fmt.Sprintf("MANDATO  %d/%d", completed, total))+"  "+StyleMuted.Render(w.Campaign.Title))
		for _, objective := range w.Campaign.Objectives {
			mark := StyleMuted.Render("○")
			if objective.Completed {
				mark = StyleGreen.Render("✓")
			}
			req := primaryCampaignRequirement(objective)
			progress := campaignRequirementProgress(req)
			powerBody = append(powerBody,
				fmt.Sprintf("%s %s", mark, StyleText.Render(Truncate(objective.Title, rightWidth-10))),
				fmt.Sprintf("   %s %s", MiniGauge(progress, 8), StyleFaint.Render(formatCampaignRequirement(req))),
			)
		}
	}
	right = append(right, Panel("PODER & PROPÓSITO", rightWidth, powerBody...)...)

	// Risk panel
	riskBody := []string{}
	if w.Nemesis != nil && !w.Nemesis.IsDefeated {
		nem := w.Nemesis
		riskBody = append(riskBody,
			StyleRed.Bold(true).Render("⚔ ARQUI-RIVAL  ")+StyleText.Render(nem.CEO_Name)+StyleMuted.Render("  ·  "+nem.ArchRivalCorpName),
			fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("hostilidade"), StyleRed.Render(string(nem.HostilityLevel)), StyleFaint.Render("rivalidade"), StyleText.Render(fmt.Sprintf("%d/100", nem.RivalryScore))),
			fmt.Sprintf("%s %s", StyleFaint.Render("Esquema:"), StyleText.Render(Truncate(nem.CurrentScheme, rightWidth-14))),
			Bar(float64(nem.SchemeProgressWeeks)/float64(maxInt(nem.SchemeTotalWeeks, 1))*100, 20, fmt.Sprintf("%d/%d sem", nem.SchemeProgressWeeks, nem.SchemeTotalWeeks)),
		)
		if nem.RecentHostileAction != "" {
			riskBody = append(riskBody, StyleRed.Render("→ ")+StyleMuted.Render(Truncate(nem.RecentHostileAction, rightWidth-8)))
		}
		if nem.RecentPlayerCounterAction != "" {
			riskBody = append(riskBody, StyleGreen.Render("← ")+StyleMuted.Render(Truncate(nem.RecentPlayerCounterAction, rightWidth-8)))
		}
		if nem.TauntQuote != "" {
			riskBody = append(riskBody, StyleMuted.Render("“"+Truncate(nem.TauntQuote, rightWidth-6)+"”"))
		}
	}
	if w.CriminalCase != nil {
		cc := w.CriminalCase
		stage := StyleRed.Bold(true).Render(string(cc.Stage))
		riskBody = append(riskBody,
			fmt.Sprintf("%s %s  %s", StyleRed.Bold(true).Render("⚖"), StyleText.Bold(true).Render(Truncate(cc.Charge, rightWidth-18)), stage),
			fmt.Sprintf("   %s %s  %s %d/100  %s %d/100", StyleFaint.Render("provas"), MiniGauge(float64(cc.Evidence), 6), StyleFaint.Render("defesa"), cc.DefenseQuality, StyleFaint.Render("risco"), w.RelatedPartyRisk),
		)
		if cc.JailedWeeksRemain > 0 {
			riskBody = append(riskBody, StyleRed.Render(fmt.Sprintf("   PRESO: %d semanas restantes", cc.JailedWeeksRemain)))
		}
		if cc.ExileWeeksRemain > 0 {
			riskBody = append(riskBody, StyleGold.Render(fmt.Sprintf("   EXÍLIO: %d semanas restantes", cc.ExileWeeksRemain)))
		}
		riskBody = append(riskBody, "   "+StyleKey.Render("U")+StyleMuted.Render("  sala de defesa criminal"))
	}
	for _, s := range w.ActiveSituations {
		riskBody = append(riskBody,
			fmt.Sprintf("%s %s", StyleGold.Bold(true).Render("▲"), StyleText.Bold(true).Render(Truncate(s.Title, rightWidth-12))),
			fmt.Sprintf("   %s  %s", StyleFaint.Render(fmt.Sprintf("%d semanas restantes", s.RemainingWeeks())), StyleMuted.Render(s.Category)),
		)
	}
	for _, alert := range w.StrategicAlerts {
		alertStyle := StyleFaint
		switch alert.Severity {
		case "crítico":
			alertStyle = StyleRed
		case "alto":
			alertStyle = StyleGold
		}
		riskBody = append(riskBody, StyleMuted.Render("· ")+alertStyle.Render(Truncate(alert.Message, rightWidth-8)))
		if len(riskBody) > 16 {
			break
		}
	}
	if len(riskBody) == 0 {
		riskBody = append(riskBody, StyleMuted.Render("Nenhum alerta crítico. Bom momento para investir em capacidade, qualidade e P&D."))
	}
	right = append(right, Panel("RISCO & OPORTUNIDADE", rightWidth, riskBody...)...)

	// Rumors
	rumorBody := []string{}
	if len(w.Rumors) == 0 {
		rumorBody = append(rumorBody, StyleMuted.Render("Nenhum rumor no radar. Abra 7:Inteligência para infiltrar agentes."))
	} else {
		for i, rumor := range w.Rumors {
			if i >= 3 {
				break
			}
			badge := RenderBadge(fmt.Sprintf("%d%%", rumor.ConfidencePct), "gold")
			if rumor.ConfidencePct >= 70 {
				badge = RenderBadge(fmt.Sprintf("%d%%", rumor.ConfidencePct), "green")
			} else if rumor.ConfidencePct <= 35 {
				badge = RenderBadge(fmt.Sprintf("%d%%", rumor.ConfidencePct), "red")
			}
			headlineWidth := rightWidth - 20
			if headlineWidth < 12 {
				headlineWidth = 12
			}
			rumorBody = append(rumorBody,
				fmt.Sprintf("%s %s  %s", badge, StyleText.Render(Truncate(rumor.Headline, headlineWidth)), StyleMuted.Render(fmt.Sprintf("%d sem", rumor.ExpiresWeeks))),
			)
		}
	}
	right = append(right, Panel("BASTIDORES", rightWidth, rumorBody...)...)

	if stacked {
		return strings.Join(append(left, right...), "\n")
	}
	return strings.Join(JoinColumns(2, left, right), "\n")
}

func scoreRow(label string, value, width int) string {
	pct := float64(value) / 2000 * 100
	if pct > 100 {
		pct = 100
	}
	return fmt.Sprintf("%s %s %s", StyleFaint.Render(Fit(label, 12)), MiniGauge(pct, 8), StyleText.Render(fmt.Sprintf("%4d", value)))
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

func tutorialLesson(step int) (string, string) {
	lessons := [][2]string{
		{"Leia o pulso antes de agir", "A receita entra no caixa no fechamento mensal. Pressione N para avançar 4 semanas e ver o caixa crescer; n avança só uma semana."},
		{"Construa um motor de caixa", "Abra Divisões, invista em capacidade, qualidade e distribuição. Fornecedores limitam a produção real."},
		{"Proteja o controle", "Em Corporação, acompanhe cap table, dívida e conselho. Capital barato pode custar a companhia."},
		{"Use a bolsa com tese", "Mercados têm fundamentos, volatilidade, ordens limitadas e short. Informação privilegiada cria risco regulatório."},
		{"Transforme informação em vantagem", "Inteligência reduz incerteza; mídia e política mudam agenda, fiscalização e contratos."},
		{"Planeje além do fundador", "Dinastia consolida ações em holding, organiza herdeiros, ramos familiares e sucessão tributária."},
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

package views

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderDashboard renders the executive overview command center.
func RenderDashboard(w *domain.World, cal calendar.Date, width int) string {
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

	// Styles
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	cashColor := greenStyle
	if cCash < 0 {
		cashColor = redStyle
	}

	netColor := greenStyle
	if cNet < 0 {
		netColor = redStyle
	}

	b.WriteString("╭─ " + titleStyle.Render("CENTRO DE COMANDO EXECUTIVO // VISÃO GERAL ESTRATÉGICA") + " ─────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  %s: %-25s  %s: %-4d  %s: %-18s │\n",
		grayStyle.Render("PROTAGONISTA"), cyanStyle.Render(pName),
		grayStyle.Render("IDADE"), pAge,
		grayStyle.Render("PATRIMÔNIO PESSOAL"), goldStyle.Render(FormatMoney(pWealth))))

	b.WriteString(fmt.Sprintf("│  %s:  %-25s  %s: %-15s  %s:   %-18s │\n",
		grayStyle.Render("CORPORAÇÃO"), cyanStyle.Render(cName),
		grayStyle.Render("VALUATION"), goldStyle.Render(FormatMoney(cVal)),
		grayStyle.Render("RESERVAS DE CAIXA"), cashColor.Render(FormatMoney(cCash))))

	b.WriteString(fmt.Sprintf("│  %s:  %-25s  %s: %-15s  %s: %-18s │\n",
		grayStyle.Render("DÍVIDA TOTAL"), redStyle.Render(FormatMoney(cDebt)),
		grayStyle.Render("RECEITA/MÊS"), greenStyle.Render(FormatMoney(cRev)),
		grayStyle.Render("LUCRO LÍQUIDO/MÊS"), netColor.Render(FormatMoney(cNet))))

	b.WriteString(fmt.Sprintf("│  %s:     Casa %-17s  %s: %-3d   %s:      %-18s │\n",
		grayStyle.Render("DINASTIA"), purpleStyle.Render(famSurname),
		grayStyle.Render("PRESTÍGIO"), famPrestige,
		grayStyle.Render("FUNDO FIDUCIÁRIO"), goldStyle.Render(FormatMoney(famTrustCash))))

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Indicators Bar with Mini-Progress Bars
	healthBar := RenderProgressBar(float64(pHealth), 100, 8, "#10B981", "#334155")
	techBar := RenderProgressBar(float64(cTech), 100, 8, "#38BDF8", "#334155")
	trustBar := RenderProgressBar(float64(pTrust), 100, 8, "#F59E0B", "#334155")

	b.WriteString(fmt.Sprintf("│  %s: %s  %s: %s  %s: %s  %s: %-3d/100  %s: %-3d/100 │\n",
		grayStyle.Render("SAÚDE"), healthBar,
		grayStyle.Render("TECNOLOGIA"), techBar,
		grayStyle.Render("CONFIANÇA PÚBLICA"), trustBar,
		grayStyle.Render("ACESSO GOV"), cGov,
		grayStyle.Render("SEGURANÇA"), cSecurity))

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Operating Divisions Snapshot
	b.WriteString("│  " + cyanStyle.Render("DIVISÕES OPERACIONAIS & SUBSIDIÁRIAS DO CONGLOMERADO") + "                                    │\n")
	if corp != nil && len(corp.Divisions) > 0 {
		for i, div := range corp.Divisions {
			b.WriteString(fmt.Sprintf("│  • [%d] %-24s  Setor: %-14s  Qualidade: %-4.1f  Tech: %-4.1f  Margem: %s │\n",
				i+1, cyanStyle.Render(div.Name), div.SectorID, div.QualityRating, div.TechAdvantage, greenStyle.Render(fmt.Sprintf("%5.1f%%", div.ProfitMargin*100))))
		}
	} else {
		b.WriteString("│    Nenhuma divisão ativa operando. Abra [3: Divisões] para gerenciar filiais.             │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active R&D Projects
	b.WriteString("│  " + purpleStyle.Render("PROJETOS ATIVOS DE PESQUISA & DESENVOLVIMENTO (P&D)") + "                                      │\n")
	if corp != nil && len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			pBar := RenderProgressBar(proj.ProgressPct, 100, 10, "#A855F7", "#334155")
			b.WriteString(fmt.Sprintf("│  • %-26s  %s  [%2d sem restantes]  Financiamento: %-10s/sem │\n",
				purpleStyle.Render(proj.TechName), pBar, proj.RemainingWeeks, FormatMoney(proj.WeeklyFunding)))
		}
	} else {
		b.WriteString("│    Nenhuma pesquisa em andamento. Abra [4: P&D Tech] para financiar novas descobertas.     │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Priority Intelligence & Breaking Wire
	b.WriteString("│  " + goldStyle.Render("DOSSIÊS DE INTELIGÊNCIA & ALERTAS ESTRATÉGICOS CONFIDENCIAIS") + "                               │\n")
	agency := w.GetPlayerIntel()
	if agency != nil && len(agency.Dossiers) > 0 {
		for i, d := range agency.Dossiers {
			if i >= 2 {
				break
			}
			confBadge := cyanStyle.Render(fmt.Sprintf("[%s]", d.Confidence))
			if d.Confidence == "ALTA" || d.Confidence == "HIGH" || d.Confidence == "VERIFIED" {
				confBadge = greenStyle.Render(fmt.Sprintf("[%s]", d.Confidence))
			}
			b.WriteString(fmt.Sprintf("│  %s %-32s | Probabilidade: %2d%%–%2d%% (%s)            │\n",
				confBadge, goldStyle.Render(d.Title), d.EstimatedProbMin, d.EstimatedProbMax, d.DateStr))
		}
	} else {
		b.WriteString("│    Rede de inteligência sem novos relatórios. Aumente o orçamento em [7: Inteligência].    │\n")
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

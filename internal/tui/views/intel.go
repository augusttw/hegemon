package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderIntel renders the strategic intelligence network, covert operations, and dossiers.
func RenderIntel(w *domain.World, width int) string {
	var b strings.Builder
	agency := w.GetPlayerIntel()
	corp := w.GetPlayerCorp()
	if agency == nil || corp == nil {
		return "Nenhuma rede de inteligência corporativa ativa."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	alloc := agency.Allocation
	ciBar := RenderProgressBar(float64(corp.CounterIntelRating), 100, 8, "#A855F7", "#334155")

	b.WriteString("╭─ " + titleStyle.Render("APARELHO DE INTELIGÊNCIA ESTRATÉGICA & CONTRAESPIONAGEM") + " ─────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  ORÇAMENTO SEMANAL: %-10s  CONTRAINTELIGÊNCIA: %s  AGENTES EM CAMPO: %-2d    │\n",
		goldStyle.Render(FormatMoney(agency.WeeklyBudget)), ciBar, len(agency.ActiveOperations)+2))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 5 Pillars Allocation
	b.WriteString("│  " + purpleStyle.Render("ALOCAÇÃO DE RECURSOS ENTRE OS 5 PILARES DE INTELIGÊNCIA") + "                                   │\n")
	b.WriteString(fmt.Sprintf("│  • Governo & Regulação: %2d%%   • Concorrentes & Megacorps: %2d%%   • Macroeconomia: %2d%%          │\n",
		alloc.GovRegulatory, alloc.CompetitorCorp, alloc.MacroEconomic))
	b.WriteString(fmt.Sprintf("│  • Descobertas de P&D:  %2d%%   • Contrainteligência/Defesa: %2d%%                                │\n",
		alloc.TechDiscovery, alloc.CounterIntel))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Operations
	b.WriteString("│  " + cyanStyle.Render("OPERAÇÕES COVERTAS EM ANDAMENTO") + "                                                            │\n")
	if len(agency.ActiveOperations) > 0 {
		for _, op := range agency.ActiveOperations {
			opBar := RenderProgressBar(float64(op.ProgressWeeks), float64(op.DurationWeeks), 6, "#38BDF8", "#334155")
			b.WriteString(fmt.Sprintf("│  • %-26s  Alvo: %-14s  Progresso: %s  Sucesso: %2d%% │\n",
				purpleStyle.Render(string(op.Type)), op.TargetID, opBar, op.SuccessRate))
		}
	} else {
		b.WriteString("│    Nenhuma operação clandestina ativa. Use os comandos abaixo para deflagrar missões.      │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Intelligence Dossiers
	b.WriteString("│  " + goldStyle.Render("DOSSIÊS DE INFORMAÇÃO INCOMPLETA & RELATÓRIOS PROBABILÍSTICOS") + "                               │\n")
	if len(agency.Dossiers) > 0 {
		for _, rep := range agency.Dossiers {
			confBadge := cyanStyle.Render(fmt.Sprintf("[%s]", rep.Confidence))
			if rep.Confidence == "ALTA" || rep.Confidence == "HIGH" || rep.Confidence == "VERIFIED" {
				confBadge = greenStyle.Render(fmt.Sprintf("[%s]", rep.Confidence))
			}

			b.WriteString(fmt.Sprintf("│  %s %-30s  Probabilidade: %2d%%–%2d%%  Validade: %2d sem   │\n",
				confBadge, goldStyle.Render(rep.Title), rep.EstimatedProbMin, rep.EstimatedProbMax, rep.ExpiresWeeks))
			b.WriteString(fmt.Sprintf("│    Síntese: %-78s │\n", grayStyle.Render(rep.Summary)))
		}
	} else {
		b.WriteString("│    Aguardando coleta de dados dos agentes infiltrados...                                   │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s  %s  %s │\n",
		pillStyle.Render("[E] Espionagem"),
		pillStyle.Render("[S] Escuta Regulatória"),
		pillStyle.Render("[A] Varredura Interna"),
		pillStyle.Render("[+] / [-] Ajustar Verba")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

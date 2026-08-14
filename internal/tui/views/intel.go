package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderIntel renders the strategic intelligence network, covert operations, and classified dossiers.
func RenderIntel(w *domain.World, selectedDossierIdx int, width int) string {
	var b strings.Builder
	agency := w.GetPlayerIntel()
	corp := w.GetPlayerCorp()
	if agency == nil || corp == nil {
		return "Nenhum aparelho de inteligência corporativa ativo."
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

	b.WriteString("╭─ " + titleStyle.Render("APARELHO DE INTELIGÊNCIA ESTRATÉGICA, ESPIONAGEM & DOSSIÊS") + " ────────────────────╮\n")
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
			tName := op.TargetName
			if tName == "" {
				tName = op.TargetID
			}
			b.WriteString(fmt.Sprintf("│  • %-32s Alvo: %-16s  Progresso: %s  Sucesso: %2d%% │\n",
				purpleStyle.Render(string(op.Type)), goldStyle.Render(tName), opBar, op.SuccessRate))
		}
	} else {
		b.WriteString("│    Nenhuma operação clandestina ativa. Use o menu de missões [O] para deflagrar operações. │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Intelligence Dossiers
	b.WriteString("│  " + goldStyle.Render("DOSSIÊS CLASSIFICADOS DE INFORMAÇÃO INCOMPLETA & ANÁLISES PROBABILÍSTICAS") + "                   │\n")
	if len(agency.Dossiers) > 0 {
		for i, rep := range agency.Dossiers {
			prefix := "  "
			if i == selectedDossierIdx {
				prefix = "► "
			}

			confBadge := cyanStyle.Render(fmt.Sprintf("[%s]", rep.Confidence))
			if rep.Confidence == "ALTA" || rep.Confidence == "HIGH" || rep.Confidence == "VERIFIED" {
				confBadge = greenStyle.Render(fmt.Sprintf("[%s]", rep.Confidence))
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %s %-32s  Probabilidade: %2d%%–%2d%%  Validade: %-2dsem │\n",
				prefix, i+1, confBadge, goldStyle.Render(rep.Title), rep.EstimatedProbMin, rep.EstimatedProbMax, rep.ExpiresWeeks))
			b.WriteString(fmt.Sprintf("│      Síntese: %-81s │\n", grayStyle.Render(rep.Summary)))
		}
	} else {
		b.WriteString("│    Aguardando coleta de dados dos agentes e fontes em campo...                             │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s  %s  %s  %s │\n",
		pillStyle.Render("[O] Deflagrar Operação Clandestina"),
		pillStyle.Render("[E] Espionagem de P&D"),
		pillStyle.Render("[A] Caça a Toupeiras"),
		pillStyle.Render("[+] / [-] Verba Semanal"),
		pillStyle.Render("[↑/↓] Navegar Dossiês")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

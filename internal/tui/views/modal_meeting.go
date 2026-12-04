package views

import (
	"fmt"
	"hegemon/internal/domain/meeting"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalMeeting renders the interactive bilateral meeting dialog.
func RenderModalMeeting(m *meeting.Meeting, selectedTopicIdx int, selectedTopicIDs []string, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-68s ║\n", titleStyle.Render("AUDIÊNCIA PRIVADA"), goldStyle.Render(strings.ToUpper(string(m.Category)))))
	b.WriteString(fmt.Sprintf("║  Interlocutor: %-32s  Cargo: %-35s ║\n",
		cyanStyle.Render(m.TargetPersonName), grayStyle.Render(m.TargetRole)))
	b.WriteString(fmt.Sprintf("║  Organização:  %-32s  Local: %-35s ║\n",
		purpleStyle.Render(m.TargetCorpName), grayStyle.Render(m.Location)))

	// Relationship Stats Bar
	tBar := RenderProgressBar(float64(m.Trust+100)/2.0, 100, 6, "#34D399", "#334155")
	rBar := RenderProgressBar(float64(m.Respect), 100, 6, "#38BDF8", "#334155")
	lBar := RenderProgressBar(float64(m.Loyalty), 100, 6, "#F59E0B", "#334155")
	b.WriteString(fmt.Sprintf("║  Confiança: %s  Respeito: %s  Lealdade: %s ║\n", tBar, rBar, lBar))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// If already concluded, show outcome results
	if m.IsConcluded && len(m.OutcomeNarrative) > 0 {
		b.WriteString("║  " + goldStyle.Render("RESULTADO & RESOLUÇÃO DOS ACORDOS TRATADOS NA AUDIÊNCIA:") + "                              ║\n")
		b.WriteString("║                                                                                              ║\n")
		for _, out := range m.OutcomeNarrative {
			b.WriteString(fmt.Sprintf("║  ► %-88s ║\n", greenStyle.Render(out)))
		}
		b.WriteString("║                                                                                              ║\n")
		b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
		b.WriteString("║  " + cyanStyle.Render("[Enter] / [Esc] Encerrar Audiência e Retornar ao Gabinete") + "                                   ║\n")
		b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")
		return b.String()
	}

	b.WriteString("║  " + goldStyle.Render("PAUTA DA REUNIÃO — SELECIONE ATÉ 2 TEMAS ESTRATÉGICOS:") + "                                        ║\n")
	b.WriteString("║                                                                                              ║\n")

	isTopicSelected := func(id string) bool {
		for _, selID := range selectedTopicIDs {
			if selID == id {
				return true
			}
		}
		return false
	}

	for i, t := range m.Topics {
		prefix := "  "
		if i == selectedTopicIdx {
			prefix = "► "
		}

		check := "[ ]"
		if isTopicSelected(t.ID) {
			check = greenStyle.Render("[X]")
		}

		rateColor := greenStyle
		if t.SuccessRate < 50 {
			rateColor = redStyle
		} else if t.SuccessRate < 70 {
			rateColor = goldStyle
		}

		b.WriteString(fmt.Sprintf("║ %s%s %-48s  Custo: %-10s  Chance: %-12s ║\n",
			prefix, check, cyanStyle.Render(t.Title), FormatMoney(t.Cost), rateColor.Render(fmt.Sprintf("%d%%", t.SuccessRate))))
		b.WriteString(fmt.Sprintf("║      %s\n", grayStyle.Render(t.Description)))
		b.WriteString(fmt.Sprintf("║      %s: %-73s ║\n", purpleStyle.Render("Efeito Previsto"), t.EffectsSummary))
		b.WriteString("║                                                                                              ║\n")
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Navegar Pauta  [Space] Marcar/Desmarcar (Máx 2)  [Enter] Conduzir Reunião  [Esc] Sair") + " ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

package views

import (
	"fmt"
	"hegemon/internal/domain/events"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalEvent renders an interactive decision modal dialog.
func RenderModalEvent(ev *events.GameEvent, selectedChoiceIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-68s ║\n", titleStyle.Render("EVENTO CRÍTICO"), goldStyle.Render(strings.ToUpper(ev.Title))))
	b.WriteString(fmt.Sprintf("║  Categoria: %-80s ║\n", purpleStyle.Render(ev.Category)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║                                                                                              ║\n")

	// Wrap description text
	descLines := strings.Split(ev.Description, "\n")
	for _, line := range descLines {
		b.WriteString(fmt.Sprintf("║  %-90s  ║\n", line))
	}
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("DIRETRIZES & OPÇÕES ESTRATÉGICAS DISPONÍVEIS:") + "                                             ║\n")

	for i, choice := range ev.Choices {
		prefix := "  "
		labelRender := choice.Label
		if i == selectedChoiceIdx {
			prefix = "► "
			labelRender = goldStyle.Render(choice.Label)
		}

		b.WriteString(fmt.Sprintf("║ %s[%d] %-83s ║\n", prefix, i+1, labelRender))

		// Show consequences summary
		var effects []string
		if choice.Cost > 0 {
			effects = append(effects, redStyle.Render(fmt.Sprintf("Custo: %s", FormatMoney(choice.Cost))))
		}
		if choice.CashGain > 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Caixa: +%s", FormatMoney(choice.CashGain))))
		}
		if choice.HealthGain != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Saúde: %+d", choice.HealthGain)))
		}
		if choice.PrestigeGain != 0 {
			effects = append(effects, purpleStyle.Render(fmt.Sprintf("Prestígio: %+d", choice.PrestigeGain)))
		}
		if choice.PublicTrustGain != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Confiança: %+d", choice.PublicTrustGain)))
		}
		if choice.GovAccessGain != 0 {
			effects = append(effects, goldStyle.Render(fmt.Sprintf("Acesso Político: %+d", choice.GovAccessGain)))
		}
		if choice.TechBonus != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Tecnologia: %+d", choice.TechBonus)))
		}
		if choice.MarginDelta != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Margem: %+.1f%%", choice.MarginDelta*100)))
		}
		if choice.BoardTension != 0 {
			effects = append(effects, redStyle.Render(fmt.Sprintf("Tensão no Conselho: %+d", choice.BoardTension)))
		}
		if choice.Marry {
			effects = append(effects, purpleStyle.Render("Matrimônio Dinástico"))
		}

		if len(effects) > 0 {
			b.WriteString(fmt.Sprintf("║      %s: %-71s ║\n", grayStyle.Render("Consequências"), strings.Join(effects, ", ")))
		}
		b.WriteString("║                                                                                              ║\n")
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Selecionar Decisão  [Enter] Confirmar & Executar Ação Estratégica") + "                     ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

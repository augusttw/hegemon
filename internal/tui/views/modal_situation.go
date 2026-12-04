package views

import (
	"fmt"
	"hegemon/internal/domain/situation"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalSituation renders the multi-turn systemic situation decision modal.
func RenderModalSituation(sit *situation.Situation, selectedOptionIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-68s ║\n", titleStyle.Render("SITUAÇÃO ESTRATÉGICA"), goldStyle.Render(strings.ToUpper(sit.Title))))
	b.WriteString(fmt.Sprintf("║  Categoria: %-25s  Etapa: %d/%-5d  Prazo: %-28s ║\n",
		purpleStyle.Render(sit.Category), sit.Stage, sit.MaxStages, redStyle.Render(fmt.Sprintf("%d Semanas Restantes", sit.RemainingWeeks()))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Actors
	b.WriteString("║  " + cyanStyle.Render("ATORES & PARTES ENVOLVIDAS:") + "                                                                 ║\n")
	for _, a := range sit.Actors {
		name := a.PersonName
		if name == "" {
			name = a.CorpName
		}
		b.WriteString(fmt.Sprintf("║  • %-30s Cargo/Função: %-22s Postura: %-14s ║\n",
			goldStyle.Render(name), grayStyle.Render(a.RoleTitle), purpleStyle.Render(a.Stance)))
	}
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Context Narrative
	descLines := strings.Split(sit.Context, "\n")
	for _, line := range descLines {
		b.WriteString(fmt.Sprintf("║  %-90s  ║\n", line))
	}
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Known vs Uncertain Intel
	b.WriteString("║  " + greenStyle.Render("INFORMAÇÕES VERIFICADAS (FATOS CONHECIDOS):") + "                                                 ║\n")
	for _, k := range sit.KnownInfo {
		b.WriteString(fmt.Sprintf("║  ✓ %-88s ║\n", grayStyle.Render(k)))
	}
	if len(sit.UncertainInfo) > 0 {
		b.WriteString("║  " + purpleStyle.Render("INTELIGÊNCIA INCERTA & RUMORES:") + "                                                          ║\n")
		for _, u := range sit.UncertainInfo {
			b.WriteString(fmt.Sprintf("║  ? %-88s ║\n", cyanStyle.Render(u)))
		}
	}
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Options
	b.WriteString("║  " + goldStyle.Render("DIRETRIZES & DECISÕES ESTRATÉGICAS DISPONÍVEIS:") + "                                             ║\n")
	for i, opt := range sit.Options {
		prefix := "  "
		labelRender := opt.Label
		if i == selectedOptionIdx {
			prefix = "► "
			labelRender = goldStyle.Render(opt.Label)
		}

		b.WriteString(fmt.Sprintf("║ %s[%d] %-83s ║\n", prefix, i+1, labelRender))
		b.WriteString(fmt.Sprintf("║      %s\n", grayStyle.Render(opt.Description)))

		var effects []string
		if opt.Effects.Cost > 0 {
			effects = append(effects, redStyle.Render(fmt.Sprintf("Custo: %s", FormatMoney(opt.Effects.Cost))))
		}
		if opt.Effects.CashGain > 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Caixa: +%s", FormatMoney(opt.Effects.CashGain))))
		}
		if opt.Effects.TechBonus != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Tecnologia: %+d", opt.Effects.TechBonus)))
		}
		if opt.Effects.GovAccessDelta != 0 {
			effects = append(effects, goldStyle.Render(fmt.Sprintf("Acesso Gov: %+d", opt.Effects.GovAccessDelta)))
		}
		if opt.Effects.BoardApprovalDelta != 0 {
			effects = append(effects, cyanStyle.Render(fmt.Sprintf("Conselho: %+d%%", opt.Effects.BoardApprovalDelta)))
		}
		if opt.Effects.MarginDelta != 0 {
			effects = append(effects, greenStyle.Render(fmt.Sprintf("Margem: %+.1f%%", opt.Effects.MarginDelta*100)))
		}
		if opt.RiskPct > 0 {
			effects = append(effects, redStyle.Render(fmt.Sprintf("Risco: %d%%", opt.RiskPct)))
		}

		if len(effects) > 0 {
			b.WriteString(fmt.Sprintf("║      %s: %-73s ║\n", grayStyle.Render("Impacto Previsto"), strings.Join(effects, ", ")))
		}
		b.WriteString("║                                                                                              ║\n")
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Selecionar Opção  [Enter] Executar Decisão  [Esc] Deliberar Depois") + "                       ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

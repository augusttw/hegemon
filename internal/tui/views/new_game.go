package views

import (
	"fmt"
	"hegemon/internal/data"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderNewGame renders the scenario selector and campaign bootstrap wizard.
func RenderNewGame(content *data.ContentBundle, selectedScenarioIdx int, customPlayerName, customCorpName string, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("\n")
	b.WriteString("  ██╗  ██╗███████╗ ██████╗ ███████╗███╗   ███╗ ██████╗ ███╗   ██╗\n")
	b.WriteString("  ██║  ██║██╔════╝██╔════╝ ██╔════╝████╗ ████║██╔═══██╗████╗  ██║\n")
	b.WriteString("  ███████║█████╗  ██║  ███╗█████╗  ██╔████╔██║██║   ██║██╔██╗ ██║\n")
	b.WriteString("  ██╔══██║██╔══╝  ██║   ██║██╔══╝  ██║╚██╔╝██║██║   ██║██║╚██╗██║\n")
	b.WriteString("  ██║  ██║███████╗╚██████╔╝███████╗██║ ╚═╝ ██║╚██████╔╝██║ ╚████║\n")
	b.WriteString("  ╚═╝  ╚═╝╚══════╝ ╚═════╝ ╚══════╝╚═╝     ╚═╝ ╚═════╝ ╚═╝  ╚═══╝\n")
	b.WriteString("  " + purpleStyle.Render("DINASTIA, CAPITAL & RAZÃO DE ESTADO // SIMULAÇÃO ESTRATÉGICA GLOBAL") + "\n\n")

	b.WriteString("╭─ " + titleStyle.Render("SELEÇÃO DE CENÁRIO HISTÓRICO & INICIALIZAÇÃO DE CAMPANHA") + " ────────────────────────╮\n")

	for i, sc := range content.Scenarios {
		prefix := "  "
		titleRender := cyanStyle.Render(sc.Title)
		if i == selectedScenarioIdx {
			prefix = "► "
			titleRender = goldStyle.Render(sc.Title) + " " + greenStyle.Render("[SELECIONADO]")
		}

		diffStyle := greenStyle
		if sc.Difficulty == "Difícil" || sc.Difficulty == "Hard" {
			diffStyle = goldStyle
		} else if sc.Difficulty == "Muito Difícil" || sc.Difficulty == "Very Hard" {
			diffStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444"))
		}

		b.WriteString(fmt.Sprintf("│ %s[%d] %-36s  Dificuldade: %-15s  Ano: %-4d │\n",
			prefix, i+1, titleRender, diffStyle.Render(sc.Difficulty), sc.Year))
		b.WriteString(fmt.Sprintf("│     %s\n", grayStyle.Render(sc.Description)))
		b.WriteString(fmt.Sprintf("│     Caixa Inicial: %-10s  Valuation: %-10s  Idade: %d anos           │\n",
			greenStyle.Render(FormatMoney(sc.StartingCash)), goldStyle.Render(FormatMoney(sc.InitialCorpValuation)), sc.CharacterAge))

		if len(sc.Objectives) > 0 {
			b.WriteString(fmt.Sprintf("│     Objetivos: %s\n", grayStyle.Render(strings.Join(sc.Objectives, " • "))))
		}
		b.WriteString("│                                                                                            │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + cyanStyle.Render("[↑/↓] Escolher Cenário  [Enter] Fundar Império & Iniciar Simulação  [Q] Sair") + "            │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

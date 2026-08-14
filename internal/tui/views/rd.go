package views

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/research"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderRD renders the technological research tree and project management view.
func RenderRD(w *domain.World, content *data.ContentBundle, selectedTechIdx int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	b.WriteString("╭─ " + titleStyle.Render("PESQUISA & DESENVOLVIMENTO (P&D) // PORTFÓLIO TECNOLÓGICO") + " ──────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  ÍNDICE TECNOLÓGICO: %-10s  PATENTES DESBLOQUEADAS: %-2d  LABORATÓRIOS ATIVOS: %-2d         │\n",
		cyanStyle.Render(fmt.Sprintf("%d/100", corp.TechRating)), len(corp.UnlockedTechIDs), len(corp.ActiveRDProjects)))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Projects
	b.WriteString("│  " + purpleStyle.Render("INICIATIVAS DE PESQUISA EM ANDAMENTO NOS LABORATÓRIOS") + "                                     │\n")
	if len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			pBar := RenderProgressBar(proj.ProgressPct, 100, 10, "#A855F7", "#334155")
			b.WriteString(fmt.Sprintf("│  • %-26s  %s  Restam: %-2d sem  Custo: %-10s/sem │\n",
				purpleStyle.Render(proj.TechName), pBar, proj.RemainingWeeks, goldStyle.Render(FormatMoney(proj.WeeklyFunding))))
		}
	} else {
		b.WriteString("│    Nenhum laboratório de P&D ativo no momento. Selecione uma tecnologia abaixo para iniciar.│\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Available Technologies to Research
	b.WriteString("│  " + goldStyle.Render("ÁRVORE DE DESCOBERTAS & INOVAÇÕES TECNOLÓGICAS") + "                                            │\n")
	availList := make([]research.Technology, 0)
	for _, tech := range content.Technologies {
		if !corp.HasUnlockedTech(tech.ID) {
			availList = append(availList, tech)
		}
	}

	for i, tech := range availList {
		prefix := "  "
		nameRender := tech.Name
		if i == selectedTechIdx {
			prefix = "► "
			nameRender = goldStyle.Render(tech.Name)
		}

		canResearch := w.TechTree.CanResearch(tech.ID, corp.UnlockedTechIDs)
		status := greenStyle.Render("[DISPONÍVEL]")
		if !canResearch {
			status = redStyle.Render("[BLOQUEADO - PRÉ-REQUISITOS]")
		}

		b.WriteString(fmt.Sprintf("│ %s[%d] %-30s  Tier %-1d  Custo: %-10s  Tempo: %-2dsem  %-25s │\n",
			prefix, i+1, nameRender, tech.Tier, goldStyle.Render(FormatMoney(tech.Cost)), tech.DurationWeeks, status))
		b.WriteString(fmt.Sprintf("│     Bônus: Qualidade +%.0f%% | Custo Unitário -%.0f%% | Setor: %-16s                 │\n",
			tech.QualityBonus*100, tech.CostReduction*100, grayStyle.Render(tech.SectorID)))
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s │\n",
		pillStyle.Render("[Enter] Financiar Pesquisa Selecionada"),
		pillStyle.Render("[↑/↓] Navegar Árvore Tecnológica")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

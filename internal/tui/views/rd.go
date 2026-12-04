package views

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/research"
	"strings"
)

// RenderRD renders the technological research tree and project management view.
func RenderRD(w *domain.World, content *data.ContentBundle, selectedTechIdx int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}

	tGauge := RenderSmoothGauge(float64(corp.TechRating), 100, 7, "#38BDF8")

	b.WriteString("╭─ " + StyleTitle.Render("🔬 PESQUISA & DESENVOLVIMENTO (P&D) // MATRIZ TECNOLÓGICA") + " ───────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  ÍNDICE TECNOLÓGICO: %s  PATENTES DESBLOQUEADAS: %-2d  LABS ATIVOS: %-2d      │\n",
		tGauge, len(corp.UnlockedTechIDs), len(corp.ActiveRDProjects)))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Projects
	b.WriteString("│  " + StyleTitle.Render("⚡ INICIATIVAS DE PESQUISA EM ANDAMENTO NOS LABORATÓRIOS") + "                                    │\n")
	if len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			pGauge := RenderSmoothGauge(proj.ProgressPct, 100, 7, "#38BDF8")
			b.WriteString(fmt.Sprintf("│  • %-26s  Progresso: %s  Restam: %-2d sem  Aporte: %-9s/sem │\n",
				StyleText.Render(proj.TechName), pGauge, proj.RemainingWeeks, StyleText.Render(FormatMoney(proj.WeeklyFunding))))
		}
	} else {
		b.WriteString("│      Nenhum projeto em andamento. Selecione uma tecnologia abaixo para iniciar o estudo.   │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Available Technologies to Research
	b.WriteString("│  " + StyleTitle.Render("📜 ÁRVORE DE DESCOBERTAS & INOVAÇÕES TECNOLÓGICAS DISRUPTIVAS") + "                               │\n")
	availList := make([]research.Technology, 0)
	for _, tech := range content.Technologies {
		if !corp.HasUnlockedTech(tech.ID) {
			availList = append(availList, tech)
		}
	}

	for i, tech := range availList {
		prefix := "  "
		nameRender := StyleText.Render(tech.Name)
		if i == selectedTechIdx {
			prefix = "► "
			nameRender = StyleCyan.Render(tech.Name)
		}

		canResearch := w.TechTree.CanResearch(tech.ID, corp.UnlockedTechIDs)
		statusBadge := RenderBadge("DISPONÍVEL", "green")
		if !canResearch {
			statusBadge = RenderBadge("PRÉ-REQUISITOS PENDENTES", "red")
		}

		tierBadge := RenderBadge(fmt.Sprintf("Tier %d", tech.Tier), "dark")

		b.WriteString(fmt.Sprintf("│ %s[%d] %-28s  %s  Custo: %-9s  Duração: %2d sem  %-22s │\n",
			prefix, i+1, nameRender, tierBadge, StyleText.Render(FormatMoney(tech.Cost)), tech.DurationWeeks, statusBadge))
		b.WriteString(fmt.Sprintf("│     Impacto: Qualidade +%.0f%% | Custo Unitário -%.0f%% | Setor: %-26s │\n",
			tech.QualityBonus*100, tech.CostReduction*100, StyleSlate.Render(tech.SectorID)))
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s │\n",
		StylePillActive.Render("[Enter] Financiar Pesquisa Selecionada"),
		StylePillDark.Render("[↑/↓] Navegar Árvore Tecnológica")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

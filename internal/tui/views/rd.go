package views

import (
	"fmt"
	"strings"

	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/research"
)

// RenderRD renders the technology tree and active research projects.
func RenderRD(w *domain.World, content *data.ContentBundle, selectedTechIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}

	var b strings.Builder
	head := StatGrid(width-4, statCols(width), [][2]string{
		{"Índice tecnológico", fmt.Sprintf("%d/100", corp.TechRating)},
		{"Patentes", fmt.Sprintf("%d", len(corp.UnlockedTechIDs))},
		{"Projetos ativos", fmt.Sprintf("%d", len(corp.ActiveRDProjects))},
		{"Pesquisa/mês", FormatMoney(monthlyRDCost(corp))},
	})
	b.WriteString(strings.Join(Panel("PESQUISA & DESENVOLVIMENTO", width, head...), "\n"))

	active := []string{}
	if len(corp.ActiveRDProjects) == 0 {
		active = append(active, StyleMuted.Render("Nenhum projeto em andamento. Selecione uma tecnologia abaixo e pressione Enter."))
	}
	for _, proj := range corp.ActiveRDProjects {
		active = append(active,
			fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(proj.TechName), StyleFaint.Render(fmt.Sprintf("%d semanas restantes", proj.RemainingWeeks))),
			Bar(proj.ProgressPct, 24, fmt.Sprintf("%.0f%%", proj.ProgressPct)),
			fmt.Sprintf("   %s %s", StyleFaint.Render("aporte semanal"), FormatMoney(proj.WeeklyFunding)),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("PROJETOS ATIVOS", width, active...), "\n"))

	available := make([]research.Technology, 0)
	for _, tech := range content.Technologies {
		if !corp.HasUnlockedTech(tech.ID) {
			available = append(available, tech)
		}
	}
	treeBody := []string{}
	if len(available) == 0 {
		treeBody = append(treeBody, StyleMuted.Render("Todas as tecnologias conhecidas já foram desbloqueadas."))
	}
	for i, tech := range available {
		if i >= 18 {
			treeBody = append(treeBody, StyleMuted.Render(fmt.Sprintf("… e mais %d tecnologias", len(available)-i)))
			break
		}
		cursor := "  "
		name := StyleText.Render(tech.Name)
		if i == selectedTechIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(tech.Name)
		}
		canResearch := w.TechTree.CanResearch(tech.ID, corp.UnlockedTechIDs)
		status := RenderBadge("disponível", "green")
		if !canResearch {
			status = RenderBadge("bloqueada", "red")
		}
		treeBody = append(treeBody,
			fmt.Sprintf("%s%s  %s  %s  %s", cursor, name, RenderBadge(fmt.Sprintf("T%d", tech.Tier), "dark"), status, StyleFaint.Render(FormatMoney(tech.Cost)+" · "+fmt.Sprintf("%d sem", tech.DurationWeeks))),
			fmt.Sprintf("   %s %s  %s %s  %s %s", StyleFaint.Render("qualidade"), StyleGreen.Render(fmt.Sprintf("+%.0f%%", tech.QualityBonus*100)), StyleFaint.Render("custo"), StyleGreen.Render(fmt.Sprintf("-%.0f%%", tech.CostReduction*100)), StyleFaint.Render("setor"), StyleMuted.Render(rdSector(tech.SectorID))),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("ÁRVORE TECNOLÓGICA", width, treeBody...), "\n"))

	actions := []string{StyleKey.Render("↑/↓") + StyleMuted.Render("  navegar   ") + StyleKey.Render("Enter") + StyleMuted.Render("  financiar pesquisa selecionada")}
	b.WriteString("\n" + strings.Join(Panel("AÇÕES", width, actions...), "\n"))
	return b.String()
}

func rdSector(id string) string {
	if id == "" {
		return "pesquisa geral"
	}
	return sectorLabel(id)
}

func monthlyRDCost(corp *corporation.Corporation) int64 {
	total := int64(0)
	for _, project := range corp.ActiveRDProjects {
		total += project.WeeklyFunding * 4
	}
	return total
}

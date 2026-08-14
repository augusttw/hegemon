package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderDivisions renders operational business divisions and products.
func RenderDivisions(w *domain.World, selectedIndex int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	b.WriteString("╭─ " + titleStyle.Render("DIVISÕES OPERACIONAIS & FILIAIS DO CONGLOMERADO") + " ────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  TOTAL DE FILIAIS: %-2d  FORÇA DE TRABALHO: %-8s  FOLHA DE PAGAMENTO/MÊS: %-16s │\n",
		len(corp.Divisions), fmt.Sprintf("%d func.", corp.CalculateTotalEmployees()), goldStyle.Render(FormatMoney(int64(corp.CalculateTotalEmployees()*4000)))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(corp.Divisions) == 0 {
		b.WriteString("│  Nenhuma filial operacional ativa.                                                         │\n")
	} else {
		for i, div := range corp.Divisions {
			prefix := "  "
			nameRender := cyanStyle.Render(div.Name)
			if i == selectedIndex {
				prefix = "► "
				nameRender = goldStyle.Render(div.Name) + " " + pillStyle.Render("SELECIONADA")
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-36s  Setor: %-16s  Equipe: %-6d │\n",
				prefix, i+1, nameRender, grayStyle.Render(div.SectorID), div.EmployeeCount))

			qBar := RenderProgressBar(div.QualityRating, 100, 6, "#10B981", "#334155")
			tBar := RenderProgressBar(div.TechAdvantage, 100, 6, "#38BDF8", "#334155")
			bBar := RenderProgressBar(div.BrandPower, 100, 6, "#F59E0B", "#334155")
			rBar := RenderProgressBar(div.DistributionReach, 100, 6, "#A855F7", "#334155")

			b.WriteString(fmt.Sprintf("│     Qualidade: %s  Tech: %s  Marca: %s  Alcance: %s │\n",
				qBar, tBar, bBar, rBar))
			b.WriteString(fmt.Sprintf("│     Margem Líquida Operacional: %-12s  Receita Semanal Média: %-18s     │\n",
				greenStyle.Render(fmt.Sprintf("%.1f%%", div.ProfitMargin*100)), greenStyle.Render(FormatMoney(div.Revenue))))

			if len(div.Products) > 0 {
				b.WriteString("│     Produtos Ativos: ")
				for _, prod := range div.Products {
					b.WriteString(fmt.Sprintf("[%s: $%.0f (Custo $%.0f, Q %.0f)] ", cyanStyle.Render(prod.Name), prod.UnitPrice, prod.UnitCost, prod.Quality))
				}
				b.WriteString("\n")
			}
			b.WriteString("│                                                                                            │\n")
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  AÇÕES DE INVESTIMENTO (Na Divisão Selecionada):                                           │\n")
	b.WriteString(fmt.Sprintf("│  %s  %s  %s  %s │\n",
		pillStyle.Render("[Q] Aumentar Qualidade ($10M)"),
		pillStyle.Render("[T] Elevar Tecnologia ($10M)"),
		pillStyle.Render("[M] Campanha de Marca ($10M)"),
		pillStyle.Render("[E] Expandir Distribuição ($10M)")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

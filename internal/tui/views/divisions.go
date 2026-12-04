package views

import (
	"fmt"
	"hegemon/internal/domain"
	"sort"
	"strings"
)

// RenderDivisions renders operational business divisions and products.
func RenderDivisions(w *domain.World, selectedIndex int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}

	b.WriteString("╭─ " + StyleTitle.Render("🏭 FILIAIS OPERACIONAIS, PLANTAS GLOBAIS & PRODUTOS") + " ─────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  TOTAL DE FILIAIS: %-2d  FORÇA DE TRABALHO: %-8s  FOLHA SALARIAL/MÊS: %-18s │\n",
		len(corp.Divisions), fmt.Sprintf("%d func.", corp.CalculateTotalEmployees()), StyleGold.Render(FormatMoney(int64(corp.CalculateTotalEmployees()*4000)))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(corp.Divisions) == 0 {
		b.WriteString("│      Nenhuma filial operacional ativa. Pressione [I] para inaugurar sua primeira fábrica.   │\n")
	} else {
		for i, div := range corp.Divisions {
			prefix := "  "
			nameRender := StyleText.Render(div.Name)
			if i == selectedIndex {
				prefix = "► "
				nameRender = StyleCyan.Render(div.Name) + " " + RenderBadge("SELECIONADA", "dark")
			}

			countryName := div.CountryID
			if c, ok := w.Countries[div.CountryID]; ok {
				countryName = fmt.Sprintf("%s (%s)", c.Name, c.Tag)
			}

			stratBadge := RenderBadge("Competitivo", "dark")
			if strings.Contains(string(div.PricingStrategy), "Predatório") || strings.Contains(string(div.PricingStrategy), "Agressivo") {
				stratBadge = RenderBadge("Predatório (-25%)", "red")
			} else if strings.Contains(string(div.PricingStrategy), "Premium") {
				stratBadge = RenderBadge("Premium (+30%)", "gold")
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-34s  País: %-18s  Setor: %-12s │\n",
				prefix, i+1, nameRender, StyleText.Render(countryName), StyleSlate.Render(div.SectorID)))

			qGauge := RenderSmoothGauge(div.QualityRating, 100, 5, "#38BDF8")
			tGauge := RenderSmoothGauge(div.TechAdvantage, 100, 5, "#38BDF8")
			bGauge := RenderSmoothGauge(div.BrandPower, 100, 5, "#38BDF8")
			rGauge := RenderSmoothGauge(div.DistributionReach, 100, 5, "#38BDF8")

			b.WriteString(fmt.Sprintf("│     Qualidade: %s  Tech: %s  Marca: %s  Alcance: %s │\n",
				qGauge, tGauge, bGauge, rGauge))
			b.WriteString(fmt.Sprintf("│     Margem: %-8s  Preço: %-22s  Receita Semanal: %-14s │\n",
				StyleGreen.Render(fmt.Sprintf("%.1f%%", div.ProfitMargin*100)),
				stratBadge,
				StyleGreen.Render(FormatMoney(div.Revenue))))
			if len(div.InputRequirements) > 0 {
				inputs := make([]string, 0, len(div.InputRequirements))
				for input := range div.InputRequirements {
					inputs = append(inputs, input)
				}
				sort.Strings(inputs)
				inventory := make([]string, 0, len(inputs))
				for _, input := range inputs {
					weeks := div.InputInventory[input] / div.InputRequirements[input]
					inventory = append(inventory, fmt.Sprintf("%s %.1f sem", input, weeks))
				}
				utilStyle := StyleGreen
				if div.CapacityUtilization < 80 {
					utilStyle = StyleRed
				}
				b.WriteString(fmt.Sprintf("│     Produção: %-8s  Estoques: %-58s │\n",
					utilStyle.Render(fmt.Sprintf("%.0f%%", div.CapacityUtilization)), StyleSlate.Render(strings.Join(inventory, " • "))))
			}

			if len(div.Products) > 0 {
				b.WriteString("│     Linha de Produtos: ")
				for _, prod := range div.Products {
					b.WriteString(fmt.Sprintf("[%s: $%.0f (Custo $%.0f)] ", StyleCyan.Render(prod.Name), prod.UnitPrice, prod.UnitCost))
				}
				b.WriteString("\n")
			}
			b.WriteString("│                                                                                            │\n")
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  AÇÕES ESTRATÉGICAS DE EXPANSÃO & GESTÃO DA FILIAL:                                       │\n")
	b.WriteString(fmt.Sprintf("│  %s  %s  %s  %s │\n",
		StylePillActive.Render("[C / Enter] Estúdio de Capex"),
		StylePillDark.Render("[P] Estratégia de Preço"),
		StylePillDark.Render("[I] Nova Filial Internacional"),
		StylePillDark.Render("[S] Diversificar Fornecedor")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

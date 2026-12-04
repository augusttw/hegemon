package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderDivisions renders the operating divisions, capacity, supply and
// product lines.
func RenderDivisions(w *domain.World, selectedIndex int, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}
	employees := corp.CalculateTotalEmployees()
	monthPayroll := int64(employees) * 4000

	var b strings.Builder
	head := StatGrid(width-4, statCols(width), [][2]string{
		{"Divisões", fmt.Sprintf("%d", len(corp.Divisions))},
		{"Funcionários", fmt.Sprintf("%d", employees)},
		{"Folha/mês", FormatMoney(monthPayroll)},
		{"Receita/mês", FormatMoney(corp.TrailingAnnualRevenue / 12)},
	})
	b.WriteString(strings.Join(Panel("OPERAÇÕES & CAPACIDADE", width, head...), "\n"))

	body := []string{}
	if len(corp.Divisions) == 0 {
		body = append(body, StyleMuted.Render("Nenhuma divisão ativa. Pressione I para inaugurar a primeira operação."))
	} else {
		for i, div := range corp.Divisions {
			cursor := "  "
			name := StyleText.Bold(true).Render(div.Name)
			if i == selectedIndex {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(div.Name) + " " + RenderBadge("selecionada", "gold")
			}
			country := countryName(w, div.CountryID)
			strategy := RenderBadge("competitivo", "dark")
			if strings.Contains(string(div.PricingStrategy), "Predatório") || strings.Contains(string(div.PricingStrategy), "Agressivo") {
				strategy = RenderBadge("predatório", "red")
			} else if strings.Contains(string(div.PricingStrategy), "Premium") {
				strategy = RenderBadge("premium", "gold")
			}
			weeklyRevenue := div.TrailingRevenue / 52
			if weeklyRevenue == 0 {
				weeklyRevenue = div.AnnualCapacity / 52
			}
			utilStyle := StyleGreen
			if div.CapacityUtilization < 80 {
				utilStyle = StyleGold
			}
			if div.CapacityUtilization < 40 {
				utilStyle = StyleRed
			}

			demandWeek := int64(0)
			if m := w.Markets[marketKey(div.CountryID, div.SectorID)]; m != nil {
				demandWeek = int64(float64(m.AnnualMarketSize) / 52 * (m.MarketShares[corp.ID] / 100))
			}
			body = append(body,
				fmt.Sprintf("%s[%d] %s  ·  %s  ·  %s", cursor, i+1, name, StyleFaint.Render(country), strategy),
				fmt.Sprintf("    %s %s  %s %s  %s %s  %s %s",
					StyleFaint.Render("Qualidade"), MiniGauge(div.QualityRating, 7),
					StyleFaint.Render("Tech"), MiniGauge(div.TechAdvantage, 7),
					StyleFaint.Render("Marca"), MiniGauge(div.BrandPower, 7),
					StyleFaint.Render("Alcance"), MiniGauge(div.DistributionReach, 7)),
				fmt.Sprintf("    %s %s  %s %s  %s %s  %s %s",
					StyleFaint.Render("Receita/sem"), FormatMoney(weeklyRevenue),
					StyleFaint.Render("Demanda/sem"), FormatMoney(demandWeek),
					StyleFaint.Render("Capacidade/ano"), FormatMoney(div.AnnualCapacity),
					StyleFaint.Render("Margem"), Pct(div.ProfitMargin*100)),
				fmt.Sprintf("    %s %s  %s %s", StyleFaint.Render("Utilização"), utilStyle.Render(fmt.Sprintf("%.0f%%", div.CapacityUtilization)), StyleFaint.Render("leitura"), StyleMuted.Render(capacityHint(demandWeek, div.AnnualCapacity, div.CapacityUtilization))),
			)
			if len(div.InputRequirements) > 0 {
				inputs := make([]string, 0, len(div.InputRequirements))
				for input := range div.InputRequirements {
					inputs = append(inputs, input)
				}
				sort.Strings(inputs)
				parts := make([]string, 0, len(inputs))
				for _, input := range inputs {
					weeks := 0.0
					if div.InputRequirements[input] > 0 {
						weeks = div.InputInventory[input] / div.InputRequirements[input]
					}
					parts = append(parts, fmt.Sprintf("%s %.1f sem", input, weeks))
				}
				body = append(body, "    "+StyleFaint.Render("Insumos: ")+StyleMuted.Render(strings.Join(parts, "  ·  ")))
			}
			if len(div.Products) > 0 {
				products := make([]string, 0, len(div.Products))
				for _, prod := range div.Products {
					products = append(products, fmt.Sprintf("%s $%.0f (custo $%.0f)", Truncate(prod.Name, 30), prod.UnitPrice, prod.UnitCost))
				}
				body = append(body, "    "+StyleFaint.Render("Produtos: ")+StyleMuted.Render(strings.Join(products, "  ·  ")))
			}
			body = append(body, "")
		}
	}
	b.WriteString("\n" + strings.Join(Panel("DIVISÕES OPERACIONAIS", width, body...), "\n"))

	actions := []string{
		StyleKey.Render("C / Enter") + StyleMuted.Render("  capex e expansão"),
		StyleKey.Render("P") + StyleMuted.Render("  estratégia de preço"),
		StyleKey.Render("I") + StyleMuted.Render("  nova filial internacional"),
		StyleKey.Render("S") + StyleMuted.Render("  diversificar fornecedor"),
	}
	b.WriteString("\n" + strings.Join(Panel("AÇÕES", width, actions...), "\n"))
	return b.String()
}

func capacityHint(demandWeek, annualCapacity int64, utilization float64) string {
	capacityWeek := annualCapacity / 52
	if demandWeek <= 0 {
		return "sem demanda mapeada; invista em marca ou expanda para outro mercado"
	}
	if utilization < 70 {
		return "produção travada por insumos; renegocie contratos de fornecimento"
	}
	if capacityWeek > 0 && demandWeek < capacityWeek/2 {
		return "capacidade ociosa; invista em marca, qualidade ou novos mercados"
	}
	if capacityWeek > 0 && demandWeek > capacityWeek {
		return "demanda acima da capacidade; um novo aporte de capex destrava receita"
	}
	return "operação equilibrada"
}

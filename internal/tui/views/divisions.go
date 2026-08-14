package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderDivisions renders operational business divisions and products.
func RenderDivisions(w *domain.World, selectedIndex int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "No active player corporation."
	}

	b.WriteString("╭─ OPERATING DIVISIONS & SUBSIDIARY ENTERPRISES ─────────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  TOTAL DIVISIONS: %-2d  TOTAL WORKFORCE: %-8d  MONTHLY PAYROLL: %-15s            │\n",
		len(corp.Divisions), corp.CalculateTotalEmployees(), FormatMoney(int64(corp.CalculateTotalEmployees()*4000))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(corp.Divisions) == 0 {
		b.WriteString("│  No active operating divisions.                                                            │\n")
	} else {
		for i, div := range corp.Divisions {
			prefix := "  "
			if i == selectedIndex {
				prefix = "► "
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-28s  Sector: %-16s  Staff: %-6d Employees │\n",
				prefix, i+1, div.Name, div.SectorID, div.EmployeeCount))
			b.WriteString(fmt.Sprintf("│     Quality: %-4.1f/100  Tech: %-4.1f/100  Brand: %-4.1f/100  Reach: %-4.1f/100  Margin: %-4.1f%% │\n",
				div.QualityRating, div.TechAdvantage, div.BrandPower, div.DistributionReach, div.ProfitMargin*100))

			if len(div.Products) > 0 {
				b.WriteString("│     Products: ")
				for _, prod := range div.Products {
					b.WriteString(fmt.Sprintf("[%s: $%.0f (Cost $%.0f, Q %.1f)] ", prod.Name, prod.UnitPrice, prod.UnitCost, prod.Quality))
				}
				b.WriteString("\n")
			}
			b.WriteString("│                                                                                            │\n")
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  INVESTMENT ACTIONS (Selected Division):                                                   │\n")
	b.WriteString("│  [q] Boost Quality ($10M)  [t] Upgrade Tech ($10M)  [m] Brand Campaign ($10M)  [e] Reach   │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

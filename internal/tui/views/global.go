package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderGlobal renders sovereign nation states and international geopolitical relations.
func RenderGlobal(w *domain.World, width int) string {
	var b strings.Builder

	b.WriteString("╭─ " + StyleTitle.Render("🌐 ESTADOS SOBERANOS & GEOPOLÍTICA DIPLOMÁTICA INTERNACIONAL") + " ─────────────╮\n")
	b.WriteString("│  " + StyleTitle.Render("PANORAMA DAS NAÇÕES SOBERANAS DO MUNDO") + "                                                   │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	for _, country := range w.Countries {
		econ := w.Economies[country.ID]
		gdpStr := FormatMoney(country.GDP)
		if econ != nil {
			gdpStr = FormatMoney(econ.GDP)
		}

		sGauge := RenderSmoothGauge(float64(country.Stability), 100, 5, "#38BDF8")
		b.WriteString(fmt.Sprintf("│  • %-24s (%s)  Capital: %-12s  Pop: %-4dM  PIB: %-9s  Estabilidade: %s │\n",
			StyleText.Render(country.Name), StyleSlate.Render(country.Tag), country.Capital, country.Population/1000000, StyleText.Render(gdpStr), sGauge))
		b.WriteString(fmt.Sprintf("│    Cultura: %-14s  Alíquota Tributária: %-4.1f%%  Setores: %-32s │\n",
			StyleSlate.Render(country.Culture), country.BaseTaxRate*100, StyleSlate.Render(strings.Join(country.KeySectors, ", "))))
		b.WriteString(fmt.Sprintf("│    %s\n", StyleSlate.Render(country.Description)))
		b.WriteString("│                                                                                            │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + StyleTitle.Render("🤝 TRATADOS BILATERAIS, LIVRE COMÉRCIO & SANÇÕES ECONÔMICAS") + "                                  │\n")
	for key, dip := range w.Diplomacy {
		tradeBadge := RenderBadge("Tarifas Normais", "dark")
		if dip.FreeTradePact {
			tradeBadge = RenderBadge("Livre Comércio (Tarifa Zero)", "green")
		}
		if dip.SanctionsActive {
			tradeBadge = RenderBadge("Sanções Econômicas Ativas", "red")
		}
		b.WriteString(fmt.Sprintf("│  [%-22s]  Relação Diplomática: %+3d/100  Status: %-25s │\n",
			StyleText.Render(key), dip.RelationScore, tradeBadge))
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

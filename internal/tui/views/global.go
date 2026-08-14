package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderGlobal renders sovereign nation states and international geopolitical relations.
func RenderGlobal(w *domain.World, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╭─ " + titleStyle.Render("ESTADOS SOBERANOS & GEOPOLÍTICA DIPLOMÁTICA INTERNACIONAL") + " ────────────────────────╮\n")
	b.WriteString("│  " + cyanStyle.Render("PANORAMA DAS NAÇÕES SOBERANAS DO MUNDO") + "                                                   │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	for _, country := range w.Countries {
		econ := w.Economies[country.ID]
		gdpStr := FormatMoney(country.GDP)
		if econ != nil {
			gdpStr = FormatMoney(econ.GDP)
		}

		sBar := RenderProgressBar(float64(country.Stability), 100, 6, "#34D399", "#334155")
		b.WriteString(fmt.Sprintf("│  • %-24s (%s)  Capital: %-12s  Pop: %-4dM  PIB: %-10s  Estabilidade: %s │\n",
			goldStyle.Render(country.Name), cyanStyle.Render(country.Tag), country.Capital, country.Population/1000000, greenStyle.Render(gdpStr), sBar))
		b.WriteString(fmt.Sprintf("│    Cultura: %-14s  Alíquota Tributária: %-4.1f%%  Setores-Chave: %-28s │\n",
			purpleStyle.Render(country.Culture), country.BaseTaxRate*100, grayStyle.Render(strings.Join(country.KeySectors, ", "))))
		b.WriteString(fmt.Sprintf("│    %s\n", grayStyle.Render(country.Description)))
		b.WriteString("│                                                                                            │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("TRATADOS BILATERAIS, LIVRE COMÉRCIO & SANÇÕES ECONÔMICAS") + "                                  │\n")
	for key, dip := range w.Diplomacy {
		tradeStr := grayStyle.Render("Tarifas Normais")
		if dip.FreeTradePact {
			tradeStr = greenStyle.Render("★ Acordo de Livre Comércio (Tarifa Zero)")
		}
		if dip.SanctionsActive {
			tradeStr = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444")).Render("⚠ Sanções Econômicas Ativas")
		}
		b.WriteString(fmt.Sprintf("│  [%-22s]  Relação Diplomática: %+3d/100  Status: %-25s │\n",
			cyanStyle.Render(key), dip.RelationScore, tradeStr))
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

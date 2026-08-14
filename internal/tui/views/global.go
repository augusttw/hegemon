package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderGlobal renders sovereign nation states and international geopolitical relations.
func RenderGlobal(w *domain.World, width int) string {
	var b strings.Builder

	b.WriteString("╭─ SOVEREIGN NATIONS & GEOPOLITICAL DIPLOMACY ───────────────────────────────────────────────╮\n")
	b.WriteString("│  SOVEREIGN NATION STATES                                                                   │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	for _, country := range w.Countries {
		econ := w.Economies[country.ID]
		gdpStr := FormatMoney(country.GDP)
		if econ != nil {
			gdpStr = FormatMoney(econ.GDP)
		}

		b.WriteString(fmt.Sprintf("│  • %-22s (%s)  Capital: %-12s  Pop: %-4dM  GDP: %-10s  Stability: %-2d%% │\n",
			country.Name, country.Tag, country.Capital, country.Population/1000000, gdpStr, country.Stability))
		b.WriteString(fmt.Sprintf("│    Culture: %-14s  Tax Rate: %-4.1f%%  Key Sectors: %-32s    │\n",
			country.Culture, country.BaseTaxRate*100, strings.Join(country.KeySectors, ", ")))
		b.WriteString(fmt.Sprintf("│    %s\n", country.Description))
		b.WriteString("│                                                                                            │\n")
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  BILATERAL DIPLOMATIC ACCORDS & FREE TRADE TREATIES                                        │\n")
	for key, dip := range w.Diplomacy {
		tradeStr := "Standard Tariffs"
		if dip.FreeTradePact {
			tradeStr = "★ Free Trade Pact"
		}
		if dip.SanctionsActive {
			tradeStr = "⚠ Sanctions Active"
		}
		b.WriteString(fmt.Sprintf("│  [%-18s]  Relations: %+3d/100  Status: %-25s              │\n",
			key, dip.RelationScore, tradeStr))
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

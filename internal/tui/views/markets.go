package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderMarkets renders sector market share competition and macro cycles.
func RenderMarkets(w *domain.World, selectedSectorIdx int, width int) string {
	var b strings.Builder
	pCorp := w.GetPlayerCorp()
	countryID := "country_aethelgard"
	if pCorp != nil {
		countryID = pCorp.CountryID
	}

	econ := w.Economies[countryID]

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╭─ " + titleStyle.Render("MERCADOS INDUSTRIAIS & CONTESTABILIDADE SETORIAL") + " ──────────────────────────────╮\n")
	if econ != nil {
		b.WriteString(fmt.Sprintf("│  ECONOMIA DOMÉSTICA: %-18s  PIB: %-10s  CRESCIMENTO: %-5.1f%%  FASE: %-14s │\n",
			cyanStyle.Render(countryID), goldStyle.Render(FormatMoney(econ.GDP)), econ.GDPGrowthRate*100, purpleStyle.Render(string(econ.MacroCycle))))
		b.WriteString(fmt.Sprintf("│  INFLAÇÃO: %-5.1f%%  TAXA BÁSICA (BANCO CENTRAL): %-5.2f%%  DESEMPREGO: %-5.1f%%  CONFIANÇA: %-4.0f/100 │\n",
			econ.InflationRate*100, econ.CentralBankRate*100, econ.UnemploymentRate*100, econ.ConsumerConfidence))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Markets Breakdown in country
	b.WriteString("│  " + goldStyle.Render("DISPUTA DE MARKET SHARE POR SETOR ESTRATÉGICO") + "                                             │\n")
	for key, m := range w.Markets {
		if m.CountryID != countryID {
			continue
		}

		b.WriteString(fmt.Sprintf("│  SETOR: %-26s  TAMANHO ANUAL: %-10s  CRESCIMENTO: %-4.1f%%  REGULAÇÃO: %-3.0f%% │\n",
			cyanStyle.Render(m.SectorID), goldStyle.Render(FormatMoney(m.AnnualMarketSize)), m.GrowthRate*100, m.RegulatoryBarrier*100))

		// List participants and market shares with colorful progress bars
		for cID, share := range m.MarketShares {
			corpName := cID
			if c, ok := w.Corporations[cID]; ok {
				corpName = c.Name
			}
			isPlayer := ""
			nameColored := grayStyle.Render(corpName)
			barColor := "#38BDF8"
			if cID == w.PlayerCorpID {
				isPlayer = " " + greenStyle.Render("★ [SUA EMPRESA]")
				nameColored = greenStyle.Render(corpName)
				barColor = "#10B981"
			}

			sBar := RenderProgressBar(share, 100, 8, barColor, "#334155")
			b.WriteString(fmt.Sprintf("│    • %-32s  Market Share: %s%s\n", nameColored, sBar, isPlayer))
		}
		b.WriteString("│                                                                                            │\n")
		_ = key
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

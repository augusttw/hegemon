package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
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

	b.WriteString("╭─ GLOBAL MARKETS & SECTOR CONTESTABILITY ──────────────────────────────────────────────────╮\n")
	if econ != nil {
		b.WriteString(fmt.Sprintf("│  DOMESTIC ECONOMY: %-16s  GDP: %-10s  GROWTH: %-5.1f%%  CYCLE: %-12s     │\n",
			countryID, FormatMoney(econ.GDP), econ.GDPGrowthRate*100, econ.MacroCycle))
		b.WriteString(fmt.Sprintf("│  INFLATION: %-5.1f%%  CENTRAL BANK RATE: %-5.2f%%  UNEMPLOYMENT: %-5.1f%%  CONFIDENCE: %-4.0f/100   │\n",
			econ.InflationRate*100, econ.CentralBankRate*100, econ.UnemploymentRate*100, econ.ConsumerConfidence))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Markets Breakdown in country
	b.WriteString("│  DOMESTIC SECTOR MARKET SHARE BREAKDOWNS                                                   │\n")
	for key, m := range w.Markets {
		if m.CountryID != countryID {
			continue
		}

		b.WriteString(fmt.Sprintf("│  SECTOR: %-25s  ANNUAL SIZE: %-12s  GROWTH: %-5.1f%%  REG RISK: %-4.0f%% │\n",
			m.SectorID, FormatMoney(m.AnnualMarketSize), m.GrowthRate*100, m.RegulatoryBarrier*100))

		// List participants and market shares
		for cID, share := range m.MarketShares {
			corpName := cID
			if c, ok := w.Corporations[cID]; ok {
				corpName = c.Name
			}
			isPlayer := ""
			if cID == w.PlayerCorpID {
				isPlayer = " ★ [YOUR FIRM]"
			}
			b.WriteString(fmt.Sprintf("│    • %-32s  Market Share: %-5.1f%%%s\n", corpName, share, isPlayer))
		}
		b.WriteString("│                                                                                            │\n")
		_ = key
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

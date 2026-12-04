package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderMarkets renders macro conditions, sector competition and listed
// equities for the selected country.
func RenderMarkets(w *domain.World, selectedCountryIdx, selectedSectorIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	countryIDs := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		countryIDs = append(countryIDs, id)
	}
	sort.Strings(countryIDs)
	if len(countryIDs) == 0 {
		return "Nenhum mercado nacional registrado."
	}
	if selectedCountryIdx < 0 || selectedCountryIdx >= len(countryIDs) {
		selectedCountryIdx = 0
	}
	activeCountryID := countryIDs[selectedCountryIdx]
	country := w.Countries[activeCountryID]
	econ := w.Economies[activeCountryID]

	var b strings.Builder

	selector := []string{}
	if width < 96 {
		selector = append(selector, StyleGold.Bold(true).Render(countryName(w, activeCountryID))+"  "+StyleMuted.Render("←/→ para trocar de país"))
	} else {
		pills := make([]string, 0, len(countryIDs))
		for i, cID := range countryIDs {
			label := w.Countries[cID].Tag
			if i == selectedCountryIdx {
				pills = append(pills, StyleTabActive.Render(" "+label+" "))
			} else {
				pills = append(pills, StyleMuted.Render(" "+label+" "))
			}
		}
		selector = append(selector, strings.Join(pills, ""), "")
	}
	b.WriteString(strings.Join(Panel("PRAÇA COMERCIAL  ·  "+countryName(w, activeCountryID), width, selector...), "\n"))

	if econ != nil {
		macro := StatGrid(width-4, statCols(width), [][2]string{
			{"PIB", FormatMoney(econ.GDP)},
			{"Crescimento", fmt.Sprintf("%+.1f%%", econ.GDPGrowthRate*100)},
			{"Inflação", fmt.Sprintf("%.1f%%", econ.InflationRate*100)},
			{"Juros", fmt.Sprintf("%.2f%%", econ.CentralBankRate*100)},
			{"Desemprego", fmt.Sprintf("%.1f%%", econ.UnemploymentRate*100)},
			{"Confiança", fmt.Sprintf("%.0f/100", econ.ConsumerConfidence)},
			{"Ciclo", string(econ.MacroCycle)},
			{"Imposto", fmt.Sprintf("%.0f%%", country.BaseTaxRate*100)},
		})
		b.WriteString("\n" + strings.Join(Panel("MACROECONOMIA", width, macro...), "\n"))
	}

	marketKeys := make([]string, 0)
	for key, m := range w.Markets {
		if m.CountryID == activeCountryID {
			marketKeys = append(marketKeys, key)
		}
	}
	sort.Strings(marketKeys)

	sectorBody := []string{}
	for sIdx, key := range marketKeys {
		m := w.Markets[key]
		if m == nil {
			continue
		}
		cursor := "  "
		if sIdx == selectedSectorIdx {
			cursor = StyleGold.Render("▸ ")
		}
		sectorBody = append(sectorBody,
			fmt.Sprintf("%s%s  %s  %s  %s", cursor, StyleText.Bold(true).Render(sectorLabel(m.SectorID)),
				StyleFaint.Render(FormatMoney(m.AnnualMarketSize)+"/ano"),
				StyleFaint.Render(fmt.Sprintf("cresc. %+.1f%%", m.GrowthRate*100)),
				StyleFaint.Render(fmt.Sprintf("barreira %.0f", m.RegulatoryBarrier*100))),
		)

		type entry struct {
			id    string
			share float64
		}
		entries := make([]entry, 0, len(m.MarketShares))
		for id, share := range m.MarketShares {
			entries = append(entries, entry{id, share})
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].share > entries[j].share })
		if len(entries) == 0 {
			sectorBody = append(sectorBody, "    "+StyleMuted.Render("Nenhum concorrente ativo. Oportunidade pioneira."))
		}
		for rank, e := range entries {
			if rank >= 5 {
				break
			}
			corp := w.Corporations[e.id]
			if corp == nil {
				continue
			}
			tag := ""
			if e.id == w.PlayerCorpID {
				tag = " " + RenderBadge("você", "green")
			}
			sectorBody = append(sectorBody,
				fmt.Sprintf("    %s %s  %s  %s%s", StyleMuted.Render(fmt.Sprintf("#%d", rank+1)), StyleText.Render(Fit(Truncate(corp.Name, 28), 28)), MiniGauge(e.share, 8), StyleText.Render(fmt.Sprintf("%5.2f%%", e.share)), tag),
			)
			if div := corp.FindDivisionBySectorAndCountry(m.SectorID, m.CountryID); div != nil {
				sectorBody = append(sectorBody,
					fmt.Sprintf("       %s %s  %s %s  %s %s", StyleFaint.Render("Q"), MiniGauge(div.QualityRating, 5), StyleFaint.Render("T"), MiniGauge(div.TechAdvantage, 5), StyleFaint.Render("M"), MiniGauge(div.BrandPower, 5)),
				)
			}
		}
		sectorBody = append(sectorBody, "")
	}
	b.WriteString("\n" + strings.Join(Panel("PARTICIPAÇÃO DE MERCADO", width, sectorBody...), "\n"))

	// Listed equities
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	local := make([]string, 0)
	for id, c := range w.Corporations {
		if c.CountryID == activeCountryID && !c.IsBankrupt {
			local = append(local, id)
		}
	}
	sort.Strings(local)
	equityBody := []string{}
	if len(local) == 0 {
		equityBody = append(equityBody, StyleMuted.Render("Nenhuma empresa listada nesta jurisdição."))
	}
	for _, id := range local {
		c := w.Corporations[id]
		status := RenderBadge("fechada", "dark")
		if c.IsPubliclyTraded {
			status = RenderBadge("bolsa", "green")
		}
		stake := 0.0
		if player != nil {
			stake += c.GetOwnershipPercentage(player.ID)
		}
		if playerCorp != nil {
			stake += c.GetOwnershipPercentage(playerCorp.ID)
		}
		change := 0.0
		if c.PreviousClose > 0 {
			change = (c.SharePrice/c.PreviousClose - 1) * 100
		}
		changeStyle := StyleGreen
		if change < 0 {
			changeStyle = StyleRed
		}
		prices := make([]float64, 0, len(c.PriceHistory))
		for _, q := range c.PriceHistory {
			prices = append(prices, q.Close)
		}
		equityBody = append(equityBody,
			fmt.Sprintf("%s  %s  %s  %s  %s  %s", status, StyleText.Render(Fit(Truncate(c.Name, 26), 26)), StyleFaint.Render(Fit(c.Ticker, 6)), StyleText.Render(fmt.Sprintf("$%.2f", c.SharePrice)), changeStyle.Render(fmt.Sprintf("%+.1f%%", change)), StyleFaint.Render(RenderSparkline(prices, 10))),
			fmt.Sprintf("    %s %s  %s %.1f%%", StyleFaint.Render("valuation"), FormatMoney(c.Valuation), StyleFaint.Render("sua fatia"), stake),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("BOLSA & PARTICIPAÇÕES", width, equityBody...), "\n"))

	// Player holdings and control
	holdingBody := []string{}
	holdingIDs := make([]string, 0)
	for id, c := range w.Corporations {
		if c == nil || c.IsBankrupt {
			continue
		}
		info := InspectControl(w, c)
		if info.TotalPct > 0 {
			holdingIDs = append(holdingIDs, id)
		}
	}
	sort.Strings(holdingIDs)
	for _, id := range holdingIDs {
		c := w.Corporations[id]
		info := InspectControl(w, c)
		shares := c.CapTable[player.ID]
		if playerCorp != nil {
			shares += c.CapTable[playerCorp.ID]
		}
		value := int64(float64(shares) * c.SharePrice)
		status := StyleMuted.Render(info.Status)
		switch {
		case info.TotalPct >= 50:
			status = StyleGreen.Bold(true).Render(info.Status)
		case info.TotalPct >= 10:
			status = StyleGold.Bold(true).Render(info.Status)
		}
		seat := "sem assento"
		if info.HasSeat {
			seat = info.SeatTitle
		}
		holdingBody = append(holdingBody,
			fmt.Sprintf("%s  %s  %s  %s", StyleText.Bold(true).Render(Truncate(c.Name, 26)), StyleFaint.Render(c.Ticker), status, StyleMuted.Render(seat)),
			fmt.Sprintf("   você %.1f%% · empresa %.1f%% · total %.1f%% · %s", info.PersonalPct, info.CorpPct, info.TotalPct, FormatMoney(value)),
		)
	}
	if len(holdingBody) == 0 {
		holdingBody = append(holdingBody, StyleMuted.Render("Nenhuma participação acionária ainda. Use B em Mercados para comprar ações."))
	}
	holdingBody = append(holdingBody, "", StyleMuted.Render("10% garante assento no conselho · 50% assume o controle · 50% via empresa vira subsidiária"))
	b.WriteString("\n" + strings.Join(Panel("SUAS PARTICIPAÇÕES & CONTROLE", width, holdingBody...), "\n"))

	// M&A pipeline
	maBody := []string{}
	for _, deal := range w.MergerDeals {
		if deal == nil || deal.AcquirerCorpID != w.PlayerCorpID {
			continue
		}
		target := deal.TargetCorpID
		if c := w.Corporations[deal.TargetCorpID]; c != nil {
			target = c.Name
		}
		maBody = append(maBody,
			fmt.Sprintf("%s  %s  %s", StyleText.Render(Truncate(target, 30)), RenderBadge(string(deal.Stage), "purple"), FormatMoney(deal.OfferValue)),
			fmt.Sprintf("   %s %s", Bar(deal.IntegrationProgress, 20, fmt.Sprintf("%.0f%%", deal.IntegrationProgress)), StyleMuted.Render("de integração")),
		)
		if deal.FailureReason != "" {
			maBody = append(maBody, "   "+StyleRed.Render(Truncate(deal.FailureReason, width-8)))
		}
	}
	if len(maBody) == 0 {
		maBody = append(maBody, StyleMuted.Render("Nenhuma transação ativa. Use A para iniciar uma aquisição."))
	}
	b.WriteString("\n" + strings.Join(Panel("FUSÕES & AQUISIÇÕES", width, maBody...), "\n"))

	actions := []string{
		StyleKey.Render("←/→") + StyleMuted.Render("  país"),
		StyleKey.Render("C/Enter") + StyleMuted.Render("  capex"),
		StyleKey.Render("G") + StyleMuted.Render("  guerra de preço"),
		StyleKey.Render("B/S") + StyleMuted.Render("  comprar/vender ações"),
		StyleKey.Render("A") + StyleMuted.Render("  aquisição"),
	}
	b.WriteString("\n" + strings.Join(Panel("AÇÕES DE MERCADO", width, actions...), "\n"))
	return b.String()
}

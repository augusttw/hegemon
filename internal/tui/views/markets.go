package views

import (
	"fmt"
	"hegemon/internal/domain"
	"sort"
	"strings"
)

// RenderMarkets renders sector market share competition, competitor benchmarks, and macro cycles.
func RenderMarkets(w *domain.World, selectedCountryIdx, selectedSectorIdx int, width int) string {
	var b strings.Builder

	// Sorted list of country IDs
	countryIDs := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		countryIDs = append(countryIDs, id)
	}
	sort.Strings(countryIDs)

	if len(countryIDs) == 0 {
		return "Nenhum mercado nacional registrado no simulador."
	}

	if selectedCountryIdx < 0 {
		selectedCountryIdx = 0
	}
	if selectedCountryIdx >= len(countryIDs) {
		selectedCountryIdx = len(countryIDs) - 1
	}

	activeCountryID := countryIDs[selectedCountryIdx]
	country := w.Countries[activeCountryID]
	econ := w.Economies[activeCountryID]

	b.WriteString("╭─ " + StyleTitle.Render("🌐 MERCADOS INDUSTRIAIS, CONTESTABILIDADE & ANÁLISE CONCORRENCIAL") + " ───────────╮\n")

	// Country Selection Bar
	var cPills []string
	for i, cID := range countryIDs {
		cObj := w.Countries[cID]
		label := cObj.Name
		if len(label) > 18 {
			label = cObj.Tag + ": " + label[:14] + ".."
		}
		if i == selectedCountryIdx {
			cPills = append(cPills, StylePillActive.Render(fmt.Sprintf("[%d] %s", i+1, label)))
		} else {
			cPills = append(cPills, StylePillDark.Render(fmt.Sprintf("[%d] %s", i+1, label)))
		}
	}
	b.WriteString("│  PAÍS SELECIONADO: " + strings.Join(cPills, " ") + " │\n")

	// Macroeconomic Environment
	if econ != nil && country != nil {
		b.WriteString(fmt.Sprintf("│  ECONOMIA: %-18s  PIB: %-10s  CRESCIMENTO: %-5.1f%%  CICLO: %-14s │\n",
			StyleText.Render(country.Name), StyleText.Render(FormatMoney(econ.GDP)), econ.GDPGrowthRate*100, StyleSlate.Render(string(econ.MacroCycle))))
		b.WriteString(fmt.Sprintf("│  INFLAÇÃO: %-5.1f%%  JUROS DO BACEN: %-5.2f%%  DESEMPREGO: %-5.1f%%  CONFIANÇA: %-3.0f/100  IMPOSTO: %-3.0f%% │\n",
			econ.InflationRate*100, econ.CentralBankRate*100, econ.UnemploymentRate*100, econ.ConsumerConfidence, country.BaseTaxRate*100))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Markets Breakdown in country
	b.WriteString("│  " + StyleTitle.Render("📊 DISPUTA DE PARTICIPAÇÃO DE MERCADO (MARKET SHARE) & CONCORRENTES ATIVOS") + "               │\n")

	// Collect and sort markets in active country
	var countryMarkets []string
	for k, m := range w.Markets {
		if m.CountryID == activeCountryID {
			countryMarkets = append(countryMarkets, k)
		}
	}
	sort.Strings(countryMarkets)

	if len(countryMarkets) == 0 {
		b.WriteString("│      Nenhum setor registrado nesta praça comercial.                                        │\n")
	}

	for sIdx, key := range countryMarkets {
		m := w.Markets[key]
		if m == nil {
			continue
		}

		prefix := "  "
		if sIdx == selectedSectorIdx {
			prefix = "► "
		}

		b.WriteString(fmt.Sprintf("│ %sSETOR: %-23s  TAMANHO ANUAL: %-10s  CRESCIMENTO: %-5.1f%%  BARREIRA: %-3.0f%% │\n",
			prefix, StyleText.Render(strings.ToUpper(m.SectorID)), StyleText.Render(FormatMoney(m.AnnualMarketSize)), m.GrowthRate*100, m.RegulatoryBarrier*100))

		// Sort competitors by market share descending
		type compEntry struct {
			corpID string
			share  float64
		}
		var compList []compEntry
		for cID, share := range m.MarketShares {
			compList = append(compList, compEntry{corpID: cID, share: share})
		}
		sort.Slice(compList, func(i, j int) bool {
			return compList[i].share > compList[j].share
		})

		if len(compList) == 0 {
			b.WriteString("│      " + StyleSlate.Render("Mercado deserto sem nenhum concorrente operando. Oportunidade pioneira!") + "              │\n")
		}

		for rank, entry := range compList {
			corpName := entry.corpID
			corpTicker := "RIVL"
			divQuality := 70.0
			divTech := 70.0
			divBrand := 70.0
			divDist := 70.0
			pricingStr := "Competitivo"

			if corp, ok := w.Corporations[entry.corpID]; ok {
				corpName = corp.Name
				corpTicker = corp.Ticker
				if div := corp.FindDivisionBySectorAndCountry(m.SectorID, m.CountryID); div != nil {
					divQuality = div.QualityRating
					divTech = div.TechAdvantage
					divBrand = div.BrandPower
					divDist = div.DistributionReach
					pricingStr = string(div.PricingStrategy)
					if pricingStr == "" {
						pricingStr = "Competitivo"
					}
				}
			}

			isPlayer := ""
			nameRender := StyleSlate.Render(fmt.Sprintf("%s (%s)", corpName, corpTicker))
			barColor := "#38BDF8"
			if entry.corpID == w.PlayerCorpID {
				isPlayer = " " + RenderBadge("SUA FILIAL", "green")
				nameRender = StyleText.Render(fmt.Sprintf("%s (%s)", corpName, corpTicker))
				barColor = "#34D399"
			}

			sGauge := RenderSmoothGauge(entry.share, 100, 7, barColor)
			priceBadge := RenderBadge("Competitivo", "dark")
			if strings.Contains(pricingStr, "Agressivo") || strings.Contains(pricingStr, "Predatório") {
				priceBadge = RenderBadge("Predatório (-25%)", "red")
			} else if strings.Contains(pricingStr, "Premium") {
				priceBadge = RenderBadge("Premium (+30%)", "gold")
			}

			b.WriteString(fmt.Sprintf("│    #%d %-28s  Share: %s %s │\n",
				rank+1, nameRender, sGauge, isPlayer))
			b.WriteString(fmt.Sprintf("│        Qualidade: %-4.1f  Tech: %-4.1f  Marca: %-4.1f  Logística: %-4.1f  Preço: %-14s │\n",
				divQuality, divTech, divBrand, divDist, priceBadge))
		}
		b.WriteString("│                                                                                            │\n")
	}

	// Public Equities & Stock Quotations in Country
	b.WriteString("│  " + StyleTitle.Render("📈 BOLSA DE VALORES & COTAÇÃO DE AÇÕES CORPORATIVAS") + "                                    │\n")
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	var localPublicCorps []string
	for id, c := range w.Corporations {
		if c.CountryID == activeCountryID && !c.IsBankrupt {
			localPublicCorps = append(localPublicCorps, id)
		}
	}
	sort.Strings(localPublicCorps)

	if len(localPublicCorps) == 0 {
		b.WriteString("│      Nenhuma empresa listada nesta jurisdição financeira.                                  │\n")
	}

	for _, cID := range localPublicCorps {
		cObj := w.Corporations[cID]
		statusStr := RenderBadge("Fechada", "dark")
		if cObj.IsPubliclyTraded {
			statusStr = RenderBadge("Bolsa", "green")
		}

		pStake := 0.0
		cStake := 0.0
		if player != nil {
			pStake = cObj.GetOwnershipPercentage(player.ID)
		}
		if playerCorp != nil {
			cStake = cObj.GetOwnershipPercentage(playerCorp.ID)
		}
		totalStake := pStake + cStake

		stakeRender := StyleSlate.Render("0.0%")
		if totalStake > 0 {
			stakeRender = StyleGreen.Render(fmt.Sprintf("%.1f%%", totalStake))
		}

		b.WriteString(fmt.Sprintf("│  • %-22s  Ticker: %-6s  Preço: %-7s  Mkt Cap: %-8s  Sua Fatia: %-15s %s │\n",
			StyleGold.Render(cObj.Name), StyleCyan.Render(cObj.Ticker), fmt.Sprintf("$%.2f", cObj.SharePrice), FormatMoney(cObj.Valuation), stakeRender, statusStr))
		if cObj.IsPubliclyTraded {
			prices := make([]float64, 0, len(cObj.PriceHistory))
			for _, quote := range cObj.PriceHistory {
				prices = append(prices, quote.Close)
			}
			change := 0.0
			if cObj.PreviousClose > 0 {
				change = (cObj.SharePrice/cObj.PreviousClose - 1) * 100
			}
			changeRender := StyleGreen.Render(fmt.Sprintf("%+.1f%%", change))
			if change < 0 {
				changeRender = StyleRed.Render(fmt.Sprintf("%+.1f%%", change))
			}
			b.WriteString(fmt.Sprintf("│      13S %s  Semana: %-8s  Fundamental: %-10s  Vol: %4.1f%%  Short: %-8s │\n",
				StyleCyan.Render(RenderSparkline(prices, 13)), changeRender, FormatMoney(cObj.FundamentalValue), cObj.Volatility*100, FormatMoney(cObj.ShortInterestShares)))
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + StylePurple.Render("🤝 PIPELINE DE FUSÕES, AQUISIÇÕES & INTEGRAÇÃO") + "                                              │\n")
	if len(w.MergerDeals) == 0 {
		b.WriteString("│      Nenhuma transação ativa. [A] procura o alvo financiável de menor valuation.           │\n")
	} else {
		dealIDs := make([]string, 0, len(w.MergerDeals))
		for id := range w.MergerDeals {
			dealIDs = append(dealIDs, id)
		}
		sort.Strings(dealIDs)
		for _, id := range dealIDs {
			deal := w.MergerDeals[id]
			if deal.AcquirerCorpID != w.PlayerCorpID {
				continue
			}
			targetName := deal.TargetCorpID
			if target := w.Corporations[deal.TargetCorpID]; target != nil {
				targetName = target.Name
			}
			b.WriteString(fmt.Sprintf("│  • %-23s  %-22s  Oferta %-10s  Integração %5.1f%% │\n", StyleGold.Render(targetName), RenderBadge(string(deal.Stage), "purple"), FormatMoney(deal.OfferValue), deal.IntegrationProgress))
			if deal.FailureReason != "" {
				b.WriteString(fmt.Sprintf("│      Motivo: %-80s │\n", StyleRed.Render(truncateText(deal.FailureReason, 78))))
			}
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  MERCADO DE AÇÕES: %s  %s  %s │\n",
		StylePillDark.Render("[B] Comprar Ações"),
		StylePillDark.Render("[S] Vender Ações"),
		StylePillDark.Render("[O] Investimento Privado / OPA")))
	b.WriteString(fmt.Sprintf("│  OPERAÇÕES INDUSTRIAIS: %s  %s  %s  %s │\n",
		StylePillDark.Render("[←/→] Alternar País"),
		StylePillActive.Render("[C / Enter] Estúdio Capex"),
		StylePillDark.Render("[G] Guerra de Preços"),
		StylePillDark.Render("[P] Denúncia Antitruste")))
	b.WriteString("│  M&A: " + StylePillGold.Render("[A] Iniciar Aquisição (diligência → integração)") + "                              │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

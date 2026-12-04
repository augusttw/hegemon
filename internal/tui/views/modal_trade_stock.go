package views

import (
	"fmt"
	"hegemon/internal/domain"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalTradeStock renders the stock broker trading desk for buying/selling public shares.
func RenderModalTradeStock(w *domain.World, selectedCorpIdx int, isBuyMode bool, isCorporateBuyer bool, selectedQtyIdx, orderMode, limitIdx, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()

	var publicCorps []string
	for id, c := range w.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt {
			publicCorps = append(publicCorps, id)
		}
	}
	sort.Strings(publicCorps)

	if len(publicCorps) == 0 {
		return "Nenhuma empresa com capital aberto em bolsa encontrada no mercado."
	}

	if selectedCorpIdx < 0 {
		selectedCorpIdx = 0
	}
	if selectedCorpIdx >= len(publicCorps) {
		selectedCorpIdx = len(publicCorps) - 1
	}

	targetCorp := w.Corporations[publicCorps[selectedCorpIdx]]
	orderModes := []string{"MERCADO", "LIMITADA", "VENDA A DESCOBERTO"}
	if orderMode < 0 || orderMode >= len(orderModes) {
		orderMode = 0
	}
	limitOffsets := []float64{-0.10, -0.05, 0, 0.05, 0.10}
	if limitIdx < 0 || limitIdx >= len(limitOffsets) {
		limitIdx = 2
	}

	quantities := []int64{10000, 50000, 100000, 500000, 1000000, 2500000, 5000000}
	if selectedQtyIdx < 0 {
		selectedQtyIdx = 0
	}
	if selectedQtyIdx >= len(quantities) {
		selectedQtyIdx = len(quantities) - 1
	}
	qty := quantities[selectedQtyIdx]

	buyerID := player.ID
	availableCash := player.Wealth
	buyerLabel := fmt.Sprintf("Patrimônio Pessoal de %s", player.FullName())
	if isCorporateBuyer && playerCorp != nil {
		buyerID = playerCorp.ID
		availableCash = playerCorp.Cash
		buyerLabel = fmt.Sprintf("Tesouraria Corporativa de %s", playerCorp.Name)
	}

	currentShares := targetCorp.CapTable[buyerID]
	currentPct := targetCorp.GetOwnershipPercentage(buyerID)
	floatShares := targetCorp.CapTable["Public Float"]
	floatPct := targetCorp.GetOwnershipPercentage("Public Float")

	var projectedShares int64
	var projectedPct float64
	var orderCost int64
	var slippagePct float64
	var modeBadge string

	if isBuyMode {
		modeBadge = greenStyle.Render("▲ ORDEM DE COMPRA (BID)")
		if qty > floatShares {
			qty = floatShares
		}
		pctOfFloat := float64(qty) / float64(targetCorp.TotalShares+1)
		slippagePct = pctOfFloat * 35.0
		effectivePrice := targetCorp.SharePrice * (1.0 + pctOfFloat*0.35)
		orderCost = int64(float64(qty) * effectivePrice)
		projectedShares = currentShares + qty
		projectedPct = (float64(projectedShares) / float64(targetCorp.TotalShares)) * 100.0
	} else {
		modeBadge = redStyle.Render("▼ ORDEM DE VENDA (ASK)")
		if qty > currentShares {
			qty = currentShares
		}
		pctOfTotal := float64(qty) / float64(targetCorp.TotalShares+1)
		slippagePct = pctOfTotal * 30.0
		effectivePrice := targetCorp.SharePrice * (1.0 - pctOfTotal*0.30)
		orderCost = int64(float64(qty) * effectivePrice)
		projectedShares = currentShares - qty
		if projectedShares < 0 {
			projectedShares = 0
		}
		projectedPct = (float64(projectedShares) / float64(targetCorp.TotalShares)) * 100.0
	}
	if orderMode == 1 {
		limitPrice := targetCorp.SharePrice * (1 + limitOffsets[limitIdx])
		orderCost = int64(float64(qty) * limitPrice)
		modeBadge = purpleStyle.Render(fmt.Sprintf("ORDEM LIMITADA $%.2f", limitPrice))
	} else if orderMode == 2 {
		if isBuyMode {
			modeBadge = greenStyle.Render("RECOMPRAR / COBRIR SHORT")
		} else {
			modeBadge = redStyle.Render("VENDA A DESCOBERTO (150% MARGEM)")
			orderCost = int64(float64(qty) * targetCorp.SharePrice * 1.5)
		}
	}

	annualDivTotal := int64(float64(targetCorp.DividendsPaid) * (float64(projectedShares) / float64(targetCorp.TotalShares+1)))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render("TERMINAL DE NEGOCIAÇÃO DE AÇÕES"), modeBadge))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  EMPRESA SELECIONADA: %-26s  TICKER: %-8s  PAÍS: %-20s ║\n",
		cyanStyle.Render(targetCorp.Name), goldStyle.Render(targetCorp.Ticker), grayStyle.Render(targetCorp.CountryID)))
	b.WriteString(fmt.Sprintf("║  VALUATION DE MERCADO: %-23s  PREÇO/AÇÃO: %-7s  FREE FLOAT: %-15s ║\n",
		goldStyle.Render(FormatMoney(targetCorp.Valuation)), fmt.Sprintf("$%.2f", targetCorp.SharePrice), fmt.Sprintf("%s (%.1f%%)", FormatMoney(floatShares), floatPct)))
	b.WriteString(fmt.Sprintf("║  FUNDAMENTAL: %-14s  VOLATILIDADE: %-6.1f%%  VOLUME: %-12s  SHORT: %-10s ║\n",
		FormatMoney(targetCorp.FundamentalValue), targetCorp.Volatility*100, FormatMoney(targetCorp.WeeklyVolume), FormatMoney(targetCorp.ShortInterestShares)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  " + cyanStyle.Render("EMPRESAS DISPONÍVEIS NA BOLSA DE VALORES:") + "                                                 ║\n")
	var corpPills []string
	for i, cID := range publicCorps {
		cObj := w.Corporations[cID]
		lbl := fmt.Sprintf("[%d] %s", i+1, cObj.Ticker)
		if i == selectedCorpIdx {
			corpPills = append(corpPills, greenStyle.Render(lbl))
		} else {
			corpPills = append(corpPills, grayStyle.Render(lbl))
		}
	}
	b.WriteString(fmt.Sprintf("║  %s\n", strings.Join(corpPills, "  ")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString(fmt.Sprintf("║  CONTA DO INVESTIDOR: %-42s  SALDO: %-19s ║\n",
		purpleStyle.Render(buyerLabel), goldStyle.Render(FormatMoney(availableCash))))
	b.WriteString(fmt.Sprintf("║  SUA POSIÇÃO ATUAL:   %-15s (%4.1f%%)   POSIÇÃO PROJETADA: %-15s (%4.1f%%) ║\n",
		FormatMoney(currentShares), currentPct, greenStyle.Render(FormatMoney(projectedShares)), projectedPct))

	var controlTag string
	if projectedPct >= 50.0 {
		controlTag = greenStyle.Render("★ CONTROLE MAJORITÁRIO (>50%)")
	} else if projectedPct >= 10.0 {
		controlTag = cyanStyle.Render("◆ ASSENTO NO CONSELHO (>=10%)")
	} else if projectedPct >= 5.0 {
		controlTag = goldStyle.Render("● ACIONISTA RELEVANTE (>=5%)")
	} else {
		controlTag = grayStyle.Render("○ MINORITÁRIO")
	}
	b.WriteString(fmt.Sprintf("║  STATUS SOCIETÁRIO:   %-70s ║\n", controlTag))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  " + goldStyle.Render("QUANTIDADE DE AÇÕES NA ORDEM:") + "                                                         ║\n")
	var qtyPills []string
	for i, q := range quantities {
		qStr := FormatMoney(q)
		if i == selectedQtyIdx {
			qtyPills = append(qtyPills, greenStyle.Render(fmt.Sprintf("[ %s ]", qStr)))
		} else {
			qtyPills = append(qtyPills, grayStyle.Render(fmt.Sprintf("  %s  ", qStr)))
		}
	}
	b.WriteString(fmt.Sprintf("║  %s ║\n", strings.Join(qtyPills, " ")))

	costLabel := "CUSTO TOTAL ESTIMADO:"
	if !isBuyMode {
		costLabel = "RECEITA BRUTA ESTIMADA:"
	}
	b.WriteString(fmt.Sprintf("║  %-25s %-16s  IMPACTO PREÇO (SLIPPAGE): %-14s ║\n",
		costLabel, goldStyle.Render(FormatMoney(orderCost)), fmt.Sprintf("+%.2f%%", slippagePct)))
	b.WriteString(fmt.Sprintf("║  PROJEÇÃO DE DIVIDENDOS/ANO: %-18s  DIVIDEND YIELD ESTIMADO: %-15s ║\n",
		greenStyle.Render(FormatMoney(annualDivTotal)), fmt.Sprintf("%.1f%% a.a.", (float64(targetCorp.DividendsPaid)/float64(targetCorp.Valuation+1))*100)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  TIPO: %-20s  %s ║\n", goldStyle.Render(orderModes[orderMode]), grayStyle.Render("[O] alternar tipo  [G] ajustar limite")))
	b.WriteString("║  " + cyanStyle.Render("[Tab] Compra/Venda  [F] Conta  [↑/↓] Empresa  [←/→] Qtd  [Enter] Executar") + " ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

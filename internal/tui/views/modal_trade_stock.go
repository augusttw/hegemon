package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderModalTradeStock renders the equity trading desk.
func RenderModalTradeStock(w *domain.World, selectedCorpIdx int, isBuyMode bool, isCorporateBuyer bool, selectedQtyIdx, orderMode, limitIdx, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()

	publicCorps := make([]string, 0)
	for id, c := range w.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt {
			publicCorps = append(publicCorps, id)
		}
	}
	sort.Strings(publicCorps)
	if len(publicCorps) == 0 {
		return Modal("TERMINAL DE NEGOCIAÇÃO", width, StyleMuted.Render("Nenhuma empresa com capital aberto encontrada."))
	}
	if selectedCorpIdx < 0 || selectedCorpIdx >= len(publicCorps) {
		selectedCorpIdx = 0
	}
	target := w.Corporations[publicCorps[selectedCorpIdx]]

	orderModes := []string{"mercado", "limitada", "venda a descoberto"}
	if orderMode < 0 || orderMode >= len(orderModes) {
		orderMode = 0
	}
	limitOffsets := []float64{-0.10, -0.05, 0, 0.05, 0.10}
	if limitIdx < 0 || limitIdx >= len(limitOffsets) {
		limitIdx = 2
	}
	quantities := []int64{100_000, 500_000, 1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}
	if selectedQtyIdx < 0 || selectedQtyIdx >= len(quantities) {
		selectedQtyIdx = 0
	}
	qty := quantities[selectedQtyIdx]

	buyerID := player.ID
	availableCash := player.Wealth
	buyerLabel := "Patrimônio pessoal de " + player.FullName()
	if isCorporateBuyer && playerCorp != nil {
		buyerID = playerCorp.ID
		availableCash = playerCorp.Cash
		buyerLabel = "Tesouraria de " + playerCorp.Name
	}
	currentShares := target.CapTable[buyerID]
	currentPct := target.GetOwnershipPercentage(buyerID)
	floatShares := target.CapTable["Public Float"]
	institutionalShares := target.CapTable["Institutional"]
	availableShares := floatShares + institutionalShares
	floatPct := target.GetOwnershipPercentage("Public Float")

	var projectedShares, orderCost int64
	var slippage float64
	if isBuyMode {
		if qty > availableShares {
			qty = availableShares
		}
		pctOfFloat := float64(qty) / float64(target.TotalShares+1)
		slippage = pctOfFloat * 35
		orderCost = int64(float64(qty) * target.SharePrice * (1 + pctOfFloat*0.35))
		projectedShares = currentShares + qty
	} else {
		if qty > currentShares {
			qty = currentShares
		}
		pctOfTotal := float64(qty) / float64(target.TotalShares+1)
		slippage = pctOfTotal * 30
		orderCost = int64(float64(qty) * target.SharePrice * (1 - pctOfTotal*0.30))
		projectedShares = currentShares - qty
	}
	if orderMode == 1 {
		orderCost = int64(float64(qty) * target.SharePrice * (1 + limitOffsets[limitIdx]))
	} else if orderMode == 2 && !isBuyMode {
		orderCost = int64(float64(qty) * target.SharePrice * 1.5)
	}
	projectedPct := 0.0
	if target.TotalShares > 0 {
		projectedPct = float64(projectedShares) / float64(target.TotalShares) * 100
	}
	control := StyleMuted.Render("minoritário")
	switch {
	case projectedPct >= 50:
		control = StyleGreen.Bold(true).Render("controle majoritário")
	case projectedPct >= 10:
		control = StyleGold.Bold(true).Render("assento no conselho")
	case projectedPct >= 5:
		control = StyleGold.Render("acionista relevante")
	}

	mode := StyleGreen.Render("compra")
	if !isBuyMode {
		mode = StyleRed.Render("venda")
	}
	body := []string{
		fmt.Sprintf("%s  %s  %s", mode, StyleText.Bold(true).Render(target.Name), StyleFaint.Render(target.Ticker)),
		fmt.Sprintf("%s %s  %s $%.2f  %s %s", StyleFaint.Render("valuation"), FormatMoney(target.Valuation), StyleFaint.Render("ação"), target.SharePrice, StyleFaint.Render("disponível"), FormatShares(availableShares)),
		fmt.Sprintf("%s %s (%.1f%%)  %s %s", StyleFaint.Render("free float"), FormatShares(floatShares), floatPct, StyleFaint.Render("institucional"), FormatShares(institutionalShares)),
		fmt.Sprintf("%s %s  %s %.1f%%", StyleFaint.Render("fundamento"), FormatMoney(target.FundamentalValue), StyleFaint.Render("volatilidade"), target.Volatility*100),
		"",
		StyleGold.Bold(true).Render("EMPRESAS NA BOLSA"),
	}
	pills := make([]string, 0, len(publicCorps))
	for i, id := range publicCorps {
		c := w.Corporations[id]
		label := fmt.Sprintf("%s", c.Ticker)
		if i == selectedCorpIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	body = append(body, strings.Join(pills, " "))

	body = append(body,
		"",
		fmt.Sprintf("%s  %s", StyleFaint.Render(buyerLabel), FormatMoney(availableCash)),
		fmt.Sprintf("%s %s (%.1f%%)  →  %s (%.1f%%)  %s", StyleFaint.Render("posição"), FormatShares(currentShares), currentPct, StyleGreen.Render(FormatShares(projectedShares)), projectedPct, control),
	)

	qtyPills := make([]string, 0, len(quantities))
	for i, q := range quantities {
		label := FormatShares(q)
		if i == selectedQtyIdx {
			qtyPills = append(qtyPills, StyleTabActive.Render(" "+label+" "))
		} else {
			qtyPills = append(qtyPills, StyleMuted.Render(" "+label+" "))
		}
	}
	body = append(body, "", StyleGold.Bold(true).Render("QUANTIDADE"))
	if width < 130 {
		perLine := 3
		if width >= 100 {
			perLine = 4
		}
		for i := 0; i < len(qtyPills); i += perLine {
			end := i + perLine
			if end > len(qtyPills) {
				end = len(qtyPills)
			}
			body = append(body, strings.Join(qtyPills[i:end], " "))
		}
	} else {
		body = append(body, strings.Join(qtyPills, " "))
	}
	body = append(body,
		fmt.Sprintf("%s %s  %s +%.2f%%", StyleFaint.Render("custo estimado"), FormatMoney(orderCost), StyleFaint.Render("slippage"), slippage),
		fmt.Sprintf("%s %s", StyleFaint.Render("tipo de ordem"), StyleGold.Render(orderModes[orderMode])),
		StyleMuted.Render("10% garante assento no conselho · 50% assume o controle · compra usa free float e institucionais"),
		"",
		StyleMuted.Render("←/→ empresa   ↑/↓ quantidade   O tipo de ordem   G limite   Enter executar   Esc sair"),
	)
	return Modal("TERMINAL DE NEGOCIAÇÃO", width, body...)
}

package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
)

// RenderModalEquityIssue renders the equity dilution and capital raise screen.
func RenderModalEquityIssue(w *domain.World, selectedQtyIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	if corp == nil {
		return Modal("EMISSÃO DE AÇÕES", width, StyleMuted.Render("Nenhuma corporação ativa."))
	}
	player := w.GetPlayer()
	quantities := []int64{500_000, 1_000_000, 2_000_000, 5_000_000, 10_000_000, 25_000_000}
	if selectedQtyIdx < 0 || selectedQtyIdx >= len(quantities) {
		selectedQtyIdx = 0
	}
	sharesToIssue := quantities[selectedQtyIdx]
	capitalRaised := int64(float64(sharesToIssue) * corp.SharePrice * 0.95)
	projectedTotal := corp.TotalShares + sharesToIssue
	playerShares := int64(0)
	if player != nil {
		playerShares = corp.CapTable[player.ID]
	}
	currentPct, projectedPct := 0.0, 0.0
	if corp.TotalShares > 0 {
		currentPct = float64(playerShares) / float64(corp.TotalShares) * 100
	}
	if projectedTotal > 0 {
		projectedPct = float64(playerShares) / float64(projectedTotal) * 100
	}
	control := StyleGreen.Bold(true).Render("controle preservado")
	if projectedPct < 50 {
		control = StyleRed.Bold(true).Render("risco de perder o controle")
	} else if projectedPct < 55 {
		control = StyleGold.Bold(true).Render("controle próximo do limite")
	}

	pills := make([]string, 0, len(quantities))
	for i, q := range quantities {
		label := FormatShares(q)
		if i == selectedQtyIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	body := []string{
		fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(corp.Name), StyleFaint.Render(corp.Ticker), StyleFaint.Render("valuation "+FormatMoney(corp.Valuation))),
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("caixa"), FormatMoney(corp.Cash), StyleFaint.Render("dívida"), FormatMoney(corp.TotalDebt), StyleFaint.Render("ações"), FormatShares(corp.TotalShares)),
		"",
		StyleGold.Bold(true).Render("LOTE DE NOVAS AÇÕES"),
		strings.Join(pills, " "),
		"",
		fmt.Sprintf("%s %s  %s %.1f%% → %.1f%%", StyleFaint.Render("capital novo"), StyleGreen.Render(FormatMoney(capitalRaised)), StyleFaint.Render("participação"), currentPct, projectedPct),
		fmt.Sprintf("%s %s", StyleFaint.Render("governança:"), control),
		"",
		StyleMuted.Render("←/→ ajustar lote   Enter autorizar aumento de capital   Esc cancelar"),
	}
	return Modal("MERCADO DE CAPITAIS  ·  EMISSÃO PRIMÁRIA", width, body...)
}

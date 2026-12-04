package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderModalHostileTakeover renders the hostile tender offer war room.
func RenderModalHostileTakeover(w *domain.World, selectedCorpIdx int, selectedPremiumIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return Modal("OPA HOSTIL", width, StyleMuted.Render("Nenhuma corporação ativa."))
	}
	targets := make([]string, 0)
	for id, c := range w.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt && c.ID != playerCorp.ID {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)
	if len(targets) == 0 {
		return Modal("OPA HOSTIL", width, StyleMuted.Render("Nenhuma corporação pública elegível."))
	}
	if selectedCorpIdx < 0 || selectedCorpIdx >= len(targets) {
		selectedCorpIdx = 0
	}
	target := w.Corporations[targets[selectedCorpIdx]]
	premiums := []float64{0.15, 0.20, 0.25, 0.35, 0.50}
	if selectedPremiumIdx < 0 || selectedPremiumIdx >= len(premiums) {
		selectedPremiumIdx = 0
	}
	premium := premiums[selectedPremiumIdx]
	offerPrice := target.SharePrice * (1 + premium)
	sharesSought := int64(float64(target.TotalShares) * 0.40)
	maxCost := int64(float64(sharesSought) * offerPrice)
	cashStyle := StyleGreen
	if playerCorp.Cash < maxCost/2 {
		cashStyle = StyleRed
	}

	body := []string{
		fmt.Sprintf("%s  %s  %s %s", StyleText.Bold(true).Render(playerCorp.Name), StyleFaint.Render("caixa"), cashStyle.Render(FormatMoney(playerCorp.Cash)), StyleFaint.Render("valuation "+FormatMoney(playerCorp.Valuation))),
		"",
		StyleGold.Bold(true).Render("ESCOLHA O ALVO"),
	}
	for i, id := range targets {
		c := w.Corporations[id]
		cursor := "  "
		name := StyleText.Render(Truncate(c.Name, 28))
		if i == selectedCorpIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(c.Name, 28))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  $%.2f  %s", cursor, name, StyleFaint.Render(c.Ticker), c.SharePrice, FormatMoney(c.Valuation)))
	}

	pills := make([]string, 0, len(premiums))
	for i, p := range premiums {
		label := fmt.Sprintf("+%.0f%%", p*100)
		if i == selectedPremiumIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	defense := StyleGreen.Render("alvo vulnerável")
	if target.PoisonPillActive {
		defense = StyleRed.Render("poison pill ativa")
	}
	body = append(body,
		"",
		fmt.Sprintf("%s  %s  %s %s", StyleFaint.Render("alvo"), StyleText.Bold(true).Render(target.Name), StyleFaint.Render("defesa"), defense),
		fmt.Sprintf("%s $%.2f  %s %s  %s %s", StyleFaint.Render("preço em bolsa"), target.SharePrice, StyleFaint.Render("oferta"), StyleGold.Render(fmt.Sprintf("$%.2f (+%.0f%%)", offerPrice, premium*100)), StyleFaint.Render("custo máximo"), cashStyle.Render(FormatMoney(maxCost))),
		fmt.Sprintf("%s %s", StyleFaint.Render("ações buscadas"), FormatShares(sharesSought)),
		"",
		StyleGold.Bold(true).Render("PRÊMIO SOBRE A COTAÇÃO"),
		strings.Join(pills, " "),
		"",
		StyleMuted.Render("↑/↓ alvo   ←/→ prêmio   Enter lançar OPA   Esc cancelar"),
	)
	return Modal("WAR ROOM FINANCEIRO  ·  OPA HOSTIL", width, body...)
}

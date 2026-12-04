package views

import (
	"fmt"
	"hegemon/internal/domain"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalHostileTakeover renders the Wall Street hostile tender offer execution modal.
func RenderModalHostileTakeover(w *domain.World, selectedCorpIdx int, selectedPremiumIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	playerCorp := w.GetPlayerCorp()
	if playerCorp == nil {
		return "Nenhuma corporação ativa."
	}

	var targets []string
	for id, c := range w.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt && c.ID != playerCorp.ID {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)

	if len(targets) == 0 {
		return "Nenhuma corporação pública elegível para aquisição hostil no momento."
	}

	if selectedCorpIdx < 0 {
		selectedCorpIdx = 0
	} else if selectedCorpIdx >= len(targets) {
		selectedCorpIdx = len(targets) - 1
	}

	targetCorp := w.Corporations[targets[selectedCorpIdx]]

	premiums := []float64{0.15, 0.20, 0.25, 0.35, 0.50}
	if selectedPremiumIdx < 0 {
		selectedPremiumIdx = 0
	} else if selectedPremiumIdx >= len(premiums) {
		selectedPremiumIdx = len(premiums) - 1
	}
	chosenPremium := premiums[selectedPremiumIdx]

	offerPrice := targetCorp.SharePrice * (1.0 + chosenPremium)
	sharesSought := int64(float64(targetCorp.TotalShares) * 0.40)
	estimatedMaxCost := int64(float64(sharesSought) * offerPrice)

	playerCashColor := greenStyle
	if playerCorp.Cash < estimatedMaxCost/2 {
		playerCashColor = redStyle
	}

	pillBadge := greenStyle.Render("NÃO ATIVA (ALVO VULNERÁVEL)")
	if targetCorp.PoisonPillActive {
		pillBadge = redStyle.Render("ATIVA (PÍLULA DE VENENO ACIONADA)")
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render("WAR ROOM FINANCEIRO"), purpleStyle.Render("LANÇAR OPA HOSTIL (HOSTILE TENDER OFFER)")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  CORPORAÇÃO ATACANTE: %-25s  SEU CAIXA: %-16s  VALUATION: %-12s ║\n",
		cyanStyle.Render(playerCorp.Name), playerCashColor.Render(FormatMoney(playerCorp.Cash)), goldStyle.Render(FormatMoney(playerCorp.Valuation))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  SELECIONE A CORPORAÇÃO ALVO:                                                                ║\n")
	for i, tID := range targets {
		c := w.Corporations[tID]
		cursor := "  "
		cStyle := cyanStyle
		if i == selectedCorpIdx {
			cursor = "► "
			cStyle = goldStyle
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-28s Ticker: %-6s  Preço: $%-6.2f  Valuation: %-15s ║\n",
			cursor, i+1, cStyle.Render(c.Name), c.Ticker, c.SharePrice, FormatMoney(c.Valuation)))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  PARÂMETROS DA OFERTA PÚBLICA AOS ACIONISTAS MINORITÁRIOS:                                   ║\n")
	b.WriteString(fmt.Sprintf("║  EMPRESA ALVO:    %-25s  DEFESA SOCIETÁRIA: %-29s ║\n",
		cyanStyle.Render(targetCorp.Name), pillBadge))
	b.WriteString(fmt.Sprintf("║  PREÇO EM BOLSA:  $%-24.2f  PREÇO OFERTADO:    %-30s ║\n",
		targetCorp.SharePrice, goldStyle.Render(fmt.Sprintf("$%.2f/ação (+%.0f%%)", offerPrice, chosenPremium*100))))
	b.WriteString(fmt.Sprintf("║  AÇÕES BUSCADAS:  %-25s  CUSTO MÁXIMO OPA:  %-30s ║\n",
		FormatMoney(sharesSought), playerCashColor.Render(FormatMoney(estimatedMaxCost))))

	var premPills []string
	for i, p := range premiums {
		str := fmt.Sprintf("+%.0f%%", p*100)
		if i == selectedPremiumIdx {
			premPills = append(premPills, lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#0284C7")).Foreground(lipgloss.Color("#FFFFFF")).Padding(0, 1).Render(str))
		} else {
			premPills = append(premPills, lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Render(str))
		}
	}
	b.WriteString(fmt.Sprintf("║  PRÊMIO SOBRE COTAÇÃO:  %-68s ║\n", strings.Join(premPills, "   ")))

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %s %s │ %s %s │ %s %s ║\n",
		goldStyle.Render("[▲/▼]"), grayStyle.Render("Escolher Alvo"),
		goldStyle.Render("[◄/►]"), grayStyle.Render("Ajustar Prêmio"),
		greenStyle.Render("[ENTER]"), grayStyle.Render("Lançar OPA Hostil")))
	b.WriteString(fmt.Sprintf("║  %s                                                                  ║\n",
		grayStyle.Render("[ESC] Cancelar e Retornar ao Terminal")))
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

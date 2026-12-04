package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalEquityIssue renders the equity dilution & capital raise configuration modal.
func RenderModalEquityIssue(w *domain.World, selectedQtyIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa."
	}
	player := w.GetPlayer()

	quantities := []int64{500000, 1000000, 2000000, 5000000, 10000000, 25000000}
	if selectedQtyIdx < 0 {
		selectedQtyIdx = 0
	}
	if selectedQtyIdx >= len(quantities) {
		selectedQtyIdx = len(quantities) - 1
	}
	sharesToIssue := quantities[selectedQtyIdx]

	capitalRaised := int64(float64(sharesToIssue) * corp.SharePrice * 0.95)
	currentTotalShares := corp.TotalShares
	projectedTotalShares := currentTotalShares + sharesToIssue

	playerShares := int64(0)
	if player != nil {
		playerShares = corp.CapTable[player.ID]
	}
	currentFounderPct := (float64(playerShares) / float64(currentTotalShares)) * 100.0
	projectedFounderPct := (float64(playerShares) / float64(projectedTotalShares)) * 100.0

	controlStatus := greenStyle.Render("★ CONTROLE ABSOLUTO PRESERVADO (>50%)")
	if projectedFounderPct < 50.0 {
		controlStatus = redStyle.Render("⚠ RISCO DE PERDA DE CONTROLE MAJORITÁRIO (<50%)")
	} else if projectedFounderPct < 55.0 {
		controlStatus = goldStyle.Render("● CONTROLE PRÓXIMO DO LIMIAR DE RISCO")
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render("MERCADO DE CAPITAIS"), purpleStyle.Render("EMISSÃO PRIMÁRIA DE AÇÕES & DILUIÇÃO")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  EMPRESA:     %-26s  VALUATION:    %-14s  PREÇO/AÇÃO: %-10s ║\n",
		cyanStyle.Render(corp.Name), goldStyle.Render(FormatMoney(corp.Valuation)), fmt.Sprintf("$%.2f", corp.SharePrice)))
	b.WriteString(fmt.Sprintf("║  CAIXA ATUAL: %-26s  DÍVIDA TOTAL: %-14s  TOTAL AÇÕES:%-10s ║\n",
		greenStyle.Render(FormatMoney(corp.Cash)), redStyle.Render(FormatMoney(corp.TotalDebt)), FormatMoney(currentTotalShares)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  " + goldStyle.Render("SELECIONE O LOTE DE NOVAS AÇÕES A EMITIR:") + "                                              ║\n")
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
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString(fmt.Sprintf("║  CAPITAL NOVO ESTIMADO (+CAIXA):   %-18s  TAXA DE SUBSCRIÇÃO: 5.0%%        ║\n",
		greenStyle.Render(FormatMoney(capitalRaised))))
	b.WriteString(fmt.Sprintf("║  PARTICIPAÇÃO DO FUNDADOR:         %-5.1f%% → %-16s (Diluição: %-5.1f%%)       ║\n",
		currentFounderPct, greenStyle.Render(fmt.Sprintf("%.1f%%", projectedFounderPct)), currentFounderPct-projectedFounderPct))
	b.WriteString(fmt.Sprintf("║  STATUS DE GOVERNANÇA PÓS-EMISSÃO: %-71s ║\n", controlStatus))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[←/→] Ajustar Lote de Emissão  [Enter] Autorizar Aumento de Capital  [Esc] Cancelar") + "         ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

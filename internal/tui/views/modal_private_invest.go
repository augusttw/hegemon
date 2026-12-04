package views

import (
	"fmt"
	"hegemon/internal/domain"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalPrivateInvest renders the private equity investment & buyout negotiation desk.
func RenderModalPrivateInvest(w *domain.World, selectedCorpIdx int, selectedOfferIdx int, isCorporateInvestor bool, width int) string {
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

	// Collect unlisted / private companies
	var privateCorps []string
	for id, c := range w.Corporations {
		if !c.IsPubliclyTraded && !c.IsBankrupt && (playerCorp == nil || c.ID != playerCorp.ID) {
			privateCorps = append(privateCorps, id)
		}
	}
	sort.Strings(privateCorps)

	if len(privateCorps) == 0 {
		return "Nenhuma empresa de capital fechado disponível para negociação direta."
	}

	if selectedCorpIdx < 0 {
		selectedCorpIdx = 0
	}
	if selectedCorpIdx >= len(privateCorps) {
		selectedCorpIdx = len(privateCorps) - 1
	}

	target := w.Corporations[privateCorps[selectedCorpIdx]]

	offers := []int64{5000000, 10000000, 25000000, 50000000, 100000000, 250000000}
	if selectedOfferIdx < 0 {
		selectedOfferIdx = 0
	}
	if selectedOfferIdx >= len(offers) {
		selectedOfferIdx = len(offers) - 1
	}
	offerCash := offers[selectedOfferIdx]

	buyerID := player.ID
	availableCash := player.Wealth
	buyerLabel := fmt.Sprintf("Patrimônio Pessoal de %s", player.FullName())
	if isCorporateInvestor && playerCorp != nil {
		buyerID = playerCorp.ID
		availableCash = playerCorp.Cash
		buyerLabel = fmt.Sprintf("Tesouraria Corporativa de %s", playerCorp.Name)
	}

	currentShares := target.CapTable[buyerID]
	currentPct := target.GetOwnershipPercentage(buyerID)

	requestedShares := int64(float64(offerCash) / target.SharePrice)
	if requestedShares <= 0 {
		requestedShares = target.TotalShares / 10
	}
	projectedTotalShares := target.TotalShares + requestedShares
	projectedPct := (float64(currentShares+requestedShares) / float64(projectedTotalShares)) * 100.0

	// Likelihood of founder acceptance
	score := 50
	if target.Cash < 5000000 {
		score += 35
	}
	if target.TotalDebt > int64(float64(target.Valuation)*0.35) {
		score += 20
	}
	impliedVal := float64(offerCash) / (float64(requestedShares) / float64(projectedTotalShares))
	if impliedVal >= float64(target.Valuation)*1.10 {
		score += 25
	} else if impliedVal < float64(target.Valuation)*0.80 {
		score -= 40
	}
	rel := w.RelGraph.GetRelationship(player.ID, target.CEO_ID)
	if rel != nil {
		score += (rel.Trust - 50) / 2
	}

	willingnessBadge := redStyle.Render("BAIXA (Risco de Recusa)")
	if score >= 75 {
		willingnessBadge = greenStyle.Render("MUITO ALTA (Acordo Iminente)")
	} else if score >= 50 {
		willingnessBadge = goldStyle.Render("MODERADA (Negociável)")
	}

	targetCEOName := target.CEO_ID
	if p, ok := w.People[target.CEO_ID]; ok {
		targetCEOName = p.FullName()
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-53s ║\n", titleStyle.Render("NEGOCIAÇÃO PRIVADA & PRIVATE EQUITY"), purpleStyle.Render("RODADA DE APORTE ESTRATÉGICO")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  EMPRESA ALVO: %-28s  FUNDADOR/CEO: %-22s  PAÍS: %-14s ║\n",
		cyanStyle.Render(target.Name), goldStyle.Render(targetCEOName), grayStyle.Render(target.CountryID)))
	b.WriteString(fmt.Sprintf("║  VALUATION:    %-16s  CAIXA ATUAL:  %-15s  DÍVIDA TOTAL: %-15s ║\n",
		goldStyle.Render(FormatMoney(target.Valuation)), greenStyle.Render(FormatMoney(target.Cash)), redStyle.Render(FormatMoney(target.TotalDebt))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  " + cyanStyle.Render("EMPRESAS PRIVADAS DISPONÍVEIS PARA INVESTIMENTO:") + "                                           ║\n")
	var corpPills []string
	for i, cID := range privateCorps {
		cObj := w.Corporations[cID]
		lbl := fmt.Sprintf("[%d] %s", i+1, cObj.Name)
		if len(lbl) > 22 {
			lbl = lbl[:20] + ".."
		}
		if i == selectedCorpIdx {
			corpPills = append(corpPills, greenStyle.Render(lbl))
		} else {
			corpPills = append(corpPills, grayStyle.Render(lbl))
		}
	}
	b.WriteString(fmt.Sprintf("║  %s\n", strings.Join(corpPills, " ")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString(fmt.Sprintf("║  ORIGEM DOS RECURSOS: %-40s  SALDO DISPONÍVEL: %-16s ║\n",
		purpleStyle.Render(buyerLabel), goldStyle.Render(FormatMoney(availableCash))))
	b.WriteString(fmt.Sprintf("║  SUA PARTICIPAÇÃO ATUAL: %-14s (%4.1f%%)   PARTICIPAÇÃO PROJETADA: %-14s (%4.1f%%) ║\n",
		FormatMoney(currentShares), currentPct, greenStyle.Render(FormatMoney(currentShares+requestedShares)), projectedPct))
	b.WriteString(fmt.Sprintf("║  RECEPTIVIDADE DOS FUNDADORES: %-73s ║\n", willingnessBadge))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  " + goldStyle.Render("PROPOSTA DE APORTE DE CAPITAL ($):") + "                                                          ║\n")
	var amtPills []string
	for i, amt := range offers {
		render := FormatMoney(amt)
		if i == selectedOfferIdx {
			render = greenStyle.Render(fmt.Sprintf("[ %s ]", render))
		} else {
			render = grayStyle.Render(fmt.Sprintf("  %s  ", render))
		}
		amtPills = append(amtPills, render)
	}
	b.WriteString(fmt.Sprintf("║  %s ║\n", strings.Join(amtPills, " ")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[F] Alternar Conta  [↑/↓] Selecionar Empresa  [←/→] Ajustar Oferta  [Enter] Propor  [Esc] Cancelar") + " ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

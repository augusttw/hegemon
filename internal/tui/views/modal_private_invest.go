package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderModalPrivateInvest renders the private equity negotiation desk.
func RenderModalPrivateInvest(w *domain.World, selectedCorpIdx int, selectedOfferIdx int, isCorporateInvestor bool, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	privateCorps := make([]string, 0)
	for id, c := range w.Corporations {
		if !c.IsPubliclyTraded && !c.IsBankrupt && (playerCorp == nil || c.ID != playerCorp.ID) {
			privateCorps = append(privateCorps, id)
		}
	}
	sort.Strings(privateCorps)
	if len(privateCorps) == 0 {
		return Modal("PRIVATE EQUITY", width, StyleMuted.Render("Nenhuma empresa de capital fechado disponível."))
	}
	if selectedCorpIdx < 0 || selectedCorpIdx >= len(privateCorps) {
		selectedCorpIdx = 0
	}
	target := w.Corporations[privateCorps[selectedCorpIdx]]
	offers := []int64{5_000_000, 10_000_000, 25_000_000, 50_000_000, 100_000_000, 250_000_000}
	if selectedOfferIdx < 0 || selectedOfferIdx >= len(offers) {
		selectedOfferIdx = 0
	}
	offerCash := offers[selectedOfferIdx]

	buyerID := player.ID
	availableCash := player.Wealth
	buyerLabel := "Patrimônio pessoal"
	if isCorporateInvestor && playerCorp != nil {
		buyerID = playerCorp.ID
		availableCash = playerCorp.Cash
		buyerLabel = "Tesouraria de " + playerCorp.Name
	}
	currentShares := target.CapTable[buyerID]
	currentPct := target.GetOwnershipPercentage(buyerID)
	requestedShares := int64(0)
	if target.SharePrice > 0 {
		requestedShares = int64(float64(offerCash) / target.SharePrice)
	}
	projectedTotal := target.TotalShares + requestedShares
	projectedPct := 0.0
	if projectedTotal > 0 {
		projectedPct = float64(currentShares+requestedShares) / float64(projectedTotal) * 100
	}
	score := 50
	if target.Cash < 5_000_000 {
		score += 35
	}
	if target.TotalDebt > int64(float64(target.Valuation)*0.35) {
		score += 20
	}
	if rel := w.RelGraph.GetRelationship(player.ID, target.CEO_ID); rel != nil {
		score += (rel.Trust - 50) / 2
	}
	willingness := StyleRed.Render("baixa")
	if score >= 75 {
		willingness = StyleGreen.Render("muito alta")
	} else if score >= 50 {
		willingness = StyleGold.Render("moderada")
	}
	ceo := target.CEO_ID
	if p := w.People[target.CEO_ID]; p != nil {
		ceo = p.FullName()
	}

	pills := make([]string, 0, len(privateCorps))
	for i, id := range privateCorps {
		c := w.Corporations[id]
		label := c.Ticker
		if i == selectedCorpIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	amountPills := make([]string, 0, len(offers))
	for i, amount := range offers {
		label := FormatMoney(amount)
		if i == selectedOfferIdx {
			amountPills = append(amountPills, StyleTabActive.Render(" "+label+" "))
		} else {
			amountPills = append(amountPills, StyleMuted.Render(" "+label+" "))
		}
	}

	body := []string{
		fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(target.Name), StyleFaint.Render(target.Ticker), StyleMuted.Render(countryName(w, target.CountryID))),
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("valuation"), FormatMoney(target.Valuation), StyleFaint.Render("caixa"), FormatMoney(target.Cash), StyleFaint.Render("dívida"), FormatMoney(target.TotalDebt)),
		fmt.Sprintf("%s %s", StyleFaint.Render("CEO"), StyleText.Render(ceo)),
		"",
		StyleGold.Bold(true).Render("EMPRESAS PRIVADAS"),
		strings.Join(pills, " "),
		"",
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("conta"), StyleText.Render(buyerLabel), StyleFaint.Render("saldo"), FormatMoney(availableCash)),
		fmt.Sprintf("%s %s (%.1f%%) → %s (%.1f%%)", StyleFaint.Render("posição"), FormatShares(currentShares), currentPct, StyleGreen.Render(FormatShares(currentShares+requestedShares)), projectedPct),
		fmt.Sprintf("%s %s", StyleFaint.Render("receptividade"), willingness),
		"",
		StyleGold.Bold(true).Render("PROPOSTA DE APORTE"),
		strings.Join(amountPills, " "),
		"",
		StyleMuted.Render("F alternar conta   ↑/↓ empresa   ←/→ oferta   Enter propor   Esc cancelar"),
	}
	return Modal("NEGOCIAÇÃO PRIVADA  ·  PRIVATE EQUITY", width, body...)
}

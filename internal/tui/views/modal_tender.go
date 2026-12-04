package views

import (
	"fmt"

	"hegemon/internal/domain"
	"hegemon/internal/domain/politics"
)

// RenderModalTender presents the trade-offs of a binding public bid.
func RenderModalTender(w *domain.World, tenderIdx, strategyIdx, width int) string {
	if width <= 0 {
		width = 100
	}
	if w == nil || tenderIdx < 0 || tenderIdx >= len(w.GovTenders) {
		return Modal("LICITAÇÃO PÚBLICA", width, StyleMuted.Render("Licitação indisponível."))
	}
	tender := w.GovTenders[tenderIdx]
	corp := w.GetPlayerCorp()
	strategies := []struct {
		name        politics.BidStrategy
		priceFactor float64
		prepFactor  float64
		techBoost   int
		description string
	}{
		{politics.BidBalanced, 0.92, 0.01, 8, "Equilibra preço competitivo, engenharia e compliance."},
		{politics.BidLean, 0.78, 0.005, 1, "Maximiza nota de preço, comprimindo margem e tolerância a falhas."},
		{politics.BidPremium, 1.08, 0.02, 15, "Projeto técnico superior, mais caro e intensivo em preparação."},
	}
	if strategyIdx < 0 || strategyIdx >= len(strategies) {
		strategyIdx = 0
	}

	body := []string{
		StyleText.Bold(true).Render(tender.Title),
		fmt.Sprintf("%s  %s  %s %d anos  %s S%d", StyleFaint.Render("orçamento"), StyleGreen.Render(FormatMoney(tender.AnnualBudget)+"/ano"), StyleFaint.Render("duração"), tender.ContractYears, StyleFaint.Render("prazo"), tender.DeadlineWeek),
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("país"), countryName(w, tender.CountryID), StyleFaint.Render("setor"), sectorLabel(tender.SectorID), StyleFaint.Render("corte"), fmt.Sprintf("tech %d / governo %d", tender.RequiredTechRating, tender.RequiredGovAccess)),
		"",
	}
	if corp != nil {
		status := StyleGreen.Render("elegível")
		if corp.TechRating < tender.RequiredTechRating || corp.GovAccess < tender.RequiredGovAccess {
			status = StyleRed.Render("abaixo do corte — proposta permitida com penalidade")
		}
		body = append(body, fmt.Sprintf("%s tech %d · governo %d · segurança %d  %s", StyleFaint.Render("sua capacidade:"), corp.TechRating, corp.GovAccess, corp.SecurityRating, status), "")
	}

	body = append(body, StyleGold.Bold(true).Render("ESTRATÉGIA DE PROPOSTA"))
	for i, strategy := range strategies {
		cursor := "  "
		name := StyleText.Render(string(strategy.name))
		if i == strategyIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(string(strategy.name))
		}
		prep := int64(float64(tender.AnnualBudget) * strategy.prepFactor)
		if prep < 250_000 {
			prep = 250_000
		}
		price := int64(float64(tender.AnnualBudget) * strategy.priceFactor)
		body = append(body,
			fmt.Sprintf("%s%s  %s  %s  %s", cursor, name, StyleFaint.Render("preço "+FormatMoney(price)+"/ano"), StyleFaint.Render("preparo "+FormatMoney(prep)), StyleFaint.Render(fmt.Sprintf("técnica +%d", strategy.techBoost))),
			"    "+StyleMuted.Render(strategy.description),
		)
	}
	body = append(body, "", StyleMuted.Render("↑/↓ estratégia   Enter protocolar   Esc cancelar"))
	return Modal("SALA DE PROPOSTAS  ·  LICITAÇÃO PÚBLICA", width, body...)
}

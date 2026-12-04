package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/politics"
	"strings"
)

// RenderModalTender presents the economic trade-offs of a binding public bid.
func RenderModalTender(w *domain.World, tenderIdx, strategyIdx, width int) string {
	if w == nil || tenderIdx < 0 || tenderIdx >= len(w.GovTenders) {
		return "Licitação indisponível."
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
	if width > 0 && width < 96 {
		var compact strings.Builder
		compact.WriteString(StyleTitle.Render("⚖ PROPOSTA GOVERNAMENTAL") + "\n")
		compact.WriteString(StyleCyan.Render(truncateText(tender.Title, 54)) + "\n")
		compact.WriteString(fmt.Sprintf("%s/ano  %d anos  prazo S%d\n", StyleGreen.Render(FormatMoney(tender.AnnualBudget)), tender.ContractYears, tender.DeadlineWeek))
		compact.WriteString(fmt.Sprintf("Corte: Tech %d  Governo %d\n", tender.RequiredTechRating, tender.RequiredGovAccess))
		if corp != nil {
			compact.WriteString(fmt.Sprintf("Sua capacidade: Tech %d  Governo %d  Segurança %d\n", corp.TechRating, corp.GovAccess, corp.SecurityRating))
		}
		compact.WriteString("\n" + StyleGold.Render("ESTRATÉGIA") + "\n")
		for i, strategy := range strategies {
			cursor := " "
			if i == strategyIdx {
				cursor = "►"
			}
			prep := int64(float64(tender.AnnualBudget) * strategy.prepFactor)
			if prep < 250000 {
				prep = 250000
			}
			price := int64(float64(tender.AnnualBudget) * strategy.priceFactor)
			compact.WriteString(fmt.Sprintf("%s %s\n", cursor, StyleCyan.Render(string(strategy.name))))
			compact.WriteString(fmt.Sprintf("  Preço %s  Preparo %s  Técnica +%d\n", FormatMoney(price), FormatMoney(prep), strategy.techBoost))
			compact.WriteString("  " + StyleSlate.Render(truncateText(strategy.description, 54)) + "\n")
		}
		compact.WriteString("\n" + StyleSlate.Render("↑/↓ estratégia  Enter protocolar  Esc cancelar") + "\n")
		return compact.String()
	}

	var b strings.Builder
	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s                                                                    ║\n", StyleGold.Render("⚖ SALA DE PROPOSTAS // LICITAÇÃO PÚBLICA")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %-88s ║\n", StyleCyan.Render(truncateText(tender.Title, 72))))
	b.WriteString(fmt.Sprintf("║  País: %-20s  Setor: %-14s  Orçamento/ano: %-12s  Duração: %d anos ║\n",
		tender.CountryID, tender.SectorID, StyleGreen.Render(FormatMoney(tender.AnnualBudget)), tender.ContractYears))
	b.WriteString(fmt.Sprintf("║  Corte mínimo: Tecnologia %d | Acesso Governamental %d | Encerramento na semana %d      ║\n",
		tender.RequiredTechRating, tender.RequiredGovAccess, tender.DeadlineWeek))
	if corp != nil {
		eligibility := RenderBadge("ELEGÍVEL", "green")
		if corp.TechRating < tender.RequiredTechRating || corp.GovAccess < tender.RequiredGovAccess {
			eligibility = RenderBadge("ABAIXO DO CORTE — PROPOSTA PERMITIDA COM PENALIDADE", "red")
		}
		b.WriteString(fmt.Sprintf("║  Sua capacidade: Tech %d | Governo %d | Segurança %d  %s ║\n",
			corp.TechRating, corp.GovAccess, corp.SecurityRating, eligibility))
	}
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	for i, strategy := range strategies {
		cursor := "  "
		name := StyleSlate.Render(string(strategy.name))
		if i == strategyIdx {
			cursor = "► "
			name = StyleGold.Render(string(strategy.name))
		}
		prep := int64(float64(tender.AnnualBudget) * strategy.prepFactor)
		if prep < 250000 {
			prep = 250000
		}
		price := int64(float64(tender.AnnualBudget) * strategy.priceFactor)
		b.WriteString(fmt.Sprintf("║ %s%-22s  Preço/ano: %-11s  Preparação: %-9s  Oferta técnica: +%-2d ║\n",
			cursor, name, StyleGreen.Render(FormatMoney(price)), StyleGold.Render(FormatMoney(prep)), strategy.techBoost))
		b.WriteString(fmt.Sprintf("║    %-88s ║\n", StyleSlate.Render(strategy.description)))
	}
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  O vencedor será decidido por tecnologia, acesso, segurança, preço, presença local e preparo. ║\n")
	b.WriteString("║  [↑/↓ ou ←/→] Estratégia   [Enter] Protocolar proposta vinculante   [Esc] Cancelar          ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")
	return b.String()
}

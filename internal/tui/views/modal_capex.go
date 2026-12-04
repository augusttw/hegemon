package views

import (
	"fmt"
	"math"
	"strings"

	"hegemon/internal/domain"
)

// CapexAmounts defines selectable capital investment tiers.
var CapexAmounts = []int64{
	2_000_000, 5_000_000, 10_000_000, 25_000_000,
	50_000_000, 100_000_000, 250_000_000, 500_000_000,
}

// CapexTargetNames lists investment dimensions.
var CapexTargetNames = []string{
	"Qualidade operacional",
	"Inovação & tecnologia",
	"Marca & reputação",
	"Alcance logístico",
}

// CalculateEstimatedCapexGain calculates diminishing returns for a capex amount.
func CalculateEstimatedCapexGain(amount int64, currentRating float64) float64 {
	if amount <= 0 {
		return 0
	}
	millions := float64(amount) / 1_000_000
	headroom := (105.0 - currentRating) / 100.0
	if headroom < 0.05 {
		headroom = 0.05
	}
	gain := math.Sqrt(millions) * 2.2 * headroom
	if gain < 0.1 {
		gain = 0.1
	}
	return gain
}

// RenderModalCapex renders the capital allocation studio.
func RenderModalCapex(w *domain.World, selectedDivIdx, selectedTargetIdx, selectedAmountIdx, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	if corp == nil || len(corp.Divisions) == 0 {
		return Modal("ORÇAMENTO DE CAPITAL", width, StyleMuted.Render("Nenhuma divisão operacional disponível para receber investimento."))
	}
	if selectedDivIdx < 0 || selectedDivIdx >= len(corp.Divisions) {
		selectedDivIdx = 0
	}
	div := corp.Divisions[selectedDivIdx]
	if selectedTargetIdx < 0 || selectedTargetIdx >= len(CapexTargetNames) {
		selectedTargetIdx = 0
	}
	if selectedAmountIdx < 0 || selectedAmountIdx >= len(CapexAmounts) {
		selectedAmountIdx = 0
	}
	amount := CapexAmounts[selectedAmountIdx]

	values := []float64{div.QualityRating, div.TechAdvantage, div.BrandPower, div.DistributionReach}
	current := values[selectedTargetIdx]
	gain := CalculateEstimatedCapexGain(amount, current)
	projected := math.Min(100, current+gain)

	body := []string{
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("caixa"), FormatMoney(corp.Cash), StyleFaint.Render("divisão"), StyleText.Bold(true).Render(div.Name)),
		"",
		StyleGold.Bold(true).Render("1. DIMENSÃO COMPETITIVA"),
	}
	for i, name := range CapexTargetNames {
		cursor := "  "
		line := fmt.Sprintf("%s %s %3.0f/100", Fit(name, 28), MiniGauge(values[i], 8), values[i])
		if i == selectedTargetIdx {
			cursor = StyleGold.Render("▸ ")
			line = StyleGold.Render(Fit(name, 28)) + " " + MiniGauge(values[i], 8) + " " + StyleText.Render(fmt.Sprintf("%3.0f/100", values[i]))
		}
		body = append(body, cursor+line)
	}

	pills := make([]string, 0, len(CapexAmounts))
	for i, a := range CapexAmounts {
		label := FormatMoney(a)
		if i == selectedAmountIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	body = append(body, "", StyleGold.Bold(true).Render("2. VALOR DO APORTE"), strings.Join(pills, " "))

	cashStatus := StyleGreen.Render("saldo suficiente")
	if corp.Cash < amount {
		cashStatus = StyleRed.Render("saldo insuficiente")
	}
	body = append(body, "",
		StyleGold.Bold(true).Render("PROJEÇÃO"),
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("aporte"), FormatMoney(amount), StyleFaint.Render("saldo após"), FormatMoney(corp.Cash-amount), StyleFaint.Render("status"), cashStatus),
		fmt.Sprintf("%s %.0f  →  %s  →  %s %.0f", StyleFaint.Render("nível atual"), current, StyleGreen.Render(fmt.Sprintf("+%.1f pts", gain)), StyleFaint.Render("projetado"), projected),
		StyleMuted.Render("Retornos são decrescentes perto do limite de 100."),
		"",
		StyleMuted.Render("↑/↓ dimensão   ←/→ valor   Tab divisão   Enter confirmar   Esc voltar"),
	)
	return Modal("ORÇAMENTO DE CAPITAL", width, body...)
}

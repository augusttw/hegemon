package views

import (
	"fmt"
	"hegemon/internal/domain"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
)

// CapexAmounts defines selectable capital investment tiers.
var CapexAmounts = []int64{
	2000000,
	5000000,
	10000000,
	25000000,
	50000000,
	100000000,
	250000000,
	500000000,
}

// CapexTargetNames lists investment dimensions.
var CapexTargetNames = []string{
	"Qualidade Fabril (Quality)",
	"Inovação & Tecnologia (Tech)",
	"Campanha de Marca (Brand)",
	"Alcance Logístico (Distribution)",
}

// CalculateEstimatedCapexGain calculates diminishing returns gain for a given capex amount.
func CalculateEstimatedCapexGain(amount int64, currentRating float64) float64 {
	if amount <= 0 {
		return 0.0
	}
	millions := float64(amount) / 1000000.0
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

// RenderModalCapex renders the interactive capital allocation studio modal.
func RenderModalCapex(w *domain.World, selectedDivIdx, selectedTargetIdx, selectedAmountIdx, width int) string {
	var b strings.Builder

	corp := w.GetPlayerCorp()
	if corp == nil || len(corp.Divisions) == 0 {
		return "Nenhuma divisão operacional disponível para receber investimento."
	}

	if selectedDivIdx < 0 {
		selectedDivIdx = 0
	}
	if selectedDivIdx >= len(corp.Divisions) {
		selectedDivIdx = len(corp.Divisions) - 1
	}
	div := corp.Divisions[selectedDivIdx]

	if selectedTargetIdx < 0 {
		selectedTargetIdx = 0
	}
	if selectedTargetIdx >= len(CapexTargetNames) {
		selectedTargetIdx = len(CapexTargetNames) - 1
	}

	if selectedAmountIdx < 0 {
		selectedAmountIdx = 0
	}
	if selectedAmountIdx >= len(CapexAmounts) {
		selectedAmountIdx = len(CapexAmounts) - 1
	}
	amount := CapexAmounts[selectedAmountIdx]

	// Styles
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	activePill := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#0284C7")).Foreground(lipgloss.Color("#FFFFFF")).Padding(0, 1)
	inactivePill := lipgloss.NewStyle().Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#94A3B8")).Padding(0, 1)

	// Calculate current rating & projected gains
	currentVal := div.QualityRating
	switch selectedTargetIdx {
	case 1:
		currentVal = div.TechAdvantage
	case 2:
		currentVal = div.BrandPower
	case 3:
		currentVal = div.DistributionReach
	}

	estGain := CalculateEstimatedCapexGain(amount, currentVal)
	newVal := currentVal + estGain
	if newVal > 100.0 {
		newVal = 100.0
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // ESTÚDIO DE ALOCAÇÃO DE CAPEX ESTRATÉGICO                ║\n", titleStyle.Render("ORÇAMENTO DE CAPITAL")))
	b.WriteString(fmt.Sprintf("║  CAIXA DA CORPORAÇÃO: %-14s  DIVISÃO: %-42s ║\n",
		goldStyle.Render(FormatMoney(corp.Cash)), cyanStyle.Render(div.Name)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// 1. Target Dimension Selection
	b.WriteString("║  " + goldStyle.Render("1. SELECIONE A DIMENSÃO COMPETITIVA A APRIMORAR:") + "                                         ║\n")
	for i, name := range CapexTargetNames {
		prefix := "  "
		var val float64
		switch i {
		case 0:
			val = div.QualityRating
		case 1:
			val = div.TechAdvantage
		case 2:
			val = div.BrandPower
		case 3:
			val = div.DistributionReach
		}

		bar := RenderProgressBar(val, 100, 7, "#38BDF8", "#334155")
		line := fmt.Sprintf("[%d] %-34s  Nível Atual: %s %4.1f/100", i+1, name, bar, val)

		if i == selectedTargetIdx {
			prefix = "► "
			b.WriteString(fmt.Sprintf("║ %s%s ║\n", prefix, cyanStyle.Render(line)))
		} else {
			b.WriteString(fmt.Sprintf("║ %s%s ║\n", prefix, grayStyle.Render(line)))
		}
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// 2. Interactive Amount Selection Slider
	b.WriteString("║  " + goldStyle.Render("2. ESCOLHA O VALOR DE CAPITAL A INVESTIR (USE [← / →]):") + "                                 ║\n")
	var amtPills []string
	for i, amt := range CapexAmounts {
		label := FormatMoney(amt)
		if i == selectedAmountIdx {
			amtPills = append(amtPills, activePill.Render(label))
		} else {
			amtPills = append(amtPills, inactivePill.Render(label))
		}
	}
	b.WriteString(fmt.Sprintf("║  %s ║\n", strings.Join(amtPills, " ")))

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// 3. Projected Impact Preview
	b.WriteString("║  " + purpleStyle.Render("PROJEÇÃO DE RESULTADO & RETORNO DO INVESTIMENTO:") + "                                        ║\n")

	statusCash := greenStyle.Render("Saldo suficiente")
	if corp.Cash < amount {
		statusCash = redStyle.Render("SALDO INSUFICIENTE NO CAIXA")
	}

	b.WriteString(fmt.Sprintf("║  • Aporte Selecionado: %-12s   • Saldo Após Aporte: %-12s (%s)    ║\n",
		goldStyle.Render(FormatMoney(amount)), goldStyle.Render(FormatMoney(corp.Cash-amount)), statusCash))
	b.WriteString(fmt.Sprintf("║  • Nível Atual: %-4.1f/100  ──►  • Ganho Estimado: %s  ──►  • Nível Projetado: %s ║\n",
		currentVal, greenStyle.Render(fmt.Sprintf("+%.1f pts", estGain)), cyanStyle.Render(fmt.Sprintf("%.1f/100", newVal))))
	b.WriteString(fmt.Sprintf("║    %s\n",
		grayStyle.Render("(Observa retornos marginais decrescentes conforme o índice se aproxima da fronteira 100)")))

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Área  [←/→] Alterar Valor  [Tab] Trocar Divisão  [Enter] Confirmar Aporte  [Esc] Voltar") + " ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

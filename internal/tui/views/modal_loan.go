package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalLoan renders the interactive bank and family loan acquisition wizard.
func RenderModalLoan(w *domain.World, selectedBankIdx int, selectedAmountIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	fam := w.GetPlayerFamily()
	trustCash := int64(0)
	if fam != nil {
		trustCash = fam.TrustFundCash
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // SELEÇÃO DE CRÉDITO & LIQUIDEZ CORPORATIVA                        ║\n", titleStyle.Render("MERCADO DE CRÉDITO")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("ESCOLHA A INSTITUIÇÃO FINANCEIRA CREDORA:") + "                                                 ║\n")

	// Option 0: Family Trust Fund
	prefixFam := "  "
	if selectedBankIdx == 0 {
		prefixFam = "► "
	}
	b.WriteString(fmt.Sprintf("║ %s[0] %-34s  Taxa: %-4s  Disponível no Fundo: %-12s ║\n",
		prefixFam, purpleStyle.Render(fmt.Sprintf("Fundo Familiar da Casa %s", fam.Surname)), greenStyle.Render("2.0%"), goldStyle.Render(FormatMoney(trustCash))))
	b.WriteString("║      (Mútuo familiar com juros subsidiados sem análise de crédito bancária)                  ║\n")
	b.WriteString("║                                                                                              ║\n")

	// Options 1-4: Available Commercial Banks
	banks := corporation.AvailableBanks()
	for i, bank := range banks {
		prefix := "  "
		if selectedBankIdx == i+1 {
			prefix = "► "
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-34s  Taxa: %-4.2f%%  Teto: %-10s  Rating Mín: %-3s    ║\n",
			prefix, i+1, cyanStyle.Render(bank.Name), bank.BaseRate*100, FormatMoney(bank.MaxLoanCap), goldStyle.Render(bank.MinRating)))
		b.WriteString(fmt.Sprintf("║      %s\n", grayStyle.Render(bank.Description)))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("VALOR DO CRÉDITO A CONTRATAR:") + "                                                              ║\n")
	amounts := []int64{10000000, 25000000, 50000000, 100000000, 250000000}
	var amtPills []string
	for i, amt := range amounts {
		render := FormatMoney(amt)
		if i == selectedAmountIdx {
			render = greenStyle.Render(fmt.Sprintf("[ %s ]", render))
		} else {
			render = grayStyle.Render(fmt.Sprintf("  %s  ", render))
		}
		amtPills = append(amtPills, render)
	}
	b.WriteString(fmt.Sprintf("║  %s  ║\n", strings.Join(amtPills, "   ")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Escolher Banco  [←/→] Ajustar Valor  [Enter] Contratar Empréstimo  [Esc] Cancelar") + "     ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

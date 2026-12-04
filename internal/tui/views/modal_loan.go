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
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))

	fam := w.GetPlayerFamily()
	trustCash := int64(0)
	if fam != nil {
		trustCash = fam.TrustFundCash
	}
	corp := w.GetPlayerCorp()
	corpRating := "B"
	var totalDebt, maxCapacity int64
	if corp != nil {
		corpRating = corp.EvaluateCreditRating()
		totalDebt = corp.TotalDebt
		maxCapacity = corp.MaxBorrowingCapacity()
	}

	ratingColor := greenStyle
	if corpRating == "BBB" {
		ratingColor = goldStyle
	} else if corpRating == "B" || corpRating == "CCC" {
		ratingColor = redStyle
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render("MERCADO DE CRÉDITO"), purpleStyle.Render("ANÁLISE DE RISCO & CONTRATAÇÃO DE DÍVIDA")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  RATING DA EMPRESA: %-12s  DÍVIDA ATUAL: %-15s  CAPACIDADE MÁXIMA: %-16s ║\n",
		ratingColor.Render(corpRating), goldStyle.Render(FormatMoney(totalDebt)), cyanStyle.Render(FormatMoney(maxCapacity))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("ESCOLHA A INSTITUIÇÃO FINANCEIRA CREDORA:") + "                                                 ║\n")

	// Option 0: Family Trust Fund
	prefixFam := "  "
	if selectedBankIdx == 0 {
		prefixFam = "► "
	}
	b.WriteString(fmt.Sprintf("║ %s[0] %-34s  Taxa: %-4s  Disponível no Fundo: %-12s ║\n",
		prefixFam, purpleStyle.Render(fmt.Sprintf("Fundo Familiar da Casa %s", fam.Surname)), greenStyle.Render("2.0%"), goldStyle.Render(FormatMoney(trustCash))))
	b.WriteString("║      (Mútuo familiar com juros subsidiados sem análise de risco bancária)                    ║\n")
	b.WriteString("║                                                                                              ║\n")

	// Options 1-4: Available Commercial Banks
	banks := corporation.AvailableBanks()
	for i, bank := range banks {
		prefix := "  "
		if selectedBankIdx == i+1 {
			prefix = "► "
		}
		eligible := corporation.RatingScore(corpRating) >= corporation.RatingScore(bank.MinRating)
		statusBadge := greenStyle.Render("✓ ELEGÍVEL")
		if !eligible {
			statusBadge = redStyle.Render("✗ RATING BAIXO")
		}

		b.WriteString(fmt.Sprintf("║ %s[%d] %-30s Taxa: %-4.2f%% Teto: %-8s Rating: %-3s %-16s ║\n",
			prefix, i+1, cyanStyle.Render(bank.Name), bank.BaseRate*100, FormatMoney(bank.MaxLoanCap), goldStyle.Render(bank.MinRating), statusBadge))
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
	b.WriteString(fmt.Sprintf("║  %s %s │ %s %s │ %s %s ║\n",
		goldStyle.Render("[▲/▼]"), grayStyle.Render("Escolher Banco"),
		goldStyle.Render("[◄/►]"), grayStyle.Render("Ajustar Valor"),
		greenStyle.Render("[ENTER]"), grayStyle.Render("Contratar Empréstimo")))
	b.WriteString(fmt.Sprintf("║  %s                                                                  ║\n",
		grayStyle.Render("[ESC] Cancelar e Retornar ao Terminal")))
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

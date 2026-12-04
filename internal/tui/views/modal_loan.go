package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
)

// RenderModalLoan renders the credit market wizard.
func RenderModalLoan(w *domain.World, selectedBankIdx int, selectedAmountIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	fam := w.GetPlayerFamily()
	trustCash := int64(0)
	famName := "Família"
	if fam != nil {
		trustCash = fam.TrustFundCash
		famName = fam.Surname
	}
	corp := w.GetPlayerCorp()
	rating := "B"
	var debt, capacity int64
	if corp != nil {
		rating = corp.EvaluateCreditRating()
		debt = corp.TotalDebt
		capacity = corp.MaxBorrowingCapacity()
	}

	body := []string{
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("rating"), StyleGold.Bold(true).Render(rating), StyleFaint.Render("dívida"), FormatMoney(debt), StyleFaint.Render("capacidade"), FormatMoney(capacity)),
		"",
		StyleGold.Bold(true).Render("ESCOLHA O CREDOR"),
	}
	cursor := "  "
	if selectedBankIdx == 0 {
		cursor = StyleGold.Render("▸ ")
	}
	body = append(body, fmt.Sprintf("%s[0] %s  %s  %s", cursor, StyleText.Render("Fundo Familiar "+famName), StyleGreen.Render("2,0% a.a."), FormatMoney(trustCash)))
	body = append(body, "    "+StyleMuted.Render("Mútuo familiar subsidiado, sem análise de risco bancária."))

	for i, bank := range corporation.AvailableBanks() {
		cursor := "  "
		if selectedBankIdx == i+1 {
			cursor = StyleGold.Render("▸ ")
		}
		eligible := corporation.RatingScore(rating) >= corporation.RatingScore(bank.MinRating)
		status := StyleGreen.Render("elegível")
		if !eligible {
			status = StyleRed.Render("rating insuficiente")
		}
		body = append(body,
			fmt.Sprintf("%s[%d] %s  %s  %s  %s", cursor, i+1, StyleText.Render(Truncate(bank.Name, 26)), StyleFaint.Render(fmt.Sprintf("%.2f%%", bank.BaseRate*100)), StyleFaint.Render("teto "+FormatMoney(bank.MaxLoanCap)), status),
			"    "+StyleMuted.Render(Truncate(bank.Description, width-10)),
		)
	}

	amounts := []int64{10_000_000, 25_000_000, 50_000_000, 100_000_000, 250_000_000}
	pills := make([]string, 0, len(amounts))
	for i, amount := range amounts {
		label := FormatMoney(amount)
		if i == selectedAmountIdx {
			pills = append(pills, StyleTabActive.Render(" "+label+" "))
		} else {
			pills = append(pills, StyleMuted.Render(" "+label+" "))
		}
	}
	body = append(body, "", StyleGold.Bold(true).Render("VALOR DO CRÉDITO"), strings.Join(pills, " "))
	body = append(body, "", StyleMuted.Render("↑/↓ credor   ←/→ valor   Enter contratar   Esc cancelar"))
	return Modal("MERCADO DE CRÉDITO", width, body...)
}

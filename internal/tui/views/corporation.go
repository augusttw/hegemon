package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderCorporation renders corporate finance, balance sheet, debt facilities, cap table, and board governance.
func RenderCorporation(w *domain.World, selectedDebtIdx int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}
	player := w.GetPlayer()

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	status := "FECHADA (CAPITAL PRIVADO)"
	if corp.IsPubliclyTraded {
		status = "ABERTA EM BOLSA DE VALORES (IPO ATIVO)"
	}

	b.WriteString("╭─ " + titleStyle.Render("TESOURARIA CORPORATIVA, BANCOS & MERCADO DE CAPITAIS") + " ─────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  EMPRESA:     %-30s  TICKER: %-6s  REGISTRO: %-25s │\n",
		cyanStyle.Render(corp.Name), goldStyle.Render(corp.Ticker), status))
	b.WriteString(fmt.Sprintf("│  VALUATION:   %-15s  PREÇO/AÇÃO:  %-8s  TOTAL DE AÇÕES: %-15s │\n",
		goldStyle.Render(FormatMoney(corp.Valuation)), fmt.Sprintf("$%.2f", corp.SharePrice), FormatMoney(corp.TotalShares)))
	b.WriteString(fmt.Sprintf("│  CAIXA:       %-15s  DÍVIDA TOTAL:%-15s  ALAVANCAGEM:   %-10.2f  │\n",
		greenStyle.Render(FormatMoney(corp.Cash)), redStyle.Render(FormatMoney(corp.TotalDebt)), float64(corp.TotalDebt)/float64(corp.Valuation)))
	b.WriteString(fmt.Sprintf("│  RECEITA/ANO: %-15s  LUCRO LÍQUIDO:%-14s  DIVIDENDOS:    %-13s  │\n",
		greenStyle.Render(FormatMoney(corp.AnnualRevenue)), greenStyle.Render(FormatMoney(corp.AnnualNetIncome)), goldStyle.Render(FormatMoney(corp.DividendsPaid))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Ownership Cap Table
	b.WriteString("│  " + cyanStyle.Render("QUADRO SOCIETÁRIO (CAP TABLE) & CONTROLE ACIONÁRIO") + "                                      │\n")
	pPct := corp.PlayerOwnershipPercentage(player.ID)
	barPlayer := RenderProgressBar(pPct, 100, 8, "#34D399", "#334155")
	b.WriteString(fmt.Sprintf("│  • Protagonista (Você):    %10s ações  %s  (%5.1f%% Votante)             │\n",
		FormatMoney(corp.CapTable[player.ID]), barPlayer, pPct))

	for holder, shares := range corp.CapTable {
		if holder != player.ID {
			pct := (float64(shares) / float64(corp.TotalShares)) * 100.0
			b.WriteString(fmt.Sprintf("│  • %-22s  %10s ações  (%5.1f%%)                                    │\n",
				grayStyle.Render(holder), FormatMoney(shares), pct))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Credit Lines & Outstanding Debt
	b.WriteString("│  " + redStyle.Render("LINHAS DE CRÉDITO BANCÁRIAS & MÚTUOS FAMILIARES ATIVOS") + "                                   │\n")
	if len(corp.DebtFacilities) > 0 {
		for i, d := range corp.DebtFacilities {
			prefix := "  "
			if i == selectedDebtIdx {
				prefix = "► "
			}

			creditorRender := d.CreditorName
			if d.IsFamilyLoan {
				creditorRender = purpleStyle.Render(d.CreditorName) + " " + greenStyle.Render("[MÚTUO FAMILIAR 2.0%]")
			} else {
				creditorRender = cyanStyle.Render(d.CreditorName)
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-38s Principal: %-10s Taxa: %-4.2f%% Venc: %-3dsem │\n",
				prefix, i+1, creditorRender, redStyle.Render(FormatMoney(d.Principal)), d.InterestRate*100, d.MaturityWeeks))
		}
	} else {
		b.WriteString("│    Nenhuma dívida ativa. Balanço desalavancado e livre de obrigações bancárias.            │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Available Banks in the Global Financial System
	b.WriteString("│  " + goldStyle.Render("SISTEMA BANCÁRIO & INSTITUIÇÕES FINANCEIRAS PARCEIRAS") + "                                    │\n")
	for _, bank := range corporation.AvailableBanks() {
		b.WriteString(fmt.Sprintf("│  • %-28s  Taxa Base: %-4.2f%%  Teto: %-8s  Rating Mín: %-3s  %-15s │\n",
			goldStyle.Render(bank.Name), bank.BaseRate*100, FormatMoney(bank.MaxLoanCap), cyanStyle.Render(bank.MinRating), grayStyle.Render(bank.CountryID)))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Board of Directors
	b.WriteString("│  " + purpleStyle.Render("CONSELHO DE ADMINISTRAÇÃO (BOARD OF DIRECTORS)") + "                                           │\n")
	for i, m := range corp.Board {
		appBar := RenderProgressBar(float64(m.Approval), 100, 6, "#38BDF8", "#334155")
		b.WriteString(fmt.Sprintf("│  [%d] %-26s  Cargo: %-22s  Aprovação: %s │\n",
			i+1, m.PersonID, grayStyle.Render(m.SeatTitle), appBar))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s  %s  %s │\n",
		pillStyle.Render("[D] Menu de Empréstimos Bancários"),
		pillStyle.Render("[F] Mútuo Familiar a 2.0%"),
		pillStyle.Render("[R] Amortizar Dívida Selecionada ($25M)"),
		pillStyle.Render("[B] Recompra de Ações ($10M)")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

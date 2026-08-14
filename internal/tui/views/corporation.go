package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderCorporation renders corporate finance, balance sheet, cap table, and board governance.
func RenderCorporation(w *domain.World, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "No active player corporation."
	}
	player := w.GetPlayer()

	status := "PRIVATE UNLISTED"
	if corp.IsPubliclyTraded {
		status = "PUBLICLY TRADED (EXCHANGE LISTED)"
	}

	b.WriteString("╭─ CORPORATE TREASURY & CAPITAL STRUCTURE ──────────────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  ENTERPRISE:  %-30s  TICKER: %-6s  STATUS: %-25s │\n",
		corp.Name, corp.Ticker, status))
	b.WriteString(fmt.Sprintf("│  MARKET VAL:  %-15s  SHARE PRICE: $%-8.2f  TOTAL SHARES: %-15d  │\n",
		FormatMoney(corp.Valuation), corp.SharePrice, corp.TotalShares))
	b.WriteString(fmt.Sprintf("│  CASH:        %-15s  TOTAL DEBT:  %-15s  LEVERAGE RATIO: %-10.2f  │\n",
		FormatMoney(corp.Cash), FormatMoney(corp.TotalDebt), float64(corp.TotalDebt)/float64(corp.Valuation)))
	b.WriteString(fmt.Sprintf("│  ANNUAL REV:  %-15s  NET INCOME:  %-15s  DIVIDENDS PAID: %-13s  │\n",
		FormatMoney(corp.AnnualRevenue), FormatMoney(corp.AnnualNetIncome), FormatMoney(corp.DividendsPaid)))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Ownership Cap Table
	b.WriteString("│  CAP TABLE & SHAREHOLDER EQUITY                                                            │\n")
	pPct := corp.PlayerOwnershipPercentage(player.ID)
	b.WriteString(fmt.Sprintf("│  • Player Holding:         %12s shares  (%5.1f%% Voting Control)                   │\n",
		FormatMoney(corp.CapTable[player.ID]), pPct))
	for holder, shares := range corp.CapTable {
		if holder != player.ID {
			pct := (float64(shares) / float64(corp.TotalShares)) * 100.0
			b.WriteString(fmt.Sprintf("│  • %-22s  %12s shares  (%5.1f%%)                                  │\n",
				holder, FormatMoney(shares), pct))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Credit Lines & Debt
	b.WriteString("│  CREDIT FACILITIES & INSTITUTIONAL DEBT                                                    │\n")
	if len(corp.DebtFacilities) > 0 {
		for i, d := range corp.DebtFacilities {
			b.WriteString(fmt.Sprintf("│  [%d] %-28s  Principal: %-10s  Rate: %-4.2f%%  Rating: %-3s  Mat: %-3dwks │\n",
				i+1, d.CreditorName, FormatMoney(d.Principal), d.InterestRate*100, d.CreditRating, d.MaturityWeeks))
		}
	} else {
		b.WriteString("│    No outstanding institutional debt lines. Corporation is completely debt-free.           │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Board of Directors
	b.WriteString("│  BOARD OF DIRECTORS                                                                        │\n")
	for i, m := range corp.Board {
		b.WriteString(fmt.Sprintf("│  [%d] %-30s  Seat: %-22s  Approval: %-3d%%  Loyalty: %-3d%% │\n",
			i+1, m.PersonID, m.SeatTitle, m.Approval, m.Loyalty))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  ACTIONS: [d] Secure Loan ($50M)  [r] Repay Debt ($25M)  [b] Share Buyback ($10M)          │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

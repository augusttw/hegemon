package views

import "fmt"

// Tab represents active screen views in the executive terminal.
type Tab int

const (
	TabDashboard Tab = iota
	TabCorporation
	TabDivisions
	TabRD
	TabMarkets
	TabDynasty
	TabIntel
	TabPolitics
	TabGlobal
	TabHistory
)

// TabNames returns the header labels for all tabs.
var TabNames = []string{
	"1:Overview",
	"2:Corp",
	"3:Divisions",
	"4:R&D",
	"5:Markets",
	"6:Dynasty",
	"7:Intel",
	"8:Politics",
	"9:Global",
	"0:News/Archive",
}

// FormatMoney formats an int64 dollar amount into readable M/B units.
func FormatMoney(amount int64) string {
	if amount >= 1000000000 || amount <= -1000000000 {
		return fmt.Sprintf("$%.2fB", float64(amount)/1000000000.0)
	}
	if amount >= 1000000 || amount <= -1000000 {
		return fmt.Sprintf("$%.2fM", float64(amount)/1000000.0)
	}
	if amount >= 1000 || amount <= -1000 {
		return fmt.Sprintf("$%.1fK", float64(amount)/1000.0)
	}
	return fmt.Sprintf("$%d", amount)
}

// FormatPct formats float64 percentage.
func FormatPct(pct float64) string {
	return fmt.Sprintf("%.1f%%", pct)
}

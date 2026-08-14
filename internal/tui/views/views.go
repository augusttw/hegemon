package views

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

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

// TabNames returns the Portuguese header labels for all tabs.
var TabNames = []string{
	"1:Visão Geral",
	"2:Corporação",
	"3:Divisões",
	"4:P&D Tech",
	"5:Mercados",
	"6:Dinastia",
	"7:Inteligência",
	"8:Política",
	"9:Geopolítica",
	"0:Notícias & Arquivo",
}

// FormatMoney formats an int64 dollar amount into readable M/B units in Portuguese.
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

// RenderProgressBar generates a styled visual progress bar with filled/empty blocks.
func RenderProgressBar(val, max float64, width int, filledColor, emptyColor string) string {
	if width < 3 {
		width = 10
	}
	if max <= 0 {
		max = 100.0
	}
	ratio := val / max
	if ratio < 0 {
		ratio = 0
	} else if ratio > 1.0 {
		ratio = 1.0
	}
	filledCount := int(ratio * float64(width))
	emptyCount := width - filledCount

	filledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(filledColor))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(emptyColor))

	return fmt.Sprintf("[%s%s] %3.0f%%",
		filledStyle.Render(strings.Repeat("█", filledCount)),
		emptyStyle.Render(strings.Repeat("░", emptyCount)),
		ratio*100)
}

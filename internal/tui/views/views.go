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

// TabNames returns the header labels with clean icons for all tabs.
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
	"0:Notícias",
}

// TabShortNames is used on medium terminals where the full labels would wrap.
var TabShortNames = []string{
	"1 Geral",
	"2 Corp",
	"3 Div",
	"4 P&D",
	"5 Merc",
	"6 Casa",
	"7 Intel",
	"8 Pol",
	"9 Geo",
	"0 News",
}

// Global visual color palette - Refined Executive Monochrome with Semantic Accents
var (
	ColorTextPrimary   = lipgloss.Color("#F8FAFC") // Crisp Platinum / White
	ColorTextSecondary = lipgloss.Color("#94A3B8") // Muted Slate
	ColorTextMuted     = lipgloss.Color("#64748B") // Subtle Charcoal
	ColorAccent        = lipgloss.Color("#38BDF8") // Refined Steel Blue / Nordic Cyan
	ColorPositive      = lipgloss.Color("#34D399") // Mint Green (Profits / Solvency)
	ColorNegative      = lipgloss.Color("#F87171") // Soft Coral (Debt / Losses / Danger)
	ColorHighlight     = lipgloss.Color("#FCD34D") // Champagne Gold (Milestones / Honors)

	// Structural / Container Tones
	ColorDarkNavy   = lipgloss.Color("#0B0F17")
	ColorCardBg     = lipgloss.Color("#111827")
	ColorBorderNavy = lipgloss.Color("#334155")
	ColorBorderCyan = lipgloss.Color("#0284C7")
	ColorPillBg     = lipgloss.Color("#1E293B")
	ColorCyan       = ColorAccent
	ColorGold       = ColorHighlight
	ColorSlate      = ColorTextSecondary
)

// Global style definitions
var (
	StyleTitle      = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent)
	StyleText       = lipgloss.NewStyle().Foreground(ColorTextPrimary)
	StyleGold       = lipgloss.NewStyle().Foreground(ColorHighlight)
	StyleGreen      = lipgloss.NewStyle().Foreground(ColorPositive)
	StyleRed        = lipgloss.NewStyle().Foreground(ColorNegative)
	StyleCyan       = lipgloss.NewStyle().Foreground(ColorAccent)
	StylePurple     = lipgloss.NewStyle().Foreground(ColorTextPrimary) // Clean white/silver instead of garish purple
	StyleSlate      = lipgloss.NewStyle().Foreground(ColorTextSecondary)
	StyleCardTitle  = lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Background(ColorDarkNavy).Padding(0, 1)
	StylePillActive = lipgloss.NewStyle().Bold(true).Background(ColorBorderCyan).Foreground(lipgloss.Color("#FFFFFF")).Padding(0, 1)
	StylePillDark   = lipgloss.NewStyle().Bold(true).Background(ColorPillBg).Foreground(ColorTextPrimary).Padding(0, 1)
	StylePillRed    = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#3B1717")).Foreground(lipgloss.Color("#FCA5A5")).Padding(0, 1)
	StylePillGreen  = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#0D3325")).Foreground(lipgloss.Color("#6EE7B7")).Padding(0, 1)
	StylePillGold   = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#3B2910")).Foreground(lipgloss.Color("#FDE68A")).Padding(0, 1)
	StylePillPurple = lipgloss.NewStyle().Bold(true).Background(ColorPillBg).Foreground(ColorTextPrimary).Padding(0, 1)

	StyleTabActive   = lipgloss.NewStyle().Bold(true).Background(ColorAccent).Foreground(ColorDarkNavy)
	StyleTabInactive = lipgloss.NewStyle().Foreground(ColorTextSecondary)
)

// FormatMoney formats an int64 dollar amount into readable M/B units in Portuguese.
func FormatMoney(amount int64) string {
	sign := ""
	if amount < 0 {
		sign = "-"
		amount = -amount
	}
	switch {
	case amount >= 1_000_000_000_000:
		return fmt.Sprintf("%s$%.2fT", sign, float64(amount)/1_000_000_000_000)
	case amount >= 1_000_000_000:
		return fmt.Sprintf("%s$%.2fB", sign, float64(amount)/1_000_000_000)
	case amount >= 1_000_000:
		return fmt.Sprintf("%s$%.2fM", sign, float64(amount)/1_000_000)
	case amount >= 1_000:
		return fmt.Sprintf("%s$%.1fK", sign, float64(amount)/1_000)
	default:
		return fmt.Sprintf("%s$%d", sign, amount)
	}
}

// FormatDelta renders a signed cash-flow delta.
func FormatDelta(amount int64) string {
	if amount > 0 {
		return "+" + FormatMoney(amount)
	}
	return FormatMoney(amount)
}

// FormatPct formats float64 percentage.
func FormatPct(pct float64) string {
	return fmt.Sprintf("%.1f%%", pct)
}

// RenderSparkline compresses a numeric history into terminal-safe Unicode bars.
func RenderSparkline(values []float64, width int) string {
	if len(values) == 0 || width <= 0 {
		return "—"
	}
	if len(values) > width {
		values = values[len(values)-width:]
	}
	minValue, maxValue := values[0], values[0]
	for _, value := range values[1:] {
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	span := maxValue - minValue
	if span <= 0 {
		return strings.Repeat("▄", len(values))
	}
	var result strings.Builder
	for _, value := range values {
		idx := int(((value - minValue) / span) * float64(len(blocks)-1))
		if idx < 0 {
			idx = 0
		} else if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		result.WriteRune(blocks[idx])
	}
	return result.String()
}

// RenderProgressBar generates a styled visual progress bar with filled/empty blocks.
func RenderProgressBar(val, max float64, width int, filledColor, emptyColor string) string {
	if width < 3 {
		width = 8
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

// RenderSmoothGauge generates a high-resolution sub-block visual gauge.
func RenderSmoothGauge(val, max float64, width int, colorHex string) string {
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

	totalEighths := int(ratio * float64(width*8))
	fullBlocks := totalEighths / 8
	rem := totalEighths % 8
	emptyBlocks := width - fullBlocks - 1
	if emptyBlocks < 0 {
		emptyBlocks = 0
	}

	subBlocks := []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	fractionChar := ""
	if fullBlocks < width && rem > 0 {
		fractionChar = subBlocks[rem]
	}

	filledStr := strings.Repeat("█", fullBlocks) + fractionChar
	emptyStr := strings.Repeat("░", emptyBlocks)

	fStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(colorHex))
	eStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#334155"))

	return fmt.Sprintf("%s%s %4.1f", fStyle.Render(filledStr), eStyle.Render(emptyStr), val)
}

// RenderBadge returns a styled compact rounded badge.
func RenderBadge(text string, pillType string) string {
	switch pillType {
	case "green":
		return StylePillGreen.Render(text)
	case "red":
		return StylePillRed.Render(text)
	case "gold":
		return StylePillGold.Render(text)
	case "purple":
		return StylePillPurple.Render(text)
	default:
		return StylePillDark.Render(text)
	}
}

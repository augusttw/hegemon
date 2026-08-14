package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// Styles encapsulates the enhanced executive visual design system.
type Styles struct {
	Header         lipgloss.Style
	HeaderTitle    lipgloss.Style
	HeaderDate     lipgloss.Style
	HeaderMetric   lipgloss.Style
	HeaderGold     lipgloss.Style
	HeaderGreen    lipgloss.Style
	HeaderCyan     lipgloss.Style
	HeaderPurple   lipgloss.Style
	TabBar         lipgloss.Style
	TabActive      lipgloss.Style
	TabInactive    lipgloss.Style
	Card           lipgloss.Style
	CardTitle      lipgloss.Style
	MetricLabel    lipgloss.Style
	MetricValue    lipgloss.Style
	MetricValueAlt lipgloss.Style
	MetricPositive lipgloss.Style
	MetricNegative lipgloss.Style
	MetricWarning  lipgloss.Style
	MetricPurple   lipgloss.Style
	PriorityBox    lipgloss.Style
	Footer         lipgloss.Style
	FooterFeedback lipgloss.Style
	FooterNews     lipgloss.Style
	ModalOverlay   lipgloss.Style
	ModalBox       lipgloss.Style
	ButtonActive   lipgloss.Style
	ButtonInactive lipgloss.Style
	KeyPill        lipgloss.Style
	ListSelected   lipgloss.Style
	ListNormal     lipgloss.Style
	TableHead      lipgloss.Style
	TableCell      lipgloss.Style
	BadgeGreen     lipgloss.Style
	BadgeCyan      lipgloss.Style
	BadgeAmber     lipgloss.Style
	BadgePurple    lipgloss.Style
	BadgeRed       lipgloss.Style
}

// DefaultStyles returns the rich cyber-executive palette.
func DefaultStyles() Styles {
	cyan := lipgloss.Color("#00F2FE")
	brightCyan := lipgloss.Color("#38BDF8")
	amber := lipgloss.Color("#F59E0B")
	brightGold := lipgloss.Color("#FCD34D")
	green := lipgloss.Color("#10B981")
	brightGreen := lipgloss.Color("#34D399")
	red := lipgloss.Color("#EF4444")
	purple := lipgloss.Color("#A855F7")
	brightPurple := lipgloss.Color("#C084FC")
	gray := lipgloss.Color("#94A3B8")
	darkNavy := lipgloss.Color("#0F172A")
	navyBorder := lipgloss.Color("#334155")
	bgDark := lipgloss.Color("#0B0F19")
	textLight := lipgloss.Color("#E2E8F0")

	return Styles{
		Header: lipgloss.NewStyle().
			Background(darkNavy).
			Foreground(textLight).
			Padding(0, 1),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(cyan),

		HeaderDate: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightGold),

		HeaderMetric: lipgloss.NewStyle().
			Foreground(textLight),

		HeaderGold: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightGold),

		HeaderGreen: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightGreen),

		HeaderCyan: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightCyan),

		HeaderPurple: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightPurple),

		TabBar: lipgloss.NewStyle().
			Background(bgDark).
			Padding(0, 1),

		TabActive: lipgloss.NewStyle().
			Bold(true).
			Background(cyan).
			Foreground(lipgloss.Color("#0B0F19")).
			Padding(0, 1),

		TabInactive: lipgloss.NewStyle().
			Foreground(gray).
			Padding(0, 1),

		Card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(navyBorder).
			Background(bgDark).
			Padding(0, 1),

		CardTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightCyan),

		MetricLabel: lipgloss.NewStyle().
			Foreground(gray),

		MetricValue: lipgloss.NewStyle().
			Bold(true).
			Foreground(textLight),

		MetricValueAlt: lipgloss.NewStyle().
			Bold(true).
			Foreground(amber),

		MetricPositive: lipgloss.NewStyle().
			Bold(true).
			Foreground(green),

		MetricNegative: lipgloss.NewStyle().
			Bold(true).
			Foreground(red),

		MetricWarning: lipgloss.NewStyle().
			Bold(true).
			Foreground(amber),

		MetricPurple: lipgloss.NewStyle().
			Bold(true).
			Foreground(purple),

		PriorityBox: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(amber).
			Padding(0, 1),

		Footer: lipgloss.NewStyle().
			Background(darkNavy).
			Foreground(textLight).
			Padding(0, 1),

		FooterFeedback: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightCyan),

		FooterNews: lipgloss.NewStyle().
			Foreground(brightGold),

		ModalOverlay: lipgloss.NewStyle().
			Background(bgDark),

		ModalBox: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(brightGold).
			Background(bgDark).
			Padding(1, 2),

		ButtonActive: lipgloss.NewStyle().
			Bold(true).
			Background(brightGold).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 2),

		ButtonInactive: lipgloss.NewStyle().
			Background(darkNavy).
			Foreground(textLight).
			Padding(0, 2),

		KeyPill: lipgloss.NewStyle().
			Bold(true).
			Background(darkNavy).
			Foreground(cyan).
			Padding(0, 1),

		ListSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(cyan),

		ListNormal: lipgloss.NewStyle().
			Foreground(textLight),

		TableHead: lipgloss.NewStyle().
			Bold(true).
			Foreground(brightCyan),

		TableCell: lipgloss.NewStyle().
			Foreground(textLight),

		BadgeGreen: lipgloss.NewStyle().
			Bold(true).
			Background(green).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1),

		BadgeCyan: lipgloss.NewStyle().
			Bold(true).
			Background(cyan).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1),

		BadgeAmber: lipgloss.NewStyle().
			Bold(true).
			Background(amber).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1),

		BadgePurple: lipgloss.NewStyle().
			Bold(true).
			Background(purple).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1),

		BadgeRed: lipgloss.NewStyle().
			Bold(true).
			Background(red).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1),
	}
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

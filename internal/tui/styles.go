package tui

import (
	"charm.land/lipgloss/v2"
)

// Styles encapsulates all Lip Gloss v2 visual definitions.
type Styles struct {
	Header         lipgloss.Style
	HeaderTitle    lipgloss.Style
	HeaderDate     lipgloss.Style
	HeaderMetric   lipgloss.Style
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
	PriorityBox    lipgloss.Style
	Footer         lipgloss.Style
	FooterFeedback lipgloss.Style
	ModalOverlay   lipgloss.Style
	ModalBox       lipgloss.Style
	ButtonActive   lipgloss.Style
	ButtonInactive lipgloss.Style
	ListSelected   lipgloss.Style
	ListNormal     lipgloss.Style
	TableHead      lipgloss.Style
	TableCell      lipgloss.Style
	ProgressBar    lipgloss.Style
}

// DefaultStyles returns the executive dark terminal style system.
func DefaultStyles() Styles {
	cyan := lipgloss.Color("#00d2d3")
	brightCyan := lipgloss.Color("#54a0ff")
	amber := lipgloss.Color("#feca57")
	green := lipgloss.Color("#1dd1a1")
	red := lipgloss.Color("#ff6b6b")
	gray := lipgloss.Color("#8395a7")
	darkGray := lipgloss.Color("#222f3e")
	borderGray := lipgloss.Color("#2e384d")
	bgDark := lipgloss.Color("#0f111a")
	textLight := lipgloss.Color("#c8d6e5")

	return Styles{
		Header: lipgloss.NewStyle().
			Background(darkGray).
			Foreground(textLight).
			Padding(0, 1),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(cyan),

		HeaderDate: lipgloss.NewStyle().
			Bold(true).
			Foreground(amber),

		HeaderMetric: lipgloss.NewStyle().
			Foreground(textLight),

		TabBar: lipgloss.NewStyle().
			Background(bgDark).
			Padding(0, 1),

		TabActive: lipgloss.NewStyle().
			Bold(true).
			Background(cyan).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1),

		TabInactive: lipgloss.NewStyle().
			Foreground(gray).
			Padding(0, 1),

		Card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderGray).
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

		PriorityBox: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(amber).
			Padding(0, 1),

		Footer: lipgloss.NewStyle().
			Background(darkGray).
			Foreground(textLight).
			Padding(0, 1),

		FooterFeedback: lipgloss.NewStyle().
			Foreground(brightCyan),

		ModalOverlay: lipgloss.NewStyle().
			Background(bgDark),

		ModalBox: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(amber).
			Background(bgDark).
			Padding(1, 2),

		ButtonActive: lipgloss.NewStyle().
			Bold(true).
			Background(amber).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 2),

		ButtonInactive: lipgloss.NewStyle().
			Background(darkGray).
			Foreground(textLight).
			Padding(0, 2),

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

		ProgressBar: lipgloss.NewStyle().
			Foreground(green),
	}
}

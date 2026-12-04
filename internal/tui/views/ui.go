package views

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// This file is the layout primitives used by every screen. All widths are
// measured in terminal cells (not bytes and not runes), so accented Portuguese
// text, box drawing and wide glyphs stay aligned.

var (
	StyleBorder   = lipgloss.NewStyle().Foreground(ColorBorderNavy)
	StyleMuted    = lipgloss.NewStyle().Foreground(ColorTextMuted)
	StyleFaint    = lipgloss.NewStyle().Foreground(ColorTextSecondary)
	StyleKey      = lipgloss.NewStyle().Foreground(ColorAccent)
	StyleMoneyPos = lipgloss.NewStyle().Bold(true).Foreground(ColorPositive)
	StyleMoneyNeg = lipgloss.NewStyle().Bold(true).Foreground(ColorNegative)
)

// Truncate shortens s to width cells, preserving ANSI escapes and wide runes.
func Truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return ansi.Truncate(s, width, "…")
}

// Fit truncates or pads s to exactly width terminal cells.
func Fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	s = Truncate(s, width)
	padding := width - lipgloss.Width(s)
	if padding <= 0 {
		return s
	}
	return s + strings.Repeat(" ", padding)
}

// FitLeft is an alias that makes call sites read naturally for right-aligned
// values where the caller already handles alignment.
func FitLeft(s string, width int) string { return Fit(s, width) }

// PadLeft right-aligns s inside width cells.
func PadLeft(s string, width int) string {
	s = Truncate(s, width)
	padding := width - lipgloss.Width(s)
	if padding <= 0 {
		return s
	}
	return strings.Repeat(" ", padding) + s
}

// Wrap breaks plain or styled text into lines of at most width cells.
func Wrap(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	if lipgloss.Width(s) <= width {
		return []string{s}
	}
	wrapped := ansi.Wordwrap(s, width, " -/")
	parts := strings.Split(wrapped, "\n")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, Fit(part, width))
	}
	return out
}

// Rule returns a horizontal divider that fits width.
func Rule(width int) string {
	if width <= 0 {
		return ""
	}
	return StyleBorder.Render(strings.Repeat("─", width))
}

// Panel renders a bordered card. Every returned line is exactly width cells.
func Panel(title string, width int, body ...string) []string {
	if width < 8 {
		width = 8
	}
	inner := width - 4
	lines := make([]string, 0, len(body)+2)

	titleWidth := width - 6
	if titleWidth < 1 {
		titleWidth = 1
	}
	plainTitle := Truncate(title, titleWidth)
	fill := width - 5 - lipgloss.Width(plainTitle)
	if fill < 0 {
		fill = 0
	}
	top := StyleBorder.Render("╭─ ") + StyleTitle.Render(plainTitle) +
		StyleBorder.Render(" "+strings.Repeat("─", fill)+"╮")
	lines = append(lines, Fit(top, width))

	for _, line := range body {
		if strings.Contains(line, "\n") {
			for _, sub := range strings.Split(line, "\n") {
				lines = append(lines, panelRow(sub, inner))
			}
			continue
		}
		lines = append(lines, panelRow(line, inner))
	}
	lines = append(lines, StyleBorder.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return lines
}

func panelRow(content string, inner int) string {
	return StyleBorder.Render("│") + " " + Fit(content, inner) + " " + StyleBorder.Render("│")
}

// PanelText wraps a paragraph inside a panel.
func PanelText(title string, width int, text string, extra ...string) []string {
	body := Wrap(text, width-4)
	body = append(body, extra...)
	return Panel(title, width, body...)
}

// Divider returns a panel-internal section divider sized to the panel width.
func Divider(width int, label string) string {
	if width <= 4 {
		return Rule(width)
	}
	if label == "" {
		return StyleBorder.Render(strings.Repeat("─", width))
	}
	label = " " + label + " "
	remaining := width - lipgloss.Width(label)
	if remaining < 2 {
		return StyleBorder.Render(strings.Repeat("─", width))
	}
	left := 1
	return StyleBorder.Render(strings.Repeat("─", left)) +
		StyleFaint.Render(label) +
		StyleBorder.Render(strings.Repeat("─", remaining-left))
}

// JoinColumns combines already-sized columns line by line. Each column keeps
// its own width; the caller is responsible for fitting its content.
func JoinColumns(gap int, columns ...[]string) []string {
	if len(columns) == 0 {
		return nil
	}
	height := 0
	for _, col := range columns {
		if len(col) > height {
			height = len(col)
		}
	}
	out := make([]string, 0, height)
	spacer := strings.Repeat(" ", gap)
	for row := 0; row < height; row++ {
		var b strings.Builder
		for i, col := range columns {
			if i > 0 {
				b.WriteString(spacer)
			}
			if row < len(col) {
				b.WriteString(col[row])
			} else {
				b.WriteString(strings.Repeat(" ", lipgloss.Width(col[0])))
			}
		}
		out = append(out, b.String())
	}
	return out
}

// StatLines renders a two-line metric block: muted label above a bold value.
func StatLines(label, value string, width int) []string {
	return []string{
		Fit(StyleFaint.Render(strings.ToUpper(label)), width),
		Fit(StyleText.Bold(true).Render(value), width),
	}
}

// StatGrid lays out metric blocks in rows of `cols` columns.
func StatGrid(width, cols int, stats [][2]string) []string {
	if cols < 1 {
		cols = 1
	}
	if cols > len(stats) && len(stats) > 0 {
		cols = len(stats)
	}
	gap := 2
	cellWidth := (width - gap*(cols-1)) / cols
	if cellWidth < 8 {
		cellWidth = 8
	}
	var out []string
	for i := 0; i < len(stats); i += cols {
		var row [][]string
		for j := 0; j < cols && i+j < len(stats); j++ {
			row = append(row, StatLines(stats[i+j][0], stats[i+j][1], cellWidth))
		}
		out = append(out, JoinColumns(gap, row...)...)
	}
	return out
}

// MiniGauge returns a compact unlabelled bar.
func MiniGauge(pct float64, width int) string {
	if width < 3 {
		width = 3
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	total := int(math.Round(pct / 100 * float64(width*8)))
	full := total / 8
	rem := total % 8
	sub := []string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	filled := strings.Repeat("█", full)
	if rem > 0 && full < width {
		filled += sub[rem]
	}
	empty := width - lipgloss.Width(filled)
	if empty < 0 {
		empty = 0
	}
	style := StyleText
	switch {
	case pct >= 70:
		style = StyleGreen
	case pct >= 40:
		style = StyleGold
	default:
		style = StyleRed
	}
	return style.Render(filled) + StyleBorder.Render(strings.Repeat("░", empty))
}

// Bar returns a numeric gauge with a label and optional value.
func Bar(pct float64, width int, value string) string {
	barWidth := width
	if value != "" {
		barWidth -= lipgloss.Width(value) + 1
	}
	if barWidth < 3 {
		barWidth = 3
	}
	bar := MiniGauge(pct, barWidth)
	if value == "" {
		return bar
	}
	return bar + " " + StyleFaint.Render(value)
}

// KeyHint renders an aligned key/action pair for footers and help pages.
func KeyHint(key, action string, keyWidth int) string {
	return StyleKey.Render(Fit(key, keyWidth)) + " " + StyleFaint.Render(action)
}

// MoneyOrDash keeps tables readable when a value is absent.
func MoneyOrDash(v int64) string {
	if v == 0 {
		return "—"
	}
	return FormatMoney(v)
}

// Pct renders a percentage without unnecessary decimals.
func Pct(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.05 {
		return fmt.Sprintf("%.0f%%", v)
	}
	return fmt.Sprintf("%.1f%%", v)
}

// FitFrame clamps content to exactly width x height cells. This is the final
// guard against terminal ghosting: every row is rewritten in full.
func FitFrame(content string, width, height int) string {
	if width <= 0 || height <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	out := make([]string, height)
	for i := 0; i < height; i++ {
		if i < len(lines) {
			out[i] = Fit(lines[i], width)
		} else {
			out[i] = strings.Repeat(" ", width)
		}
	}
	return strings.Join(out, "\n")
}

// genderLabel translates the domain gender field for the interface.
func genderLabel(g string) string {
	switch g {
	case "Male", "M", "male":
		return "Masculino"
	case "Female", "F", "female":
		return "Feminino"
	default:
		return g
	}
}

// sectorName maps the internal sector IDs to polished Portuguese labels.
func sectorLabel(id string) string {
	switch id {
	case "semiconductors":
		return "Semicondutores"
	case "ai":
		return "IA & Software"
	case "robotics":
		return "Robótica"
	case "biotech":
		return "Biotecnologia"
	case "energy":
		return "Energia"
	case "clean_energy":
		return "Energia Limpa"
	case "finance":
		return "Finanças"
	case "defense":
		return "Defesa"
	case "aerospace":
		return "Aeroespacial"
	case "telecom":
		return "Telecom"
	case "logistics":
		return "Logística"
	case "media":
		return "Mídia"
	case "mining_rare_earths":
		return "Mineração"
	default:
		return strings.ToUpper(id)
	}
}

// Modal renders a centered dialog panel that never exceeds the terminal width.
func Modal(title string, width int, body ...string) string {
	if width <= 0 {
		width = 80
	}
	panelWidth := width - 4
	if panelWidth > 92 {
		panelWidth = 92
	}
	if panelWidth < 24 {
		panelWidth = width - 2
	}
	if panelWidth < 8 {
		panelWidth = 8
	}
	lines := Panel(title, panelWidth, body...)
	pad := (width - panelWidth) / 2
	if pad < 0 {
		pad = 0
	}
	right := width - panelWidth - pad
	if right < 0 {
		right = 0
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.Repeat(" ", pad) + line + strings.Repeat(" ", right)
	}
	return strings.Join(out, "\n")
}

// ModalPara wraps a paragraph to the modal content width.
func ModalPara(text string, width int) []string {
	inner := width - 8
	if inner > 84 {
		inner = 84
	}
	if inner < 20 {
		inner = 20
	}
	return Wrap(text, inner)
}

// FormatShares formats share counts as counts, never as currency.
func FormatShares(shares int64) string {
	switch {
	case shares >= 1_000_000_000:
		return fmt.Sprintf("%.2fB ações", float64(shares)/1_000_000_000)
	case shares >= 1_000_000:
		return fmt.Sprintf("%.2fM ações", float64(shares)/1_000_000)
	case shares >= 1_000:
		return fmt.Sprintf("%.1fK ações", float64(shares)/1_000)
	default:
		return fmt.Sprintf("%d ações", shares)
	}
}

// marketKey mirrors market.MarketKey without importing the market package in views.
func marketKey(countryID, sectorID string) string {
	return countryID + ":" + sectorID
}

// SectorLabel exposes the human-readable sector name to the TUI package.
func SectorLabel(id string) string {
	return sectorLabel(id)
}

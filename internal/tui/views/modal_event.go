package views

import (
	"fmt"
	"hegemon/internal/domain/events"
	"strings"
)

// RenderModalEvent renders an interactive decision modal dialog.
func RenderModalEvent(ev *events.GameEvent, selectedChoiceIdx int, width int) string {
	var b strings.Builder

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  CRITICAL EVENT // %-72s ║\n", strings.ToUpper(ev.Title)))
	b.WriteString(fmt.Sprintf("║  Category: %-80s ║\n", ev.Category))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║                                                                                              ║\n")

	// Wrap description text
	descLines := strings.Split(ev.Description, "\n")
	for _, line := range descLines {
		b.WriteString(fmt.Sprintf("║  %-90s  ║\n", line))
	}
	b.WriteString("║                                                                                              ║\n")
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  AVAILABLE STRATEGIC CHOICES:                                                                ║\n")

	for i, choice := range ev.Choices {
		prefix := "  "
		if i == selectedChoiceIdx {
			prefix = "► "
		}

		b.WriteString(fmt.Sprintf("║ %s[%d] %-83s ║\n", prefix, i+1, choice.Label))

		// Show consequences summary
		var effects []string
		if choice.Cost > 0 {
			effects = append(effects, fmt.Sprintf("Cost: %s", FormatMoney(choice.Cost)))
		}
		if choice.CashGain > 0 {
			effects = append(effects, fmt.Sprintf("Cash: +%s", FormatMoney(choice.CashGain)))
		}
		if choice.HealthGain != 0 {
			effects = append(effects, fmt.Sprintf("Health: %+d", choice.HealthGain))
		}
		if choice.PrestigeGain != 0 {
			effects = append(effects, fmt.Sprintf("Prestige: %+d", choice.PrestigeGain))
		}
		if choice.PublicTrustGain != 0 {
			effects = append(effects, fmt.Sprintf("Trust: %+d", choice.PublicTrustGain))
		}
		if choice.GovAccessGain != 0 {
			effects = append(effects, fmt.Sprintf("Gov Access: %+d", choice.GovAccessGain))
		}
		if choice.TechBonus != 0 {
			effects = append(effects, fmt.Sprintf("Tech: %+d", choice.TechBonus))
		}
		if choice.MarginDelta != 0 {
			effects = append(effects, fmt.Sprintf("Margin: %+.1f%%", choice.MarginDelta*100))
		}
		if choice.BoardTension != 0 {
			effects = append(effects, fmt.Sprintf("Board Tension: %+d", choice.BoardTension))
		}
		if choice.Marry {
			effects = append(effects, "Dynastic Wedding")
		}

		if len(effects) > 0 {
			b.WriteString(fmt.Sprintf("║      Consequences: %-71s ║\n", strings.Join(effects, ", ")))
		}
		b.WriteString("║                                                                                              ║\n")
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  [Up/Down] Select Choice  [Enter] Confirm & Execute Strategic Decision                      ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

package views

import (
	"fmt"
	"hegemon/internal/data"
	"strings"
)

// RenderNewGame renders the scenario selector and character setup wizard.
func RenderNewGame(content *data.ContentBundle, selectedScenarioIdx int, playerName, corpName string, width int) string {
	var b strings.Builder

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString("║                             HEGEMON // DYNASTY, CAPITAL & STATECRAFT                         ║\n")
	b.WriteString("║                                  SELECT CAMPAIGN SCENARIO                                    ║\n")
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║                                                                                              ║\n")

	for i, sc := range content.Scenarios {
		prefix := "  "
		if i == selectedScenarioIdx {
			prefix = "► "
		}

		b.WriteString(fmt.Sprintf("║ %s[%d] %-30s  Year: %-4d  Diff: %-10s  Age: %-2d  Cash: %-10s ║\n",
			prefix, i+1, sc.Title, sc.Year, sc.Difficulty, sc.CharacterAge, FormatMoney(sc.StartingCash)))
		b.WriteString(fmt.Sprintf("║     Corp: %-22s  Starting Debt: %-12s  Valuation: %-12s ║\n",
			sc.CorpName, FormatMoney(sc.StartingDebt), FormatMoney(sc.InitialCorpValuation)))
		b.WriteString(fmt.Sprintf("║     %s\n", sc.Description))
		if len(sc.Objectives) > 0 {
			b.WriteString(fmt.Sprintf("║     Objectives: %s\n", strings.Join(sc.Objectives, " | ")))
		}
		b.WriteString("║                                                                                              ║\n")
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  [Up/Down] Select Scenario  [Enter] Start New Campaign  [L] Load Save  [q] Quit Game         ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

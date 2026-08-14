package views

import (
	"fmt"
	"hegemon/internal/data/save"
	"strings"
)

// RenderSaveLoad renders the save slot browser for saving or loading games.
func RenderSaveLoad(saves []save.SaveMetadata, filenames []string, selectedIdx int, isSaving bool, width int) string {
	var b strings.Builder

	mode := "LOAD SAVED GAME"
	if isSaving {
		mode = "SAVE ACTIVE CAMPAIGN"
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║                                   %-58s ║\n", mode))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║                                                                                              ║\n")

	if len(saves) == 0 {
		b.WriteString("║    No existing save files found in ~/.hegemon/saves.                                         ║\n")
	} else {
		for i, s := range saves {
			prefix := "  "
			if i == selectedIdx {
				prefix = "► "
			}
			fname := filenames[i]
			b.WriteString(fmt.Sprintf("║ %s[%d] %-25s  Protagonist: %-20s  Year: %-4d (Wk %-3d) ║\n",
				prefix, i+1, fname, s.PlayerName, s.Year, s.TotalWeeks))
			b.WriteString(fmt.Sprintf("║     Corp: %-22s  Valuation: %-12s  Saved: %s ║\n",
				s.CorpName, FormatMoney(s.Valuation), s.SavedAt.Format("2006-01-02 15:04")))
			b.WriteString("║                                                                                              ║\n")
		}
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	if isSaving {
		b.WriteString("║  [Enter] Save to Selected Slot / QuickSave  [n] Create New Save  [Esc] Cancel               ║\n")
	} else {
		b.WriteString("║  [Enter] Load Selected Save Game  [Esc] Cancel                                              ║\n")
	}
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

package views

import (
	"fmt"
	"strings"

	"hegemon/internal/data/save"
)

// RenderSaveLoad renders the save/load campaign screen.
func RenderSaveLoad(saves []save.SaveMetadata, files []string, selectedIdx int, isSaveMode bool, width int) string {
	if width <= 0 {
		width = 100
	}
	mode := "SALVAR CAMPANHA"
	if !isSaveMode {
		mode = "CARREGAR CAMPANHA"
	}
	body := []string{}
	if len(saves) == 0 {
		body = append(body, StyleMuted.Render("Nenhum save encontrado."))
	}
	for i, meta := range saves {
		cursor := "  "
		name := "save " + fmt.Sprintf("%d", i+1)
		if i < len(files) {
			name = files[i]
		}
		if i == selectedIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(name)
		}
		body = append(body,
			fmt.Sprintf("%s%s  %s", cursor, name, StyleFaint.Render(fmt.Sprintf("ano %d · semana %d", meta.Year, meta.TotalWeeks))),
			fmt.Sprintf("   %s  %s  %s", StyleText.Render(Truncate(meta.PlayerName, 22)), StyleMuted.Render(Truncate(meta.CorpName, 26)), StyleGreen.Render(FormatMoney(meta.Valuation))),
			fmt.Sprintf("   %s", StyleMuted.Render(meta.SavedAt.Format("02/01/2006 15:04"))),
			"",
		)
	}
	body = append(body, StyleMuted.Render("[↑/↓] selecionar   [Enter] confirmar   [Esc] voltar"))
	return strings.Join(Panel(mode, width, body...), "\n")
}

package views

import (
	"fmt"
	"hegemon/internal/data/save"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderSaveLoad renders the save and load campaign interface.
func RenderSaveLoad(saves []save.SaveMetadata, files []string, selectedIdx int, isSaveMode bool, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	modeTitle := "SALVAR CAMPANHA ATUAL"
	if !isSaveMode {
		modeTitle = "CARREGAR CAMPANHA SALVA"
	}

	b.WriteString("╭─ " + titleStyle.Render(modeTitle) + " ────────────────────────────────────────────────────────╮\n")

	if len(saves) == 0 {
		b.WriteString("│    Nenhum arquivo de progresso salvo encontrado no diretório.                             │\n")
	} else {
		for i, meta := range saves {
			prefix := "  "
			fileRender := files[i]
			if i == selectedIdx {
				prefix = "► "
				fileRender = goldStyle.Render(files[i]) + " " + greenStyle.Render("[SELECIONADO]")
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-35s  Ano: %-4d  Semana: %-3d                    │\n",
				prefix, i+1, fileRender, meta.Year, meta.TotalWeeks))
			b.WriteString(fmt.Sprintf("│     Protagonista: %-22s  Corporação: %-24s  Valuation: %-10s │\n",
				cyanStyle.Render(meta.PlayerName), cyanStyle.Render(meta.CorpName), greenStyle.Render(FormatMoney(meta.Valuation))))
			b.WriteString(fmt.Sprintf("│     Data de Gravação: %-70s │\n", grayStyle.Render(meta.SavedAt.Format("02/01/2006 15:04:05"))))
			b.WriteString("│                                                                                            │\n")
		}
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	actionVerb := "Gravar Savegame"
	if !isSaveMode {
		actionVerb = "Carregar Campanha"
	}
	b.WriteString(fmt.Sprintf("│  %s                      │\n", cyanStyle.Render(fmt.Sprintf("[↑/↓] Selecionar Arquivo  [Enter] %s  [Esc] Voltar ao Jogo", actionVerb))))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

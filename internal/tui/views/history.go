package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderHistory renders the personal dynasty chronicle and live world news feeds.
func RenderHistory(w *domain.World, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╭─ " + titleStyle.Render("CRÔNICA DINÁSTICA & ARQUIVO HISTÓRICO GLOBAL DE NOTÍCIAS") + " ────────────────────────╮\n")
	b.WriteString("│  " + goldStyle.Render("MARCOS DA SAGA FAMILIAR & CONQUISTAS DO IMPÉRIO") + "                                          │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(w.Archive.Chronicle) == 0 {
		b.WriteString("│    Nenhum marco dinástico registrado ainda.                                                │\n")
	} else {
		for i := len(w.Archive.Chronicle) - 1; i >= 0; i-- {
			entry := w.Archive.Chronicle[i]
			b.WriteString(fmt.Sprintf("│  [%-16s] %-25s (%s)\n",
				cyanStyle.Render(entry.DateStr), goldStyle.Render(entry.Title), purpleStyle.Render(entry.Category)))
			b.WriteString(fmt.Sprintf("│    %s\n", grayStyle.Render(entry.Description)))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Global News Feed
	b.WriteString("│  " + cyanStyle.Render("AGÊNCIA GLOBAL DE NOTÍCIAS (NEWS WIRE)") + "                                                   │\n")
	if len(w.Archive.NewsFeed) == 0 {
		b.WriteString("│    Nenhuma notícia no momento.                                                             │\n")
	} else {
		count := 0
		for _, news := range w.Archive.NewsFeed {
			if count >= 8 {
				break
			}
			b.WriteString(fmt.Sprintf("│  [%-8s | %-12s] %s\n",
				purpleStyle.Render(news.Category), cyanStyle.Render(news.DateStr), goldStyle.Render(news.Headline)))
			b.WriteString(fmt.Sprintf("│    %s — %s\n",
				grayStyle.Render(news.Summary), greenStyle.Render(news.SourceMedia)))
			count++
		}
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

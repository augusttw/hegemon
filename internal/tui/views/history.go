package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderHistory renders the personal dynasty chronicle and live world news feeds.
func RenderHistory(w *domain.World, width int) string {
	var b strings.Builder

	b.WriteString("╭─ " + StyleTitle.Render("📰 CRÔNICA DINÁSTICA & ARQUIVO HISTÓRICO GLOBAL DE NOTÍCIAS") + " ─────────────╮\n")
	b.WriteString("│  " + StyleGold.Render("👑 MARCOS DA SAGA FAMILIAR & CONQUISTAS DO IMPÉRIO") + "                                          │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(w.Archive.Chronicle) == 0 {
		b.WriteString("│      Nenhum marco dinástico registrado ainda. Progrida os anos para construir seu legado. │\n")
	} else {
		for i := len(w.Archive.Chronicle) - 1; i >= 0; i-- {
			entry := w.Archive.Chronicle[i]
			b.WriteString(fmt.Sprintf("│  [%-16s] %-25s (%s)\n",
				StyleCyan.Render(entry.DateStr), StyleGold.Render(entry.Title), StylePurple.Render(entry.Category)))
			b.WriteString(fmt.Sprintf("│    %s\n", StyleSlate.Render(entry.Description)))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Global News Feed
	b.WriteString("│  " + StyleCyan.Render("📡 AGÊNCIA GLOBAL DE NOTÍCIAS (NEWS WIRE)") + "                                                   │\n")
	if len(w.Archive.NewsFeed) == 0 {
		b.WriteString("│      Nenhuma notícia no momento.                                                           │\n")
	} else {
		count := 0
		for _, news := range w.Archive.NewsFeed {
			if count >= 8 {
				break
			}
			b.WriteString(fmt.Sprintf("│  [%-8s | %-12s] %s\n",
				StylePurple.Render(news.Category), StyleCyan.Render(news.DateStr), StyleGold.Render(news.Headline)))
			b.WriteString(fmt.Sprintf("│    %s — %s\n",
				StyleSlate.Render(news.Summary), StyleGreen.Render(news.SourceMedia)))
			count++
		}
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

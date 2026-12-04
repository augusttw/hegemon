package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
)

// RenderHistory renders the dynasty chronicle and the world news wire.
func RenderHistory(w *domain.World, width int) string {
	if width <= 0 {
		width = 100
	}
	var b strings.Builder

	chronicle := []string{}
	if len(w.Archive.Chronicle) == 0 {
		chronicle = append(chronicle, StyleMuted.Render("Nenhum marco dinástico registrado ainda. Avance os anos para construir seu legado."))
	} else {
		start := len(w.Archive.Chronicle) - 1
		for i := start; i >= 0 && len(chronicle) < 40; i-- {
			entry := w.Archive.Chronicle[i]
			chronicle = append(chronicle,
				fmt.Sprintf("%s  %s", StyleFaint.Render(entry.DateStr), RenderBadge(entry.Category, "dark")),
				"  "+StyleText.Bold(true).Render(entry.Title),
				"  "+StyleMuted.Render(Truncate(entry.Description, width-6)),
				"",
			)
		}
	}
	b.WriteString(strings.Join(Panel("CRÔNICA DINÁSTICA", width, chronicle...), "\n"))

	news := []string{}
	if len(w.Archive.NewsFeed) == 0 {
		news = append(news, StyleMuted.Render("Nenhuma notícia no momento."))
	} else {
		count := 0
		// AddNews prepends, so index 0 is the newest headline. The panel must
		// show the most recent items, not the oldest retained ones.
		for i := 0; i < len(w.Archive.NewsFeed) && count < 10; i++ {
			item := w.Archive.NewsFeed[i]
			news = append(news,
				fmt.Sprintf("%s  %s  %s", RenderBadge(item.Category, "dark"), StyleFaint.Render(item.DateStr), StyleText.Bold(true).Render(Truncate(item.Headline, width-30))),
				"  "+StyleMuted.Render(Truncate(item.Summary, width-6)),
				"  "+StyleFaint.Render("— "+item.SourceMedia),
				"",
			)
			count++
		}
	}
	b.WriteString("\n" + strings.Join(Panel("AGÊNCIA GLOBAL DE NOTÍCIAS", width, news...), "\n"))
	return b.String()
}

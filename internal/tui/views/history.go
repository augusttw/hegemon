package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderHistory renders the personal dynasty chronicle and live world news feeds.
func RenderHistory(w *domain.World, width int) string {
	var b strings.Builder

	b.WriteString("╭─ DYNASTIC CHRONICLE & GLOBAL NEWS ARCHIVE ─────────────────────────────────────────────────╮\n")
	b.WriteString("│  PERSONAL & DYNASTIC CHRONICLE                                                             │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	if len(w.Archive.Chronicle) == 0 {
		b.WriteString("│    No chronicle milestones recorded yet.                                                   │\n")
	} else {
		for i := len(w.Archive.Chronicle) - 1; i >= 0; i-- {
			entry := w.Archive.Chronicle[i]
			b.WriteString(fmt.Sprintf("│  [%-16s] %-25s (%s)\n", entry.DateStr, entry.Title, entry.Category))
			b.WriteString(fmt.Sprintf("│    %s\n", entry.Description))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Global News Feed
	b.WriteString("│  GLOBAL NEWS WIRE                                                                          │\n")
	if len(w.Archive.NewsFeed) == 0 {
		b.WriteString("│    No news items on the wire.                                                              │\n")
	} else {
		count := 0
		for _, news := range w.Archive.NewsFeed {
			if count >= 8 {
				break
			}
			b.WriteString(fmt.Sprintf("│  [%-8s | %-12s] %s\n", news.Category, news.DateStr, news.Headline))
			b.WriteString(fmt.Sprintf("│    %s  — %s\n", news.Summary, news.SourceMedia))
			count++
		}
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

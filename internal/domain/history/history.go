package history

import "fmt"

// ChronicleEntry records a milestone in the player's personal and dynastic saga.
type ChronicleEntry struct {
	Year        int    `json:"year"`
	Week        int    `json:"week"`
	DateStr     string `json:"date_str"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"` // Personal, Corp, Political, Tech, Global
}

// NewsHeadline represents a world news wire update.
type NewsHeadline struct {
	DateStr     string `json:"date_str"`
	Category    string `json:"category"` // World, Economy, Companies, Politics, Tech, Intel
	Headline    string `json:"headline"`
	Summary     string `json:"summary"`
	SourceMedia string `json:"source_media"`
}

// ExtinctCorp tracks bankrupted or acquired corporations in world history.
type ExtinctCorp struct {
	Name        string `json:"name"`
	Ticker      string `json:"ticker"`
	PeakVal     int64  `json:"peak_val"`
	YearFounded int    `json:"year_founded"`
	YearDefunct int    `json:"year_defunct"`
	DefunctType string `json:"defunct_type"` // Bankrupt, Hostile Takeover, Acquired
}

// Archive preserves permanent records of past leaders, companies, and crises.
type Archive struct {
	Chronicle    []ChronicleEntry `json:"chronicle"`
	NewsFeed     []NewsHeadline   `json:"news_feed"`
	ExtinctCorps []ExtinctCorp    `json:"extinct_corps"`
}

// NewArchive initializes an empty history store.
func NewArchive() *Archive {
	return &Archive{
		Chronicle:    make([]ChronicleEntry, 0),
		NewsFeed:     make([]NewsHeadline, 0),
		ExtinctCorps: make([]ExtinctCorp, 0),
	}
}

// AddChronicle appends a life/dynasty milestone.
func (a *Archive) AddChronicle(year, week int, dateStr, title, desc, category string) {
	a.Chronicle = append(a.Chronicle, ChronicleEntry{
		Year:        year,
		Week:        week,
		DateStr:     dateStr,
		Title:       title,
		Description: desc,
		Category:    category,
	})
}

// AddNews appends a headline, retaining the 50 most recent articles.
func (a *Archive) AddNews(dateStr, category, headline, summary, source string) {
	a.NewsFeed = append([]NewsHeadline{{
		DateStr:     dateStr,
		Category:    category,
		Headline:    headline,
		Summary:     summary,
		SourceMedia: source,
	}}, a.NewsFeed...)

	if len(a.NewsFeed) > 50 {
		a.NewsFeed = a.NewsFeed[:50]
	}
}

// FormatLatestNews returns the most recent news item string.
func (a Archive) FormatLatestNews() string {
	if len(a.NewsFeed) == 0 {
		return "Global markets steady across all sovereign exchanges."
	}
	item := a.NewsFeed[0]
	return fmt.Sprintf("[%s] %s — %s", item.Category, item.Headline, item.SourceMedia)
}

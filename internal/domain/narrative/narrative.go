// Package narrative stores serializable narrative state: scheduled
// consequences, resolved-dilemma history and story arcs.
package narrative

import "hegemon/internal/domain/situation"

// ScheduledTrigger is a consequence that will surface after a known delay.
// It is serialized with the world so cause and effect survive save/load.
type ScheduledTrigger struct {
	ID                string `json:"id"`
	SituationType     string `json:"situation_type"`
	SourceSituationID string `json:"source_situation_id,omitempty"`
	SourceOptionID    string `json:"source_option_id,omitempty"`
	CreatedWeek       int    `json:"created_week"`
	DueWeek           int    `json:"due_week"`
	TargetCorpID      string `json:"target_corp_id,omitempty"`
	TargetPersonID    string `json:"target_person_id,omitempty"`
	Headline          string `json:"headline,omitempty"`
	Payload           string `json:"payload,omitempty"`
	Consumed          bool   `json:"consumed"`
}

// SituationRecord is the durable memory of a resolved or expired dilemma.
// The narrative director uses it to avoid repeats and to build arcs.
type SituationRecord struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	ResolvedWeek int    `json:"resolved_week"`
	OptionID     string `json:"option_id,omitempty"`
	Summary      string `json:"summary,omitempty"`
	Expired      bool   `json:"expired"`
}

// ArcState tracks a multi-chapter story arc (see the narrative director).
type ArcState struct {
	ID          string            `json:"id"`
	Chapter     int               `json:"chapter"`
	StartedWeek int               `json:"started_week"`
	LastWeek    int               `json:"last_week"`
	NextWeek    int               `json:"next_week"`
	Status      string            `json:"status"` // active, completed, failed
	Flags       map[string]string `json:"flags,omitempty"`
}

// ArcDefinition is the content-side description of a multi-chapter storyline.
type ArcDefinition struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Category        string       `json:"category"`
	StartWeek       int          `json:"start_week"`
	MinValuation    int64        `json:"min_valuation,omitempty"`
	RequiresNemesis bool         `json:"requires_nemesis,omitempty"`
	RequiresPublic  bool         `json:"requires_public,omitempty"`
	Chapters        []ArcChapter `json:"chapters"`
}

// ArcChapter is one dilemma in an arc. Choices reuse the situation effect
// schema so there is a single resolver and a single content linter.
type ArcChapter struct {
	ID            string      `json:"id"`
	Title         string      `json:"title"`
	Context       string      `json:"context"`
	KnownInfo     []string    `json:"known_info,omitempty"`
	UncertainInfo []string    `json:"uncertain_info,omitempty"`
	DeadlineWeeks int         `json:"deadline_weeks,omitempty"`
	Options       []ArcOption `json:"options"`
}

// ArcOption couples an authored outcome with the shared effect block.
type ArcOption struct {
	ID               string                           `json:"id"`
	Label            string                           `json:"label"`
	Description      string                           `json:"description"`
	RiskPct          int                              `json:"risk_pct,omitempty"`
	RiskConsequence  string                           `json:"risk_consequence,omitempty"`
	MinCash          int64                            `json:"min_cash,omitempty"`
	MinGovAccess     int                              `json:"min_gov_access,omitempty"`
	MinCounterIntel  int                              `json:"min_counter_intel,omitempty"`
	Effects          situation.SituationOptionEffects `json:"effects"`
	NarrativeOutcome string                           `json:"narrative_outcome"`
}

// ArcEnding is authored prose attached to the final chapter.
type ArcEnding struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

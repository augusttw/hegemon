// Package justice models criminal exposure from corporate self-dealing.
package justice

// CaseStage is the procedural phase of a criminal case.
type CaseStage string

const (
	StageInvestigation CaseStage = "Investigação"
	StageProsecution   CaseStage = "Denúncia"
	StageTrial         CaseStage = "Julgamento"
	StageConvicted     CaseStage = "Condenado"
	StageAcquitted     CaseStage = "Absolvido"
	StagePlea          CaseStage = "Delação Homologada"
	StageExiled        CaseStage = "Exílio"
	StageClosed        CaseStage = "Encerrado"
)

// CriminalCase tracks evidence, defense and sentence for the protagonist.
type CriminalCase struct {
	ID                string    `json:"id"`
	Charge            string    `json:"charge"`
	Stage             CaseStage `json:"stage"`
	OpenedWeek        int       `json:"opened_week"`
	WeeksInStage      int       `json:"weeks_in_stage"`
	Evidence          int       `json:"evidence"`
	DefenseQuality    int       `json:"defense_quality"`
	Fine              int64     `json:"fine"`
	SentenceWeeks     int       `json:"sentence_weeks"`
	JailedWeeksRemain int       `json:"jailed_weeks_remaining"`
	ExileWeeksRemain  int       `json:"exile_weeks_remaining"`
	ExileCountryID    string    `json:"exile_country_id,omitempty"`
	Verdict           string    `json:"verdict,omitempty"`
	LastOutcome       string    `json:"last_outcome,omitempty"`
}

// IsActive reports whether the case still demands procedural attention.
func (c *CriminalCase) IsActive() bool {
	if c == nil {
		return false
	}
	switch c.Stage {
	case StageInvestigation, StageProsecution, StageTrial:
		return true
	}
	return c.JailedWeeksRemain > 0
}

// IsTerminal reports whether the case reached a final disposition.
func (c *CriminalCase) IsTerminal() bool {
	if c == nil {
		return true
	}
	switch c.Stage {
	case StageConvicted, StageAcquitted, StagePlea, StageExiled, StageClosed:
		return true
	}
	return false
}

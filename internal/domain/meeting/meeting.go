package meeting

import (
	"hegemon/internal/domain/situation"
)

// MeetingCategory specifies the arena of personal bilateral dialogue.
type MeetingCategory string

const (
	MeetMinister     MeetingCategory = "Audiência Governamental com Ministro"
	MeetRivalCEO     MeetingCategory = "Reunião de Cúpula com CEO Concorrente"
	MeetBankChief    MeetingCategory = "Negociação de Crédito com Presidente de Banco"
	MeetBoardMember  MeetingCategory = "Alinhamento Reservado com Membro do Conselho"
	MeetFamilyMember MeetingCategory = "Conversa Particular com Familiar / Herdeiro"
	MeetJournalist   MeetingCategory = "Entrevista Exclusiva com Imprensa Investigativa"
)

// AgendaTopic defines an individual conversation point with specific stakes.
type AgendaTopic struct {
	ID               string                           `json:"id"`
	Title            string                           `json:"title"`
	Description      string                           `json:"description"`
	Cost             int64                            `json:"cost"`
	SuccessRate      int                              `json:"success_rate"` // 0 - 100%
	EffectsSummary   string                           `json:"effects_summary"`
	Effects          situation.SituationOptionEffects `json:"effects"`
	SuccessNarrative string                           `json:"success_narrative"`
	FailNarrative    string                           `json:"fail_narrative"`
}

// Meeting models a high-stakes personal interaction with a key world character.
type Meeting struct {
	ID                string          `json:"id"`
	Category          MeetingCategory `json:"category"`
	TargetPersonID    string          `json:"target_person_id"`
	TargetPersonName  string          `json:"target_person_name"`
	TargetRole        string          `json:"target_role"`
	TargetCorpID      string          `json:"target_corp_id,omitempty"`
	TargetCorpName    string          `json:"target_corp_name,omitempty"`
	RelationshipScore int             `json:"relationship_score"`
	Trust             int             `json:"trust"`
	Respect           int             `json:"respect"`
	Loyalty           int             `json:"loyalty"`
	Location          string          `json:"location"`
	Context           string          `json:"context"`
	Topics            []AgendaTopic   `json:"topics"`
	MaxSelectable     int             `json:"max_selectable"` // typically 2 topics
	SelectedTopicIDs  []string        `json:"selected_topic_ids"`
	IsConcluded       bool            `json:"is_concluded"`
	OutcomeNarrative  []string        `json:"outcome_narrative"`
}

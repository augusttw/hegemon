package situation

import (
	"fmt"
)

// SituationType classifies the specific archetype of multi-turn systemic occurrence.
type SituationType string

const (
	SitHostileTakeover    SituationType = "Tentativa de Aquisição Hostil"
	SitExecutiveDispute   SituationType = "Disputa pelo Comando Executivo"
	SitGovInvestigation   SituationType = "Investigação Antitruste & Regulatória"
	SitFamilyCrisis       SituationType = "Crise de Sucessão & Conflito Familiar"
	SitPoachTalent        SituationType = "Tentativa de Alavancagem de Pessoal Chave"
	SitTechBreakthrough   SituationType = "Descoberta Tecnológica Disruptiva"
	SitRivalDistress      SituationType = "Concorrente em Dificuldade Financeira"
	SitInvestigativeLeak  SituationType = "Investigação da Imprensa e Escândalo"
	SitBankCreditSqueeze  SituationType = "Ameaça de Corte de Linhas de Crédito"
	SitRegulatoryBill     SituationType = "Projeto de Lei de Impacto Setorial"
	SitBoardRevolt        SituationType = "Revolta de Acionistas no Conselho"
	SitStartupOpportunity SituationType = "Oportunidade de Aquisição de Startup"
	SitDefenseTender      SituationType = "Licitação Governamental Estratégica"
	SitCEODemise          SituationType = "Falecimento Repentino de Líder Setorial"
	SitBankingCrisis      SituationType = "Crise de Liquidez no Sistema Bancário"
	SitUnicornSurge       SituationType = "Ascensão Meteórica de Concorrente"
	SitDataBreach         SituationType = "Vazamento de Dados & Resposta Cibernética"
	SitAccountingFraud    SituationType = "Suspeita de Fraude Contábil"
	SitProductRecall      SituationType = "Recall de Produto"
	SitLaborStrike        SituationType = "Greve Operacional"
	SitSupplierCollapse   SituationType = "Colapso de Fornecedor Crítico"
	SitLiquidityRun       SituationType = "Corrida de Credores & Liquidez"

	// Scenario signature arcs. Each campaign gets its own opening dilemma
	// instead of reusing the same generic situation.
	SitGarageRunway     SituationType = "Runway de Caixa da Startup"
	SitDynastyCovenant  SituationType = "Covenant dos Credores da Dinastia"
	SitProdigyDilution  SituationType = "Tentativa de Diluição do Fundador"
	SitHostileEmbargo   SituationType = "Embargo Mineral & Estagflação"
	SitBiotechTrial     SituationType = "Ensaio Clínico de Fase III"
	SitAerospaceLaunch  SituationType = "Falha no Lançamento Orbital"
	SitSandboxFirstDeal SituationType = "Primeiro Grande Contrato"
)

// SituationActor models individuals and corporations taking active roles in the situation.
type SituationActor struct {
	PersonID   string `json:"person_id,omitempty"`
	PersonName string `json:"person_name,omitempty"`
	CorpID     string `json:"corp_id,omitempty"`
	CorpName   string `json:"corp_name,omitempty"`
	RoleTitle  string `json:"role_title"`
	Stance     string `json:"stance"` // Aliado, Hostil, Neutro, Exigente, Chantagista
}

// SituationOptionEffects encapsulates all systemic state changes when an option is selected.
type SituationOptionEffects struct {
	Cost                 int64   `json:"cost"`
	CashGain             int64   `json:"cash_gain"`
	PrestigeDelta        int     `json:"prestige_delta"`
	PublicTrustDelta     int     `json:"public_trust_delta"`
	GovAccessDelta       int     `json:"gov_access_delta"`
	HealthDelta          int     `json:"health_delta"`
	TechBonus            int     `json:"tech_bonus"`
	MarginDelta          float64 `json:"margin_delta"`
	BoardApprovalDelta   int     `json:"board_approval_delta"`
	CounterIntelGain     int     `json:"counter_intel_gain"`
	DebtDelta            int64   `json:"debt_delta"`
	MarketShareDelta     float64 `json:"market_share_delta"`
	TargetTrustDelta     int     `json:"target_trust_delta"`
	TargetRivalryDelta   int     `json:"target_rivalry_delta"`
	TriggerSituationType string  `json:"trigger_situation_type,omitempty"`
	TriggerMemoryType    string  `json:"trigger_memory_type,omitempty"`
	AcquireDivisionID    string  `json:"acquire_division_id,omitempty"`
	StartupName          string  `json:"startup_name,omitempty"`
	StartupSector        string  `json:"startup_sector,omitempty"`
	StartupCapacity      int64   `json:"startup_capacity,omitempty"`
	HirePersonID         string  `json:"hire_person_id,omitempty"`
	FirePersonID         string  `json:"fire_person_id,omitempty"`
	TargetCorpID         string  `json:"target_corp_id,omitempty"`
	StockTransferFrom    string  `json:"stock_transfer_from,omitempty"`
	StockTransferTo      string  `json:"stock_transfer_to,omitempty"`
	StockTransferShares  int64   `json:"stock_transfer_shares,omitempty"`
	DiluteRivalPct       float64 `json:"dilute_rival_pct,omitempty"`
	DilutePlayerPct      float64 `json:"dilute_player_pct,omitempty"`
	OustCEO              bool    `json:"oust_ceo,omitempty"`
	NewCEO_ID            string  `json:"new_ceo_id,omitempty"`
}

// SituationOption defines an actionable strategic choice available to the player.
type SituationOption struct {
	ID               string                 `json:"id"`
	Label            string                 `json:"label"`
	Description      string                 `json:"description"`
	RequirementsText string                 `json:"requirements_text,omitempty"`
	MinCash          int64                  `json:"min_cash,omitempty"`
	MinGovAccess     int                    `json:"min_gov_access,omitempty"`
	MinPrestige      int                    `json:"min_prestige,omitempty"`
	MinCounterIntel  int                    `json:"min_counter_intel,omitempty"`
	RiskPct          int                    `json:"risk_pct"` // 0 - 100%
	RiskConsequence  string                 `json:"risk_consequence,omitempty"`
	DelayWeeks       int                    `json:"delay_weeks"`
	Effects          SituationOptionEffects `json:"effects"`
	NarrativeOutcome string                 `json:"narrative_outcome"`
}

// Situation models a complex, multi-turn emergent narrative occurrence.
type Situation struct {
	ID                string            `json:"id"`
	Type              SituationType     `json:"type"`
	Title             string            `json:"title"`
	Category          string            `json:"category"` // Corporativo, Político, Dinastia, Inteligência, Mercado, Raro
	Stage             int               `json:"stage"`
	MaxStages         int               `json:"max_stages"`
	CreatedWeek       int               `json:"created_week"`
	DeadlineWeeks     int               `json:"deadline_weeks"`
	WeeksElapsed      int               `json:"weeks_elapsed"`
	Actors            []SituationActor  `json:"actors"`
	Context           string            `json:"context"`
	KnownInfo         []string          `json:"known_info"`
	UncertainInfo     []string          `json:"uncertain_info"`
	Options           []SituationOption `json:"options"`
	SelectedOptionID  string            `json:"selected_option_id,omitempty"`
	IsResolved        bool              `json:"is_resolved"`
	ResolutionSummary string            `json:"resolution_summary,omitempty"`
	NextTriggerType   string            `json:"next_trigger_type,omitempty"`
	NextTriggerDelay  int               `json:"next_trigger_delay,omitempty"`
}

// RemainingWeeks returns the turns left before an unresolved situation escalates or expires.
func (s *Situation) RemainingWeeks() int {
	rem := s.DeadlineWeeks - s.WeeksElapsed
	if rem < 0 {
		return 0
	}
	return rem
}

// ProgressAdvances increments elapsed time and returns true if deadline was breached.
func (s *Situation) ProgressAdvances() bool {
	s.WeeksElapsed++
	return s.WeeksElapsed >= s.DeadlineWeeks
}

// FormatActorsSummary returns concise string describing the main actors.
func (s Situation) FormatActorsSummary() string {
	if len(s.Actors) == 0 {
		return "Nenhum ator explícito"
	}
	var res string
	for i, a := range s.Actors {
		name := a.PersonName
		if name == "" {
			name = a.CorpName
		}
		if i > 0 {
			res += ", "
		}
		res += fmt.Sprintf("%s (%s - %s)", name, a.RoleTitle, a.Stance)
	}
	return res
}

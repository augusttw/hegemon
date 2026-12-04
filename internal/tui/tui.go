package tui

import (
	"fmt"
	"hegemon/internal/app"
	"hegemon/internal/data/save"
	"hegemon/internal/domain"
	"hegemon/internal/domain/ai"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/politics"
	"hegemon/internal/tui/views"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// UIState tracks which layer or modal is active.
type UIState int

const (
	StateNewGame UIState = iota
	StateInGame
	StateModalEvent
	StateModalSituation
	StateModalMeeting
	StateModalBoardVote
	StateModalLoan
	StateModalInternational
	StateModalIntelOp
	StateModalCapex
	StateModalTradeStock
	StateModalPrivateInvest
	StateModalEquityIssue
	StateModalTender
	StateModalHostileTakeover
	StateModalCovertHeist
	StateModalDynastyAction
	StateModalVictory
	StateModalDiversion
	StateModalCareer
	StateModalContract
	StateModalJustice
	StateSaveMenu
	StateLoadMenu
	StateHelpOverlay
)

// Model represents the top-level Bubble Tea v2 state.
type Model struct {
	App              *app.App
	State            UIState
	CurrentTab       views.Tab
	Styles           Styles
	Width            int
	Height           int
	FeedbackMessage  string
	LastBreakingNews string
	ScrollOffsets    [10]int
	HelpScroll       int

	// Modal / Menu selection states
	SelectedChoice          int
	SelectedScenario        int
	SelectedCharacter       int
	NewGameStep             int
	SelectedDivision        int
	SelectedDebtIdx         int
	SelectedFamilyIdx       int
	SelectedTechIdx         int
	SelectedDossier         int
	SelectedSaveIdx         int
	SelectedSituationOpt    int
	SelectedMeetingTopic    int
	SelectedMeetingTopicIDs []string
	SelectedRumorIdx        int
	SaveList                []save.SaveMetadata
	SaveFiles               []string

	// Sub-modal states
	LoanBankIdx              int
	LoanAmountIdx            int
	IntlCountryIdx           int
	IntlSectorIdx            int
	IntlStepIdx              int // 0 = country, 1 = sector
	IntelTargetIdx           int
	IntelOpTypeIdx           int
	IntelStepIdx             int // 0 = target, 1 = op type
	SelectedMarketCountryIdx int
	SelectedMarketSectorIdx  int
	CapexDivIdx              int
	CapexTargetIdx           int
	CapexAmountIdx           int

	// Stock & Equity Trading
	TradeStockCorpIdx     int
	TradeStockIsBuy       bool
	TradeStockIsCorp      bool
	TradeStockQtyIdx      int
	TradeStockOrderMode   int // 0 market, 1 limit, 2 short/cover
	TradeStockLimitIdx    int
	PrivateInvestCorpIdx  int
	PrivateInvestOfferIdx int
	PrivateInvestIsCorp   bool
	EquityIssueQtyIdx     int
	SelectedTenderIdx     int
	TenderStrategyIdx     int
	MediaAgendaIdx        int

	// Hegemonic Warfare & Dynastic RPG states
	TakeoverTargetIdx  int
	TakeoverPremiumIdx int
	HeistTargetCorpIdx int
	HeistTechIdx       int
	NemesisCounterSel  int
	IntelAllocIdx      int
	SelectedBillIdx    int
	JusticeActionIdx   int
	DiversionAmountIdx int
	DiversionDisclosed bool
	CareerCursor       int
	CareerSectorIdx    int
	ContractBuyerIdx   int
	ContractSellerIdx  int
	ContractServiceIdx int
	ContractAmountIdx  int
	ContractWeeksIdx   int
	ContractDisclosed  bool
	ContractStep       int
	DynastyActionMode  int // 0: Marriage, 1: Mentorship, 2: Scandal
	DynastyActionIdx   int
}

// NewModel creates an initialized TUI model.
func NewModel(application *app.App) Model {
	return Model{
		App:                application,
		State:              StateNewGame,
		CurrentTab:         views.TabDashboard,
		Styles:             DefaultStyles(),
		Width:              100,
		Height:             30,
		FeedbackMessage:    "Bem-vindo ao HEGEMON. Selecione um cenário para iniciar seu império.",
		SelectedChoice:     0,
		SelectedScenario:   0,
		SelectedCharacter:  0,
		NewGameStep:        0,
		SelectedDivision:   0,
		SelectedDebtIdx:    0,
		SelectedTechIdx:    0,
		LoanBankIdx:        0,
		LoanAmountIdx:      1,
		IntlCountryIdx:     0,
		IntlSectorIdx:      0,
		IntelTargetIdx:     0,
		IntelOpTypeIdx:     0,
		NemesisCounterSel:  -1,
		DiversionAmountIdx: 2,
		CareerCursor:       0,
		CareerSectorIdx:    0,
		ContractWeeksIdx:   1,
	}
}

// Init implements tea.Model for Bubble Tea v2.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update processes incoming terminal input messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.MouseMsg:
		// Process Mouse Wheel Scrolling
		mouseStr := strings.ToLower(msg.String())
		if strings.Contains(mouseStr, "wheel down") || strings.Contains(mouseStr, "down") {
			m.ScrollOffsets[m.CurrentTab] += 3
		} else if strings.Contains(mouseStr, "wheel up") || strings.Contains(mouseStr, "up") {
			if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab] -= 3
				if m.ScrollOffsets[m.CurrentTab] < 0 {
					m.ScrollOffsets[m.CurrentTab] = 0
				}
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()

		// Global Emergency Quit
		if key == "ctrl+c" {
			return m, tea.Quit
		}

		// State-Specific Routing
		switch m.State {
		case StateNewGame:
			return m.updateNewGame(key)
		case StateModalEvent:
			return m.updateModalEvent(key)
		case StateModalSituation:
			return m.updateModalSituation(key)
		case StateModalMeeting:
			return m.updateModalMeeting(key)
		case StateModalBoardVote:
			return m.updateModalBoardVote(key)
		case StateModalLoan:
			return m.updateModalLoan(key)
		case StateModalInternational:
			return m.updateModalInternational(key)
		case StateModalIntelOp:
			return m.updateModalIntelOp(key)
		case StateModalCapex:
			return m.updateModalCapex(key)
		case StateModalTradeStock:
			return m.updateModalTradeStock(key)
		case StateModalPrivateInvest:
			return m.updateModalPrivateInvest(key)
		case StateModalEquityIssue:
			return m.updateModalEquityIssue(key)
		case StateModalTender:
			return m.updateModalTender(key)
		case StateModalHostileTakeover:
			return m.updateModalHostileTakeover(key)
		case StateModalCovertHeist:
			return m.updateModalCovertHeist(key)
		case StateModalDynastyAction:
			return m.updateModalDynastyAction(key)
		case StateModalDiversion:
			return m.updateModalDiversion(key)
		case StateModalCareer:
			return m.updateModalCareer(key)
		case StateModalContract:
			return m.updateModalContract(key)
		case StateModalJustice:
			return m.updateModalJustice(key)
		case StateModalVictory:
			return m.updateModalVictory(key)
		case StateSaveMenu:
			return m.updateSaveMenu(key)

		case StateLoadMenu:
			return m.updateLoadMenu(key)
		case StateHelpOverlay:
			switch key {
			case "esc", "?", "q", "enter", "space":
				m.State = StateInGame
			case "up", "k", "pgup":
				if m.HelpScroll > 0 {
					m.HelpScroll -= 4
					if m.HelpScroll < 0 {
						m.HelpScroll = 0
					}
				}
			case "down", "j", "pgdown":
				m.HelpScroll += 4
			default:
				m.State = StateInGame
			}
			return m, nil
		default:
			return m.updateInGame(key)
		}
	}

	return m, nil
}

func (m Model) updateNewGame(key string) (tea.Model, tea.Cmd) {
	if m.App == nil || m.App.Content == nil || len(m.App.Content.Scenarios) == 0 {
		m.FeedbackMessage = "Não foi possível carregar os cenários da campanha."
		return m, nil
	}

	if m.NewGameStep == 1 {
		switch key {
		case "up", "k":
			if m.SelectedCharacter > 0 {
				m.SelectedCharacter--
			}
		case "down", "j":
			if m.SelectedCharacter < len(views.CharacterPresets)-1 {
				m.SelectedCharacter++
			}
		case "left", "backspace", "esc", "shift+tab":
			m.NewGameStep = 0
			m.FeedbackMessage = "Escolha o cenário que definirá recursos, riscos e mandato."
		case "l", "L":
			m.openLoadMenu()
		case "enter":
			sc := m.App.Content.Scenarios[m.SelectedScenario]
			character := views.CharacterPresets[m.SelectedCharacter]
			if err := m.App.NewGame(sc.ID, character.Name, character.CorpName, character.CountryID, 424242); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Erro ao iniciar campanha: %v", err)
				return m, nil
			}
			m.State = StateInGame
			m.FeedbackMessage = fmt.Sprintf("%s assume o comando de %s — %s", character.Name, character.CorpName, sc.Title)
		case "q":
			return m, tea.Quit
		}
		return m, nil
	}

	switch key {
	case "up", "k":
		if m.SelectedScenario > 0 {
			m.SelectedScenario--
		}
	case "down", "j":
		if m.SelectedScenario < len(m.App.Content.Scenarios)-1 {
			m.SelectedScenario++
		}
	case "l", "L":
		m.openLoadMenu()
	case "enter", "right", "tab":
		m.NewGameStep = 1
		m.FeedbackMessage = "Escolha a identidade, a organização e o país de origem."
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateModalEvent(key string) (tea.Model, tea.Cmd) {
	if m.App.World == nil || m.App.World.PendingEvent == nil {
		m.State = StateInGame
		return m, nil
	}

	ev := m.App.World.PendingEvent
	numChoices := len(ev.Choices)

	switch key {
	case "up", "k":
		if m.SelectedChoice > 0 {
			m.SelectedChoice--
		}
	case "down", "j":
		if m.SelectedChoice < numChoices-1 {
			m.SelectedChoice++
		}
	case "enter":
		chosenLabel := ev.Choices[m.SelectedChoice].Label
		chosenOutcome := ev.Choices[m.SelectedChoice].NarrativeOutcome
		if err := m.App.ExecuteCommand(app.ResolveEventCommand{ChoiceIndex: m.SelectedChoice}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao resolver evento: %v", err)
		} else {
			if chosenOutcome != "" {
				m.FeedbackMessage = chosenOutcome
			} else {
				m.FeedbackMessage = fmt.Sprintf("Decisão estratégica executada: %s", chosenLabel)
			}
			m.syncLatestNews()
		}
		m.SelectedChoice = 0
		m.State = StateInGame
	case "esc":
		// Defer: clear the pending copy. The content event's cooldown (now
		// tracked per event) decides when it may surface again.
		m.App.World.PendingEvent = nil
		m.FeedbackMessage = "Evento adiado. A conjuntura decidirá quando ele retornar."
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalSituation(key string) (tea.Model, tea.Cmd) {
	if m.App.World == nil {
		m.State = StateInGame
		return m, nil
	}

	sit := m.App.World.PendingSituation
	if sit == nil {
		for _, s := range m.App.World.ActiveSituations {
			sit = s
			break
		}
	}
	if sit == nil {
		m.State = StateInGame
		return m, nil
	}

	numOpts := len(sit.Options)

	switch key {
	case "up", "k":
		if m.SelectedSituationOpt > 0 {
			m.SelectedSituationOpt--
		}
	case "down", "j":
		if m.SelectedSituationOpt < numOpts-1 {
			m.SelectedSituationOpt++
		}
	case "enter":
		if numOpts > m.SelectedSituationOpt {
			opt := sit.Options[m.SelectedSituationOpt]
			if err := m.App.ExecuteCommand(app.ResolveSituationOptionCommand{
				SituationID: sit.ID,
				OptionID:    opt.ID,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Decisão rejeitada: %v", err)
			} else {
				summary := sit.ResolutionSummary
				if summary == "" {
					summary = opt.Label
				}
				m.FeedbackMessage = summary
				m.syncLatestNews()
			}
		}
		m.SelectedSituationOpt = 0
		m.State = StateInGame
	case "esc":
		// Defer the situation: it stays active and continues to age in the
		// panel instead of immediately re-opening on the next keypress.
		if m.App.World.PendingSituation != nil {
			m.App.World.PendingSituation = nil
		}
		m.State = StateInGame
		m.FeedbackMessage = "Decisão de situação adiada. Ela permanece ativa no painel."
	}
	return m, nil
}

func (m Model) updateModalMeeting(key string) (tea.Model, tea.Cmd) {
	if m.App.World == nil || m.App.World.PendingMeeting == nil {
		m.State = StateInGame
		return m, nil
	}

	meet := m.App.World.PendingMeeting
	numTopics := len(meet.Topics)

	if meet.IsConcluded {
		switch key {
		case "enter", "esc", "space":
			m.App.World.PendingMeeting = nil
			m.SelectedMeetingTopicIDs = nil
			m.SelectedMeetingTopic = 0
			m.State = StateInGame
		}
		return m, nil
	}

	switch key {
	case "up", "k":
		if m.SelectedMeetingTopic > 0 {
			m.SelectedMeetingTopic--
		}
	case "down", "j":
		if m.SelectedMeetingTopic < numTopics-1 {
			m.SelectedMeetingTopic++
		}
	case "space":
		if numTopics > m.SelectedMeetingTopic {
			topID := meet.Topics[m.SelectedMeetingTopic].ID
			already := false
			var updated []string
			for _, id := range m.SelectedMeetingTopicIDs {
				if id == topID {
					already = true
				} else {
					updated = append(updated, id)
				}
			}
			if !already {
				if len(updated) < meet.MaxSelectable {
					updated = append(updated, topID)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Máximo de %d temas selecionáveis por reunião.", meet.MaxSelectable)
				}
			}
			m.SelectedMeetingTopicIDs = updated
		}
	case "enter":
		if len(m.SelectedMeetingTopicIDs) == 0 && numTopics > 0 {
			m.SelectedMeetingTopicIDs = []string{meet.Topics[m.SelectedMeetingTopic].ID}
		}
		if err := m.App.ExecuteCommand(app.ResolveMeetingCommand{
			SelectedTopicIDs: m.SelectedMeetingTopicIDs,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao realizar reunião: %v", err)
			m.State = StateInGame
		}
	case "esc":
		m.App.World.PendingMeeting = nil
		m.SelectedMeetingTopicIDs = nil
		m.SelectedMeetingTopic = 0
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalBoardVote(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", "esc", "space":
		m.App.World.PendingBoardVote = nil
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalLoan(key string) (tea.Model, tea.Cmd) {
	amounts := []int64{10000000, 25000000, 50000000, 100000000, 250000000}
	banks := corporation.AvailableBanks()
	numBanks := len(banks) + 1 // +1 for family trust fund

	switch key {
	case "up", "k":
		if m.LoanBankIdx > 0 {
			m.LoanBankIdx--
		}
	case "down", "j":
		if m.LoanBankIdx < numBanks-1 {
			m.LoanBankIdx++
		}
	case "left", "h":
		if m.LoanAmountIdx > 0 {
			m.LoanAmountIdx--
		}
	case "right", "l":
		if m.LoanAmountIdx < len(amounts)-1 {
			m.LoanAmountIdx++
		}
	case "enter":
		chosenAmount := amounts[m.LoanAmountIdx]
		if m.LoanBankIdx == 0 {
			// Family Loan
			if err := m.App.ExecuteCommand(app.BorrowFamilyLoanCommand{Amount: chosenAmount}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Mútuo familiar não autorizado: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Mútuo familiar de %s tomado a 2.0%% de juros.", views.FormatMoney(chosenAmount))
			}
		} else {
			// Commercial Bank Loan
			bank := banks[m.LoanBankIdx-1]
			if err := m.App.ExecuteCommand(app.IssueDebtCommand{
				Amount:       chosenAmount,
				InterestRate: bank.BaseRate,
				MaturityWks:  208,
				CreditorName: bank.Name,
				CreditorID:   bank.ID,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Crédito bancário recusado: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Linha de crédito de %s contratada com %s.", views.FormatMoney(chosenAmount), bank.Name)
			}
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalInternational(key string) (tea.Model, tea.Cmd) {
	countries := m.App.Content.Countries
	sectors := m.App.Content.Sectors

	switch key {
	case "tab":
		m.IntlStepIdx = (m.IntlStepIdx + 1) % 2
	case "up", "k":
		if m.IntlStepIdx == 0 {
			if m.IntlCountryIdx > 0 {
				m.IntlCountryIdx--
			}
		} else {
			if m.IntlSectorIdx > 0 {
				m.IntlSectorIdx--
			}
		}
	case "down", "j":
		if m.IntlStepIdx == 0 {
			if m.IntlCountryIdx < len(countries)-1 {
				m.IntlCountryIdx++
			}
		} else {
			if m.IntlSectorIdx < len(sectors)-1 {
				m.IntlSectorIdx++
			}
		}
	case "enter":
		targetCountry := countries[m.IntlCountryIdx]
		targetSector := sectors[m.IntlSectorIdx]
		if err := m.App.ExecuteCommand(app.ExpandInternationalDivisionCommand{
			CountryID: targetCountry.ID,
			SectorID:  targetSector.ID,
			Capex:     25000000,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Expansão internacional falhou: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Nova filial internacional inaugurada em %s no setor de %s.", targetCountry.Name, targetSector.Name)
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalIntelOp(key string) (tea.Model, tea.Cmd) {
	var targetIDs []string
	var targetNames []string
	for cID, c := range m.App.World.Corporations {
		if cID != m.App.World.PlayerCorpID {
			targetIDs = append(targetIDs, cID)
			targetNames = append(targetNames, c.Name)
		}
	}

	opTypes := []intelligence.OperationType{
		intelligence.OpIndustrialEspionage,
		intelligence.OpCyberSabotage,
		intelligence.OpExecutiveBlackmail,
		intelligence.OpFinancialForensics,
		intelligence.OpCounterIntelAudit,
		intelligence.OpRegulatorySurveillance,
		intelligence.OpDisinformation,
	}

	switch key {
	case "tab":
		m.IntelStepIdx = (m.IntelStepIdx + 1) % 2
	case "up", "k":
		if m.IntelStepIdx == 0 {
			if m.IntelTargetIdx > 0 {
				m.IntelTargetIdx--
			}
		} else {
			if m.IntelOpTypeIdx > 0 {
				m.IntelOpTypeIdx--
			}
		}
	case "down", "j":
		if m.IntelStepIdx == 0 {
			if m.IntelTargetIdx < len(targetIDs)-1 {
				m.IntelTargetIdx++
			}
		} else {
			if m.IntelOpTypeIdx < len(opTypes)-1 {
				m.IntelOpTypeIdx++
			}
		}
	case "enter":
		if len(targetIDs) > m.IntelTargetIdx && len(opTypes) > m.IntelOpTypeIdx {
			tID := targetIDs[m.IntelTargetIdx]
			tName := targetNames[m.IntelTargetIdx]
			opType := opTypes[m.IntelOpTypeIdx]

			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:       opType,
				TargetID:   tID,
				TargetName: tName,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Missão cancelada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Operação Coverta de %s deflagrada contra %s.", opType, tName)
			}
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalCapex(key string) (tea.Model, tea.Cmd) {
	corp := m.App.World.GetPlayerCorp()
	if corp == nil || len(corp.Divisions) == 0 {
		m.State = StateInGame
		return m, nil
	}

	switch key {
	case "up", "k":
		if m.CapexTargetIdx > 0 {
			m.CapexTargetIdx--
		} else {
			m.CapexTargetIdx = len(views.CapexTargetNames) - 1
		}
	case "down", "j":
		if m.CapexTargetIdx < len(views.CapexTargetNames)-1 {
			m.CapexTargetIdx++
		} else {
			m.CapexTargetIdx = 0
		}
	case "left", "h":
		if m.CapexAmountIdx > 0 {
			m.CapexAmountIdx--
		} else {
			m.CapexAmountIdx = len(views.CapexAmounts) - 1
		}
	case "right", "l":
		if m.CapexAmountIdx < len(views.CapexAmounts)-1 {
			m.CapexAmountIdx++
		} else {
			m.CapexAmountIdx = 0
		}
	case "tab":
		if len(corp.Divisions) > 0 {
			m.CapexDivIdx = (m.CapexDivIdx + 1) % len(corp.Divisions)
		}
	case "enter":
		if m.CapexDivIdx >= len(corp.Divisions) {
			m.CapexDivIdx = 0
		}
		if m.CapexAmountIdx >= len(views.CapexAmounts) {
			m.CapexAmountIdx = 0
		}
		amt := views.CapexAmounts[m.CapexAmountIdx]
		focus := "Quality"
		switch m.CapexTargetIdx {
		case 1:
			focus = "Tech"
		case 2:
			focus = "Brand"
		case 3:
			focus = "Distribution"
		}

		divName := corp.Divisions[m.CapexDivIdx].Name
		if err := m.App.ExecuteCommand(app.InvestDivisionCommand{
			DivisionIndex: m.CapexDivIdx,
			Amount:        amt,
			Focus:         focus,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Aporte rejeitado: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Aporte de %s em %s aplicado com sucesso na divisão %s.",
				views.FormatMoney(amt), views.CapexTargetNames[m.CapexTargetIdx], divName)
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalTradeStock(key string) (tea.Model, tea.Cmd) {
	var publicCorps []string
	for id, c := range m.App.World.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt {
			publicCorps = append(publicCorps, id)
		}
	}
	sort.Strings(publicCorps)

	if len(publicCorps) == 0 {
		m.State = StateInGame
		return m, nil
	}

	quantities := []int64{100_000, 500_000, 1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}

	switch key {
	case "tab":
		m.TradeStockIsBuy = !m.TradeStockIsBuy
	case "o", "O":
		m.TradeStockOrderMode = (m.TradeStockOrderMode + 1) % 3
	case "f", "F":
		m.TradeStockIsCorp = !m.TradeStockIsCorp
	case "g", "G":
		m.TradeStockLimitIdx = (m.TradeStockLimitIdx + 1) % 5
	case "up", "k":
		if m.TradeStockCorpIdx > 0 {
			m.TradeStockCorpIdx--
		} else {
			m.TradeStockCorpIdx = len(publicCorps) - 1
		}
	case "down", "j":
		if m.TradeStockCorpIdx < len(publicCorps)-1 {
			m.TradeStockCorpIdx++
		} else {
			m.TradeStockCorpIdx = 0
		}
	case "left", "h":
		if m.TradeStockQtyIdx > 0 {
			m.TradeStockQtyIdx--
		} else {
			m.TradeStockQtyIdx = len(quantities) - 1
		}
	case "right", "l":
		if m.TradeStockQtyIdx < len(quantities)-1 {
			m.TradeStockQtyIdx++
		} else {
			m.TradeStockQtyIdx = 0
		}
	case "enter":
		if m.TradeStockCorpIdx >= len(publicCorps) {
			m.TradeStockCorpIdx = 0
		}
		if m.TradeStockQtyIdx >= len(quantities) {
			m.TradeStockQtyIdx = 0
		}
		targetCorpID := publicCorps[m.TradeStockCorpIdx]
		targetCorp := m.App.World.Corporations[targetCorpID]
		shares := quantities[m.TradeStockQtyIdx]
		buyerType := "personal"
		buyerID := ""
		if player := m.App.World.GetPlayer(); player != nil {
			buyerID = player.ID
		}
		if m.TradeStockIsCorp {
			buyerType = "corporate"
			if corp := m.App.World.GetPlayerCorp(); corp != nil {
				buyerID = corp.ID
			}
		}

		if m.TradeStockOrderMode == 1 {
			offsets := []float64{-0.10, -0.05, 0, 0.05, 0.10}
			if m.TradeStockLimitIdx >= len(offsets) {
				m.TradeStockLimitIdx = 2
			}
			side := "sell"
			ownerType := "personal"
			if m.TradeStockIsBuy {
				side = "buy"
			}
			if m.TradeStockIsCorp {
				ownerType = "corporate"
			}
			limitPrice := targetCorp.SharePrice * (1 + offsets[m.TradeStockLimitIdx])
			if err := m.App.ExecuteCommand(app.PlaceLimitOrderCommand{
				OwnerType: ownerType, TargetCorpID: targetCorpID, Side: side,
				Shares: shares, LimitPrice: limitPrice, DurationWeeks: 13,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Ordem limitada rejeitada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Ordem limitada registrada: %s %s a $%.2f.", strings.ToUpper(side), targetCorp.Ticker, limitPrice)
			}
		} else if m.TradeStockOrderMode == 2 {
			ownerType := "personal"
			if m.TradeStockIsCorp {
				ownerType = "corporate"
			}
			if m.TradeStockIsBuy {
				if err := m.App.ExecuteCommand(app.CoverShortPositionCommand{OwnerType: ownerType, TargetCorpID: targetCorpID}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Recompra da posição vendida falhou: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Posição vendida em %s encerrada.", targetCorp.Ticker)
				}
			} else if err := m.App.ExecuteCommand(app.OpenShortPositionCommand{OwnerType: ownerType, TargetCorpID: targetCorpID, Shares: shares}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Venda a descoberto rejeitada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Venda a descoberto aberta: %s ações de %s.", views.FormatMoney(shares), targetCorp.Ticker)
			}
		} else if m.TradeStockIsBuy {
			before := views.InspectControl(m.App.World, targetCorp)
			beforeShares := targetCorp.CapTable[buyerID]
			if err := m.App.ExecuteCommand(app.BuyStockCommand{
				BuyerType:    buyerType,
				TargetCorpID: targetCorpID,
				Shares:       shares,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Ordem de compra rejeitada: %v", err)
			} else {
				after := views.InspectControl(m.App.World, targetCorp)
				actual := targetCorp.CapTable[buyerID] - beforeShares
				msg := fmt.Sprintf("Compra executada: %s de %s. Sua fatia: %.1f%% → %.1f%% (%s).",
					views.FormatShares(actual), targetCorp.Ticker, before.TotalPct, after.TotalPct, after.Status)
				if !before.HasSeat && after.HasSeat {
					msg += " Assento no conselho conquistado."
				}
				if !before.IsSubsidiary && after.IsSubsidiary {
					msg += " Empresa agora é subsidiária."
				}
				if targetCorp.ID == m.App.World.PlayerCorpID {
					msg = fmt.Sprintf("Compra na própria empresa: %s. Sua fatia: %.1f%% → %.1f%%.",
						views.FormatShares(actual), before.TotalPct, after.TotalPct)
				}
				m.FeedbackMessage = msg
			}
		} else {
			before := views.InspectControl(m.App.World, targetCorp)
			beforeShares := targetCorp.CapTable[buyerID]
			if err := m.App.ExecuteCommand(app.SellStockCommand{
				SellerType:   buyerType,
				TargetCorpID: targetCorpID,
				Shares:       shares,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Ordem de venda rejeitada: %v", err)
			} else {
				after := views.InspectControl(m.App.World, targetCorp)
				actual := beforeShares - targetCorp.CapTable[buyerID]
				m.FeedbackMessage = fmt.Sprintf("Venda executada: %s de %s. Sua fatia: %.1f%% → %.1f%% (%s).",
					views.FormatShares(actual), targetCorp.Ticker, before.TotalPct, after.TotalPct, after.Status)
			}
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalPrivateInvest(key string) (tea.Model, tea.Cmd) {
	playerCorp := m.App.World.GetPlayerCorp()
	var privateCorps []string
	for id, c := range m.App.World.Corporations {
		if !c.IsPubliclyTraded && !c.IsBankrupt && (playerCorp == nil || c.ID != playerCorp.ID) {
			privateCorps = append(privateCorps, id)
		}
	}
	sort.Strings(privateCorps)

	if len(privateCorps) == 0 {
		m.State = StateInGame
		return m, nil
	}

	offers := []int64{5000000, 10000000, 25000000, 50000000, 100000000, 250000000}

	switch key {
	case "f", "F":
		m.PrivateInvestIsCorp = !m.PrivateInvestIsCorp
	case "up", "k":
		if m.PrivateInvestCorpIdx > 0 {
			m.PrivateInvestCorpIdx--
		} else {
			m.PrivateInvestCorpIdx = len(privateCorps) - 1
		}
	case "down", "j":
		if m.PrivateInvestCorpIdx < len(privateCorps)-1 {
			m.PrivateInvestCorpIdx++
		} else {
			m.PrivateInvestCorpIdx = 0
		}
	case "left", "h":
		if m.PrivateInvestOfferIdx > 0 {
			m.PrivateInvestOfferIdx--
		} else {
			m.PrivateInvestOfferIdx = len(offers) - 1
		}
	case "right", "l":
		if m.PrivateInvestOfferIdx < len(offers)-1 {
			m.PrivateInvestOfferIdx++
		} else {
			m.PrivateInvestOfferIdx = 0
		}
	case "enter":
		if m.PrivateInvestCorpIdx >= len(privateCorps) {
			m.PrivateInvestCorpIdx = 0
		}
		if m.PrivateInvestOfferIdx >= len(offers) {
			m.PrivateInvestOfferIdx = 0
		}
		targetCorpID := privateCorps[m.PrivateInvestCorpIdx]
		targetCorp := m.App.World.Corporations[targetCorpID]
		offerCash := offers[m.PrivateInvestOfferIdx]
		invType := "personal"
		if m.PrivateInvestIsCorp {
			invType = "corporate"
		}

		if err := m.App.ExecuteCommand(app.NegotiatePrivateInvestmentCommand{
			InvestorType: invType,
			TargetCorpID: targetCorpID,
			CashOffer:    offerCash,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Negociação não concluída: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Aporte estratégico concluído! Investidos %s em %s.",
				views.FormatMoney(offerCash), targetCorp.Name)
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalEquityIssue(key string) (tea.Model, tea.Cmd) {
	quantities := []int64{500000, 1000000, 2000000, 5000000, 10000000, 25000000}

	switch key {
	case "left", "h":
		if m.EquityIssueQtyIdx > 0 {
			m.EquityIssueQtyIdx--
		} else {
			m.EquityIssueQtyIdx = len(quantities) - 1
		}
	case "right", "l":
		if m.EquityIssueQtyIdx < len(quantities)-1 {
			m.EquityIssueQtyIdx++
		} else {
			m.EquityIssueQtyIdx = 0
		}
	case "enter":
		if m.EquityIssueQtyIdx >= len(quantities) {
			m.EquityIssueQtyIdx = 0
		}
		shares := quantities[m.EquityIssueQtyIdx]
		if err := m.App.ExecuteCommand(app.IssueEquityCommand{
			SharesToIssue: shares,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Aumento de capital rejeitado: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Emissão primária concluída! Emitidas %s novas ações.", views.FormatShares(shares))
		}
		if m.App.World != nil && m.App.World.PendingBoardVote != nil {
			m.State = StateModalBoardVote
		} else {
			m.State = StateInGame
		}
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalTender(key string) (tea.Model, tea.Cmd) {
	if m.App.World == nil || m.SelectedTenderIdx < 0 || m.SelectedTenderIdx >= len(m.App.World.GovTenders) {
		m.State = StateInGame
		return m, nil
	}
	strategies := []politics.BidStrategy{politics.BidBalanced, politics.BidLean, politics.BidPremium}
	switch key {
	case "up", "k", "left", "h":
		if m.TenderStrategyIdx > 0 {
			m.TenderStrategyIdx--
		}
	case "down", "j", "right", "l":
		if m.TenderStrategyIdx < len(strategies)-1 {
			m.TenderStrategyIdx++
		}
	case "enter":
		tender := m.App.World.GovTenders[m.SelectedTenderIdx]
		strategy := strategies[m.TenderStrategyIdx]
		if err := m.App.ExecuteCommand(app.SubmitTenderBidCommand{TenderID: tender.ID, Strategy: strategy}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Proposta rejeitada: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Proposta %s protocolada para %s.", strategy, tender.Title)
			m.State = StateInGame
		}
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalHostileTakeover(key string) (tea.Model, tea.Cmd) {
	playerCorp := m.App.World.GetPlayerCorp()
	var targets []string
	for id, c := range m.App.World.Corporations {
		if c.IsPubliclyTraded && !c.IsBankrupt && (playerCorp == nil || c.ID != playerCorp.ID) {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)

	if len(targets) == 0 {
		m.State = StateInGame
		return m, nil
	}

	premiums := []float64{0.15, 0.20, 0.25, 0.35, 0.50}

	switch key {
	case "up", "k":
		if m.TakeoverTargetIdx > 0 {
			m.TakeoverTargetIdx--
		} else {
			m.TakeoverTargetIdx = len(targets) - 1
		}
	case "down", "j":
		if m.TakeoverTargetIdx < len(targets)-1 {
			m.TakeoverTargetIdx++
		} else {
			m.TakeoverTargetIdx = 0
		}
	case "left", "h":
		if m.TakeoverPremiumIdx > 0 {
			m.TakeoverPremiumIdx--
		} else {
			m.TakeoverPremiumIdx = len(premiums) - 1
		}
	case "right", "l":
		if m.TakeoverPremiumIdx < len(premiums)-1 {
			m.TakeoverPremiumIdx++
		} else {
			m.TakeoverPremiumIdx = 0
		}
	case "enter":
		if m.TakeoverTargetIdx >= len(targets) {
			m.TakeoverTargetIdx = 0
		}
		targetCorpID := targets[m.TakeoverTargetIdx]
		chosenPremium := premiums[m.TakeoverPremiumIdx]
		if err := m.App.ExecuteCommand(app.LaunchHostileTakeoverCommand{
			TargetCorpID: targetCorpID,
			PremiumPct:   chosenPremium,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("OPA Hostil rejeitada: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("OPA Hostil lançada sobre %s (+%.0f%% prêmio)!", m.App.World.Corporations[targetCorpID].Name, chosenPremium*100)
			m.State = StateInGame
		}
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalCovertHeist(key string) (tea.Model, tea.Cmd) {
	playerCorp := m.App.World.GetPlayerCorp()
	var targets []string
	for id, c := range m.App.World.Corporations {
		if playerCorp == nil || (c.ID != playerCorp.ID && !c.IsBankrupt) {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)

	var candidateTechs []string
	if m.App.Content != nil && playerCorp != nil {
		for _, t := range m.App.Content.Technologies {
			alreadyHas := false
			for _, u := range playerCorp.UnlockedTechIDs {
				if u == t.ID {
					alreadyHas = true
					break
				}
			}
			if !alreadyHas {
				candidateTechs = append(candidateTechs, t.ID)
			}
		}
	}

	if len(targets) == 0 || len(candidateTechs) == 0 {
		m.State = StateInGame
		return m, nil
	}

	switch key {
	case "up", "k":
		if m.HeistTargetCorpIdx > 0 {
			m.HeistTargetCorpIdx--
		} else {
			m.HeistTargetCorpIdx = len(targets) - 1
		}
	case "down", "j":
		if m.HeistTargetCorpIdx < len(targets)-1 {
			m.HeistTargetCorpIdx++
		} else {
			m.HeistTargetCorpIdx = 0
		}
	case "tab", "right", "l":
		if m.HeistTechIdx < len(candidateTechs)-1 {
			m.HeistTechIdx++
		} else {
			m.HeistTechIdx = 0
		}
	case "shift+tab", "left", "h":
		if m.HeistTechIdx > 0 {
			m.HeistTechIdx--
		} else {
			m.HeistTechIdx = len(candidateTechs) - 1
		}
	case "enter":
		if m.HeistTargetCorpIdx >= len(targets) {
			m.HeistTargetCorpIdx = 0
		}
		if m.HeistTechIdx >= len(candidateTechs) {
			m.HeistTechIdx = 0
		}
		targetCorpID := targets[m.HeistTargetCorpIdx]
		techID := candidateTechs[m.HeistTechIdx]
		if err := m.App.ExecuteCommand(app.ExecuteCovertHeistCommand{
			TargetCorpID: targetCorpID,
			TechID:       techID,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Heist industrial cancelado: %v", err)
		} else {
			m.FeedbackMessage = "Operação clandestina executada! Relatório arquivado na central de inteligência."
			m.State = StateInGame
		}
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalDynastyAction(key string) (tea.Model, tea.Cmd) {
	fam := m.App.World.GetPlayerFamily()
	if fam == nil {
		m.State = StateInGame
		return m, nil
	}

	switch m.DynastyActionMode {
	case 0: // Marriage Matchmaking
		if len(m.App.World.MarriageOffers) == 0 {
			switch key {
			case "enter", "esc":
				m.State = StateInGame
			}
			return m, nil
		}
		switch key {
		case "up", "k":
			if m.DynastyActionIdx > 0 {
				m.DynastyActionIdx--
			} else {
				m.DynastyActionIdx = len(m.App.World.MarriageOffers) - 1
			}
		case "down", "j":
			if m.DynastyActionIdx < len(m.App.World.MarriageOffers)-1 {
				m.DynastyActionIdx++
			} else {
				m.DynastyActionIdx = 0
			}
		case "enter":
			offer := m.App.World.MarriageOffers[m.DynastyActionIdx]
			if err := m.App.ExecuteCommand(app.ArrangeDynasticMarriageCommand{OfferID: offer.ID}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Aliança matrimonial falhou: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Pacto matrimonial selado com %s! Dote incorporado ao fundo familiar.", offer.CandidateName)
				m.State = StateInGame
			}
		case "esc":
			m.State = StateInGame
		}

	case 1: // Heir Mentorship Track
		tracks := []family.HeirMentorshipTrack{
			family.TrackFinanceWallStreet,
			family.TrackNeuralTech,
			family.TrackStatecraft,
			family.TrackBlackOps,
			family.TrackCorporateLaw,
		}
		switch key {
		case "up", "k":
			if m.DynastyActionIdx > 0 {
				m.DynastyActionIdx--
			} else {
				m.DynastyActionIdx = len(tracks) - 1
			}
		case "down", "j":
			if m.DynastyActionIdx < len(tracks)-1 {
				m.DynastyActionIdx++
			} else {
				m.DynastyActionIdx = 0
			}
		case "enter":
			track := tracks[m.DynastyActionIdx]
			heirID := fam.HeadPersonID
			if len(fam.MemberIDs) > m.SelectedFamilyIdx {
				heirID = fam.MemberIDs[m.SelectedFamilyIdx]
			}
			if err := m.App.ExecuteCommand(app.StartHeirMentorshipCommand{
				HeirPersonID: heirID,
				Track:        track,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Matrícula em mentoria falhou: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Programa de formação em %s iniciado.", track)
				m.State = StateInGame
			}
		case "esc":
			m.State = StateInGame
		}

	case 2: // Scandal Resolution
		if len(m.App.World.ActiveScandals) == 0 {
			switch key {
			case "enter", "esc":
				m.State = StateInGame
			}
			return m, nil
		}
		sc := m.App.World.ActiveScandals[0]
		switch key {
		case "enter":
			if err := m.App.ExecuteCommand(app.ResolveDynastyScandalCommand{
				ScandalID: sc.ID,
				CoverUp:   true,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Acordo sigiloso não concluído: %v", err)
			} else {
				m.FeedbackMessage = "Incidente abafado a portas fechadas; prestígio familiar preservado."
				m.State = StateInGame
			}
		case "d", "D":
			if err := m.App.ExecuteCommand(app.ResolveDynastyScandalCommand{
				ScandalID: sc.ID,
				CoverUp:   false,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Reprimenda pública falhou: %v", err)
			} else {
				m.FeedbackMessage = "Membro da dinastia repreendido publicamente; recursos familiares preservados."
				m.State = StateInGame
			}
		case "esc":
			m.State = StateInGame
		}
	}
	return m, nil
}

func (m Model) updateModalDiversion(key string) (tea.Model, tea.Cmd) {
	amounts := []int64{1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}
	switch key {
	case "up", "k":
		if m.DiversionAmountIdx > 0 {
			m.DiversionAmountIdx--
		}
	case "down", "j":
		if m.DiversionAmountIdx < len(amounts)-1 {
			m.DiversionAmountIdx++
		}
	case "tab":
		m.DiversionDisclosed = !m.DiversionDisclosed
	case "enter":
		if err := m.App.ExecuteCommand(app.DivertCorporateFundsCommand{
			Amount:    amounts[m.DiversionAmountIdx],
			Disclosed: m.DiversionDisclosed,
		}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Transferência não autorizada: %v", err)
			return m, nil
		}
		if m.DiversionDisclosed {
			m.FeedbackMessage = "Transação com parte relacionada aprovada e divulgada ao conselho."
		} else {
			m.FeedbackMessage = "Transferência sigilosa concluída. O caixa dois cresceu e o risco de auditoria subiu."
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func corpPrimarySector(c *corporation.Corporation) string {
	if c != nil && len(c.Divisions) > 0 {
		return c.Divisions[0].SectorID
	}
	return "—"
}

func (m Model) careerItems() []views.CareerItem {
	items := []views.CareerItem{}
	player := m.App.World.GetPlayer()
	corp := m.App.World.GetPlayerCorp()
	if player == nil {
		return items
	}
	if corp != nil && corp.CEO_ID == player.ID {
		items = append(items, views.CareerItem{
			Kind: "resign", Title: "Renunciar ao cargo de CEO",
			Detail: "Mantém suas ações e o assento no conselho; encerra salário e autoridade executiva.",
		})
	}
	sellers := make([]*corporation.Corporation, 0)
	for _, c := range m.App.World.Corporations {
		if c == nil || c.IsBankrupt {
			continue
		}
		if corp != nil && c.ID == corp.ID && corp.CEO_ID == player.ID {
			continue // already running it
		}
		sellers = append(sellers, c)
	}
	sort.Slice(sellers, func(i, j int) bool {
		if sellers[i].Valuation == sellers[j].Valuation {
			return sellers[i].ID < sellers[j].ID
		}
		return sellers[i].Valuation > sellers[j].Valuation
	})
	limit := len(sellers)
	if limit > 8 {
		limit = 8
	}
	currentCEO := corp != nil && corp.CEO_ID == player.ID
	for i := 0; i < limit; i++ {
		target := sellers[i]
		ownership := m.App.PlayerOwnership(target)
		eligibility := "sem acesso acionário"
		switch {
		case currentCEO:
			eligibility = "renuncie ao cargo atual primeiro"
		case ownership >= 50:
			eligibility = "controle majoritário"
		case ownership >= 10 || player.Attributes.Network >= 70:
			eligibility = "voto do conselho ($3M de campanha)"
		}
		items = append(items, views.CareerItem{
			Kind: "corp", CorpID: target.ID,
			Title:       target.Name,
			Detail:      fmt.Sprintf("%s · %s · você detém %.0f%% · %s", views.FormatMoney(target.Valuation), views.FormatMoney(target.Cash), ownership, views.SectorLabel(corpPrimarySector(target))),
			Eligibility: eligibility,
		})
	}
	sector := m.currentCareerSector()
	foundEligibility := "patrimônio suficiente"
	if currentCEO {
		foundEligibility = "renuncie ao cargo atual primeiro"
	} else if player.Wealth < 27_000_000 {
		foundEligibility = "exige $27M de patrimônio pessoal"
	}
	items = append(items, views.CareerItem{
		Kind: "found", Title: "Fundar nova empresa",
		Detail:      fmt.Sprintf("Capital de $25M + $2M de estrutura · setor %s", views.SectorLabel(sector)),
		Eligibility: foundEligibility,
	})
	return items
}

func (m Model) currentCareerSector() string {
	if m.App.Content == nil || len(m.App.Content.Sectors) == 0 {
		return "ai"
	}
	idx := m.CareerSectorIdx % len(m.App.Content.Sectors)
	return m.App.Content.Sectors[idx].ID
}

func (m Model) updateModalCareer(key string) (tea.Model, tea.Cmd) {
	items := m.careerItems()
	if len(items) == 0 {
		m.State = StateInGame
		return m, nil
	}
	if m.CareerCursor < 0 || m.CareerCursor >= len(items) {
		m.CareerCursor = 0
	}
	switch key {
	case "up", "k":
		if m.CareerCursor > 0 {
			m.CareerCursor--
		}
	case "down", "j":
		if m.CareerCursor < len(items)-1 {
			m.CareerCursor++
		}
	case "tab":
		if m.App.Content != nil && len(m.App.Content.Sectors) > 0 {
			m.CareerSectorIdx = (m.CareerSectorIdx + 1) % len(m.App.Content.Sectors)
		}
	case "enter":
		item := items[m.CareerCursor]
		var err error
		switch item.Kind {
		case "resign":
			err = m.App.ExecuteCommand(app.ResignAsCEOCommand{})
		case "corp":
			err = m.App.ExecuteCommand(app.AssumeCEOCommand{TargetCorpID: item.CorpID})
		case "found":
			err = m.App.ExecuteCommand(app.FoundNewCompanyCommand{
				SectorID: m.currentCareerSector(),
				Capital:  25_000_000,
			})
		}
		if err != nil {
			m.FeedbackMessage = fmt.Sprintf("Movimento de carreira bloqueado: %v", err)
			return m, nil
		}
		m.FeedbackMessage = "Movimento de carreira concluído."
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func contractSellerList(w *domain.World) []*corporation.Corporation {
	return views.ContractSellers(w)
}

func contractServiceList(seller *corporation.Corporation) []corporation.ServiceType {
	services := []corporation.ServiceType{
		corporation.ServiceConsulting, corporation.ServiceComponents, corporation.ServiceChips,
		corporation.ServiceMarketing, corporation.ServiceSecurity, corporation.ServiceIP,
	}
	valid := make([]corporation.ServiceType, 0, len(services))
	for _, service := range services {
		if corporation.SellerCanDeliver(seller, service) {
			valid = append(valid, service)
		}
	}
	if len(valid) == 0 {
		return services
	}
	return valid
}

func (m Model) updateModalJustice(key string) (tea.Model, tea.Cmd) {
	if m.App.World.CriminalCase == nil {
		m.State = StateInGame
		return m, nil
	}
	if m.JusticeActionIdx < 0 || m.JusticeActionIdx > 5 {
		m.JusticeActionIdx = 0
	}
	switch key {
	case "up", "k":
		if m.JusticeActionIdx > 0 {
			m.JusticeActionIdx--
		}
	case "down", "j":
		if m.JusticeActionIdx < 5 {
			m.JusticeActionIdx++
		}
	case "enter":
		var err error
		switch m.JusticeActionIdx {
		case 0:
			err = m.App.ExecuteCommand(app.HireDefenseLawyerCommand{Amount: 10_000_000})
		case 1:
			err = m.App.ExecuteCommand(app.NegotiatePleaCommand{})
		case 2:
			err = m.App.ExecuteCommand(app.DestroyEvidenceCommand{})
		case 3:
			err = m.App.ExecuteCommand(app.LobbyProsecutorCommand{Amount: 10_000_000})
		case 4:
			countryID, _ := views.FirstForeignCountry(m.App.World, m.App.World.GetPlayer().CountryID)
			err = m.App.ExecuteCommand(app.FleeToExileCommand{CountryID: countryID})
		case 5:
			err = m.App.ExecuteCommand(app.SeekPardonCommand{})
		}
		if err != nil {
			m.FeedbackMessage = fmt.Sprintf("Movimento jurídico bloqueado: %v", err)
			return m, nil
		}
		if m.App.World.CriminalCase != nil && m.App.World.CriminalCase.LastOutcome != "" {
			m.FeedbackMessage = m.App.World.CriminalCase.LastOutcome
		} else {
			m.FeedbackMessage = "Movimento jurídico concluído."
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateModalContract(key string) (tea.Model, tea.Cmd) {
	buyers := views.ContractBuyers(m.App.World)
	if len(buyers) == 0 {
		m.State = StateInGame
		return m, nil
	}
	if m.ContractBuyerIdx < 0 || m.ContractBuyerIdx >= len(buyers) {
		m.ContractBuyerIdx = 0
	}
	allSellers := contractSellerList(m.App.World)
	sellers := make([]*corporation.Corporation, 0, len(allSellers))
	for _, candidate := range allSellers {
		if candidate.ID != buyers[m.ContractBuyerIdx].ID {
			sellers = append(sellers, candidate)
		}
	}
	if len(sellers) == 0 {
		m.State = StateInGame
		return m, nil
	}
	sellerLimit := len(sellers)
	if sellerLimit > 8 {
		sellerLimit = 8
	}
	if m.ContractSellerIdx >= sellerLimit {
		m.ContractSellerIdx = 0
	}
	buyer := buyers[m.ContractBuyerIdx]
	seller := sellers[m.ContractSellerIdx]
	services := contractServiceList(seller)
	if m.ContractServiceIdx < 0 || m.ContractServiceIdx >= len(services) {
		m.ContractServiceIdx = 0
	}
	amounts := []int64{1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}
	weeks := []int{4, 13, 26, 52}

	switch key {
	case "up", "k":
		if m.ContractStep == 0 && m.ContractBuyerIdx > 0 {
			m.ContractBuyerIdx--
		} else if m.ContractStep == 1 && m.ContractSellerIdx > 0 {
			m.ContractSellerIdx--
		} else if m.ContractStep == 2 && m.ContractServiceIdx > 0 {
			m.ContractServiceIdx--
		} else if m.ContractStep == 3 && m.ContractAmountIdx > 0 {
			m.ContractAmountIdx--
		}
	case "down", "j":
		if m.ContractStep == 0 && m.ContractBuyerIdx < len(buyers)-1 {
			m.ContractBuyerIdx++
		} else if m.ContractStep == 1 && m.ContractSellerIdx < sellerLimit-1 {
			m.ContractSellerIdx++
		} else if m.ContractStep == 2 && m.ContractServiceIdx < len(services)-1 {
			m.ContractServiceIdx++
		} else if m.ContractStep == 3 && m.ContractAmountIdx < len(amounts)-1 {
			m.ContractAmountIdx++
		}
	case "left", "h":
		if m.ContractStep == 3 && m.ContractWeeksIdx > 0 {
			m.ContractWeeksIdx--
		}
	case "right", "l":
		if m.ContractStep == 3 && m.ContractWeeksIdx < len(weeks)-1 {
			m.ContractWeeksIdx++
		}
	case "tab":
		if m.ContractStep == 3 {
			m.ContractDisclosed = !m.ContractDisclosed
		}
	case "enter":
		switch m.ContractStep {
		case 0:
			m.ContractStep = 1
			m.ContractSellerIdx = 0
		case 1:
			m.ContractStep = 2
			m.ContractServiceIdx = 0
		case 2:
			m.ContractStep = 3
		default:
			if err := m.App.ExecuteCommand(app.SignIntercompanyContractCommand{
				BuyerCorpID:  buyer.ID,
				SellerCorpID: seller.ID,
				Service:      services[m.ContractServiceIdx],
				WeeklyAmount: amounts[m.ContractAmountIdx],
				Weeks:        weeks[m.ContractWeeksIdx],
				Disclosed:    m.ContractDisclosed,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Contrato não assinado: %v", err)
				return m, nil
			}
			m.FeedbackMessage = fmt.Sprintf("Contrato intercompany assinado: %s paga %s.", buyer.Name, seller.Name)
			m.State = StateInGame
		}
	case "esc":
		if m.ContractStep > 0 {
			m.ContractStep--
		} else {
			m.State = StateInGame
		}
	}
	return m, nil
}

func (m Model) updateModalVictory(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", "esc", "space":
		m.State = StateInGame
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateInGame(key string) (tea.Model, tea.Cmd) {

	// Check for active pending modals
	if m.App.World != nil {
		if m.App.World.PendingSituation != nil {
			m.State = StateModalSituation
			m.SelectedSituationOpt = 0
			return m, nil
		}
		if m.App.World.PendingEvent != nil {
			m.State = StateModalEvent
			m.SelectedChoice = 0
			return m, nil
		}
		if m.App.World.PendingMeeting != nil {
			m.State = StateModalMeeting
			return m, nil
		}
		if m.App.World.PendingBoardVote != nil {
			m.State = StateModalBoardVote
			return m, nil
		}
	}

	switch key {
	// Quit Game
	case "q":
		return m, tea.Quit

	// Open Help Manual
	case "?":
		m.State = StateHelpOverlay
		return m, nil

	// Open Active Situation
	case "e":
		if m.App.World != nil && len(m.App.World.ActiveSituations) > 0 {
			m.State = StateModalSituation
			m.SelectedSituationOpt = 0
			return m, nil
		} else {
			m.FeedbackMessage = "Nenhuma situação estratégica crítica pendente no momento."
		}

	// Save & Load
	case "s":
		m.openSaveMenu()
		return m, nil
	case "l":
		m.openLoadMenu()
		return m, nil

	// Viewport Scrolling Keys
	case "pgdown", "ctrl+d":
		m.ScrollOffsets[m.CurrentTab] += 8
	case "pgup", "ctrl+u":
		if m.ScrollOffsets[m.CurrentTab] > 0 {
			m.ScrollOffsets[m.CurrentTab] -= 8
			if m.ScrollOffsets[m.CurrentTab] < 0 {
				m.ScrollOffsets[m.CurrentTab] = 0
			}
		}

	// Tab Navigation
	case "tab":
		m.CurrentTab = (m.CurrentTab + 1) % 10
		m.ScrollOffsets[m.CurrentTab] = 0
	case "shift+tab":
		m.CurrentTab = (m.CurrentTab + 9) % 10
		m.ScrollOffsets[m.CurrentTab] = 0
	case "1":
		m.CurrentTab = views.TabDashboard
	case "2":
		m.CurrentTab = views.TabCorporation
	case "3":
		m.CurrentTab = views.TabDivisions
	case "4":
		m.CurrentTab = views.TabRD
	case "5":
		m.CurrentTab = views.TabMarkets
	case "6":
		m.CurrentTab = views.TabDynasty
	case "7":
		m.CurrentTab = views.TabIntel
	case "8":
		m.CurrentTab = views.TabPolitics
	case "9":
		m.CurrentTab = views.TabGlobal
	case "0":
		m.CurrentTab = views.TabHistory

	// Advance Simulation Time
	case "n", "space":
		m.advanceTime(1)
	case "N":
		m.advanceTime(4)

	// Contextual Actions per Active Tab
	default:
		m.handleTabAction(key)
	}

	return m, nil
}

func (m *Model) advanceTime(weeks int) {
	corp := m.App.World.GetPlayerCorp()
	beforeCash, beforeVal := int64(0), int64(0)
	if corp != nil {
		beforeCash, beforeVal = corp.Cash, corp.Valuation
	}
	if err := m.App.ExecuteCommand(app.AdvanceTurnCommand{Weeks: weeks}); err != nil {
		m.FeedbackMessage = fmt.Sprintf("Erro ao avançar o tempo: %v", err)
		return
	}
	label := "Semana"
	labelDone := "concluída"
	if weeks > 1 {
		label = "Mês"
		labelDone = "concluído"
	}
	parts := []string{fmt.Sprintf("%s %s · %s", label, labelDone, m.App.Calendar.String())}
	if corp != nil {
		parts = append(parts, "caixa "+views.FormatMoney(corp.Cash)+" (Δ "+views.FormatDelta(corp.Cash-beforeCash)+")")
		parts = append(parts, "valuation "+views.FormatMoney(corp.Valuation)+" (Δ "+views.FormatDelta(corp.Valuation-beforeVal)+")")
	}
	if m.App.World.PendingEvent != nil {
		parts = append(parts, "evento crítico aguardando decisão")
	}
	if m.App.World.PendingSituation != nil || len(m.App.World.ActiveSituations) > 0 {
		parts = append(parts, "situação pendente")
	}
	m.FeedbackMessage = strings.Join(parts, " · ")
	m.syncLatestNews()
	if m.App.World.PendingSituation != nil {
		m.State = StateModalSituation
		m.SelectedSituationOpt = 0
	} else if m.App.World.PendingEvent != nil {
		m.State = StateModalEvent
		m.SelectedChoice = 0
	} else if m.App.World.PendingMeeting != nil {
		m.State = StateModalMeeting
		m.SelectedMeetingTopic = 0
		m.SelectedMeetingTopicIDs = nil
	} else if m.App.World.PendingBoardVote != nil {
		m.State = StateModalBoardVote
	}
}

func (m *Model) handleTabAction(key string) {
	corp := m.App.World.GetPlayerCorp()
	if corp == nil {
		return
	}

	switch m.CurrentTab {
	case views.TabDashboard:
		if key == "y" || key == "Y" {
			if err := m.App.ExecuteCommand(app.AdvanceTutorialCommand{}); err != nil {
				m.FeedbackMessage = err.Error()
			} else if m.App.World.Tutorial.Completed {
				m.FeedbackMessage = "Guia concluído. O centro de comando continuará exibindo alertas sistêmicos."
			} else {
				m.FeedbackMessage = "Próxima orientação estratégica carregada no painel."
			}
		} else if key == "u" || key == "U" {
			m.JusticeActionIdx = 0
			m.State = StateModalJustice
		} else if key == "j" || key == "J" {
			m.CareerCursor = 0
			m.State = StateModalCareer
		} else if key == "x" || key == "X" {
			if len(m.App.World.ActiveScandals) > 0 {
				m.DynastyActionMode = 2
				m.DynastyActionIdx = 0
				m.State = StateModalDynastyAction
			} else if m.App.World.Nemesis != nil {
				counters := []struct {
					id   string
					name string
				}{
					{"PriceWar", "guerra comercial"},
					{"IntelligenceAudit", "auditoria de contrainteligência"},
					{"MediaSmear", "contra-campanha de mídia"},
					{"RetentionBonus", "bônus de retenção"},
					{"LobbyCounter", "contra-lobby"},
					{"FinancialDefense", "defesa financeira"},
				}
				if key == "X" {
					m.NemesisCounterSel = (m.NemesisCounterSel + 1) % len(counters)
					m.FeedbackMessage = fmt.Sprintf("Contra-medida selecionada: %s (%d/%d). Pressione x para executar.", counters[m.NemesisCounterSel].name, m.NemesisCounterSel+1, len(counters))
				} else {
					counterID := ai.RecommendedCounter(m.App.World.Nemesis.CurrentSchemeID)
					if m.NemesisCounterSel >= 0 {
						counterID = counters[m.NemesisCounterSel].id
					}
					if err := m.App.ExecuteCommand(app.CounterNemesisCommand{CounterActionType: counterID}); err != nil {
						m.FeedbackMessage = fmt.Sprintf("Contra-ataque falhou: %v", err)
					} else {
						m.FeedbackMessage = m.App.World.Nemesis.RecentPlayerCounterAction
					}
				}
			}
		} else if key == "v" || key == "V" {
			m.State = StateModalVictory
		}
	case views.TabCorporation:
		switch key {
		case "o", "O":
			m.TakeoverTargetIdx = 0
			m.TakeoverPremiumIdx = 1
			m.State = StateModalHostileTakeover
		case "w", "W":
			if err := m.App.ExecuteCommand(app.ActivatePoisonPillCommand{}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Pílula de veneno rejeitada: %v", err)
			} else {
				m.FeedbackMessage = "Pílula de veneno (Poison Pill) adotada no estatuto com sucesso!"
			}
		case "d", "D":
			m.State = StateModalLoan
		case "f", "F":
			if err := m.App.ExecuteCommand(app.BorrowFamilyLoanCommand{Amount: 25000000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Mútuo familiar não autorizado: %v", err)
			} else {
				m.FeedbackMessage = "Mútuo familiar de $25M tomado junto ao fundo da dinastia a 2.0%."
			}
		case "v", "V":
			if err := m.App.ExecuteCommand(app.ProposeBoardActionCommand{
				Type:    corporation.ProposalDividendChange,
				Details: "Ajustar política de dividendos corporativos para 25% do lucro líquido.",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Erro na convocação do conselho: %v", err)
			} else {
				m.State = StateModalBoardVote
			}
		case "K":
			if err := m.App.ExecuteCommand(app.LaunchBoardCoupCommand{}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Proxy fight: %v", err)
			} else {
				m.FeedbackMessage = "Proxy fight vitorioso! Você assumiu o cargo de CEO."
			}
			if m.App.World != nil && m.App.World.PendingBoardVote != nil {
				m.State = StateModalBoardVote
			}
		case "i", "I":
			if corp.IsPubliclyTraded {
				m.FeedbackMessage = "A corporação já é uma companhia aberta listada em bolsa."
			} else {
				if err := m.App.ExecuteCommand(app.ExecuteIPOCommand{
					FloatPct: 0.25,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("IPO não realizado: %v", err)
				} else {
					m.FeedbackMessage = "IPO Concluído! A empresa realizou a sua abertura de capital na bolsa de valores."
				}
			}
		case "u", "U":
			m.State = StateModalEquityIssue
		case "p", "P":
			nextPayout := 0.15
			if corp.DividendPayoutPct == 0.15 {
				nextPayout = 0.25
			} else if corp.DividendPayoutPct == 0.25 {
				nextPayout = 0.50
			} else if corp.DividendPayoutPct == 0.50 {
				nextPayout = 0.0
			}
			if err := m.App.ExecuteCommand(app.SetDividendPolicyCommand{PayoutPct: nextPayout}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Erro na política de dividendos: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Política de dividendos atualizada para %.0f%% do lucro líquido trimestral.", nextPayout*100)
			}
		case "c", "C":
			if len(corp.Board) > 0 {
				dirIdx, lowest := 0, corp.Board[0].Loyalty
				for i := 1; i < len(corp.Board); i++ {
					if corp.Board[i].Loyalty < lowest {
						dirIdx, lowest = i, corp.Board[i].Loyalty
					}
				}
				if err := m.App.ExecuteCommand(app.CourtBoardDirectorCommand{
					DirectorIndex: dirIdx,
					Amount:        5000000,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Bonificação rejeitada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Bônus de alinhamento de $5M concedido ao conselheiro %s (+Aprovação & Lealdade).", corp.Board[dirIdx].SeatTitle)
				}
			}
		case "z", "Z":
			if err := m.App.ExecuteCommand(app.HardenCorporateSecurityCommand{Amount: 10_000_000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Programa de segurança não aprovado: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Programa de segurança concluído. Rating de segurança agora em %d/100.", corp.SecurityRating)
			}
		case "m", "M":
			if err := m.App.ExecuteCommand(app.BuildCorporateBrandCommand{Amount: 10_000_000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Campanha de marca não aprovada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Campanha global de marca concluída. Brand rating agora em %d/100.", corp.BrandRating)
			}
		case "t", "T":
			m.ContractStep = 0
			m.ContractBuyerIdx = 0
			m.ContractSellerIdx = 0
			m.ContractServiceIdx = 0
			m.ContractAmountIdx = 1
			m.ContractWeeksIdx = 1
			m.ContractDisclosed = false
			m.State = StateModalContract
		case "y", "Y":
			targetSalary := int64(5_000_000)
			if corp.CEO_ID != m.App.World.PlayerPersonID {
				m.FeedbackMessage = "Apenas o CEO em exercício pode renegociar o próprio pacote."
			} else if err := m.App.ExecuteCommand(app.SetOwnCompensationCommand{AnnualSalary: targetSalary}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Pacote executivo rejeitado: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Novo pacote executivo aprovado: %s por ano.", views.FormatMoney(targetSalary))
			}
		case "h", "H":
			bestID, bestScore := "", -1
			for _, candidateID := range m.App.World.ExecutiveMarket {
				candidate := m.App.World.People[candidateID]
				if candidate != nil && candidate.IsAlive && candidate.EmployerCorpID == "" {
					score := candidate.Attributes.OverallScore()
					if score > bestScore {
						bestID, bestScore = candidateID, score
					}
				}
			}
			if bestID == "" {
				m.FeedbackMessage = "Nenhum executivo disponível no mercado nesta semana."
			} else if err := m.App.ExecuteCommand(app.RecruitExecutiveCommand{CandidateID: bestID}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Contratação não concluída: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("%s contratado para a diretoria executiva.", m.App.World.People[bestID].FullName())
			}
		case "up", "k":
			if m.SelectedDebtIdx > 0 {
				m.SelectedDebtIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if m.SelectedDebtIdx < len(corp.DebtFacilities)-1 {
				m.SelectedDebtIdx++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "r", "R":
			if err := m.App.ExecuteCommand(app.RepayDebtCommand{
				DebtIndex: m.SelectedDebtIdx,
				Amount:    25000000,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Amortização não autorizada: %v", err)
			} else {
				m.FeedbackMessage = "Amortização de $25M de dívida executada."
				if m.SelectedDebtIdx >= len(corp.DebtFacilities) && m.SelectedDebtIdx > 0 {
					m.SelectedDebtIdx = len(corp.DebtFacilities) - 1
				}
			}
		case "b", "B":
			if corp.IsPubliclyTraded {
				m.TradeStockIsBuy = true
				m.TradeStockIsCorp = true
				m.State = StateModalTradeStock
			} else {
				if err := m.App.ExecuteCommand(app.BuybackSharesCommand{
					Amount: 10000000,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Recompra não realizada: %v", err)
				} else {
					m.FeedbackMessage = "Recompra de $10M de ações em circulação concluída."
				}
			}
		}

	case views.TabDivisions:
		switch key {
		case "i", "I":
			m.State = StateModalInternational
		case "up", "k":
			if m.SelectedDivision > 0 {
				m.SelectedDivision--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if m.SelectedDivision < len(corp.Divisions)-1 {
				m.SelectedDivision++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "p", "P":
			if len(corp.Divisions) > m.SelectedDivision {
				div := &corp.Divisions[m.SelectedDivision]
				next := corporation.PricingPremium
				switch div.PricingStrategy {
				case corporation.PricingPremium:
					next = corporation.PricingCompetitive
				case corporation.PricingCompetitive:
					next = corporation.PricingPredatory
				}
				if err := m.App.ExecuteCommand(app.SetPricingStrategyCommand{
					DivisionIndex: m.SelectedDivision,
					Strategy:      next,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Estratégia de preço não alterada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Estratégia de preço da filial ajustada para: %s", next)
				}
			}
		case "s", "S":
			if err := m.App.ExecuteCommand(app.SecureSupplyContractCommand{DivisionIndex: m.SelectedDivision}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Diversificação de fornecedores falhou: %v", err)
			} else {
				m.FeedbackMessage = "Fornecedor alternativo homologado por 3 anos; entregas começam nesta semana."
			}
		case "c", "C", "enter":
			m.CapexDivIdx = m.SelectedDivision
			m.State = StateModalCapex
		case "q", "Q":
			m.CapexDivIdx = m.SelectedDivision
			m.CapexTargetIdx = 0
			m.State = StateModalCapex
		case "t", "T":
			m.CapexDivIdx = m.SelectedDivision
			m.CapexTargetIdx = 1
			m.State = StateModalCapex
		case "m", "M":
			m.CapexDivIdx = m.SelectedDivision
			m.CapexTargetIdx = 2
			m.State = StateModalCapex
		case "d", "D":
			m.CapexDivIdx = m.SelectedDivision
			m.CapexTargetIdx = 3
			m.State = StateModalCapex
		}

	case views.TabRD:
		switch key {
		case "up", "k":
			avail := availableTechIndices(m.App)
			if m.SelectedTechIdx > 0 {
				m.SelectedTechIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
			if m.SelectedTechIdx >= len(avail) && len(avail) > 0 {
				m.SelectedTechIdx = len(avail) - 1
			}
		case "down", "j":
			avail := availableTechIndices(m.App)
			if m.SelectedTechIdx < len(avail)-1 {
				m.SelectedTechIdx++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "enter":
			avail := availableTechIndices(m.App)
			if m.SelectedTechIdx < len(avail) {
				targetTech := m.App.Content.Technologies[avail[m.SelectedTechIdx]]
				if err := m.App.ExecuteCommand(app.StartRDProjectCommand{
					TechID: targetTech.ID,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Pesquisa não iniciada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Laboratórios mobilizados para a pesquisa: %s", targetTech.Name)
				}
			}
		}

	case views.TabMarkets:
		numCountries := len(m.App.World.Countries)
		if numCountries == 0 {
			numCountries = 1
		}
		switch key {
		case "left", "h":
			if m.SelectedMarketCountryIdx > 0 {
				m.SelectedMarketCountryIdx--
			} else {
				m.SelectedMarketCountryIdx = numCountries - 1
			}
			m.FeedbackMessage = "Praça comercial alterada."
		case "right", "l":
			if m.SelectedMarketCountryIdx < numCountries-1 {
				m.SelectedMarketCountryIdx++
			} else {
				m.SelectedMarketCountryIdx = 0
			}
			m.FeedbackMessage = "Praça comercial alterada."
		case "up", "k":
			if m.SelectedMarketSectorIdx > 0 {
				m.SelectedMarketSectorIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			m.SelectedMarketSectorIdx++
			m.ScrollOffsets[m.CurrentTab]++
		case "g", "G":
			// Toggle Price War / Predatory Pricing through the command layer.
			if len(corp.Divisions) > 0 {
				next := corporation.PricingPredatory
				if corp.Divisions[0].PricingStrategy == corporation.PricingPredatory {
					next = corporation.PricingCompetitive
				}
				if err := m.App.ExecuteCommand(app.SetPricingStrategyCommand{
					DivisionIndex: 0,
					Strategy:      next,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Estratégia não alterada: %v", err)
				} else if next == corporation.PricingPredatory {
					m.FeedbackMessage = fmt.Sprintf("Guerra de preços deflagrada na divisão %s (Preço Predatório -25%%).", corp.Divisions[0].Name)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Estratégia da divisão %s normalizada para Preço Competitivo.", corp.Divisions[0].Name)
				}
			}
		case "b", "B":
			m.TradeStockIsBuy = true
			m.TradeStockIsCorp = false
			m.State = StateModalTradeStock
		case "s", "S":
			m.TradeStockIsBuy = false
			m.TradeStockIsCorp = false
			m.State = StateModalTradeStock
		case "o", "O":
			m.State = StateModalPrivateInvest
		case "c", "C", "enter":
			m.CapexDivIdx = 0
			m.State = StateModalCapex
		case "q", "Q":
			m.CapexDivIdx = 0
			m.CapexTargetIdx = 0
			m.State = StateModalCapex
		case "t", "T":
			m.CapexDivIdx = 0
			m.CapexTargetIdx = 1
			m.State = StateModalCapex
		case "m", "M":
			m.CapexDivIdx = 0
			m.CapexTargetIdx = 2
			m.State = StateModalCapex
		case "d", "D":
			m.CapexDivIdx = 0
			m.CapexTargetIdx = 3
			m.State = StateModalCapex
		case "p", "P":
			m.FeedbackMessage = "Representação antitruste protocolada junto ao CADE e órgãos reguladores setoriais."
		case "e", "E":
			m.State = StateModalInternational
		case "a", "A":
			targetID := ""
			bestValue := int64(^uint64(0) >> 1)
			for id, candidate := range m.App.World.Corporations {
				if id == corp.ID || candidate.IsBankrupt || candidate.ParentCorpID != "" || candidate.Valuation > corp.FundamentalValue*2 {
					continue
				}
				if candidate.Valuation < bestValue {
					targetID, bestValue = id, candidate.Valuation
				}
			}
			if targetID == "" {
				m.FeedbackMessage = "Nenhuma companhia financiável está disponível para aquisição."
			} else if err := m.App.ExecuteCommand(app.StartAcquisitionCommand{TargetCorpID: targetID, OfferPremiumPct: 0.25}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Aquisição não iniciada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Due diligence iniciada sobre %s.", m.App.World.Corporations[targetID].Name)
			}
		}

	case views.TabDynasty:

		fam := m.App.World.GetPlayerFamily()
		switch key {
		case "up", "k":
			if m.SelectedFamilyIdx > 0 {
				m.SelectedFamilyIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if fam != nil && m.SelectedFamilyIdx < len(fam.MemberIDs)-1 {
				m.SelectedFamilyIdx++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "m", "M":
			m.DynastyActionMode = 0
			m.DynastyActionIdx = 0
			m.State = StateModalDynastyAction
		case "g", "G":
			m.DiversionAmountIdx = 2
			m.DiversionDisclosed = false
			m.State = StateModalDiversion
		case "l", "L":
			if fam == nil || fam.SlushFundCash < 10_000_000 {
				m.FeedbackMessage = "Caixa dois insuficiente para lavar $10M."
			} else if err := m.App.ExecuteCommand(app.LaunderSlushFundCommand{Amount: 10_000_000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Lavagem não concluída: %v", err)
			} else {
				m.FeedbackMessage = "Lavagem concluída: $8M líquidos entraram no patrimônio pessoal."
			}
		case "v", "V":
			if fam == nil || fam.SlushFundCash < 5_000_000 {
				m.FeedbackMessage = "Caixa dois insuficiente para subornar um conselheiro."
			} else if corp == nil || len(corp.Board) == 0 {
				m.FeedbackMessage = "Nenhum conselho ativo para influenciar."
			} else {
				idx, lowest := -1, 101
				for i, member := range corp.Board {
					if member.IsPlayer {
						continue
					}
					if member.Loyalty < lowest {
						idx, lowest = i, member.Loyalty
					}
				}
				if idx < 0 {
					m.FeedbackMessage = "Não há conselheiro independente para subornar."
				} else if err := m.App.ExecuteCommand(app.BribeBoardMemberCommand{DirectorIndex: idx, Amount: 5_000_000}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Suborno não concluído: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Conselheiro %s recebeu $5M do caixa dois e agora vota com você.", corp.Board[idx].SeatTitle)
				}
			}
		case "t", "T":
			m.DynastyActionMode = 1
			m.DynastyActionIdx = 0
			m.State = StateModalDynastyAction
		case "x", "X":
			m.DynastyActionMode = 2
			m.DynastyActionIdx = 0
			m.State = StateModalDynastyAction
		case "c", "C":
			if fam != nil && len(fam.MemberIDs) > m.SelectedFamilyIdx {
				targetHeirID := fam.MemberIDs[m.SelectedFamilyIdx]
				if err := m.App.ExecuteCommand(app.StartMeetingCommand{
					TargetPersonID: targetHeirID,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Audiência não agendada: %v", err)
				} else {
					m.State = StateModalMeeting
				}
			}
		case "f", "F":
			if err := m.App.ExecuteCommand(app.BorrowFamilyLoanCommand{Amount: 25000000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Mútuo familiar recusado: %v", err)
			} else {
				m.FeedbackMessage = "Mútuo de $25M tomado com a dinastia a 2.0%."
			}
		case "d", "D":
			if err := m.App.ExecuteCommand(app.DepositFamilyTrustCommand{Amount: 10000000, IsPlayer: true}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Aporte rejeitado: %v", err)
			} else {
				m.FeedbackMessage = "Aporte de $10M realizado no fundo fiduciário familiar."
			}
		case "p", "P":
			if fam != nil && len(fam.MemberIDs) > m.SelectedFamilyIdx {
				targetHeirID := fam.MemberIDs[m.SelectedFamilyIdx]
				will := fam.Will
				will.PrimaryHeirID = targetHeirID
				if err := m.App.ExecuteCommand(app.UpdateSuccessionWillCommand{Will: will}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Testamento não atualizado: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Herdeiro %s nomeado como sucessor primário do testamento.", targetHeirID)
				}
			}
		case "h", "H":
			if err := m.App.ExecuteCommand(app.EstablishFamilyHoldingCommand{TransferPct: 0.35, VotingPolicy: "Controle de Longo Prazo"}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Holding familiar não estruturada: %v", err)
			} else {
				m.FeedbackMessage = "Holding familiar estruturada; 35% das posições pessoais foram integralizadas."
			}
		case "b", "B":
			if err := m.App.ExecuteCommand(app.ConveneFamilyCouncilCommand{}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Conselho familiar não reunido: %v", err)
			} else {
				m.FeedbackMessage = "Acordo de acionistas renovado; coesão dos ramos familiares aumentou."
			}
		}

	case views.TabIntel:
		agency := m.App.World.GetPlayerIntel()
		// Deterministic rival target list shared by the quick actions.
		intelTargets := make([]string, 0)
		for id, c := range m.App.World.Corporations {
			if c != nil && id != corp.ID && !c.IsBankrupt {
				intelTargets = append(intelTargets, id)
			}
		}
		sort.Strings(intelTargets)
		if len(intelTargets) > 0 {
			if m.IntelTargetIdx < 0 || m.IntelTargetIdx >= len(intelTargets) {
				m.IntelTargetIdx = 0
			}
		}
		targetID, targetName := "", ""
		if len(intelTargets) > 0 {
			targetID = intelTargets[m.IntelTargetIdx]
			if tc := m.App.World.Corporations[targetID]; tc != nil {
				targetName = tc.Name
			}
		}
		switch key {
		case "h", "H":
			m.HeistTargetCorpIdx = 0
			m.HeistTechIdx = 0
			m.State = StateModalCovertHeist
		case "o", "O":
			m.State = StateModalIntelOp
		case "i", "I":
			if len(m.App.World.Rumors) > 0 {
				if m.SelectedRumorIdx < 0 || m.SelectedRumorIdx >= len(m.App.World.Rumors) {
					m.SelectedRumorIdx = 0
				}
				targetRumor := m.App.World.Rumors[m.SelectedRumorIdx]
				if err := m.App.ExecuteCommand(app.InvestigateRumorCommand{
					RumorID: targetRumor.ID,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Erro ao investigar: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Agentes alocados para investigar formalmente o rumor: %s", targetRumor.Headline)
				}
			} else {
				m.FeedbackMessage = "Nenhum rumor ativo para investigar."
			}
		case "r", "R":
			if len(m.App.World.Rumors) > 0 {
				m.SelectedRumorIdx = (m.SelectedRumorIdx + 1) % len(m.App.World.Rumors)
				m.FeedbackMessage = fmt.Sprintf("Rumor selecionado [%d/%d]: %s", m.SelectedRumorIdx+1, len(m.App.World.Rumors), m.App.World.Rumors[m.SelectedRumorIdx].Headline)
			}
		case "t", "T":
			if len(intelTargets) > 0 {
				m.IntelTargetIdx = (m.IntelTargetIdx + 1) % len(intelTargets)
				m.FeedbackMessage = fmt.Sprintf("Alvo de inteligência selecionado: %s", intelTargets[m.IntelTargetIdx])
			}
		case "p", "P":
			presets := []string{"balanced", "political", "market", "tech", "counter"}
			m.IntelAllocIdx = (m.IntelAllocIdx + 1) % len(presets)
			if err := m.App.ExecuteCommand(app.SetIntelAllocationCommand{Preset: presets[m.IntelAllocIdx]}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Alocação não alterada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Pilar de inteligência priorizado: %s.", presets[m.IntelAllocIdx])
			}
		case "d", "D":
			if targetID == "" {
				m.FeedbackMessage = "Nenhum alvo corporativo disponível para desinformação."
				break
			}
			if err := m.App.ExecuteCommand(app.PlantDisinformationCommand{
				Category: "Mercado",
				Headline: fmt.Sprintf("Vazamentos apontam crise de liquidez e fuga de cérebros na %s", targetName),
				Details:  "Campanha orquestrada em blogs e mesas financeiras desestabiliza a cotação do concorrente.",
				TargetID: targetID,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Campanha de desinformação falhou: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Campanha de desinformação de $2M plantada contra %s.", targetName)
			}
		case "up", "k":
			if m.SelectedDossier > 0 {
				m.SelectedDossier--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if agency != nil && m.SelectedDossier < len(agency.Dossiers)-1 {
				m.SelectedDossier++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "e", "E":
			if targetID == "" {
				m.FeedbackMessage = "Nenhum alvo corporativo disponível para espionagem."
				break
			}
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:       intelligence.OpIndustrialEspionage,
				TargetID:   targetID,
				TargetName: targetName,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Operação cancelada: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Missão de Espionagem Industrial deflagrada contra %s.", targetName)
			}
		case "a", "A":
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:       intelligence.OpCounterIntelAudit,
				TargetID:   corp.ID,
				TargetName: corp.Name,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Operação cancelada: %v", err)
			} else {
				m.FeedbackMessage = "Varredura interna contra escutas e espiões iniciada."
			}
		case "+", "=":
			if agency != nil {
				if err := m.App.ExecuteCommand(app.SetIntelBudgetCommand{WeeklyBudget: agency.WeeklyBudget + 1000000}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Orçamento não alterado: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Orçamento semanal de inteligência elevado para %s", views.FormatMoney(agency.WeeklyBudget))
				}
			}
		case "-", "_":
			if agency != nil && agency.WeeklyBudget > 500000 {
				if err := m.App.ExecuteCommand(app.SetIntelBudgetCommand{WeeklyBudget: agency.WeeklyBudget - 500000}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Orçamento não alterado: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Orçamento semanal de inteligência reduzido para %s", views.FormatMoney(agency.WeeklyBudget))
				}
			}
		}

	case views.TabPolitics:
		countryID := corp.CountryID
		parl := m.App.World.Parliaments[countryID]
		switch key {
		case "b", "B", "enter":
			if len(m.App.World.GovTenders) == 0 {
				m.FeedbackMessage = "Nenhuma licitação pública disponível nesta semana."
			} else if m.SelectedTenderIdx >= len(m.App.World.GovTenders) {
				m.SelectedTenderIdx = 0
			} else if m.App.World.GovTenders[m.SelectedTenderIdx].Status != politics.TenderOpen {
				m.FeedbackMessage = "Selecione uma licitação ainda aberta para preparar proposta."
			} else {
				m.TenderStrategyIdx = 0
				m.State = StateModalTender
			}
		case "r", "R":
			if parl != nil && parl.PrimeMinisterPersonID != "" {
				if err := m.App.ExecuteCommand(app.StartMeetingCommand{
					TargetPersonID: parl.PrimeMinisterPersonID,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Audiência rejeitada: %v", err)
				} else {
					m.State = StateModalMeeting
				}
			} else {
				m.FeedbackMessage = "Primeiro-Ministro indisponível para audiência nesta semana."
			}
		case "[":
			if m.SelectedBillIdx > 0 {
				m.SelectedBillIdx--
			}
		case "]":
			if parl != nil && m.SelectedBillIdx < len(parl.ActiveBills)-1 {
				m.SelectedBillIdx++
			}
		case "o", "O":
			if parl != nil && len(parl.ActiveBills) > 0 {
				if m.SelectedBillIdx >= len(parl.ActiveBills) {
					m.SelectedBillIdx = 0
				}
				bill := parl.ActiveBills[m.SelectedBillIdx]
				if err := m.App.ExecuteCommand(app.LobbyBillCommand{BillID: bill.ID, Support: true, Amount: 5_000_000}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Apoio legislativo não contratado: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Apoio de $5M enviado ao projeto: %s.", bill.Name)
				}
			} else {
				m.FeedbackMessage = "Nenhum projeto de lei ativo para apoiar."
			}
		case "p", "P":
			if parl != nil && len(parl.ActiveBills) > 0 {
				if m.SelectedBillIdx >= len(parl.ActiveBills) {
					m.SelectedBillIdx = 0
				}
				bill := parl.ActiveBills[m.SelectedBillIdx]
				if err := m.App.ExecuteCommand(app.LobbyBillCommand{BillID: bill.ID, Support: false, Amount: 5_000_000}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Oposição legislativa não contratada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Oposição de $5M enviada ao projeto: %s.", bill.Name)
				}
			} else {
				m.FeedbackMessage = "Nenhum projeto de lei ativo para combater."
			}
		case "c", "C":
			if parl != nil {
				if ruling := parl.GetRulingParty(); ruling != nil {
					if err := m.App.ExecuteCommand(app.DonateToPartyCommand{PartyID: ruling.ID, Amount: 10_000_000}); err != nil {
						m.FeedbackMessage = fmt.Sprintf("Doação partidária rejeitada: %v", err)
					} else {
						m.FeedbackMessage = fmt.Sprintf("Doação de $10M ao partido no poder (%s).", ruling.Name)
					}
				}
			}
		case "l", "L":
			if err := m.App.ExecuteCommand(app.LobbyGovernmentCommand{Amount: 25000000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Lobbying não contratado: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Banca sênior de lobbying contratada por $25M (acesso governamental agora em %d).", corp.GovAccess)
			}
		case "m", "M":
			mediaIDs := make([]string, 0)
			for id, outlet := range m.App.World.MediaHouses {
				if outlet.CountryID == countryID {
					mediaIDs = append(mediaIDs, id)
				}
			}
			sort.Strings(mediaIDs)
			ownedID := ""
			for _, id := range mediaIDs {
				if m.App.World.MediaHouses[id].OwnerCorpID == corp.ID {
					ownedID = id
					break
				}
			}
			if ownedID == "" && len(mediaIDs) > 0 {
				candidate := mediaIDs[0]
				for _, id := range mediaIDs[1:] {
					if m.App.World.MediaHouses[id].Valuation < m.App.World.MediaHouses[candidate].Valuation {
						candidate = id
					}
				}
				if err := m.App.ExecuteCommand(app.AcquireMediaHouseCommand{MediaHouseID: candidate}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Aquisição de mídia não concluída: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Controle editorial adquirido: %s.", m.App.World.MediaHouses[candidate].Name)
				}
			} else if ownedID != "" {
				issues := []string{"Empregos", "Custo de Vida", "Monopólios", "Defesa", "Saúde", "Corrupção", "Transição Verde"}
				issue := issues[m.MediaAgendaIdx%len(issues)]
				m.MediaAgendaIdx++
				if err := m.App.ExecuteCommand(app.LaunchMediaCampaignCommand{MediaHouseID: ownedID, TargetIssue: issue, Tone: "Estratégico", WeeklyBudget: 2_000_000, Weeks: 8}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Campanha editorial rejeitada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Campanha sobre %s iniciada por 8 semanas.", issue)
				}
			}
		case "up", "k":
			if m.SelectedTenderIdx > 0 {
				m.SelectedTenderIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if m.SelectedTenderIdx < len(m.App.World.GovTenders)-1 {
				m.SelectedTenderIdx++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		}

	default:
		// Default scrolling in other tabs
		switch key {
		case "up", "k":
			if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			m.ScrollOffsets[m.CurrentTab]++
		}
	}
}

func (m *Model) syncLatestNews() {
	if m.App.World != nil && len(m.App.World.Archive.NewsFeed) > 0 {
		latest := m.App.World.Archive.NewsFeed[0]
		m.LastBreakingNews = fmt.Sprintf("[%s] %s: %s", latest.Category, latest.Headline, latest.Summary)
	}
}

func (m *Model) openSaveMenu() {
	saves, files, err := save.ListSaves()
	if err == nil {
		m.SaveList = saves
		m.SaveFiles = files
		m.SelectedSaveIdx = 0
		m.State = StateSaveMenu
	}
}

func (m *Model) openLoadMenu() {
	saves, files, err := save.ListSaves()
	if err == nil {
		m.SaveList = saves
		m.SaveFiles = files
		m.SelectedSaveIdx = 0
		m.State = StateLoadMenu
	}
}

func (m Model) updateSaveMenu(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.SelectedSaveIdx > 0 {
			m.SelectedSaveIdx--
		}
	case "down", "j":
		if m.SelectedSaveIdx < len(m.SaveFiles)-1 {
			m.SelectedSaveIdx++
		}
	case "enter":
		filename := fmt.Sprintf("save_campanha_%d.json", m.App.Calendar.TotalWeeks)
		if len(m.SaveFiles) > m.SelectedSaveIdx && m.SelectedSaveIdx >= 0 {
			filename = m.SaveFiles[m.SelectedSaveIdx]
		}
		if err := m.App.SaveGame(filename); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao salvar: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Campanha salva com sucesso no arquivo: %s", filename)
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

func (m Model) updateLoadMenu(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.SelectedSaveIdx > 0 {
			m.SelectedSaveIdx--
		}
	case "down", "j":
		if m.SelectedSaveIdx < len(m.SaveFiles)-1 {
			m.SelectedSaveIdx++
		}
	case "enter":
		if len(m.SaveFiles) > m.SelectedSaveIdx {
			filename := m.SaveFiles[m.SelectedSaveIdx]
			if err := m.App.LoadGame(filename); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Erro ao carregar: %v", err)
			} else {
				m.FeedbackMessage = fmt.Sprintf("Campanha carregada com sucesso do arquivo: %s", filename)
				m.State = StateInGame
			}
		}
	case "esc":
		if m.App.World != nil {
			m.State = StateInGame
		} else {
			m.State = StateNewGame
		}
	}
	return m, nil
}

// View implements tea.Model for Bubble Tea v2.
func (m Model) View() tea.View {
	var v tea.View
	switch m.State {
	case StateNewGame:
		v = tea.NewView(views.RenderNewGame(m.App.Content, m.SelectedScenario, m.SelectedCharacter, m.NewGameStep, m.Width, m.Height))

	case StateModalEvent:
		if m.App.World != nil && m.App.World.PendingEvent != nil {
			v = tea.NewView(views.RenderModalEvent(m.App.World.PendingEvent, m.SelectedChoice, m.Width, m.Height))
		} else {
			m.State = StateInGame
			v = tea.NewView("")
		}

	case StateModalSituation:
		sit := m.App.World.PendingSituation
		if sit == nil {
			for _, s := range m.App.World.ActiveSituations {
				sit = s
				break
			}
		}
		if sit != nil {
			v = tea.NewView(views.RenderModalSituation(sit, m.SelectedSituationOpt, m.Width, m.Height))
		} else {
			m.State = StateInGame
			v = tea.NewView("")
		}

	case StateModalMeeting:
		if m.App.World != nil && m.App.World.PendingMeeting != nil {
			v = tea.NewView(views.RenderModalMeeting(m.App.World.PendingMeeting, m.SelectedMeetingTopic, m.SelectedMeetingTopicIDs, m.Width))
		} else {
			m.State = StateInGame
			v = tea.NewView("")
		}

	case StateModalBoardVote:
		if m.App.World != nil && m.App.World.PendingBoardVote != nil {
			v = tea.NewView(views.RenderModalBoardVote(m.App.World, m.App.World.PendingBoardVote, m.App.World.GetPlayerCorp(), m.Width))
		} else {
			m.State = StateInGame
			v = tea.NewView("")
		}

	case StateModalLoan:
		v = tea.NewView(views.RenderModalLoan(m.App.World, m.LoanBankIdx, m.LoanAmountIdx, m.Width))

	case StateModalInternational:
		v = tea.NewView(views.RenderModalInternational(m.App.World, m.App.Content, m.IntlCountryIdx, m.IntlSectorIdx, m.Width))

	case StateModalIntelOp:
		v = tea.NewView(views.RenderModalIntelOp(m.App.World, m.IntelTargetIdx, m.IntelOpTypeIdx, m.Width))

	case StateModalCapex:
		v = tea.NewView(views.RenderModalCapex(m.App.World, m.CapexDivIdx, m.CapexTargetIdx, m.CapexAmountIdx, m.Width))

	case StateModalTradeStock:
		v = tea.NewView(views.RenderModalTradeStock(m.App.World, m.TradeStockCorpIdx, m.TradeStockIsBuy, m.TradeStockIsCorp, m.TradeStockQtyIdx, m.TradeStockOrderMode, m.TradeStockLimitIdx, m.Width))

	case StateModalPrivateInvest:
		v = tea.NewView(views.RenderModalPrivateInvest(m.App.World, m.PrivateInvestCorpIdx, m.PrivateInvestOfferIdx, m.PrivateInvestIsCorp, m.Width))

	case StateModalEquityIssue:
		v = tea.NewView(views.RenderModalEquityIssue(m.App.World, m.EquityIssueQtyIdx, m.Width))

	case StateModalTender:
		v = tea.NewView(views.RenderModalTender(m.App.World, m.SelectedTenderIdx, m.TenderStrategyIdx, m.Width))

	case StateModalHostileTakeover:
		v = tea.NewView(views.RenderModalHostileTakeover(m.App.World, m.TakeoverTargetIdx, m.TakeoverPremiumIdx, m.Width))

	case StateModalCovertHeist:
		v = tea.NewView(views.RenderModalCovertHeist(m.App.World, m.App.Content, m.HeistTargetCorpIdx, m.HeistTechIdx, m.Width))

	case StateModalDynastyAction:
		v = tea.NewView(views.RenderModalDynastyAction(m.App.World, m.DynastyActionMode, m.DynastyActionIdx, m.Width))

	case StateModalDiversion:
		v = tea.NewView(views.RenderModalDiversion(m.App.World, m.DiversionAmountIdx, m.DiversionDisclosed, m.Width))

	case StateModalCareer:
		v = tea.NewView(views.RenderModalCareer(m.App.World, m.careerItems(), m.CareerCursor, m.currentCareerSector(), m.Width))

	case StateModalContract:
		v = tea.NewView(views.RenderModalContract(m.App.World, m.ContractStep, m.ContractBuyerIdx, m.ContractSellerIdx, m.ContractServiceIdx, m.ContractAmountIdx, m.ContractWeeksIdx, m.ContractDisclosed, m.Width))

	case StateModalJustice:
		v = tea.NewView(views.RenderModalJustice(m.App.World, m.JusticeActionIdx, m.Width))

	case StateModalVictory:
		v = tea.NewView(views.RenderModalVictory(m.App.World, m.App.Calendar, m.Width))

	case StateSaveMenu:
		v = tea.NewView(views.RenderSaveLoad(m.SaveList, m.SaveFiles, m.SelectedSaveIdx, true, m.Width))

	case StateLoadMenu:
		v = tea.NewView(views.RenderSaveLoad(m.SaveList, m.SaveFiles, m.SelectedSaveIdx, false, m.Width))

	case StateHelpOverlay:
		v = tea.NewView(strings.Join(m.renderScrolledText(views.RenderHelp(m.Width), m.Height, m.HelpScroll), "\n"))

	default:
		// Render the main game shell. Every line is padded to the full terminal
		// width and the frame is padded to the exact terminal height, which
		// prevents ghost lines and stale fragments between renders.
		footer := m.renderFooter()
		contentHeight := m.Height - 2 - len(footer)
		if contentHeight < 3 {
			contentHeight = 3
		}
		lines := []string{m.renderHeader(), m.renderTabBar()}
		lines = append(lines, m.renderScrollableTabContent(contentHeight)...)
		lines = append(lines, footer...)
		v = tea.NewView(strings.Join(lines, "\n"))
	}

	v.Content = views.FitFrame(v.Content, m.Width, m.Height)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) renderHeader() string {
	dateStr := m.App.Calendar.ShortString()

	corp := m.App.World.GetPlayerCorp()
	player := m.App.World.GetPlayer()

	var cash, debt, val int64
	margin := 0.0
	trust := 0
	if corp != nil {
		cash = corp.Cash
		debt = corp.TotalDebt
		val = corp.Valuation
		if corp.TrailingAnnualRevenue > 0 {
			margin = float64(corp.TrailingAnnualNet) / float64(corp.TrailingAnnualRevenue) * 100.0
		}
	}
	if player != nil {
		trust = player.PublicTrust
	}

	brand := views.StyleTitle.Render("HEGEMON")
	sep := views.StyleBorder.Render("  │  ")
	cashStyle := views.StyleMoneyPos
	if cash < 0 {
		cashStyle = views.StyleMoneyNeg
	}
	marginStyle := views.StyleMoneyPos
	if margin < 0 {
		marginStyle = views.StyleMoneyNeg
	}

	parts := []string{
		brand,
		views.StyleFaint.Render(dateStr),
		views.StyleFaint.Render("Caixa ") + cashStyle.Render(views.FormatMoney(cash)),
		views.StyleFaint.Render("Valor ") + views.StyleText.Render(views.FormatMoney(val)),
	}
	if m.Width >= 118 {
		parts = append(parts,
			views.StyleFaint.Render("Dívida ")+views.StyleRed.Render(views.FormatMoney(debt)),
			views.StyleFaint.Render("Margem ")+marginStyle.Render(fmt.Sprintf("%+.1f%%", margin)),
			views.StyleFaint.Render("Confiança ")+views.StyleText.Render(fmt.Sprintf("%d%%", trust)),
		)
	}
	return views.Fit(" "+strings.Join(parts, sep)+" ", m.Width)
}

func (m Model) renderTabBar() string {
	if m.Width < 72 {
		label := views.TabNames[m.CurrentTab]
		return views.Fit(" "+views.StyleTabInactive.Render("◀")+" "+views.StyleTabActive.Render(" "+label+" ")+" "+views.StyleTabInactive.Render("▶"), m.Width)
	}
	names := views.TabNames
	if m.Width < 128 {
		names = views.TabShortNames
	}
	tabs := make([]string, 0, len(names))
	for i, name := range names {
		if views.Tab(i) == m.CurrentTab {
			tabs = append(tabs, views.StyleTabActive.Render(" "+name+" "))
		} else {
			tabs = append(tabs, views.StyleTabInactive.Render(" "+name+" "))
		}
	}
	return views.Fit(strings.Join(tabs, ""), m.Width)
}

func (m Model) renderScrolledText(raw string, height, offset int) []string {
	if height < 1 {
		height = 1
	}
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	total := len(lines)
	visible := height
	if total > height {
		visible = height - 1
		if visible < 1 {
			visible = 1
		}
	}
	maxOffset := total - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + visible
	if end > total {
		end = total
	}
	out := make([]string, 0, height)
	for _, line := range lines[offset:end] {
		out = append(out, views.Fit(line, m.Width))
	}
	if total > height {
		hint := fmt.Sprintf("▲ %d–%d de %d   Esc fecha   PgUp/PgDn rola", offset+1, end, total)
		out = append(out, views.Fit(" "+views.StyleMuted.Render(hint), m.Width))
	}
	for len(out) < height {
		out = append(out, strings.Repeat(" ", m.Width))
	}
	return out
}

func (m Model) renderScrollableTabContent(height int) []string {
	if height < 1 {
		height = 1
	}
	rawContent := strings.TrimRight(m.renderTabContent(), "\n")
	lines := strings.Split(rawContent, "\n")
	totalLines := len(lines)

	visible := height
	offset := m.ScrollOffsets[m.CurrentTab]
	if totalLines > height {
		visible = height - 1 // reserve one line for the scroll indicator
		if visible < 1 {
			visible = 1
		}
	}
	maxOffset := totalLines - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + visible
	if end > totalLines {
		end = totalLines
	}

	out := make([]string, 0, height)
	for _, line := range lines[offset:end] {
		out = append(out, views.Fit(line, m.Width))
	}
	if totalLines > height {
		hint := fmt.Sprintf("▲ %d–%d de %d   PgUp/PgDn  ↑/↓  roda do mouse", offset+1, end, totalLines)
		out = append(out, views.Fit(" "+views.StyleMuted.Render(hint), m.Width))
	}
	for len(out) < height {
		out = append(out, strings.Repeat(" ", m.Width))
	}
	return out
}

func (m Model) renderTabContent() string {
	if m.App.World == nil {
		return "Inicializando universo simulado..."
	}

	switch m.CurrentTab {
	case views.TabDashboard:
		return views.RenderDashboard(m.App.World, m.App.Calendar, m.Width)
	case views.TabCorporation:
		return views.RenderCorporation(m.App.World, m.SelectedDebtIdx, m.Width)
	case views.TabDivisions:
		return views.RenderDivisions(m.App.World, m.SelectedDivision, m.Width)
	case views.TabRD:
		return views.RenderRD(m.App.World, m.App.Content, m.SelectedTechIdx, m.Width)
	case views.TabMarkets:
		return views.RenderMarkets(m.App.World, m.SelectedMarketCountryIdx, m.SelectedMarketSectorIdx, m.Width)
	case views.TabDynasty:
		return views.RenderDynasty(m.App.World, m.SelectedFamilyIdx, m.Width)
	case views.TabIntel:
		return views.RenderIntel(m.App.World, m.SelectedDossier, m.Width)
	case views.TabPolitics:
		return views.RenderPolitics(m.App.World, m.SelectedTenderIdx, m.SelectedBillIdx, m.Width)
	case views.TabGlobal:
		return views.RenderGlobal(m.App.World, m.Width)
	case views.TabHistory:
		return views.RenderHistory(m.App.World, m.Width)
	}
	return ""
}

func (m Model) renderFooter() []string {
	feedback := " " + views.StyleGold.Bold(true).Render("SISTEMA") + " " + views.StyleText.Render(m.FeedbackMessage)
	if m.FeedbackMessage == "" {
		feedback = " " + views.StyleGold.Bold(true).Render("SISTEMA") + " " + views.StyleMuted.Render("Pronto. Pressione n para avançar uma semana, ? para ajuda.")
	}
	key := func(k, label string) string {
		return views.StyleKey.Render(k) + views.StyleMuted.Render(" "+label)
	}
	hints := []string{
		key("n", "semana"),
		key("N", "mês"),
		key("?", "ajuda"),
		key("s", "salvar"),
		key("q", "sair"),
	}
	if m.Width >= 110 {
		hints = append([]string{key("tab", "abas"), key("l", "carregar")}, hints...)
		context := ""
		switch m.CurrentTab {
		case views.TabDashboard:
			context = key("e", "situações") + "  " + key("J", "carreira") + "  " + key("U", "justiça") + "  " + key("x/X", "contra-rival")
		case views.TabCorporation:
			context = key("V", "conselho") + "  " + key("K", "golpe") + "  " + key("T", "contrato") + "  " + key("Y", "salário") + "  " + key("Z", "segurança") + "  " + key("M", "marca")
		case views.TabDivisions:
			context = key("C", "capex") + "  " + key("P", "preço") + "  " + key("I", "expansão")
		case views.TabRD:
			context = key("↑/↓", "selecionar") + "  " + key("enter", "pesquisar")
		case views.TabMarkets:
			context = key("←/→", "país") + "  " + key("G", "guerra de preço") + "  " + key("B/S", "ações")
		case views.TabDynasty:
			context = key("G", "desvio") + "  " + key("L", "lavar") + "  " + key("V", "suborno") + "  " + key("H", "holding")
		case views.TabIntel:
			context = key("I", "investigar") + "  " + key("R", "rumor") + "  " + key("T", "alvo") + "  " + key("P", "pilar") + "  " + key("O", "operações")
		case views.TabPolitics:
			context = key("B", "licitação") + "  " + key("[ ]", "projeto") + "  " + key("O/P", "apoiar/combater") + "  " + key("C", "doar") + "  " + key("M", "mídia")
		}
		if context != "" {
			hints = append(hints, context)
		}
	}

	lines := []string{views.Fit(feedback, m.Width)}
	if m.LastBreakingNews != "" {
		lines = append(lines, views.Fit(" "+views.StyleGold.Render("◆")+" "+views.StyleMuted.Render(m.LastBreakingNews), m.Width))
	}
	lines = append(lines, views.Fit(" "+strings.Join(hints, "   "), m.Width))
	return lines
}

// availableTechIndices returns content indices of technologies the player has
// not unlocked yet, matching exactly what the R&D view lists as selectable.
func availableTechIndices(a *app.App) []int {
	indices := []int{}
	if a == nil || a.World == nil {
		return indices
	}
	corp := a.World.GetPlayerCorp()
	if corp == nil {
		return indices
	}
	for i, tech := range a.Content.Technologies {
		if !corp.HasUnlockedTech(tech.ID) {
			indices = append(indices, i)
		}
	}
	return indices
}

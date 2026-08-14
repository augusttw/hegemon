package tui

import (
	"fmt"
	"hegemon/internal/app"
	"hegemon/internal/data/save"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/research"
	"hegemon/internal/tui/views"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// UIState tracks which layer or modal is active.
type UIState int

const (
	StateNewGame UIState = iota
	StateInGame
	StateModalEvent
	StateModalLoan
	StateModalInternational
	StateModalIntelOp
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

	// Modal / Menu selection states
	SelectedChoice    int
	SelectedScenario  int
	SelectedDivision  int
	SelectedDebtIdx   int
	SelectedFamilyIdx int
	SelectedTechIdx   int
	SelectedDossier   int
	SelectedSaveIdx   int
	SaveList          []save.SaveMetadata
	SaveFiles         []string

	// Sub-modal states
	LoanBankIdx    int
	LoanAmountIdx  int
	IntlCountryIdx int
	IntlSectorIdx  int
	IntlStepIdx    int // 0 = country, 1 = sector
	IntelTargetIdx int
	IntelOpTypeIdx int
	IntelStepIdx   int // 0 = target, 1 = op type
}

// NewModel creates an initialized TUI model.
func NewModel(application *app.App) Model {
	return Model{
		App:              application,
		State:            StateNewGame,
		CurrentTab:       views.TabDashboard,
		Styles:           DefaultStyles(),
		Width:            100,
		Height:           35,
		FeedbackMessage:  "Bem-vindo ao HEGEMON. Selecione um cenário para fundar seu império.",
		SelectedChoice:   0,
		SelectedScenario: 0,
		SelectedDivision: 0,
		SelectedDebtIdx:  0,
		SelectedTechIdx:  0,
		LoanBankIdx:      0,
		LoanAmountIdx:    1,
		IntlCountryIdx:   0,
		IntlSectorIdx:    0,
		IntelTargetIdx:   0,
		IntelOpTypeIdx:   0,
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
		case StateModalLoan:
			return m.updateModalLoan(key)
		case StateModalInternational:
			return m.updateModalInternational(key)
		case StateModalIntelOp:
			return m.updateModalIntelOp(key)
		case StateSaveMenu:
			return m.updateSaveMenu(key)
		case StateLoadMenu:
			return m.updateLoadMenu(key)
		case StateHelpOverlay:
			m.State = StateInGame
			return m, nil
		default:
			return m.updateInGame(key)
		}
	}

	return m, nil
}

func (m Model) updateNewGame(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.SelectedScenario > 0 {
			m.SelectedScenario--
		}
	case "down", "j":
		if m.SelectedScenario < len(m.App.Content.Scenarios)-1 {
			m.SelectedScenario++
		}
	case "enter":
		sc := m.App.Content.Scenarios[m.SelectedScenario]
		if err := m.App.NewGame(sc.ID, "", "", "country_aethelgard", 424242); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao iniciar campanha: %v", err)
			return m, nil
		}
		m.State = StateInGame
		m.FeedbackMessage = fmt.Sprintf("Império fundado sob o cenário: %s", sc.Title)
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
		if err := m.App.ExecuteCommand(app.ResolveEventCommand{ChoiceIndex: m.SelectedChoice}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao resolver evento: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Decisão estratégica executada: %s", ev.Choices[m.SelectedChoice].Label)
		}
		m.SelectedChoice = 0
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

func (m Model) updateInGame(key string) (tea.Model, tea.Cmd) {
	// Check for active pending event modal
	if m.App.World != nil && m.App.World.PendingEvent != nil {
		m.State = StateModalEvent
		m.SelectedChoice = 0
		return m, nil
	}

	switch key {
	// Quit Game
	case "q":
		return m, tea.Quit

	// Open Help Manual
	case "?":
		m.State = StateHelpOverlay
		return m, nil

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
		if err := m.App.ExecuteCommand(app.AdvanceTurnCommand{Weeks: 1}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao avançar semana: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Semana concluída. Data atual: %s", m.App.Calendar.String())
			m.syncLatestNews()
		}
	case "N":
		if err := m.App.ExecuteCommand(app.AdvanceTurnCommand{Weeks: 4}); err != nil {
			m.FeedbackMessage = fmt.Sprintf("Erro ao avançar mês: %v", err)
		} else {
			m.FeedbackMessage = fmt.Sprintf("Mês de consolidação concluído. Data: %s", m.App.Calendar.String())
			m.syncLatestNews()
		}

	// Contextual Actions per Active Tab
	default:
		m.handleTabAction(key)
	}

	return m, nil
}

func (m *Model) handleTabAction(key string) {
	corp := m.App.World.GetPlayerCorp()
	if corp == nil {
		return
	}

	switch m.CurrentTab {
	case views.TabCorporation:
		switch key {
		case "d", "D":
			m.State = StateModalLoan
		case "f", "F":
			if err := m.App.ExecuteCommand(app.BorrowFamilyLoanCommand{Amount: 25000000}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Mútuo familiar não autorizado: %v", err)
			} else {
				m.FeedbackMessage = "Mútuo familiar de $25M tomado junto ao fundo da dinastia a 2.0%."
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
			if err := m.App.ExecuteCommand(app.BuybackSharesCommand{
				Amount: 10000000,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Recompra não realizada: %v", err)
			} else {
				m.FeedbackMessage = "Recompra de $10M de ações em circulação concluída."
			}
		}

	case views.TabDivisions:
		switch key {
		case "i", "I", "n":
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
				switch div.PricingStrategy {
				case corporation.PricingPremium:
					div.PricingStrategy = corporation.PricingCompetitive
				case corporation.PricingCompetitive:
					div.PricingStrategy = corporation.PricingPredatory
				default:
					div.PricingStrategy = corporation.PricingPremium
				}
				m.FeedbackMessage = fmt.Sprintf("Estratégia de preço da filial ajustada para: %s", div.PricingStrategy)
			}
		case "q", "Q":
			if err := m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedDivision,
				Amount:        10000000,
				Focus:         "Quality",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Investimento falhou: %v", err)
			} else {
				m.FeedbackMessage = "Investimento de $10M em Qualidade aplicado à divisão selecionada."
			}
		case "t", "T":
			if err := m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedDivision,
				Amount:        10000000,
				Focus:         "Tech",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Investimento falhou: %v", err)
			} else {
				m.FeedbackMessage = "Investimento de $10M em Tecnologia fabril aplicado."
			}
		case "m", "M":
			if err := m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedDivision,
				Amount:        10000000,
				Focus:         "Brand",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Investimento falhou: %v", err)
			} else {
				m.FeedbackMessage = "Campanha de marketing e fortalecimento de marca de $10M deflagrada."
			}
		case "e", "E":
			if err := m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedDivision,
				Amount:        10000000,
				Focus:         "Distribution",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Investimento falhou: %v", err)
			} else {
				m.FeedbackMessage = "Expansão de canais de distribuição logística de $10M iniciada."
			}
		}

	case views.TabRD:
		avail := make([]research.Technology, 0)
		for _, tech := range m.App.Content.Technologies {
			if !corp.HasUnlockedTech(tech.ID) {
				avail = append(avail, tech)
			}
		}

		switch key {
		case "up", "k":
			if m.SelectedTechIdx > 0 {
				m.SelectedTechIdx--
			} else if m.ScrollOffsets[m.CurrentTab] > 0 {
				m.ScrollOffsets[m.CurrentTab]--
			}
		case "down", "j":
			if m.SelectedTechIdx < len(avail)-1 {
				m.SelectedTechIdx++
			} else {
				m.ScrollOffsets[m.CurrentTab]++
			}
		case "enter":
			if len(avail) > m.SelectedTechIdx {
				targetTech := avail[m.SelectedTechIdx]
				if err := m.App.ExecuteCommand(app.StartRDProjectCommand{
					TechID: targetTech.ID,
				}); err != nil {
					m.FeedbackMessage = fmt.Sprintf("Pesquisa não iniciada: %v", err)
				} else {
					m.FeedbackMessage = fmt.Sprintf("Laboratórios mobilizados para a pesquisa: %s", targetTech.Name)
				}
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
				fam.Will.PrimaryHeirID = targetHeirID
				m.FeedbackMessage = fmt.Sprintf("Herdeiro %s nomeado como sucessor primário do testamento.", targetHeirID)
			}
		}

	case views.TabIntel:
		agency := m.App.World.GetPlayerIntel()
		switch key {
		case "o", "O":
			m.State = StateModalIntelOp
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
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:       intelligence.OpIndustrialEspionage,
				TargetID:   "corp_aegis_dynamics",
				TargetName: "Aegis Dynamics Group",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Operação cancelada: %v", err)
			} else {
				m.FeedbackMessage = "Missão de Espionagem Industrial deflagrada contra Aegis Dynamics."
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
				agency.WeeklyBudget += 1000000
				m.FeedbackMessage = fmt.Sprintf("Orçamento semanal de inteligência elevado para %s", views.FormatMoney(agency.WeeklyBudget))
			}
		case "-", "_":
			if agency != nil && agency.WeeklyBudget > 500000 {
				agency.WeeklyBudget -= 500000
				m.FeedbackMessage = fmt.Sprintf("Orçamento semanal de inteligência reduzido para %s", views.FormatMoney(agency.WeeklyBudget))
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
			}
		}
		m.State = StateInGame
	case "esc":
		m.State = StateInGame
	}
	return m, nil
}

// View implements tea.Model for Bubble Tea v2.
func (m Model) View() tea.View {
	var v tea.View
	switch m.State {
	case StateNewGame:
		v = tea.NewView(views.RenderNewGame(m.App.Content, m.SelectedScenario, "", "", m.Width))

	case StateModalEvent:
		if m.App.World != nil && m.App.World.PendingEvent != nil {
			v = tea.NewView(views.RenderModalEvent(m.App.World.PendingEvent, m.SelectedChoice, m.Width))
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

	case StateSaveMenu:
		v = tea.NewView(views.RenderSaveLoad(m.SaveList, m.SaveFiles, m.SelectedSaveIdx, true, m.Width))

	case StateLoadMenu:
		v = tea.NewView(views.RenderSaveLoad(m.SaveList, m.SaveFiles, m.SelectedSaveIdx, false, m.Width))

	case StateHelpOverlay:
		v = tea.NewView(views.RenderHelp(m.Width))

	default:
		// Render Main Game Interface
		var b strings.Builder

		// 1. Top Executive Header Bar
		b.WriteString(m.renderHeader())
		b.WriteString("\n")

		// 2. Tab Navigation Bar
		b.WriteString(m.renderTabBar())
		b.WriteString("\n")

		// 3. Tab Content Viewport with Vertical Scrolling
		b.WriteString(m.renderScrollableTabContent())
		b.WriteString("\n")

		// 4. Priority Wire & Footer Status
		b.WriteString(m.renderFooter())

		v = tea.NewView(b.String())
	}

	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) renderHeader() string {
	dateStr := m.App.Calendar.String()

	corp := m.App.World.GetPlayerCorp()
	player := m.App.World.GetPlayer()

	cCash := int64(0)
	cDebt := int64(0)
	cVal := int64(0)
	cMargin := 0.0
	pTrust := 0
	if corp != nil {
		cCash = corp.Cash
		cDebt = corp.TotalDebt
		cVal = corp.Valuation
		if corp.WeeklyRevenue > 0 {
			cMargin = float64(corp.WeeklyNetIncome) / float64(corp.WeeklyRevenue) * 100.0
		}
	}
	if player != nil {
		pTrust = player.PublicTrust
	}

	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	cashRender := greenStyle.Render(views.FormatMoney(cCash))
	if cCash < 0 {
		cashRender = redStyle.Render(views.FormatMoney(cCash))
	}

	return fmt.Sprintf(" %s // %s │ %s: %s │ %s: %s │ %s: %s │ %s: %s │ %s: %d%% ",
		m.Styles.HeaderTitle.Render("HEGEMON"),
		goldStyle.Render(dateStr),
		grayStyle.Render("Caixa"), cashRender,
		grayStyle.Render("Dívida"), redStyle.Render(views.FormatMoney(cDebt)),
		grayStyle.Render("Valuation"), goldStyle.Render(views.FormatMoney(cVal)),
		grayStyle.Render("Margem"), greenStyle.Render(fmt.Sprintf("%+.1f%%", cMargin)),
		grayStyle.Render("Confiança"), pTrust)
}

func (m Model) renderTabBar() string {
	var tabs []string
	for i, name := range views.TabNames {
		if views.Tab(i) == m.CurrentTab {
			tabs = append(tabs, m.Styles.TabActive.Render(name))
		} else {
			tabs = append(tabs, m.Styles.TabInactive.Render(name))
		}
	}
	return " " + strings.Join(tabs, " ")
}

func (m Model) renderScrollableTabContent() string {
	rawContent := m.renderTabContent()
	lines := strings.Split(rawContent, "\n")
	totalLines := len(lines)

	visibleHeight := m.Height - 7
	if visibleHeight < 12 {
		visibleHeight = 12
	}

	offset := m.ScrollOffsets[m.CurrentTab]
	maxOffset := totalLines - visibleHeight
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}

	end := offset + visibleHeight
	if end > totalLines {
		end = totalLines
	}

	slicedLines := lines[offset:end]
	var b strings.Builder
	b.WriteString(strings.Join(slicedLines, "\n"))

	if totalLines > visibleHeight {
		scrollPill := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#FCD34D")).Padding(0, 1)
		b.WriteString("\n " + scrollPill.Render(fmt.Sprintf("▲ Rolagem: Linhas %d–%d de %d (Use Scroll do Mouse ou PgDn/PgUp/j/k) ▼", offset+1, end, totalLines)))
	}

	return b.String()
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
		return views.RenderMarkets(m.App.World, 0, m.Width)
	case views.TabDynasty:
		return views.RenderDynasty(m.App.World, m.SelectedFamilyIdx, m.Width)
	case views.TabIntel:
		return views.RenderIntel(m.App.World, m.SelectedDossier, m.Width)
	case views.TabPolitics:
		return views.RenderPolitics(m.App.World, m.Width)
	case views.TabGlobal:
		return views.RenderGlobal(m.App.World, m.Width)
	case views.TabHistory:
		return views.RenderHistory(m.App.World, m.Width)
	}
	return ""
}

func (m Model) renderFooter() string {
	var b strings.Builder

	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	// Feedback Notification Message
	b.WriteString(fmt.Sprintf(" %s: %s\n",
		goldStyle.Render("SISTEMA"), cyanStyle.Render(m.FeedbackMessage)))

	// Contextual Hotkeys Bar
	var contextHint string
	switch m.CurrentTab {
	case views.TabCorporation:
		contextHint = fmt.Sprintf(" %s %s %s %s", pillStyle.Render("D:Bancos"), pillStyle.Render("F:Mútuo 2%"), pillStyle.Render("R:Amortizar"), pillStyle.Render("B:Recompra"))
	case views.TabDivisions:
		contextHint = fmt.Sprintf(" %s %s %s %s %s", pillStyle.Render("I:Internacional"), pillStyle.Render("P:Preço"), pillStyle.Render("Q:Qualidade"), pillStyle.Render("T:Tech"), pillStyle.Render("M:Marca"))
	case views.TabRD:
		contextHint = fmt.Sprintf(" %s %s", pillStyle.Render("↑/↓:Navegar"), pillStyle.Render("Enter:Pesquisar"))
	case views.TabDynasty:
		contextHint = fmt.Sprintf(" %s %s %s", pillStyle.Render("F:Mútuo 2%"), pillStyle.Render("D:Aportar Trust"), pillStyle.Render("P:Nomear Herdeiro"))
	case views.TabIntel:
		contextHint = fmt.Sprintf(" %s %s %s %s", pillStyle.Render("O:Operações"), pillStyle.Render("E:Espionagem"), pillStyle.Render("A:Varredura"), pillStyle.Render("+/-:Verba"))
	}

	b.WriteString(fmt.Sprintf(" %s  %s  %s  %s  %s  %s%s",
		pillStyle.Render("Tab:Abas"),
		pillStyle.Render("n/Espaço:Semana"),
		pillStyle.Render("N:Mês"),
		pillStyle.Render("s:Salvar"),
		pillStyle.Render("l:Carregar"),
		pillStyle.Render("?:Ajuda"),
		contextHint))

	_ = grayStyle
	return b.String()
}

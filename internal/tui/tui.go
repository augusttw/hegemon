package tui

import (
	"fmt"
	"hegemon/internal/app"
	"hegemon/internal/data/save"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/tui/views"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// UIState tracks active overlay or screen mode.
type UIState int

const (
	StateNewGame UIState = iota
	StateInGame
	StateModalEvent
	StateSaveMenu
	StateLoadMenu
	StateHelpOverlay
)

// Model represents the main Bubble Tea v2 TUI application model.
type Model struct {
	App              *app.App
	Styles           Styles
	CurrentTab       views.Tab
	State            UIState
	SelectedIdx      int
	SelectedTechIdx  int
	SelectedScenario int
	SelectedChoice   int
	SaveList         []save.SaveMetadata
	SaveFiles        []string
	SelectedSaveIdx  int
	Width            int
	Height           int
}

// NewModel creates an initialized TUI model.
func NewModel(a *app.App) Model {
	m := Model{
		App:        a,
		Styles:     DefaultStyles(),
		CurrentTab: views.TabDashboard,
		State:      StateInGame,
		Width:      100,
		Height:     30,
	}

	// If no game is active, start on scenario selector
	if a.World == nil {
		m.State = StateNewGame
	}

	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()

		// Global Exit
		if key == "ctrl+c" {
			return m, tea.Quit
		}

		// State Machine Handling
		switch m.State {
		case StateNewGame:
			return m.handleNewGameKeys(key)
		case StateModalEvent:
			return m.handleModalEventKeys(key)
		case StateSaveMenu:
			return m.handleSaveMenuKeys(key)
		case StateLoadMenu:
			return m.handleLoadMenuKeys(key)
		case StateHelpOverlay:
			if key == "esc" || key == "?" || key == "q" || key == "enter" {
				m.State = StateInGame
			}
			return m, nil
		case StateInGame:
			return m.handleInGameKeys(key)
		}
	}

	return m, nil
}

// handleNewGameKeys routes input in the scenario selector.
func (m Model) handleNewGameKeys(key string) (tea.Model, tea.Cmd) {
	numScenarios := len(m.App.Content.Scenarios)
	switch key {
	case "up", "k":
		if m.SelectedScenario > 0 {
			m.SelectedScenario--
		}
	case "down", "j":
		if m.SelectedScenario < numScenarios-1 {
			m.SelectedScenario++
		}
	case "enter":
		if numScenarios > 0 {
			sc := m.App.Content.Scenarios[m.SelectedScenario]
			seed := uint64(424242)
			_ = m.App.NewGame(sc.ID, "", "", "", seed)
			m.State = StateInGame
			m.CurrentTab = views.TabDashboard
		}
	case "l":
		saves, files, _ := save.ListSaves()
		m.SaveList = saves
		m.SaveFiles = files
		m.SelectedSaveIdx = 0
		m.State = StateLoadMenu
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// handleModalEventKeys routes input when an event choice dialog is open.
func (m Model) handleModalEventKeys(key string) (tea.Model, tea.Cmd) {
	if m.App.World == nil || m.App.World.PendingEvent == nil {
		m.State = StateInGame
		return m, nil
	}

	numChoices := len(m.App.World.PendingEvent.Choices)
	switch key {
	case "up", "k":
		if m.SelectedChoice > 0 {
			m.SelectedChoice--
		}
	case "down", "j":
		if m.SelectedChoice < numChoices-1 {
			m.SelectedChoice++
		}
	case "1", "2", "3", "4":
		idx := int(key[0] - '1')
		if idx >= 0 && idx < numChoices {
			m.SelectedChoice = idx
			_ = m.App.ExecuteCommand(app.SelectEventChoiceCommand{ChoiceIndex: m.SelectedChoice})
			m.State = StateInGame
		}
	case "enter":
		_ = m.App.ExecuteCommand(app.SelectEventChoiceCommand{ChoiceIndex: m.SelectedChoice})
		m.State = StateInGame
	}
	return m, nil
}

// handleSaveMenuKeys routes input in the save menu.
func (m Model) handleSaveMenuKeys(key string) (tea.Model, tea.Cmd) {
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
		fname := "quicksave.json"
		if len(m.SaveFiles) > 0 && m.SelectedSaveIdx < len(m.SaveFiles) {
			fname = m.SaveFiles[m.SelectedSaveIdx]
		}
		_ = m.App.SaveGame(fname)
		m.State = StateInGame
	case "n":
		fname := fmt.Sprintf("save_yr%d_wk%d.json", m.App.Calendar.Year, m.App.Calendar.TotalWeeks)
		_ = m.App.SaveGame(fname)
		m.State = StateInGame
	case "esc", "q":
		m.State = StateInGame
	}
	return m, nil
}

// handleLoadMenuKeys routes input in the load menu.
func (m Model) handleLoadMenuKeys(key string) (tea.Model, tea.Cmd) {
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
		if len(m.SaveFiles) > 0 && m.SelectedSaveIdx < len(m.SaveFiles) {
			fname := m.SaveFiles[m.SelectedSaveIdx]
			if err := m.App.LoadGame(fname); err == nil {
				m.State = StateInGame
				m.CurrentTab = views.TabDashboard
			}
		}
	case "esc", "q":
		if m.App.World != nil {
			m.State = StateInGame
		} else {
			m.State = StateNewGame
		}
	}
	return m, nil
}

// handleInGameKeys handles active strategy gameplay inputs.
func (m Model) handleInGameKeys(key string) (tea.Model, tea.Cmd) {
	// Check if world triggered a pending event
	if m.App.World != nil && m.App.World.PendingEvent != nil {
		m.State = StateModalEvent
		m.SelectedChoice = 0
		return m, nil
	}

	switch key {
	// Tab Navigation
	case "tab":
		m.CurrentTab = (m.CurrentTab + 1) % 10
	case "shift+tab":
		if m.CurrentTab == 0 {
			m.CurrentTab = 9
		} else {
			m.CurrentTab--
		}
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

	// Time Advancement
	case "n", " ":
		_ = m.App.ExecuteCommand(app.AdvanceTurnCommand{Weeks: 1})
		if m.App.World.PendingEvent != nil {
			m.State = StateModalEvent
			m.SelectedChoice = 0
		}
	case "N":
		_ = m.App.ExecuteCommand(app.AdvanceTurnCommand{Weeks: 4})
		if m.App.World.PendingEvent != nil {
			m.State = StateModalEvent
			m.SelectedChoice = 0
		}

	// System Modals
	case "s":
		saves, files, _ := save.ListSaves()
		m.SaveList = saves
		m.SaveFiles = files
		m.SelectedSaveIdx = 0
		m.State = StateSaveMenu
	case "l":
		saves, files, _ := save.ListSaves()
		m.SaveList = saves
		m.SaveFiles = files
		m.SelectedSaveIdx = 0
		m.State = StateLoadMenu
	case "?":
		m.State = StateHelpOverlay
	case "q":
		return m, tea.Quit

	// Up/Down navigation within tab lists
	case "up", "k":
		if m.CurrentTab == views.TabDivisions && m.SelectedIdx > 0 {
			m.SelectedIdx--
		} else if m.CurrentTab == views.TabRD && m.SelectedTechIdx > 0 {
			m.SelectedTechIdx--
		}
	case "down", "j":
		if m.CurrentTab == views.TabDivisions && m.App.World.GetPlayerCorp() != nil {
			if m.SelectedIdx < len(m.App.World.GetPlayerCorp().Divisions)-1 {
				m.SelectedIdx++
			}
		} else if m.CurrentTab == views.TabRD {
			m.SelectedTechIdx++
		}

	// Tab-Specific Actions
	default:
		m.handleTabActions(key)
	}

	return m, nil
}

// handleTabActions executes contextual shortcut actions.
func (m *Model) handleTabActions(key string) {
	corp := m.App.World.GetPlayerCorp()
	if corp == nil {
		return
	}

	switch m.CurrentTab {
	case views.TabCorporation:
		switch key {
		case "d": // Issue loan
			_ = m.App.ExecuteCommand(app.IssueDebtCommand{
				Amount:       50000000,
				InterestRate: 0.048,
				MaturityWks:  208,
			})
		case "r": // Repay debt
			if len(corp.DebtFacilities) > 0 {
				_ = m.App.ExecuteCommand(app.RepayDebtCommand{
					DebtIndex: 0,
					Amount:    25000000,
				})
			}
		case "b": // Share buyback
			if corp.Cash >= 10000000 {
				corp.Cash -= 10000000
				corp.CapTable[m.App.World.PlayerPersonID] += int64(10000000 / corp.SharePrice)
				m.App.LastFeedback = "Executed $10M open market share buyback (+Player Equity Control)."
			}
		}

	case views.TabDivisions:
		switch key {
		case "q": // Quality Capex
			_ = m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedIdx,
				Amount:        10000000,
				Focus:         "Quality",
			})
		case "t": // Tech Capex
			_ = m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedIdx,
				Amount:        10000000,
				Focus:         "Tech",
			})
		case "m": // Brand Capex
			_ = m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedIdx,
				Amount:        10000000,
				Focus:         "Brand",
			})
		case "e": // Distribution Reach
			_ = m.App.ExecuteCommand(app.InvestDivisionCommand{
				DivisionIndex: m.SelectedIdx,
				Amount:        10000000,
				Focus:         "Reach",
			})
		}

	case views.TabRD:
		if key == "enter" {
			// Find available tech at selectedTechIdx
			var availTechIDs []string
			for _, tech := range m.App.Content.Technologies {
				if !corp.HasUnlockedTech(tech.ID) {
					availTechIDs = append(availTechIDs, tech.ID)
				}
			}
			if m.SelectedTechIdx >= 0 && m.SelectedTechIdx < len(availTechIDs) {
				techID := availTechIDs[m.SelectedTechIdx]
				_ = m.App.ExecuteCommand(app.LaunchRDCommand{TechID: techID})
			}
		}

	case views.TabIntel:
		switch key {
		case "e": // Espionage
			_ = m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     intelligence.OpIndustrialEspionage,
				TargetID: "corp_aegis_dynamics",
			})
		case "s": // Regulatory Wire
			_ = m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     intelligence.OpRegulatorySurveillance,
				TargetID: "country_aethelgard",
			})
		case "a": // Counter-Intel Audit
			_ = m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     intelligence.OpCounterIntelAudit,
				TargetID: corp.ID,
			})
		case "+":
			agency := m.App.World.GetPlayerIntel()
			agency.WeeklyBudget += 100000
		case "-":
			agency := m.App.World.GetPlayerIntel()
			if agency.WeeklyBudget > 100000 {
				agency.WeeklyBudget -= 100000
			}
		}

	case views.TabPolitics:
		if key == "l" {
			if corp.Cash >= 25000000 {
				corp.Cash -= 25000000
				corp.GovAccess += 8
				if corp.GovAccess > 100 {
					corp.GovAccess = 100
				}
				m.App.LastFeedback = "Deployed K-Street lobbying counsel ($25M) (+Gov Access)."
			}
		}
	}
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

		// 3. Tab Content Viewport
		b.WriteString(m.renderTabContent())
		b.WriteString("\n")

		// 4. Priority Wire & Footer Status
		b.WriteString(m.renderFooter())

		v = tea.NewView(b.String())
	}

	v.AltScreen = true
	return v
}

func (m Model) renderHeader() string {
	w := m.App.World
	if w == nil {
		return ""
	}
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()

	pName := "Unknown"
	pAge := 0
	if player != nil {
		pName = player.FullName()
		pAge = player.Age
	}

	cTicker := "APEX"
	cVal := "$0B"
	cCash := "$0M"
	if corp != nil {
		cTicker = corp.Ticker
		cVal = views.FormatMoney(corp.Valuation)
		cCash = views.FormatMoney(corp.Cash)
	}

	return fmt.Sprintf("╭─ HEGEMON // %-6s ── %-18s  PROTAGONIST: %-20s (AGE %-2d) ── VAL: %-10s  CASH: %-10s ─╮",
		cTicker, m.App.Calendar.String(), pName, pAge, cVal, cCash)
}

func (m Model) renderTabBar() string {
	var tabs []string
	for i, name := range views.TabNames {
		if views.Tab(i) == m.CurrentTab {
			tabs = append(tabs, m.Styles.TabActive.Render(fmt.Sprintf("[%s]", name)))
		} else {
			tabs = append(tabs, m.Styles.TabInactive.Render(name))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) renderTabContent() string {
	w := m.App.World
	if w == nil {
		return "No world loaded."
	}

	switch m.CurrentTab {
	case views.TabDashboard:
		return views.RenderDashboard(w, m.App.Calendar, m.Width)
	case views.TabCorporation:
		return views.RenderCorporation(w, m.Width)
	case views.TabDivisions:
		return views.RenderDivisions(w, m.SelectedIdx, m.Width)
	case views.TabRD:
		return views.RenderRD(w, m.App.Content, m.SelectedTechIdx, m.Width)
	case views.TabMarkets:
		return views.RenderMarkets(w, m.SelectedIdx, m.Width)
	case views.TabDynasty:
		return views.RenderDynasty(w, m.Width)
	case views.TabIntel:
		return views.RenderIntel(w, m.Width)
	case views.TabPolitics:
		return views.RenderPolitics(w, m.Width)
	case views.TabGlobal:
		return views.RenderGlobal(w, m.Width)
	case views.TabHistory:
		return views.RenderHistory(w, m.Width)
	default:
		return views.RenderDashboard(w, m.App.Calendar, m.Width)
	}
}

func (m Model) renderFooter() string {
	w := m.App.World
	newsStr := "Global financial markets steady."
	if w != nil {
		newsStr = w.Archive.FormatLatestNews()
	}

	feedback := m.App.LastFeedback
	if feedback == "" {
		feedback = "System operational. [n]: Next Week | [N]: Fast Forward Month | [s]: Save | [?]: Help | [q]: Quit"
	}

	return fmt.Sprintf("├─ NEWS WIRE: %-80s ┤\n╰─ %-93s ╯", newsStr, feedback)
}

package tui

import (
	"fmt"
	"hegemon/internal/app"
	"hegemon/internal/data/save"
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

	// Modal / Menu selection state
	SelectedChoice   int
	SelectedScenario int
	SelectedDivision int
	SelectedTechIdx  int
	SelectedSaveIdx  int
	SaveList         []save.SaveMetadata
	SaveFiles        []string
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
		SelectedTechIdx:  0,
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

	// Tab Navigation
	case "tab":
		m.CurrentTab = (m.CurrentTab + 1) % 10
	case "shift+tab":
		m.CurrentTab = (m.CurrentTab + 9) % 10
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
			// Issue $50M Debt Line
			if err := m.App.ExecuteCommand(app.IssueDebtCommand{
				Amount:       50000000,
				InterestRate: 0.052,
				MaturityWks:  156,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Emissão de dívida rejeitada: %v", err)
			} else {
				m.FeedbackMessage = "Linha de crédito de $50M subscrita com sucesso."
			}
		case "r", "R":
			// Repay $25M Debt
			if err := m.App.ExecuteCommand(app.RepayDebtCommand{
				DebtIndex: 0,
				Amount:    25000000,
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Amortização não autorizada: %v", err)
			} else {
				m.FeedbackMessage = "Amortização de $25M de dívida executada."
			}
		case "b", "B":
			// Buyback $10M Shares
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
		case "up", "k":
			if m.SelectedDivision > 0 {
				m.SelectedDivision--
			}
		case "down", "j":
			if m.SelectedDivision < len(corp.Divisions)-1 {
				m.SelectedDivision++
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
			}
		case "down", "j":
			if m.SelectedTechIdx < len(avail)-1 {
				m.SelectedTechIdx++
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

	case views.TabIntel:
		agency := m.App.World.GetPlayerIntel()
		switch key {
		case "e", "E":
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     "Espionagem Industrial",
				TargetID: "corp_aegis_dynamics",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Operação cancelada: %v", err)
			} else {
				m.FeedbackMessage = "Missão de Espionagem Industrial deflagrada."
			}
		case "s", "S":
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     "Vigilância Regulatória",
				TargetID: "country_aethelgard",
			}); err != nil {
				m.FeedbackMessage = fmt.Sprintf("Operação cancelada: %v", err)
			} else {
				m.FeedbackMessage = "Vigilância nos gabinetes ministeriais ativada."
			}
		case "a", "A":
			if err := m.App.ExecuteCommand(app.LaunchIntelOpCommand{
				Type:     "Varredura de Contrainteligência",
				TargetID: corp.ID,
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

func (m Model) renderTabContent() string {
	if m.App.World == nil {
		return "Inicializando universo simulado..."
	}

	switch m.CurrentTab {
	case views.TabDashboard:
		return views.RenderDashboard(m.App.World, m.App.Calendar, m.Width)
	case views.TabCorporation:
		return views.RenderCorporation(m.App.World, m.Width)
	case views.TabDivisions:
		return views.RenderDivisions(m.App.World, m.SelectedDivision, m.Width)
	case views.TabRD:
		return views.RenderRD(m.App.World, m.App.Content, m.SelectedTechIdx, m.Width)
	case views.TabMarkets:
		return views.RenderMarkets(m.App.World, 0, m.Width)
	case views.TabDynasty:
		return views.RenderDynasty(m.App.World, m.Width)
	case views.TabIntel:
		return views.RenderIntel(m.App.World, m.Width)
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
		contextHint = fmt.Sprintf(" %s %s %s", pillStyle.Render("D:Empréstimo"), pillStyle.Render("R:Amortizar"), pillStyle.Render("B:Recompra"))
	case views.TabDivisions:
		contextHint = fmt.Sprintf(" %s %s %s %s %s", pillStyle.Render("↑/↓:Navegar"), pillStyle.Render("Q:Qualidade"), pillStyle.Render("T:Tech"), pillStyle.Render("M:Marca"), pillStyle.Render("E:Alcance"))
	case views.TabRD:
		contextHint = fmt.Sprintf(" %s %s", pillStyle.Render("↑/↓:Navegar"), pillStyle.Render("Enter:Pesquisar"))
	case views.TabIntel:
		contextHint = fmt.Sprintf(" %s %s %s %s", pillStyle.Render("E:Espionagem"), pillStyle.Render("S:Vigilância"), pillStyle.Render("A:Varredura"), pillStyle.Render("+/-:Verba"))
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

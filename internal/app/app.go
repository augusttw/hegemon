package app

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/data/save"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/politics"
	"hegemon/internal/rng"
	"hegemon/internal/sim"
)

// App manages active gameplay session state and simulation orchestration.
type App struct {
	World           *domain.World
	Calendar        calendar.Date
	PRNG            *rng.PRNG
	Content         *data.ContentBundle
	CurrentScenario string
	LastFeedback    string
	IsRunning       bool
}

// NewApp initializes application with loaded static content.
func NewApp() (*App, error) {
	bundle, err := data.LoadAllContent()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize content bundle: %w", err)
	}

	return &App{
		Content:   bundle,
		IsRunning: true,
	}, nil
}

// NewGame bootstraps a new universe using chosen scenario and character parameters.
func (a *App) NewGame(scenarioID, playerName, corpName, countryID string, seed uint64) error {
	a.PRNG = rng.New(seed)
	w, cal, err := sim.GenerateWorld(a.Content, a.PRNG, scenarioID, playerName, corpName, countryID)
	if err != nil {
		return fmt.Errorf("failed to bootstrap new game: %w", err)
	}

	a.World = w
	a.Calendar = cal
	a.CurrentScenario = scenarioID
	a.LastFeedback = fmt.Sprintf("Welcome to Hegemon, %s. Command your empire.", w.GetPlayer().FullName())
	return nil
}

// LoadGame restores a saved game session from disk.
func (a *App) LoadGame(filename string) error {
	w, cal, prng, meta, err := save.LoadGame(filename)
	if err != nil {
		return fmt.Errorf("failed to load save %s: %w", filename, err)
	}

	a.World = w
	a.Calendar = cal
	a.PRNG = prng
	sim.InitializeCapitalMarkets(w, &cal, prng)
	sim.InitializeMediaLandscape(w, prng)
	sim.InitializeSupplyChains(w, a.Content, prng)
	sim.InitializeExecutiveMarket(w, &cal, a.Content, prng)
	sim.InitializePlayerGuidance(w)
	if w.Campaign == nil {
		for i := range a.Content.Scenarios {
			scenario := &a.Content.Scenarios[i]
			if scenario.ID == w.ScenarioID {
				w.Campaign = campaign.New(scenario.ID, scenario.Title, scenario.Difficulty, scenario.StartingDebt, scenario.Objectives)
				sim.EvaluateCampaign(w, &cal, false)
				break
			}
		}
	}
	if w.GovTenders == nil {
		w.GovTenders = make([]politics.GovTender, 0)
		sim.SeedInitialGovernmentTenders(w, &cal, prng, a.Content)
	}
	if meta != nil {
		a.CurrentScenario = meta.ScenarioTitle
	}
	a.ensureStartupAssets()
	a.LastFeedback = fmt.Sprintf("Game restored: %s (%s)", filename, cal.ShortString())
	return nil
}

// SaveGame writes current game session to disk.
func (a *App) SaveGame(filename string) error {
	if a.World == nil {
		return fmt.Errorf("no active game session to save")
	}

	scenarioTitle := a.CurrentScenario
	if scenarioTitle == "" {
		scenarioTitle = "Sandbox"
	}

	if err := save.SaveGame(filename, a.World, a.Calendar, a.PRNG, scenarioTitle); err != nil {
		return fmt.Errorf("failed to save game: %w", err)
	}

	a.LastFeedback = fmt.Sprintf("Game saved successfully to %s", filename)
	return nil
}

// StepWeek advances world simulation by 1 week.
func (a *App) StepWeek() error {
	if a.World == nil {
		return fmt.Errorf("no active game session")
	}

	if err := sim.Step(a.World, &a.Calendar, a.PRNG, a.Content); err != nil {
		return err
	}
	a.ensureStartupAssets()

	a.LastFeedback = fmt.Sprintf("Week %d completed (%s).", a.Calendar.TotalWeeks, a.Calendar.ShortString())
	return nil
}

// StepMonth advances world simulation by 4 weeks.
func (a *App) StepMonth() error {
	for i := 0; i < 4; i++ {
		if a.World.PendingEvent != nil && i > 0 {
			break
		}
		if err := a.StepWeek(); err != nil {
			return err
		}
	}
	return nil
}

// ExecuteCommand executes a player action and records feedback.
func (a *App) ExecuteCommand(cmd Command) error {
	if err := cmd.Execute(a); err != nil {
		a.LastFeedback = fmt.Sprintf("Error: %v", err)
		return err
	}
	// Player actions can satisfy a mandate immediately (IPO, expansion, debt
	// repayment, acquisition). Refresh snapshots without advancing weekly streaks.
	sim.EvaluateCampaign(a.World, &a.Calendar, false)
	return nil
}

package tui_test

import (
	"hegemon/internal/app"
	"hegemon/internal/tui"
	"hegemon/internal/tui/views"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTUI_ModelInitAndView(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	if err := application.NewGame("scenario_sandbox", "Julian Vance", "Apex Global", "country_aethelgard", 999111); err != nil {
		t.Fatalf("failed to start new game: %v", err)
	}

	model := tui.NewModel(application)
	if model.CurrentTab != views.TabDashboard {
		t.Errorf("expected TabDashboard, got %v", model.CurrentTab)
	}

	// Render view
	view := model.View()
	if len(view.Content) == 0 {
		t.Fatalf("rendered view content is empty")
	}

	// Check tabs render
	for tab := views.TabDashboard; tab <= views.TabHistory; tab++ {
		model.CurrentTab = tab
		v := model.View()
		if len(v.Content) == 0 {
			t.Fatalf("rendered tab %d view content is empty", tab)
		}
	}
}

func TestTUI_NarrowTerminalNeverOverflows(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}
	if err := application.NewGame("scenario_aerospace_hegemon", "Mara Voss", "Astra Voss", "country_aethelgard", 8811); err != nil {
		t.Fatalf("failed to start game: %v", err)
	}
	model := tui.NewModel(application)
	model.Width, model.Height = 60, 28

	assertWidth := func(label string, content string) {
		t.Helper()
		for lineNo, line := range strings.Split(content, "\n") {
			if got := ansi.StringWidth(line); got > model.Width {
				t.Fatalf("%s line %d width=%d exceeds %d: %q", label, lineNo+1, got, model.Width, line)
			}
		}
	}
	assertWidth("new game", model.View().Content)

	model.State = tui.StateInGame
	for tab := views.TabDashboard; tab <= views.TabHistory; tab++ {
		model.CurrentTab = tab
		assertWidth(views.TabNames[tab], model.View().Content)
	}
}

func TestTUI_NewGameRequiresScenarioAndCharacterSelection(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}
	model := tui.NewModel(application)
	model.SelectedScenario = 1

	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	model = updated.(tui.Model)
	if model.State != tui.StateNewGame || model.NewGameStep != 1 {
		t.Fatalf("enter on scenario should open identity step, state=%v step=%d", model.State, model.NewGameStep)
	}
	if application.World != nil {
		t.Fatal("world was created before choosing a character")
	}

	model.SelectedCharacter = 2
	updated, _ = model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	model = updated.(tui.Model)
	if model.State != tui.StateInGame {
		t.Fatalf("enter on character should start game, state=%v", model.State)
	}
	if application.World == nil {
		t.Fatal("world was not created")
	}
	character := views.CharacterPresets[2]
	if got := application.World.GetPlayer().FullName(); got != character.Name {
		t.Errorf("player name = %q, want %q", got, character.Name)
	}
	if got := application.World.GetPlayerCorp().Name; got != character.CorpName {
		t.Errorf("corporation name = %q, want %q", got, character.CorpName)
	}
	if got := application.World.GetPlayerCorp().CountryID; got != character.CountryID {
		t.Errorf("corporation country = %q, want %q", got, character.CountryID)
	}
}

func TestTUI_TitleScreenCanOpenLoadMenu(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}
	model := tui.NewModel(application)
	if model.State != tui.StateNewGame {
		t.Fatalf("initial state should be StateNewGame, got %v", model.State)
	}

	// Pressing 'l' on title screen should transition to StateLoadMenu
	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Text: "l"}))
	model = updated.(tui.Model)
	if model.State != tui.StateLoadMenu {
		t.Fatalf("pressing 'l' should open StateLoadMenu, got state: %v", model.State)
	}

	// Pressing 'esc' with no active world should return safely to StateNewGame
	updated, _ = model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))
	model = updated.(tui.Model)
	if model.State != tui.StateNewGame {
		t.Fatalf("pressing 'esc' on empty load menu should return to StateNewGame, got state: %v", model.State)
	}
}

package tui_test

import (
	"hegemon/internal/app"
	"hegemon/internal/tui"
	"hegemon/internal/tui/views"
	"testing"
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

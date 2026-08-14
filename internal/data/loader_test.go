package data_test

import (
	"hegemon/internal/data"
	"testing"
)

func TestLoadAllContent(t *testing.T) {
	bundle, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("failed to load content bundle: %v", err)
	}

	if len(bundle.Countries) < 5 {
		t.Errorf("expected >= 5 countries, got %d", len(bundle.Countries))
	}
	if len(bundle.Sectors) < 10 {
		t.Errorf("expected >= 10 sectors, got %d", len(bundle.Sectors))
	}
	if len(bundle.Technologies) < 10 {
		t.Errorf("expected >= 10 technologies, got %d", len(bundle.Technologies))
	}
	if len(bundle.StartingCorps) < 5 {
		t.Errorf("expected >= 5 starting corps, got %d", len(bundle.StartingCorps))
	}
	if len(bundle.Laws) < 5 {
		t.Errorf("expected >= 5 laws, got %d", len(bundle.Laws))
	}
	if len(bundle.Scenarios) < 4 {
		t.Errorf("expected >= 4 scenarios, got %d", len(bundle.Scenarios))
	}
	if len(bundle.Events) < 10 {
		t.Errorf("expected >= 10 events, got %d", len(bundle.Events))
	}
	if len(bundle.CultureNames) < 5 {
		t.Errorf("expected >= 5 culture name sets, got %d", len(bundle.CultureNames))
	}
}

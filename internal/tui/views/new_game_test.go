package views

import (
	"hegemon/internal/data"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderNewGameIsReadableAtCommonTerminalWidths(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}

	for _, width := range []int{40, 52, 80, 100, 132} {
		for step := 0; step <= 1; step++ {
			view := RenderNewGame(content, 1, 2, step, width, 30)
			for lineNo, line := range strings.Split(view, "\n") {
				if got := ansi.StringWidth(line); got > width {
					t.Fatalf("width=%d step=%d line=%d rendered=%d: %q", width, step, lineNo+1, got, line)
				}
			}
			if strings.Contains(view, "starting_sector") || strings.Contains(view, "player_role") {
				t.Fatalf("width=%d step=%d exposed internal identifiers", width, step)
			}
		}
	}
}

func TestRenderNewGameShowsBothOnboardingSteps(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}

	scenarioView := ansi.Strip(RenderNewGame(content, 1, 0, 0, 80, 30))
	for _, expected := range []string{
		"ESCOLHA O CENÁRIO",
		"A Startup de Garagem",
		"Sobreviver 3 Anos sem Insolvência",
		"ENTER escolher cenário",
	} {
		if !strings.Contains(scenarioView, expected) {
			t.Errorf("scenario view does not contain %q", expected)
		}
	}

	characterView := ansi.Strip(RenderNewGame(content, 1, 2, 1, 80, 30))
	for _, expected := range []string{
		"ESCOLHA QUEM VOCÊ SERÁ",
		"Caio Mercer",
		"Mercer Laboratories",
		"Comunidade de Seraphis",
		"ENTER iniciar campanha",
	} {
		if !strings.Contains(characterView, expected) {
			t.Errorf("character view does not contain %q", expected)
		}
	}
}

func TestCharacterPresetsReferencePlayableCountries(t *testing.T) {
	content, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	countries := make(map[string]string, len(content.Countries))
	for _, country := range content.Countries {
		countries[country.ID] = country.Name
	}

	for _, character := range CharacterPresets {
		countryName, ok := countries[character.CountryID]
		if !ok {
			t.Errorf("%s references missing country %q", character.Name, character.CountryID)
		}
		if countryName != character.CountryName {
			t.Errorf("%s country name = %q, content has %q", character.Name, character.CountryName, countryName)
		}
		if character.Name == "" || character.CorpName == "" {
			t.Errorf("incomplete character preset: %+v", character)
		}
	}
}

package views

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"hegemon/internal/app"
	"hegemon/internal/domain/justice"
)

func TestMainViewsFitTerminalWidth(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 424242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	w := application.World
	cal := application.Calendar

	renderers := map[string]func(int) string{
		"dashboard":   func(width int) string { return RenderDashboard(w, cal, width) },
		"corporation": func(width int) string { return RenderCorporation(w, 0, width) },
		"divisions":   func(width int) string { return RenderDivisions(w, 0, width) },
		"rd":          func(width int) string { return RenderRD(w, application.Content, 0, width) },
		"markets":     func(width int) string { return RenderMarkets(w, 0, 0, width) },
		"dynasty":     func(width int) string { return RenderDynasty(w, 0, width) },
		"intel":       func(width int) string { return RenderIntel(w, 0, width) },
		"politics":    func(width int) string { return RenderPolitics(w, 0, 0, width) },
		"global":      func(width int) string { return RenderGlobal(w, width) },
		"history":     func(width int) string { return RenderHistory(w, width) },
		"help":        func(width int) string { return RenderHelp(width) },
		"diversion":   func(width int) string { return RenderModalDiversion(w, 2, false, width) },
		"career": func(width int) string {
			return RenderModalCareer(w, []CareerItem{
				{Kind: "resign", Title: "Renunciar ao cargo de CEO", Detail: "Mantém ações e assento no conselho.", Eligibility: "controle majoritário"},
				{Kind: "corp", Title: "Aegis Dynamics Group", Detail: "$450B · você detém 0% · setor defesa", Eligibility: "voto do conselho ($3M de campanha)"},
				{Kind: "found", Title: "Fundar nova empresa", Detail: "Capital $25M + $2M · setor IA", Eligibility: "patrimônio suficiente"},
			}, 1, "ai", width)
		},
		"contract":       func(width int) string { return RenderModalContract(w, 0, 0, 0, 0, 1, 1, false, width) },
		"contract_terms": func(width int) string { return RenderModalContract(w, 3, 0, 0, 0, 4, 3, true, width) },
		"justice": func(width int) string {
			if w.CriminalCase == nil {
				return RenderModalJustice(w, 0, width)
			}
			return RenderModalJustice(w, 0, width)
		},
	}

	for name, render := range renderers {
		for _, width := range []int{80, 120, 160} {
			view := render(width)
			for lineNo, line := range strings.Split(view, "\n") {
				if got := ansi.StringWidth(line); got > width {
					t.Fatalf("%s width=%d line=%d rendered=%d: %q", name, width, lineNo+1, got, line)
				}
			}
		}
	}
}

func TestFitFrameProducesExactDimensions(t *testing.T) {
	frame := FitFrame("curto\numa linha bem mais longa do que o espaço disponível", 20, 5)
	lines := strings.Split(frame, "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d", len(lines))
	}
	for i, line := range lines {
		if got := ansi.StringWidth(line); got != 20 {
			t.Fatalf("line %d width=%d, want 20: %q", i, got, line)
		}
	}
}

func TestFitHandlesAccentsAndWideGlyphs(t *testing.T) {
	cases := []string{"Ação & Coração", "◆ Visão estratégica", "🏛 Política", "Æther — 100%"}
	for _, value := range cases {
		for width := 1; width <= 20; width++ {
			if got := ansi.StringWidth(Fit(value, width)); got != width {
				t.Fatalf("Fit(%q, %d) width=%d", value, width, got)
			}
		}
	}
}

func TestJusticeModalFits(t *testing.T) {
	application, err := app.NewApp()
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	if err := application.NewGame("scenario_sandbox", "Helena Voss", "Voss Strategic", "country_aethelgard", 4242); err != nil {
		t.Fatalf("new game: %v", err)
	}
	w := application.World
	w.CriminalCase = &justice.CriminalCase{
		ID: "fit_case", Charge: "Desvio de caixa, fraude contábil e obstrução de justiça",
		Stage: justice.StageTrial, Evidence: 72, DefenseQuality: 34, Fine: 12_000_000,
	}
	for _, width := range []int{80, 120, 160} {
		view := RenderModalJustice(w, 0, width)
		for _, line := range strings.Split(view, "\n") {
			if got := ansi.StringWidth(line); got > width {
				t.Errorf("justice modal overflows at %d: %d > %d (%q)", width, got, width, line)
			}
		}
	}
}

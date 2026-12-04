package views

import (
	"fmt"
	"hegemon/internal/data"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// CharacterPreset is a playable identity offered by the campaign onboarding.
// The scenario still determines age and starting resources; the identity
// determines the protagonist, corporation name and country of origin.
type CharacterPreset struct {
	Name        string
	CorpName    string
	CountryID   string
	CountryName string
	Background  string
	Specialty   string
	Motto       string
}

// CharacterPresets deliberately cover every playable country and a range of
// strategic fantasies. They are presentation presets, not hidden stat bonuses.
var CharacterPresets = []CharacterPreset{
	{
		Name:        "Helena Voss",
		CorpName:    "Voss Strategic",
		CountryID:   "country_aethelgard",
		CountryName: "União de Aethelgard",
		Background:  "Arquiteta de políticas industriais que trocou o gabinete pelo conselho de administração.",
		Specialty:   "Estado, finanças e coalizões",
		Motto:       "Instituições também são infraestrutura.",
	},
	{
		Name:        "Amara Okafor",
		CorpName:    "Meridian Holdings",
		CountryID:   "country_vandoria",
		CountryName: "República de Vandoria",
		Background:  "Reestruturadora de empresas conhecida por recuperar operações que o mercado já havia condenado.",
		Specialty:   "Operações, aquisições e escala",
		Motto:       "Caixa compra tempo; execução compra o futuro.",
	},
	{
		Name:        "Caio Mercer",
		CorpName:    "Mercer Laboratories",
		CountryID:   "country_seraphis",
		CountryName: "Comunidade de Seraphis",
		Background:  "Cientista-empreendedor financiado por capital paciente e uma rede discreta de investidores.",
		Specialty:   "Tecnologia, patentes e capital",
		Motto:       "A vantagem real é difícil de copiar.",
	},
	{
		Name:        "Mira Volkov",
		CorpName:    "Kestrel Industries",
		CountryID:   "country_kalyx",
		CountryName: "Federação Kalyxiana",
		Background:  "Engenheira industrial formada entre minas, ferrovias e cadeias produtivas de escala continental.",
		Specialty:   "Indústria, logística e recursos",
		Motto:       "Quem controla o fluxo controla o preço.",
	},
	{
		Name:        "Soren Nygaard",
		CorpName:    "Aurora Systems",
		CountryID:   "country_nordmark",
		CountryName: "Aliança de Nordmark",
		Background:  "Fundador de tecnologia climática que vê energia e órbita como partes do mesmo sistema.",
		Specialty:   "Energia limpa e aeroespacial",
		Motto:       "Longo prazo é uma vantagem competitiva.",
	},
	{
		Name:        "Layla Al-Rashid",
		CorpName:    "Oryx Meridian Group",
		CountryID:   "country_oryx",
		CountryName: "Liga Oryxiana",
		Background:  "Negociadora de fundos soberanos que aprendeu a converter recursos escassos em influência global.",
		Specialty:   "Recursos, diplomacia e soberania",
		Motto:       "Toda dependência é uma mesa de negociação.",
	},
}

// RenderNewGame renders a responsive two-step campaign onboarding.
func RenderNewGame(content *data.ContentBundle, scenarioIdx, characterIdx, step, width, height int) string {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	if content == nil || len(content.Scenarios) == 0 {
		return "HEGEMON\nNenhum cenário disponível."
	}

	scenarioIdx = boundedIndex(scenarioIdx, len(content.Scenarios))
	characterIdx = boundedIndex(characterIdx, len(CharacterPresets))
	if step != 1 {
		step = 0
	}

	margin := 2
	if width < 46 {
		margin = 1
	}
	pageWidth := width - margin*2
	if pageWidth < 20 {
		pageWidth = 20
	}

	header := renderOnboardingHeader(step, pageWidth, height)
	var body string
	if step == 0 {
		body = renderScenarioStep(content, scenarioIdx, pageWidth, height)
	} else {
		body = renderCharacterStep(content.Scenarios[scenarioIdx], characterIdx, pageWidth, height)
	}

	footer := renderOnboardingFooter(step, pageWidth)
	page := strings.Join([]string{header, body, footer}, "\n\n")
	return lipgloss.NewStyle().MarginLeft(margin).Render(page)
}

func renderOnboardingHeader(step, width, height int) string {
	brand := lipgloss.NewStyle().Bold(true).Foreground(ColorCyan).Render("H E G E M O N")
	tagline := StyleSlate.Render("DINASTIA  •  CAPITAL  •  ESTADO")

	scenarioPill := StylePillDark.Render("1  CENÁRIO")
	identityPill := StylePillDark.Render("2  IDENTIDADE")
	if step == 0 {
		scenarioPill = StylePillActive.Render("1  CENÁRIO")
	} else {
		identityPill = StylePillActive.Render("2  IDENTIDADE")
	}
	progress := scenarioPill + StyleSlate.Render("  ──  ") + identityPill

	if height < 27 {
		return brand + "  " + progress
	}
	if width < 58 {
		return brand + "\n" + tagline + "\n\n" + progress
	}
	return brand + "   " + tagline + "\n\n" + progress
}

func renderScenarioStep(content *data.ContentBundle, selected, width, height int) string {
	if width < 92 {
		list := renderCompactScenarioSelector(content, selected, width)
		detail := renderScenarioDetail(content, content.Scenarios[selected], width, true)
		return list + "\n" + detail
	}

	listWidth := 36
	detailWidth := width - listWidth - 2
	list := renderScenarioList(content, selected, listWidth, height)
	detail := renderScenarioDetail(content, content.Scenarios[selected], detailWidth, false)
	return lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", detail)
}

func renderCharacterStep(scenario data.ScenarioDefinition, selected, width, height int) string {
	if width < 92 {
		list := renderCompactCharacterSelector(selected, width)
		detail := renderCharacterDetail(scenario, CharacterPresets[selected], width, true)
		return list + "\n" + detail
	}

	listWidth := 36
	detailWidth := width - listWidth - 2
	list := renderCharacterList(selected, listWidth, height)
	detail := renderCharacterDetail(scenario, CharacterPresets[selected], detailWidth, false)
	return lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", detail)
}

func renderCompactScenarioSelector(content *data.ContentBundle, selected, width int) string {
	contentWidth := maxInt(12, width-8)
	counter := StyleSlate.Render(fmt.Sprintf("%d/%d", selected+1, len(content.Scenarios)))
	title := ansi.Truncate(content.Scenarios[selected].Title, contentWidth, "…")
	return StyleTitle.Render("ESCOLHA O CENÁRIO") + "  " + counter + "\n" +
		StyleCyan.Render("‹  ") + StyleGold.Render(title) + StyleCyan.Render("  ›")
}

func renderCompactCharacterSelector(selected, width int) string {
	contentWidth := maxInt(12, width-8)
	counter := StyleSlate.Render(fmt.Sprintf("%d/%d", selected+1, len(CharacterPresets)))
	name := ansi.Truncate(CharacterPresets[selected].Name, contentWidth, "…")
	return StyleTitle.Render("ESCOLHA QUEM VOCÊ SERÁ") + "  " + counter + "\n" +
		StyleCyan.Render("‹  ") + StyleGold.Render(name) + StyleCyan.Render("  ›")
}

func renderScenarioList(content *data.ContentBundle, selected, width, height int) string {
	contentWidth := panelContentWidth(width)
	maxVisible := len(content.Scenarios)
	if width < 92 {
		maxVisible = 3
		if height >= 34 {
			maxVisible = 5
		}
	}
	start, end := visibleRange(len(content.Scenarios), selected, maxVisible)

	lines := []string{StyleTitle.Render("ESCOLHA O CENÁRIO")}
	if start > 0 {
		lines = append(lines, StyleSlate.Render("  ↑ mais cenários"))
	}
	for i := start; i < end; i++ {
		prefix := "  "
		style := StyleSlate
		if i == selected {
			prefix = "◆ "
			style = StyleGold
		}
		title := ansi.Truncate(content.Scenarios[i].Title, maxInt(8, contentWidth-3), "…")
		lines = append(lines, style.Render(prefix+title))
	}
	if end < len(content.Scenarios) {
		lines = append(lines, StyleSlate.Render("  ↓ mais cenários"))
	}
	return renderOnboardingPanel(strings.Join(lines, "\n"), width, true)
}

func renderCharacterList(selected, width, height int) string {
	contentWidth := panelContentWidth(width)
	maxVisible := len(CharacterPresets)
	if width < 92 {
		maxVisible = 3
		if height >= 34 {
			maxVisible = 5
		}
	}
	start, end := visibleRange(len(CharacterPresets), selected, maxVisible)

	lines := []string{StyleTitle.Render("ESCOLHA QUEM VOCÊ SERÁ")}
	if start > 0 {
		lines = append(lines, StyleSlate.Render("  ↑ mais perfis"))
	}
	for i := start; i < end; i++ {
		prefix := "  "
		style := StyleSlate
		if i == selected {
			prefix = "◆ "
			style = StyleGold
		}
		name := ansi.Truncate(CharacterPresets[i].Name, maxInt(8, contentWidth-3), "…")
		lines = append(lines, style.Render(prefix+name))
	}
	if end < len(CharacterPresets) {
		lines = append(lines, StyleSlate.Render("  ↓ mais perfis"))
	}
	return renderOnboardingPanel(strings.Join(lines, "\n"), width, true)
}

func renderScenarioDetail(content *data.ContentBundle, scenario data.ScenarioDefinition, width int, compact bool) string {
	contentWidth := panelContentWidth(width)
	difficulty := renderDifficultyBadge(scenario.Difficulty)
	title := StyleGold.Render(scenario.Title) + "  " + difficulty
	description := StyleSlate.Render(wrapText(scenario.Description, contentWidth))

	financials := StyleGreen.Render(FormatMoney(scenario.StartingCash)) + " caixa" +
		StyleSlate.Render("  •  ") + StyleGold.Render(FormatMoney(scenario.InitialCorpValuation)) + " valuation" +
		StyleSlate.Render("  •  ") + fmt.Sprintf("%d anos", scenario.CharacterAge)
	context := "Setor: " + StyleCyan.Render(sectorName(content, scenario.StartingSectorID)) +
		StyleSlate.Render("  •  ") + "Papel: " + StylePurple.Render(roleName(scenario.PlayerRole))

	lines := []string{title, description, financials, context}
	if !compact {
		lines = append(lines, "")
	}
	lines = append(lines, StyleTitle.Render("MANDATO DA CAMPANHA"))
	for _, objective := range scenario.Objectives {
		lines = append(lines, "◆ "+wrapWithIndent(objective.Title, maxInt(8, contentWidth-2), "  "))
	}
	return renderOnboardingPanel(strings.Join(lines, "\n"), width, false)
}

func renderCharacterDetail(scenario data.ScenarioDefinition, character CharacterPreset, width int, compact bool) string {
	contentWidth := panelContentWidth(width)
	if compact {
		lines := []string{
			StyleGold.Render(character.Name) + StyleSlate.Render("  •  ") + StyleCyan.Render(character.CorpName),
			StyleTitle.Render("Origem: ") + StyleSlate.Render(wrapText(character.CountryName, maxInt(8, contentWidth-8))),
			StyleSlate.Render(wrapText(character.Background, contentWidth)),
			StyleTitle.Render("Especialidade: ") + StylePurple.Render(wrapText(character.Specialty, maxInt(8, contentWidth-14))),
			StyleSlate.Render("“" + wrapText(character.Motto, maxInt(8, contentWidth-2)) + "”"),
			StylePillGreen.Render(fmt.Sprintf("CAMPANHA EM %d", scenario.Year)) + "  " +
				StyleSlate.Render(fmt.Sprintf("%d anos no início", scenario.CharacterAge)),
		}
		return renderOnboardingPanel(strings.Join(lines, "\n"), width, false)
	}
	lines := []string{
		StyleGold.Render(character.Name),
		StyleCyan.Render(character.CorpName),
		"",
		StyleTitle.Render("ORIGEM"),
		StyleSlate.Render(wrapText(character.CountryName, contentWidth)),
		"",
		StyleTitle.Render("TRAJETÓRIA"),
		StyleSlate.Render(wrapText(character.Background, contentWidth)),
		"",
		StyleTitle.Render("VOCÊ TRAZ À MESA"),
		StylePurple.Render(wrapText(character.Specialty, contentWidth)),
		"",
		StyleSlate.Render("“" + wrapText(character.Motto, maxInt(8, contentWidth-2)) + "”"),
		"",
		StylePillGreen.Render(fmt.Sprintf("CAMPANHA EM %d", scenario.Year)) + "  " +
			StyleSlate.Render(fmt.Sprintf("%d anos no início", scenario.CharacterAge)),
	}
	return renderOnboardingPanel(strings.Join(lines, "\n"), width, false)
}

func renderOnboardingFooter(step, width int) string {
	var controls string
	if step == 0 {
		controls = "↑/↓ navegar   ENTER escolher cenário   L carregar savegame   Q sair"
	} else {
		controls = "↑/↓ navegar   ENTER iniciar campanha   ESC voltar   L carregar savegame"
	}
	return StyleCyan.Render(ansi.Wordwrap(controls, maxInt(12, width), ""))
}

func renderOnboardingPanel(content string, width int, active bool) string {
	borderColor := ColorBorderNavy
	if active {
		borderColor = ColorBorderCyan
	}
	return lipgloss.NewStyle().
		Width(maxInt(20, width)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 1).
		Render(content)
}

func renderDifficultyBadge(difficulty string) string {
	switch strings.ToLower(difficulty) {
	case "difícil", "hard":
		return StylePillGold.Render(difficulty)
	case "muito difícil", "very hard":
		return StylePillRed.Render(difficulty)
	default:
		return StylePillGreen.Render(difficulty)
	}
}

func panelContentWidth(panelWidth int) int {
	// Two border cells and two padding cells are part of Lip Gloss Width.
	return maxInt(12, panelWidth-4)
}

func visibleRange(total, selected, maxVisible int) (int, int) {
	if maxVisible <= 0 || maxVisible >= total {
		return 0, total
	}
	start := selected - maxVisible/2
	if start < 0 {
		start = 0
	}
	if start+maxVisible > total {
		start = total - maxVisible
	}
	return start, start + maxVisible
}

func boundedIndex(index, length int) int {
	if index < 0 || index >= length {
		return 0
	}
	return index
}

func wrapText(value string, width int) string {
	return ansi.Wordwrap(strings.TrimSpace(value), maxInt(1, width), "")
}

func wrapWithIndent(value string, width int, indent string) string {
	wrapped := strings.Split(wrapText(value, width), "\n")
	if len(wrapped) <= 1 {
		return value
	}
	return strings.Join(wrapped, "\n"+indent)
}

func sectorName(content *data.ContentBundle, sectorID string) string {
	for _, sector := range content.Sectors {
		if sector.ID == sectorID {
			return sector.Name
		}
	}
	return sectorID
}

func roleName(role string) string {
	switch strings.ToLower(role) {
	case "founder":
		return "Fundador(a)"
	case "ceo":
		return "Diretor(a)-presidente"
	case "cto":
		return "Diretor(a) de tecnologia"
	default:
		return role
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

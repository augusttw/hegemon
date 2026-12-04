package views

import (
	"fmt"

	"hegemon/internal/data"
	"hegemon/internal/domain"
)

// RenderModalInternational renders the international expansion wizard.
func RenderModalInternational(w *domain.World, content *data.ContentBundle, selectedCountryIdx int, selectedSectorIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	if content == nil || len(content.Countries) == 0 {
		return Modal("EXPANSÃO INTERNACIONAL", width, StyleMuted.Render("Nenhum país disponível."))
	}
	if selectedCountryIdx < 0 || selectedCountryIdx >= len(content.Countries) {
		selectedCountryIdx = 0
	}
	if selectedSectorIdx < 0 || selectedSectorIdx >= len(content.Sectors) {
		selectedSectorIdx = 0
	}
	country := content.Countries[selectedCountryIdx]
	sector := content.Sectors[selectedSectorIdx]

	body := []string{StyleGold.Bold(true).Render("1. PAÍS DE DESTINO")}
	for i, c := range content.Countries {
		cursor := "  "
		name := StyleText.Render(Truncate(c.Name, 26))
		if i == selectedCountryIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(c.Name, 26))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  %s  %s", cursor, name, StyleFaint.Render(fmt.Sprintf("imposto %.1f%%", c.BaseTaxRate*100)), StyleFaint.Render(fmt.Sprintf("estab. %d", c.Stability)), StyleFaint.Render(FormatMoney(c.GDP))))
	}
	body = append(body, "", StyleGold.Bold(true).Render("2. SETOR DA NOVA FILIAL"))
	for i, s := range content.Sectors {
		cursor := "  "
		name := StyleText.Render(Truncate(s.Name, 30))
		if i == selectedSectorIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(s.Name, 30))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  %s", cursor, name, StyleFaint.Render(fmt.Sprintf("margem %.0f%%", s.BaseMargin*100)), StyleFaint.Render(fmt.Sprintf("risco %.0f%%", s.RegulatoryRisk*100))))
	}
	body = append(body,
		"",
		fmt.Sprintf("%s  %s  %s %s", StyleFaint.Render("país escolhido"), StyleText.Render(country.Name), StyleFaint.Render("setor"), StyleText.Render(sector.Name)),
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("capex inicial"), StyleGold.Render("$25.00M"), StyleFaint.Render("empregos"), StyleText.Render("50 postos qualificados")),
		"",
		StyleMuted.Render("↑/↓ item   Tab país/setor   Enter fundar filial   Esc cancelar"),
	)
	return Modal("EXPANSÃO INTERNACIONAL", width, body...)
}

package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
)

// RenderGlobal renders the sovereign states and diplomatic network.
func RenderGlobal(w *domain.World, width int) string {
	if width <= 0 {
		width = 100
	}
	countryIDs := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		countryIDs = append(countryIDs, id)
	}
	sort.Slice(countryIDs, func(i, j int) bool {
		return w.Countries[countryIDs[i]].Name < w.Countries[countryIDs[j]].Name
	})

	var b strings.Builder
	for _, id := range countryIDs {
		country := w.Countries[id]
		econ := w.Economies[id]
		gdp := country.GDP
		if econ != nil {
			gdp = econ.GDP
		}
		body := []string{
			fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(country.Name), StyleFaint.Render(country.Tag), RenderBadge(country.Culture, "dark")),
			fmt.Sprintf("%s %s  %s %dM  %s %s", StyleFaint.Render("Capital"), StyleText.Render(country.Capital), StyleFaint.Render("população"), country.Population/1_000_000, StyleFaint.Render("PIB"), FormatMoney(gdp)),
			fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("Estabilidade"), Bar(float64(country.Stability), 16, fmt.Sprintf("%.0f", float64(country.Stability))), StyleFaint.Render("imposto"), StyleText.Render(fmt.Sprintf("%.1f%%", country.BaseTaxRate*100))),
			strings.Join(Wrap(StyleMuted.Render(country.Description), width-4), "\n"),
			StyleFaint.Render("Setores: ") + StyleMuted.Render(strings.Join(sectorLabels(country.KeySectors), " · ")),
		}
		b.WriteString(strings.Join(Panel(country.Name+"  ·  "+country.Tag, width, body...), "\n"))
		if id != countryIDs[len(countryIDs)-1] {
			b.WriteString("\n")
		}
	}

	relations := make([]string, 0, len(w.Diplomacy))
	for key := range w.Diplomacy {
		relations = append(relations, key)
	}
	sort.Strings(relations)
	relBody := []string{}
	for _, key := range relations {
		dip := w.Diplomacy[key]
		if dip == nil {
			continue
		}
		status := RenderBadge("tarifas normais", "dark")
		if dip.FreeTradePact {
			status = RenderBadge("livre-comércio", "green")
		}
		if dip.SanctionsActive {
			status = RenderBadge("sanções", "red")
		}
		a := countryName(w, dip.CountryAID)
		c := countryName(w, dip.CountryBID)
		relBody = append(relBody,
			fmt.Sprintf("%s ↔ %s  %s  %s", StyleText.Render(Fit(Truncate(a, 20), 20)), StyleText.Render(Fit(Truncate(c, 20), 20)), Bar(float64(dip.RelationScore+100)/2, 10, fmt.Sprintf("%+d", dip.RelationScore)), status),
		)
	}
	if len(relBody) == 0 {
		relBody = append(relBody, StyleMuted.Render("Nenhuma relação bilateral registrada."))
	}
	b.WriteString("\n" + strings.Join(Panel("DIPLOMACIA & COMÉRCIO", width, relBody...), "\n"))
	return b.String()
}

func sectorLabels(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, sectorLabel(id))
	}
	return out
}

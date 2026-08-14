package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderPolitics renders national parliamentary politics, legislation, and corporate lobbying.
func RenderPolitics(w *domain.World, width int) string {
	var b strings.Builder
	pCorp := w.GetPlayerCorp()
	countryID := "country_aethelgard"
	if pCorp != nil {
		countryID = pCorp.CountryID
	}

	parl := w.Parliaments[countryID]
	salience := w.IssueSalience[countryID]

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	b.WriteString("╭─ " + titleStyle.Render("PODER DE ESTADO, LEGISLAÇÃO & LOBBYING POLÍTICO") + " ─────────────────────────────────╮\n")
	if parl != nil {
		b.WriteString(fmt.Sprintf("│  PARLAMENTO NACIONAL: %-16s  CADEIRAS: %-3d  PRÓXIMA ELEIÇÃO GERAL: %-3d SEMANAS     │\n",
			cyanStyle.Render(countryID), parl.TotalSeats, parl.WeeksUntilElection))
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

		// Parliamentary Parties
		b.WriteString("│  " + goldStyle.Render("BANCADAS PARLAMENTARES & GOVERNABILIDADE") + "                                                  │\n")
		for _, party := range parl.Parties {
			status := grayStyle.Render("Oposição")
			nameRender := party.Name
			if party.InPower {
				status = greenStyle.Render("★ GOVERNISTA (SITUAÇÃO)")
				nameRender = goldStyle.Render(party.Name)
			}
			seatBar := RenderProgressBar(float64(party.Seats), float64(parl.TotalSeats), 6, "#38BDF8", "#334155")
			b.WriteString(fmt.Sprintf("│  • %-30s  %s (%3d cad.)  Afinidade Corporativa: %3.0f%%  %-14s │\n",
				nameRender, seatBar, party.Seats, party.CorporateAffinity, status))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Issue Salience (Agenda da Opinião Pública)
	if salience != nil {
		b.WriteString("│  " + purpleStyle.Render("AGENDA PÚBLICA & RELEVÂNCIA TEMÁTICA (ISSUE SALIENCE)") + "                                     │\n")
		b.WriteString(fmt.Sprintf("│  Custo de Vida:   %s  Empregos: %s  Anti-Monopólio: %s │\n",
			RenderProgressBar(float64(salience.LivingCosts), 100, 5, "#EF4444", "#334155"),
			RenderProgressBar(float64(salience.JobSecurity), 100, 5, "#F59E0B", "#334155"),
			RenderProgressBar(float64(salience.TechMonopolies), 100, 5, "#A855F7", "#334155")))
		b.WriteString(fmt.Sprintf("│  Defesa Nacional: %s  Saúde:    %s  Transição Verde: %s │\n",
			RenderProgressBar(float64(salience.NationalDefense), 100, 5, "#38BDF8", "#334155"),
			RenderProgressBar(float64(salience.Healthcare), 100, 5, "#34D399", "#334155"),
			RenderProgressBar(float64(salience.GreenTransition), 100, 5, "#10B981", "#334155")))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Legislative Bills
	b.WriteString("│  " + cyanStyle.Render("PROJETOS DE LEI EM TRAMITAÇÃO & MARCO REGULATÓRIO") + "                                          │\n")
	if parl != nil && len(parl.ActiveBills) > 0 {
		for i, bill := range parl.ActiveBills {
			b.WriteString(fmt.Sprintf("│  [%d] %-30s  Tipo: %-12s  Apoio: %2d%% Público / %2d%% Empresarial │\n",
				i+1, goldStyle.Render(bill.Name), grayStyle.Render(bill.Category), bill.PublicSupport, bill.BusinessSupport))
			b.WriteString(fmt.Sprintf("│      %s\n", grayStyle.Render(bill.Description)))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s │\n",
		pillStyle.Render("[L] Contratar Assessoria de Lobbying ($25M)"),
		pillStyle.Render("[M] Campanha de Imprensa para Pautar Opinião Pública")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

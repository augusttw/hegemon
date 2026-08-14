package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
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

	b.WriteString("╭─ STATE POWER, LEGISLATION & POLITICAL STATECRAFT ─────────────────────────────────────────╮\n")
	if parl != nil {
		b.WriteString(fmt.Sprintf("│  PARLIAMENT: %-18s  SEATS: %-3d  NEXT GENERAL ELECTION: %-3d WEEKS               │\n",
			countryID, parl.TotalSeats, parl.WeeksUntilElection))
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

		// Parliamentary Parties
		b.WriteString("│  PARLIAMENTARY PARTIES & SEAT DISTRIBUTION                                                 │\n")
		for _, party := range parl.Parties {
			status := "Opposition"
			if party.InPower {
				status = "★ GOVERNING"
			}
			b.WriteString(fmt.Sprintf("│  • %-30s  Seats: %-3d (%4.1f%%)  Affinity: %-3.0f/100  %-12s │\n",
				party.Name, party.Seats, party.Popularity, party.CorporateAffinity, status))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Issue Salience
	if salience != nil {
		b.WriteString("│  PUBLIC AGENDA & ISSUE SALIENCE                                                            │\n")
		b.WriteString(fmt.Sprintf("│  Living Costs: %-2d  Jobs: %-2d  Tech Monopolies: %-2d  Defense: %-2d  Health: %-2d  Green: %-2d      │\n",
			salience.LivingCosts, salience.JobSecurity, salience.TechMonopolies, salience.NationalDefense, salience.Healthcare, salience.GreenTransition))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Legislative Bills
	b.WriteString("│  ACTIVE LEGISLATIVE BILLS & REGULATORY REFORMS                                             │\n")
	if parl != nil && len(parl.ActiveBills) > 0 {
		for i, bill := range parl.ActiveBills {
			b.WriteString(fmt.Sprintf("│  [%d] %-32s  Category: %-10s  Support: %2d%% Public / %2d%% Biz │\n",
				i+1, bill.Name, bill.Category, bill.PublicSupport, bill.BusinessSupport))
			b.WriteString(fmt.Sprintf("│      %s\n", bill.Description))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  ACTIONS: [l] Deploy Lobbying Counsel ($25M)  [m] Press Campaign to Shift Public Salience  │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

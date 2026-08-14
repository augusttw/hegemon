package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderDynasty renders the family tree, personal character traits, and succession wills.
func RenderDynasty(w *domain.World, width int) string {
	var b strings.Builder
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil {
		return "No active protagonist."
	}

	b.WriteString("╭─ PROTAGONIST & DYNASTIC LINEAGE ───────────────────────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  NAME: %-25s  AGE: %-3d  GENDER: %-6s  ROLE: %-25s │\n",
		player.FullName(), player.Age, player.Gender, player.PositionTitle))
	b.WriteString(fmt.Sprintf("│  HEALTH: %-3d/100  ENERGY: %-3d/100  PUBLIC TRUST: %-3d/100  PERSONAL WEALTH: %-15s   │\n",
		player.Health, player.Energy, player.PublicTrust, FormatMoney(player.Wealth)))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Attributes
	attr := player.Attributes
	b.WriteString("│  COMPETENCY MATRIX                                                                         │\n")
	b.WriteString(fmt.Sprintf("│  Intelligence: %-2d  Ambition:   %-2d  Discipline: %-2d  Finance:     %-2d  Leadership: %-2d      │\n",
		attr.Intelligence, attr.Ambition, attr.Discipline, attr.Finance, attr.Leadership))
	b.WriteString(fmt.Sprintf("│  Technology:   %-2d  Politics:   %-2d  Network:    %-2d  Negotiation: %-2d  Creativity: %-2d      │\n",
		attr.Technology, attr.Politics, attr.Network, attr.Negotiation, attr.Creativity))

	// Traits
	traitStrs := make([]string, len(player.Traits))
	for i, t := range player.Traits {
		traitStrs[i] = string(t)
	}
	b.WriteString(fmt.Sprintf("│  Personality Traits: %-65s │\n", strings.Join(traitStrs, ", ")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Family House & Lineage
	b.WriteString(fmt.Sprintf("│  HOUSE OF %-18s  PRESTIGE: %-3d/100  TRUST FUND: %-15s  GENERATION: %-2d │\n",
		fam.Surname, fam.Prestige, FormatMoney(fam.TrustFundCash), fam.GenerationsCount))

	spouseStr := "Unmarried (Courtship open)"
	if player.SpouseID != "" {
		if sp, ok := w.People[player.SpouseID]; ok {
			spouseStr = fmt.Sprintf("%s (Age %d)", sp.FullName(), sp.Age)
		}
	}
	b.WriteString(fmt.Sprintf("│  Spouse: %-78s │\n", spouseStr))

	b.WriteString("│  Heirs & Offspring:                                                                        │\n")
	if len(player.ChildrenIDs) == 0 {
		b.WriteString("│    No direct children yet. Dynastic marriages increase succession stability.               │\n")
	} else {
		for i, cID := range player.ChildrenIDs {
			if child, ok := w.People[cID]; ok {
				b.WriteString(fmt.Sprintf("│    • [%d] %-25s Age: %-3d  Role: %-20s  Wealth: %-10s │\n",
					i+1, child.FullName(), child.Age, child.Role, FormatMoney(child.Wealth)))
			}
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Succession Will
	b.WriteString("│  SUCCESSION WILL & TESTAMENT                                                               │\n")
	heirName := "Undesignated"
	if fam.Will.PrimaryHeirID != "" {
		if h, ok := w.People[fam.Will.PrimaryHeirID]; ok {
			heirName = h.FullName()
		}
	}
	b.WriteString(fmt.Sprintf("│  Primary Appointed Heir: %-25s  Heir Share: %.0f%%  Dynastic Trust: %.0f%%    │\n",
		heirName, fam.Will.HeirSharePct*100, fam.Will.TrustPct*100))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

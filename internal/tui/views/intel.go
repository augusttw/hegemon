package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderIntel renders the strategic intelligence network, covert operations, and dossiers.
func RenderIntel(w *domain.World, width int) string {
	var b strings.Builder
	agency := w.GetPlayerIntel()
	corp := w.GetPlayerCorp()
	if agency == nil || corp == nil {
		return "No active corporate intelligence network."
	}

	alloc := agency.Allocation
	b.WriteString("╭─ STRATEGIC INTELLIGENCE & COUNTER-ESPIONAGE APPARATUS ─────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  WEEKLY BUDGET: %-12s  COUNTER-INTEL RATING: %-3d/100  ACTIVE AGENTS: %-2d            │\n",
		FormatMoney(agency.WeeklyBudget), corp.CounterIntelRating, len(agency.ActiveOperations)+2))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 5 Pillars Allocation
	b.WriteString("│  5-PILLAR NETWORK RESOURCE ALLOCATION                                                      │\n")
	b.WriteString(fmt.Sprintf("│  • Government & Reg: %2d%%  • Competitor Corps: %2d%%  • Macro-Economy: %2d%%                      │\n",
		alloc.GovRegulatory, alloc.CompetitorCorp, alloc.MacroEconomic))
	b.WriteString(fmt.Sprintf("│  • Tech Discovery:   %2d%%  • Counter-Intel:   %2d%%                                        │\n",
		alloc.TechDiscovery, alloc.CounterIntel))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Operations
	b.WriteString("│  ACTIVE COVERT OPERATIONS                                                                  │\n")
	if len(agency.ActiveOperations) > 0 {
		for _, op := range agency.ActiveOperations {
			b.WriteString(fmt.Sprintf("│  • %-26s  Target: %-16s  Progress: %d/%d wks  Success: %d%%  │\n",
				op.Type, op.TargetID, op.ProgressWeeks, op.DurationWeeks, op.SuccessRate))
		}
	} else {
		b.WriteString("│    No active covert operations deployed.                                                   │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Intelligence Dossiers
	b.WriteString("│  ACTIONABLE STRATEGIC DOSSIERS & ESTIMATES (INCOMPLETE INFORMATION)                        │\n")
	if len(agency.Dossiers) > 0 {
		for _, rep := range agency.Dossiers {
			b.WriteString(fmt.Sprintf("│  [%-8s] %-32s  Probability: %2d%%–%2d%%  Conf: %-8s │\n",
				rep.Category, rep.Title, rep.EstimatedProbMin, rep.EstimatedProbMax, rep.Confidence))
			b.WriteString(fmt.Sprintf("│    Summary: %-78s │\n", rep.Summary))
		}
	} else {
		b.WriteString("│    No intelligence reports generated yet. Surveillance in progress...                      │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  OPERATIONS: [e] Espionage  [s] Regulatory Wire  [a] Counter-Intel Audit  [+] / [-] Budget │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

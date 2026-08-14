package views

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/research"
	"strings"
)

// RenderRD renders the technological research tree and project management view.
func RenderRD(w *domain.World, content *data.ContentBundle, selectedTechIdx int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "No active player corporation."
	}

	b.WriteString("╭─ RESEARCH & DEVELOPMENT // TECHNOLOGY PORTFOLIO ───────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  CORP TECH RATING: %-3d/100  UNLOCKED PATENTS: %-2d  ACTIVE LAB PROJECTS: %-2d              │\n",
		corp.TechRating, len(corp.UnlockedTechIDs), len(corp.ActiveRDProjects)))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Projects
	b.WriteString("│  ONGOING RESEARCH LABS                                                                     │\n")
	if len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			b.WriteString(fmt.Sprintf("│  • %-26s  Progress: %-5.1f%%  Remaining: %-3d wks  Funding: %-10s/wk │\n",
				proj.TechName, proj.ProgressPct, proj.RemainingWeeks, FormatMoney(proj.WeeklyFunding)))
		}
	} else {
		b.WriteString("│    No active projects in progress. Select a technology below to fund research.             │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Available Technologies to Research
	b.WriteString("│  AVAILABLE DISCOVERIES & BREAKTHROUGHS                                                     │\n")
	availList := make([]research.Technology, 0)
	for _, tech := range content.Technologies {
		if !corp.HasUnlockedTech(tech.ID) {
			availList = append(availList, tech)
		}
	}

	for i, tech := range availList {
		prefix := "  "
		if i == selectedTechIdx {
			prefix = "► "
		}
		canResearch := w.TechTree.CanResearch(tech.ID, corp.UnlockedTechIDs)
		status := "[READY TO FUND]"
		if !canResearch {
			status = "[LOCKED - REQ PREREQS]"
		}

		b.WriteString(fmt.Sprintf("│ %s[%d] %-30s  T%-1d  Cost: %-12s  Time: %-3dwks  %-20s │\n",
			prefix, i+1, tech.Name, tech.Tier, FormatMoney(tech.Cost), tech.DurationWeeks, status))
		b.WriteString(fmt.Sprintf("│     Quality: +%.0f%%  Cost Reduction: -%.0f%%  Sector: %-16s                         │\n",
			tech.QualityBonus*100, tech.CostReduction*100, tech.SectorID))
	}

	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  ACTIONS: [Enter] Fund Selected Research Project  [Up/Down] Navigate Technologies          │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

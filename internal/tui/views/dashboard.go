package views

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"strings"
)

// RenderDashboard renders the executive overview command center.
func RenderDashboard(w *domain.World, cal calendar.Date, width int) string {
	var b strings.Builder

	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()

	pName := "Unknown"
	pAge := 0
	pWealth := int64(0)
	pTrust := 0
	if player != nil {
		pName = player.FullName()
		pAge = player.Age
		pWealth = player.Wealth
		pTrust = player.PublicTrust
	}

	cName := "None"
	cVal := int64(0)
	cCash := int64(0)
	cDebt := int64(0)
	cRev := int64(0)
	cNet := int64(0)
	cTech := 0
	cGov := 0
	if corp != nil {
		cName = corp.Name
		cVal = corp.Valuation
		cCash = corp.Cash
		cDebt = corp.TotalDebt
		cRev = corp.WeeklyRevenue * 4
		cNet = corp.WeeklyNetIncome * 4
		cTech = corp.TechRating
		cGov = corp.GovAccess
	}

	famPrestige := 0
	famTrustCash := int64(0)
	if fam != nil {
		famPrestige = fam.Prestige
		famTrustCash = fam.TrustFundCash
	}

	b.WriteString("╭─ EXECUTIVE STRATEGIC OVERVIEW ─────────────────────────────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  PROTAGONIST: %-25s  AGE: %-4d  PERSONAL WEALTH: %-16s     │\n",
		pName, pAge, FormatMoney(pWealth)))
	b.WriteString(fmt.Sprintf("│  ENTERPRISE:  %-25s  VAL: %-15s  CASH RESERVES:   %-16s     │\n",
		cName, FormatMoney(cVal), FormatMoney(cCash)))
	b.WriteString(fmt.Sprintf("│  TOTAL DEBT:  %-25s  REV: %-15s  NET INCOME (MO): %-16s     │\n",
		FormatMoney(cDebt), FormatMoney(cRev), FormatMoney(cNet)))
	b.WriteString(fmt.Sprintf("│  DYNASTY:     House of %-16s  PRESTIGE: %-3d   TRUST FUND:      %-16s     │\n",
		fam.Surname, famPrestige, FormatMoney(famTrustCash)))
	b.WriteString(fmt.Sprintf("│  PUBLIC TRUST: %-3d/100   GOV ACCESS: %-3d/100   TECH RATING: %-3d/100   SECURITY: %-3d/100 │\n",
		pTrust, cGov, cTech, corp.SecurityRating))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Operating Divisions Snapshot
	b.WriteString("│  OPERATING DIVISIONS & SUBSIDIARIES                                                        │\n")
	if corp != nil && len(corp.Divisions) > 0 {
		for _, div := range corp.Divisions {
			b.WriteString(fmt.Sprintf("│  • %-26s  Sector: %-14s  Quality: %-4.1f  Tech: %-4.1f  Margin: %-5.1f%% │\n",
				div.Name, div.SectorID, div.QualityRating, div.TechAdvantage, div.ProfitMargin*100))
		}
	} else {
		b.WriteString("│    No active divisions operating.                                                          │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active R&D Projects
	b.WriteString("│  ACTIVE R&D INITIATIVES                                                                    │\n")
	if corp != nil && len(corp.ActiveRDProjects) > 0 {
		for _, proj := range corp.ActiveRDProjects {
			b.WriteString(fmt.Sprintf("│  • %-32s  Progress: %5.1f%%  [%d wks left]  Funding: %s/wk   │\n",
				proj.TechName, proj.ProgressPct, proj.RemainingWeeks, FormatMoney(proj.WeeklyFunding)))
		}
	} else {
		b.WriteString("│    No ongoing research projects. Open [4: R&D] to launch technology initiatives.          │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Priority Intelligence & Breaking Wire
	b.WriteString("│  INTELLIGENCE & STRATEGIC ALERTS                                                           │\n")
	agency := w.GetPlayerIntel()
	if agency != nil && len(agency.Dossiers) > 0 {
		for i, d := range agency.Dossiers {
			if i >= 2 {
				break
			}
			b.WriteString(fmt.Sprintf("│  [%s] %-30s | Est: %d-%d%% (%s)                   │\n",
				d.Confidence, d.Title, d.EstimatedProbMin, d.EstimatedProbMax, d.DateStr))
		}
	} else {
		b.WriteString("│    Intelligence networks silent. Increase budget in [7: Intel] to uncover opportunities.  │\n")
	}

	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")
	return b.String()
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
)

// EvaluateCampaign refreshes every mandate from the current world state. It is
// deterministic and consumes no PRNG state. When advanceStreaks is true, weekly
// continuity metrics are advanced exactly once by the simulation loop.
func EvaluateCampaign(w *domain.World, cal *calendar.Date, advanceStreaks bool) {
	if w == nil || w.Campaign == nil || cal == nil {
		return
	}

	corp := w.GetPlayerCorp()
	if advanceStreaks {
		if corp != nil && !corp.IsBankrupt && corp.Cash >= 0 {
			w.Campaign.PositiveCashWeeks++
		} else {
			w.Campaign.PositiveCashWeeks = 0
		}
	}

	for i := range w.Campaign.Objectives {
		objective := &w.Campaign.Objectives[i]
		// A fulfilled historical mandate is permanent. Preserve the exact
		// completion snapshot even if the live world later moves away from it.
		if objective.Completed {
			continue
		}
		allMet := len(objective.Requirements) > 0
		for j := range objective.Requirements {
			requirement := &objective.Requirements[j]
			requirement.Current = campaignMetricValue(w, cal, requirement)
			switch requirement.Operator {
			case campaign.AtMost:
				requirement.Met = requirement.Current <= requirement.Target
			default:
				requirement.Met = requirement.Current >= requirement.Target
			}
			allMet = allMet && requirement.Met
		}

		if allMet && !objective.Completed {
			objective.Completed = true
			objective.CompletedWeek = cal.TotalWeeks
			if w.Archive != nil {
				w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(),
					"Mandato Cumprido: "+objective.Title,
					objective.Description, "Campanha")
				w.Archive.AddNews(cal.String(), "Campanha",
					fmt.Sprintf("%s Cumpre Marco Estratégico", corpName(corp)),
					objective.Title, "Hegemon Strategic Review")
			}
		}
	}

	allComplete := len(w.Campaign.Objectives) > 0
	for i := range w.Campaign.Objectives {
		allComplete = allComplete && w.Campaign.Objectives[i].Completed
	}
	if allComplete && !w.Campaign.Completed {
		w.Campaign.Completed = true
		w.Campaign.CompletedWeek = cal.TotalWeeks
		if w.Archive != nil {
			w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(),
				"Hegemonia Consolidada",
				fmt.Sprintf("Todos os mandatos do cenário %s foram cumpridos por consequência direta das decisões da campanha.", w.Campaign.Title),
				"Campanha")
		}
	}
}

func campaignMetricValue(w *domain.World, cal *calendar.Date, requirement *campaign.Requirement) float64 {
	corp := w.GetPlayerCorp()
	player := w.GetPlayer()
	family := w.GetPlayerFamily()

	switch requirement.Metric {
	case campaign.MetricValuation:
		if corp != nil {
			return float64(corp.Valuation)
		}
	case campaign.MetricSurvivedWeeks:
		if corp != nil && !corp.IsBankrupt {
			return float64(cal.TotalWeeks)
		}
	case campaign.MetricPositiveCashWeeks:
		return float64(w.Campaign.PositiveCashWeeks)
	case campaign.MetricDebtRepaid:
		if corp != nil {
			repaid := w.Campaign.InitialDebt - corp.TotalDebt
			if repaid > 0 {
				return float64(repaid)
			}
		}
	case campaign.MetricBoardApproval:
		if corp == nil {
			return 0
		}
		var total, count int
		for _, member := range corp.Board {
			if member.IsPlayer {
				continue
			}
			total += member.Approval
			count++
		}
		if count > 0 {
			return float64(total) / float64(count)
		}
	case campaign.MetricPlayerOwnership:
		if corp != nil && player != nil {
			return corp.PlayerOwnershipPercentage(player.ID)
		}
	case campaign.MetricPublicCompany:
		if corp != nil && corp.IsPubliclyTraded {
			return 1
		}
	case campaign.MetricOperatingCountries:
		if corp == nil {
			return 0
		}
		countries := make(map[string]struct{})
		for _, division := range corp.Divisions {
			if requirement.TargetID != "" && division.SectorID != requirement.TargetID {
				continue
			}
			countryID := division.CountryID
			if countryID == "" {
				countryID = corp.CountryID
			}
			countries[countryID] = struct{}{}
		}
		return float64(len(countries))
	case campaign.MetricLeadingMarkets:
		if corp == nil {
			return 0
		}
		leading := 0
		for _, market := range w.Markets {
			playerShare := market.MarketShares[corp.ID]
			if playerShare <= 0 {
				continue
			}
			isLeader := true
			for competitorID, share := range market.MarketShares {
				if competitorID != corp.ID && share > playerShare {
					isLeader = false
					break
				}
			}
			if isLeader {
				leading++
			}
		}
		return float64(leading)
	case campaign.MetricDynastyGenerations:
		if family != nil {
			return float64(family.GenerationsCount)
		}
	case campaign.MetricTechRating:
		if corp != nil {
			return float64(corp.TechRating)
		}
	case campaign.MetricSecurityRating:
		if corp != nil {
			return float64(corp.SecurityRating)
		}
	case campaign.MetricCounterIntelRating:
		if corp != nil {
			return float64(corp.CounterIntelRating)
		}
	case campaign.MetricUnlockedTechnologies:
		if corp != nil {
			return float64(len(corp.UnlockedTechIDs))
		}
	case campaign.MetricGovernmentCountries:
		if corp == nil {
			return 0
		}
		countries := make(map[string]struct{})
		for _, contract := range w.GovContracts {
			if contract.WinnerCorpID == corp.ID && contract.RemainingYears > 0 {
				countries[contract.CountryID] = struct{}{}
			}
		}
		return float64(len(countries))
	case campaign.MetricResolvedAcquisitions:
		count := 0
		for _, resolved := range w.ResolvedSituations {
			if resolved == nil {
				continue
			}
			for _, option := range resolved.Options {
				if option.ID == resolved.SelectedOptionID && option.Effects.AcquireDivisionID != "" {
					count++
					break
				}
			}
		}
		return float64(count)
	case campaign.MetricLargestCorpInSector:
		if corp == nil || requirement.TargetID == "" || !operatesInSector(corp.Divisions, requirement.TargetID) {
			return 0
		}
		for id, competitor := range w.Corporations {
			if id == corp.ID || competitor == nil || competitor.IsBankrupt || !operatesInSector(competitor.Divisions, requirement.TargetID) {
				continue
			}
			if competitor.Valuation > corp.Valuation {
				return 0
			}
		}
		return 1
	}
	return 0
}

func operatesInSector(divisions []corporation.Division, sectorID string) bool {
	for _, division := range divisions {
		if division.SectorID == sectorID {
			return true
		}
	}
	return false
}

func corpName(corp *corporation.Corporation) string {
	if corp == nil || corp.Name == "" {
		return "A dinastia"
	}
	return corp.Name
}

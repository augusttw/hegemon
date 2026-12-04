package sim

import (
	"fmt"
	"math"

	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/politics"
	"hegemon/internal/rng"
)

const (
	billProposedWeeks  = 8
	billCommitteeWeeks = 8
	billFloorWeeks     = 4
	maxActiveBills     = 2
)

// initialBills clones the authored law templates into a parliament. Content
// slices must never be aliased into world state.
func initialBills(templates []politics.Law, countryID string, parties []politics.PoliticalParty, startYear int) []politics.Law {
	if len(templates) == 0 {
		return nil
	}
	sponsor := ""
	if len(parties) > 0 {
		sponsor = parties[0].ID
	}
	bills := make([]politics.Law, 0, len(templates))
	for i, template := range templates {
		bill := template
		bill.ID = fmt.Sprintf("%s_%s", countryID, template.ID)
		bill.TemplateID = template.ID
		bill.Stage = politics.LawProposed
		bill.WeeksInStage = 0
		bill.IsPassed = false
		bill.IntroducedYear = startYear
		bill.SponsorPartyID = sponsor
		bill.PlayerSupport = 0
		bill.PublicSupport = clampInt(template.PublicSupport+(i%3-1)*4, 5, 95)
		bill.BusinessSupport = clampInt(template.BusinessSupport+(i%2)*3, 5, 95)
		bills = append(bills, bill)
	}
	return bills
}

// ProcessLegislation advances every active bill through committee and floor,
// applies support from the economy, media, lobbying and government, then votes.
func ProcessLegislation(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	if w == nil || cal == nil || prng == nil {
		return
	}
	parlIDs := sortedParliamentIDs(w)
	playerCorp := w.GetPlayerCorp()
	for _, countryID := range parlIDs {
		parliament := w.Parliaments[countryID]
		if parliament == nil {
			continue
		}
		if len(parliament.ActiveBills) == 0 && len(content.Laws) > 0 && int(cal.TotalWeeks)%26 == 0 {
			introduceBill(w, cal, prng, content, parliament, countryID)
		}
		if len(parliament.ActiveBills) == 0 {
			continue
		}
		ruling := parliament.GetRulingParty()
		remaining := make([]politics.Law, 0, len(parliament.ActiveBills))
		for i := range parliament.ActiveBills {
			bill := &parliament.ActiveBills[i]
			if bill.IsPassed || bill.Stage == politics.LawPassed || bill.Stage == politics.LawRejected {
				continue
			}
			if bill.Stage == "" {
				bill.Stage = politics.LawProposed
			}
			bill.WeeksInStage++
			switch bill.Stage {
			case politics.LawProposed:
				if bill.WeeksInStage >= billProposedWeeks {
					bill.Stage = politics.LawCommittee
					bill.WeeksInStage = 0
				}
			case politics.LawCommittee:
				if bill.WeeksInStage >= billCommitteeWeeks {
					bill.Stage = politics.LawFloor
					bill.WeeksInStage = 0
				}
			case politics.LawFloor:
				bill.SupportScore = billSupport(w, parliament, bill, playerCorp)
				if bill.WeeksInStage >= billFloorWeeks {
					voteBill(w, cal, parliament, bill)
					if bill.IsPassed {
						parliament.PassedLaws = append(parliament.PassedLaws, *bill)
						w.Archive.AddNews(cal.String(), "Política",
							fmt.Sprintf("Lei Aprovada: %s", bill.Name),
							fmt.Sprintf("O parlamento de %s aprovou a matéria com %d%% de apoio estimado. Efeitos econômicos entram em vigor.", countryID, bill.SupportScore),
							"Diário do Congresso")
						w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Lei Sancionada",
							fmt.Sprintf("%s foi aprovada com apoio de %d%%.", bill.Name, bill.SupportScore), "Política")
					} else {
						w.Archive.AddNews(cal.String(), "Política",
							fmt.Sprintf("Lei Rejeitada: %s", bill.Name),
							fmt.Sprintf("A matéria não alcançou maioria no parlamento de %s.", countryID),
							"Diário do Congresso")
					}
					continue
				}
				if ruling != nil {
					bill.SupportScore = clampInt(bill.SupportScore+int((ruling.CorporateAffinity-50)/10), 0, 100)
				}
			}
			remaining = append(remaining, *bill)
		}
		parliament.ActiveBills = remaining
	}
}

func voteBill(w *domain.World, cal *calendar.Date, parliament *politics.Parliament, bill *politics.Law) {
	ruling := parliament.GetRulingParty()
	base := float64(bill.PublicSupport)*0.35 + float64(bill.BusinessSupport)*0.25 + float64(bill.PlayerSupport)*0.4
	if ruling != nil {
		base += (ruling.CorporateAffinity - 50) * 0.2
	}
	if support := billSupport(w, parliament, bill, w.GetPlayerCorp()); support > 0 {
		base = float64(support)
	}
	bill.SupportScore = clampInt(int(base), 0, 100)
	bill.VotesFor = int(float64(parliament.TotalSeats) * float64(bill.SupportScore) / 100.0)
	bill.VotesAgainst = parliament.TotalSeats - bill.VotesFor
	bill.DecidedYear = cal.Year
	if bill.SupportScore >= 50 {
		bill.IsPassed = true
		bill.Stage = politics.LawPassed
		bill.PassedYear = cal.Year
		return
	}
	bill.Stage = politics.LawRejected
}

func billSupport(w *domain.World, parliament *politics.Parliament, bill *politics.Law, playerCorp *corporation.Corporation) int {
	support := float64(bill.PublicSupport)*0.35 + float64(bill.BusinessSupport)*0.25
	support += float64(bill.PlayerSupport) * 0.45
	if ruling := parliament.GetRulingParty(); ruling != nil {
		if bill.BusinessSupport >= 50 {
			support += (ruling.CorporateAffinity - 50) * 0.25
		} else {
			support += (50 - ruling.CorporateAffinity) * 0.15
		}
	}
	if playerCorp != nil && playerCorp.CountryID == parliament.CountryID {
		support += float64(playerCorp.GovAccess) * 0.08
	}
	if econ := w.Economies[parliament.CountryID]; econ != nil {
		support += (econ.GDPGrowthRate - 0.02) * 50
		support -= math.Max(0, econ.UnemploymentRate-0.07) * 80
		support -= math.Max(0, econ.InflationRate-0.04) * 120
	}
	if salience := w.IssueSalience[parliament.CountryID]; salience != nil {
		if bill.Category == "Regulação" || bill.Category == "Tributação" {
			support -= float64(salience.Corruption) * 0.15
		}
		support += float64(salience.TechMonopolies) * 0.05
	}
	return clampInt(int(support), 0, 100)
}

func introduceBill(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle, parliament *politics.Parliament, countryID string) {
	template := content.Laws[prng.Intn(len(content.Laws))]
	bill := template
	bill.ID = fmt.Sprintf("%s_bill_%d", countryID, cal.TotalWeeks)
	bill.TemplateID = template.ID
	bill.Name = fmt.Sprintf("%s (%d)", template.Name, cal.Year)
	bill.Stage = politics.LawProposed
	bill.IsPassed = false
	bill.WeeksInStage = 0
	bill.SupportScore = 0
	bill.PlayerSupport = 0
	bill.VotesFor = 0
	bill.VotesAgainst = 0
	bill.IntroducedYear = cal.Year
	bill.PassedYear = 0
	bill.DecidedYear = 0
	bill.PublicSupport = clampInt(template.PublicSupport+prng.IntRange(-10, 10), 5, 95)
	bill.BusinessSupport = clampInt(template.BusinessSupport+prng.IntRange(-10, 10), 5, 95)
	bill.TaxDelta = template.TaxDelta * prng.Float64Range(0.8, 1.2)
	bill.RDSubsidyDelta = template.RDSubsidyDelta * prng.Float64Range(0.8, 1.2)
	bill.MarketBarrierDelta = template.MarketBarrierDelta * prng.Float64Range(0.8, 1.2)
	bill.LaborCostDelta = template.LaborCostDelta * prng.Float64Range(0.8, 1.2)
	if ruling := parliament.GetRulingParty(); ruling != nil {
		bill.SponsorPartyID = ruling.ID
	}
	parliament.ActiveBills = append(parliament.ActiveBills, bill)
	w.Archive.AddNews(cal.String(), "Política",
		fmt.Sprintf("Novo Projeto de Lei: %s", bill.Name),
		fmt.Sprintf("A proposta entrou na pauta do parlamento de %s e percorrerá comissão e plenário.", countryID),
		"Diário do Congresso")
}

// LawTotalsFor returns the aggregated economic deltas passed by a country.
func LawTotalsFor(w *domain.World, countryID string) politics.LawDeltas {
	if w == nil {
		return politics.LawDeltas{}
	}
	if parliament := w.Parliaments[countryID]; parliament != nil {
		return parliament.PassedDeltas()
	}
	return politics.LawDeltas{}
}

// FindBill locates an active bill and its parliament for the lobbying command.
func FindBill(w *domain.World, billID string) (*politics.Law, *politics.Parliament) {
	parlIDs := sortedParliamentIDs(w)
	for _, countryID := range parlIDs {
		parliament := w.Parliaments[countryID]
		if parliament == nil {
			continue
		}
		for i := range parliament.ActiveBills {
			if parliament.ActiveBills[i].ID == billID {
				return &parliament.ActiveBills[i], parliament
			}
		}
	}
	return nil, nil
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

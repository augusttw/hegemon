package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/politics"
	"hegemon/internal/rng"
	"math"
)

// SeedInitialGovernmentTenders ensures politics has actionable economic stakes
// from the first turn instead of waiting for the first quarterly cadence.
func SeedInitialGovernmentTenders(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	if w == nil || cal == nil || content == nil || len(content.Countries) == 0 || len(content.Sectors) == 0 {
		return
	}
	corp := w.GetPlayerCorp()
	if corp != nil && len(corp.Divisions) > 0 {
		appendGovernmentTender(w, cal, prng, content, corp.CountryID, corp.Divisions[0].SectorID)
	}
	for i := 1; i < 3 && i < len(content.Countries); i++ {
		sectorID := content.Sectors[(i*3)%len(content.Sectors)].ID
		if i == 1 {
			sectorID = "defense"
		}
		appendGovernmentTender(w, cal, prng, content, content.Countries[i].ID, sectorID)
	}
}

// ProcessGovernmentProcurement generates quarterly tenders and adjudicates
// expired competitions using only serialized world facts.
func ProcessGovernmentProcurement(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	if w == nil || cal == nil || content == nil {
		return
	}
	if cal.TotalWeeks > 0 && cal.TotalWeeks%13 == 0 && len(content.Countries) > 0 && len(content.Sectors) > 0 {
		cycle := int(cal.TotalWeeks / 13)
		country := content.Countries[cycle%len(content.Countries)]
		sector := content.Sectors[(cycle*5)%len(content.Sectors)]
		appendGovernmentTender(w, cal, prng, content, country.ID, sector.ID)
	}

	for i := range w.GovTenders {
		tender := &w.GovTenders[i]
		if tender.Status != politics.TenderOpen || cal.TotalWeeks < tender.DeadlineWeek {
			continue
		}
		resolveGovernmentTender(w, cal, tender)
	}
}

func appendGovernmentTender(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle, countryID, sectorID string) {
	for i := range w.GovTenders {
		if w.GovTenders[i].Status == politics.TenderOpen && w.GovTenders[i].CountryID == countryID && w.GovTenders[i].SectorID == sectorID {
			return
		}
	}
	countryName := countryID
	for _, country := range content.Countries {
		if country.ID == countryID {
			countryName = country.Name
			break
		}
	}
	sectorName := sectorID
	for _, sector := range content.Sectors {
		if sector.ID == sectorID {
			sectorName = sector.Name
			break
		}
	}
	budget := int64(75000000)
	if market := w.Markets[fmt.Sprintf("%s:%s", countryID, sectorID)]; market != nil {
		budget = int64(float64(market.AnnualMarketSize) * 0.04)
	}
	if budget < 20000000 {
		budget = 20000000
	} else if budget > 500000000 {
		budget = 500000000
	}
	tender := politics.GovTender{
		ID:                 fmt.Sprintf("tender_%s_%s_%d", countryID, sectorID, cal.TotalWeeks),
		Title:              fmt.Sprintf("Programa Nacional de %s — %s", sectorName, countryName),
		SectorID:           sectorID,
		CountryID:          countryID,
		AnnualBudget:       budget,
		ContractYears:      prng.IntRange(2, 5),
		RequiredTechRating: prng.IntRange(55, 82),
		RequiredGovAccess:  prng.IntRange(25, 65),
		CreatedWeek:        cal.TotalWeeks,
		DeadlineWeek:       cal.TotalWeeks + 8,
		Status:             politics.TenderOpen,
		Summary:            fmt.Sprintf("O governo de %s busca capacidade comprovada em %s, ponderando preço, tecnologia, segurança e presença local.", countryName, sectorName),
	}
	w.GovTenders = append([]politics.GovTender{tender}, w.GovTenders...)
}

func resolveGovernmentTender(w *domain.World, cal *calendar.Date, tender *politics.GovTender) {
	var bestBid *politics.TenderBid
	consider := func(candidate politics.TenderBid) {
		corp := w.Corporations[candidate.CorpID]
		if corp == nil || corp.IsBankrupt {
			return
		}
		candidate.FinalScore = scoreGovernmentBid(corp, tender, &candidate)
		if bestBid == nil || candidate.FinalScore > bestBid.FinalScore ||
			(candidate.FinalScore == bestBid.FinalScore && candidate.CorpID < bestBid.CorpID) {
			copy := candidate
			bestBid = &copy
		}
	}

	if tender.PlayerBid != nil {
		consider(*tender.PlayerBid)
	}
	for _, corpID := range sortedCorpIDs(w) {
		if corpID == w.PlayerCorpID {
			continue
		}
		corp := w.Corporations[corpID]
		if corp == nil || corp.IsBankrupt || !operatesInSector(corp.Divisions, tender.SectorID) {
			continue
		}
		strategy := politics.BidBalanced
		priceFactor := 0.94
		techBoost := 7
		spendFactor := 0.008
		if corp.Personality == "Aggressive" {
			strategy, priceFactor, techBoost, spendFactor = politics.BidLean, 0.79, 1, 0.004
		} else if corp.Personality == "Technocrat" || corp.Personality == "Visionary" {
			strategy, priceFactor, techBoost, spendFactor = politics.BidPremium, 1.06, 15, 0.015
		}
		prep := int64(float64(tender.AnnualBudget) * spendFactor)
		if prep > corp.Cash/20 {
			prep = corp.Cash / 20
		}
		if prep > 0 {
			corp.Cash -= prep
		}
		consider(politics.TenderBid{
			CorpID: corp.ID, Strategy: strategy,
			AnnualPrice: int64(float64(tender.AnnualBudget) * priceFactor), PreparationSpend: prep,
			TechnicalOffer: minInt(100, corp.TechRating+techBoost), SubmittedWeek: tender.DeadlineWeek,
		})
	}

	if bestBid == nil {
		tender.Status = politics.TenderExpired
		return
	}
	tender.Status = politics.TenderAwarded
	tender.WinnerCorpID = bestBid.CorpID
	tender.WinningScore = bestBid.FinalScore
	if tender.PlayerBid != nil {
		tender.PlayerBid.FinalScore = scoreGovernmentBid(w.GetPlayerCorp(), tender, tender.PlayerBid)
		tender.PlayerBid.Won = bestBid.CorpID == w.PlayerCorpID
	}
	w.GovContracts = append(w.GovContracts, politics.GovContract{
		ID: tender.ID + "_contract", Title: tender.Title, SectorID: tender.SectorID, CountryID: tender.CountryID,
		AnnualValue: bestBid.AnnualPrice, RequiredTechRating: tender.RequiredTechRating,
		WinnerCorpID: bestBid.CorpID, RemainingYears: tender.ContractYears,
	})
	winnerName := bestBid.CorpID
	if winner := w.Corporations[bestBid.CorpID]; winner != nil {
		winnerName = winner.Name
	}
	if w.Archive != nil {
		w.Archive.AddNews(cal.String(), "Política",
			fmt.Sprintf("%s Vence Licitação em %s", winnerName, tender.CountryID),
			fmt.Sprintf("Contrato de %s por %d anos foi adjudicado com nota %.1f.", tender.Title, tender.ContractYears, bestBid.FinalScore),
			"Diário Oficial Internacional")
	}
}

func scoreGovernmentBid(corp *corporation.Corporation, tender *politics.GovTender, bid *politics.TenderBid) float64 {
	if corp == nil || tender == nil || bid == nil || bid.AnnualPrice <= 0 {
		return 0
	}
	technical := float64(corp.TechRating+bid.TechnicalOffer) / 2.0
	priceScore := float64(tender.AnnualBudget) / float64(bid.AnnualPrice) * 100
	priceScore = math.Max(0, math.Min(120, priceScore))
	presence := 0.0
	for _, division := range corp.Divisions {
		if division.CountryID == tender.CountryID {
			presence = 5
			if division.SectorID == tender.SectorID {
				presence = 10
				break
			}
		}
	}
	preparation := math.Min(5, float64(bid.PreparationSpend)/float64(tender.AnnualBudget)*250)
	score := technical*0.35 + float64(corp.GovAccess)*0.20 + float64(corp.SecurityRating)*0.15 + priceScore*0.20 + presence + preparation
	if corp.TechRating < tender.RequiredTechRating {
		score -= float64(tender.RequiredTechRating-corp.TechRating) * 0.8
	}
	if corp.GovAccess < tender.RequiredGovAccess {
		score -= float64(tender.RequiredGovAccess-corp.GovAccess) * 0.5
	}
	return math.Round(math.Max(0, score)*10) / 10
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

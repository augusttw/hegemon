package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/family"
)

// ProcessHegemonProgression updates the 5 Hegemon Power sub-scores, tier rankings, and grand victory checks.
func ProcessHegemonProgression(w *domain.World, cal *calendar.Date) {
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()
	if player == nil || corp == nil {
		return
	}

	status := &w.HegemonStatus

	// 1. Financial Power Score (0 - 2,000)
	netWorth := w.GetNetWorth(player.ID)
	finScore := int(netWorth / 50000000) // $50M per point
	if corp.Valuation > 0 {
		finScore += int(corp.Valuation / 100000000)
	}
	if corp.Cash > 0 {
		finScore += int(corp.Cash / 50000000)
	}
	if finScore > 2000 {
		finScore = 2000
	}
	status.FinancialScore = finScore

	// 2. Market Dominance Score (0 - 2,000)
	mktScore := len(corp.Divisions) * 150
	leadingSectorsCount := 0
	for _, m := range w.Markets {
		if m.MarketShares[corp.ID] >= 35.0 {
			leadingSectorsCount++
			mktScore += 250
		}
	}
	if mktScore > 2000 {
		mktScore = 2000
	}
	status.MarketPowerScore = mktScore

	// 3. Political Clout & Statecraft (0 - 2,000)
	polScore := corp.GovAccess * 12
	countryID := corp.CountryID
	if parl := w.Parliaments[countryID]; parl != nil {
		for _, p := range parl.Parties {
			if p.InPower {
				polScore += int(p.CorporateAffinity * 5)
			}
		}
	}
	for _, outlet := range w.MediaHouses {
		if outlet.OwnerCorpID == corp.ID {
			polScore += outlet.AudienceReach * 5
		}
	}
	if polScore > 2000 {
		polScore = 2000
	}
	status.PoliticalClout = polScore

	// 4. Intelligence & Covert Mastery (0 - 2,000)
	intelScore := corp.CounterIntelRating * 10
	if agency := w.GetPlayerIntel(); agency != nil {
		intelScore += int(agency.WeeklyBudget / 500000)
		intelScore += len(agency.Dossiers) * 50
	}
	intelScore += len(w.CovertHeistReports) * 100
	if intelScore > 2000 {
		intelScore = 2000
	}
	status.IntelPowerScore = intelScore

	// 5. Dynastic Power & Lineage (0 - 2,000)
	dynScore := 0
	if fam != nil {
		dynScore = fam.Prestige * 10
		dynScore += int(fam.TrustFundCash / 50000000)
		dynScore += fam.GenerationsCount * 200
		if fam.Holding != nil {
			dynScore += 300
		}
		dynScore += len(fam.MemberIDs) * 50
	}
	if dynScore > 2000 {
		dynScore = 2000
	}
	status.DynasticScore = dynScore

	// Total Power Score (0 - 10,000)
	totalScore := finScore + mktScore + polScore + intelScore + dynScore
	status.PowerScore = totalScore

	// 6. Tier Progression & Milestone Promotion
	oldTier := status.CurrentTier
	newTier := campaign.TierVentureOperator
	switch {
	case totalScore >= 7500:
		newTier = campaign.TierShadowHegemon
	case totalScore >= 4200:
		newTier = campaign.TierTransnationalSyndicate
	case totalScore >= 1800:
		newTier = campaign.TierNationalTitan
	case totalScore >= 600:
		newTier = campaign.TierMarketDisruptor
	default:
		newTier = campaign.TierVentureOperator
	}

	if newTier > oldTier {
		status.CurrentTier = newTier
		w.Archive.AddNews(cal.String(), "Ascensão Hegemônica",
			fmt.Sprintf("Marco Histórico: %s Ascende ao Nível %s", corp.Name, newTier.Title()),
			"A expansão vertiginosa do conglomerado reconfigura o equilíbrio de poder corporativo global.", "Financial Times")

		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Elevação de Tier",
			fmt.Sprintf("Seu império alcançou o posto de %s (Score: %d).", newTier.Title(), totalScore), "Poder")
	}

	// 7. Check 4 Grand Victory Conditions
	checkVictoryConditions(w, status, corp, fam, leadingSectorsCount, cal)
}

func checkVictoryConditions(w *domain.World, status *campaign.HegemonStatus, corp *corporation.Corporation, fam *family.Family, leadingSectorsCount int, cal *calendar.Date) {
	hasVictory := func(v campaign.VictoryType) bool {
		for _, av := range status.AchievedVictories {
			if av == v {
				return true
			}
		}
		return false
	}

	// 1. Monopoly Victory: Dominating >= 60% in at least 3 sectors
	if leadingSectorsCount >= 3 && !hasVictory(campaign.VictoryMonopoly) {
		status.AchievedVictories = append(status.AchievedVictories, campaign.VictoryMonopoly)
		status.IsGlobalVictory = true
		status.VictoryReason = "Hegemonia Monopolista Consolidada: Controle de mais de 60% em 3 mercados estratégicos."
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "VITÓRIA HISTÓRICA: MONOPÓLIO",
			"O império subjugou os mercados globais e estabeleceu um monopólio indisputável.", "Triunfo")
	}

	// 2. Dynastic Sovereign Victory: 3+ generations, holding established, wealth > $50B
	if fam != nil && fam.GenerationsCount >= 3 && fam.Holding != nil && fam.TrustFundCash >= 50000000000 && !hasVictory(campaign.VictoryDynasty) {
		status.AchievedVictories = append(status.AchievedVictories, campaign.VictoryDynasty)
		status.IsGlobalVictory = true
		status.VictoryReason = "Soberania Dinástica Perpétua: Três gerações ininterruptas governando um fundo de $50B+ imune a tributos."
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "VITÓRIA HISTÓRICA: DINASTIA",
			"A Casa consolidou uma linhagem aristocrática perpétua de poder inabalável.", "Triunfo")
	}

	// 3. Technological Singularity: 8+ technologies + tech rating >= 95
	if len(corp.UnlockedTechIDs) >= 8 && corp.TechRating >= 95 && !hasVictory(campaign.VictorySingularity) {
		status.AchievedVictories = append(status.AchievedVictories, campaign.VictorySingularity)
		status.IsGlobalVictory = true
		status.VictoryReason = "Singularidade Tecnológica Atingida: Patentes exclusivas de IA Geral e Computação Quântica implantadas."
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "VITÓRIA HISTÓRICA: SINGULARIDADE",
			"Seu conglomerado ultrapassou a fronteira humana e controla a tecnologia definidora da era.", "Triunfo")
	}

	// 4. Shadow Oligarchy (Deep State): 2+ media houses + GovAccess >= 90 + Parliamentary Affinity >= 80
	ownedMediaCount := 0
	for _, outlet := range w.MediaHouses {
		if outlet.OwnerCorpID == corp.ID {
			ownedMediaCount++
		}
	}
	if ownedMediaCount >= 2 && corp.GovAccess >= 90 && !hasVictory(campaign.VictoryShadowOligarch) {
		status.AchievedVictories = append(status.AchievedVictories, campaign.VictoryShadowOligarch)
		status.IsGlobalVictory = true
		status.VictoryReason = "Oligarquia Total & Estado Paralelo: Controle da imprensa nacional, do parlamento e das agências regulatórias."
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "VITÓRIA HISTÓRICA: ESTADO PARALELO",
			"Os governos se curvam às diretrizes do seu conselho executivo. Você é a lei.", "Triunfo")
	}
}

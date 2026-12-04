package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"math"
	"sort"
)

// TickMergerDeals advances diligence, financing, regulatory review, closing
// and integration. No acquisition becomes an instant stat transfer.
func TickMergerDeals(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w.MergerDeals == nil {
		w.MergerDeals = make(map[string]*corporation.MergerDeal)
	}
	dealIDs := make([]string, 0, len(w.MergerDeals))
	for id := range w.MergerDeals {
		dealIDs = append(dealIDs, id)
	}
	sort.Strings(dealIDs)
	for _, dealID := range dealIDs {
		deal := w.MergerDeals[dealID]
		if deal == nil || deal.Stage == corporation.MergerCompleted || deal.Stage == corporation.MergerFailed {
			continue
		}
		acquirer := w.Corporations[deal.AcquirerCorpID]
		target := w.Corporations[deal.TargetCorpID]
		if acquirer == nil || target == nil || acquirer.IsBankrupt || target.IsBankrupt {
			failDeal(deal, "uma das partes entrou em insolvência durante a transação")
			continue
		}

		if deal.Stage == corporation.MergerIntegration {
			advanceIntegration(w, cal, prng, deal, acquirer, target)
			continue
		}
		deal.StageWeeksRemaining--
		if deal.StageWeeksRemaining > 0 {
			continue
		}

		switch deal.Stage {
		case corporation.MergerDueDiligence:
			finishDiligence(w, cal, prng, deal, acquirer, target)
		case corporation.MergerFinancing:
			finishFinancing(w, deal, acquirer)
		case corporation.MergerRegulatory:
			finishRegulatoryReview(w, cal, prng, deal, acquirer, target)
		case corporation.MergerShareholder:
			finishShareholderVote(w, cal, prng, deal, acquirer, target)
		}
	}
}

func finishDiligence(w *domain.World, cal *calendar.Date, prng *rng.PRNG, deal *corporation.MergerDeal, acquirer, target *corporation.Corporation) {
	quality := 45 + prng.IntRange(-8, 12)
	if cfo := w.People[acquirer.CFO_ID]; cfo != nil {
		quality += (cfo.Attributes.Finance - 50) / 2
	}
	if agency := w.IntelAgencies[acquirer.ID]; agency != nil {
		quality += len(agency.Dossiers) * 2
	}
	if acquirer.MAEdge > 0 {
		quality += acquirer.MAEdge / 4
		acquirer.MAEdge = 0
	}
	deal.DiligenceQuality = int(clampFloat(float64(quality), 5, 100))
	liabilityBase := int64(float64(target.TotalDebt+target.Valuation/10) * prng.Float64Range(0, 0.22))
	deal.HiddenLiabilities = liabilityBase
	if deal.DiligenceQuality >= 70 && liabilityBase > 0 {
		deal.OfferValue -= liabilityBase * int64(deal.DiligenceQuality) / 100
		if deal.OfferValue < target.Valuation {
			deal.OfferValue = target.Valuation
		}
		w.Archive.AddNews(cal.String(), "M&A", fmt.Sprintf("Auditoria Reduz Preço da Oferta por %s", target.Name), "Passivos e obrigações fora do balanço foram identificados antes da assinatura definitiva.", "DealBook")
	}
	deal.CashPortion = deal.OfferValue * 35 / 100
	deal.DebtPortion = deal.OfferValue - deal.CashPortion
	deal.Stage = corporation.MergerFinancing
	deal.StageWeeksRemaining = 4
}

func finishFinancing(w *domain.World, deal *corporation.MergerDeal, acquirer *corporation.Corporation) {
	if acquirer.Cash < deal.CashPortion {
		failDeal(deal, "caixa insuficiente para a parcela de recursos próprios")
		return
	}
	postDebtRatio := float64(acquirer.TotalDebt+deal.DebtPortion) / math.Max(float64(acquirer.FundamentalValue), 1)
	if postDebtRatio > 1.35 {
		failDeal(deal, "sindicância bancária recusou alavancagem excessiva")
		return
	}
	rate := 0.055 + postDebtRatio*0.06
	acquirer.DebtFacilities = append(acquirer.DebtFacilities, corporation.DebtLine{
		ID: fmt.Sprintf("debt_ma_%s", deal.ID), CreditorName: "Sindicato Global de Aquisições",
		Principal: deal.DebtPortion, InterestRate: rate, MaturityWeeks: 364, CreditRating: "Acquisition Finance",
	})
	acquirer.Cash += deal.DebtPortion
	acquirer.RecalculateDebtTotal()
	deal.Stage = corporation.MergerRegulatory
	deal.StageWeeksRemaining = 8 + deal.AntitrustRisk/10
}

func finishRegulatoryReview(w *domain.World, cal *calendar.Date, prng *rng.PRNG, deal *corporation.MergerDeal, acquirer, target *corporation.Corporation) {
	effectiveRisk := deal.AntitrustRisk - acquirer.GovAccess/3
	if salience := w.IssueSalience[target.CountryID]; salience != nil {
		effectiveRisk += salience.TechMonopolies / 4
	}
	if effectiveRisk >= 72 && prng.Chance(float64(effectiveRisk)/130) {
		if sector := overlappingSector(acquirer, target); sector != "" && effectiveRisk < 92 {
			deal.RequiredDivestSector = sector
			w.Archive.AddNews(cal.String(), "Antitruste", fmt.Sprintf("Regulador Impõe Remédio Estrutural à Compra de %s", target.Name), fmt.Sprintf("A operação poderá prosseguir somente com a venda da divisão de %s.", sector), "Competition Authority")
		} else {
			failDeal(deal, "autoridade antitruste bloqueou concentração econômica")
			return
		}
	}
	deal.Stage = corporation.MergerShareholder
	deal.StageWeeksRemaining = 4
}

func finishShareholderVote(w *domain.World, cal *calendar.Date, prng *rng.PRNG, deal *corporation.MergerDeal, acquirer, target *corporation.Corporation) {
	acceptance := 45.0 + deal.OfferPremiumPct*120 + float64(50-target.MarketSentiment)*0.25
	if target.IsPubliclyTraded && acceptance+prng.Float64Range(-12, 12) < 50 {
		failDeal(deal, "acionistas da companhia-alvo rejeitaram o prêmio oferecido")
		return
	}
	if acquirer.Cash < deal.OfferValue {
		failDeal(deal, "financiamento não permaneceu disponível até o fechamento")
		return
	}
	acquirer.Cash -= deal.OfferValue
	settleAcquiredShorts(w, target)
	distributeAcquisitionProceeds(w, target, deal.OfferValue)
	target.CapTable = map[string]int64{acquirer.ID: target.TotalShares}
	target.ParentCorpID = acquirer.ID
	target.IsPubliclyTraded = false
	target.ShortInterestShares = 0
	if deal.HiddenLiabilities > 0 {
		target.DebtFacilities = append(target.DebtFacilities, corporation.DebtLine{ID: "legacy_" + deal.ID, CreditorName: "Passivos Herdados da Aquisição", Principal: deal.HiddenLiabilities, InterestRate: 0.08, MaturityWeeks: 208, CreditRating: "Legacy"})
		target.RecalculateDebtTotal()
	}
	if deal.RequiredDivestSector != "" {
		divestRequiredDivision(w, target, deal.RequiredDivestSector)
	}
	deal.Stage = corporation.MergerIntegration
	deal.StageWeeksRemaining = 52
	w.Archive.AddNews(cal.String(), "M&A", fmt.Sprintf("%s Conclui Aquisição de %s", acquirer.Name, target.Name), fmt.Sprintf("Transação de $%dM entra agora em integração operacional e cultural.", deal.OfferValue/1_000_000), "Global Deal Journal")
}

func settleAcquiredShorts(w *domain.World, target *corporation.Corporation) {
	remaining := make([]corporation.ShortPosition, 0, len(w.ShortPositions))
	for _, position := range w.ShortPositions {
		if position.CorpID != target.ID {
			remaining = append(remaining, position)
			continue
		}
		liability := int64(float64(position.Shares) * target.SharePrice)
		refund := position.Collateral - liability
		if refund > 0 {
			creditEntity(w, position.OwnerID, refund)
		}
	}
	w.ShortPositions = remaining
	target.ShortInterestShares = 0
}

func advanceIntegration(w *domain.World, cal *calendar.Date, prng *rng.PRNG, deal *corporation.MergerDeal, acquirer, target *corporation.Corporation) {
	cooSkill := 60
	if coo := w.People[acquirer.COO_ID]; coo != nil {
		cooSkill = coo.Attributes.Administration
	}
	weeklyProgress := 1.0 + float64(cooSkill+deal.CultureCompatibility-120)/120
	weeklyProgress = clampFloat(weeklyProgress, 0.25, 2.2)
	deal.IntegrationProgress = clampFloat(deal.IntegrationProgress+weeklyProgress, 0, 100)
	deal.RealizedSynergyAnnual = int64(float64(deal.TargetSynergyAnnual) * deal.IntegrationProgress / 100)
	acquirer.WeeklyRevenue += deal.RealizedSynergyAnnual / 52
	deal.StageWeeksRemaining--
	if deal.CultureCompatibility < 45 && prng.Chance(0.012) {
		for _, executiveID := range []string{target.CFO_ID, target.COO_ID, target.CTO_ID} {
			if executive := w.People[executiveID]; executive != nil && executive.EmployerCorpID == target.ID {
				executive.EmployerCorpID = ""
				executive.Role = person.RoleUnemployed
				w.ExecutiveMarket = append(w.ExecutiveMarket, executive.ID)
				w.Archive.AddNews(cal.String(), "Integração Corporativa", fmt.Sprintf("%s Deixa %s Durante Integração", executive.FullName(), target.Name), "Choque cultural e perda de autonomia provocaram a saída de uma liderança-chave.", "Executive Wire")
				break
			}
		}
	}
	if deal.IntegrationProgress >= 100 || deal.StageWeeksRemaining <= 0 {
		deal.Stage = corporation.MergerCompleted
		deal.IntegrationProgress = 100
		deal.RealizedSynergyAnnual = deal.TargetSynergyAnnual
		w.Archive.AddNews(cal.String(), "M&A", fmt.Sprintf("Integração de %s é Concluída", target.Name), fmt.Sprintf("Sinergias anuais realizadas alcançam $%dM.", deal.RealizedSynergyAnnual/1_000_000), "Integration Review")
	}
}

func distributeAcquisitionProceeds(w *domain.World, target *corporation.Corporation, total int64) {
	holders := make([]string, 0, len(target.CapTable))
	for holder := range target.CapTable {
		holders = append(holders, holder)
	}
	sort.Strings(holders)
	for _, holder := range holders {
		payout := int64(float64(total) * float64(target.CapTable[holder]) / float64(target.TotalShares))
		creditEntity(w, holder, payout)
		if fund := w.InstitutionalFunds[holder]; fund != nil {
			delete(fund.Holdings, target.ID)
		}
	}
}

func divestRequiredDivision(w *domain.World, target *corporation.Corporation, sectorID string) {
	for i, division := range target.Divisions {
		if division.SectorID != sectorID {
			continue
		}
		for _, corpID := range sortedCorpIDs(w) {
			buyer := w.Corporations[corpID]
			if buyer == nil || buyer.ID == target.ID || buyer.ID == target.ParentCorpID || buyer.IsBankrupt {
				continue
			}
			base := division.TrailingRevenue
			if base <= 0 {
				base = division.AnnualCapacity
			}
			price := int64(float64(base) * 1.2)
			if price < 1_000_000 {
				price = 1_000_000
			}
			if buyer.Cash >= price {
				buyer.Cash -= price
				target.Cash += price
				division.CorpID = buyer.ID
				buyer.AddDivision(division)
				target.Divisions = append(target.Divisions[:i], target.Divisions[i+1:]...)
				return
			}
		}
	}
}

func overlappingSector(a, b *corporation.Corporation) string {
	for _, left := range a.Divisions {
		for _, right := range b.Divisions {
			if left.SectorID == right.SectorID {
				return left.SectorID
			}
		}
	}
	return ""
}

func failDeal(deal *corporation.MergerDeal, reason string) {
	deal.Stage = corporation.MergerFailed
	deal.FailureReason = reason
	deal.StageWeeksRemaining = 0
}

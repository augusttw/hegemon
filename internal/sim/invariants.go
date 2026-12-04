package sim

import (
	"fmt"
	"hegemon/internal/domain"
	"math"
)

// ValidateInvariants enforces strict mathematical, logical, and entity sanity checks.
func ValidateInvariants(w *domain.World) error {
	// 1. Validate People
	for id, p := range w.People {
		if p == nil {
			return fmt.Errorf("invariant violation: nil person pointer for key %s", id)
		}
		if p.Age < 0 {
			return fmt.Errorf("invariant violation: person %s has negative age: %d", p.FullName(), p.Age)
		}
		if !p.IsAlive {
			for _, corp := range w.Corporations {
				if corp.CEO_ID == p.ID || corp.CFO_ID == p.ID || corp.COO_ID == p.ID || corp.CTO_ID == p.ID {
					return fmt.Errorf("invariant violation: deceased person %s still holds an executive seat at %s", p.FullName(), corp.Name)
				}
				for _, director := range corp.Board {
					if director.PersonID == p.ID || director.RepresentingID == p.ID {
						return fmt.Errorf("invariant violation: deceased person %s is still on the board of %s", p.FullName(), corp.Name)
					}
				}
				for _, division := range corp.Divisions {
					if division.ManagerPersonID == p.ID {
						return fmt.Errorf("invariant violation: deceased person %s still manages %s", p.FullName(), division.Name)
					}
				}
			}
			for _, parliament := range w.Parliaments {
				if parliament.PrimeMinisterPersonID == p.ID {
					return fmt.Errorf("invariant violation: deceased person %s is still prime minister", p.FullName())
				}
				for _, party := range parliament.Parties {
					if party.LeaderPersonID == p.ID {
						return fmt.Errorf("invariant violation: deceased person %s still leads a political party", p.FullName())
					}
				}
			}
		}
		if p.Contract != nil {
			if p.Contract.AnnualSalary < 0 || p.Contract.RemainingWeeks < 0 || p.Contract.Morale < 0 || p.Contract.Morale > 100 {
				return fmt.Errorf("invariant violation: invalid employment contract for %s", p.FullName())
			}
			if p.Contract.CorpID != "" && w.Corporations[p.Contract.CorpID] == nil {
				return fmt.Errorf("invariant violation: executive %s references missing employer %s", p.FullName(), p.Contract.CorpID)
			}
		}
	}

	// 2. Validate Corporations
	for id, c := range w.Corporations {
		if c == nil {
			return fmt.Errorf("invariant violation: nil corporation pointer for key %s", id)
		}
		if math.IsNaN(c.SharePrice) || math.IsInf(c.SharePrice, 0) {
			return fmt.Errorf("invariant violation: corp %s has NaN/Inf share price", c.Name)
		}
		if c.Valuation < 0 {
			return fmt.Errorf("invariant violation: corp %s has negative valuation: %d", c.Name, c.Valuation)
		}
		if c.TotalShares < 0 {
			return fmt.Errorf("invariant violation: corp %s has negative total shares", c.Name)
		}
		if c.FundamentalValue < 0 || math.IsNaN(c.Volatility) || math.IsInf(c.Volatility, 0) || c.Volatility < 0 {
			return fmt.Errorf("invariant violation: corp %s has invalid capital-market fundamentals", c.Name)
		}
		if math.IsNaN(c.MarketSentiment) || c.MarketSentiment < 0 || c.MarketSentiment > 100 {
			return fmt.Errorf("invariant violation: corp %s has invalid market sentiment %.2f", c.Name, c.MarketSentiment)
		}
		if c.ShortInterestShares < 0 || c.ShortInterestShares > c.TotalShares {
			return fmt.Errorf("invariant violation: corp %s has invalid short interest %d", c.Name, c.ShortInterestShares)
		}
		for _, quote := range c.PriceHistory {
			if quote.Close < 0.01 || math.IsNaN(quote.Close) || math.IsInf(quote.Close, 0) || quote.Volume < 0 {
				return fmt.Errorf("invariant violation: corp %s has invalid equity quote", c.Name)
			}
		}

		// Cap table shares check
		var totalCapShares int64
		for holder, shares := range c.CapTable {
			if shares < 0 {
				return fmt.Errorf("invariant violation: corp %s has negative cap table shares for %s: %d", c.Name, holder, shares)
			}
			totalCapShares += shares
		}
		if c.TotalShares > 0 && totalCapShares != c.TotalShares {
			return fmt.Errorf("invariant violation: corp %s cap table sum (%d) does not match total shares (%d)",
				c.Name, totalCapShares, c.TotalShares)
		}
	}

	// 2b. Validate division uniqueness: a division belongs to exactly one corp.
	divisionOwners := make(map[string]string)
	for id, c := range w.Corporations {
		if c == nil {
			continue
		}
		for _, d := range c.Divisions {
			if d.CorpID != "" && d.CorpID != id {
				return fmt.Errorf("invariant violation: division %s of %s claims owner %s", d.ID, c.Name, d.CorpID)
			}
			if owner, seen := divisionOwners[d.ID]; seen && d.ID != "" {
				return fmt.Errorf("invariant violation: division %s duplicated in %s and %s", d.ID, owner, c.Name)
			}
			divisionOwners[d.ID] = c.Name
		}
	}

	if w.RelatedPartyRisk < 0 || w.RelatedPartyRisk > 100 {
		return fmt.Errorf("invariant violation: related party risk out of range: %d", w.RelatedPartyRisk)
	}
	if w.EmbezzledTotal < 0 {
		return fmt.Errorf("invariant violation: negative embezzled total")
	}
	if w.CriminalCase != nil {
		cc := w.CriminalCase
		if cc.Evidence < 0 || cc.Evidence > 100 || cc.DefenseQuality < 0 || cc.DefenseQuality > 100 {
			return fmt.Errorf("invariant violation: criminal evidence/defense out of range")
		}
		if cc.JailedWeeksRemain < 0 || cc.ExileWeeksRemain < 0 || cc.Fine < 0 {
			return fmt.Errorf("invariant violation: negative criminal case fields")
		}
	}
	for _, contract := range w.IntercompanyContracts {
		if w.Corporations[contract.BuyerCorpID] == nil || w.Corporations[contract.SellerCorpID] == nil {
			return fmt.Errorf("invariant violation: intercompany contract %s references a missing corporation", contract.ID)
		}
		if contract.WeeklyAmount < 0 || contract.RemainingWeeks < 0 || contract.TotalWeeks < 0 {
			return fmt.Errorf("invariant violation: invalid intercompany contract %s", contract.ID)
		}
	}
	if fam := w.GetPlayerFamily(); fam != nil && fam.SlushFundCash < 0 {
		return fmt.Errorf("invariant violation: negative family slush fund")
	}

	// 3. Validate finite institutional portfolios and exchange liabilities.
	for fundID, fund := range w.InstitutionalFunds {
		if fund == nil || fund.Cash < 0 {
			return fmt.Errorf("invariant violation: invalid institutional fund %s", fundID)
		}
		for corpID, shares := range fund.Holdings {
			corp := w.Corporations[corpID]
			if corp == nil || shares < 0 || corp.CapTable[fundID] != shares {
				return fmt.Errorf("invariant violation: fund %s holding mismatch in %s", fundID, corpID)
			}
		}
	}
	for _, order := range w.StockOrders {
		if order.Shares <= 0 || order.LimitPrice < 0.01 || w.Corporations[order.CorpID] == nil {
			return fmt.Errorf("invariant violation: invalid stock order %s", order.ID)
		}
	}
	shortTotals := make(map[string]int64)
	for _, position := range w.ShortPositions {
		if position.Shares <= 0 || position.EntryPrice < 0.01 || position.Collateral < 0 || w.Corporations[position.CorpID] == nil {
			return fmt.Errorf("invariant violation: invalid short position in %s", position.CorpID)
		}
		shortTotals[position.CorpID] += position.Shares
	}
	for corpID, shares := range shortTotals {
		if w.Corporations[corpID].ShortInterestShares != shares {
			return fmt.Errorf("invariant violation: short interest mismatch in %s", corpID)
		}
	}

	// 4. Validate Markets
	for key, m := range w.Markets {
		if m == nil {
			return fmt.Errorf("invariant violation: nil market pointer for key %s", key)
		}
		if m.AnnualMarketSize < 0 {
			return fmt.Errorf("invariant violation: market %s has negative annual size", key)
		}
		if math.IsNaN(m.GrowthRate) || math.IsInf(m.GrowthRate, 0) {
			return fmt.Errorf("invariant violation: market %s has NaN/Inf growth rate", key)
		}

		if len(m.MarketShares) > 0 {
			var sumShares float64
			for corpID, share := range m.MarketShares {
				if math.IsNaN(share) || math.IsInf(share, 0) {
					return fmt.Errorf("invariant violation: market %s has NaN share for %s", key, corpID)
				}
				if share < 0 {
					return fmt.Errorf("invariant violation: market %s has negative share for %s: %f", key, corpID, share)
				}
				sumShares += share
			}
			if math.Abs(sumShares-100.0) > 1.5 {
				return fmt.Errorf("invariant violation: market %s shares sum to %.2f%% (expected 100%%)", key, sumShares)
			}
		}
	}

	// 5. Validate Economies
	for id, econ := range w.Economies {
		if econ == nil {
			return fmt.Errorf("invariant violation: nil economy pointer for key %s", id)
		}
		if math.IsNaN(econ.InflationRate) || math.IsInf(econ.InflationRate, 0) {
			return fmt.Errorf("invariant violation: economy %s has NaN/Inf inflation", id)
		}
		if math.IsNaN(econ.CentralBankRate) || math.IsInf(econ.CentralBankRate, 0) {
			return fmt.Errorf("invariant violation: economy %s has NaN/Inf central bank rate", id)
		}
		if econ.GDP < 0 {
			return fmt.Errorf("invariant violation: economy %s has negative GDP: %d", id, econ.GDP)
		}
	}

	// 6. Validate public procurement references and finite values.
	for _, tender := range w.GovTenders {
		if tender.AnnualBudget < 0 || math.IsNaN(tender.WinningScore) || math.IsInf(tender.WinningScore, 0) {
			return fmt.Errorf("invariant violation: invalid tender economics for %s", tender.ID)
		}
		if tender.PlayerBid != nil {
			if _, exists := w.Corporations[tender.PlayerBid.CorpID]; !exists {
				return fmt.Errorf("invariant violation: tender %s bid references missing corporation %s", tender.ID, tender.PlayerBid.CorpID)
			}
			if tender.PlayerBid.AnnualPrice < 0 || tender.PlayerBid.PreparationSpend < 0 || math.IsNaN(tender.PlayerBid.FinalScore) {
				return fmt.Errorf("invariant violation: invalid player bid economics for tender %s", tender.ID)
			}
		}
		if tender.WinnerCorpID != "" {
			if _, exists := w.Corporations[tender.WinnerCorpID]; !exists {
				return fmt.Errorf("invariant violation: tender %s winner %s does not exist", tender.ID, tender.WinnerCorpID)
			}
		}
	}
	for _, contract := range w.GovContracts {
		if contract.AnnualValue < 0 || contract.RemainingYears < 0 {
			return fmt.Errorf("invariant violation: invalid government contract economics for %s", contract.ID)
		}
		if contract.WinnerCorpID != "" {
			if _, exists := w.Corporations[contract.WinnerCorpID]; !exists {
				return fmt.Errorf("invariant violation: government contract %s winner %s does not exist", contract.ID, contract.WinnerCorpID)
			}
		}
	}

	// 7. Validate media ownership, economics and bounded public agenda.
	for id, outlet := range w.MediaHouses {
		if outlet == nil || outlet.Valuation < 0 || outlet.Cash < 0 || outlet.AudienceReach < 0 || outlet.AudienceReach > 100 || outlet.Credibility < 0 || outlet.Credibility > 100 {
			return fmt.Errorf("invariant violation: invalid media house %s", id)
		}
		if outlet.OwnerCorpID != "" && w.Corporations[outlet.OwnerCorpID] == nil {
			return fmt.Errorf("invariant violation: media house %s has missing owner %s", id, outlet.OwnerCorpID)
		}
	}
	for _, campaign := range w.MediaCampaigns {
		if campaign.WeeklyBudget < 0 || campaign.RemainingWeeks < 0 || w.Corporations[campaign.CorpID] == nil || w.MediaHouses[campaign.MediaHouseID] == nil {
			return fmt.Errorf("invariant violation: invalid media campaign %s", campaign.ID)
		}
	}
	for countryID, salience := range w.IssueSalience {
		if salience == nil || salience.LivingCosts < 0 || salience.LivingCosts > 100 || salience.JobSecurity < 0 || salience.JobSecurity > 100 || salience.TechMonopolies < 0 || salience.TechMonopolies > 100 || salience.NationalDefense < 0 || salience.NationalDefense > 100 || salience.Healthcare < 0 || salience.Healthcare > 100 || salience.Corruption < 0 || salience.Corruption > 100 || salience.GreenTransition < 0 || salience.GreenTransition > 100 {
			return fmt.Errorf("invariant violation: invalid issue salience in %s", countryID)
		}
	}

	// 8. Validate physical supply, inventories and contract references.
	for id, node := range w.SupplyChains {
		if node == nil || node.GlobalSupplyIndex < 0 || node.GlobalSupplyIndex > 1.01 || node.AvailableUnits < -0.001 || node.SpotPricePerUnit < 0 || math.IsNaN(node.AvailableUnits) {
			return fmt.Errorf("invariant violation: invalid supply node %s", id)
		}
	}
	for _, contract := range w.SupplyContracts {
		if contract.WeeklyUnits < 0 || contract.UnitPrice < 0 || contract.RemainingWeeks < 0 || contract.Reliability < 0 || contract.Reliability > 1 || w.Corporations[contract.BuyerCorpID] == nil || w.Corporations[contract.SupplierCorpID] == nil || w.SupplyChains[contract.InputSectorID] == nil {
			return fmt.Errorf("invariant violation: invalid supply contract %s", contract.ID)
		}
	}
	for _, corp := range w.Corporations {
		for _, div := range corp.Divisions {
			if div.CapacityUtilization < 0 || div.CapacityUtilization > 100 || math.IsNaN(div.CapacityUtilization) {
				return fmt.Errorf("invariant violation: invalid capacity utilization in %s", div.ID)
			}
			for input, units := range div.InputInventory {
				if units < -0.001 || math.IsNaN(units) {
					return fmt.Errorf("invariant violation: negative inventory %s in %s", input, div.ID)
				}
			}
		}
	}
	for _, candidateID := range w.ExecutiveMarket {
		candidate := w.People[candidateID]
		if candidate == nil || !candidate.IsAlive || candidate.EmployerCorpID != "" {
			return fmt.Errorf("invariant violation: invalid executive-market candidate %s", candidateID)
		}
	}
	for id, deal := range w.MergerDeals {
		if deal == nil || w.Corporations[deal.AcquirerCorpID] == nil || w.Corporations[deal.TargetCorpID] == nil || deal.AcquirerCorpID == deal.TargetCorpID || deal.OfferValue < 0 || deal.IntegrationProgress < 0 || deal.IntegrationProgress > 100 || math.IsNaN(deal.IntegrationProgress) {
			return fmt.Errorf("invariant violation: invalid merger deal %s", id)
		}
	}
	for id, corp := range w.Corporations {
		if corp.ParentCorpID != "" && (corp.ParentCorpID == id || w.Corporations[corp.ParentCorpID] == nil) {
			return fmt.Errorf("invariant violation: invalid corporate parent for %s", id)
		}
	}
	for id, fam := range w.Families {
		if fam == nil || fam.EstateTaxesPaid < 0 {
			return fmt.Errorf("invariant violation: invalid family %s", id)
		}
		if fam.Holding != nil {
			if w.People[fam.Holding.ChairPersonID] == nil || fam.Holding.GovernanceCohesion < 0 || fam.Holding.GovernanceCohesion > 100 {
				return fmt.Errorf("invariant violation: invalid holding governance for %s", id)
			}
		}
		for _, branch := range fam.Branches {
			if w.People[branch.FounderPersonID] == nil || branch.Loyalty < 0 || branch.Loyalty > 100 || branch.Ambition < 0 || branch.Ambition > 100 {
				return fmt.Errorf("invariant violation: invalid family branch %s", branch.ID)
			}
		}
		for _, contract := range fam.MarriageContracts {
			if w.People[contract.PersonAID] == nil || w.People[contract.PersonBID] == nil || contract.SpouseInheritancePct < 0 || contract.SpouseInheritancePct > 1 {
				return fmt.Errorf("invariant violation: invalid marriage contract in %s", id)
			}
		}
	}
	if w.InsiderTradingRisk < 0 || w.InsiderTradingRisk > 100 || w.Tutorial.Step < 0 {
		return fmt.Errorf("invariant violation: invalid player guidance state")
	}
	for _, alert := range w.StrategicAlerts {
		if alert.ID == "" || math.IsNaN(alert.CurrentValue) || math.IsInf(alert.CurrentValue, 0) {
			return fmt.Errorf("invariant violation: invalid strategic alert %s", alert.ID)
		}
	}

	return nil
}

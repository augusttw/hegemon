package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/rng"
	"math"
	"sort"
)

const maxEquityHistoryWeeks = 260

// InitializeCapitalMarkets seeds finite institutional investors and the first
// market tape entry. It is also safe to call for migrated save games.
func InitializeCapitalMarkets(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w.InstitutionalFunds == nil {
		w.InstitutionalFunds = make(map[string]*corporation.InstitutionalFund)
	}
	if w.StockOrders == nil {
		w.StockOrders = make([]corporation.StockOrder, 0)
	}
	if w.ShortPositions == nil {
		w.ShortPositions = make([]corporation.ShortPosition, 0)
	}

	if len(w.InstitutionalFunds) == 0 {
		funds := []*corporation.InstitutionalFund{
			{ID: "fund_atlas_value", Name: "Atlas Value Partners", CountryID: "country_seraphis", Strategy: corporation.FundValue, Cash: 18_000_000_000, Holdings: make(map[string]int64), RiskTolerance: 0.35, Activism: 45},
			{ID: "fund_nova_growth", Name: "Nova Frontier Capital", CountryID: "country_aethelgard", Strategy: corporation.FundGrowth, Cash: 22_000_000_000, Holdings: make(map[string]int64), RiskTolerance: 0.82, Activism: 35},
			{ID: "fund_citadel_activist", Name: "Citadel Governance Fund", CountryID: "country_vandoria", Strategy: corporation.FundActivist, Cash: 14_000_000_000, Holdings: make(map[string]int64), RiskTolerance: 0.58, Activism: 92},
			{ID: "fund_oryx_sovereign", Name: "Oryx Strategic Reserve", CountryID: "country_oryx", Strategy: corporation.FundSovereign, Cash: 35_000_000_000, Holdings: make(map[string]int64), RiskTolerance: 0.48, Activism: 70},
		}
		for _, fund := range funds {
			w.InstitutionalFunds[fund.ID] = fund
		}

		corpIDs := sortedCorpIDs(w)
		for _, corpID := range corpIDs {
			corp := w.Corporations[corpID]
			if corp == nil || !corp.IsPubliclyTraded || corp.TotalShares <= 0 {
				continue
			}
			available := corp.CapTable["Institutional"]
			for _, fund := range funds {
				allocation := corp.TotalShares / 40 // 2.5% to each fund.
				if allocation > available {
					allocation = available
				}
				if allocation <= 0 {
					break
				}
				_ = corp.TransferShares("Institutional", fund.ID, allocation)
				fund.Holdings[corpID] += allocation
				available -= allocation
			}
		}
	}

	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		if corp == nil {
			continue
		}
		if corp.FundamentalValue <= 0 {
			corp.FundamentalValue = corp.Valuation
		}
		if corp.SharePrice <= 0 && corp.TotalShares > 0 {
			corp.SharePrice = float64(corp.FundamentalValue) / float64(corp.TotalShares)
		}
		if corp.PreviousClose <= 0 {
			corp.PreviousClose = corp.SharePrice
		}
		if corp.Volatility <= 0 {
			corp.Volatility = 0.025 + prng.Float64Range(0, 0.025)
		}
		if corp.MarketSentiment <= 0 {
			corp.MarketSentiment = prng.Float64Range(45, 55)
		}
		if corp.ExpectedQuarterlyIncome == 0 {
			if corp.TrailingAnnualNet != 0 {
				corp.ExpectedQuarterlyIncome = corp.TrailingAnnualNet / 4
			} else {
				corp.ExpectedQuarterlyIncome = corp.AnnualNetIncome / 4
			}
		}
		if corp.IsPubliclyTraded && len(corp.PriceHistory) == 0 {
			fundamentalPrice := corp.SharePrice
			if corp.TotalShares > 0 && corp.FundamentalValue > 0 {
				fundamentalPrice = float64(corp.FundamentalValue) / float64(corp.TotalShares)
			}
			corp.PriceHistory = append(corp.PriceHistory, corporation.EquityQuote{
				TotalWeek: cal.TotalWeeks, Year: cal.Year, WeekOfYear: cal.WeekOfYear,
				Open: corp.SharePrice, High: corp.SharePrice, Low: corp.SharePrice, Close: corp.SharePrice,
				FundamentalPrice: fundamentalPrice, Sentiment: corp.MarketSentiment,
			})
		}
	}
}

// TickCapitalMarkets clears resting orders, lets institutions rebalance and
// prints one deterministic weekly quote for every listed corporation.
func TickCapitalMarkets(w *domain.World, cal *calendar.Date, prng *rng.PRNG, isMonthEnd bool) {
	InitializeCapitalMarkets(w, cal, prng)
	clearLimitOrders(w, cal)
	processShortPositions(w, cal)
	if isMonthEnd {
		rebalanceInstitutionalFunds(w, cal, prng)
	}

	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		if corp == nil || corp.IsBankrupt || !corp.IsPubliclyTraded || corp.TotalShares <= 0 {
			continue
		}

		open := corp.SharePrice
		if open < 0.01 {
			open = 0.01
		}
		fair := float64(maxInt64(corp.FundamentalValue, 1)) / float64(corp.TotalShares)
		gap := clampFloat((fair-open)/open, -0.30, 0.30)
		sentimentPressure := (corp.MarketSentiment - 50.0) / 50.0
		macroPressure := 0.0
		if econ := w.Economies[corp.CountryID]; econ != nil {
			macroPressure = econ.GDPGrowthRate - econ.InflationRate*0.35 - econ.CentralBankRate*0.20
		}
		noise := prng.Float64Range(-corp.Volatility, corp.Volatility)
		move := gap*0.10 + sentimentPressure*0.018 + macroPressure*0.06 + noise
		move = clampFloat(move, -0.18, 0.18)
		closePrice := math.Max(0.01, open*(1.0+move))
		intraday := math.Abs(prng.Float64Range(0, corp.Volatility*0.65))
		high := math.Max(open, closePrice) * (1.0 + intraday)
		low := math.Max(0.01, math.Min(open, closePrice)*(1.0-intraday))

		corp.PreviousClose = open
		corp.SharePrice = closePrice
		corp.Valuation = int64(closePrice * float64(corp.TotalShares))
		corp.Volatility = clampFloat(corp.Volatility*0.84+math.Abs(move)*0.16, 0.008, 0.18)
		corp.MarketSentiment = clampFloat(corp.MarketSentiment*0.96+50.0*0.04, 0, 100)
		if corp.WeeklyVolume <= 0 {
			corp.WeeklyVolume = int64(float64(corp.TotalShares) * prng.Float64Range(0.001, 0.012))
		}
		corp.PriceHistory = append(corp.PriceHistory, corporation.EquityQuote{
			TotalWeek: cal.TotalWeeks, Year: cal.Year, WeekOfYear: cal.WeekOfYear,
			Open: open, High: high, Low: low, Close: closePrice, FundamentalPrice: fair,
			Volume: corp.WeeklyVolume, Sentiment: corp.MarketSentiment,
		})
		if len(corp.PriceHistory) > maxEquityHistoryWeeks {
			corp.PriceHistory = append([]corporation.EquityQuote(nil), corp.PriceHistory[len(corp.PriceHistory)-maxEquityHistoryWeeks:]...)
		}
		corp.WeeklyVolume = 0
	}
}

func processShortPositions(w *domain.World, cal *calendar.Date) {
	remaining := make([]corporation.ShortPosition, 0, len(w.ShortPositions))
	for _, position := range w.ShortPositions {
		target := w.Corporations[position.CorpID]
		if target == nil || target.IsBankrupt {
			continue
		}
		weeklyFee := int64(float64(position.Shares) * target.SharePrice * position.BorrowFeePct / 52.0)
		liability := int64(float64(position.Shares) * target.SharePrice)
		marginCall := liability+weeklyFee > position.Collateral
		if !marginCall {
			position.Collateral -= weeklyFee
			remaining = append(remaining, position)
			continue
		}

		refund := position.Collateral - liability
		if refund < 0 {
			refund = 0
		}
		creditEntity(w, position.OwnerID, refund)
		target.ShortInterestShares -= position.Shares
		if target.ShortInterestShares < 0 {
			target.ShortInterestShares = 0
		}
		target.WeeklyVolume += position.Shares
		target.MarketSentiment = clampFloat(target.MarketSentiment+4, 0, 100)
		if position.OwnerID == w.PlayerPersonID || position.OwnerID == w.PlayerCorpID {
			w.Archive.AddNews(cal.String(), "Bolsa de Valores",
				fmt.Sprintf("Chamada de Margem Força Recompra de %s", target.Ticker),
				"A corretora liquidou compulsoriamente a posição vendida após a garantia deixar de cobrir o risco de mercado.",
				"Clearing House Bulletin")
		}
	}
	w.ShortPositions = remaining
}

// PublishQuarterlyResults creates expectation-driven earnings reactions.
func PublishQuarterlyResults(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	year, quarter := cal.Year, (cal.Month-1)/3
	if quarter == 0 {
		year--
		quarter = 4
	}
	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		if corp == nil || corp.IsBankrupt {
			continue
		}
		actual := corp.QuarterNetIncome
		expected := corp.ExpectedQuarterlyIncome
		if expected == 0 {
			expected = actual
		}
		denom := math.Max(math.Abs(float64(expected)), 1_000_000)
		surprise := clampFloat(float64(actual-expected)/denom, -1.5, 1.5)
		marketMove := clampFloat(surprise*0.16, -0.22, 0.22)
		guidanceGrowth := prng.Float64Range(-0.08, 0.12)
		guidance := int64(float64(actual) * (1.0 + guidanceGrowth))
		if actual == 0 {
			guidance = expected
		}
		corp.EarningsHistory = append(corp.EarningsHistory, corporation.EarningsReport{
			Year: year, Quarter: quarter, Revenue: corp.QuarterRevenue, NetIncome: actual,
			ExpectedIncome: expected, SurprisePct: surprise * 100, PostMarketMove: marketMove * 100,
			ManagementGuidance: guidance,
		})
		if len(corp.EarningsHistory) > 24 {
			corp.EarningsHistory = append([]corporation.EarningsReport(nil), corp.EarningsHistory[len(corp.EarningsHistory)-24:]...)
		}
		corp.ExpectedQuarterlyIncome = guidance
		corp.MarketSentiment = clampFloat(corp.MarketSentiment+surprise*24, 0, 100)

		if corp.IsPubliclyTraded && (math.Abs(surprise) >= 0.18 || corp.ID == w.PlayerCorpID) {
			verdict := "em linha com o consenso"
			if surprise >= 0.18 {
				verdict = "acima das expectativas"
			} else if surprise <= -0.18 {
				verdict = "abaixo das expectativas"
			}
			w.Archive.AddNews(cal.String(), "Resultados Corporativos",
				fmt.Sprintf("%s Divulga Resultado %s", corp.Name, verdict),
				fmt.Sprintf("Lucro trimestral de $%dM ante consenso de $%dM; reação indicativa do mercado: %+.1f%%.", actual/1_000_000, expected/1_000_000, marketMove*100),
				"Terminal de Resultados")
		}
	}
}

func rebalanceInstitutionalFunds(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	fundIDs := make([]string, 0, len(w.InstitutionalFunds))
	for id := range w.InstitutionalFunds {
		fundIDs = append(fundIDs, id)
	}
	sort.Strings(fundIDs)
	corpIDs := sortedCorpIDs(w)
	for _, fundID := range fundIDs {
		fund := w.InstitutionalFunds[fundID]
		if fund == nil || fund.Cash <= 0 {
			continue
		}
		bestID, bestScore := "", -math.MaxFloat64
		for _, corpID := range corpIDs {
			corp := w.Corporations[corpID]
			if corp == nil || !corp.IsPubliclyTraded || corp.IsBankrupt || corp.CapTable["Public Float"] <= 0 {
				continue
			}
			score := institutionalScore(fund, corp)
			if score > bestScore {
				bestID, bestScore = corpID, score
			}
		}
		if bestID == "" || !prng.Chance(0.55+fund.RiskTolerance*0.25) {
			continue
		}
		target := w.Corporations[bestID]
		budget := int64(float64(fund.Cash) * prng.Float64Range(0.003, 0.018))
		shares := int64(float64(budget) / math.Max(target.SharePrice, 0.01))
		if shares > target.CapTable["Public Float"]/8 {
			shares = target.CapTable["Public Float"] / 8
		}
		cost := int64(float64(shares) * target.SharePrice)
		if shares <= 0 || cost <= 0 || cost > fund.Cash {
			continue
		}
		if err := target.TransferShares("Public Float", fund.ID, shares); err != nil {
			continue
		}
		fund.Cash -= cost
		fund.Holdings[target.ID] += shares
		target.WeeklyVolume += shares
		target.MarketSentiment = clampFloat(target.MarketSentiment+float64(shares)/float64(target.TotalShares)*80, 0, 100)

		pct := target.GetOwnershipPercentage(fund.ID)
		if fund.Strategy == corporation.FundActivist && pct >= 5 && prng.Chance(0.25) {
			w.Archive.AddNews(cal.String(), "Ativismo Acionário",
				fmt.Sprintf("%s Pressiona Conselho de %s", fund.Name, target.Name),
				fmt.Sprintf("O fundo revelou participação de %.1f%% e exige disciplina de capital, transparência e revisão estratégica.", pct),
				"Governance Wire")
			for i := range target.Board {
				if target.Board[i].Preference == corporation.DirectorPrefGrowth {
					target.Board[i].Approval--
				}
			}
		}
	}
}

func institutionalScore(fund *corporation.InstitutionalFund, corp *corporation.Corporation) float64 {
	fairPrice := corp.SharePrice
	if corp.TotalShares > 0 && corp.FundamentalValue > 0 {
		fairPrice = float64(corp.FundamentalValue) / float64(corp.TotalShares)
	}
	discount := (fairPrice - corp.SharePrice) / math.Max(corp.SharePrice, 0.01)
	trailingNet := corp.TrailingAnnualNet
	if trailingNet == 0 {
		trailingNet = corp.AnnualNetIncome
	}
	profitability := float64(trailingNet) / math.Max(float64(corp.FundamentalValue), 1)
	debt := float64(corp.TotalDebt) / math.Max(float64(corp.FundamentalValue), 1)
	switch fund.Strategy {
	case corporation.FundGrowth:
		return float64(corp.TechRating)*0.8 + float64(corp.BrandRating)*0.25 + profitability*300 - debt*25
	case corporation.FundActivist:
		return discount*120 + float64(100-corp.PublicTrust)*0.25 + profitability*100
	case corporation.FundSovereign:
		countryBonus := 0.0
		if corp.CountryID == fund.CountryID {
			countryBonus = 22
		}
		return countryBonus + float64(corp.GovAccess)*0.35 + discount*70 - debt*20
	default:
		dividendYield := float64(corp.DividendsPaid) / math.Max(float64(corp.Valuation), 1)
		return discount*100 + dividendYield*800 + profitability*180 - debt*35
	}
}

func clearLimitOrders(w *domain.World, cal *calendar.Date) {
	if len(w.StockOrders) == 0 {
		return
	}
	orders := make([]corporation.StockOrder, 0, len(w.StockOrders))
	for _, order := range w.StockOrders {
		if order.Status != "open" {
			continue
		}
		if cal.TotalWeeks > order.ExpiresWeek {
			order.Status = "expired"
			orders = append(orders, order)
			continue
		}
		target := w.Corporations[order.CorpID]
		if target == nil || target.IsBankrupt || !target.IsPubliclyTraded {
			order.Status = "cancelled"
			orders = append(orders, order)
			continue
		}
		crossed := (order.Side == "buy" && target.SharePrice <= order.LimitPrice) ||
			(order.Side == "sell" && target.SharePrice >= order.LimitPrice)
		if !crossed {
			orders = append(orders, order)
			continue
		}
		if executeRestingOrder(w, target, &order) {
			order.Status = "filled"
		}
		orders = append(orders, order)
	}
	w.StockOrders = orders
}

func executeRestingOrder(w *domain.World, target *corporation.Corporation, order *corporation.StockOrder) bool {
	shares := order.Shares
	value := int64(float64(shares) * target.SharePrice)
	if shares <= 0 || value <= 0 {
		return false
	}
	if order.Side == "buy" {
		if target.CapTable["Public Float"] < shares || !debitEntity(w, order.OwnerID, value) {
			return false
		}
		if err := target.TransferShares("Public Float", order.OwnerID, shares); err != nil {
			creditEntity(w, order.OwnerID, value)
			return false
		}
	} else {
		if target.CapTable[order.OwnerID] < shares {
			return false
		}
		if err := target.TransferShares(order.OwnerID, "Public Float", shares); err != nil {
			return false
		}
		creditEntity(w, order.OwnerID, value)
	}
	target.WeeklyVolume += shares
	return true
}

func debitEntity(w *domain.World, entityID string, amount int64) bool {
	if p := w.People[entityID]; p != nil && p.Wealth >= amount {
		p.Wealth -= amount
		return true
	}
	if c := w.Corporations[entityID]; c != nil && c.Cash >= amount {
		c.Cash -= amount
		return true
	}
	if f := w.InstitutionalFunds[entityID]; f != nil && f.Cash >= amount {
		f.Cash -= amount
		return true
	}
	return false
}

func creditEntity(w *domain.World, entityID string, amount int64) {
	if p := w.People[entityID]; p != nil {
		p.Wealth += amount
	} else if c := w.Corporations[entityID]; c != nil {
		c.Cash += amount
	} else if f := w.InstitutionalFunds[entityID]; f != nil {
		f.Cash += amount
	}
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

package sim

import (
	"sort"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/market"
)

// RefreshMarketShares recomputes every country-sector share using stable
// capacity/revenue scale plus competitive quality. It is called quarterly and
// immediately after player capex or expansion, so investments feel responsive.
func RefreshMarketShares(w *domain.World) {
	for _, m := range w.Markets {
		if m == nil {
			continue
		}
		competitors := make([]market.CompetitorProfile, 0)
		corpIDs := make([]string, 0, len(w.Corporations))
		for id := range w.Corporations {
			corpIDs = append(corpIDs, id)
		}
		sort.Strings(corpIDs)
		for _, id := range corpIDs {
			corp := w.Corporations[id]
			if corp == nil || corp.IsBankrupt {
				continue
			}
			div := corp.FindDivisionBySectorAndCountry(m.SectorID, m.CountryID)
			if div == nil {
				continue
			}
			priceLevel := 1.0
			switch div.PricingStrategy {
			case corporation.PricingPredatory:
				priceLevel = 0.75
			case corporation.PricingPremium:
				priceLevel = 1.30
			}
			competitors = append(competitors, market.CompetitorProfile{
				CorpID:            corp.ID,
				Scale:             divisionMarketScale(div),
				PriceLevel:        priceLevel,
				QualityRating:     div.QualityRating,
				TechAdvantage:     div.TechAdvantage,
				BrandPower:        div.BrandPower,
				DistributionReach: div.DistributionReach,
			})
		}
		if len(competitors) > 0 {
			m.RecalculateMarketShares(competitors)
		}
	}
}

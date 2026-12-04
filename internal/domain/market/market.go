package market

import (
	"fmt"
	"math"
)

// SectorDef describes structural economic parameters of an industry.
type SectorDef struct {
	ID                      string   `json:"id"`
	Name                    string   `json:"name"`
	Category                string   `json:"category"`
	CapitalIntensity        float64  `json:"capital_intensity"`
	TechDependency          float64  `json:"tech_dependency"`
	LaborDependency         float64  `json:"labor_dependency"`
	BaseMargin              float64  `json:"base_margin"`
	BaseGrowth              float64  `json:"base_growth"`
	RegulatoryRisk          float64  `json:"regulatory_risk"`
	Description             string   `json:"description"`
	SupplyChainDependencies []string `json:"supply_chain_dependencies"`
}

// Market represents a country-specific industry market instance.
type Market struct {
	CountryID            string             `json:"country_id"`
	SectorID             string             `json:"sector_id"`
	AnnualMarketSize     int64              `json:"annual_market_size"`
	GrowthRate           float64            `json:"growth_rate"`
	CompetitionIntensity float64            `json:"competition_intensity"` // 0.0 - 1.0
	RegulatoryBarrier    float64            `json:"regulatory_barrier"`    // 0.0 - 1.0
	TaxRate              float64            `json:"tax_rate"`              // Effective tax rate
	LaborCostIndex       float64            `json:"labor_cost_index"`      // 1.0 = baseline
	MarketShares         map[string]float64 `json:"market_shares"`         // CorpID -> percentage (0.0 to 100.0)
}

// MarketKey generates composite key for country-sector lookup.
func MarketKey(countryID, sectorID string) string {
	return fmt.Sprintf("%s:%s", countryID, sectorID)
}

// CompetitorProfile contains normalized operational metrics for calculating systemic market power.
type CompetitorProfile struct {
	CorpID            string
	Scale             int64   // annualized revenue / capacity base
	PriceLevel        float64 // 1.0 is standard market price
	QualityRating     float64 // 0 - 100
	TechAdvantage     float64 // 0 - 100
	BrandPower        float64 // 0 - 100
	DistributionReach float64 // 0 - 100
}

// RecalculateMarketShares computes market shares by blending the competitor's
// real scale with its competitive quality. Scale is linear so a tiny startup
// cannot capture the same share as a global conglomerate just by having good
// ratings.
func (m *Market) RecalculateMarketShares(competitors []CompetitorProfile) {
	if len(competitors) == 0 {
		m.MarketShares = make(map[string]float64)
		return
	}

	powerMap := make(map[string]float64)
	var totalPower float64

	for _, c := range competitors {
		price := c.PriceLevel
		if price <= 0.05 {
			price = 0.05
		}
		quality := c.QualityRating
		if quality < 1.0 {
			quality = 1.0
		}
		tech := c.TechAdvantage
		if tech < 1.0 {
			tech = 1.0
		}
		brand := c.BrandPower
		if brand < 1.0 {
			brand = 1.0
		}
		dist := c.DistributionReach
		if dist < 1.0 {
			dist = 1.0
		}
		scale := c.Scale
		if scale < 1 {
			scale = 1
		}

		// Competitive multipliers hover around 1.0; scale is the dominant term.
		competitive := math.Pow(quality/price/70.0, 0.35) *
			math.Pow(tech/70.0, 0.25) *
			math.Pow(brand/70.0, 0.20) *
			math.Pow(dist/70.0, 0.20)
		if competitive < 0.05 {
			competitive = 0.05
		}
		power := float64(scale) * competitive
		if power < 0.001 {
			power = 0.001
		}
		powerMap[c.CorpID] = power
		totalPower += power
	}

	newShares := make(map[string]float64)
	if totalPower <= 0 {
		equalShare := 100.0 / float64(len(competitors))
		for _, c := range competitors {
			newShares[c.CorpID] = equalShare
		}
	} else {
		var assignedSum float64
		for _, c := range competitors {
			share := (powerMap[c.CorpID] / totalPower) * 100.0
			share = math.Round(share*100) / 100 // round to 2 decimals
			newShares[c.CorpID] = share
			assignedSum += share
		}
		// Adjust any rounding residue into the largest share. Ties are broken
		// by CorpID so the result is independent of map iteration order.
		if len(competitors) > 0 {
			diff := 100.0 - assignedSum
			targetID := ""
			best := -1.0
			for id, share := range newShares {
				if share > best || (share == best && (targetID == "" || id < targetID)) {
					best = share
					targetID = id
				}
			}
			newShares[targetID] = math.Round((newShares[targetID]+diff)*100) / 100
		}
	}

	m.MarketShares = newShares
}

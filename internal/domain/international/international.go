package international

import "fmt"

// Country represents a sovereign nation state in the world.
type Country struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Tag              string   `json:"tag"`
	Capital          string   `json:"capital"`
	Population       int64    `json:"population"`
	GDP              int64    `json:"gdp"`
	BaseTaxRate      float64  `json:"base_tax_rate"`
	BaseInterestRate float64  `json:"base_interest_rate"`
	Inflation        float64  `json:"inflation"`
	Unemployment     float64  `json:"unemployment"`
	PublicDebtGDP    float64  `json:"public_debt_gdp"`
	Culture          string   `json:"culture"`
	Stability        int      `json:"stability"` // 0 - 100
	Description      string   `json:"description"`
	KeySectors       []string `json:"key_sectors"`
}

// DiplomaticRelation represents bilateral relations between two nations.
type DiplomaticRelation struct {
	CountryAID      string  `json:"country_a_id"`
	CountryBID      string  `json:"country_b_id"`
	RelationScore   int     `json:"relation_score"` // -100 to +100
	FreeTradePact   bool    `json:"free_trade_pact"`
	SanctionsActive bool    `json:"sanctions_active"`
	TariffRate      float64 `json:"tariff_rate"` // e.g. 0.15 = 15%
}

// DiplomacyKey generates a canonical bilateral key.
func DiplomacyKey(cA, cB string) string {
	if cA < cB {
		return fmt.Sprintf("%s:%s", cA, cB)
	}
	return fmt.Sprintf("%s:%s", cB, cA)
}

// SupplyChainNode tracks international critical materials and bottlenecks.
type SupplyChainNode struct {
	SectorID          string  `json:"sector_id"`
	DominantCountryID string  `json:"dominant_country_id"`
	GlobalSupplyIndex float64 `json:"global_supply_index"` // 1.0 = normal, <0.8 = bottleneck
	PriceVolatility   float64 `json:"price_volatility"`
}

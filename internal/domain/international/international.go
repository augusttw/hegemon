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
	SectorID            string  `json:"sector_id"`
	DominantCountryID   string  `json:"dominant_country_id"`
	GlobalSupplyIndex   float64 `json:"global_supply_index"` // 1.0 = normal, <0.8 = bottleneck
	PriceVolatility     float64 `json:"price_volatility"`
	SpotPricePerUnit    int64   `json:"spot_price_per_unit"`
	WeeklyCapacityUnits float64 `json:"weekly_capacity_units"`
	AvailableUnits      float64 `json:"available_units"`
	DisruptionWeeks     int     `json:"disruption_weeks"`
	LastShock           string  `json:"last_shock,omitempty"`
}

// SupplyContract moves finite inputs from a real supplier into a buyer's
// inventory each week. Fixed prices hedge volatility; reliability and
// sanctions determine physical delivery.
type SupplyContract struct {
	ID              string  `json:"id"`
	BuyerCorpID     string  `json:"buyer_corp_id"`
	BuyerDivisionID string  `json:"buyer_division_id"`
	SupplierCorpID  string  `json:"supplier_corp_id"`
	InputSectorID   string  `json:"input_sector_id"`
	WeeklyUnits     float64 `json:"weekly_units"`
	UnitPrice       int64   `json:"unit_price"`
	Reliability     float64 `json:"reliability"`
	RemainingWeeks  int     `json:"remaining_weeks"`
	IsDiversified   bool    `json:"is_diversified"`
}

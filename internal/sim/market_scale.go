package sim

import "hegemon/internal/domain/corporation"

// divisionMarketScale returns the stable annualized revenue scale used when
// weighting a division in its market. It deliberately avoids the monthly
// Revenue accumulator, which is reset every four weeks.
func divisionMarketScale(div *corporation.Division) int64 {
	if div == nil {
		return 1
	}
	// Capacity is a forward-looking scale signal: a company that has built
	// plants and distribution can win demand, even before the revenue lands.
	scale := div.TrailingRevenue
	if div.AnnualCapacity > scale {
		scale = div.AnnualCapacity
	}
	if scale > 0 {
		return scale
	}
	if div.Revenue > 0 {
		return div.Revenue
	}
	return 1
}

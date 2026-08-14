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
			// Ensure dead people hold no active CEO roles
			if corp := w.Corporations[p.EmployerCorpID]; corp != nil && corp.CEO_ID == p.ID {
				return fmt.Errorf("invariant violation: deceased person %s is still CEO of %s", p.FullName(), corp.Name)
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

		// Cap table shares check
		var totalCapShares int64
		for _, shares := range c.CapTable {
			if shares < 0 {
				return fmt.Errorf("invariant violation: corp %s has negative cap table shares: %d", c.Name, shares)
			}
			totalCapShares += shares
		}
		if c.TotalShares > 0 && totalCapShares > c.TotalShares {
			return fmt.Errorf("invariant violation: corp %s cap table sum (%d) exceeds total shares (%d)",
				c.Name, totalCapShares, c.TotalShares)
		}
	}

	// 3. Validate Markets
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

	// 4. Validate Economies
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

	return nil
}

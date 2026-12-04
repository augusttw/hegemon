package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/rng"
)

// Step advances the entire world simulation by 1 week (1 turn).
func Step(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) error {
	// 1. Weekly sub-systems
	TickWeekly(w, cal, prng, content)
	TickIntercompanyContracts(w, cal, prng)
	TickCorporateGovernance(w, cal, prng)
	TickJustice(w, cal, prng)

	// 2. Calendar advancement
	isMonthEnd, isQuarterEnd, isYearEnd := cal.Advance()

	// 3. Monthly sub-systems
	if isMonthEnd {
		TickMonthly(w, cal, prng)
		ProcessAIMegacorps(w, cal, prng, content)
	}

	// 4. Quarterly sub-systems
	if isQuarterEnd {
		TickQuarterly(w, cal, prng)
	}

	// 5. Annual sub-systems
	if isYearEnd {
		TickAnnual(w, cal, prng, content)
	}

	// 6. Clear the exchange, rebalance finite funds and print the weekly tape.
	TickCapitalMarkets(w, cal, prng, isMonthEnd)
	TickMediaAndPublicAgenda(w, cal, prng, isMonthEnd)
	TickExecutiveMarket(w, cal, content, prng, isMonthEnd)
	TickMergerDeals(w, cal, prng)
	TickDynasticOwnership(w, cal, prng, isYearEnd)

	// 7. Generate and adjudicate finite public procurement competitions.
	ProcessGovernmentProcurement(w, cal, prng, content)

	// 8. Refresh systemic campaign mandates after every causal subsystem.
	EvaluateCampaign(w, cal, true)
	TickPlayerGuidance(w, cal)

	// 9. Enforce Invariant Sanity
	if err := ValidateInvariants(w); err != nil {
		return fmt.Errorf("simulation invariant failure at week %d (%s): %w", cal.TotalWeeks, cal.String(), err)
	}

	return nil
}

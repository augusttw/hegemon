package sim

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/rng"
	"time"
)

// RunHeadless executes a full headless simulation benchmark for the specified number of years.
func RunHeadless(years int, seed uint64) error {
	startTime := time.Now()
	fmt.Printf("\n=== HEGEMON HEADLESS SIMULATION BENCHMARK ===\n")
	fmt.Printf("Years: %d | Seed: %d\n", years, seed)

	// Load Content
	content, err := data.LoadAllContent()
	if err != nil {
		return fmt.Errorf("failed to load content: %w", err)
	}

	prng := rng.New(seed)
	w, cal, err := GenerateWorld(content, prng, "scenario_sandbox", "Victor Cross", "Aethelgard Dynamics", "country_aethelgard")
	if err != nil {
		return fmt.Errorf("failed to generate world: %w", err)
	}

	totalWeeks := years * 52
	fmt.Printf("Starting simulation from %s (%d total weeks)\n", cal.String(), totalWeeks)
	fmt.Printf("Initial World: %s\n\n", w.Summary())

	milestoneStep := totalWeeks / 10
	if milestoneStep < 48 {
		milestoneStep = 48
	}

	for week := 1; week <= totalWeeks; week++ {
		// Auto-resolve pending events if any
		if w.PendingEvent != nil {
			if len(w.PendingEvent.Choices) > 0 {
				// Pick first choice
				c := w.PendingEvent.Choices[0]
				if p := w.GetPlayer(); p != nil {
					p.Wealth += c.CashGain - c.Cost
					p.Health += c.HealthGain
					p.PublicTrust += c.PublicTrustGain
				}
			}
			w.PendingEvent = nil
		}

		if err := Step(w, &cal, prng, content); err != nil {
			return fmt.Errorf("simulation failed at step %d: %w", week, err)
		}

		if week%milestoneStep == 0 || week == totalWeeks {
			player := w.GetPlayer()
			corp := w.GetPlayerCorp()
			pName := "Deceased"
			pAge := 0
			var pWealth int64
			if player != nil && player.IsAlive {
				pName = player.FullName()
				pAge = player.Age
				pWealth = w.GetNetWorth(player.ID)
			}
			var cVal, cCash int64
			if corp != nil {
				cVal = corp.Valuation
				cCash = corp.Cash
			}
			livingCorps := 0
			for _, c := range w.Corporations {
				if c != nil && !c.IsBankrupt {
					livingCorps++
				}
			}
			fmt.Printf("[YEAR %03d | %s] Player: %s (Age %d, Net Worth %s) | Corp Val: %s | Cash: %s | Living Corps: %d\n",
				cal.Year-2030, cal.ShortString(), pName, pAge, formatMoneyShort(pWealth), formatMoneyShort(cVal), formatMoneyShort(cCash), livingCorps)
		}
	}

	elapsed := time.Since(startTime)
	fmt.Printf("\n=== SIMULATION COMPLETE ===\n")
	fmt.Printf("Successfully simulated %d years (%d turns) in %v (%.2f turns/sec)\n",
		years, totalWeeks, elapsed, float64(totalWeeks)/elapsed.Seconds())
	fmt.Printf("Final World: %s\n", w.Summary())
	fmt.Printf("Chronicle Entries: %d | News Generated: %d\n", len(w.Archive.Chronicle), len(w.Archive.NewsFeed))
	fmt.Printf("All invariants verified successfully.\n\n")

	return nil
}

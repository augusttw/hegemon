package ai

// PersonalityProfile holds utility evaluation weights for AI CEOs.
type PersonalityProfile struct {
	Name         string
	WeightProfit float64
	WeightGrowth float64
	WeightTech   float64
	WeightRisk   float64
	WeightDebt   float64
	M_A_Appetite float64
}

// GetProfile returns weights for a given personality archetype.
func GetProfile(archetype string) PersonalityProfile {
	switch archetype {
	case "Visionary":
		return PersonalityProfile{
			Name:         "Visionary",
			WeightProfit: 0.8,
			WeightGrowth: 1.4,
			WeightTech:   1.8,
			WeightRisk:   0.6,
			WeightDebt:   0.8,
			M_A_Appetite: 1.2,
		}
	case "Aggressive":
		return PersonalityProfile{
			Name:         "Aggressive",
			WeightProfit: 1.2,
			WeightGrowth: 1.6,
			WeightTech:   1.0,
			WeightRisk:   0.5,
			WeightDebt:   0.6,
			M_A_Appetite: 1.8,
		}
	case "Cautious":
		return PersonalityProfile{
			Name:         "Cautious",
			WeightProfit: 1.4,
			WeightGrowth: 0.6,
			WeightTech:   0.8,
			WeightRisk:   1.8,
			WeightDebt:   1.6,
			M_A_Appetite: 0.4,
		}
	case "Technocrat":
		return PersonalityProfile{
			Name:         "Technocrat",
			WeightProfit: 1.0,
			WeightGrowth: 1.0,
			WeightTech:   2.0,
			WeightRisk:   1.0,
			WeightDebt:   1.0,
			M_A_Appetite: 0.8,
		}
	case "Opportunist":
		return PersonalityProfile{
			Name:         "Opportunist",
			WeightProfit: 1.5,
			WeightGrowth: 1.2,
			WeightTech:   0.9,
			WeightRisk:   0.8,
			WeightDebt:   0.9,
			M_A_Appetite: 1.5,
		}
	default:
		return PersonalityProfile{
			Name:         "Balanced",
			WeightProfit: 1.0,
			WeightGrowth: 1.0,
			WeightTech:   1.0,
			WeightRisk:   1.0,
			WeightDebt:   1.0,
			M_A_Appetite: 1.0,
		}
	}
}

// EvaluateUtility calculates score for an action based on expected outcome and personality.
func EvaluateUtility(profile PersonalityProfile, expectedProfit, expectedGrowth, techAdvantage, riskFactor, debtRatio float64) float64 {
	score := profile.WeightProfit*expectedProfit +
		profile.WeightGrowth*expectedGrowth +
		profile.WeightTech*techAdvantage -
		profile.WeightRisk*riskFactor -
		profile.WeightDebt*debtRatio
	return score
}

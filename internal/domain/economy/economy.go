package economy

import (
	"fmt"
	"math"
)

// MacroCycle represents the macroeconomic business cycle stage.
type MacroCycle string

const (
	CycleBoom       MacroCycle = "Superaquecimento (Boom)"
	CycleExpansion  MacroCycle = "Expansão"
	CycleStagnation MacroCycle = "Estagnação"
	CycleRecession  MacroCycle = "Recessão"
	CycleDepression MacroCycle = "Depressão Severa"
	CycleRecovery   MacroCycle = "Recuperação"
)

// Economy tracks national macroeconomic indicators.
type Economy struct {
	CountryID          string     `json:"country_id"`
	GDP                int64      `json:"gdp"`
	GDPGrowthRate      float64    `json:"gdp_growth_rate"`     // e.g. 0.028 = 2.8%
	InflationRate      float64    `json:"inflation_rate"`      // e.g. 0.024 = 2.4%
	CentralBankRate    float64    `json:"central_bank_rate"`   // e.g. 0.035 = 3.5%
	UnemploymentRate   float64    `json:"unemployment_rate"`   // e.g. 0.045 = 4.5%
	PublicDebtToGDP    float64    `json:"public_debt_to_gdp"`  // e.g. 0.75 = 75%
	ConsumerConfidence float64    `json:"consumer_confidence"` // 0.0 - 100.0
	MacroCycle         MacroCycle `json:"macro_cycle"`
}

// UpdateCentralBankRate applies a Taylor-Rule policy response.
func (e *Economy) UpdateCentralBankRate() {
	targetInflation := 0.020
	neutralRate := 0.025
	naturalUnemployment := 0.045

	inflationGap := e.InflationRate - targetInflation
	unemploymentGap := naturalUnemployment - e.UnemploymentRate

	// Taylor Rule: i = r* + pi + 0.5*(pi - pi*) + 0.5*(y - y*)
	policyRate := neutralRate + e.InflationRate + 0.5*inflationGap + 0.5*unemploymentGap

	// Bound between 0.005 (0.5%) and 0.18 (18.0%)
	if policyRate < 0.005 {
		policyRate = 0.005
	} else if policyRate > 0.18 {
		policyRate = 0.18
	}

	// Smooth adjustment towards policy target
	e.CentralBankRate = math.Round((0.85*e.CentralBankRate+0.15*policyRate)*1000) / 1000
}

// ProgressMacroCycle updates macro cycle based on inflation, growth, and confidence indicators.
func (e *Economy) ProgressMacroCycle() {
	switch e.MacroCycle {
	case CycleBoom:
		if e.InflationRate > 0.055 || e.CentralBankRate > 0.07 {
			e.MacroCycle = CycleStagnation
		}
	case CycleExpansion:
		if e.GDPGrowthRate > 0.04 && e.ConsumerConfidence > 75 {
			e.MacroCycle = CycleBoom
		} else if e.GDPGrowthRate < 0.005 {
			e.MacroCycle = CycleStagnation
		}
	case CycleStagnation:
		if e.GDPGrowthRate < -0.005 {
			e.MacroCycle = CycleRecession
		} else if e.GDPGrowthRate > 0.025 {
			e.MacroCycle = CycleExpansion
		}
	case CycleRecession:
		if e.GDPGrowthRate < -0.04 && e.UnemploymentRate > 0.09 {
			e.MacroCycle = CycleDepression
		} else if e.GDPGrowthRate > 0.005 {
			e.MacroCycle = CycleRecovery
		}
	case CycleDepression:
		if e.GDPGrowthRate > 0.0 {
			e.MacroCycle = CycleRecovery
		}
	case CycleRecovery:
		if e.GDPGrowthRate > 0.025 && e.ConsumerConfidence > 60 {
			e.MacroCycle = CycleExpansion
		}
	default:
		e.MacroCycle = CycleExpansion
	}
}

// Summary returns one-line macroeconomic description.
func (e Economy) Summary() string {
	return fmt.Sprintf("GDP: $%dB (+%.1f%%) | Inf: %.1f%% | Rate: %.2f%% | Unemp: %.1f%% | %s",
		e.GDP/1000000000, e.GDPGrowthRate*100, e.InflationRate*100, e.CentralBankRate*100, e.UnemploymentRate*100, e.MacroCycle)
}

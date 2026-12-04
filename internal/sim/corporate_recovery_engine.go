package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/rng"
)

// SimulateCorporateSolvencyAndRecovery manages corporate insolvency, debt standstills, and Chapter 11 restructurings.
func SimulateCorporateSolvencyAndRecovery(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	for _, corp := range w.Corporations {
		if corp.IsBankrupt {
			continue
		}

		if corp.Cash < 0 {
			corp.InsolvencyWeeks++
			// If company is in deep distress for over 4 consecutive weeks
			if corp.InsolvencyWeeks >= 4 && !corp.UnderJudicialRecovery {
				if corp.TotalDebt > int64(float64(corp.Valuation)*1.2) || corp.Cash < -15000000 {
					enterJudicialRecovery(w, corp, cal, prng)
				}
			}
		} else {
			if corp.InsolvencyWeeks > 0 {
				corp.InsolvencyWeeks--
			}
			// If company was in recovery and restored solvency
			if corp.UnderJudicialRecovery && corp.Cash >= 25000000 && corp.TotalDebt < int64(float64(corp.Valuation)*0.75) {
				exitJudicialRecovery(w, corp, cal)
			}
		}
	}
}

func enterJudicialRecovery(w *domain.World, corp *corporation.Corporation, cal *calendar.Date, prng *rng.PRNG) {
	corp.UnderJudicialRecovery = true
	corp.CreditRating = "CCC"
	if corp.PublicTrust > 20 {
		corp.PublicTrust -= 20
	}

	// 1. Debt-for-Equity Restructuring (40% haircut)
	oldTotalDebt := corp.TotalDebt
	for i := range corp.DebtFacilities {
		if !corp.DebtFacilities[i].IsFamilyLoan {
			corp.DebtFacilities[i].Principal = int64(float64(corp.DebtFacilities[i].Principal) * 0.60)
		}
	}
	corp.RecalculateDebtTotal()
	forgivenDebt := oldTotalDebt - corp.TotalDebt

	// 2. Creditor Equity Dilution (25% new shares issued to creditors syndicate)
	if corp.TotalShares > 0 {
		dilutionShares := int64(float64(corp.TotalShares) * 0.25)
		corp.TotalShares += dilutionShares
		corp.CapTable["creditors_syndicate"] += dilutionShares
	}

	// 3. Emergency DIP (Debtor-in-Possession) Liquidity Bridge
	emergencyBridge := int64(30000000)
	if corp.WeeklyRevenue > 0 {
		emergencyBridge = corp.WeeklyRevenue * 8
	}
	if emergencyBridge < 15000000 {
		emergencyBridge = 15000000
	}
	corp.Cash = emergencyBridge

	// DIP Financing senior facility
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("dip_loan_%d", cal.TotalWeeks),
		CreditorName:  "Tribunal de Recuperação & Fundo DIP",
		CreditorID:    "dip_syndicate",
		Principal:     emergencyBridge,
		InterestRate:  0.085, // 8.5% DIP financing
		MaturityWeeks: 156,   // 3 years
		CreditRating:  "CCC",
		IsFamilyLoan:  false,
	})
	corp.RecalculateDebtTotal()
	corp.RecalculateValuation()

	// News & Chronicle
	w.Archive.AddNews(cal.String(), "Mercado de Capitais",
		fmt.Sprintf("Recuperação Judicial Homologada: %s", corp.Name),
		fmt.Sprintf("O Tribunal de Falências aprovou o plano de reestruturação de %s. Credores aceitaram haircut de %s e assunção societária de 25%%.", corp.Name, formatMoneyShort(forgivenDebt)),
		"Wall Street Law Wire")

	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Recuperação Judicial (Chapter 11)",
		fmt.Sprintf("%s ingressou em plano judicial de reestruturação com injeção de liquidez DIP e haircut de credores.", corp.Name), "Corporativo")

	playerCorp := w.GetPlayerCorp()
	if playerCorp != nil && playerCorp.ID == corp.ID {
		w.AddStrategicAlert("crítico", "RECUPERAÇÃO JUDICIAL: Tribunal homologou reestruturação com diluição e empréstimo DIP.", cal.Week)
	}
}

func exitJudicialRecovery(w *domain.World, corp *corporation.Corporation, cal *calendar.Date) {
	corp.UnderJudicialRecovery = false
	corp.InsolvencyWeeks = 0
	corp.CreditRating = corp.EvaluateCreditRating()
	if corp.PublicTrust < 60 {
		corp.PublicTrust += 15
	}

	w.Archive.AddNews(cal.String(), "Mercado de Capitais",
		fmt.Sprintf("Superação da Crise: %s Encerra Recuperação Judicial", corp.Name),
		fmt.Sprintf("Após restabelecer fluxo de caixa positivo e honrar compromissos do plano, %s recebeu alta judicial definitiva.", corp.Name),
		"Financial Chronicle")

	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Conclusão de Recuperação Judicial",
		fmt.Sprintf("%s restaurou sua solvência e encerrou formalmente o processo de Chapter 11.", corp.Name), "Corporativo")

	playerCorp := w.GetPlayerCorp()
	if playerCorp != nil && playerCorp.ID == corp.ID {
		w.AddStrategicAlert("normal", "SUPERADA A RECUPERAÇÃO JUDICIAL: Balanço estabilizado e credibilidade restabelecida.", cal.Week)
	}
}

func formatMoneyShort(amount int64) string {
	if amount >= 1000000000 {
		return fmt.Sprintf("$%.1fB", float64(amount)/1000000000)
	}
	return fmt.Sprintf("$%dM", amount/1000000)
}

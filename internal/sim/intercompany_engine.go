package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/rng"
)

// TickIntercompanyContracts settles weekly service fees and applies the real
// operational benefit purchased by the buyer. Related-party overpricing feeds
// the same audit exposure used by direct cash diversion.
func TickIntercompanyContracts(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	if w == nil || len(w.IntercompanyContracts) == 0 {
		return
	}
	active := make([]corporation.IntercompanyContract, 0, len(w.IntercompanyContracts))
	for _, contract := range w.IntercompanyContracts {
		if contract.RemainingWeeks <= 0 {
			continue
		}
		buyer := w.Corporations[contract.BuyerCorpID]
		seller := w.Corporations[contract.SellerCorpID]
		if buyer == nil || seller == nil || buyer.IsBankrupt || seller.IsBankrupt {
			continue
		}
		if buyer.Cash < contract.WeeklyAmount {
			if w.Archive != nil {
				w.Archive.AddNews(cal.String(), "Contratos",
					fmt.Sprintf("Contrato Intercompany Suspenso: %s", buyer.Name),
					fmt.Sprintf("A compradora não tinha caixa para honrar o pagamento semanal a %s.", seller.Name), "Corporate Wire")
			}
			continue
		}

		buyer.Cash -= contract.WeeklyAmount
		seller.Cash += contract.WeeklyAmount

		applyServiceBenefit(w, &contract, buyer, seller)

		fair := corporation.FairWeeklyServiceRate(contract.Service, buyer)
		overprice := 0.0
		if fair > 0 && contract.WeeklyAmount > fair {
			overprice = float64(contract.WeeklyAmount)/float64(fair) - 1
		}
		if contract.RelatedParty {
			w.EmbezzledTotal += contract.WeeklyAmount
			if !contract.Disclosed {
				riskGain := 1 + int(overprice*1.5)
				if contract.Service == corporation.ServiceChips || contract.Service == corporation.ServiceComponents {
					riskGain++
				}
				if riskGain < 1 {
					riskGain = 1
				}
				w.RelatedPartyRisk += riskGain
			} else if cal.TotalWeeks%4 == 0 {
				w.RelatedPartyRisk++
			}
			if w.RelatedPartyRisk > 100 {
				w.RelatedPartyRisk = 100
			}
		}

		contract.RemainingWeeks--
		active = append(active, contract)
	}
	w.IntercompanyContracts = active
	_ = prng
}

func applyServiceBenefit(w *domain.World, contract *corporation.IntercompanyContract, buyer, seller *corporation.Corporation) {
	amountMillions := float64(contract.WeeklyAmount) / 1_000_000.0
	switch contract.Service {
	case corporation.ServiceConsulting:
		if len(buyer.Divisions) > 0 {
			div := &buyer.Divisions[0]
			div.QualityRating = clampFloat(div.QualityRating+0.15*amountMillions, 0, 100)
			div.ProfitMargin = clampFloat(div.ProfitMargin+0.0002*amountMillions, 0.01, 0.95)
		}
	case corporation.ServiceComponents, corporation.ServiceChips:
		sector := corporation.ServiceRequiresSellerSector(contract.Service)
		if sector == "" {
			return
		}
		units := amountMillions * 8
		for i := range buyer.Divisions {
			div := &buyer.Divisions[i]
			need := div.InputRequirements[sector]
			if need <= 0 {
				continue
			}
			if div.InputInventory == nil {
				div.InputInventory = make(map[string]float64)
			}
			div.InputInventory[sector] += units
			div.SupplyRisk = clampFloat(div.SupplyRisk-1, 0, 100)
		}
	case corporation.ServiceMarketing:
		buyer.BrandRating = int(clampFloat(float64(buyer.BrandRating)+0.25*amountMillions, 0, 100))
	case corporation.ServiceSecurity:
		buyer.SecurityRating = int(clampFloat(float64(buyer.SecurityRating)+0.15*amountMillions, 0, 100))
	case corporation.ServiceIP:
		buyer.TechRating = int(clampFloat(float64(buyer.TechRating)+0.08*amountMillions, 0, 100))
	}
	_ = seller
	_ = w
}

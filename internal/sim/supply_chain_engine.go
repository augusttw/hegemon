package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/international"
	"hegemon/internal/rng"
	"math"
	"sort"
)

// InitializeSupplyChains builds physical input requirements from the sector
// dependency graph and seeds long-term contracts for existing operations.
func InitializeSupplyChains(w *domain.World, content *data.ContentBundle, prng *rng.PRNG) {
	if w.SupplyChains == nil {
		w.SupplyChains = make(map[string]*international.SupplyChainNode)
	}
	if w.SupplyContracts == nil {
		w.SupplyContracts = make([]international.SupplyContract, 0)
	}
	sectorDefs := make(map[string]struct {
		dependencies []string
		capital      float64
	})
	for _, sector := range content.Sectors {
		sectorDefs[sector.ID] = struct {
			dependencies []string
			capital      float64
		}{sector.SupplyChainDependencies, sector.CapitalIntensity}
		if w.SupplyChains[sector.ID] == nil {
			dominant := dominantSectorCountry(w, sector.ID)
			w.SupplyChains[sector.ID] = &international.SupplyChainNode{
				SectorID: sector.ID, DominantCountryID: dominant,
				GlobalSupplyIndex: 1.0, PriceVolatility: 0.04 + sector.CapitalIntensity*0.08,
				SpotPricePerUnit:    int64(12 + sector.CapitalIntensity*38),
				WeeklyCapacityUnits: 8_000, AvailableUnits: 8_000,
			}
		}
	}

	existing := make(map[string]bool, len(w.SupplyContracts))
	for _, contract := range w.SupplyContracts {
		existing[contract.BuyerCorpID+"|"+contract.BuyerDivisionID+"|"+contract.InputSectorID] = true
	}
	contractIndex := len(w.SupplyContracts)
	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		initializeDivisionInputs(corp, sectorDefs)
		for divIdx := range corp.Divisions {
			div := &corp.Divisions[divIdx]
			inputs := sortedFloatKeys(div.InputRequirements)
			for _, inputID := range inputs {
				key := corp.ID + "|" + div.ID + "|" + inputID
				if existing[key] {
					continue
				}
				supplier := findSupplier(w, inputID, corp.ID, "")
				if supplier == nil {
					continue
				}
				contractIndex++
				node := w.SupplyChains[inputID]
				contract := international.SupplyContract{
					ID: fmt.Sprintf("supply_%d", contractIndex), BuyerCorpID: corp.ID,
					BuyerDivisionID: div.ID, SupplierCorpID: supplier.ID, InputSectorID: inputID,
					WeeklyUnits: div.InputRequirements[inputID] * 1.05,
					UnitPrice:   node.SpotPricePerUnit, Reliability: prng.Float64Range(0.88, 0.99),
					RemainingWeeks: prng.IntRange(104, 260),
				}
				w.SupplyContracts = append(w.SupplyContracts, contract)
				existing[key] = true
			}
		}
	}
}

// TickSupplyChains settles deliveries, cash and physical consumption before
// weekly market revenue is earned.
func TickSupplyChains(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	InitializeSupplyChains(w, content, prng)
	nodeIDs := make([]string, 0, len(w.SupplyChains))
	for id := range w.SupplyChains {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs)
	for _, nodeID := range nodeIDs {
		node := w.SupplyChains[nodeID]
		if node.DisruptionWeeks > 0 {
			node.DisruptionWeeks--
			node.GlobalSupplyIndex = math.Min(0.78, node.GlobalSupplyIndex+0.015)
		} else {
			node.GlobalSupplyIndex += (1.0 - node.GlobalSupplyIndex) * 0.08
			if cal.TotalWeeks > 12 && prng.Chance(0.0015+node.PriceVolatility*0.008) {
				node.DisruptionWeeks = prng.IntRange(6, 22)
				node.GlobalSupplyIndex = prng.Float64Range(0.38, 0.68)
				node.LastShock = supplyShockName(prng)
				w.Archive.AddNews(cal.String(), "Cadeia de Suprimentos",
					fmt.Sprintf("%s Afeta Oferta Global de %s", node.LastShock, node.SectorID),
					fmt.Sprintf("Disponibilidade caiu para %.0f%%; contratos confiáveis e estoques passam a determinar a produção.", node.GlobalSupplyIndex*100),
					"Global Logistics Monitor")
			}
		}
		node.AvailableUnits = node.WeeklyCapacityUnits * node.GlobalSupplyIndex
		spotMove := prng.Float64Range(-node.PriceVolatility, node.PriceVolatility) + (1-node.GlobalSupplyIndex)*0.12
		node.SpotPricePerUnit = int64(math.Max(1, math.Min(100, float64(node.SpotPricePerUnit)*(1+spotMove))))
	}

	contracts := make([]international.SupplyContract, 0, len(w.SupplyContracts))
	for _, contract := range w.SupplyContracts {
		buyer := w.Corporations[contract.BuyerCorpID]
		supplier := w.Corporations[contract.SupplierCorpID]
		div := findDivisionByID(buyer, contract.BuyerDivisionID)
		node := w.SupplyChains[contract.InputSectorID]
		if buyer == nil || div == nil || node == nil {
			continue
		}
		if contract.RemainingWeeks <= 4 {
			if supplier == nil || supplier.IsBankrupt {
				supplier = findSupplier(w, contract.InputSectorID, buyer.ID, "")
				if supplier == nil {
					continue
				}
				contract.SupplierCorpID = supplier.ID
			}
			renewed := prng.IntRange(156, 312)
			if renewed > contract.RemainingWeeks {
				contract.RemainingWeeks = renewed
			}
			if need := div.InputRequirements[contract.InputSectorID]; need > 0 && contract.WeeklyUnits < need*1.05 {
				contract.WeeklyUnits = need * 1.05
			}
			contract.UnitPrice = node.SpotPricePerUnit
		}
		if contract.RemainingWeeks <= 0 {
			continue
		}
		units := math.Min(contract.WeeklyUnits, node.AvailableUnits)
		if sanctionsBlock(w, supplier.CountryID, div.CountryID) {
			units = 0
		} else if !prng.Chance(contract.Reliability) {
			units *= prng.Float64Range(0, 0.45)
		}
		cost := int64(units * float64(contract.UnitPrice))
		if cost > buyer.Cash && cost > 0 {
			units *= float64(maxInt64(buyer.Cash, 0)) / float64(cost)
			cost = buyer.Cash
		}
		if units > 0 && cost >= 0 {
			buyer.Cash -= cost
			supplier.Cash += cost
			div.InputInventory[contract.InputSectorID] += units
			node.AvailableUnits -= units
		}
		contract.RemainingWeeks--
		contracts = append(contracts, contract)
	}
	w.SupplyContracts = contracts

	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		for i := range corp.Divisions {
			div := &corp.Divisions[i]
			utilization := 1.0
			for _, inputID := range sortedFloatKeys(div.InputRequirements) {
				need := div.InputRequirements[inputID]
				available := div.InputInventory[inputID]
				// If long-term contracts cannot cover the shortfall, buy on the
				// global spot market. This prevents a missing supplier from
				// freezing production forever, at the cost of higher prices.
				if need > 0 && available < need {
					if node := w.SupplyChains[inputID]; node != nil && node.SpotPricePerUnit > 0 {
						shortfall := need - available
						maxUnits := float64(maxInt64(corp.Cash, 0)) / float64(node.SpotPricePerUnit)
						buy := math.Min(shortfall, maxUnits)
						if buy > 0 {
							corp.Cash -= int64(buy * float64(node.SpotPricePerUnit))
							div.InputInventory[inputID] += buy
							available += buy
						}
					}
				}
				ratio := 1.0
				if need > 0 && available < need {
					ratio = available / need
				}
				if ratio < utilization {
					utilization = ratio
				}
				consumed := math.Min(available, need*utilization)
				div.InputInventory[inputID] -= consumed
			}
			div.CapacityUtilization = clampFloat(utilization*100, 0, 100)
			div.SupplyRisk = clampFloat((1-utilization)*100, 0, 100)
		}
	}
}

func initializeDivisionInputs(corp *corporation.Corporation, sectorDefs map[string]struct {
	dependencies []string
	capital      float64
}) {
	if corp == nil {
		return
	}
	for i := range corp.Divisions {
		div := &corp.Divisions[i]
		if div.InputRequirements == nil {
			div.InputRequirements = make(map[string]float64)
		}
		if div.InputInventory == nil {
			div.InputInventory = make(map[string]float64)
		}
		def := sectorDefs[div.SectorID]
		for _, inputID := range def.dependencies {
			if div.InputRequirements[inputID] <= 0 {
				div.InputRequirements[inputID] = 70 + def.capital*60
			}
			if _, exists := div.InputInventory[inputID]; !exists {
				div.InputInventory[inputID] = div.InputRequirements[inputID] * 8
			}
		}
		if div.CapacityUtilization <= 0 {
			div.CapacityUtilization = 100
		}
	}
}

func dominantSectorCountry(w *domain.World, sectorID string) string {
	ids := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, keySector := range w.Countries[id].KeySectors {
			if keySector == sectorID {
				return id
			}
		}
	}
	if len(ids) > 0 {
		return ids[0]
	}
	return ""
}

func findSupplier(w *domain.World, sectorID, excludedCorpID, excludedCountryID string) *corporation.Corporation {
	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		if corp == nil || corp.ID == excludedCorpID || corp.CountryID == excludedCountryID || corp.IsBankrupt {
			continue
		}
		if corp.FindDivisionBySector(sectorID) != nil {
			return corp
		}
	}
	return nil
}

func findDivisionByID(corp *corporation.Corporation, divisionID string) *corporation.Division {
	if corp == nil {
		return nil
	}
	for i := range corp.Divisions {
		if corp.Divisions[i].ID == divisionID {
			return &corp.Divisions[i]
		}
	}
	return nil
}

func sanctionsBlock(w *domain.World, supplierCountryID, buyerCountryID string) bool {
	if supplierCountryID == buyerCountryID || supplierCountryID == "" || buyerCountryID == "" {
		return false
	}
	relation := w.Diplomacy[international.DiplomacyKey(supplierCountryID, buyerCountryID)]
	return relation != nil && relation.SanctionsActive
}

func sortedFloatKeys(values map[string]float64) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func supplyShockName(prng *rng.PRNG) string {
	shocks := []string{
		"Greve Portuária", "Embargo Repentino", "Falha de Refinaria", "Ciberataque Logístico",
		"Seca em Corredor Industrial", "Colapso de Fornecedor Sistêmico", "Terremoto em Zona Franca",
		"Colapso de Frete Marítimo", "Racionamento de Energia", "Quebra de Safra",
		"Bloqueio Ferroviário", "Falha de Energia em Data Center", "Escassez de Contêineres",
		"Sanção de Insumo Crítico", "Incêndio em Polo Químico", "Falha de Qualidade em Lote",
		"Greve de Caminhoneiros", "Contaminação de Mina", "Apagão em Corredor Logístico",
		"Desvio de Carga em Larga Escala",
	}
	return shocks[prng.Intn(len(shocks))]
}

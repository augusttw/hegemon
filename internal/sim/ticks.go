package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"math"
	"sort"
)

// Helper sorting functions to ensure bit-for-bit deterministic map iteration.
func sortedCorpIDs(w *domain.World) []string {
	keys := make([]string, 0, len(w.Corporations))
	for k := range w.Corporations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedPeopleIDs(w *domain.World) []string {
	keys := make([]string, 0, len(w.People))
	for k := range w.People {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedMarketKeys(w *domain.World) []string {
	keys := make([]string, 0, len(w.Markets))
	for k := range w.Markets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedEconomyIDs(w *domain.World) []string {
	keys := make([]string, 0, len(w.Economies))
	for k := range w.Economies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sortedParliamentIDs(w *domain.World) []string {
	keys := make([]string, 0, len(w.Parliaments))
	for k := range w.Parliaments {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TickWeekly processes 7-day operational updates.
func TickWeekly(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	TickSupplyChains(w, cal, prng, content)
	// 1. Process Active R&D Projects
	corpIDs := sortedCorpIDs(w)
	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		if corp.IsBankrupt {
			continue
		}
		var remainingProjects []corporation.RDProject
		for _, proj := range corp.ActiveRDProjects {
			proj.RemainingWeeks--
			proj.TotalInvested += proj.WeeklyFunding
			if proj.TotalWeeks > 0 {
				proj.ProgressPct = float64(proj.TotalWeeks-proj.RemainingWeeks) / float64(proj.TotalWeeks) * 100.0
			}

			if proj.RemainingWeeks <= 0 {
				corp.UnlockedTechIDs = append(corp.UnlockedTechIDs, proj.TechID)
				corp.TechRating += 5
				if corp.TechRating > 100 {
					corp.TechRating = 100
				}
				if div := corp.FindDivisionBySector(proj.SectorID); div != nil {
					div.TechAdvantage += 10
					if div.TechAdvantage > 100 {
						div.TechAdvantage = 100
					}
					div.QualityRating += 8
					if div.QualityRating > 100 {
						div.QualityRating = 100
					}
				}
				w.Archive.AddNews(cal.String(), "Tecnologia",
					fmt.Sprintf("%s Conclui Pesquisa em %s", corp.Name, proj.TechName),
					"Nova propriedade intelectual patenteada, elevando a competitividade setorial.", "Tech Frontier Journal")
				if corp.ID == w.PlayerCorpID {
					w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Avanço Tecnológico",
						fmt.Sprintf("Concluída a pesquisa em %s.", proj.TechName), "Tecnologia")
				}
			} else {
				remainingProjects = append(remainingProjects, proj)
			}
		}
		corp.ActiveRDProjects = remainingProjects
	}

	// 2. Process Intelligence Operations
	for _, cID := range corpIDs {
		agency, exists := w.IntelAgencies[cID]
		if !exists {
			continue
		}
		var activeOps []intelligence.IntelOperation
		for _, op := range agency.ActiveOperations {
			// Intelligence is not free: every active operation consumes its
			// weekly budget, independent of the agency's fixed overhead.
			if corp := w.Corporations[cID]; corp != nil {
				corp.Cash -= op.WeeklyCost
			}
			op.ProgressWeeks++
			if op.ProgressWeeks >= op.DurationWeeks {
				success := prng.IntRange(0, 100) < op.SuccessRate
				exposed := prng.IntRange(0, 100) < op.ExposureRisk

				if success {
					title, summary := resolveIntelSuccess(w, cal, op, agency)
					report := intelligence.IntelReport{
						ID:               fmt.Sprintf("rep_%d_%s", cal.TotalWeeks, op.ID),
						DateStr:          cal.String(),
						Category:         string(op.Type),
						Title:            title,
						Summary:          summary,
						EstimatedProbMin: prng.IntRange(65, 80),
						EstimatedProbMax: prng.IntRange(85, 98),
						Confidence:       intelligence.ConfidenceHigh,
						TargetEntityID:   op.TargetID,
						ExpiresWeeks:     24,
					}
					agency.AddReport(report)
				}
				if exposed && agency.CorpID == w.PlayerCorpID {
					applyIntelExposure(w, cal, op, agency)
				}
			} else {
				activeOps = append(activeOps, op)
			}
		}
		agency.ActiveOperations = activeOps
	}

	// 3. Weekly Revenue & Market Performance Settlement
	mKeys := sortedMarketKeys(w)
	for _, mKey := range mKeys {
		m := w.Markets[mKey]
		weeklyMarketPool := float64(m.AnnualMarketSize) / 52.0

		cShareKeys := make([]string, 0, len(m.MarketShares))
		for k := range m.MarketShares {
			cShareKeys = append(cShareKeys, k)
		}
		sort.Strings(cShareKeys)

		for _, corpID := range cShareKeys {
			sharePct := m.MarketShares[corpID]
			corp, exists := w.Corporations[corpID]
			if !exists || corp.IsBankrupt {
				continue
			}
			div := corp.FindDivisionBySector(m.SectorID)
			if div == nil {
				continue
			}
			utilization := div.CapacityUtilization / 100.0
			if utilization <= 0 && len(div.InputRequirements) == 0 {
				utilization = 1
			}
			if div.AnnualCapacity <= 0 {
				switch {
				case div.TrailingRevenue > 0:
					div.AnnualCapacity = div.TrailingRevenue
				case corp.AnnualRevenue > 0 && len(corp.Divisions) > 0:
					div.AnnualCapacity = corp.AnnualRevenue / int64(len(corp.Divisions))
				default:
					div.AnnualCapacity = div.Revenue
				}
			}
			earnedWeeklyRevenue := int64(weeklyMarketPool * (sharePct / 100.0) * utilization)
			weeklyCapacity := int64(float64(div.AnnualCapacity) / 52.0 * utilization)
			if weeklyCapacity > 0 && earnedWeeklyRevenue > weeklyCapacity {
				earnedWeeklyRevenue = weeklyCapacity
			}
			if earnedWeeklyRevenue < 0 {
				earnedWeeklyRevenue = 0
			}
			div.Revenue += earnedWeeklyRevenue
			corp.WeeklyRevenue += earnedWeeklyRevenue
		}
	}
	for i := range w.GovContracts {
		contract := &w.GovContracts[i]
		if contract.RemainingYears <= 0 || contract.WinnerCorpID == "" {
			continue
		}
		if winner := w.Corporations[contract.WinnerCorpID]; winner != nil && !winner.IsBankrupt {
			winner.WeeklyRevenue += contract.AnnualValue / 52
		}
	}

	// 4. Multi-Turn Situations, Rumors & Autonomous NPC Processing
	ProcessScheduledTriggers(w, cal, prng)
	ProcessActiveArcs(w, cal, prng, content)
	CheckAndGenerateSituations(w, cal, prng, content)
	CheckProceduralCorporateCrises(w, cal, prng)
	ProcessActiveSituations(w, cal, prng, content)
	ProcessRumorsAndIntel(w, cal, prng)
	ProcessNPCGoalsAndInitiatives(w, cal, prng, content)
	ProcessNemesisAndRivalries(w, cal, prng, content)
	ProcessMarketWarfare(w, cal, prng)
	ProcessDynastyRPG(w, cal, prng, content)
	ProcessCovertTacticalOps(w, cal, prng, content)
	ProcessHegemonProgression(w, cal)
	SimulateCorporateSolvencyAndRecovery(w, cal, prng)

	// 5. Narrative director: one weighted, novelty-aware event selection.
	ProcessLegislation(w, cal, prng, content)
	if w.PendingEvent == nil && w.PendingSituation == nil {
		if ev := DirectorPickEvent(w, cal, content, prng); ev != nil {
			w.PendingEvent = ev
		}
	}
}

// TickMonthly processes 4-week financial, payroll, and macro cycles.
func TickMonthly(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	RefreshCorporateInvestmentValues(w)
	corpIDs := sortedCorpIDs(w)
	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		if corp.IsBankrupt {
			continue
		}

		var monthlyOpEx int64
		for i := range corp.Divisions {
			div := &corp.Divisions[i]
			payroll := int64(div.EmployeeCount) * 1000 * 4
			laborDelta := LawTotalsFor(w, corp.CountryID).LaborCostDelta
			if laborDelta > 0.5 {
				laborDelta = 0.5
			} else if laborDelta < -0.3 {
				laborDelta = -0.3
			}
			payroll = int64(float64(payroll) * (1 + laborDelta))
			// Pricing strategy is a real trade-off: predatory pricing buys share
			// with margin, premium pricing buys margin with share.
			strategyMargin := 0.0
			switch div.PricingStrategy {
			case corporation.PricingPredatory:
				strategyMargin = -0.09
			case corporation.PricingPremium:
				strategyMargin = 0.06
			}
			effectiveMargin := div.ProfitMargin + strategyMargin
			if effectiveMargin > 0.95 {
				effectiveMargin = 0.95
			}
			if effectiveMargin < -0.30 {
				effectiveMargin = -0.30
			}
			// The division margin already covers its operating cost base,
			// including payroll. Split it for display without double-counting.
			opCost := int64(float64(div.Revenue)*(1.0-effectiveMargin)) - payroll
			if opCost < 0 {
				opCost = 0
			}
			div.OperatingExpense = opCost + payroll
			monthlyOpEx += div.OperatingExpense

			// Idle capacity carries maintenance, insurance and depreciation.
			// Overbuilding is therefore a strategic cost, not a free valuation.
			monthlyCapacity := float64(div.AnnualCapacity) / 12.0
			idle := monthlyCapacity - float64(div.Revenue)
			if idle > 0 {
				monthlyOpEx += int64(idle * 0.12)
			}

			div.BlendTrailingRevenue(div.Revenue)
			if div.AnnualCapacity <= 0 {
				div.AnnualCapacity = div.TrailingRevenue
			}
			div.Revenue = 0
		}

		var rdCost int64
		for _, proj := range corp.ActiveRDProjects {
			rdCost += proj.WeeklyFunding * 4
		}
		monthlyOpEx += rdCost

		// The protagonist's executive package is a real corporate expense.
		if player := w.GetPlayer(); player != nil && player.ID == corp.CEO_ID && player.EmployerCorpID == corp.ID {
			monthlyOpEx += player.Salary / 12
		}

		if agency, ok := w.IntelAgencies[corp.ID]; ok {
			monthlyOpEx += agency.WeeklyBudget * 4
		}

		var monthlyInterest int64
		for _, debt := range corp.DebtFacilities {
			monthlyInterest += int64(float64(debt.Principal) * (debt.InterestRate / 12.0))
		}

		totalInflow := corp.WeeklyRevenue
		totalOutflow := monthlyOpEx + monthlyInterest
		monthlyNetIncome := totalInflow - totalOutflow

		corp.Cash += monthlyNetIncome
		corp.WeeklyOpEx = monthlyOpEx / 4
		corp.WeeklyNetIncome = monthlyNetIncome / 4
		corp.BlendTrailingFinancials(totalInflow, monthlyNetIncome)
		corp.AnnualRevenue += totalInflow
		corp.AnnualNetIncome += monthlyNetIncome
		corp.QuarterRevenue += totalInflow
		corp.QuarterNetIncome += monthlyNetIncome
		corp.WeeklyRevenue = 0

		if corp.Cash < -100000000 && corp.TotalDebt > corp.Valuation*2 {
			corp.IsBankrupt = true
			w.Archive.AddNews(cal.String(), "Empresas",
				fmt.Sprintf("%s Entra em Recuperação Judicial por Insolvência", corp.Name),
				"Grave crise de liquidez força o conglomerado a intervenção por credores.", "Gazeta Financeira Global")
		}

		corp.RecalculateValuation()
	}

	peopleIDs := sortedPeopleIDs(w)
	for _, pID := range peopleIDs {
		p := w.People[pID]
		if !p.IsAlive {
			continue
		}
		monthlySalary := p.Salary / 12
		p.Wealth += monthlySalary
	}

	econIDs := sortedEconomyIDs(w)
	for _, eID := range econIDs {
		econ := w.Economies[eID]
		econ.InflationRate += prng.Float64Range(-0.001, 0.001)
		if econ.InflationRate < 0.005 {
			econ.InflationRate = 0.005
		}

		econ.UpdateCentralBankRate()
		econ.ProgressMacroCycle()
	}
}

// TickQuarterly processes 13-week fiscal filings, tax, dividends, and market share rebalancing.
func TickQuarterly(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	RefreshCorporateInvestmentValues(w)
	PublishQuarterlyResults(w, cal, prng)
	corpIDs := sortedCorpIDs(w)
	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		if corp.IsBankrupt {
			continue
		}

		taxRate := 0.25
		if country, ok := w.Countries[corp.CountryID]; ok {
			taxRate = country.BaseTaxRate
		}
		taxRate += LawTotalsFor(w, corp.CountryID).TaxDelta
		if taxRate < 0.05 {
			taxRate = 0.05
		} else if taxRate > 0.60 {
			taxRate = 0.60
		}

		quarterlyProfit := corp.QuarterNetIncome
		if quarterlyProfit > 0 {
			taxDue := int64(float64(quarterlyProfit) * taxRate)
			corp.Cash -= taxDue

			payoutPct := corp.DividendPayoutPct
			if payoutPct <= 0 && corp.IsPubliclyTraded {
				payoutPct = 0.15
			}

			if corp.Cash > 5000000 && payoutPct > 0 {
				divPool := int64(float64(quarterlyProfit) * payoutPct)
				if divPool > corp.Cash/2 {
					divPool = corp.Cash / 2
				}
				corp.Cash -= divPool
				corp.DividendsPaid += divPool

				if corp.TotalShares > 0 {
					capKeys := make([]string, 0, len(corp.CapTable))
					for k := range corp.CapTable {
						capKeys = append(capKeys, k)
					}
					sort.Strings(capKeys)

					for _, shareholderID := range capKeys {
						shares := corp.CapTable[shareholderID]
						payout := int64(float64(divPool) * (float64(shares) / float64(corp.TotalShares)))
						if person, ok := w.People[shareholderID]; ok && person.IsAlive {
							person.Wealth += payout
						} else if holdingCorp, ok := w.Corporations[shareholderID]; ok && !holdingCorp.IsBankrupt {
							holdingCorp.Cash += payout
						} else if family, ok := w.Families[shareholderID]; ok {
							family.TrustFundCash += payout
						}
					}
				}
			}
		}

		for i := range corp.Board {
			member := &corp.Board[i]
			if quarterlyProfit > 0 {
				gain := prng.IntRange(1, 4)
				if member.Preference == corporation.DirectorPrefDividends && corp.DividendPayoutPct > 0 {
					gain += 2
				}
				member.Approval = int(math.Min(100, float64(member.Approval+gain)))
			} else {
				member.Approval = int(math.Max(0, float64(member.Approval-prng.IntRange(1, 5))))
			}
		}
		corp.RecalculateValuation()
		corp.QuarterRevenue = 0
		corp.QuarterNetIncome = 0
	}

	RefreshMarketShares(w)
}

// TickAnnual processes 52-week aging, dynasty succession, births, marriages, elections, and GDP updates.
func TickAnnual(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	for _, m := range w.Markets {
		growth := m.GrowthRate
		if growth < -0.2 {
			growth = -0.2
		}
		if growth > 0.4 {
			growth = 0.4
		}
		m.AnnualMarketSize = int64(float64(m.AnnualMarketSize) * (1.0 + growth))
		if m.AnnualMarketSize < 10_000_000 {
			m.AnnualMarketSize = 10_000_000
		}
	}
	for i := range w.GovContracts {
		if w.GovContracts[i].RemainingYears > 0 {
			w.GovContracts[i].RemainingYears--
		}
	}
	corpIDs := sortedCorpIDs(w)
	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		corp.RecalculateValuation()
		corp.AnnualRevenue = 0
		corp.AnnualNetIncome = 0
	}

	// 1. Dynastic Births & Spousal Marriage for Protagonist Family
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player != nil && player.IsAlive && fam != nil {
		// If player is unmarried and between 24 and 45, chance of marriage
		if player.SpouseID == "" && player.Age >= 24 && player.Age <= 50 && prng.Chance(0.20) {
			culture := "Aethelgardian"
			if country, ok := w.Countries[player.CountryID]; ok {
				culture = country.Culture
			}
			cNames := content.CultureNames[culture]
			sFirst := "Victoria"
			sLast := "Mercer"
			if len(cNames.FirstNamesFemale) > 0 {
				sFirst = cNames.FirstNamesFemale[prng.Intn(len(cNames.FirstNamesFemale))]
			}
			if len(cNames.Surnames) > 0 {
				sLast = cNames.Surnames[prng.Intn(len(cNames.Surnames))]
			}

			spouseID := fmt.Sprintf("person_spouse_%d", cal.TotalWeeks)
			spouse := &person.Person{
				ID:             spouseID,
				FirstName:      sFirst,
				LastName:       sLast,
				Gender:         "Female",
				BirthYear:      cal.Year - prng.IntRange(22, 38),
				Age:            prng.IntRange(22, 38),
				CountryID:      player.CountryID,
				FamilyID:       fam.ID,
				SpouseID:       player.ID,
				Wealth:         20000000,
				Salary:         500000,
				Health:         95,
				Energy:         95,
				PublicTrust:    75,
				Role:           person.RoleHeir,
				EmployerCorpID: player.EmployerCorpID,
				PositionTitle:  "Philanthropic Chair & Spouse",
				IsAlive:        true,
				Traits:         []person.Trait{person.TraitDiplomatic, person.TraitCharismatic},
				Biography:      "Dynastic partner uniting influential capital networks.",
			}
			w.People[spouseID] = spouse
			player.SpouseID = spouseID
			fam.AddMember(spouseID)

			w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Casamento Dinástico",
				fmt.Sprintf("%s contraiu matrimônio com %s da Casa %s.", player.FullName(), spouse.FullName(), sLast), "Pessoal")
		}

		// If married and under 48, chance of having children
		if player.SpouseID != "" && player.Age >= 22 && player.Age <= 48 && len(player.ChildrenIDs) < 4 && prng.Chance(0.35) {
			culture := "Aethelgardian"
			if country, ok := w.Countries[player.CountryID]; ok {
				culture = country.Culture
			}
			cNames := content.CultureNames[culture]
			childFirst := "Alexander"
			gender := "Male"
			if prng.Chance(0.50) {
				gender = "Female"
				if len(cNames.FirstNamesFemale) > 0 {
					childFirst = cNames.FirstNamesFemale[prng.Intn(len(cNames.FirstNamesFemale))]
				}
			} else {
				if len(cNames.FirstNamesMale) > 0 {
					childFirst = cNames.FirstNamesMale[prng.Intn(len(cNames.FirstNamesMale))]
				}
			}

			childID := fmt.Sprintf("person_child_%d_%d", cal.TotalWeeks, len(player.ChildrenIDs)+1)
			child := &person.Person{
				ID:            childID,
				FirstName:     childFirst,
				LastName:      fam.Surname,
				Gender:        gender,
				BirthYear:     cal.Year,
				Age:           0,
				CountryID:     player.CountryID,
				FamilyID:      fam.ID,
				FatherID:      player.ID,
				MotherID:      player.SpouseID,
				Wealth:        1000000,
				Salary:        0,
				Health:        100,
				Energy:        100,
				PublicTrust:   50,
				Role:          person.RoleHeir,
				PositionTitle: "Herdeiro Dinástico",
				IsAlive:       true,
				Traits:        []person.Trait{person.TraitProdigy, person.TraitVisionary},
				Attributes: person.AttributeSet{
					Intelligence:   prng.IntRange(75, 98),
					Charisma:       prng.IntRange(70, 95),
					Ambition:       prng.IntRange(80, 98),
					Discipline:     prng.IntRange(75, 95),
					Creativity:     prng.IntRange(75, 95),
					Leadership:     prng.IntRange(75, 95),
					Negotiation:    prng.IntRange(70, 95),
					Finance:        prng.IntRange(75, 95),
					Administration: prng.IntRange(70, 90),
					Technology:     prng.IntRange(75, 95),
					Politics:       prng.IntRange(70, 90),
					Network:        prng.IntRange(70, 90),
				},
				Biography: fmt.Sprintf("Filho direto de %s, preparado para a liderança do império.", player.FullName()),
			}
			w.People[childID] = child
			player.AddChild(childID)
			fam.AddMember(childID)

			if fam.Will.PrimaryHeirID == "" || fam.Will.PrimaryHeirID == player.ID {
				fam.Will.PrimaryHeirID = childID
			}

			w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Nascimento de um Herdeiro",
				fmt.Sprintf("Nasceu um novo herdeiro, %s, filho de %s.", child.FullName(), player.FullName()), "Pessoal")
		}
	}

	// 2. Dynastic Aging & Natural Mortality
	peopleIDs := sortedPeopleIDs(w)
	for _, pID := range peopleIDs {
		p := w.People[pID]
		if !p.IsAlive {
			continue
		}
		p.Age++
		if p.ID == w.PlayerPersonID && p.Age >= 18 && p.Role == person.RoleHeir {
			if corp := w.GetPlayerCorp(); corp != nil && corp.CEO_ID == p.ID {
				p.Role = person.RoleCEO
				p.PositionTitle = fmt.Sprintf("Herdeiro Dinástico & CEO de %s", corp.Name)
				w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Fim da Regência",
					fmt.Sprintf("%s atingiu a maioridade e assumiu plenos poderes sobre a Casa e o conglomerado.", p.FullName()), "Pessoal")
			}
		}

		// Health degradation
		if p.Age > 65 {
			healthLoss := prng.IntRange(2, 8)
			p.Health -= healthLoss
			if p.Health < 0 {
				p.Health = 0
			}
		}

		// Realistic Age-Bracket Mortality
		var mortalityRisk float64
		if p.Age > 90 {
			mortalityRisk = 0.80
		} else if p.Age > 85 {
			mortalityRisk = 0.50
		} else if p.Age > 80 {
			mortalityRisk = 0.30
		} else if p.Age > 75 {
			mortalityRisk = 0.15
		} else if p.Age > 70 || p.Health <= 15 {
			mortalityRisk = 0.08
		}

		if mortalityRisk > 0 && prng.Chance(mortalityRisk) {
			p.IsAlive = false
			p.DeathYear = cal.Year
			p.DeathCause = "Causas naturais"
			vacatedCEOSeats := vacateDeceasedOffices(w, p)
			w.Archive.AddNews(cal.String(), "Sociedade",
				fmt.Sprintf("Falecimento de Figura Proeminente: %s", p.FullName()),
				fmt.Sprintf("%s faleceu aos %d anos de idade.", p.FullName(), p.Age),
				"Arquivo Necrológico")

			if p.ID == w.PlayerPersonID {
				// The dynasty must transition even if a board vote previously removed
				// the protagonist from the CEO seat or an old save lacks employer data.
				ExecuteDynasticSuccession(w, cal, prng)
			}
			for _, vacatedCorp := range vacatedCEOSeats {
				if vacatedCorp.CEO_ID == "" {
					AppointNewAICEO(w, vacatedCorp, cal, prng, content)
				}
			}
		}
	}

	// 3. Parliamentary Elections
	parlIDs := sortedParliamentIDs(w)
	for _, pID := range parlIDs {
		parl := w.Parliaments[pID]
		parl.WeeksUntilElection -= 52
		if parl.WeeksUntilElection <= 0 {
			parl.WeeksUntilElection = 208

			econ := w.Economies[pID]
			salience := w.IssueSalience[pID]
			var totalPopularity float64
			for i := range parl.Parties {
				party := &parl.Parties[i]
				swing := prng.Float64Range(-3.0, 3.0)
				if econ != nil {
					if party.InPower {
						swing += (econ.GDPGrowthRate - 0.02) * 80
						swing -= math.Max(0, econ.UnemploymentRate-0.07) * 70
						swing -= math.Max(0, econ.InflationRate-0.04) * 90
					} else {
						swing += math.Max(0, econ.UnemploymentRate-0.07) * 25
						swing += math.Max(0, econ.InflationRate-0.04) * 30
					}
				}
				if salience != nil && party.InPower {
					swing -= float64(salience.Corruption) * 0.08
					swing += float64(salience.JobSecurity) * 0.02
				}
				if playerCorp := w.GetPlayerCorp(); playerCorp != nil && playerCorp.CountryID == pID {
					swing += (float64(playerCorp.GovAccess) - 40) * 0.03
					if party.CorporateAffinity >= 60 {
						swing += float64(playerCorp.GovAccess) * 0.02
					}
				}
				party.Popularity += swing
				if party.Popularity < 5.0 {
					party.Popularity = 5.0
				} else if party.Popularity > 95.0 {
					party.Popularity = 95.0
				}
				totalPopularity += party.Popularity
			}

			maxSeats := 0
			var winnerIdx int
			for i := range parl.Parties {
				party := &parl.Parties[i]
				party.Seats = int(math.Round((party.Popularity / totalPopularity) * float64(parl.TotalSeats)))
				party.InPower = false
				if party.Seats > maxSeats {
					maxSeats = party.Seats
					winnerIdx = i
				}
			}
			parl.Parties[winnerIdx].InPower = true

			w.Archive.AddNews(cal.String(), "Política",
				fmt.Sprintf("Resultados das Eleições: %s Vence e Assume o Governo", parl.Parties[winnerIdx].Name),
				fmt.Sprintf("Maioria parlamentar consolidada com %d cadeiras conquistadas.", maxSeats),
				"Gazeta Nacional")
		}
	}

	// 4. Macro GDP Growth Application
	econIDs := sortedEconomyIDs(w)
	for _, eID := range econIDs {
		econ := w.Economies[eID]
		growthFactor := 1.0 + econ.GDPGrowthRate
		econ.GDP = int64(float64(econ.GDP) * growthFactor)
		if econ.GDP < 1000000000 {
			econ.GDP = 1000000000
		}
	}
}

// vacateDeceasedOffices removes every active authority reference before a
// succession is attempted. A person may lead a corporation that differs from
// EmployerCorpID, so looking only at the employment record is insufficient.
func vacateDeceasedOffices(w *domain.World, deceased *person.Person) []*corporation.Corporation {
	var vacatedCEOSeats []*corporation.Corporation
	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		if corp.CEO_ID == deceased.ID {
			corp.CEO_ID = ""
			vacatedCEOSeats = append(vacatedCEOSeats, corp)
		}
		if corp.CFO_ID == deceased.ID {
			corp.CFO_ID = ""
		}
		if corp.COO_ID == deceased.ID {
			corp.COO_ID = ""
		}
		if corp.CTO_ID == deceased.ID {
			corp.CTO_ID = ""
		}
		board := corp.Board[:0]
		for _, director := range corp.Board {
			if director.PersonID != deceased.ID && director.RepresentingID != deceased.ID {
				board = append(board, director)
			}
		}
		corp.Board = board
		for i := range corp.Divisions {
			if corp.Divisions[i].ManagerPersonID == deceased.ID {
				corp.Divisions[i].ManagerPersonID = ""
			}
		}
	}
	for _, parliament := range w.Parliaments {
		if parliament.PrimeMinisterPersonID == deceased.ID {
			parliament.PrimeMinisterPersonID = ""
		}
		for i := range parliament.Parties {
			if parliament.Parties[i].LeaderPersonID == deceased.ID {
				parliament.Parties[i].LeaderPersonID = ""
			}
		}
	}
	deceased.Contract = nil
	deceased.EmployerCorpID = ""
	deceased.Role = person.RoleRetired
	deceased.PositionTitle = "Falecido"
	return vacatedCEOSeats
}

// AppointNewAICEO generates and installs a new CEO when an AI leader passes away.
func AppointNewAICEO(w *domain.World, corp *corporation.Corporation, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	culture := "Aethelgardian"
	if country, ok := w.Countries[corp.CountryID]; ok {
		culture = country.Culture
	}

	cNames := content.CultureNames[culture]
	first := "Arthur"
	last := "Pendleton"
	if len(cNames.FirstNamesMale) > 0 {
		first = cNames.FirstNamesMale[prng.Intn(len(cNames.FirstNamesMale))]
	}
	if len(cNames.Surnames) > 0 {
		last = cNames.Surnames[prng.Intn(len(cNames.Surnames))]
	}

	newCEOID := fmt.Sprintf("person_ceo_%s_%d", corp.Ticker, cal.TotalWeeks)
	newCEO := &person.Person{
		ID:             newCEOID,
		FirstName:      first,
		LastName:       last,
		Gender:         "Male",
		BirthYear:      cal.Year - prng.IntRange(42, 58),
		Age:            prng.IntRange(42, 58),
		CountryID:      corp.CountryID,
		Wealth:         int64(float64(corp.Valuation) * 0.02),
		Salary:         3000000,
		Health:         90,
		Energy:         92,
		PublicTrust:    corp.PublicTrust,
		Role:           person.RoleCEO,
		EmployerCorpID: corp.ID,
		PositionTitle:  fmt.Sprintf("Diretor-Presidente (CEO) de %s", corp.Name),
		IsAlive:        true,
		Traits:         []person.Trait{person.Trait(corp.Personality)},
		Attributes: person.AttributeSet{
			Intelligence:   prng.IntRange(75, 95),
			Charisma:       prng.IntRange(70, 90),
			Ambition:       prng.IntRange(80, 95),
			Discipline:     prng.IntRange(75, 90),
			Creativity:     prng.IntRange(70, 85),
			Leadership:     prng.IntRange(80, 95),
			Negotiation:    prng.IntRange(75, 90),
			Finance:        prng.IntRange(75, 90),
			Administration: prng.IntRange(75, 90),
			Technology:     corp.TechRating,
			Politics:       corp.GovAccess,
			Network:        prng.IntRange(75, 95),
		},
		Biography: fmt.Sprintf("Novo Diretor-Presidente assumindo a liderança de %s para uma nova era estratégica.", corp.Name),
	}

	w.People[newCEOID] = newCEO
	corp.CEO_ID = newCEOID

	if len(corp.Board) > 0 {
		corp.Board[0].PersonID = newCEOID
		corp.Board[0].Approval = 85
	}

	w.Archive.AddNews(cal.String(), "Empresas",
		fmt.Sprintf("%s Nomeia %s como Novo CEO", corp.Name, newCEO.FullName()),
		"O Conselho de Administração confirmou a sucessão na diretoria executiva.", "Executive Wire")
}

// ExecuteDynasticSuccession transitions empire leadership to the appointed heir or family member.
func ExecuteDynasticSuccession(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	playerFam := w.GetPlayerFamily()
	if playerFam == nil {
		w.GameOver = true
		w.GameOverReason = "Seu protagonista faleceu sem uma dinastia familiar estruturada."
		return
	}

	oldPlayer := w.People[w.PlayerPersonID]
	var successor *person.Person
	if playerFam.Will.PrimaryHeirID != "" && playerFam.Will.PrimaryHeirID != w.PlayerPersonID {
		if heir, ok := w.People[playerFam.Will.PrimaryHeirID]; ok && heir.IsAlive && heir.Age >= 18 {
			successor = heir
		}
	}

	if successor == nil {
		successor = bestDynasticSuccessor(w, playerFam.MemberIDs, w.PlayerPersonID, true)
	}

	regency := false
	if successor == nil {
		// A living minor preserves the legal continuity of the House. The board
		// governs as a regency until adulthood instead of ending the campaign.
		successor = bestDynasticSuccessor(w, playerFam.MemberIDs, w.PlayerPersonID, false)
		regency = successor != nil && successor.Age < 18
	}

	if successor == nil {
		w.GameOver = true
		w.GameOverReason = "A Casa foi extinta: nenhum membro vivo permaneceu para assumir a sucessão."
		return
	}

	corp := w.GetPlayerCorp()
	corpName := "o conglomerado familiar"
	if corp != nil {
		corpName = corp.Name
		successor.EmployerCorpID = corp.ID
	}
	w.PlayerPersonID = successor.ID
	if regency {
		successor.Role = person.RoleHeir
		successor.PositionTitle = fmt.Sprintf("Herdeiro sob Regência da Casa %s", playerFam.Surname)
	} else {
		successor.Role = person.RoleCEO
		successor.PositionTitle = fmt.Sprintf("Herdeiro Dinástico & CEO de %s", corpName)
	}
	playerFam.HeadPersonID = successor.ID
	playerFam.GenerationsCount++
	w.GameOver = false
	w.GameOverReason = ""

	// Point the will at the next living member, avoiding a stale self-reference.
	if next := bestDynasticSuccessor(w, playerFam.MemberIDs, successor.ID, true); next != nil {
		playerFam.Will.PrimaryHeirID = next.ID
	} else if next := bestDynasticSuccessor(w, playerFam.MemberIDs, successor.ID, false); next != nil {
		playerFam.Will.PrimaryHeirID = next.ID
	} else {
		playerFam.Will.PrimaryHeirID = ""
	}

	if oldPlayer == nil {
		return
	}
	settleEstateTax(w, playerFam, oldPlayer, cal)

	if regency && w.Archive != nil {
		w.Archive.AddNews(cal.String(), "Dinastia",
			fmt.Sprintf("Conselho de Regência Assume a Casa %s", playerFam.Surname),
			fmt.Sprintf("%s, aos %d anos, tornou-se titular da dinastia sob tutela temporária do conselho.", successor.FullName(), successor.Age),
			"Crônica das Casas")
	}

	heirPct := playerFam.Will.HeirSharePct
	if heirPct <= 0 || heirPct > 1.0 {
		heirPct = 0.60
	}
	trustPct := playerFam.Will.TrustPct
	if trustPct < 0 || trustPct > (1.0-heirPct) {
		trustPct = 0.20
	}
	remPct := 1.0 - heirPct - trustPct
	if remPct < 0 {
		remPct = 0
	}

	var otherHeirs []*person.Person
	for _, mID := range playerFam.MemberIDs {
		if mID != oldPlayer.ID && mID != successor.ID {
			if mem, ok := w.People[mID]; ok && mem.IsAlive {
				if mem.ID == oldPlayer.SpouseID && spouseHasSeparateProperty(playerFam, oldPlayer.ID, mem.ID) {
					continue
				}
				otherHeirs = append(otherHeirs, mem)
			}
		}
	}

	if oldPlayer != nil {
		inheritedCash := int64(float64(oldPlayer.Wealth) * heirPct)
		trustCash := int64(float64(oldPlayer.Wealth) * trustPct)
		playerFam.TrustFundCash += trustCash
		successor.Wealth += inheritedCash

		if len(otherHeirs) > 0 && remPct > 0 {
			cashPerOther := int64(float64(oldPlayer.Wealth) * remPct / float64(len(otherHeirs)))
			for _, other := range otherHeirs {
				other.Wealth += cashPerOther
			}
		}
	}

	for _, corp := range w.Corporations {
		if corp == nil || corp.CapTable == nil {
			continue
		}
		oldShares, hasShares := corp.CapTable[oldPlayer.ID]
		if !hasShares || oldShares <= 0 {
			continue
		}

		delete(corp.CapTable, oldPlayer.ID)

		var allocatedShares int64
		if len(otherHeirs) > 0 && remPct > 0 {
			sharesPerOther := int64(float64(oldShares) * remPct / float64(len(otherHeirs)))
			for _, other := range otherHeirs {
				corp.CapTable[other.ID] += sharesPerOther
				allocatedShares += sharesPerOther
			}
		}

		trustShares := int64(float64(oldShares) * trustPct)
		if trustShares > 0 {
			corp.CapTable[playerFam.ID] += trustShares
			allocatedShares += trustShares
		}

		successorShares := oldShares - allocatedShares
		if successorShares > 0 {
			corp.CapTable[successor.ID] += successorShares
		}

		for i := range corp.Board {
			if corp.Board[i].PersonID == oldPlayer.ID || corp.Board[i].RepresentingID == oldPlayer.ID {
				corp.Board[i].PersonID = successor.ID
				corp.Board[i].RepresentingID = successor.ID
				corp.Board[i].SharesOwned = corp.CapTable[successor.ID]
				corp.Board[i].IsPlayer = (successor.ID == w.PlayerPersonID)
				corp.Board[i].Approval = 90
				corp.Board[i].Loyalty = 100
			}
		}
	}

	if corp != nil {
		corp.CEO_ID = successor.ID
	}

	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Sucessão Dinástica",
		fmt.Sprintf("%s assumiu a liderança da Casa %s (Geração %d).",
			successor.FullName(), playerFam.Surname, playerFam.GenerationsCount), "Pessoal")
}

func bestDynasticSuccessor(w *domain.World, memberIDs []string, excludedID string, adultsOnly bool) *person.Person {
	var candidates []*person.Person
	for _, memberID := range memberIDs {
		candidate := w.People[memberID]
		if candidate == nil || candidate.ID == excludedID || !candidate.IsAlive {
			continue
		}
		if adultsOnly && candidate.Age < 18 {
			continue
		}
		candidates = append(candidates, candidate)
	}
	sort.Slice(candidates, func(i, j int) bool {
		// Direct descendants take precedence, followed by capability and age.
		iChild := candidates[i].FatherID == excludedID || candidates[i].MotherID == excludedID
		jChild := candidates[j].FatherID == excludedID || candidates[j].MotherID == excludedID
		if iChild != jChild {
			return iChild
		}
		iScore := candidates[i].Attributes.Leadership + candidates[i].Attributes.Finance + candidates[i].Attributes.Politics
		jScore := candidates[j].Attributes.Leadership + candidates[j].Attributes.Finance + candidates[j].Attributes.Politics
		if iScore != jScore {
			return iScore > jScore
		}
		if candidates[i].Age != candidates[j].Age {
			return candidates[i].Age > candidates[j].Age
		}
		return candidates[i].ID < candidates[j].ID
	})
	if len(candidates) == 0 {
		return nil
	}
	return candidates[0]
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/market"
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
			op.ProgressWeeks++
			if op.ProgressWeeks >= op.DurationWeeks {
				success := prng.IntRange(0, 100) < op.SuccessRate
				exposed := prng.IntRange(0, 100) < op.ExposureRisk

				if success {
					targetName := op.TargetID
					if tCorp, exists := w.Corporations[op.TargetID]; exists {
						targetName = tCorp.Name
					}
					report := intelligence.IntelReport{
						ID:               fmt.Sprintf("rep_%d_%s", cal.TotalWeeks, op.ID),
						DateStr:          cal.String(),
						Category:         string(op.Type),
						Title:            fmt.Sprintf("Operation Success: %s", op.Type),
						Summary:          fmt.Sprintf("Covert mission against %s yielded actionable strategic intel.", targetName),
						EstimatedProbMin: prng.IntRange(65, 80),
						EstimatedProbMax: prng.IntRange(85, 98),
						Confidence:       intelligence.ConfidenceHigh,
						TargetEntityID:   op.TargetID,
						ExpiresWeeks:     24,
					}
					agency.AddReport(report)
				}
				if exposed && agency.CorpID == w.PlayerCorpID {
					w.Archive.AddNews(cal.String(), "Inteligência",
						"Infiltração de Espionagem Corporativa Detectada",
						"Autoridades de contrainteligência reportam tentativa ilícita de vigilância no setor corporativo.",
						"Sentinela de Inteligência")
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
			earnedWeeklyRevenue := int64(weeklyMarketPool * (sharePct / 100.0))
			div.Revenue += earnedWeeklyRevenue
			corp.WeeklyRevenue += earnedWeeklyRevenue
		}
	}

	// 4. Check for Random Game Events
	if w.PendingEvent == nil && len(content.Events) > 0 {
		player := w.GetPlayer()
		playerCorp := w.GetPlayerCorp()

		for i := range content.Events {
			ev := &content.Events[i]
			if ev.CooldownWeeks > 0 && int(cal.TotalWeeks)-ev.LastTriggeredWeek < ev.CooldownWeeks {
				continue
			}

			if ev.ConditionMinAge > 0 && (player == nil || player.Age < ev.ConditionMinAge) {
				continue
			}
			if ev.ConditionMaxAge > 0 && (player == nil || player.Age > ev.ConditionMaxAge) {
				continue
			}
			if ev.ConditionUnmarried && (player == nil || player.SpouseID != "") {
				continue
			}
			if ev.ConditionHasAdultChildren {
				hasAdult := false
				if player != nil {
					for _, cID := range player.ChildrenIDs {
						if child, ok := w.People[cID]; ok && child.Age >= 18 {
							hasAdult = true
							break
						}
					}
				}
				if !hasAdult {
					continue
				}
			}
			if ev.ConditionHasCorp && playerCorp == nil {
				continue
			}
			if ev.ConditionPubliclyTraded && (playerCorp == nil || !playerCorp.IsPubliclyTraded) {
				continue
			}
			if ev.ConditionMinCash > 0 && (player == nil || player.Wealth < ev.ConditionMinCash) {
				continue
			}

			if prng.Chance(ev.BaseProbability * 0.15) {
				evCopy := *ev
				evCopy.LastTriggeredWeek = int(cal.TotalWeeks)
				w.PendingEvent = &evCopy
				break
			}
		}
	}
}

// TickMonthly processes 4-week financial, payroll, and macro cycles.
func TickMonthly(w *domain.World, cal *calendar.Date, prng *rng.PRNG) {
	corpIDs := sortedCorpIDs(w)
	for _, cID := range corpIDs {
		corp := w.Corporations[cID]
		if corp.IsBankrupt {
			continue
		}

		var monthlyOpEx int64
		for i := range corp.Divisions {
			div := &corp.Divisions[i]
			opCost := int64(float64(div.Revenue) * (1.0 - div.ProfitMargin))
			payroll := int64(div.EmployeeCount) * 1000 * 4
			div.OperatingExpense = opCost + payroll
			monthlyOpEx += div.OperatingExpense
			div.Revenue = 0
		}

		var rdCost int64
		for _, proj := range corp.ActiveRDProjects {
			rdCost += proj.WeeklyFunding * 4
		}
		monthlyOpEx += rdCost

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
		corp.AnnualRevenue += totalInflow
		corp.AnnualNetIncome += monthlyNetIncome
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

		quarterlyProfit := corp.AnnualNetIncome / 4
		if quarterlyProfit > 0 {
			taxDue := int64(float64(quarterlyProfit) * taxRate)
			corp.Cash -= taxDue

			if corp.Cash > 10000000 {
				divPool := int64(float64(quarterlyProfit) * 0.10)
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
						if person, ok := w.People[shareholderID]; ok {
							person.Wealth += payout
						}
					}
				}
			}
		}

		for i := range corp.Board {
			member := &corp.Board[i]
			if quarterlyProfit > 0 {
				member.Approval = int(math.Min(100, float64(member.Approval+prng.IntRange(1, 4))))
			} else {
				member.Approval = int(math.Max(0, float64(member.Approval-prng.IntRange(1, 5))))
			}
		}
	}

	mKeys := sortedMarketKeys(w)
	for _, mKey := range mKeys {
		m := w.Markets[mKey]
		var competitors []market.CompetitorProfile
		for _, cID := range corpIDs {
			corp := w.Corporations[cID]
			if corp.IsBankrupt {
				continue
			}
			div := corp.FindDivisionBySector(m.SectorID)
			if div != nil && corp.CountryID == m.CountryID {
				competitors = append(competitors, market.CompetitorProfile{
					CorpID:            corp.ID,
					PriceLevel:        1.0,
					QualityRating:     div.QualityRating,
					TechAdvantage:     div.TechAdvantage,
					BrandPower:        div.BrandPower,
					DistributionReach: div.DistributionReach,
				})
			}
		}
		if len(competitors) > 0 {
			m.RecalculateMarketShares(competitors)
		}
	}
}

// TickAnnual processes 52-week aging, dynasty succession, births, marriages, elections, and GDP updates.
func TickAnnual(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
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
			w.Archive.AddNews(cal.String(), "Sociedade",
				fmt.Sprintf("Falecimento de Figura Proeminente: %s", p.FullName()),
				fmt.Sprintf("%s faleceu aos %d anos de idade.", p.FullName(), p.Age),
				"Arquivo Necrológico")

			if p.EmployerCorpID != "" {
				if corp, ok := w.Corporations[p.EmployerCorpID]; ok && corp.CEO_ID == p.ID {
					if p.ID == w.PlayerPersonID {
						ExecuteDynasticSuccession(w, cal, prng)
					} else {
						AppointNewAICEO(w, corp, cal, prng, content)
					}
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

			var totalPopularity float64
			for i := range parl.Parties {
				party := &parl.Parties[i]
				party.Popularity += prng.Float64Range(-6.0, 6.0)
				if party.Popularity < 5.0 {
					party.Popularity = 5.0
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

	var successor *person.Person
	if playerFam.Will.PrimaryHeirID != "" && playerFam.Will.PrimaryHeirID != w.PlayerPersonID {
		if heir, ok := w.People[playerFam.Will.PrimaryHeirID]; ok && heir.IsAlive {
			successor = heir
		}
	}

	if successor == nil {
		for _, memberID := range playerFam.MemberIDs {
			if memberID != w.PlayerPersonID {
				if candidate, ok := w.People[memberID]; ok && candidate.IsAlive && candidate.Age >= 18 {
					successor = candidate
					break
				}
			}
		}
	}

	if successor == nil {
		w.GameOver = true
		w.GameOverReason = "Seu protagonista faleceu sem herdeiros adultos vivos para assumir a liderança."
		return
	}

	oldPlayer := w.People[w.PlayerPersonID]
	w.PlayerPersonID = successor.ID
	successor.Role = person.RoleCEO
	successor.PositionTitle = fmt.Sprintf("Herdeiro Dinástico & CEO de %s", w.GetPlayerCorp().Name)
	playerFam.HeadPersonID = successor.ID
	playerFam.GenerationsCount++

	if oldPlayer != nil {
		inheritedCash := int64(float64(oldPlayer.Wealth) * playerFam.Will.HeirSharePct)
		playerFam.TrustFundCash += int64(float64(oldPlayer.Wealth) * playerFam.Will.TrustPct)
		successor.Wealth += inheritedCash
	}

	if corp := w.GetPlayerCorp(); corp != nil {
		corp.CEO_ID = successor.ID
		if oldPlayer != nil && corp.CapTable != nil {
			oldShares := corp.CapTable[oldPlayer.ID]
			corp.CapTable[successor.ID] += oldShares
			delete(corp.CapTable, oldPlayer.ID)
		}
	}

	w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Sucessão Dinástica",
		fmt.Sprintf("%s assumiu a liderança da Casa %s (Geração %d).",
			successor.FullName(), playerFam.Surname, playerFam.GenerationsCount), "Pessoal")
}

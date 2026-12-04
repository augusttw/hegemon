package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/economy"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/international"
	"hegemon/internal/domain/market"
	"hegemon/internal/domain/media"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/politics"
	"hegemon/internal/rng"
	"strings"
)

// GenerateWorld creates a brand new procedural universe from seed and scenario choices.
func GenerateWorld(content *data.ContentBundle, prng *rng.PRNG, scenarioID, customPlayerName, customCorpName, customCountryID string) (*domain.World, calendar.Date, error) {
	// Find scenario
	var scenario *data.ScenarioDefinition
	for i := range content.Scenarios {
		if content.Scenarios[i].ID == scenarioID {
			scenario = &content.Scenarios[i]
			break
		}
	}
	if scenario == nil && len(content.Scenarios) > 0 {
		scenario = &content.Scenarios[0]
	}

	startYear := 2030
	if scenario != nil {
		startYear = scenario.Year
	}
	cal := calendar.New(startYear)
	w := domain.NewWorld(prng.State())
	w.ScenarioID = scenarioID

	// 1. Populate Countries & Economies
	for _, c := range content.Countries {
		countryCopy := c
		w.Countries[c.ID] = &countryCopy

		// Initial Macro Economy
		w.Economies[c.ID] = &economy.Economy{
			CountryID:          c.ID,
			GDP:                c.GDP,
			GDPGrowthRate:      0.028 + prng.Float64Range(-0.01, 0.015),
			InflationRate:      c.Inflation,
			CentralBankRate:    c.BaseInterestRate,
			UnemploymentRate:   c.Unemployment,
			PublicDebtToGDP:    c.PublicDebtGDP,
			ConsumerConfidence: float64(c.Stability),
			MacroCycle:         economy.CycleExpansion,
		}

		// Initial Issue Salience
		salience := media.DefaultIssueSalience()
		w.IssueSalience[c.ID] = &salience
	}

	// 2. Populate Bilateral Diplomacy
	countryList := make([]string, 0, len(content.Countries))
	for _, c := range content.Countries {
		countryList = append(countryList, c.ID)
	}
	for i := 0; i < len(countryList); i++ {
		for j := i + 1; j < len(countryList); j++ {
			cA, cB := countryList[i], countryList[j]
			score := prng.IntRange(10, 80)
			freeTrade := score > 60
			w.Diplomacy[international.DiplomacyKey(cA, cB)] = &international.DiplomaticRelation{
				CountryAID:      cA,
				CountryBID:      cB,
				RelationScore:   score,
				FreeTradePact:   freeTrade,
				SanctionsActive: false,
				TariffRate:      0.05,
			}
		}
	}

	// 3. Populate Tech Tree
	for _, tech := range content.Technologies {
		w.TechTree.AddTech(tech)
	}

	// 4. Populate Markets (Country x Sector)
	for _, country := range content.Countries {
		for _, sector := range content.Sectors {
			mKey := market.MarketKey(country.ID, sector.ID)
			baseMarketSize := int64(float64(country.GDP) * sector.BaseMargin * 0.032)
			if baseMarketSize < 10000000 {
				baseMarketSize = 10000000
			}

			w.Markets[mKey] = &market.Market{
				CountryID:            country.ID,
				SectorID:             sector.ID,
				AnnualMarketSize:     baseMarketSize,
				GrowthRate:           sector.BaseGrowth + prng.Float64Range(-0.02, 0.03),
				CompetitionIntensity: 0.50,
				RegulatoryBarrier:    sector.RegulatoryRisk,
				TaxRate:              country.BaseTaxRate,
				LaborCostIndex:       1.0,
				MarketShares:         make(map[string]float64),
			}
		}
	}

	// 5. Populate Parliaments & Parties
	for _, country := range content.Countries {
		parties := []politics.PoliticalParty{
			{
				ID:                fmt.Sprintf("party_%s_liberal", country.Tag),
				CountryID:         country.ID,
				Name:              "Liberal Free Enterprise Alliance",
				Ideology:          politics.IdeologyFreeMarket,
				Popularity:        32.0,
				Seats:             64,
				CorporateAffinity: 85.0,
				InPower:           true,
			},
			{
				ID:                fmt.Sprintf("party_%s_social", country.Tag),
				CountryID:         country.ID,
				Name:              "Social Democratic Coalition",
				Ideology:          politics.IdeologyProgressive,
				Popularity:        28.0,
				Seats:             56,
				CorporateAffinity: 40.0,
				InPower:           false,
			},
			{
				ID:                fmt.Sprintf("party_%s_techno", country.Tag),
				CountryID:         country.ID,
				Name:              "Technocratic Center Movement",
				Ideology:          politics.IdeologyTechnocrat,
				Popularity:        24.0,
				Seats:             48,
				CorporateAffinity: 75.0,
				InPower:           false,
			},
			{
				ID:                fmt.Sprintf("party_%s_national", country.Tag),
				CountryID:         country.ID,
				Name:              "National Sovereign Front",
				Ideology:          politics.IdeologyNationalist,
				Popularity:        16.0,
				Seats:             32,
				CorporateAffinity: 60.0,
				InPower:           false,
			},
		}

		pmID := fmt.Sprintf("person_pm_%s", country.Tag)
		pmName := "Arthur Sterling"
		if country.Tag == "SRF" {
			pmName = "Kaelen Vance"
		} else if country.Tag == "ORY" {
			pmName = "Tariq Al-Mansoor"
		} else if country.Tag == "VND" {
			pmName = "Nikolai Voronin"
		}

		pm := &person.Person{
			ID:            pmID,
			FirstName:     pmName,
			LastName:      "",
			Gender:        "Male",
			BirthYear:     startYear - 52,
			Age:           52,
			CountryID:     country.ID,
			Wealth:        12000000,
			Salary:        600000,
			Health:        90,
			Energy:        88,
			PublicTrust:   70,
			Role:          person.RolePrimeMinister,
			PositionTitle: fmt.Sprintf("Prime Minister of %s", country.Name),
			IsAlive:       true,
			Traits:        []person.Trait{person.TraitDiplomatic, person.TraitCharismatic},
			Attributes: person.AttributeSet{
				Intelligence: 85, Charisma: 88, Politics: 92, Negotiation: 84, Leadership: 86, Administration: 82, Network: 90, Finance: 75,
			},
			Biography: fmt.Sprintf("Head of government of %s directing economic and industrial policy.", country.Name),
			Goal: person.PersonalGoal{
				Type:        person.GoalPoliticalPower,
				Description: "Manter maioria parlamentar e consolidar a soberania econômica nacional.",
				Urgency:     8,
			},
		}
		w.People[pmID] = pm

		w.Parliaments[country.ID] = &politics.Parliament{
			CountryID:             country.ID,
			TotalSeats:            200,
			Parties:               parties,
			PrimeMinisterPersonID: pmID,
			WeeksUntilElection:    prng.IntRange(24, 156),
			ActiveBills:           content.Laws,
			PassedLaws:            nil,
		}
	}

	// 6. Generate AI Megacorporations & Executives
	for _, cDef := range content.StartingCorps {
		corpID := cDef.ID
		culture := "Aethelgardian"
		if country, ok := w.Countries[cDef.CountryID]; ok {
			culture = country.Culture
		}

		// Generate CEO
		ceoID := fmt.Sprintf("person_ceo_%s", cDef.Ticker)
		ceoNames := content.CultureNames[culture]
		first := "Victor"
		last := "Vance"
		if len(ceoNames.FirstNamesMale) > 0 {
			first = ceoNames.FirstNamesMale[prng.Intn(len(ceoNames.FirstNamesMale))]
		}
		if len(ceoNames.Surnames) > 0 {
			last = ceoNames.Surnames[prng.Intn(len(ceoNames.Surnames))]
		}

		ceo := &person.Person{
			ID:             ceoID,
			FirstName:      first,
			LastName:       last,
			Gender:         "Male",
			BirthYear:      startYear - prng.IntRange(45, 65),
			Age:            prng.IntRange(45, 65),
			CountryID:      cDef.CountryID,
			Wealth:         int64(float64(cDef.Valuation) * 0.04),
			Salary:         2500000,
			Health:         prng.IntRange(70, 95),
			Energy:         prng.IntRange(75, 95),
			PublicTrust:    cDef.PublicTrust,
			Role:           person.RoleCEO,
			EmployerCorpID: corpID,
			PositionTitle:  fmt.Sprintf("CEO of %s", cDef.Name),
			IsAlive:        true,
			Traits:         []person.Trait{person.Trait(cDef.Personality)},
			Attributes: person.AttributeSet{
				Intelligence:   prng.IntRange(70, 95),
				Charisma:       prng.IntRange(65, 90),
				Ambition:       prng.IntRange(80, 98),
				Discipline:     prng.IntRange(75, 90),
				Creativity:     prng.IntRange(60, 85),
				Leadership:     prng.IntRange(75, 95),
				Negotiation:    prng.IntRange(70, 90),
				Finance:        prng.IntRange(75, 92),
				Administration: prng.IntRange(70, 88),
				Technology:     cDef.TechRating,
				Politics:       cDef.GovAccess,
				Network:        prng.IntRange(70, 95),
			},
			Biography: fmt.Sprintf("Veteran executive commanding %s across international markets.", cDef.Name),
			Goal: person.PersonalGoal{
				Type:        person.GoalExpandCorp,
				Description: fmt.Sprintf("Expandir a participação de mercado e a rentabilidade de %s.", cDef.Name),
				Urgency:     8,
			},
		}
		w.People[ceoID] = ceo

		// Create Corp
		totalShares := int64(100000000)
		sharePrice := float64(cDef.Valuation) / float64(totalShares)

		corp := &corporation.Corporation{
			ID:                    corpID,
			Name:                  cDef.Name,
			Ticker:                cDef.Ticker,
			CountryID:             cDef.CountryID,
			CEO_ID:                ceoID,
			Valuation:             cDef.Valuation,
			Cash:                  cDef.Cash,
			TotalDebt:             cDef.Debt,
			WeeklyRevenue:         cDef.Revenue / 52,
			WeeklyOpEx:            int64(float64(cDef.Revenue/52) * (1.0 - cDef.ProfitMargin)),
			WeeklyNetIncome:       int64(float64(cDef.Revenue/52) * cDef.ProfitMargin),
			AnnualRevenue:         cDef.Revenue,
			AnnualNetIncome:       int64(float64(cDef.Revenue) * cDef.ProfitMargin),
			TrailingAnnualRevenue: cDef.Revenue,
			TrailingAnnualNet:     int64(float64(cDef.Revenue) * cDef.ProfitMargin),
			PublicTrust:           cDef.PublicTrust,
			GovAccess:             cDef.GovAccess,
			BrandRating:           prng.IntRange(70, 90),
			TechRating:            cDef.TechRating,
			SecurityRating:        75,
			CounterIntelRating:    70,
			IsPubliclyTraded:      true,
			TotalShares:           totalShares,
			SharePrice:            sharePrice,
			CapTable: map[string]int64{
				ceoID:           int64(float64(totalShares) * 0.15),
				"Institutional": int64(float64(totalShares) * 0.55),
				"Public Float":  int64(float64(totalShares) * 0.30),
			},
			Board: []corporation.BoardMember{
				{PersonID: ceoID, SeatTitle: "Executive Chairman & CEO", SharesOwned: int64(float64(totalShares) * 0.15), Loyalty: 100, Approval: 90, Preference: corporation.DirectorPrefGrowth},
				{PersonID: "Institutional Rep", SeatTitle: "Lead Independent Director", SharesOwned: int64(float64(totalShares) * 0.30), Loyalty: 65, Approval: 75, Preference: corporation.DirectorPrefDividends},
			},
			DebtFacilities: []corporation.DebtLine{
				{
					ID:            fmt.Sprintf("debt_%s_1", cDef.Ticker),
					CreditorName:  "Vanguard Sovereign Bancorp",
					Principal:     cDef.Debt,
					InterestRate:  0.045,
					MaturityWeeks: 208,
					CreditRating:  "AA",
				},
			},
			Personality: cDef.Personality,
			Description: cDef.Description,
		}

		// Add Divisions
		strat := corporation.PricingCompetitive
		if cDef.Personality == "Aggressive" {
			strat = corporation.PricingPredatory
		} else if cDef.Personality == "Technocrat" || cDef.Personality == "Visionary" {
			strat = corporation.PricingPremium
		}

		for _, secID := range cDef.PrimarySectors {
			annualSectorRevenue := cDef.Revenue / int64(len(cDef.PrimarySectors))
			secDiv := corporation.Division{
				ID:                fmt.Sprintf("div_%s_%s", cDef.Ticker, secID),
				CorpID:            corpID,
				Name:              fmt.Sprintf("%s %s Division", cDef.Name, secID),
				SectorID:          secID,
				CountryID:         cDef.CountryID,
				Revenue:           0,
				OperatingExpense:  0,
				AnnualCapacity:    annualSectorRevenue,
				TrailingRevenue:   annualSectorRevenue,
				ProfitMargin:      cDef.ProfitMargin,
				QualityRating:     float64(prng.IntRange(70, 92)),
				TechAdvantage:     float64(cDef.TechRating),
				BrandPower:        float64(prng.IntRange(70, 90)),
				DistributionReach: float64(prng.IntRange(70, 95)),
				EmployeeCount:     cDef.Employees / len(cDef.PrimarySectors),
				PricingStrategy:   strat,
				Products: []corporation.Product{
					{
						ID:            fmt.Sprintf("prod_%s_%s_1", cDef.Ticker, secID),
						DivisionID:    fmt.Sprintf("div_%s_%s", cDef.Ticker, secID),
						Name:          fmt.Sprintf("%s Mk-I", secID),
						Category:      secID,
						Quality:       float64(prng.IntRange(75, 90)),
						UnitCost:      1000.0,
						UnitPrice:     1350.0,
						Innovation:    float64(cDef.TechRating),
						Reputation:    75.0,
						LifeSpanWeeks: 24,
					},
				},
			}
			corp.AddDivision(secDiv)
		}

		// Add foreign multinational subsidiary for large conglomerates
		if cDef.Valuation >= 250000000000 && len(cDef.PrimarySectors) > 0 {
			foreignCountryID := "country_aethelgard"
			if cDef.CountryID == "country_aethelgard" {
				foreignCountryID = "country_vandoria"
			} else if cDef.CountryID == "country_seraphis" {
				foreignCountryID = "country_aethelgard"
			} else if cDef.CountryID == "country_kalyx" {
				foreignCountryID = "country_seraphis"
			} else if cDef.CountryID == "country_nordmark" {
				foreignCountryID = "country_vandoria"
			} else if cDef.CountryID == "country_oryx" {
				foreignCountryID = "country_kalyx"
			}
			secID := cDef.PrimarySectors[0]
			foreignAnnualRevenue := cDef.Revenue / 3
			foreignDiv := corporation.Division{
				ID:                fmt.Sprintf("div_%s_%s_foreign", cDef.Ticker, secID),
				CorpID:            corpID,
				Name:              fmt.Sprintf("%s %s Foreign Sub", cDef.Name, secID),
				SectorID:          secID,
				CountryID:         foreignCountryID,
				Revenue:           0,
				OperatingExpense:  0,
				AnnualCapacity:    foreignAnnualRevenue,
				TrailingRevenue:   foreignAnnualRevenue,
				ProfitMargin:      cDef.ProfitMargin,
				QualityRating:     float64(prng.IntRange(72, 90)),
				TechAdvantage:     float64(cDef.TechRating),
				BrandPower:        float64(prng.IntRange(65, 85)),
				DistributionReach: float64(prng.IntRange(65, 88)),
				EmployeeCount:     cDef.Employees / 4,
				PricingStrategy:   strat,
			}
			corp.AddDivision(foreignDiv)
		}

		w.Corporations[corpID] = corp
	}

	// 7. Create Player Character, Family & Corporation
	selectedCountryID := customCountryID
	if selectedCountryID == "" {
		selectedCountryID = "country_aethelgard"
	}
	pCulture := "Aethelgardian"
	if country, ok := w.Countries[selectedCountryID]; ok {
		pCulture = country.Culture
	}

	cNames := content.CultureNames[pCulture]
	pFirst := "Julian"
	pLast := "Vance"
	pGender := "Male"
	if customPlayerName != "" {
		parts := strings.SplitN(customPlayerName, " ", 2)
		pFirst = parts[0]
		if len(parts) > 1 {
			pLast = parts[1]
		} else {
			pLast = ""
		}
		pGender = inferGender(pFirst)
	} else if len(cNames.Surnames) > 0 {
		if prng.Chance(0.5) && len(cNames.FirstNamesFemale) > 0 {
			pFirst = cNames.FirstNamesFemale[prng.Intn(len(cNames.FirstNamesFemale))]
			pGender = "Female"
		} else if len(cNames.FirstNamesMale) > 0 {
			pFirst = cNames.FirstNamesMale[prng.Intn(len(cNames.FirstNamesMale))]
		}
		pLast = cNames.Surnames[prng.Intn(len(cNames.Surnames))]
	}

	playerID := "player_protagonist"
	familyID := "family_player_dynasty"
	playerAge := 28
	if scenario != nil && scenario.CharacterAge > 0 {
		playerAge = scenario.CharacterAge
	}

	playerCash := int64(2500000)
	if scenario != nil && scenario.StartingCash > 0 {
		playerCash = scenario.StartingCash
	}
	playerRole := person.RoleFounder
	playerPosition := "Fundador(a) & Diretor(a) Executivo(a)"
	if scenario != nil {
		switch scenario.PlayerRole {
		case "cto":
			playerRole = person.RoleCTO
			playerPosition = "Diretor(a) de Tecnologia & Conselheiro(a) Minoritário(a)"
		case "ceo":
			playerRole = person.RoleCEO
			playerPosition = "Diretor(a) Executivo(a) & Presidente do Conselho"
		}
	}

	player := &person.Person{
		ID:             playerID,
		FirstName:      pFirst,
		LastName:       pLast,
		Gender:         pGender,
		BirthYear:      startYear - playerAge,
		Age:            playerAge,
		CountryID:      selectedCountryID,
		FamilyID:       familyID,
		Wealth:         playerCash,
		Salary:         180000,
		Health:         95,
		Energy:         98,
		PublicTrust:    60,
		Role:           playerRole,
		EmployerCorpID: "player_corp",
		PositionTitle:  playerPosition,
		IsAlive:        true,
		Traits:         []person.Trait{person.TraitVisionary, person.TraitTechnocrat},
		Attributes: person.AttributeSet{
			Intelligence:   88,
			Charisma:       82,
			Ambition:       96,
			Discipline:     85,
			Creativity:     90,
			Leadership:     86,
			Negotiation:    80,
			Finance:        84,
			Administration: 78,
			Technology:     85,
			Politics:       68,
			Network:        65,
		},
		Biography: "Ambitious entrepreneur and strategic mind determined to build a lasting global empire.",
	}
	w.People[playerID] = player
	w.PlayerPersonID = playerID

	// Create Family
	famSurname := pLast
	if famSurname == "" {
		famSurname = "Apex"
	}
	playerFamily := &family.Family{
		ID:               familyID,
		Surname:          famSurname,
		OriginCountryID:  selectedCountryID,
		HeadPersonID:     playerID,
		Prestige:         45,
		TrustFundCash:    playerCash / 4,
		MemberIDs:        []string{playerID},
		FoundingYear:     startYear,
		GenerationsCount: 1,
		Will: family.SuccessionWill{
			PrimaryHeirID: playerID,
			TrustPct:      0.25,
			HeirSharePct:  0.75,
		},
		DynastyLore: fmt.Sprintf("The House of %s was founded in %d.", famSurname, startYear),
	}
	w.Families[familyID] = playerFamily
	w.PlayerFamilyID = familyID

	// Create Player Corporation
	pCorpName := customCorpName
	if pCorpName == "" {
		if scenario != nil && scenario.CorpName != "" {
			pCorpName = scenario.CorpName
		} else {
			pCorpName = "Apex Dynamics"
		}
	}

	pValuation := int64(15000000)
	if scenario != nil && scenario.InitialCorpValuation > 0 {
		pValuation = scenario.InitialCorpValuation
	}
	pDebt := int64(0)
	if scenario != nil && scenario.StartingDebt > 0 {
		pDebt = scenario.StartingDebt
	}
	weeklyRevenue := int64(150000)
	profitMargin := 0.26
	employees := 42
	techRating := 72
	brandRating := 55
	securityRating := 60
	govAccess := 50
	unlockedTechIDs := []string(nil)
	if scenario != nil {
		if scenario.StartingWeeklyRevenue > 0 {
			weeklyRevenue = scenario.StartingWeeklyRevenue
		}
		if scenario.StartingProfitMargin > 0 {
			profitMargin = scenario.StartingProfitMargin
		}
		if scenario.StartingEmployees > 0 {
			employees = scenario.StartingEmployees
		}
		if scenario.StartingTechRating > 0 {
			techRating = scenario.StartingTechRating
		}
		if scenario.StartingBrandRating > 0 {
			brandRating = scenario.StartingBrandRating
		}
		if scenario.StartingSecurityRating > 0 {
			securityRating = scenario.StartingSecurityRating
		}
		if scenario.StartingGovAccess > 0 {
			govAccess = scenario.StartingGovAccess
		}
		unlockedTechIDs = append(unlockedTechIDs, scenario.StartingUnlockedTechIDs...)
	}
	weeklyNetIncome := int64(float64(weeklyRevenue) * profitMargin)
	weeklyOpEx := weeklyRevenue - weeklyNetIncome

	pTotalShares := int64(10000000)
	playerOwnershipPct := 70.0
	if scenario != nil && scenario.StartingOwnershipPct > 0 {
		playerOwnershipPct = scenario.StartingOwnershipPct
	}
	playerShares := int64(float64(pTotalShares) * playerOwnershipPct / 100.0)
	remainingShares := pTotalShares - playerShares
	sterlingShares := remainingShares * 2 / 3
	thorneShares := remainingShares - sterlingShares
	ceoID := playerID
	ctoID := ""
	capTable := map[string]int64{
		playerID:              playerShares,
		"person_dir_sterling": sterlingShares,
		"person_dir_thorne":   thorneShares,
	}
	board := []corporation.BoardMember{
		{
			PersonID: playerID, SeatTitle: playerPosition, SharesOwned: playerShares,
			Loyalty: 100, Approval: 100, IsPlayer: true,
			Preference: corporation.DirectorPrefGrowth, Personality: "Visionary",
		},
		{
			PersonID: "person_dir_sterling", SeatTitle: "Lead Independent Director", SharesOwned: sterlingShares,
			Loyalty: 75, Approval: 85, Preference: corporation.DirectorPrefDividends,
			Personality: "Conservative", Demands: "Retorno sustentável e dividendos regulares.",
		},
		{
			PersonID: "person_dir_thorne", SeatTitle: "Scientific & Strategy Director", SharesOwned: thorneShares,
			Loyalty: 80, Approval: 90, Preference: corporation.DirectorPrefInnovation,
			Personality: "Technocrat", Demands: "Aporte contínuo em pesquisa de ponta.",
		},
	}

	if playerRole == person.RoleCTO {
		founderID := "person_scenario_founder"
		founderShares := int64(float64(pTotalShares) * 0.42)
		outsideShares := pTotalShares - playerShares - founderShares
		sterlingShares = outsideShares * 2 / 3
		thorneShares = outsideShares - sterlingShares
		ceoID = founderID
		ctoID = playerID
		capTable = map[string]int64{
			playerID:              playerShares,
			founderID:             founderShares,
			"person_dir_sterling": sterlingShares,
			"person_dir_thorne":   thorneShares,
		}
		board = []corporation.BoardMember{
			{PersonID: founderID, SeatTitle: "Founder, Chair & CEO", SharesOwned: founderShares, Loyalty: 100, Approval: 72, Preference: corporation.DirectorPrefConservative, Personality: "Entrenched Founder"},
			{PersonID: playerID, SeatTitle: "Chief Technology Officer & Director", SharesOwned: playerShares, Loyalty: 100, Approval: 100, IsPlayer: true, Preference: corporation.DirectorPrefInnovation, Personality: "Prodigy"},
			{PersonID: "person_dir_sterling", SeatTitle: "Lead Independent Director", SharesOwned: sterlingShares, Loyalty: 58, Approval: 62, Preference: corporation.DirectorPrefDividends, Personality: "Conservative"},
			{PersonID: "person_dir_thorne", SeatTitle: "Scientific Director", SharesOwned: thorneShares, Loyalty: 68, Approval: 78, Preference: corporation.DirectorPrefInnovation, Personality: "Technocrat"},
		}
		w.People[founderID] = &person.Person{
			ID: founderID, FirstName: "Adrian", LastName: "Vale", Gender: "Male",
			BirthYear: startYear - 67, Age: 67, CountryID: selectedCountryID,
			Wealth: 320000000, Salary: 4500000, Health: 72, Energy: 58, PublicTrust: 71,
			Role: person.RoleFounder, EmployerCorpID: "player_corp", PositionTitle: "Founder, Chair & Chief Executive Officer",
			IsAlive: true, Traits: []person.Trait{person.TraitConservative, person.TraitWorkaholic},
			Attributes: person.AttributeSet{Intelligence: 86, Leadership: 76, Finance: 88, Administration: 84, Technology: 68, Politics: 80, Network: 91},
			Biography:  "Fundador veterano cujo controle da companhia é contestado por uma nova geração tecnológica.",
			Goal:       person.PersonalGoal{Type: person.GoalOustRival, TargetID: playerID, TargetName: player.FullName(), Description: "Preservar o controle fundador sobre a companhia.", Urgency: 9},
		}
	}
	pCorp := &corporation.Corporation{
		ID:                    "player_corp",
		Name:                  pCorpName,
		Ticker:                "APEX",
		CountryID:             selectedCountryID,
		CEO_ID:                ceoID,
		CTO_ID:                ctoID,
		Valuation:             pValuation,
		Cash:                  playerCash,
		TotalDebt:             pDebt,
		WeeklyRevenue:         weeklyRevenue,
		WeeklyOpEx:            weeklyOpEx,
		WeeklyNetIncome:       weeklyNetIncome,
		AnnualRevenue:         weeklyRevenue * 52,
		AnnualNetIncome:       weeklyNetIncome * 52,
		TrailingAnnualRevenue: weeklyRevenue * 52,
		TrailingAnnualNet:     weeklyNetIncome * 52,
		PublicTrust:           62,
		GovAccess:             govAccess,
		BrandRating:           brandRating,
		TechRating:            techRating,
		SecurityRating:        securityRating,
		CounterIntelRating:    securityRating,
		IsPubliclyTraded:      false,
		TotalShares:           pTotalShares,
		SharePrice:            float64(pValuation) / float64(pTotalShares),
		CapTable:              capTable,
		Board:                 board,
		UnlockedTechIDs:       unlockedTechIDs,
		Personality:           "PlayerControlled",
		Description:           "Your flagship corporate enterprise.",
	}

	// Create Director Persons in World
	w.People["person_dir_sterling"] = &person.Person{
		ID:             "person_dir_sterling",
		FirstName:      "Harrison",
		LastName:       "Sterling",
		Gender:         "Male",
		BirthYear:      startYear - 58,
		Age:            58,
		CountryID:      selectedCountryID,
		Wealth:         45000000,
		Salary:         350000,
		Health:         88,
		Energy:         82,
		PublicTrust:    75,
		Role:           person.RoleBoardDirector,
		EmployerCorpID: "player_corp",
		PositionTitle:  "Conselheiro Independente Sênior",
		IsAlive:        true,
		Traits:         []person.Trait{person.TraitConservative, person.TraitDiplomatic},
		Attributes: person.AttributeSet{
			Finance: 92, Administration: 85, Negotiation: 80, Network: 88, Leadership: 80, Intelligence: 82, Politics: 78,
		},
		Biography: "Investidor institucional e veterano do mercado de capitais que subscreveu a rodada anjo inicial.",
		Goal: person.PersonalGoal{
			Type:        person.GoalWealth,
			Description: "Garantir a solidez patrimonial e dividendos crescentes da empresa.",
			Urgency:     7,
		},
	}

	w.People["person_dir_thorne"] = &person.Person{
		ID:             "person_dir_thorne",
		FirstName:      "Cassandra",
		LastName:       "Thorne",
		Gender:         "Female",
		BirthYear:      startYear - 42,
		Age:            42,
		CountryID:      selectedCountryID,
		Wealth:         22000000,
		Salary:         400000,
		Health:         95,
		Energy:         94,
		PublicTrust:    80,
		Role:           person.RoleBoardDirector,
		EmployerCorpID: "player_corp",
		PositionTitle:  "Conselheira de Estratégia Científica",
		IsAlive:        true,
		Traits:         []person.Trait{person.TraitVisionary, person.TraitTechnocrat},
		Attributes: person.AttributeSet{
			Technology: 96, Intelligence: 94, Creativity: 90, Leadership: 78, Finance: 75, Network: 82,
		},
		Biography: "Cientista laureada e conselheira estratégica orientada à inovação de fronteira.",
		Goal: person.PersonalGoal{
			Type:        person.GoalDevelopTech,
			Description: "Transformar a corporação no laboratório tecnológico mais avançado do planeta.",
			Urgency:     8,
		},
	}

	// Initialize Starting Relationships
	relSterling := w.RelGraph.GetRelationship(playerID, "person_dir_sterling")
	relSterling.Trust = 35
	relSterling.Respect = 45
	relSterling.Loyalty = 40

	relThorne := w.RelGraph.GetRelationship(playerID, "person_dir_thorne")
	relThorne.Trust = 45
	relThorne.Respect = 55
	relThorne.Loyalty = 50
	if founder, exists := w.People["person_scenario_founder"]; exists {
		relFounder := w.RelGraph.GetRelationship(playerID, founder.ID)
		relFounder.Trust = -15
		relFounder.Respect = 62
		relFounder.Loyalty = 5
		relFounder.Rivalry = 55
	}

	pmID := fmt.Sprintf("person_pm_%s", w.Countries[selectedCountryID].Tag)
	relPM := w.RelGraph.GetRelationship(playerID, pmID)
	relPM.Trust = 20
	relPM.Respect = 30

	// Initialize Initial Rumors
	w.Rumors = append(w.Rumors,
		intelligence.Rumor{
			ID:             "rumor_start_1",
			Category:       "Corporativo",
			Headline:       "Aegis Dynamics prepara consolidação no setor de semicondutores",
			Details:        "Bancos de investimento estruturam proposta confidencial de aquisição hostil.",
			ConfidencePct:  48,
			TrueFact:       true,
			TargetEntityID: "corp_aegis_dynamics",
			TargetName:     "Aegis Dynamics",
			WeekGenerated:  1,
			ExpiresWeeks:   18,
			Status:         intelligence.RumorUnverified,
		},
		intelligence.Rumor{
			ID:             "rumor_start_2",
			Category:       "Político",
			Headline:       "Ministério da Economia estuda pacote tributário de estímulo a semicondutores e IA",
			Details:        "Bancada governista costura projeto de lei para desoneração de bens de capital tecnológico.",
			ConfidencePct:  62,
			TrueFact:       true,
			TargetEntityID: pmID,
			TargetName:     "Gabinete de Governo",
			WeekGenerated:  1,
			ExpiresWeeks:   20,
			Status:         intelligence.RumorUnverified,
		},
		intelligence.Rumor{
			ID:             "rumor_start_3",
			Category:       "Bancário",
			Headline:       "Comitê de risco de bancos cogita elevar taxas de juros no próximo semestre",
			Details:        "Especula-se aumento preventivo de spreads de crédito corporativo diante da inflação.",
			ConfidencePct:  35,
			TrueFact:       false,
			TargetEntityID: "bank_vanguard",
			TargetName:     "Vanguard Sovereign Bancorp",
			WeekGenerated:  1,
			ExpiresWeeks:   14,
			Status:         intelligence.RumorUnverified,
		},
	)

	// Add the scenario's signature operating division.
	initSector := "ai"
	if scenario != nil && scenario.StartingSectorID != "" {
		initSector = scenario.StartingSectorID
	}
	divisionLabel := initSector
	for _, sector := range content.Sectors {
		if sector.ID == initSector {
			divisionLabel = sector.Name
			break
		}
	}
	unitPrice := 1000.0
	unitCost := unitPrice * (1.0 - profitMargin)
	pDiv := corporation.Division{
		ID:                "div_player_core",
		CorpID:            "player_corp",
		Name:              fmt.Sprintf("%s — %s", pCorpName, divisionLabel),
		SectorID:          initSector,
		CountryID:         selectedCountryID,
		Revenue:           0,
		OperatingExpense:  0,
		AnnualCapacity:    weeklyRevenue * 52,
		TrailingRevenue:   weeklyRevenue * 52,
		ProfitMargin:      profitMargin,
		QualityRating:     float64(techRating) * 0.95,
		TechAdvantage:     float64(techRating),
		BrandPower:        float64(brandRating),
		DistributionReach: 45.0,
		EmployeeCount:     employees,
		ManagerPersonID:   playerID,
		Products: []corporation.Product{
			{
				ID:            "prod_player_core_1",
				DivisionID:    "div_player_core",
				Name:          fmt.Sprintf("Linha Fundadora — %s", divisionLabel),
				Category:      initSector,
				Quality:       float64(techRating) * 0.95,
				UnitCost:      unitCost,
				UnitPrice:     unitPrice,
				Innovation:    float64(techRating),
				Reputation:    float64(brandRating),
				LifeSpanWeeks: 12,
			},
		},
	}
	pCorp.AddDivision(pDiv)

	if pDebt > 0 {
		pCorp.DebtFacilities = append(pCorp.DebtFacilities, corporation.DebtLine{
			ID:            "debt_player_start",
			CreditorName:  "Vanguard Sovereign Bancorp",
			Principal:     pDebt,
			InterestRate:  0.055,
			MaturityWeeks: 156,
			CreditRating:  "BBB",
		})
	}

	w.Corporations["player_corp"] = pCorp
	w.PlayerCorpID = "player_corp"

	// Recalculate all market shares across the world
	for _, m := range w.Markets {
		var competitors []market.CompetitorProfile
		for _, corp := range w.Corporations {
			if div := corp.FindDivisionBySectorAndCountry(m.SectorID, m.CountryID); div != nil {
				priceLevel := 1.0
				switch div.PricingStrategy {
				case corporation.PricingPredatory:
					priceLevel = 0.75
				case corporation.PricingPremium:
					priceLevel = 1.30
				default:
					priceLevel = 1.00
				}
				competitors = append(competitors, market.CompetitorProfile{
					CorpID:            corp.ID,
					Scale:             divisionMarketScale(div),
					PriceLevel:        priceLevel,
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

	// Initialize Archive
	countryName := selectedCountryID
	if country, ok := w.Countries[selectedCountryID]; ok {
		countryName = country.Name
	}
	w.Archive.AddChronicle(startYear, 1, cal.String(), "Fundação da Dinastia",
		fmt.Sprintf("%s fundou a corporação %s em %s.", player.FullName(), pCorp.Name, countryName), "Corp")
	w.Archive.AddNews(cal.String(), "Economia", fmt.Sprintf("Nova Empresa %s é Fundada em %s", pCorp.Name, countryName),
		"Analistas de mercado antecipam acirrada disputa competitiva no setor de alta tecnologia.", "Gazeta Financeira Global")
	SeedInitialGovernmentTenders(w, &cal, prng, content)

	if scenario != nil {
		w.Campaign = campaign.New(scenario.ID, scenario.Title, scenario.Difficulty, pDebt, scenario.Objectives)
		EvaluateCampaign(w, &cal, false)
	}

	InitializeCapitalMarkets(w, &cal, prng)
	InitializeMediaLandscape(w, prng)
	InitializeSupplyChains(w, content, prng)
	InitializeExecutiveMarket(w, &cal, content, prng)
	InitializePlayerGuidance(w)
	ProcessHegemonProgression(w, &cal)
	return w, cal, nil
}

// inferGender gives culturally plausible Portuguese/Latin name handling to
// presets that do not carry an explicit gender field.
func inferGender(firstName string) string {
	name := strings.ToLower(strings.TrimSpace(firstName))
	if name == "" {
		return "Male"
	}
	// Common exceptions and endings that are conventionally feminine.
	feminine := []string{"helena", "amara", "mira", "layla", "cassandra", "victoria", "alice", "sofia", "laura", "clara", "beatriz", "isabela", "valentina", "elena", "nadia", "olga", "irina", "anya"}
	for _, f := range feminine {
		if name == f {
			return "Female"
		}
	}
	if strings.HasSuffix(name, "a") || strings.HasSuffix(name, "ia") || strings.HasSuffix(name, "na") {
		return "Female"
	}
	return "Male"
}

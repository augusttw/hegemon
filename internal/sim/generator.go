package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/economy"
	"hegemon/internal/domain/family"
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
			baseMarketSize := int64(float64(country.GDP) * sector.BaseMargin * 0.12)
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

		w.Parliaments[country.ID] = &politics.Parliament{
			CountryID:             country.ID,
			TotalSeats:            200,
			Parties:               parties,
			PrimeMinisterPersonID: "",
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
		}
		w.People[ceoID] = ceo

		// Create Corp
		totalShares := int64(100000000)
		sharePrice := float64(cDef.Valuation) / float64(totalShares)

		corp := &corporation.Corporation{
			ID:                 corpID,
			Name:               cDef.Name,
			Ticker:             cDef.Ticker,
			CountryID:          cDef.CountryID,
			CEO_ID:             ceoID,
			Valuation:          cDef.Valuation,
			Cash:               cDef.Cash,
			TotalDebt:          cDef.Debt,
			WeeklyRevenue:      cDef.Revenue / 52,
			WeeklyOpEx:         int64(float64(cDef.Revenue/52) * (1.0 - cDef.ProfitMargin)),
			WeeklyNetIncome:    int64(float64(cDef.Revenue/52) * cDef.ProfitMargin),
			AnnualRevenue:      cDef.Revenue,
			AnnualNetIncome:    int64(float64(cDef.Revenue) * cDef.ProfitMargin),
			PublicTrust:        cDef.PublicTrust,
			GovAccess:          cDef.GovAccess,
			BrandRating:        prng.IntRange(70, 90),
			TechRating:         cDef.TechRating,
			SecurityRating:     75,
			CounterIntelRating: 70,
			IsPubliclyTraded:   true,
			TotalShares:        totalShares,
			SharePrice:         sharePrice,
			CapTable: map[string]int64{
				ceoID:           int64(float64(totalShares) * 0.15),
				"Institutional": int64(float64(totalShares) * 0.55),
				"Public Float":  int64(float64(totalShares) * 0.30),
			},
			Board: []corporation.BoardMember{
				{PersonID: ceoID, SeatTitle: "Executive Chairman & CEO", SharesOwned: int64(float64(totalShares) * 0.15), Loyalty: 100, Approval: 90},
				{PersonID: "Institutional Rep", SeatTitle: "Lead Independent Director", SharesOwned: int64(float64(totalShares) * 0.30), Loyalty: 65, Approval: 75},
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
		for _, secID := range cDef.PrimarySectors {
			secDiv := corporation.Division{
				ID:                fmt.Sprintf("div_%s_%s", cDef.Ticker, secID),
				CorpID:            corpID,
				Name:              fmt.Sprintf("%s %s Division", cDef.Name, secID),
				SectorID:          secID,
				Revenue:           cDef.Revenue / int64(len(cDef.PrimarySectors)),
				OperatingExpense:  int64(float64(cDef.Revenue/int64(len(cDef.PrimarySectors))) * (1.0 - cDef.ProfitMargin)),
				ProfitMargin:      cDef.ProfitMargin,
				QualityRating:     float64(prng.IntRange(70, 92)),
				TechAdvantage:     float64(cDef.TechRating),
				BrandPower:        float64(prng.IntRange(70, 90)),
				DistributionReach: float64(prng.IntRange(70, 95)),
				EmployeeCount:     cDef.Employees / len(cDef.PrimarySectors),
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
	if customPlayerName != "" {
		parts := strings.SplitN(customPlayerName, " ", 2)
		pFirst = parts[0]
		if len(parts) > 1 {
			pLast = parts[1]
		} else {
			pLast = ""
		}
	} else if len(cNames.FirstNamesMale) > 0 && len(cNames.Surnames) > 0 {
		pFirst = cNames.FirstNamesMale[prng.Intn(len(cNames.FirstNamesMale))]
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

	player := &person.Person{
		ID:             playerID,
		FirstName:      pFirst,
		LastName:       pLast,
		Gender:         "Male",
		BirthYear:      startYear - playerAge,
		Age:            playerAge,
		CountryID:      selectedCountryID,
		FamilyID:       familyID,
		Wealth:         playerCash,
		Salary:         180000,
		Health:         95,
		Energy:         98,
		PublicTrust:    60,
		Role:           person.RoleFounder,
		EmployerCorpID: "player_corp",
		PositionTitle:  "Founder & Chief Executive Officer",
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

	pTotalShares := int64(10000000)
	pCorp := &corporation.Corporation{
		ID:                 "player_corp",
		Name:               pCorpName,
		Ticker:             "APEX",
		CountryID:          selectedCountryID,
		CEO_ID:             playerID,
		Valuation:          pValuation,
		Cash:               playerCash,
		TotalDebt:          pDebt,
		WeeklyRevenue:      150000,
		WeeklyOpEx:         110000,
		WeeklyNetIncome:    40000,
		AnnualRevenue:      7800000,
		AnnualNetIncome:    2080000,
		PublicTrust:        62,
		GovAccess:          50,
		BrandRating:        55,
		TechRating:         72,
		SecurityRating:     60,
		CounterIntelRating: 65,
		IsPubliclyTraded:   false,
		TotalShares:        pTotalShares,
		SharePrice:         float64(pValuation) / float64(pTotalShares),
		CapTable: map[string]int64{
			playerID: pTotalShares, // 100% initial player control
		},
		Board: []corporation.BoardMember{
			{
				PersonID:    playerID,
				SeatTitle:   "Founder, Chairman & CEO",
				SharesOwned: pTotalShares,
				Loyalty:     100,
				Approval:    100,
				IsPlayer:    true,
			},
		},
		Personality: "PlayerControlled",
		Description: "Your flagship corporate enterprise.",
	}

	// Add Initial Division for player in chosen sector (AI & Software by default)
	initSector := "ai"
	pDiv := corporation.Division{
		ID:                "div_player_core",
		CorpID:            "player_corp",
		Name:              fmt.Sprintf("%s Intelligence Labs", pCorpName),
		SectorID:          initSector,
		Revenue:           7800000,
		OperatingExpense:  5720000,
		ProfitMargin:      0.26,
		QualityRating:     75.0,
		TechAdvantage:     75.0,
		BrandPower:        50.0,
		DistributionReach: 45.0,
		EmployeeCount:     42,
		ManagerPersonID:   playerID,
		Products: []corporation.Product{
			{
				ID:            "prod_player_core_1",
				DivisionID:    "div_player_core",
				Name:          "Nexus Core Engine",
				Category:      "ai",
				Quality:       76.0,
				UnitCost:      450.0,
				UnitPrice:     850.0,
				Innovation:    80.0,
				Reputation:    65.0,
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
			if div := corp.FindDivisionBySector(m.SectorID); div != nil && corp.CountryID == m.CountryID {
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

	// Initialize Archive
	w.Archive.AddChronicle(startYear, 1, cal.String(), "Fundação da Dinastia",
		fmt.Sprintf("%s fundou a corporação %s em %s.", player.FullName(), pCorp.Name, selectedCountryID), "Corp")
	w.Archive.AddNews(cal.String(), "Economia", fmt.Sprintf("Nova Empresa %s é Fundada em %s", pCorp.Name, selectedCountryID),
		"Analistas de mercado antecipam acirrada disputa competitiva no setor de alta tecnologia.", "Gazeta Financeira Global")

	return w, cal, nil
}

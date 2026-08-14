package app

import (
	"fmt"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/intelligence"
	"hegemon/internal/domain/person"
)

// Command represents a player-initiated intent.
type Command interface {
	Execute(app *App) error
}

// AdvanceTurnCommand advances simulation by N weeks.
type AdvanceTurnCommand struct {
	Weeks int
}

func (c AdvanceTurnCommand) Execute(app *App) error {
	weeks := c.Weeks
	if weeks <= 0 {
		weeks = 1
	}
	for i := 0; i < weeks; i++ {
		if app.World.PendingEvent != nil && i > 0 {
			// Stop fast-forwarding if an event popped up
			break
		}
		if err := app.StepWeek(); err != nil {
			return err
		}
	}
	return nil
}

// SelectEventChoiceCommand resolves a pending event.
type SelectEventChoiceCommand struct {
	ChoiceIndex int
}

// ResolveEventCommand is an alias for SelectEventChoiceCommand.
type ResolveEventCommand = SelectEventChoiceCommand

func (c SelectEventChoiceCommand) Execute(app *App) error {
	w := app.World
	if w.PendingEvent == nil {
		return fmt.Errorf("nenhum evento pendente para resolução")
	}
	if c.ChoiceIndex < 0 || c.ChoiceIndex >= len(w.PendingEvent.Choices) {
		return fmt.Errorf("índice de decisão inválido: %d", c.ChoiceIndex)
	}

	choice := w.PendingEvent.Choices[c.ChoiceIndex]
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	playerFam := w.GetPlayerFamily()

	if choice.Cost > 0 {
		if player != nil && player.Wealth >= choice.Cost {
			player.Wealth -= choice.Cost
		} else if playerCorp != nil && playerCorp.Cash >= choice.Cost {
			playerCorp.Cash -= choice.Cost
		}
	}

	if choice.CashGain > 0 && player != nil {
		player.Wealth += choice.CashGain
	}
	if choice.PrestigeGain != 0 && playerFam != nil {
		playerFam.Prestige += choice.PrestigeGain
		if playerFam.Prestige < 0 {
			playerFam.Prestige = 0
		} else if playerFam.Prestige > 100 {
			playerFam.Prestige = 100
		}
	}
	if choice.PublicTrustGain != 0 && player != nil {
		player.PublicTrust += choice.PublicTrustGain
		if player.PublicTrust < 0 {
			player.PublicTrust = 0
		} else if player.PublicTrust > 100 {
			player.PublicTrust = 100
		}
	}
	if choice.GovAccessGain != 0 && playerCorp != nil {
		playerCorp.GovAccess += choice.GovAccessGain
		if playerCorp.GovAccess < 0 {
			playerCorp.GovAccess = 0
		} else if playerCorp.GovAccess > 100 {
			playerCorp.GovAccess = 100
		}
	}
	if choice.HealthGain != 0 && player != nil {
		player.Health += choice.HealthGain
		if player.Health < 0 {
			player.Health = 0
		} else if player.Health > 100 {
			player.Health = 100
		}
	}
	if choice.TechBonus != 0 && playerCorp != nil {
		playerCorp.TechRating += choice.TechBonus
		if playerCorp.TechRating > 100 {
			playerCorp.TechRating = 100
		}
	}
	if choice.MarginDelta != 0 && playerCorp != nil {
		for i := range playerCorp.Divisions {
			playerCorp.Divisions[i].ProfitMargin += choice.MarginDelta
			if playerCorp.Divisions[i].ProfitMargin < 0.05 {
				playerCorp.Divisions[i].ProfitMargin = 0.05
			}
		}
	}
	if choice.CounterIntelGain != 0 && playerCorp != nil {
		playerCorp.CounterIntelRating += choice.CounterIntelGain
		if playerCorp.CounterIntelRating > 100 {
			playerCorp.CounterIntelRating = 100
		}
	}
	if choice.DebtReduction > 0 && playerCorp != nil {
		if len(playerCorp.DebtFacilities) > 0 {
			facility := &playerCorp.DebtFacilities[0]
			if facility.Principal > choice.DebtReduction {
				facility.Principal -= choice.DebtReduction
			} else {
				facility.Principal = 0
			}
			playerCorp.RecalculateDebtTotal()
		}
	}
	if choice.Marry && player != nil && player.SpouseID == "" {
		spouseID := fmt.Sprintf("spouse_%s_%d", player.ID, app.Calendar.TotalWeeks)
		spouse := &person.Person{
			ID:             spouseID,
			FirstName:      "Eleanor",
			LastName:       "Vance-Beaumont",
			Gender:         "Female",
			BirthYear:      player.BirthYear + 1,
			Age:            player.Age - 1,
			CountryID:      player.CountryID,
			FamilyID:       player.FamilyID,
			SpouseID:       player.ID,
			Wealth:         25000000,
			Salary:         250000,
			Health:         94,
			Energy:         95,
			PublicTrust:    80,
			Role:           person.RoleHeir,
			EmployerCorpID: playerCorp.ID,
			PositionTitle:  "Presidência Filantrópica & Cônjuge",
			IsAlive:        true,
			Traits:         []person.Trait{person.TraitDiplomatic, person.TraitCharismatic},
			Biography:      "Parceira dinástica unindo duas linhagens de grande influência.",
		}
		w.People[spouseID] = spouse
		player.SpouseID = spouseID
		playerFam.AddMember(spouseID)

		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Casamento Dinástico", fmt.Sprintf("%s contraiu matrimônio com %s.", player.FullName(), spouse.FullName()), "Pessoal")
	}

	w.PendingEvent = nil
	return nil
}

// LaunchRDCommand starts an active R&D initiative.
type LaunchRDCommand struct {
	TechID string
}

// StartRDProjectCommand is an alias for LaunchRDCommand.
type StartRDProjectCommand = LaunchRDCommand

func (c LaunchRDCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa do jogador")
	}
	tech, exists := app.World.TechTree.Technologies[c.TechID]
	if !exists {
		return fmt.Errorf("tecnologia %s não encontrada", c.TechID)
	}
	if !app.World.TechTree.CanResearch(c.TechID, corp.UnlockedTechIDs) {
		return fmt.Errorf("pré-requisitos para %s não foram desbloqueados", tech.Name)
	}
	for _, proj := range corp.ActiveRDProjects {
		if proj.TechID == c.TechID {
			return fmt.Errorf("tecnologia %s já está sob pesquisa ativa", tech.Name)
		}
	}
	if corp.Cash < tech.Cost/4 {
		return fmt.Errorf("capital insuficiente para iniciar P&D (mínimo de $%dM em caixa)", tech.Cost/4000000)
	}

	weeklyFunding := tech.Cost / int64(tech.DurationWeeks)
	corp.ActiveRDProjects = append(corp.ActiveRDProjects, corporation.RDProject{
		TechID:         tech.ID,
		TechName:       tech.Name,
		SectorID:       tech.SectorID,
		TotalWeeks:     tech.DurationWeeks,
		RemainingWeeks: tech.DurationWeeks,
		WeeklyFunding:  weeklyFunding,
		TotalInvested:  0,
		ProgressPct:    0.0,
	})

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Iniciativa de P&D", fmt.Sprintf("Iniciada pesquisa em %s.", tech.Name), "Tecnologia")
	return nil
}

// BuybackSharesCommand executes an open-market share buyback.
type BuybackSharesCommand struct {
	Amount int64
}

func (c BuybackSharesCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes para recompra de ações")
	}
	player := app.World.GetPlayer()
	if player == nil {
		return fmt.Errorf("protagonista não encontrado")
	}

	corp.Cash -= c.Amount
	sharesRepurchased := int64(float64(c.Amount) / corp.SharePrice)
	if sharesRepurchased > 0 {
		corp.CapTable[player.ID] += sharesRepurchased
		corp.TotalShares += sharesRepurchased
		corp.RecalculateValuation()
	}
	return nil
}

// InvestDivisionCommand invests capital to improve division tech, quality, brand, or reach.
type InvestDivisionCommand struct {
	DivisionIndex int
	Amount        int64
	Focus         string // Quality, Tech, Brand, Distribution
}

func (c InvestDivisionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa do jogador")
	}
	if c.DivisionIndex < 0 || c.DivisionIndex >= len(corp.Divisions) {
		return fmt.Errorf("índice de divisão inválido: %d", c.DivisionIndex)
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes (necessário $%d)", c.Amount)
	}

	div := &corp.Divisions[c.DivisionIndex]
	corp.Cash -= c.Amount

	gain := float64(c.Amount) / 5000000.0 // $5M por ponto
	if gain < 1.0 {
		gain = 1.0
	} else if gain > 15.0 {
		gain = 15.0
	}

	switch c.Focus {
	case "Quality":
		div.QualityRating += gain
		if div.QualityRating > 100 {
			div.QualityRating = 100
		}
	case "Tech":
		div.TechAdvantage += gain
		if div.TechAdvantage > 100 {
			div.TechAdvantage = 100
		}
	case "Brand":
		div.BrandPower += gain
		if div.BrandPower > 100 {
			div.BrandPower = 100
		}
	case "Distribution", "Reach":
		div.DistributionReach += gain
		if div.DistributionReach > 100 {
			div.DistributionReach = 100
		}
	}

	return nil
}

// SetPricingStrategyCommand sets pricing strategy on a division.
type SetPricingStrategyCommand struct {
	DivisionIndex int
	Strategy      corporation.PricingStrategy
}

func (c SetPricingStrategyCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.DivisionIndex < 0 || c.DivisionIndex >= len(corp.Divisions) {
		return fmt.Errorf("índice de divisão inválido")
	}
	corp.Divisions[c.DivisionIndex].PricingStrategy = c.Strategy
	return nil
}

// IssueDebtCommand secures a corporate credit facility.
type IssueDebtCommand struct {
	Amount       int64
	InterestRate float64
	MaturityWks  int
	CreditorName string
	CreditorID   string
	IsFamily     bool
}

func (c IssueDebtCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	creditor := c.CreditorName
	if creditor == "" {
		creditor = "Vanguard Sovereign Bancorp"
	}

	corp.Cash += c.Amount
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("debt_fac_%d", app.Calendar.TotalWeeks),
		CreditorName:  creditor,
		CreditorID:    c.CreditorID,
		Principal:     c.Amount,
		InterestRate:  c.InterestRate,
		MaturityWeeks: c.MaturityWks,
		CreditRating:  "A",
		IsFamilyLoan:  c.IsFamily,
	})
	corp.RecalculateDebtTotal()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Linha de Crédito Subscrita", fmt.Sprintf("Tomado empréstimo de $%dM com %s a %.2f%% a.a.", c.Amount/1000000, creditor, c.InterestRate*100), "Corporativo")
	return nil
}

// BorrowFamilyLoanCommand takes a low-interest loan directly from the dynasty trust fund.
type BorrowFamilyLoanCommand struct {
	Amount int64
}

func (c BorrowFamilyLoanCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	if c.Amount > fam.TrustFundCash {
		return fmt.Errorf("o fundo fiduciário familiar possui apenas %d em caixa", fam.TrustFundCash)
	}

	fam.TrustFundCash -= c.Amount
	corp.Cash += c.Amount

	// 2.0% family interest rate
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("debt_fam_%d", app.Calendar.TotalWeeks),
		CreditorName:  fmt.Sprintf("Fundo Fiduciário da Casa %s", fam.Surname),
		Principal:     c.Amount,
		InterestRate:  0.020,
		MaturityWeeks: 260, // 5 years
		CreditRating:  "AAA (Dinastia)",
		IsFamilyLoan:  true,
	})
	corp.RecalculateDebtTotal()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Mútuo Familiar Dinástico", fmt.Sprintf("Aporte familiar de $%dM tomado a juros subsidiados de 2.0%%.", c.Amount/1000000), "Pessoal")
	return nil
}

// DepositFamilyTrustCommand deposits personal or corporate cash into the dynasty fund.
type DepositFamilyTrustCommand struct {
	Amount   int64
	IsPlayer bool
}

func (c DepositFamilyTrustCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	player := app.World.GetPlayer()
	corp := app.World.GetPlayerCorp()

	if c.IsPlayer {
		if player == nil || player.Wealth < c.Amount {
			return fmt.Errorf("patrimônio pessoal insuficiente")
		}
		player.Wealth -= c.Amount
	} else {
		if corp == nil || corp.Cash < c.Amount {
			return fmt.Errorf("caixa corporativo insuficiente")
		}
		corp.Cash -= c.Amount
	}

	fam.DepositTrustFund(c.Amount)
	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Aporte no Fundo Fiduciário", fmt.Sprintf("Aporte de $%dM depositado no cofre da Casa %s.", c.Amount/1000000, fam.Surname), "Pessoal")
	return nil
}

// RepayDebtCommand pays down principal on outstanding debt.
type RepayDebtCommand struct {
	DebtIndex int
	Amount    int64
}

func (c RepayDebtCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if c.DebtIndex < 0 || c.DebtIndex >= len(corp.DebtFacilities) {
		return fmt.Errorf("índice de dívida inválido")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("reservas de caixa insuficientes para amortizar dívida")
	}

	fac := &corp.DebtFacilities[c.DebtIndex]
	actualRepay := c.Amount
	if actualRepay > fac.Principal {
		actualRepay = fac.Principal
	}
	corp.Cash -= actualRepay
	fac.Principal -= actualRepay

	// If family loan repaid, return capital to family trust fund!
	if fac.IsFamilyLoan {
		if fam := app.World.GetPlayerFamily(); fam != nil {
			fam.TrustFundCash += actualRepay
		}
	}

	if fac.Principal <= 0 {
		corp.DebtFacilities = append(corp.DebtFacilities[:c.DebtIndex], corp.DebtFacilities[c.DebtIndex+1:]...)
	}
	corp.RecalculateDebtTotal()
	return nil
}

// ExpandInternationalDivisionCommand establishes a new operational division in a foreign sovereign country.
type ExpandInternationalDivisionCommand struct {
	CountryID string
	SectorID  string
	Name      string
	Capex     int64
}

func (c ExpandInternationalDivisionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}
	if corp.Cash < c.Capex {
		return fmt.Errorf("capital de expansão internacional insuficiente (necessário $%dM)", c.Capex/1000000)
	}

	country, exists := app.World.Countries[c.CountryID]
	if !exists {
		return fmt.Errorf("país %s não encontrado", c.CountryID)
	}

	// Check if division already exists in that country and sector
	for _, d := range corp.Divisions {
		if d.CountryID == c.CountryID && d.SectorID == c.SectorID {
			return fmt.Errorf("já existe uma filial operando em %s no setor %s", country.Name, c.SectorID)
		}
	}

	corp.Cash -= c.Capex

	divName := c.Name
	if divName == "" {
		divName = fmt.Sprintf("%s %s (%s)", corp.Name, c.SectorID, country.Tag)
	}

	newDiv := corporation.Division{
		ID:                fmt.Sprintf("div_intl_%s_%s_%d", country.Tag, c.SectorID, app.Calendar.TotalWeeks),
		CorpID:            corp.ID,
		Name:              divName,
		SectorID:          c.SectorID,
		CountryID:         c.CountryID,
		Revenue:           0,
		OperatingExpense:  int64(float64(c.Capex) * 0.05),
		ProfitMargin:      0.28,
		QualityRating:     float64(corp.TechRating) * 0.9,
		TechAdvantage:     float64(corp.TechRating),
		BrandPower:        float64(corp.BrandRating) * 0.7,
		DistributionReach: 60.0,
		EmployeeCount:     int(c.Capex / 500000),
		PricingStrategy:   corporation.PricingCompetitive,
		Products: []corporation.Product{
			{
				ID:            fmt.Sprintf("prod_intl_%s_%d", country.Tag, app.Calendar.TotalWeeks),
				Name:          fmt.Sprintf("Linha Global %s", country.Tag),
				Category:      c.SectorID,
				Quality:       float64(corp.TechRating),
				UnitCost:      800.0,
				UnitPrice:     1150.0,
				Innovation:    float64(corp.TechRating),
				Reputation:    70.0,
				LifeSpanWeeks: 24,
			},
		},
	}

	corp.AddDivision(newDiv)
	corp.RecalculateValuation()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Mundialização Corporativa", fmt.Sprintf("Fundada nova filial internacional em %s no setor de %s.", country.Name, c.SectorID), "Corporativo")
	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Expande Operações para %s", corp.Name, country.Name),
		"Investimento direto estrangeiro inaugurando novas instalações fabris.", "Gazeta Financeira Global")

	return nil
}

// LaunchIntelOpCommand begins a covert intelligence operation.
type LaunchIntelOpCommand struct {
	Type       intelligence.OperationType
	TargetID   string
	TargetName string
}

func (c LaunchIntelOpCommand) Execute(app *App) error {
	agency := app.World.GetPlayerIntel()
	if agency == nil {
		return fmt.Errorf("nenhum departamento de inteligência ativo")
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("nenhuma corporação ativa")
	}

	tName := c.TargetName
	if tName == "" {
		if tCorp, ok := app.World.Corporations[c.TargetID]; ok {
			tName = tCorp.Name
		} else if tCtry, ok := app.World.Countries[c.TargetID]; ok {
			tName = tCtry.Name
		} else {
			tName = c.TargetID
		}
	}

	op := intelligence.IntelOperation{
		ID:            fmt.Sprintf("op_%d_%s", app.Calendar.TotalWeeks, c.TargetID),
		CorpID:        corp.ID,
		Type:          c.Type,
		TargetID:      c.TargetID,
		TargetName:    tName,
		WeeklyCost:    250000,
		ProgressWeeks: 0,
		DurationWeeks: 12,
		SuccessRate:   75,
		ExposureRisk:  20,
		IsComplete:    false,
	}
	agency.ActiveOperations = append(agency.ActiveOperations, op)
	return nil
}

// UpdateSuccessionWillCommand updates the dynasty inheritance will.
type UpdateSuccessionWillCommand struct {
	Will family.SuccessionWill
}

func (c UpdateSuccessionWillCommand) Execute(app *App) error {
	fam := app.World.GetPlayerFamily()
	if fam == nil {
		return fmt.Errorf("nenhuma dinastia familiar ativa")
	}
	fam.Will = c.Will
	return nil
}

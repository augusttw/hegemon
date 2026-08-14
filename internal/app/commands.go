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
		return fmt.Errorf("no pending event to resolve")
	}
	if c.ChoiceIndex < 0 || c.ChoiceIndex >= len(w.PendingEvent.Choices) {
		return fmt.Errorf("invalid choice index %d", c.ChoiceIndex)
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
		// Generate Spouse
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
			PositionTitle:  "Philanthropic Chair & Spouse",
			IsAlive:        true,
			Traits:         []person.Trait{person.TraitDiplomatic, person.TraitCharismatic},
			Biography:      "Distinguished partner uniting two formidable dynastic family lines.",
		}
		w.People[spouseID] = spouse
		player.SpouseID = spouseID
		playerFam.AddMember(spouseID)

		app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
			"Dynastic Marriage", fmt.Sprintf("%s was wed to %s.", player.FullName(), spouse.FullName()), "Personal")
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

// BuybackSharesCommand executes an open-market share buyback.
type BuybackSharesCommand struct {
	Amount int64
}

func (c BuybackSharesCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("no player corporation active")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("insufficient corporate cash reserves")
	}
	player := app.World.GetPlayer()
	if player == nil {
		return fmt.Errorf("no player")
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

func (c LaunchRDCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("no player corporation active")
	}
	tech, exists := app.World.TechTree.Technologies[c.TechID]
	if !exists {
		return fmt.Errorf("technology %s does not exist", c.TechID)
	}
	if !app.World.TechTree.CanResearch(c.TechID, corp.UnlockedTechIDs) {
		return fmt.Errorf("prerequisites for %s are not unlocked", tech.Name)
	}
	for _, proj := range corp.ActiveRDProjects {
		if proj.TechID == c.TechID {
			return fmt.Errorf("technology %s is already in research", tech.Name)
		}
	}
	if corp.Cash < tech.Cost/4 {
		return fmt.Errorf("insufficient capital to launch R&D project (need at least $%dM upfront)", tech.Cost/4000000)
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
		"R&D Initiative Launched", fmt.Sprintf("Commenced project: %s.", tech.Name), "Tech")
	return nil
}

// InvestDivisionCommand invests capital to improve division tech, quality, or brand.
type InvestDivisionCommand struct {
	DivisionIndex int
	Amount        int64
	Focus         string // Quality, Tech, Brand, Reach
}

func (c InvestDivisionCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("no player corporation active")
	}
	if c.DivisionIndex < 0 || c.DivisionIndex >= len(corp.Divisions) {
		return fmt.Errorf("invalid division index")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("insufficient corporate cash reserves")
	}

	div := &corp.Divisions[c.DivisionIndex]
	corp.Cash -= c.Amount

	gain := float64(c.Amount) / 5000000.0 // $5M per point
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
	case "Reach":
		div.DistributionReach += gain
		if div.DistributionReach > 100 {
			div.DistributionReach = 100
		}
	}

	return nil
}

// IssueDebtCommand secures a corporate credit facility.
type IssueDebtCommand struct {
	Amount       int64
	InterestRate float64
	MaturityWks  int
}

func (c IssueDebtCommand) Execute(app *App) error {
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("no player corporation active")
	}

	corp.Cash += c.Amount
	corp.DebtFacilities = append(corp.DebtFacilities, corporation.DebtLine{
		ID:            fmt.Sprintf("debt_fac_%d", app.Calendar.TotalWeeks),
		CreditorName:  "Vanguard Sovereign Bancorp",
		Principal:     c.Amount,
		InterestRate:  c.InterestRate,
		MaturityWeeks: c.MaturityWks,
		CreditRating:  "A",
	})
	corp.RecalculateDebtTotal()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Credit Facility Executed", fmt.Sprintf("Secured $%dM loan facility at %.2f%% interest.", c.Amount/1000000, c.InterestRate*100), "Corp")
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
		return fmt.Errorf("no player corporation active")
	}
	if c.DebtIndex < 0 || c.DebtIndex >= len(corp.DebtFacilities) {
		return fmt.Errorf("invalid debt index")
	}
	if corp.Cash < c.Amount {
		return fmt.Errorf("insufficient cash to repay debt")
	}

	fac := &corp.DebtFacilities[c.DebtIndex]
	actualRepay := c.Amount
	if actualRepay > fac.Principal {
		actualRepay = fac.Principal
	}
	corp.Cash -= actualRepay
	fac.Principal -= actualRepay

	if fac.Principal <= 0 {
		corp.DebtFacilities = append(corp.DebtFacilities[:c.DebtIndex], corp.DebtFacilities[c.DebtIndex+1:]...)
	}
	corp.RecalculateDebtTotal()
	return nil
}

// LaunchIntelOpCommand begins a covert intelligence operation.
type LaunchIntelOpCommand struct {
	Type     intelligence.OperationType
	TargetID string
}

func (c LaunchIntelOpCommand) Execute(app *App) error {
	agency := app.World.GetPlayerIntel()
	if agency == nil {
		return fmt.Errorf("no active intelligence agency")
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return fmt.Errorf("no player corporation")
	}

	op := intelligence.IntelOperation{
		ID:            fmt.Sprintf("op_%d_%s", app.Calendar.TotalWeeks, c.TargetID),
		CorpID:        corp.ID,
		Type:          c.Type,
		TargetID:      c.TargetID,
		WeeklyCost:    150000,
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
		return fmt.Errorf("no player family dynasty")
	}
	fam.Will = c.Will
	return nil
}

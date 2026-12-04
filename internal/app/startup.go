package app

import (
	"fmt"
	"strings"

	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/situation"
	"hegemon/internal/sim"
)

// incorporateStartup adds an acquired startup's lab as a real, controllable
// division of the player's corporation. The founder stays as the division
// manager, so the asset can be managed in the Divisões screen.
func incorporateStartup(app *App, name, sectorID string, capacity int64) {
	if app == nil || app.World == nil || name == "" {
		return
	}
	corp := app.World.GetPlayerCorp()
	if corp == nil {
		return
	}
	if sectorID == "" {
		sectorID = "ai"
	}
	if capacity <= 0 {
		capacity = 12_000_000
	}
	for _, div := range corp.Divisions {
		if div.Name == name || strings.HasPrefix(div.Name, name+" ") {
			return
		}
	}

	founderID := fmt.Sprintf("person_startup_founder_%d", app.Calendar.TotalWeeks)
	founder := app.World.People[founderID]
	if founder == nil {
		founder = &person.Person{
			ID:             founderID,
			FirstName:      "Elena",
			LastName:       "Rostova",
			Gender:         "Female",
			BirthYear:      app.Calendar.Year - 38,
			Age:            38,
			CountryID:      corp.CountryID,
			Wealth:         3_000_000,
			Salary:         600_000,
			Health:         90,
			Energy:         92,
			PublicTrust:    70,
			Role:           person.RoleFounder,
			EmployerCorpID: corp.ID,
			PositionTitle:  "Chefe do Laboratório " + name,
			IsAlive:        true,
			Traits:         []person.Trait{person.TraitVisionary, person.TraitTechnocrat},
			Attributes: person.AttributeSet{
				Intelligence: 94, Technology: 96, Creativity: 95, Leadership: 74, Finance: 66, Network: 72,
			},
			Biography: "Fundadora e pesquisadora-chefe da startup incorporada; lidera o novo laboratório de IA.",
			Goal: person.PersonalGoal{
				Type:        person.GoalDevelopTech,
				Description: "Transformar o laboratório em referência mundial em arquiteturas neurais.",
				Urgency:     8,
			},
		}
		app.World.People[founderID] = founder
	}

	division := corporation.Division{
		ID:                fmt.Sprintf("div_startup_%d", app.Calendar.TotalWeeks),
		CorpID:            corp.ID,
		Name:              name + " — Laboratório de IA",
		SectorID:          sectorID,
		CountryID:         corp.CountryID,
		Revenue:           0,
		OperatingExpense:  0,
		AnnualCapacity:    capacity,
		TrailingRevenue:   0,
		ProfitMargin:      0.30,
		QualityRating:     minFloat(100, float64(corp.TechRating)*0.95+8),
		TechAdvantage:     float64(corp.TechRating),
		BrandPower:        45,
		DistributionReach: 35,
		EmployeeCount:     30,
		ManagerPersonID:   founderID,
		PricingStrategy:   corporation.PricingCompetitive,
		Products: []corporation.Product{
			{
				ID:            fmt.Sprintf("prod_startup_%d", app.Calendar.TotalWeeks),
				DivisionID:    fmt.Sprintf("div_startup_%d", app.Calendar.TotalWeeks),
				Name:          "Arquitetura Neural de Baixa Latência",
				Category:      sectorID,
				Quality:       minFloat(100, float64(corp.TechRating)*0.95+8),
				UnitCost:      700,
				UnitPrice:     980,
				Innovation:    float64(corp.TechRating),
				Reputation:    60,
				LifeSpanWeeks: 24,
			},
		},
	}
	corp.AddDivision(division)
	sim.RefreshMarketShares(app.World)
	sim.RefreshCorporateInvestmentValues(app.World)
	corp.RecalculateValuation()

	app.World.Archive.AddChronicle(app.Calendar.Year, app.Calendar.Week, app.Calendar.String(),
		"Startup Incorporada",
		fmt.Sprintf("%s foi integrada como divisão de %s. A fundadora Dra. Elena Rostova assume o laboratório.", name, corp.Name),
		"Corporativo")
	app.World.Archive.AddNews(app.Calendar.String(), "Empresas",
		fmt.Sprintf("%s Incorpora a Startup %s", corp.Name, name),
		"O laboratório e suas patentes passam a operar dentro do conglomerado, com equipe e capacidade produtiva próprias.",
		"Gazeta Financeira Global")
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// ensureStartupAssets repairs saves created before startup buyouts produced a
// real division. It is idempotent and safe to call every week.
func (app *App) ensureStartupAssets() {
	if app == nil || app.World == nil {
		return
	}
	for _, sit := range app.World.ResolvedSituations {
		if sit == nil || sit.Type != situation.SitStartupOpportunity {
			continue
		}
		if sit.SelectedOptionID == "opt_buyout_controlling" {
			incorporateStartup(app, "Aetheria Synapse Labs", "ai", 12_000_000)
		}
	}
}

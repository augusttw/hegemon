package data

import (
	"encoding/json"
	"fmt"
	"hegemon/content"
	"hegemon/internal/domain/campaign"
	"hegemon/internal/domain/events"
	"hegemon/internal/domain/international"
	"hegemon/internal/domain/market"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/politics"
	"hegemon/internal/domain/research"
)

// ScenarioDefinition defines a preset game scenario.
type ScenarioDefinition struct {
	ID                      string               `json:"id"`
	Title                   string               `json:"title"`
	Year                    int                  `json:"year"`
	Difficulty              string               `json:"difficulty"`
	Description             string               `json:"description"`
	CharacterAge            int                  `json:"character_age"`
	StartingCash            int64                `json:"starting_cash"`
	CorpName                string               `json:"corp_name"`
	StartingDebt            int64                `json:"starting_debt"`
	InitialCorpValuation    int64                `json:"initial_corp_valuation"`
	StartingOwnershipPct    float64              `json:"starting_ownership_pct,omitempty"`
	StartingSectorID        string               `json:"starting_sector_id,omitempty"`
	PlayerRole              string               `json:"player_role,omitempty"`
	StartingWeeklyRevenue   int64                `json:"starting_weekly_revenue,omitempty"`
	StartingProfitMargin    float64              `json:"starting_profit_margin,omitempty"`
	StartingEmployees       int                  `json:"starting_employees,omitempty"`
	StartingTechRating      int                  `json:"starting_tech_rating,omitempty"`
	StartingBrandRating     int                  `json:"starting_brand_rating,omitempty"`
	StartingSecurityRating  int                  `json:"starting_security_rating,omitempty"`
	StartingGovAccess       int                  `json:"starting_gov_access,omitempty"`
	StartingUnlockedTechIDs []string             `json:"starting_unlocked_tech_ids,omitempty"`
	Objectives              []campaign.Objective `json:"objectives"`
}

// StartingCorpDef defines initial competitor megacorporations.
type StartingCorpDef struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Ticker         string   `json:"ticker"`
	CountryID      string   `json:"country_id"`
	Valuation      int64    `json:"valuation"`
	Cash           int64    `json:"cash"`
	Debt           int64    `json:"debt"`
	Revenue        int64    `json:"revenue"`
	ProfitMargin   float64  `json:"profit_margin"`
	Employees      int      `json:"employees"`
	PublicTrust    int      `json:"public_trust"`
	GovAccess      int      `json:"gov_access"`
	TechRating     int      `json:"tech_rating"`
	Personality    string   `json:"personality"`
	PrimarySectors []string `json:"primary_sectors"`
	Description    string   `json:"description"`
}

// CultureNamesDef holds name sets per culture.
type CultureNamesDef struct {
	FirstNamesMale   []string `json:"first_names_male"`
	FirstNamesFemale []string `json:"first_names_female"`
	Surnames         []string `json:"surnames"`
	Cities           []string `json:"cities"`
}

// ContentBundle encapsulates all parsed static game content.
type ContentBundle struct {
	Countries     []international.Country
	Sectors       []market.SectorDef
	Technologies  []research.Technology
	Laws          []politics.Law
	Events        []events.GameEvent
	StartingCorps []StartingCorpDef
	Scenarios     []ScenarioDefinition
	CultureNames  map[string]CultureNamesDef
	Arcs          []narrative.ArcDefinition
}

// LoadAllContent parses all embedded content files.
func LoadAllContent() (*ContentBundle, error) {
	bundle := &ContentBundle{
		CultureNames: make(map[string]CultureNamesDef),
	}

	// 1. Countries
	countryData, err := content.FS.ReadFile("countries/countries.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read countries.json: %w", err)
	}
	if err := json.Unmarshal(countryData, &bundle.Countries); err != nil {
		return nil, fmt.Errorf("failed to parse countries.json: %w", err)
	}

	// 2. Sectors
	sectorData, err := content.FS.ReadFile("sectors/sectors.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read sectors.json: %w", err)
	}
	if err := json.Unmarshal(sectorData, &bundle.Sectors); err != nil {
		return nil, fmt.Errorf("failed to parse sectors.json: %w", err)
	}

	// 3. Technologies
	techData, err := content.FS.ReadFile("technologies/technologies.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read technologies.json: %w", err)
	}
	if err := json.Unmarshal(techData, &bundle.Technologies); err != nil {
		return nil, fmt.Errorf("failed to parse technologies.json: %w", err)
	}

	// 4. Laws
	lawData, err := content.FS.ReadFile("laws/legal_bills.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read legal_bills.json: %w", err)
	}
	if err := json.Unmarshal(lawData, &bundle.Laws); err != nil {
		return nil, fmt.Errorf("failed to parse legal_bills.json: %w", err)
	}

	// 5. Starting Corps
	corpData, err := content.FS.ReadFile("companies/starting_corps.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read starting_corps.json: %w", err)
	}
	if err := json.Unmarshal(corpData, &bundle.StartingCorps); err != nil {
		return nil, fmt.Errorf("failed to parse starting_corps.json: %w", err)
	}

	// 6. Scenarios
	scenarioData, err := content.FS.ReadFile("scenarios/scenarios.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read scenarios.json: %w", err)
	}
	if err := json.Unmarshal(scenarioData, &bundle.Scenarios); err != nil {
		return nil, fmt.Errorf("failed to parse scenarios.json: %w", err)
	}

	// 7. Culture Names
	namesData, err := content.FS.ReadFile("names/culture_names.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read culture_names.json: %w", err)
	}
	if err := json.Unmarshal(namesData, &bundle.CultureNames); err != nil {
		return nil, fmt.Errorf("failed to parse culture_names.json: %w", err)
	}

	// 8. Events
	eventFiles := []string{
		"events/personal_events.json",
		"events/corporate_events.json",
		"events/economic_events.json",
		"events/political_events.json",
		"events/intel_events.json",
		"events/international_events.json",
		"events/expansion_events.json",
	}

	for _, file := range eventFiles {
		evData, err := content.FS.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %w", file, err)
		}
		var evList []events.GameEvent
		if err := json.Unmarshal(evData, &evList); err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", file, err)
		}
		bundle.Events = append(bundle.Events, evList...)
	}

	// 9. Narrative arcs
	arcData, err := content.FS.ReadFile("arcs/arcs.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read arcs.json: %w", err)
	}
	if err := json.Unmarshal(arcData, &bundle.Arcs); err != nil {
		return nil, fmt.Errorf("failed to parse arcs.json: %w", err)
	}

	return bundle, nil
}

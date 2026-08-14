package domain_test

import (
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/economy"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/market"
	"hegemon/internal/domain/person"
	"hegemon/internal/domain/relations"
	"hegemon/internal/domain/research"
	"math"
	"testing"
)

func TestPerson_AttributesAndTraits(t *testing.T) {
	p := person.Person{
		ID:        "p_test_1",
		FirstName: "Alistair",
		LastName:  "Vance",
		Age:       35,
		Traits:    []person.Trait{person.TraitVisionary, person.TraitTechnocrat},
		Attributes: person.AttributeSet{
			Intelligence: 120, // should clamp to 100
			Ambition:     -10, // should clamp to 0
			Leadership:   80,
		},
	}

	p.Attributes.Clamp()
	if p.Attributes.Intelligence != 100 {
		t.Errorf("expected intelligence 100, got %d", p.Attributes.Intelligence)
	}
	if p.Attributes.Ambition != 0 {
		t.Errorf("expected ambition 0, got %d", p.Attributes.Ambition)
	}
	if !p.HasTrait(person.TraitVisionary) {
		t.Errorf("expected Visionary trait")
	}
	if p.HasTrait(person.TraitAggressive) {
		t.Errorf("did not expect Aggressive trait")
	}
}

func TestFamily_Genealogy(t *testing.T) {
	fam := family.Family{
		ID:              "fam_vance",
		Surname:         "Vance",
		OriginCountryID: "country_aethelgard",
		HeadPersonID:    "p_1",
		MemberIDs:       []string{"p_1"},
	}

	fam.AddMember("p_2")
	fam.AddMember("p_2") // duplicate shouldn't add twice
	if len(fam.MemberIDs) != 2 {
		t.Errorf("expected 2 family members, got %d", len(fam.MemberIDs))
	}

	fam.RemoveMember("p_1")
	if len(fam.MemberIDs) != 1 || fam.MemberIDs[0] != "p_2" {
		t.Errorf("unexpected member list after removal: %v", fam.MemberIDs)
	}
}

func TestCorporation_ValuationAndCapTable(t *testing.T) {
	corp := corporation.Corporation{
		ID:              "corp_test",
		Name:            "Apex Systems",
		TotalShares:     10000000,
		AnnualRevenue:   100000000,
		AnnualNetIncome: 25000000,
		TechRating:      80,
		BrandRating:     70,
		CapTable: map[string]int64{
			"player_id": 6000000,
			"inst_id":   4000000,
		},
	}

	corp.RecalculateValuation()
	if corp.Valuation <= 0 {
		t.Fatalf("expected positive valuation, got %d", corp.Valuation)
	}
	if corp.SharePrice <= 0 {
		t.Fatalf("expected positive share price, got %f", corp.SharePrice)
	}

	playerPct := corp.PlayerOwnershipPercentage("player_id")
	if math.Abs(playerPct-60.0) > 0.01 {
		t.Errorf("expected 60%% player ownership, got %f", playerPct)
	}
}

func TestMarket_PowerAndShares(t *testing.T) {
	m := market.Market{
		CountryID:        "country_aethelgard",
		SectorID:         "semiconductors",
		AnnualMarketSize: 50000000000,
		MarketShares:     make(map[string]float64),
	}

	competitors := []market.CompetitorProfile{
		{CorpID: "corp_a", PriceLevel: 1.0, QualityRating: 80, TechAdvantage: 85, BrandPower: 75, DistributionReach: 80},
		{CorpID: "corp_b", PriceLevel: 1.2, QualityRating: 70, TechAdvantage: 70, BrandPower: 60, DistributionReach: 65},
		{CorpID: "corp_c", PriceLevel: 0.9, QualityRating: 90, TechAdvantage: 90, BrandPower: 85, DistributionReach: 90},
	}

	m.RecalculateMarketShares(competitors)
	var sum float64
	for _, share := range m.MarketShares {
		sum += share
	}

	if math.Abs(sum-100.0) > 0.5 {
		t.Fatalf("market shares sum to %f, expected 100%%", sum)
	}
	if m.MarketShares["corp_c"] <= m.MarketShares["corp_b"] {
		t.Errorf("corp_c should have higher share than corp_b: c=%f b=%f", m.MarketShares["corp_c"], m.MarketShares["corp_b"])
	}
}

func TestRelations_InfluenceGraphBFS(t *testing.T) {
	g := relations.NewGraph()

	// Connect Player -> Banker -> Senator -> Minister
	r1 := g.GetRelationship("player", "banker")
	r1.Trust = 50
	r2 := g.GetRelationship("banker", "senator")
	r2.Trust = 60
	r3 := g.GetRelationship("senator", "minister")
	r3.Trust = 70

	path := g.FindInfluencePath("player", "minister")
	if len(path) != 4 {
		t.Fatalf("expected path length 4, got %v", path)
	}
	if path[0] != "player" || path[3] != "minister" {
		t.Fatalf("unexpected influence path: %v", path)
	}
}

func TestEconomy_TaylorRule(t *testing.T) {
	econ := economy.Economy{
		CountryID:        "country_test",
		GDP:              1000000000000,
		InflationRate:    0.06, // 6% high inflation
		CentralBankRate:  0.03,
		UnemploymentRate: 0.035, // low unemployment
	}

	econ.UpdateCentralBankRate()
	if econ.CentralBankRate <= 0.03 {
		t.Fatalf("central bank rate should rise in response to 6%% inflation, got %f", econ.CentralBankRate)
	}
}

func TestResearch_TechTreePrerequisites(t *testing.T) {
	tt := research.NewTechTree()
	tt.AddTech(research.Technology{
		ID:            "tech_1",
		Name:          "Basic Tech",
		Tier:          1,
		Prerequisites: nil,
	})
	tt.AddTech(research.Technology{
		ID:            "tech_2",
		Name:          "Advanced Tech",
		Tier:          2,
		Prerequisites: []string{"tech_1"},
	})

	if !tt.CanResearch("tech_1", nil) {
		t.Errorf("should be able to research tech_1 with no prereqs")
	}
	if tt.CanResearch("tech_2", nil) {
		t.Errorf("should NOT be able to research tech_2 without tech_1")
	}
	if !tt.CanResearch("tech_2", []string{"tech_1"}) {
		t.Errorf("should be able to research tech_2 when tech_1 is unlocked")
	}
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/media"
	"hegemon/internal/rng"
	"sort"
)

// InitializeMediaLandscape creates competing outlets in every sovereign media
// market. It can repair older saves whose media map was present but empty.
func InitializeMediaLandscape(w *domain.World, prng *rng.PRNG) {
	if w.MediaHouses == nil {
		w.MediaHouses = make(map[string]*media.MediaHouse)
	}
	if w.MediaCampaigns == nil {
		w.MediaCampaigns = make([]media.Campaign, 0)
	}
	if len(w.MediaHouses) > 0 {
		return
	}
	countryIDs := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		countryIDs = append(countryIDs, id)
	}
	sort.Strings(countryIDs)
	for _, countryID := range countryIDs {
		country := w.Countries[countryID]
		outlets := []*media.MediaHouse{
			{ID: "media_" + country.Tag + "_national", Name: country.Tag + " Public Ledger", CountryID: countryID, AudienceReach: prng.IntRange(62, 88), Credibility: prng.IntRange(68, 90), IdeologyBias: "Centrista", PublicReputation: 78, Valuation: int64(prng.IntRange(300, 900)) * 1_000_000, WeeklyRevenue: 8_000_000, WeeklyCost: 6_000_000, EditorialAgenda: "Custo de Vida", InvestigativePower: prng.IntRange(65, 90), ScandalRisk: 0.04},
			{ID: "media_" + country.Tag + "_business", Name: country.Tag + " Market Network", CountryID: countryID, AudienceReach: prng.IntRange(38, 68), Credibility: prng.IntRange(55, 82), IdeologyBias: "Pró-Negócios", PublicReputation: 65, Valuation: int64(prng.IntRange(180, 620)) * 1_000_000, WeeklyRevenue: 5_000_000, WeeklyCost: 3_500_000, EditorialAgenda: "Empregos", InvestigativePower: prng.IntRange(45, 78), ScandalRisk: 0.06},
			{ID: "media_" + country.Tag + "_tabloid", Name: "O Espelho de " + country.Name, CountryID: countryID, AudienceReach: prng.IntRange(55, 92), Credibility: prng.IntRange(28, 55), IdeologyBias: "Nacionalista", PublicReputation: 42, Valuation: int64(prng.IntRange(90, 320)) * 1_000_000, WeeklyRevenue: 3_000_000, WeeklyCost: 2_200_000, EditorialAgenda: "Corrupção", InvestigativePower: prng.IntRange(30, 62), ScandalRisk: 0.11},
			{ID: "media_" + country.Tag + "_review", Name: country.Tag + " Investigative Review", CountryID: countryID, AudienceReach: prng.IntRange(22, 48), Credibility: prng.IntRange(78, 96), IdeologyBias: "Progressista", PublicReputation: 84, Valuation: int64(prng.IntRange(120, 380)) * 1_000_000, WeeklyRevenue: 3_500_000, WeeklyCost: 2_800_000, EditorialAgenda: "Transição Verde", InvestigativePower: prng.IntRange(70, 95), ScandalRisk: 0.08},
		}
		for _, outlet := range outlets {
			outlet.Cash = outlet.Valuation / 12
			w.MediaHouses[outlet.ID] = outlet
		}
	}
}

// TickMediaAndPublicAgenda converts macro conditions and editorial campaigns
// into public salience, elections, trust and market sentiment.
func TickMediaAndPublicAgenda(w *domain.World, cal *calendar.Date, prng *rng.PRNG, isMonthEnd bool) {
	InitializeMediaLandscape(w, prng)
	active := make([]media.Campaign, 0, len(w.MediaCampaigns))
	for _, campaign := range w.MediaCampaigns {
		corp := w.Corporations[campaign.CorpID]
		outlet := w.MediaHouses[campaign.MediaHouseID]
		if corp == nil || outlet == nil || campaign.RemainingWeeks <= 0 || corp.Cash < campaign.WeeklyBudget {
			continue
		}
		corp.Cash -= campaign.WeeklyBudget
		outlet.Cash += campaign.WeeklyBudget
		impact := 1 + outlet.AudienceReach*outlet.Credibility/2400
		adjustSalience(w.IssueSalience[campaign.CountryID], campaign.TargetIssue, impact)
		campaign.TotalReach += int64(outlet.AudienceReach) * 1_000_000
		campaign.RemainingWeeks--
		if prng.Chance(campaign.BacklashRisk * float64(100-outlet.Credibility) / 50.0) {
			outlet.Credibility -= 3
			corp.PublicTrust -= 2
			if corp.PublicTrust < 0 {
				corp.PublicTrust = 0
			}
			w.Archive.AddNews(cal.String(), "Mídia",
				fmt.Sprintf("Público Questiona Campanha Editorial de %s", outlet.Name),
				"A repetição coordenada de mensagens levantou suspeitas sobre interferência corporativa na agenda pública.", outlet.Name)
		}
		if campaign.RemainingWeeks > 0 {
			active = append(active, campaign)
		}
	}
	w.MediaCampaigns = active
	if !isMonthEnd {
		return
	}

	for countryID, salience := range w.IssueSalience {
		econ := w.Economies[countryID]
		if salience == nil || econ == nil {
			continue
		}
		towardInt(&salience.LivingCosts, int(econ.InflationRate*900), 2)
		towardInt(&salience.JobSecurity, int(econ.UnemploymentRate*850), 2)
		if econ.GDPGrowthRate < 0 {
			adjustSalience(salience, "Empregos", 2)
		}
	}

	mediaIDs := make([]string, 0, len(w.MediaHouses))
	for id := range w.MediaHouses {
		mediaIDs = append(mediaIDs, id)
	}
	sort.Strings(mediaIDs)
	for _, mediaID := range mediaIDs {
		outlet := w.MediaHouses[mediaID]
		outlet.Cash += outlet.WeeklyRevenue*4 - outlet.WeeklyCost*4
		agendaImpact := outlet.AudienceReach * outlet.Credibility / 4200
		if agendaImpact < 1 {
			agendaImpact = 1
		}
		adjustSalience(w.IssueSalience[outlet.CountryID], outlet.EditorialAgenda, agendaImpact)
		if outlet.InvestigativePower >= 70 && prng.Chance(outlet.ScandalRisk) {
			publishInvestigation(w, cal, prng, outlet)
		}
	}
}

func publishInvestigation(w *domain.World, cal *calendar.Date, prng *rng.PRNG, outlet *media.MediaHouse) {
	corpIDs := sortedCorpIDs(w)
	if len(corpIDs) == 0 {
		return
	}
	target := w.Corporations[corpIDs[prng.Intn(len(corpIDs))]]
	if target == nil || target.IsBankrupt {
		return
	}
	severity := prng.IntRange(3, 10)
	target.PublicTrust -= severity
	if target.PublicTrust < 0 {
		target.PublicTrust = 0
	}
	target.MarketSentiment = clampFloat(target.MarketSentiment-float64(severity)*1.4, 0, 100)
	adjustSalience(w.IssueSalience[target.CountryID], "Corrupção", severity/2)
	w.Archive.AddNews(cal.String(), "Jornalismo Investigativo",
		fmt.Sprintf("%s Revela Conflitos e Contratos Opacos em %s", outlet.Name, target.Name),
		"Documentos e fontes internas provocaram reação de acionistas, reguladores e da opinião pública.", outlet.Name)
}

func adjustSalience(s *media.IssueSalience, issue string, delta int) {
	if s == nil {
		return
	}
	var target *int
	switch issue {
	case "Custo de Vida":
		target = &s.LivingCosts
	case "Empregos":
		target = &s.JobSecurity
	case "Monopólios", "Anti-Monopólio":
		target = &s.TechMonopolies
	case "Defesa":
		target = &s.NationalDefense
	case "Saúde":
		target = &s.Healthcare
	case "Corrupção":
		target = &s.Corruption
	case "Transição Verde":
		target = &s.GreenTransition
	default:
		return
	}
	*target += delta
	if *target < 0 {
		*target = 0
	} else if *target > 100 {
		*target = 100
	}
}

func towardInt(value *int, target, maxStep int) {
	if target < 0 {
		target = 0
	} else if target > 100 {
		target = 100
	}
	if *value < target {
		*value += maxStep
	} else if *value > target {
		*value -= maxStep
	}
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"sort"
)

// ProcessDynastyRPG advances heir mentoring, generates marriage offers, and procedural scandals.
func ProcessDynastyRPG(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil || fam == nil {
		return
	}

	// 1. Process Heir Mentorship & Training
	for heirID, training := range w.HeirTrainings {
		heir := w.People[heirID]
		if heir == nil || !heir.IsAlive {
			delete(w.HeirTrainings, heirID)
			continue
		}

		training.WeeksRemaining--
		totalWeeks := 24
		training.ProgressPct = float64(totalWeeks-training.WeeksRemaining) / float64(totalWeeks) * 100.0

		// Check graduation
		if training.WeeksRemaining <= 0 {
			switch training.Track {
			case family.TrackFinanceWallStreet:
				heir.Attributes.Finance += 22
				heir.Attributes.Negotiation += 15
				heir.Traits = append(heir.Traits, person.TraitOpportunist)
			case family.TrackNeuralTech:
				heir.Attributes.Technology += 25
				heir.Attributes.Creativity += 15
				heir.Traits = append(heir.Traits, person.TraitTechnocrat)
			case family.TrackStatecraft:
				heir.Attributes.Politics += 25
				heir.Attributes.Network += 18
				heir.Traits = append(heir.Traits, person.TraitDiplomatic)
			case family.TrackBlackOps:
				heir.Attributes.Discipline += 20
				heir.Attributes.Intelligence += 20
				heir.Traits = append(heir.Traits, person.TraitParanoid, person.TraitRuthless)
			case family.TrackCorporateLaw:
				heir.Attributes.Administration += 24
				heir.Attributes.Leadership += 16
				heir.Traits = append(heir.Traits, person.TraitConservative)
			}
			heir.Attributes.Clamp()

			w.Archive.AddNews(cal.String(), "Dinastia & Sucessão",
				fmt.Sprintf("Graduação de Elite: %s Conclui Formação em %s", heir.FullName(), training.Track),
				"A nova geração da dinastia assume papéis de destaque na governança dos negócios familiares.", "High Society Chronicle")

			w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Formação Dinástica",
				fmt.Sprintf("%s concluiu a especialização em %s com distinção.", heir.FullName(), training.Track), "Dinastia")

			delete(w.HeirTrainings, heirID)
		} else {
			w.HeirTrainings[heirID] = training
		}
	}

	// 2. Periodic Dynastic Marriage Proposal Generation
	turn := int(cal.TotalWeeks)
	if turn > 4 && turn%32 == 16 && len(w.MarriageOffers) == 0 {
		var candidateHeir *person.Person
		for _, mID := range fam.MemberIDs {
			m := w.People[mID]
			if m != nil && m.IsAlive && m.Age >= 18 && m.SpouseID == "" {
				candidateHeir = m
				break
			}
		}

		if candidateHeir != nil {
			offerID := fmt.Sprintf("marriage_offer_%d", turn)
			// Candidates are generated from the world's culture name pools,
			// never from a fixed cast of three characters.
			cultures := make([]string, 0, len(content.CultureNames))
			for culture := range content.CultureNames {
				cultures = append(cultures, culture)
			}
			sort.Strings(cultures)
			poolKey := "first_names_female"
			if candidateHeir.Gender == "Feminino" {
				poolKey = "first_names_male"
			}
			if len(cultures) == 0 {
				cultures = []string{"default"}
			}
			templates := []struct {
				position string
				dowry    int64
				polBonus int
				desc     string
			}{
				{"Herdeira(o) de um grupo bancário tradicional", 30_000_000, 10, "Aliança matrimonial de prestígio com dote fiduciário e laços bancários."},
				{"Filha(o) de um relator da Comissão de Indústria & Comércio", 15_000_000, 25, "União de alto teor político que abre portas no Parlamento."},
				{"Cientista-chefe e acionista de tecnologia orbital", 20_000_000, 8, "Casamento estratégico com sinergia em aeroespacial e telecomunicações."},
			}
			for i, tpl := range templates {
				culture := cultures[prng.Intn(len(cultures))]
				names, ok := content.CultureNames[culture]
				if !ok {
					continue
				}
				firstNames := names.FirstNamesFemale
				if poolKey == "first_names_male" {
					firstNames = names.FirstNamesMale
				}
				if len(firstNames) == 0 || len(names.Surnames) == 0 {
					continue
				}
				firstName := firstNames[prng.Intn(len(firstNames))]
				lastName := names.Surnames[prng.Intn(len(names.Surnames))]
				offer := family.DynasticMarriageOffer{
					ID:                     fmt.Sprintf("%s_%d", offerID, i),
					HeirPersonID:           candidateHeir.ID,
					HeirName:               candidateHeir.FullName(),
					CandidateName:          firstName + " " + lastName,
					CandidateDynastyName:   "Casa " + lastName,
					CandidatePosition:      tpl.position,
					DowryCash:              tpl.dowry,
					PoliticalAffinityBonus: tpl.polBonus,
					Description:            tpl.desc,
					ExpiryWeeks:            8,
					IsPending:              true,
				}
				w.MarriageOffers = append(w.MarriageOffers, offer)
			}
		}
	}

	// Decrement marriage offers expiry
	var activeOffers []family.DynasticMarriageOffer
	for _, o := range w.MarriageOffers {
		o.ExpiryWeeks--
		if o.ExpiryWeeks > 0 && o.IsPending {
			activeOffers = append(activeOffers, o)
		}
	}
	w.MarriageOffers = activeOffers

	// 3. Procedural Dynastic Scandals (The "Black Sheep" Dilemma)
	if turn%52 == 30 && len(w.ActiveScandals) == 0 {
		for _, mID := range fam.MemberIDs {
			if mID == player.ID {
				continue
			}
			m := w.People[mID]
			if m != nil && m.IsAlive && m.Age >= 18 && (m.HasTrait(person.TraitScandalProne) || m.Attributes.Discipline < 40) && prng.Chance(0.40) {
				scandalID := fmt.Sprintf("scandal_%d_%s", turn, m.ID)
				scandals := []struct {
					scType   string
					details  string
					bribe    int64
					prestige int
					trust    int
				}{
					{
						scType:   "Acidente em Carro de Luxo & Fuga de Local",
						details:  fmt.Sprintf("%s se envolveu em grave colisão com supercarro esportivo e tentou fugir da cena.", m.FullName()),
						bribe:    8000000,
						prestige: 15,
						trust:    12,
					},
					{
						scType:   "Investigação de Uso de Informação Privilegiada",
						details:  fmt.Sprintf("%s comprou ações na véspera de divulgação confidencial de balanço e foi autuado.", m.FullName()),
						bribe:    15000000,
						prestige: 20,
						trust:    18,
					},
					{
						scType:   "Dívida Milionária em Cassino Clandestino de Alto Luxo",
						details:  fmt.Sprintf("%s acumulou dívidas com credores duvidosos que ameaçam vazar áudios comprometedoras.", m.FullName()),
						bribe:    12000000,
						prestige: 10,
						trust:    10,
					},
				}
				scChoice := scandals[prng.Intn(len(scandals))]
				sc := family.DynastyScandal{
					ID:              scandalID,
					HeirPersonID:    m.ID,
					HeirName:        m.FullName(),
					ScandalType:     scChoice.scType,
					Details:         scChoice.details,
					BribeCoverCost:  scChoice.bribe,
					PrestigePenalty: scChoice.prestige,
					TrustPenalty:    scChoice.trust,
					ExpiryWeeks:     6,
					IsActive:        true,
				}
				w.ActiveScandals = append(w.ActiveScandals, sc)
				break
			}
		}
	}
}

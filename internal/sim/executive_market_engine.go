package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"sort"
)

const executiveMarketTarget = 12

// InitializeExecutiveMarket seeds persistent candidates. Candidates are real
// people who age, remember negotiations and may be hired by rivals.
func InitializeExecutiveMarket(w *domain.World, cal *calendar.Date, content *data.ContentBundle, prng *rng.PRNG) {
	if w.ExecutiveMarket == nil {
		w.ExecutiveMarket = make([]string, 0)
	}
	clean := make([]string, 0, len(w.ExecutiveMarket))
	for _, id := range w.ExecutiveMarket {
		if candidate := w.People[id]; candidate != nil && candidate.IsAlive && candidate.EmployerCorpID == "" {
			clean = append(clean, id)
		}
	}
	w.ExecutiveMarket = clean
	roles := []person.Role{person.RoleCFO, person.RoleCOO, person.RoleCTO, person.RoleCRO, person.RoleCIO, person.RoleCLO}
	countryIDs := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		countryIDs = append(countryIDs, id)
	}
	sort.Strings(countryIDs)
	for len(w.ExecutiveMarket) < executiveMarketTarget && len(countryIDs) > 0 {
		serial := len(w.People) + len(w.ExecutiveMarket) + 1
		countryID := countryIDs[prng.Intn(len(countryIDs))]
		country := w.Countries[countryID]
		names := content.CultureNames[country.Culture]
		first, last, gender := "Alex", "Morgan", "Nonbinary"
		if prng.Chance(0.5) && len(names.FirstNamesFemale) > 0 {
			first, gender = names.FirstNamesFemale[prng.Intn(len(names.FirstNamesFemale))], "Female"
		} else if len(names.FirstNamesMale) > 0 {
			first, gender = names.FirstNamesMale[prng.Intn(len(names.FirstNamesMale))], "Male"
		}
		if len(names.Surnames) > 0 {
			last = names.Surnames[prng.Intn(len(names.Surnames))]
		}
		role := roles[len(w.ExecutiveMarket)%len(roles)]
		age := prng.IntRange(34, 58)
		id := fmt.Sprintf("exec_market_%d_%d", cal.TotalWeeks, serial)
		candidate := &person.Person{
			ID: id, FirstName: first, LastName: last, Gender: gender, CountryID: countryID,
			BirthYear: cal.Year - age, Age: age, Wealth: int64(prng.IntRange(2, 18)) * 1_000_000,
			Health: prng.IntRange(76, 98), Energy: prng.IntRange(70, 98), PublicTrust: prng.IntRange(45, 82),
			Role: person.RoleUnemployed, PositionTitle: fmt.Sprintf("Candidato(a) a %s", role), IsAlive: true,
			Traits:     []person.Trait{[]person.Trait{person.TraitVisionary, person.TraitConservative, person.TraitAggressive, person.TraitDiplomatic, person.TraitTechnocrat}[prng.Intn(5)]},
			Attributes: person.AttributeSet{Intelligence: prng.IntRange(68, 98), Charisma: prng.IntRange(55, 94), Ambition: prng.IntRange(65, 98), Discipline: prng.IntRange(62, 96), Creativity: prng.IntRange(55, 96), Leadership: prng.IntRange(62, 97), Negotiation: prng.IntRange(58, 96), Finance: prng.IntRange(55, 98), Administration: prng.IntRange(58, 97), Technology: prng.IntRange(50, 98), Politics: prng.IntRange(45, 92), Network: prng.IntRange(55, 96)},
			Biography:  "Executivo(a) internacional disponível para um novo mandato de liderança.",
			Contract:   &person.EmploymentContract{Role: role, AnnualSalary: int64(prng.IntRange(2, 8)) * 1_000_000, TargetBonusPct: 0.25, RemainingWeeks: 208, Morale: 70, PerformanceRating: 70},
		}
		w.People[id] = candidate
		w.ExecutiveMarket = append(w.ExecutiveMarket, id)
	}
}

// TickExecutiveMarket applies role-specific execution and autonomous mobility.
func TickExecutiveMarket(w *domain.World, cal *calendar.Date, content *data.ContentBundle, prng *rng.PRNG, isMonthEnd bool) {
	InitializeExecutiveMarket(w, cal, content, prng)
	if !isMonthEnd {
		return
	}
	for _, personID := range sortedPeopleIDs(w) {
		exec := w.People[personID]
		if exec == nil || !exec.IsAlive || exec.Contract == nil || exec.Contract.CorpID == "" {
			continue
		}
		corp := w.Corporations[exec.Contract.CorpID]
		if corp == nil || corp.IsBankrupt {
			continue
		}
		exec.Contract.RemainingWeeks -= 4
		exec.Contract.PerformanceRating = executivePerformance(exec, exec.Contract.Role)
		applyExecutiveCapacity(w, corp, exec, prng)
		if exec.Attributes.Ambition > 85 && exec.Contract.Role != person.RoleCEO {
			exec.Contract.Morale--
		}
		if exec.Contract.RemainingWeeks <= 0 {
			if exec.Contract.Morale >= 45 {
				exec.Contract.RemainingWeeks = 156
				exec.Contract.AnnualSalary = int64(float64(exec.Contract.AnnualSalary) * 1.05)
				exec.Salary = exec.Contract.AnnualSalary
			} else {
				exec.Contract.RemainingWeeks = 0
				exec.Contract.Morale -= 5
			}
		}
		if exec.Contract.Morale < 0 {
			exec.Contract.Morale = 0
		}
		if exec.Contract.Morale < 20 && prng.Chance(0.18) {
			oldCorpID := exec.EmployerCorpID
			clearExecutiveSeat(corp, exec.ID)
			exec.EmployerCorpID = ""
			exec.Role = person.RoleUnemployed
			exec.Contract.CorpID = ""
			exec.PositionTitle = fmt.Sprintf("Ex-%s disponível no mercado", exec.Contract.Role)
			w.ExecutiveMarket = append(w.ExecutiveMarket, exec.ID)
			if oldCorpID == w.PlayerCorpID {
				w.Archive.AddNews(cal.String(), "Mercado Executivo", fmt.Sprintf("%s Renuncia à Diretoria", exec.FullName()), "Desalinhamento contratual e ambição pessoal provocaram uma saída inesperada.", "Executive Search Daily")
			}
		}
	}

	// Rivals compete for scarce talent instead of leaving candidates reserved.
	if len(w.ExecutiveMarket) > 0 && prng.Chance(0.22) {
		candidateID := w.ExecutiveMarket[prng.Intn(len(w.ExecutiveMarket))]
		candidate := w.People[candidateID]
		corpIDs := sortedCorpIDs(w)
		if candidate != nil && len(corpIDs) > 1 {
			target := w.Corporations[corpIDs[prng.Intn(len(corpIDs))]]
			if target != nil && target.ID != w.PlayerCorpID && !target.IsBankrupt {
				role := candidate.Contract.Role
				assignExecutiveSeat(target, candidate, role)
				candidate.EmployerCorpID = target.ID
				candidate.Role = role
				candidate.Salary = candidate.Contract.AnnualSalary
				candidate.Contract.CorpID = target.ID
				w.ExecutiveMarket = removeString(w.ExecutiveMarket, candidateID)
			}
		}
	}
	InitializeExecutiveMarket(w, cal, content, prng)
}

func executivePerformance(exec *person.Person, role person.Role) int {
	score := exec.Attributes.Leadership + exec.Attributes.Discipline
	switch role {
	case person.RoleCFO:
		score += exec.Attributes.Finance * 2
	case person.RoleCOO:
		score += exec.Attributes.Administration * 2
	case person.RoleCTO, person.RoleCRO:
		score += exec.Attributes.Technology + exec.Attributes.Creativity
	case person.RoleCIO, person.RoleCSO:
		score += exec.Attributes.Intelligence + exec.Attributes.Network
	default:
		score += exec.Attributes.Negotiation + exec.Attributes.Charisma
	}
	return score / 4
}

func applyExecutiveCapacity(w *domain.World, corp *corporation.Corporation, exec *person.Person, prng *rng.PRNG) {
	performance := exec.Contract.PerformanceRating
	switch exec.Contract.Role {
	case person.RoleCFO:
		runRate := corp.QuarterNetIncome
		accuracy := float64(performance) / 100
		corp.ExpectedQuarterlyIncome = int64(float64(corp.ExpectedQuarterlyIncome)*(1-accuracy*0.25) + float64(runRate)*accuracy*0.25)
	case person.RoleCOO:
		for i := range w.SupplyContracts {
			contract := &w.SupplyContracts[i]
			if contract.BuyerCorpID == corp.ID {
				contract.Reliability = clampFloat(contract.Reliability+float64(performance-60)/10000, 0, 0.995)
			}
		}
	case person.RoleCTO, person.RoleCRO:
		if performance >= 82 && len(corp.ActiveRDProjects) > 0 && prng.Chance(float64(performance-70)/100) {
			corp.ActiveRDProjects[0].RemainingWeeks--
		}
	case person.RoleCIO, person.RoleCSO:
		if performance >= 75 && corp.CounterIntelRating < 100 {
			corp.CounterIntelRating++
		}
	}
}

func assignExecutiveSeat(corp *corporation.Corporation, exec *person.Person, role person.Role) {
	switch role {
	case person.RoleCFO:
		corp.CFO_ID = exec.ID
	case person.RoleCOO:
		corp.COO_ID = exec.ID
	case person.RoleCTO, person.RoleCRO:
		corp.CTO_ID = exec.ID
	}
}

func clearExecutiveSeat(corp *corporation.Corporation, personID string) {
	if corp.CFO_ID == personID {
		corp.CFO_ID = ""
	}
	if corp.COO_ID == personID {
		corp.COO_ID = ""
	}
	if corp.CTO_ID == personID {
		corp.CTO_ID = ""
	}
}

func removeString(values []string, target string) []string {
	result := values[:0]
	for _, value := range values {
		if value != target {
			result = append(result, value)
		}
	}
	return result
}

package person

import "fmt"

// AttributeSet models the 12 core competencies (0 to 100).
type AttributeSet struct {
	Intelligence   int `json:"intelligence"`
	Charisma       int `json:"charisma"`
	Ambition       int `json:"ambition"`
	Discipline     int `json:"discipline"`
	Creativity     int `json:"creativity"`
	Leadership     int `json:"leadership"`
	Negotiation    int `json:"negotiation"`
	Finance        int `json:"finance"`
	Administration int `json:"administration"`
	Technology     int `json:"technology"`
	Politics       int `json:"politics"`
	Network        int `json:"network"`
}

// Clamp keeps attributes within the valid [0, 100] range.
func (a *AttributeSet) Clamp() {
	clamp := func(v *int) {
		if *v < 0 {
			*v = 0
		} else if *v > 100 {
			*v = 100
		}
	}
	clamp(&a.Intelligence)
	clamp(&a.Charisma)
	clamp(&a.Ambition)
	clamp(&a.Discipline)
	clamp(&a.Creativity)
	clamp(&a.Leadership)
	clamp(&a.Negotiation)
	clamp(&a.Finance)
	clamp(&a.Administration)
	clamp(&a.Technology)
	clamp(&a.Politics)
	clamp(&a.Network)
}

// OverallScore computes weighted average capability.
func (a AttributeSet) OverallScore() int {
	sum := a.Intelligence + a.Charisma + a.Ambition + a.Discipline +
		a.Creativity + a.Leadership + a.Negotiation + a.Finance +
		a.Administration + a.Technology + a.Politics + a.Network
	return sum / 12
}

// Trait defines a personality characteristic.
type Trait string

const (
	TraitVisionary    Trait = "Visionary"
	TraitConservative Trait = "Conservative"
	TraitAggressive   Trait = "Aggressive"
	TraitCautious     Trait = "Cautious"
	TraitParanoid     Trait = "Paranoid"
	TraitIdealistic   Trait = "Idealistic"
	TraitOpportunist  Trait = "Opportunist"
	TraitTechnocrat   Trait = "Technocrat"
	TraitLoyal        Trait = "Loyal"
	TraitVengeful     Trait = "Vengeful"
	TraitWorkaholic   Trait = "Workaholic"
	TraitDiplomatic   Trait = "Diplomatic"
	TraitRuthless     Trait = "Ruthless"
	TraitScandalProne Trait = "ScandalProne"
	TraitCharismatic  Trait = "Charismatic"
	TraitProdigy      Trait = "Prodigy"
)

// Role defines an individual's primary professional position.
type Role string

const (
	RoleFounder       Role = "Fundador"
	RoleCEO           Role = "Diretor-Presidente (CEO)"
	RoleCOO           Role = "Diretor de Operações (COO)"
	RoleCFO           Role = "Diretor Financeiro (CFO)"
	RoleCTO           Role = "Diretor de Tecnologia (CTO)"
	RoleCRO           Role = "Diretor de P&D (CRO)"
	RoleCSO           Role = "Diretor de Segurança (CSO)"
	RoleCIO           Role = "Diretor de Inteligência (CIO)"
	RoleCLO           Role = "Diretor Jurídico (CLO)"
	RoleBoardDirector Role = "Membro do Conselho"
	RoleMinister      Role = "Ministro de Estado"
	RolePrimeMinister Role = "Chefe de Governo"
	RolePolitician    Role = "Membro do Parlamento"
	RoleBanker        Role = "Banqueiro de Investimento"
	RoleJournalist    Role = "Jornalista Investigativo"
	RoleEngineer      Role = "Engenheiro-Chefe"
	RoleHeir          Role = "Herdeiro Dinástico"
	RoleRetired       Role = "Patriarca/Matriarca Aposentado"
	RoleUnemployed    Role = "Operador Independente"
)

// Person represents a persistent individual in the simulation.
type Person struct {
	ID             string       `json:"id"`
	FirstName      string       `json:"first_name"`
	LastName       string       `json:"last_name"`
	Gender         string       `json:"gender"`
	BirthYear      int          `json:"birth_year"`
	Age            int          `json:"age"`
	CountryID      string       `json:"country_id"`
	FamilyID       string       `json:"family_id"`
	SpouseID       string       `json:"spouse_id,omitempty"`
	FatherID       string       `json:"father_id,omitempty"`
	MotherID       string       `json:"mother_id,omitempty"`
	ChildrenIDs    []string     `json:"children_ids"`
	Wealth         int64        `json:"wealth"`
	Salary         int64        `json:"salary"`
	Health         int          `json:"health"`       // 0 - 100
	Energy         int          `json:"energy"`       // 0 - 100
	PublicTrust    int          `json:"public_trust"` // 0 - 100
	Role           Role         `json:"role"`
	EmployerCorpID string       `json:"employer_corp_id,omitempty"`
	PositionTitle  string       `json:"position_title"`
	IsAlive        bool         `json:"is_alive"`
	DeathYear      int          `json:"death_year,omitempty"`
	DeathCause     string       `json:"death_cause,omitempty"`
	Traits         []Trait      `json:"traits"`
	Attributes     AttributeSet `json:"attributes"`
	Biography      string       `json:"biography"`
	Secrets        []string     `json:"secrets"`
}

// FullName returns the combined first and last name.
func (p Person) FullName() string {
	if p.LastName == "" {
		return p.FirstName
	}
	if p.FirstName == "" {
		return p.LastName
	}
	return fmt.Sprintf("%s %s", p.FirstName, p.LastName)
}

// HasTrait checks if person holds a specific trait.
func (p Person) HasTrait(t Trait) bool {
	for _, trait := range p.Traits {
		if trait == t {
			return true
		}
	}
	return false
}

// AddChild attaches a child ID.
func (p *Person) AddChild(childID string) {
	for _, id := range p.ChildrenIDs {
		if id == childID {
			return
		}
	}
	p.ChildrenIDs = append(p.ChildrenIDs, childID)
}

package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"sort"
)

// ProcessNPCGoalsAndInitiatives simulates independent goals, memories, and actions of world characters.
func ProcessNPCGoalsAndInitiatives(w *domain.World, cal *calendar.Date, prng *rng.PRNG, content *data.ContentBundle) {
	peopleIDs := make([]string, 0, len(w.People))
	for k := range w.People {
		peopleIDs = append(peopleIDs, k)
	}
	sort.Strings(peopleIDs)

	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()

	for _, pID := range peopleIDs {
		p := w.People[pID]
		if p == nil || !p.IsAlive || p.ID == w.PlayerPersonID {
			continue
		}

		// 1. Assign Initial Goal if unassigned
		if p.Goal.Type == "" {
			switch p.Role {
			case person.RoleCEO:
				if prng.Chance(0.50) {
					p.Goal = person.PersonalGoal{
						Type:        person.GoalExpandCorp,
						Description: "Consolidar hegemonia setorial e expandir participação de mercado global.",
						Urgency:     prng.IntRange(6, 9),
					}
				} else {
					p.Goal = person.PersonalGoal{
						Type:        person.GoalOustRival,
						Description: "Enfraquecer e superar concorrentes diretos por meio de guerra de preços e M&A.",
						Urgency:     prng.IntRange(7, 10),
					}
				}
			case person.RoleCFO:
				p.Goal = person.PersonalGoal{
					Type:        person.GoalBecomeCEO,
					Description: "Conquistar a confiança do Conselho de Administração para ascender ao cargo de CEO.",
					Urgency:     prng.IntRange(6, 9),
				}
			case person.RoleCTO, person.RoleCRO, person.RoleEngineer:
				p.Goal = person.PersonalGoal{
					Type:        person.GoalDevelopTech,
					Description: "Desenvolver uma tecnologia patenteada revolucionária de impacto global.",
					Urgency:     prng.IntRange(5, 8),
				}
			case person.RoleMinister, person.RolePrimeMinister, person.RolePolitician:
				p.Goal = person.PersonalGoal{
					Type:        person.GoalPoliticalPower,
					Description: "Aumentar influência na bancada parlamentar e formular nova legislação nacional.",
					Urgency:     prng.IntRange(7, 10),
				}
			case person.RoleHeir:
				if p.Attributes.Ambition > 80 {
					p.Goal = person.PersonalGoal{
						Type:        person.GoalBecomeCEO,
						Description: "Demonstrar competência executiva e assumir o comando supremo da dinastia.",
						Urgency:     8,
					}
				} else {
					p.Goal = person.PersonalGoal{
						Type:        person.GoalIndependence,
						Description: "Fundar próprio empreendimento independente com recursos do fundo familiar.",
						Urgency:     6,
					}
				}
			case person.RoleBoardDirector:
				p.Goal = person.PersonalGoal{
					Type:        person.GoalWealth,
					Description: "Maximizar retorno sobre dividendos e valorização do patrimônio acionário.",
					Urgency:     7,
				}
			default:
				p.Goal = person.PersonalGoal{
					Type:        person.GoalWealth,
					Description: "Multiplicar o patrimônio pessoal e garantir segurança financeira.",
					Urgency:     5,
				}
			}
		}

		// 2. Advance Goal Progress & Trigger Autonomous Behaviors
		p.Goal.ProgressPct += prng.Float64Range(0.5, 2.5)

		// A. Subordinate CFO pursuing CEO seat
		if p.Goal.Type == person.GoalBecomeCEO && p.EmployerCorpID == w.PlayerCorpID && playerCorp != nil {
			// If progress high and loyalty low, they court board members
			if p.Goal.ProgressPct > 50.0 && prng.Chance(0.15) {
				for i := range playerCorp.Board {
					member := &playerCorp.Board[i]
					if !member.IsPlayer && member.Approval > 20 {
						// Subtle sway
						if prng.Chance(0.30) {
							member.Approval -= prng.IntRange(1, 3)
						}
					}
				}
			}
		}

		// B. Fired / Resentful Executive with Revenge Goal
		hasRevenge := false
		for _, mem := range p.Memories {
			if mem.Type == person.MemoryFired || mem.Type == person.MemoryHumiliated || mem.Type == person.MemoryBetrayed {
				hasRevenge = true
				break
			}
		}
		if hasRevenge && p.Goal.Type != person.GoalRevenge && prng.Chance(0.40) {
			p.Goal = person.PersonalGoal{
				Type:        person.GoalRevenge,
				TargetID:    w.PlayerPersonID,
				TargetName:  "Protagonista",
				Description: "Prejudicar a reputação e as operações do império que o demitiu.",
				Urgency:     9,
			}
		}

		// If pursuing revenge against player and working for a rival, occasionally boost rival division quality or leak intel
		if p.Goal.Type == person.GoalRevenge && p.EmployerCorpID != "" && p.EmployerCorpID != w.PlayerCorpID {
			if rivalCorp, ok := w.Corporations[p.EmployerCorpID]; ok && !rivalCorp.IsBankrupt {
				if prng.Chance(0.08) {
					for i := range rivalCorp.Divisions {
						rivalCorp.Divisions[i].TechAdvantage += 1.0
						if rivalCorp.Divisions[i].TechAdvantage > 100 {
							rivalCorp.Divisions[i].TechAdvantage = 100
						}
					}
				}
			}
		}

		// C. Politician seeking power
		if p.Goal.Type == person.GoalPoliticalPower && player != nil {
			rel := w.RelGraph.GetRelationship(p.ID, player.ID)
			if rel != nil && rel.Trust > 40 && prng.Chance(0.10) {
				// Politician provides government access bonus
				if playerCorp != nil && playerCorp.GovAccess < 95 {
					playerCorp.GovAccess += 1
				}
			}
		}

		// D. Shareholder family or executive selling shares if disloyal or opportunistic
		if playerCorp != nil && playerCorp.CapTable != nil && playerCorp.CapTable[p.ID] > 0 {
			rel := w.RelGraph.GetRelationship(p.ID, w.PlayerPersonID)
			isDisloyal := (rel != nil && rel.Trust < 30) || p.HasTrait(person.TraitVengeful) || p.HasTrait(person.TraitOpportunist)
			if isDisloyal && prng.Chance(0.04) && playerCorp.IsPubliclyTraded {
				sharesOwned := playerCorp.CapTable[p.ID]
				sharesToLiquidate := sharesOwned / 3
				if sharesToLiquidate > 0 {
					_ = playerCorp.TransferShares(p.ID, "Public Float", sharesToLiquidate)
					p.Wealth += int64(float64(sharesToLiquidate) * playerCorp.SharePrice)
					w.Archive.AddNews(cal.String(), "Sociedade & Família",
						fmt.Sprintf("%s Vende Participação Societária em %s", p.FullName(), playerCorp.Name),
						"A alienação de bloco de ações no mercado sinaliza divergências internas no grupo controlador.", "Gazeta de Negócios")
				}
			}
		}

		// E. Goal Completion Milestone
		if p.Goal.ProgressPct >= 100.0 && !p.Goal.IsCompleted {
			p.Goal.IsCompleted = true
			p.Wealth += int64(float64(p.Salary) * 1.5)
			p.PublicTrust += 5
			if p.PublicTrust > 100 {
				p.PublicTrust = 100
			}
		}
	}
}

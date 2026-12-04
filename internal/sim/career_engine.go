package sim

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"hegemon/internal/domain/person"
)

// VacateCEOSpot removes the player from the CEO seat of a corporation and
// appoints a credible successor from the executive team or board. The player
// keeps their shares and board seat, but loses salary and executive authority.
func VacateCEOSpot(w *domain.World, cal *calendar.Date, corpID, reason string) *person.Person {
	if w == nil {
		return nil
	}
	corp := w.Corporations[corpID]
	player := w.GetPlayer()
	if corp == nil || player == nil || corp.CEO_ID != player.ID {
		return nil
	}

	var successor *person.Person
	for _, execID := range []string{corp.COO_ID, corp.CFO_ID, corp.CTO_ID} {
		if exec := w.People[execID]; exec != nil && exec.IsAlive && exec.ID != player.ID {
			successor = exec
			break
		}
	}
	if successor == nil {
		bestApproval := -1
		for _, member := range corp.Board {
			if member.PersonID == player.ID || member.IsPlayer {
				continue
			}
			candidate := w.People[member.PersonID]
			if candidate != nil && candidate.IsAlive && candidate.ID != player.ID {
				if member.Approval > bestApproval {
					bestApproval = member.Approval
					successor = candidate
				}
			}
		}
	}
	if successor == nil {
		for _, candidateID := range w.ExecutiveMarket {
			candidate := w.People[candidateID]
			if candidate != nil && candidate.IsAlive && candidate.EmployerCorpID == "" {
				successor = candidate
				break
			}
		}
	}
	if successor == nil {
		id := fmt.Sprintf("person_interim_ceo_%s_%d", corp.ID, cal.TotalWeeks)
		successor = &person.Person{
			ID:             id,
			FirstName:      "CEO",
			LastName:       "Interino",
			Gender:         "Masculino",
			BirthYear:      cal.Year - 50,
			Age:            50,
			CountryID:      corp.CountryID,
			Wealth:         1_000_000,
			Salary:         300_000,
			Health:         90,
			Energy:         85,
			PublicTrust:    50,
			Role:           person.RoleCEO,
			EmployerCorpID: corp.ID,
			PositionTitle:  "Diretor-Presidente (CEO)",
			IsAlive:        true,
			Biography:      "Executivo de transição nomeado pelo conselho.",
		}
		w.People[id] = successor
	}

	corp.CEO_ID = ""
	if successor != nil {
		corp.CEO_ID = successor.ID
		successor.Role = person.RoleCEO
		successor.EmployerCorpID = corp.ID
		successor.PositionTitle = "Diretor-Presidente (CEO)"
		if successor.Contract == nil {
			successor.Contract = &person.EmploymentContract{CorpID: corp.ID, AnnualSalary: successor.Salary, RemainingWeeks: 156, Morale: 70}
		}
	}

	player.Role = person.RoleBoardDirector
	player.EmployerCorpID = ""
	player.Salary = 0
	player.PositionTitle = "Acionista Controlador & Presidente do Conselho"
	player.AddMemory(person.MemoryFact{
		ID:            fmt.Sprintf("mem_resign_%s_%d", corp.ID, cal.TotalWeeks),
		Type:          person.MemoryBetrayed,
		Description:   fmt.Sprintf("Deixou o comando executivo de %s. Motivo: %s", corp.Name, reason),
		Year:          cal.Year,
		Week:          cal.Week,
		WithCorpID:    corp.ID,
		ImpactLoyalty: -5,
	})

	hasBoardSeat := false
	for i := range corp.Board {
		member := &corp.Board[i]
		if member.PersonID == player.ID || member.IsPlayer {
			member.IsPlayer = true
			member.SeatTitle = "Presidente do Conselho"
			hasBoardSeat = true
		}
		if successor != nil && member.PersonID == successor.ID {
			member.SeatTitle = "CEO & Conselheiro"
		}
	}
	if !hasBoardSeat {
		corp.Board = append(corp.Board, corporation.BoardMember{
			PersonID: player.ID, SeatTitle: "Presidente do Conselho", SharesOwned: corp.CapTable[player.ID],
			Loyalty: 100, Approval: 100, IsPlayer: true, Preference: corporation.DirectorPrefGrowth,
			Personality: "Founder", RepresentingID: player.ID,
		})
	}

	if cal != nil && w.Archive != nil {
		successorName := "um CEO interino"
		if successor != nil {
			successorName = successor.FullName()
		}
		w.Archive.AddNews(cal.String(), "Governança",
			fmt.Sprintf("Troca de Comando em %s", corp.Name),
			fmt.Sprintf("%s deixa o cargo executivo; %s assume a operação.", player.FullName(), successorName), "Corporate Governance Review")
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Renúncia ao Cargo de CEO",
			fmt.Sprintf("%s deixou a presidência executiva de %s. Motivo: %s.", player.FullName(), corp.Name, reason), "Carreira")
	}
	return successor
}

// InstallPlayerAsCEO moves the protagonist into the CEO seat and makes the
// target company the primary operating vehicle. The player must not already
// run another company.
func InstallPlayerAsCEO(w *domain.World, cal *calendar.Date, targetID string, salary int64, reason string) error {
	if w == nil {
		return fmt.Errorf("mundo indisponível")
	}
	player := w.GetPlayer()
	target := w.Corporations[targetID]
	if player == nil || target == nil || target.IsBankrupt {
		return fmt.Errorf("empresa-alvo indisponível")
	}
	if w.PlayerCorpID != "" {
		if current := w.Corporations[w.PlayerCorpID]; current != nil && current.CEO_ID == player.ID {
			return fmt.Errorf("renuncie ao cargo de CEO atual antes de assumir outra empresa")
		}
	}
	if target.CEO_ID == player.ID {
		return fmt.Errorf("você já é o CEO de %s", target.Name)
	}

	previousCEO := w.People[target.CEO_ID]
	if previousCEO != nil && previousCEO.ID != player.ID {
		previousCEO.Role = person.RoleBoardDirector
		previousCEO.PositionTitle = "Conselheiro"
		previousCEO.EmployerCorpID = target.ID
		for i := range target.Board {
			if target.Board[i].PersonID == previousCEO.ID {
				target.Board[i].SeatTitle = "Conselheiro"
			}
		}
	}
	target.CEO_ID = player.ID
	hasSeat := false
	for i := range target.Board {
		member := &target.Board[i]
		if member.PersonID == player.ID || member.IsPlayer {
			member.IsPlayer = true
			member.PersonID = player.ID
			member.SeatTitle = "CEO & Presidente do Conselho"
			member.Approval = 100
			member.Loyalty = 100
			hasSeat = true
		}
	}
	if !hasSeat {
		target.Board = append(target.Board, corporation.BoardMember{
			PersonID: player.ID, SeatTitle: "CEO & Presidente do Conselho", SharesOwned: target.CapTable[player.ID],
			Loyalty: 100, Approval: 100, IsPlayer: true, Preference: corporation.DirectorPrefGrowth,
			Personality: "Founder", RepresentingID: player.ID,
		})
	}

	w.PlayerCorpID = target.ID
	player.EmployerCorpID = target.ID
	player.Role = person.RoleCEO
	player.PositionTitle = "CEO & Presidente do Conselho"
	if salary <= 0 {
		salary = 500_000
		if target.Valuation > 0 {
			salary = target.Valuation / 2000
			if salary < 500_000 {
				salary = 500_000
			}
			if salary > 5_000_000 {
				salary = 5_000_000
			}
		}
	}
	player.Salary = salary
	// Initialize the new company's intelligence agency lazily.
	_ = w.GetPlayerIntel()

	if cal != nil && w.Archive != nil {
		w.Archive.AddNews(cal.String(), "Governança",
			fmt.Sprintf("%s Assume o Comando de %s", player.FullName(), target.Name),
			fmt.Sprintf("O conselho confirmou a nomeação. Motivo: %s.", reason), "Executive Wire")
		w.Archive.AddChronicle(cal.Year, cal.Week, cal.String(), "Novo Cargo Executivo",
			fmt.Sprintf("%s assumiu a presidência executiva de %s.", player.FullName(), target.Name), "Carreira")
	}
	return nil
}

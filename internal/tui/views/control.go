package views

import (
	"fmt"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
)

// ControlInfo summarizes the player's combined personal and corporate stake in
// a company, plus the board seat and subsidiary status.
type ControlInfo struct {
	PersonalPct  float64
	CorpPct      float64
	TotalPct     float64
	Status       string
	HasSeat      bool
	SeatTitle    string
	IsSubsidiary bool
}

// InspectControl computes the control picture for the player in target.
func InspectControl(w *domain.World, target *corporation.Corporation) ControlInfo {
	info := ControlInfo{Status: "Sem participação"}
	if w == nil || target == nil {
		return info
	}
	player := w.GetPlayer()
	playerCorp := w.GetPlayerCorp()
	if player != nil {
		info.PersonalPct = target.GetOwnershipPercentage(player.ID)
	}
	if playerCorp != nil {
		info.CorpPct = target.GetOwnershipPercentage(playerCorp.ID)
	}
	info.TotalPct = info.PersonalPct + info.CorpPct
	if playerCorp != nil && target.ParentCorpID == playerCorp.ID {
		info.IsSubsidiary = true
	}

	for _, member := range target.Board {
		if player != nil && (member.PersonID == player.ID || member.RepresentingID == player.ID) {
			info.HasSeat = true
			info.SeatTitle = member.SeatTitle
			break
		}
		if playerCorp != nil && member.RepresentingID == playerCorp.ID {
			info.HasSeat = true
			info.SeatTitle = member.SeatTitle
			break
		}
	}

	switch {
	case info.TotalPct >= 50:
		info.Status = "Controle majoritário"
	case info.TotalPct >= 10:
		info.Status = "Assento no conselho"
	case info.TotalPct >= 5:
		info.Status = "Acionista relevante"
	case info.TotalPct > 0:
		info.Status = "Minoritário"
	}
	return info
}

// ControlLine renders a compact one-line status for tables and feedback.
func (c ControlInfo) ControlLine() string {
	if c.TotalPct <= 0 {
		return c.Status
	}
	line := fmt.Sprintf("%.1f%% · %s", c.TotalPct, c.Status)
	if c.HasSeat && c.SeatTitle != "" {
		line += " · " + c.SeatTitle
	}
	if c.IsSubsidiary {
		line += " · subsidiária"
	}
	return line
}

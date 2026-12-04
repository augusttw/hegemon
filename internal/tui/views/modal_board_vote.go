package views

import (
	"fmt"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
)

// RenderModalBoardVote renders the board resolution result.
func RenderModalBoardVote(w *domain.World, prop *corporation.BoardProposal, corp *corporation.Corporation, width int) string {
	if width <= 0 {
		width = 100
	}
	result := StyleGreen.Bold(true).Render("APROVADA")
	if !prop.Passed {
		result = StyleRed.Bold(true).Render("REJEITADA")
	}
	body := []string{
		fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(string(prop.Type)), result),
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("custo"), FormatMoney(prop.Cost), StyleFaint.Render("votação a favor"), StyleGold.Render(fmt.Sprintf("%.1f%%", prop.TotalWeightFor))),
		Bar(prop.TotalWeightFor, 24, ""),
		"",
		StyleGold.Bold(true).Render("VOTOS INDIVIDUAIS"),
	}
	if corp != nil {
		for i, member := range corp.Board {
			decision := prop.DirectorDecisions[member.PersonID]
			vote := StyleGreen.Render("a favor")
			if decision == "CONTRA" {
				vote = StyleRed.Render("contra")
			}
			name := member.PersonID
			if member.IsPlayer {
				name = "Protagonista"
			} else if p, ok := w.People[member.PersonID]; ok && p != nil {
				name = p.FullName()
			}
			reason := prop.DirectorReasons[member.PersonID]
			if reason == "" {
				reason = member.LastVoteRationale
			}
			body = append(body,
				fmt.Sprintf("[%d] %s  %s  %s", i+1, StyleText.Render(Truncate(name, 22)), StyleMuted.Render(Truncate(member.SeatTitle, 20)), vote),
				"    "+StyleMuted.Render(Truncate(reason, width-10)),
			)
		}
	}
	body = append(body, "", StyleMuted.Render("Enter/Esc homologar e voltar ao terminal"))
	return Modal("CONSELHO DE ADMINISTRAÇÃO  ·  VOTAÇÃO", width, body...)
}

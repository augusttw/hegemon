package views

import (
	"fmt"

	"hegemon/internal/calendar"
	"hegemon/internal/domain"
)

// RenderModalVictory renders the hegemonic victory screen.
func RenderModalVictory(w *domain.World, cal calendar.Date, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()
	pName, cName, fSurname := "Desconhecido", "Desconhecida", "Dinastia"
	if player != nil {
		pName = player.FullName()
	}
	if corp != nil {
		cName = corp.Name
	}
	if fam != nil {
		fSurname = fam.Surname
	}
	status := w.HegemonStatus

	body := []string{
		StyleGold.Bold(true).Render("★  HEGEMONIA GLOBAL CONSOLIDADA  ★"),
		"",
		fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(pName), StyleGold.Render(cName), StyleMuted.Render("Casa "+fSurname)),
		fmt.Sprintf("%s %s  %s %d  %s %s", StyleFaint.Render("data"), cal.String(), StyleFaint.Render("score"), status.PowerScore, StyleFaint.Render("tier"), status.CurrentTier.Title()),
		"",
		StyleGold.Bold(true).Render("MARCOS CONQUISTADOS"),
	}
	if len(status.AchievedVictories) == 0 {
		body = append(body, "  "+StyleMuted.Render("Progresso em curso rumo à dominação total."))
	}
	for _, victory := range status.AchievedVictories {
		body = append(body, "  ✓ "+StyleGreen.Render(string(victory)))
	}
	if status.VictoryReason != "" {
		body = append(body, "", StyleFaint.Render("MOTIVO DO TRIUNFO"), StyleMuted.Render(Truncate(status.VictoryReason, width-10)))
	}
	body = append(body, "", StyleMuted.Render("Enter/Esc continuar no modo sandbox   Q sair"))
	return Modal("TRIUNFO HISTÓRICO", width, body...)
}

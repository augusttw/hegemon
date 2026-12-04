package views

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalVictory renders the triumphal Hegemonic Victory screen.
func RenderModalVictory(w *domain.World, cal calendar.Date, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()

	pName := "Desconhecido"
	if player != nil {
		pName = player.FullName()
	}
	cName := "Desconhecida"
	if corp != nil {
		cName = corp.Name
	}
	fSurname := "Dinastia"
	if fam != nil {
		fSurname = fam.Surname
	}

	status := w.HegemonStatus

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s  ║\n", titleStyle.Render("★ ★ ★  H E G E M O N I A   G L O B A L   C O N S O L I D A D A  ★ ★ ★")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  PROTAGONISTA: %-25s  CORPORAÇÃO: %-24s  CASA: %-15s ║\n",
		cyanStyle.Render(pName), goldStyle.Render(cName), purpleStyle.Render(fSurname)))
	b.WriteString(fmt.Sprintf("║  DATA HISTÓRICA: %-23s  SCORE TOTAL: %-23d  RANK: %-15s ║\n",
		goldStyle.Render(cal.String()), status.PowerScore, greenStyle.Render(status.CurrentTier.Title())))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  MARCOS DE VITÓRIA HEGEMÔNICA CONQUISTADOS:                                                  ║\n")
	if len(status.AchievedVictories) == 0 {
		b.WriteString(fmt.Sprintf("║  • %-89s ║\n", goldStyle.Render("Progresso em curso rumo à dominação total.")))
	} else {
		for _, v := range status.AchievedVictories {
			b.WriteString(fmt.Sprintf("║  ✓ %-89s ║\n", greenStyle.Render(fmt.Sprintf("[%s] %s", "TRIUNFO HISTÓRICO", string(v)))))
		}
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %s %-78s ║\n", goldStyle.Render("MOTIVO DO TRIUNFO:"), greenStyle.Render(status.VictoryReason)))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %s                                                               ║\n",
		cyanStyle.Render("[ENTER / ESC] Continuar no Modo Sandbox Infinito (Continuar Governando o Império)")))
	b.WriteString(fmt.Sprintf("║  %s                                                                            ║\n",
		grayStyle.Render("[Q] Sair do Jogo")))
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

package views

import (
	"fmt"
	"hegemon/internal/domain/corporation"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalBoardVote renders the formal Board of Directors voting assembly result.
func RenderModalBoardVote(prop *corporation.BoardProposal, corp *corporation.Corporation, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	statusBadge := greenStyle.Render("★ APROVADA PELO CONSELHO")
	if !prop.Passed {
		statusBadge = redStyle.Render("✕ REJEITADA PELO CONSELHO")
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-68s ║\n", titleStyle.Render("CONSELHO DE ADMINISTRAÇÃO"), goldStyle.Render("VOTAÇÃO DE RESOLUÇÃO ESTRATÉGICA")))
	b.WriteString(fmt.Sprintf("║  Proposta: %-42s  Resultado: %-30s ║\n",
		cyanStyle.Render(string(prop.Type)), statusBadge))
	b.WriteString(fmt.Sprintf("║  Custo Previsto: %-22s  Votação Ponderada: %s A FAVOR   ║\n",
		FormatMoney(prop.Cost), greenStyle.Render(fmt.Sprintf("%.1f%%", prop.TotalWeightFor))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Quorum / Shareholder Weight Progress Bar
	voteBar := RenderProgressBar(prop.TotalWeightFor, 100, 15, "#10B981", "#EF4444")
	b.WriteString(fmt.Sprintf("║  PLACAR SOCIETÁRIO: %s   (Exigido: >50.0%%)                         ║\n", voteBar))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	// Breakdown per director
	b.WriteString("║  " + cyanStyle.Render("VOTOS INDIVIDUAIS DOS MEMBROS DO CONSELHO:") + "                                                 ║\n")
	b.WriteString("║                                                                                              ║\n")

	if corp != nil {
		for i, m := range corp.Board {
			dec := prop.DirectorDecisions[m.PersonID]
			decRender := greenStyle.Render("[A FAVOR]")
			if dec == "CONTRA" {
				decRender = redStyle.Render("[CONTRA]")
			}

			reason := prop.DirectorReasons[m.PersonID]
			if reason == "" {
				reason = m.LastVoteRationale
			}

			pName := m.PersonID
			if m.IsPlayer {
				pName = "Protagonista (Você)"
			}

			b.WriteString(fmt.Sprintf("║  [%d] %-28s  Assento: %-22s  Voto: %-16s ║\n",
				i+1, goldStyle.Render(pName), grayStyle.Render(m.SeatTitle), decRender))
			b.WriteString(fmt.Sprintf("║      Diretriz: %-28s  Justificativa: %-40s ║\n",
				purpleStyle.Render(string(m.Preference)), grayStyle.Render(reason)))
			b.WriteString("║                                                                                              ║\n")
		}
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + cyanStyle.Render("[Enter] / [Esc] Homologar Resolução e Retornar ao Terminal Executivo") + "                     ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

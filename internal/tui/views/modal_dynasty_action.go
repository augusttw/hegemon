package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/family"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalDynastyAction renders matrimonial alliances, heir mentorship, and scandal resolutions.
func RenderModalDynastyAction(w *domain.World, mode int, selectedIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	fam := w.GetPlayerFamily()
	if fam == nil {
		return "Nenhuma dinastia ativa."
	}

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")

	switch mode {
	case 0: // Matrimonial Matchmaking
		b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname))), purpleStyle.Render("PACTO MATRIMONIAL & ALIANÇA DINÁSTICA")))
		b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
		if len(w.MarriageOffers) == 0 {
			b.WriteString("║  Nenhuma proposta matrimonial de prestígio pendente nesta semana.                            ║\n")
		} else {
			if selectedIdx < 0 {
				selectedIdx = 0
			} else if selectedIdx >= len(w.MarriageOffers) {
				selectedIdx = len(w.MarriageOffers) - 1
			}
			offer := w.MarriageOffers[selectedIdx]
			b.WriteString(fmt.Sprintf("║  CANDIDATO(A):    %-30s  CASA DE ORIGEM:   %-25s ║\n",
				cyanStyle.Render(offer.CandidateName), goldStyle.Render(offer.CandidateDynastyName)))
			b.WriteString(fmt.Sprintf("║  POSIÇÃO SOCIAL:  %-30s  DOTE FIDUCIÁRIO:  %-25s ║\n",
				offer.CandidatePosition, greenStyle.Render(FormatMoney(offer.DowryCash))))
			b.WriteString(fmt.Sprintf("║  AFINIDADE GOV:   %-30s  VALIDADE:         %-25s ║\n",
				goldStyle.Render(fmt.Sprintf("+%d Acesso Político", offer.PoliticalAffinityBonus)), fmt.Sprintf("%d semanas", offer.ExpiryWeeks)))
			b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
			b.WriteString(fmt.Sprintf("║  Síntese da Proposta: %-71s ║\n", grayStyle.Render(truncateText(offer.Description, 71))))
		}

	case 1: // Heir Mentorship Track
		tracks := []family.HeirMentorshipTrack{
			family.TrackFinanceWallStreet,
			family.TrackNeuralTech,
			family.TrackStatecraft,
			family.TrackBlackOps,
			family.TrackCorporateLaw,
		}
		if selectedIdx < 0 {
			selectedIdx = 0
		} else if selectedIdx >= len(tracks) {
			selectedIdx = len(tracks) - 1
		}
		b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname))), purpleStyle.Render("FORMAÇÃO AVANÇADA & MENTORIA DE HERDEIROS")))
		b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
		b.WriteString("║  SELECIONE A ÁREA DE ESPECIALIZAÇÃO VOCACIONAL DO SUCESSOR:                                  ║\n")
		for i, t := range tracks {
			cursor := "  "
			tStyle := cyanStyle
			if i == selectedIdx {
				cursor = "► "
				tStyle = goldStyle
			}
			b.WriteString(fmt.Sprintf("║ %s[%d] %-40s Duração: 24 sem  Investimento: $3M   ║\n",
				cursor, i+1, tStyle.Render(string(t))))
		}
		b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
		b.WriteString("║  A conclusão concede +20 em competências-chave, traços de prodígio e prestígio dinástico.   ║\n")

	case 2: // Dynasty Scandal Resolution
		b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname))), redStyle.Render("CRISE FAMILIAR & INCIDENTE DA OVELHA NEGRA")))
		b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
		if len(w.ActiveScandals) == 0 {
			b.WriteString("║  Nenhum escândalo ou incidente dinástico pendente de resolução no momento.                  ║\n")
		} else {
			sc := w.ActiveScandals[0]
			b.WriteString(fmt.Sprintf("║  MEMBRO ENVOLVIDO: %-28s  TIPO: %-37s ║\n",
				redStyle.Render(sc.HeirName), goldStyle.Render(sc.ScandalType)))
			b.WriteString(fmt.Sprintf("║  ACORDO SIGILOSO:  %-28s  DANO AO PRESTÍGIO: -%-31d ║\n",
				greenStyle.Render(FormatMoney(sc.BribeCoverCost)), sc.PrestigePenalty))
			b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
			b.WriteString(fmt.Sprintf("║  Detalhes: %-81s ║\n", grayStyle.Render(truncateText(sc.Details, 81))))
			b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
			b.WriteString(fmt.Sprintf("║  %s %s │ %s %s ║\n",
				greenStyle.Render("[ENTER]"), grayStyle.Render("Pagar Acordo Sigiloso e Abafar Caso"),
				redStyle.Render("[D]"), grayStyle.Render("Disciplinar Publicamente & Deserdar")))
		}
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %s %s │ %s %s │ %s %s ║\n",
		goldStyle.Render("[▲/▼]"), grayStyle.Render("Navegar Opções"),
		greenStyle.Render("[ENTER]"), grayStyle.Render("Confirmar Ação"),
		grayStyle.Render("[ESC]"), grayStyle.Render("Retornar ao Painel")))
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

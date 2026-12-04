package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
	"hegemon/internal/domain/family"
)

// RenderModalDynastyAction renders matrimonial alliances, heir mentorship and
// scandal resolution.
func RenderModalDynastyAction(w *domain.World, mode int, selectedIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	fam := w.GetPlayerFamily()
	if fam == nil {
		return Modal("DINASTIA", width, StyleMuted.Render("Nenhuma dinastia ativa."))
	}

	switch mode {
	case 0:
		body := []string{StyleGold.Bold(true).Render("PACTO MATRIMONIAL & ALIANÇA DINÁSTICA"), ""}
		if len(w.MarriageOffers) == 0 {
			body = append(body, StyleMuted.Render("Nenhuma proposta matrimonial pendente nesta semana."))
		} else {
			if selectedIdx < 0 || selectedIdx >= len(w.MarriageOffers) {
				selectedIdx = 0
			}
			offer := w.MarriageOffers[selectedIdx]
			body = append(body,
				fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(offer.CandidateName), StyleGold.Render(offer.CandidateDynastyName)),
				fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("posição"), StyleMuted.Render(offer.CandidatePosition), StyleFaint.Render("dote"), StyleGreen.Render(FormatMoney(offer.DowryCash))),
				fmt.Sprintf("%s %+d  %s %d semanas", StyleFaint.Render("afinidade política"), offer.PoliticalAffinityBonus, StyleFaint.Render("validade"), offer.ExpiryWeeks),
				"",
				StyleMuted.Render(Truncate(offer.Description, width-10)),
				"",
				StyleMuted.Render("↑/↓ propostas   Enter aceitar   Esc voltar"),
			)
		}
		return Modal("CASA "+strings.ToUpper(fam.Surname)+"  ·  CASAMENTO", width, body...)

	case 1:
		tracks := []family.HeirMentorshipTrack{
			family.TrackFinanceWallStreet,
			family.TrackNeuralTech,
			family.TrackStatecraft,
			family.TrackBlackOps,
			family.TrackCorporateLaw,
		}
		if selectedIdx < 0 || selectedIdx >= len(tracks) {
			selectedIdx = 0
		}
		body := []string{
			StyleGold.Bold(true).Render("FORMAÇÃO AVANÇADA & MENTORIA DE HERDEIROS"),
			"",
		}
		for i, track := range tracks {
			cursor := "  "
			name := StyleText.Render(string(track))
			if i == selectedIdx {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(string(track))
			}
			body = append(body, fmt.Sprintf("%s%s  %s", cursor, name, StyleFaint.Render("24 semanas · $3M")))
		}
		body = append(body, "", StyleMuted.Render("A conclusão concede +20 em competências-chave, traços de prodígio e prestígio dinástico."), StyleMuted.Render("↑/↓ área   Enter iniciar mentoria   Esc voltar"))
		return Modal("CASA "+strings.ToUpper(fam.Surname)+"  ·  MENTORIA", width, body...)

	default:
		body := []string{StyleGold.Bold(true).Render("CRISE FAMILIAR & INCIDENTE DA OVELHA NEGRA"), ""}
		if len(w.ActiveScandals) == 0 {
			body = append(body, StyleMuted.Render("Nenhum escândalo pendente de resolução."))
		} else {
			sc := w.ActiveScandals[0]
			body = append(body,
				fmt.Sprintf("%s  %s", StyleRed.Bold(true).Render(sc.HeirName), StyleGold.Render(sc.ScandalType)),
				fmt.Sprintf("%s %s  %s -%d", StyleFaint.Render("acordo sigiloso"), StyleGreen.Render(FormatMoney(sc.BribeCoverCost)), StyleFaint.Render("prestígio"), sc.PrestigePenalty),
				"",
				StyleMuted.Render(Truncate(sc.Details, width-10)),
				"",
				StyleKey.Render("Enter")+StyleMuted.Render("  pagar acordo e abafar o caso"),
				StyleKey.Render("D")+StyleMuted.Render("  disciplinar publicamente e deserdar"),
			)
		}
		return Modal("CASA "+strings.ToUpper(fam.Surname)+"  ·  ESCÂNDALO", width, body...)
	}
}

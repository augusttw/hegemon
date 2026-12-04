package views

import (
	"fmt"

	"hegemon/internal/domain/meeting"
)

// RenderModalMeeting renders a private bilateral meeting.
func RenderModalMeeting(m *meeting.Meeting, selectedTopicIdx int, selectedTopicIDs []string, width int) string {
	if width <= 0 {
		width = 100
	}
	body := []string{
		StyleMuted.Render(string(m.Category)),
		fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(m.TargetPersonName), StyleFaint.Render(m.TargetRole)),
		fmt.Sprintf("%s  %s", StyleMuted.Render(Truncate(m.TargetCorpName, 34)), StyleMuted.Render(m.Location)),
		"",
		fmt.Sprintf("%s %s  %s %s  %s %s", StyleFaint.Render("confiança"), Bar(float64(m.Trust+100)/2, 10, ""), StyleFaint.Render("respeito"), Bar(float64(m.Respect), 10, ""), StyleFaint.Render("lealdade"), Bar(float64(m.Loyalty), 10, "")),
	}

	if m.IsConcluded {
		body = append(body, "", StyleGold.Bold(true).Render("RESULTADO DA AUDIÊNCIA"))
		for _, out := range m.OutcomeNarrative {
			body = append(body, "  ▸ "+StyleGreen.Render(out))
		}
		body = append(body, "", StyleMuted.Render("Enter/Esc encerrar e voltar ao gabinete"))
		return Modal("AUDIÊNCIA PRIVADA", width, body...)
	}

	body = append(body, "", StyleGold.Bold(true).Render(fmt.Sprintf("PAUTA — SELECIONE ATÉ %d TEMAS", m.MaxSelectable)))
	selected := func(id string) bool {
		for _, selectedID := range selectedTopicIDs {
			if selectedID == id {
				return true
			}
		}
		return false
	}
	for i, topic := range m.Topics {
		cursor := "  "
		check := "[ ]"
		if selected(topic.ID) {
			check = StyleGreen.Render("[X]")
		}
		title := StyleText.Render(topic.Title)
		if i == selectedTopicIdx {
			cursor = StyleGold.Render("▸ ")
			title = StyleGold.Bold(true).Render(topic.Title)
		}
		rate := StyleGreen
		if topic.SuccessRate < 50 {
			rate = StyleRed
		} else if topic.SuccessRate < 70 {
			rate = StyleGold
		}
		body = append(body,
			fmt.Sprintf("%s%s %s  %s  %s", cursor, check, title, StyleFaint.Render(FormatMoney(topic.Cost)), rate.Render(fmt.Sprintf("%d%%", topic.SuccessRate))),
			"    "+StyleMuted.Render(Truncate(topic.Description, width-10)),
			"    "+StyleFaint.Render("efeito: ")+StyleMuted.Render(Truncate(topic.EffectsSummary, width-18)),
		)
	}
	body = append(body, "", StyleMuted.Render("↑/↓ navegar   Espaço marcar/desmarcar   Enter conduzir   Esc sair"))
	return Modal("AUDIÊNCIA PRIVADA", width, body...)
}

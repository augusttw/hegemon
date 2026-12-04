package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain/events"
)

// RenderModalEvent renders an interactive decision modal dialog.
func RenderModalEvent(ev *events.GameEvent, selectedChoiceIdx int, width, height int) string {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	if height < 34 {
		return renderCompactEvent(ev, selectedChoiceIdx, width, height)
	}
	body := []string{
		StyleMuted.Render(strings.ToUpper(ev.Category)),
		StyleText.Bold(true).Render(ev.Title),
		"",
	}
	body = append(body, ModalPara(ev.Description, width)...)
	body = append(body, "", StyleBorder.Render(strings.Repeat("─", minInt(width-6, 88))), StyleGold.Bold(true).Render("ESCOLHA SUA RESPOSTA"))

	for i, choice := range ev.Choices {
		cursor := "  "
		label := StyleText.Render(choice.Label)
		if i == selectedChoiceIdx {
			cursor = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(choice.Label)
		}
		body = append(body, fmt.Sprintf("%s[%d] %s", cursor, i+1, label))
		effects := choiceEffects(choice)
		if len(effects) > 0 {
			body = append(body, "    "+StyleMuted.Render(strings.Join(effects, " · ")))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter confirmar   Esc adiar"))
	return Modal("EVENTO CRÍTICO", width, body...)
}

func choiceEffects(choice events.EventChoice) []string {
	var effects []string
	if choice.Cost > 0 {
		effects = append(effects, StyleRed.Render("custo "+FormatMoney(choice.Cost)))
	}
	if choice.CashGain > 0 {
		effects = append(effects, StyleGreen.Render("caixa +"+FormatMoney(choice.CashGain)))
	}
	if choice.HealthGain != 0 {
		effects = append(effects, StyleGreen.Render(fmt.Sprintf("saúde %+d", choice.HealthGain)))
	}
	if choice.PrestigeGain != 0 {
		effects = append(effects, StyleGold.Render(fmt.Sprintf("prestígio %+d", choice.PrestigeGain)))
	}
	if choice.PublicTrustGain != 0 {
		effects = append(effects, StyleGreen.Render(fmt.Sprintf("confiança %+d", choice.PublicTrustGain)))
	}
	if choice.GovAccessGain != 0 {
		effects = append(effects, StyleGold.Render(fmt.Sprintf("acesso político %+d", choice.GovAccessGain)))
	}
	if choice.TechBonus != 0 {
		effects = append(effects, StyleGreen.Render(fmt.Sprintf("tecnologia %+d", choice.TechBonus)))
	}
	if choice.MarginDelta != 0 {
		effects = append(effects, StyleGreen.Render(fmt.Sprintf("margem %+.1f%%", choice.MarginDelta*100)))
	}
	if choice.BoardTension != 0 {
		effects = append(effects, StyleRed.Render(fmt.Sprintf("tensão no conselho %+d", choice.BoardTension)))
	}
	if choice.Marry {
		effects = append(effects, StyleGold.Render("matrimônio dinástico"))
	}
	return effects
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func renderCompactEvent(ev *events.GameEvent, selectedChoiceIdx, width, height int) string {
	body := []string{StyleMuted.Render(strings.ToUpper(ev.Category)), StyleText.Bold(true).Render(ev.Title), ""}
	desc := Wrap(ev.Description, minInt(width-8, 84))
	maxDesc := height - 8 - len(ev.Choices)*2
	if maxDesc < 2 {
		maxDesc = 2
	}
	if len(desc) > maxDesc {
		desc = desc[:maxDesc]
		if len(desc) > 0 {
			desc[len(desc)-1] = Truncate(desc[len(desc)-1]+" …", width-8)
		}
	}
	body = append(body, desc...)
	body = append(body, "", StyleGold.Bold(true).Render("RESPOSTA"))
	for i, choice := range ev.Choices {
		cursor := "  "
		label := Truncate(choice.Label, width-10)
		if i == selectedChoiceIdx {
			cursor = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(label)
		}
		body = append(body, cursor+label)
		if effects := choiceEffects(choice); len(effects) > 0 {
			body = append(body, "    "+StyleMuted.Render(Truncate(strings.Join(effects, " · "), width-10)))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter confirmar   Esc adiar"))
	return Modal("EVENTO CRÍTICO", width, body...)
}

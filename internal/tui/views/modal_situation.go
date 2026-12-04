package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain/situation"
)

// RenderModalSituation renders a multi-turn strategic dilemma.
func RenderModalSituation(sit *situation.Situation, selectedOptionIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	body := []string{
		StyleMuted.Render(sit.Category),
		StyleText.Bold(true).Render(sit.Title),
		fmt.Sprintf("%s %d/%d  %s %d semanas", StyleFaint.Render("etapa"), sit.Stage, sit.MaxStages, StyleFaint.Render("prazo"), sit.RemainingWeeks()),
		"",
	}
	body = append(body, ModalPara(sit.Context, width)...)

	if len(sit.Actors) > 0 {
		body = append(body, "", StyleGold.Bold(true).Render("ATORES ENVOLVIDOS"))
		for _, a := range sit.Actors {
			name := a.PersonName
			if name == "" {
				name = a.CorpName
			}
			body = append(body, fmt.Sprintf("  %s  %s  %s", StyleText.Render(Truncate(name, 26)), StyleMuted.Render(Truncate(a.RoleTitle, 24)), StyleFaint.Render(a.Stance)))
		}
	}
	if len(sit.KnownInfo) > 0 {
		body = append(body, "", StyleGreen.Bold(true).Render("FATOS CONFIRMADOS"))
		for _, info := range sit.KnownInfo {
			body = append(body, "  ✓ "+StyleMuted.Render(info))
		}
	}
	if len(sit.UncertainInfo) > 0 {
		body = append(body, "", StyleGold.Bold(true).Render("INTELIGÊNCIA INCERTA"))
		for _, info := range sit.UncertainInfo {
			body = append(body, "  ? "+StyleMuted.Render(info))
		}
	}

	body = append(body, "", StyleBorder.Render(strings.Repeat("─", minInt(width-6, 88))), StyleGold.Bold(true).Render("DECISÕES DISPONÍVEIS"))
	for i, opt := range sit.Options {
		cursor := "  "
		label := StyleText.Render(opt.Label)
		if i == selectedOptionIdx {
			cursor = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(opt.Label)
		}
		body = append(body, fmt.Sprintf("%s[%d] %s", cursor, i+1, label))
		if opt.Description != "" {
			body = append(body, "    "+StyleMuted.Render(Truncate(opt.Description, width-10)))
		}
		effects := situationEffects(opt.Effects)
		if opt.RiskPct > 0 {
			effects = append(effects, StyleRed.Render(fmt.Sprintf("risco %d%%", opt.RiskPct)))
		}
		if len(effects) > 0 {
			body = append(body, "    "+strings.Join(effects, " · "))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter decidir   Esc adiar"))
	return Modal("SITUAÇÃO ESTRATÉGICA", width, body...)
}

func situationEffects(e situation.SituationOptionEffects) []string {
	var out []string
	if e.Cost > 0 {
		out = append(out, StyleRed.Render("custo "+FormatMoney(e.Cost)))
	}
	if e.CashGain > 0 {
		out = append(out, StyleGreen.Render("caixa +"+FormatMoney(e.CashGain)))
	}
	if e.TechBonus != 0 {
		out = append(out, StyleGreen.Render(fmt.Sprintf("tech %+d", e.TechBonus)))
	}
	if e.GovAccessDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("governo %+d", e.GovAccessDelta)))
	}
	if e.BoardApprovalDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("conselho %+d", e.BoardApprovalDelta)))
	}
	if e.MarginDelta != 0 {
		out = append(out, StyleGreen.Render(fmt.Sprintf("margem %+.1f%%", e.MarginDelta*100)))
	}
	return out
}

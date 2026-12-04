package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain/situation"
)

// RenderModalSituation renders a multi-turn strategic dilemma.
func RenderModalSituation(sit *situation.Situation, selectedOptionIdx int, width, height int) string {
	if width <= 0 {
		width = 100
	}
	if height <= 0 {
		height = 30
	}
	if height < 34 {
		return renderCompactSituation(sit, selectedOptionIdx, width, height)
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
			riskLabel := fmt.Sprintf("risco %d%%", opt.RiskPct)
			if opt.RiskConsequence != "" {
				riskLabel += ": " + Truncate(opt.RiskConsequence, 48)
			}
			effects = append(effects, StyleRed.Render(riskLabel))
		}
		if len(effects) > 0 {
			body = append(body, "    "+strings.Join(effects, " · "))
		}
		if req := requirementChips(opt); req != "" {
			body = append(body, "    "+StyleFaint.Render("requer "+req))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter decidir   Esc adiar"))
	return Modal("SITUAÇÃO ESTRATÉGICA", width, body...)
}

// requirementChips describes the hard gates of an option so the player can
// see why a choice is unavailable before committing to it.
func requirementChips(opt situation.SituationOption) string {
	parts := []string{}
	if opt.MinCash > 0 {
		parts = append(parts, "caixa "+FormatMoney(opt.MinCash))
	}
	if opt.MinGovAccess > 0 {
		parts = append(parts, fmt.Sprintf("acesso %d", opt.MinGovAccess))
	}
	if opt.MinPrestige > 0 {
		parts = append(parts, fmt.Sprintf("prestígio %d", opt.MinPrestige))
	}
	if opt.MinCounterIntel > 0 {
		parts = append(parts, fmt.Sprintf("contrainteligência %d", opt.MinCounterIntel))
	}
	if opt.MinFamilyCash > 0 {
		parts = append(parts, "caixa familiar "+FormatMoney(opt.MinFamilyCash))
	}
	if opt.MinSlushFund > 0 {
		parts = append(parts, "caixa dois "+FormatMoney(opt.MinSlushFund))
	}
	if opt.RequirementsText != "" && len(parts) == 0 {
		parts = append(parts, opt.RequirementsText)
	}
	return strings.Join(parts, " · ")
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
	if e.CapacityBoostPct != 0 {
		out = append(out, StyleGreen.Render(fmt.Sprintf("capacidade +%.0f%%", e.CapacityBoostPct*100)))
	}
	if e.PublicTrustDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("confiança %+d", e.PublicTrustDelta)))
	}
	if e.PrestigeDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("prestígio %+d", e.PrestigeDelta)))
	}
	if e.CounterIntelGain != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("contraintel %+d", e.CounterIntelGain)))
	}
	if e.TargetTrustDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("confiança do ator %+d", e.TargetTrustDelta)))
	}
	if e.TargetRivalryDelta != 0 {
		out = append(out, StyleRed.Render(fmt.Sprintf("rivalidade %+d", e.TargetRivalryDelta)))
	}
	if e.HealthDelta != 0 {
		out = append(out, StyleGold.Render(fmt.Sprintf("saúde %+d", e.HealthDelta)))
	}
	if e.DilutePlayerPct > 0 {
		out = append(out, StyleRed.Render(fmt.Sprintf("diluição %.0f%%", e.DilutePlayerPct*100)))
	}
	if e.DiluteRivalPct > 0 {
		out = append(out, StyleGreen.Render(fmt.Sprintf("dilui rival %.0f%%", e.DiluteRivalPct*100)))
	}
	if e.DebtDelta != 0 {
		out = append(out, StyleGreen.Render("dívida "+FormatMoney(e.DebtDelta)))
	}
	if e.AcquireDivisionID != "" {
		out = append(out, StyleGreen.Render("adquire divisão"))
	}
	if e.StartupName != "" {
		out = append(out, StyleGreen.Render("incorpora "+Truncate(e.StartupName, 24)))
	}
	if e.OustCEO {
		out = append(out, StyleRed.Render("afasta o CEO"))
	}
	if e.FamilyCashDelta != 0 {
		out = append(out, StyleGold.Render("caixa familiar "+FormatDelta(e.FamilyCashDelta)))
	}
	if e.SlushFundDelta != 0 {
		out = append(out, StyleRed.Render("caixa dois "+FormatDelta(e.SlushFundDelta)))
	}
	if e.RelatedPartyRiskDelta != 0 {
		out = append(out, StyleRed.Render(fmt.Sprintf("risco de governança %+d", e.RelatedPartyRiskDelta)))
	}
	if e.ForcePlayerResign {
		out = append(out, StyleRed.Render("renúncia do CEO"))
	}
	return out
}

func renderCompactSituation(sit *situation.Situation, selectedOptionIdx, width, height int) string {
	body := []string{
		StyleMuted.Render(sit.Category) + "  " + StyleText.Bold(true).Render(Truncate(sit.Title, width-14)),
		fmt.Sprintf("%s %d/%d  %s %d semanas", StyleFaint.Render("etapa"), sit.Stage, sit.MaxStages, StyleFaint.Render("prazo"), sit.RemainingWeeks()),
		"",
	}
	desc := Wrap(sit.Context, minInt(width-8, 84))
	maxDesc := height - 8 - len(sit.Options)*2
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
	body = append(body, "", StyleGold.Bold(true).Render("DECISÕES"))
	for i, opt := range sit.Options {
		cursor := "  "
		label := Truncate(opt.Label, width-10)
		if i == selectedOptionIdx {
			cursor = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(label)
		}
		body = append(body, cursor+label)
		effects := situationEffects(opt.Effects)
		if opt.RiskPct > 0 {
			riskLabel := fmt.Sprintf("risco %d%%", opt.RiskPct)
			if opt.RiskConsequence != "" {
				riskLabel += ": " + Truncate(opt.RiskConsequence, 40)
			}
			effects = append(effects, StyleRed.Render(riskLabel))
		}
		if len(effects) > 0 {
			body = append(body, "    "+StyleMuted.Render(Truncate(strings.Join(effects, " · "), width-10)))
		}
		if req := requirementChips(opt); req != "" {
			body = append(body, "    "+StyleFaint.Render(Truncate("requer "+req, width-10)))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter decidir   Esc adiar"))
	return Modal("SITUAÇÃO ESTRATÉGICA", width, body...)
}

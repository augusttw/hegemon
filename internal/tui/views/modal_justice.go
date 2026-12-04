package views

import (
	"fmt"
	"sort"

	"hegemon/internal/domain"
	"hegemon/internal/domain/justice"
)

// JusticeAction is one row in the criminal defense room.
type JusticeAction struct {
	Label       string
	Detail      string
	Available   bool
	Unavailable string
}

// RenderModalJustice renders the criminal defense and political survival room.
func RenderModalJustice(w *domain.World, cursor int, width int) string {
	if width <= 0 {
		width = 100
	}
	c := w.CriminalCase
	if c == nil {
		return Modal("DEFESA CRIMINAL", width, StyleMuted.Render("Nenhum processo criminal ativo. Que continue assim."))
	}
	evidenceBadge := RenderBadge(fmt.Sprintf("%d/100", c.Evidence), "red")
	if c.Evidence < 40 {
		evidenceBadge = RenderBadge(fmt.Sprintf("%d/100", c.Evidence), "gold")
	}
	stage := RenderBadge(string(c.Stage), "gold")
	if c.Stage == justice.StageConvicted {
		stage = RenderBadge(string(c.Stage), "red")
	}
	body := []string{
		StyleText.Bold(true).Render(c.Charge),
		fmt.Sprintf("%s %s   %s %s   %s %s", StyleFaint.Render("fase"), stage, StyleFaint.Render("provas"), evidenceBadge, StyleFaint.Render("defesa"), RenderBadge(fmt.Sprintf("%d/100", c.DefenseQuality), "green")),
	}
	if c.Fine > 0 {
		body = append(body, fmt.Sprintf("%s %s   %s %d semanas", StyleFaint.Render("multa"), FormatMoney(c.Fine), StyleFaint.Render("pena"), c.SentenceWeeks))
	}
	if c.JailedWeeksRemain > 0 {
		body = append(body, StyleRed.Bold(true).Render(fmt.Sprintf("PRESO: %d semanas restantes. Cargos executivos bloqueados.", c.JailedWeeksRemain)))
	}
	if c.ExileWeeksRemain > 0 {
		body = append(body, StyleGold.Render(fmt.Sprintf("EXÍLIO: %d semanas restantes em %s.", c.ExileWeeksRemain, c.ExileCountryID)))
	}
	if c.LastOutcome != "" {
		body = append(body, StyleMuted.Render(c.LastOutcome))
	}
	body = append(body, "", StyleGold.Bold(true).Render("MOVIMENTOS DISPONÍVEIS"))

	actions := []JusticeAction{
		{Label: "Contratar banca de defesa ($10M)", Detail: "Aumenta a qualidade técnica e reduz o peso das provas.", Available: c.IsActive() || c.Stage == justice.StageTrial},
		{Label: "Negociar delação premiada", Detail: "Multa pesada e antecedentes, sem prisão. Só após a denúncia.", Available: c.Stage == justice.StageProsecution || c.Stage == justice.StageTrial},
		{Label: "Destruir provas com caixa dois ($3M)", Detail: "Pode reduzir as provas ou criar a acusação de obstrução.", Available: c.IsActive() && w.GetPlayerFamily() != nil && w.GetPlayerFamily().SlushFundCash >= 3_000_000, Unavailable: "caixa dois insuficiente"},
		{Label: "Articular no Ministério Público ($10M)", Detail: "Usa acesso político para reduzir a pressão, com risco de vazamento.", Available: c.IsActive()},
		{Label: "Fugir para o exílio político", Detail: "Encerra o processo, perde acesso ao governo e afasta-se por dez anos.", Available: c.IsActive()},
		{Label: "Buscar perdão político ($25M)", Detail: "Exige governo aliado e acesso governamental 60+.", Available: c.Stage == justice.StageConvicted || c.JailedWeeksRemain > 0, Unavailable: "sem condenação elegível"},
	}
	if cursor < 0 || cursor >= len(actions) {
		cursor = 0
	}
	for i, action := range actions {
		marker := "  "
		label := StyleText.Render(action.Label)
		if i == cursor {
			marker = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(action.Label)
		}
		body = append(body, marker+label)
		body = append(body, "    "+StyleMuted.Render(Truncate(action.Detail, width-10)))
		if !action.Available && action.Unavailable != "" {
			body = append(body, "    "+StyleRed.Render(action.Unavailable))
		}
	}
	body = append(body, "", StyleMuted.Render("↑/↓ selecionar   Enter executar   Esc voltar"))
	return Modal("SALA DE DEFESA CRIMINAL", width, body...)
}

// FirstForeignCountry returns a deterministic exile destination.
func FirstForeignCountry(w *domain.World, exclude string) (string, string) {
	ids := make([]string, 0, len(w.Countries))
	for id := range w.Countries {
		if id != exclude {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "", ""
	}
	return ids[0], w.Countries[ids[0]].Name
}

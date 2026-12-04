package views

import (
	"fmt"
	"sort"

	"hegemon/internal/domain"
	"hegemon/internal/domain/intelligence"
)

// RenderModalIntelOp renders the covert operation launch dialog.
func RenderModalIntelOp(w *domain.World, selectedTargetIdx int, selectedOpTypeIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	targets := make([]string, 0)
	for id := range w.Corporations {
		if id != w.PlayerCorpID {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)
	if len(targets) == 0 {
		return Modal("OPERAÇÃO DE INTELIGÊNCIA", width, StyleMuted.Render("Nenhum alvo disponível."))
	}
	if selectedTargetIdx < 0 || selectedTargetIdx >= len(targets) {
		selectedTargetIdx = 0
	}
	body := []string{StyleGold.Bold(true).Render("1. ALVO DA MISSÃO")}
	for i, id := range targets {
		c := w.Corporations[id]
		cursor := "  "
		name := StyleText.Render(Truncate(c.Name, 28))
		if i == selectedTargetIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(c.Name, 28))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  %s", cursor, name, StyleFaint.Render(fmt.Sprintf("valuation %s", FormatMoney(c.Valuation))), StyleFaint.Render(fmt.Sprintf("segurança %d · tech %d", c.SecurityRating, c.TechRating))))
	}

	opTypes := []intelligence.OperationType{
		intelligence.OpIndustrialEspionage,
		intelligence.OpCyberSabotage,
		intelligence.OpExecutiveBlackmail,
		intelligence.OpFinancialForensics,
		intelligence.OpCounterIntelAudit,
		intelligence.OpRegulatorySurveillance,
		intelligence.OpDisinformation,
	}
	body = append(body, "", StyleGold.Bold(true).Render("2. TIPO DE OPERAÇÃO"))
	for i, op := range opTypes {
		cursor := "  "
		name := StyleText.Render(string(op))
		if i == selectedOpTypeIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(string(op))
		}
		body = append(body, cursor+name)
	}
	body = append(body,
		"",
		StyleFaint.Render("Custo, duração, sucesso e exposição variam por tipo de operação e pelos 5 pilares de alocação."),
		"",
		StyleMuted.Render("↑/↓ selecionar   Tab alternar alvo/missão   Enter autorizar   Esc cancelar"),
	)
	return Modal("OPERAÇÃO DE INTELIGÊNCIA", width, body...)
}

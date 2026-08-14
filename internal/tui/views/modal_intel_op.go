package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/intelligence"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalIntelOp renders the targeted covert intelligence operation launch dialog.
func RenderModalIntelOp(w *domain.World, selectedTargetIdx int, selectedOpTypeIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // DIRETRIZ DE MISSÃO CLANDESTINA & ESPIONAGEM             ║\n", titleStyle.Render("OPERAÇÃO DE INTELIGÊNCIA")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("1. SELECIONE O ALVO DA MISSÃO (MEGACORPORAÇÃO OU ESTADO):") + "                                    ║\n")

	// Target list: Rival Corporations
	targetList := make([]string, 0)
	targetNames := make([]string, 0)
	for cID, corp := range w.Corporations {
		if cID != w.PlayerCorpID {
			targetList = append(targetList, cID)
			targetNames = append(targetNames, corp.Name)
		}
	}

	for i, name := range targetNames {
		prefix := "  "
		if i == selectedTargetIdx {
			prefix = "► "
		}
		cID := targetList[i]
		c := w.Corporations[cID]
		b.WriteString(fmt.Sprintf("║ %s[%d] %-32s  Valuation: %-10s  Segurança: %-3d  Tech: %-3d/100   ║\n",
			prefix, i+1, cyanStyle.Render(name), greenStyle.Render(FormatMoney(c.Valuation)), c.SecurityRating, c.TechRating))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("2. SELECIONE O TIPO DE OPERAÇÃO COVERTA:") + "                                                 ║\n")

	opTypes := []intelligence.OperationType{
		intelligence.OpIndustrialEspionage,
		intelligence.OpCyberSabotage,
		intelligence.OpExecutiveBlackmail,
		intelligence.OpFinancialForensics,
		intelligence.OpCounterIntelAudit,
		intelligence.OpRegulatorySurveillance,
	}

	for i, op := range opTypes {
		prefix := "  "
		if i == selectedOpTypeIdx {
			prefix = "► "
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-80s ║\n", prefix, i+1, purpleStyle.Render(string(op))))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + grayStyle.Render("Duração: 12 Semanas | Orçamento: $250.00K/sem | Probabilidade Estimada de Sucesso: 75%") + "        ║\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Selecionar  [Tab] Alternar Alvo/Missão  [Enter] Autorizar Operação  [Esc] Cancelar") + "     ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

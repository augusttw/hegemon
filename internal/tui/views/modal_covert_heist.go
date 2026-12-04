package views

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/research"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalCovertHeist renders the industrial espionage & tech theft planning room.
func RenderModalCovertHeist(w *domain.World, content *data.ContentBundle, selectedCorpIdx, selectedTechIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#A855F7"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	redStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	playerCorp := w.GetPlayerCorp()
	agency := w.GetPlayerIntel()
	if playerCorp == nil || agency == nil {
		return "Nenhum aparelho de inteligência corporativa ativo."
	}

	var targets []string
	for id, c := range w.Corporations {
		if c.ID != playerCorp.ID && !c.IsBankrupt {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)

	if len(targets) == 0 {
		return "Nenhum alvo corporativo disponível para operações clandestinas."
	}

	if selectedCorpIdx < 0 {
		selectedCorpIdx = 0
	} else if selectedCorpIdx >= len(targets) {
		selectedCorpIdx = len(targets) - 1
	}

	targetCorp := w.Corporations[targets[selectedCorpIdx]]

	// Find technologies available to steal
	var candidateTechs []research.Technology
	if content != nil {
		for _, t := range content.Technologies {
			alreadyHas := false
			for _, u := range playerCorp.UnlockedTechIDs {
				if u == t.ID {
					alreadyHas = true
					break
				}
			}
			if !alreadyHas {
				candidateTechs = append(candidateTechs, t)
			}
		}
	}

	if len(candidateTechs) == 0 {
		return "Todas as tecnologias conhecidas já foram pesquisadas pelo seu império."
	}

	if selectedTechIdx < 0 {
		selectedTechIdx = 0
	} else if selectedTechIdx >= len(candidateTechs) {
		selectedTechIdx = len(candidateTechs) - 1
	}

	chosenTech := candidateTechs[selectedTechIdx]
	_ = chosenTech

	successProb := 55 + (agency.Allocation.TechDiscovery / 2) + (playerCorp.CounterIntelRating / 3) - (targetCorp.SecurityRating / 2)
	if successProb < 15 {
		successProb = 15
	} else if successProb > 85 {
		successProb = 85
	}

	probGauge := RenderSmoothGauge(float64(successProb), 100, 6, "#34D399")
	cost := int64(15000000)

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // %-56s ║\n", titleStyle.Render("SALA DE OPERAÇÕES BLACK-OPS"), purpleStyle.Render("ROUBO DE PATENTE & HEIST INDUSTRIAL")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  AGÊNCIA DE INTELIGÊNCIA: %-22s  CONTRAINTELIGÊNCIA: %3d/100  CAIXA: %-15s ║\n",
		cyanStyle.Render(playerCorp.Name), playerCorp.CounterIntelRating, greenStyle.Render(FormatMoney(playerCorp.Cash))))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")

	b.WriteString("║  1. SELECIONE A CORPORAÇÃO ALVO DA INFILTRAÇÃO:                                              ║\n")
	for i, tID := range targets {
		c := w.Corporations[tID]
		cursor := "  "
		cStyle := cyanStyle
		if i == selectedCorpIdx {
			cursor = "► "
			cStyle = goldStyle
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-28s Tech: %2d  Segurança: %2d/100  Valuation: %-15s ║\n",
			cursor, i+1, cStyle.Render(c.Name), c.TechRating, c.SecurityRating, FormatMoney(c.Valuation)))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  2. SELECIONE A PROPRIEDADE INTELECTUAL ALVO DO ROUBO:                                       ║\n")
	limit := len(candidateTechs)
	if limit > 4 {
		limit = 4
	}
	for i := 0; i < limit; i++ {
		t := candidateTechs[i]
		cursor := "  "
		tStyle := cyanStyle
		if i == selectedTechIdx {
			cursor = "► "
			tStyle = goldStyle
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-32s Setor: %-16s Custo P&D: %-12s ║\n",
			cursor, i+1, tStyle.Render(t.Name), t.SectorID, FormatMoney(t.Cost)))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  PROBABILIDADE DE SUCESSO: %s (%2d%%)     RISCO DE EXPOSIÇÃO: %-26s ║\n",
		probGauge, successProb, redStyle.Render("30% (Escândalo & Perda de Confiança)")))
	b.WriteString(fmt.Sprintf("║  ORÇAMENTO DA MISSÃO:      %-26s  BENEFÍCIO: %-32s ║\n",
		goldStyle.Render(FormatMoney(cost)), greenStyle.Render("+8 Tech & Desbloqueio Imediato")))

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString(fmt.Sprintf("║  %s %s │ %s %s │ %s %s ║\n",
		goldStyle.Render("[▲/▼]"), grayStyle.Render("Escolher Alvo"),
		goldStyle.Render("[TAB]"), grayStyle.Render("Alternar Tech"),
		greenStyle.Render("[ENTER]"), grayStyle.Render("Deflagrar Heist")))
	b.WriteString(fmt.Sprintf("║  %s                                                                  ║\n",
		grayStyle.Render("[ESC] Abortar Missão")))
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

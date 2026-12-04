package views

import (
	"fmt"
	"sort"

	"hegemon/internal/data"
	"hegemon/internal/domain"
	"hegemon/internal/domain/research"
)

// RenderModalCovertHeist renders the industrial espionage planning room.
func RenderModalCovertHeist(w *domain.World, content *data.ContentBundle, selectedCorpIdx, selectedTechIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	playerCorp := w.GetPlayerCorp()
	agency := w.GetPlayerIntel()
	if playerCorp == nil || agency == nil {
		return Modal("HEIST INDUSTRIAL", width, StyleMuted.Render("Nenhum aparelho de inteligência ativo."))
	}
	targets := make([]string, 0)
	for id, c := range w.Corporations {
		if c.ID != playerCorp.ID && !c.IsBankrupt {
			targets = append(targets, id)
		}
	}
	sort.Strings(targets)
	if len(targets) == 0 {
		return Modal("HEIST INDUSTRIAL", width, StyleMuted.Render("Nenhum alvo disponível."))
	}
	if selectedCorpIdx < 0 || selectedCorpIdx >= len(targets) {
		selectedCorpIdx = 0
	}
	target := w.Corporations[targets[selectedCorpIdx]]

	candidates := make([]research.Technology, 0)
	if content != nil {
		for _, tech := range content.Technologies {
			owned := false
			for _, id := range playerCorp.UnlockedTechIDs {
				if id == tech.ID {
					owned = true
					break
				}
			}
			if !owned {
				candidates = append(candidates, tech)
			}
		}
	}
	if len(candidates) == 0 {
		return Modal("HEIST INDUSTRIAL", width, StyleMuted.Render("Todas as tecnologias conhecidas já foram pesquisadas."))
	}
	if selectedTechIdx < 0 || selectedTechIdx >= len(candidates) {
		selectedTechIdx = 0
	}
	_ = selectedTechIdx

	success := 55 + agency.Allocation.TechDiscovery/2 + playerCorp.CounterIntelRating/3 - target.SecurityRating/2
	if success < 15 {
		success = 15
	}
	if success > 85 {
		success = 85
	}

	body := []string{
		fmt.Sprintf("%s  %s %d/100  %s %s", StyleText.Bold(true).Render(playerCorp.Name), StyleFaint.Render("contrainteligência"), playerCorp.CounterIntelRating, StyleFaint.Render("caixa"), FormatMoney(playerCorp.Cash)),
		"",
		StyleGold.Bold(true).Render("1. ALVO DA INFILTRAÇÃO"),
	}
	for i, id := range targets {
		c := w.Corporations[id]
		cursor := "  "
		name := StyleText.Render(Truncate(c.Name, 28))
		if i == selectedCorpIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(c.Name, 28))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  %s", cursor, name, StyleFaint.Render(fmt.Sprintf("tech %d", c.TechRating)), StyleFaint.Render(fmt.Sprintf("segurança %d", c.SecurityRating))))
	}

	body = append(body, "", StyleGold.Bold(true).Render("2. PROPRIEDADE INTELECTUAL"))
	start := 0
	if selectedTechIdx >= 5 {
		start = selectedTechIdx - 4
	}
	for i := start; i < len(candidates) && i < start+5; i++ {
		t := candidates[i]
		cursor := "  "
		name := StyleText.Render(Truncate(t.Name, 30))
		if i == selectedTechIdx {
			cursor = StyleGold.Render("▸ ")
			name = StyleGold.Bold(true).Render(Truncate(t.Name, 30))
		}
		body = append(body, fmt.Sprintf("%s%s  %s  %s", cursor, name, StyleFaint.Render(rdSector(t.SectorID)), StyleFaint.Render(FormatMoney(t.Cost))))
	}
	if len(candidates) > 5 {
		body = append(body, StyleFaint.Render(fmt.Sprintf("… %d de %d tecnologias disponíveis", selectedTechIdx+1, len(candidates))))
	}

	body = append(body,
		"",
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("probabilidade de sucesso"), Bar(float64(success), 16, fmt.Sprintf("%d%%", success)), StyleFaint.Render("risco de exposição"), StyleRed.Render("30%")),
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("orçamento da missão"), FormatMoney(15_000_000), StyleFaint.Render("benefício"), StyleGreen.Render("+8 tech e desbloqueio imediato")),
		"",
		StyleMuted.Render("↑/↓ alvo   Tab tecnologia   Enter deflagrar   Esc abortar"),
	)
	return Modal("SALA DE OPERAÇÕES BLACK-OPS  ·  HEIST INDUSTRIAL", width, body...)
}

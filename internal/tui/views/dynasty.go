package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderDynasty renders the family tree, personal character traits, and succession wills.
func RenderDynasty(w *domain.World, width int) string {
	var b strings.Builder
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil {
		return "Nenhum protagonista ativo."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╭─ " + titleStyle.Render("PROTAGONISTA & ÁRVORE GENEALÓGICA DINÁSTICA") + " ─────────────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  NOME: %-25s  IDADE: %-3d  GÊNERO: %-6s  CARGO: %-24s │\n",
		cyanStyle.Render(player.FullName()), player.Age, player.Gender, goldStyle.Render(player.PositionTitle)))

	hBar := RenderProgressBar(float64(player.Health), 100, 8, "#10B981", "#334155")
	tBar := RenderProgressBar(float64(player.PublicTrust), 100, 8, "#38BDF8", "#334155")
	b.WriteString(fmt.Sprintf("│  SAÚDE: %s  CONFIANÇA: %s  FORTUNA PESSOAL: %-16s │\n",
		hBar, tBar, goldStyle.Render(FormatMoney(player.Wealth))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Attributes
	attr := player.Attributes
	b.WriteString("│  " + cyanStyle.Render("MATRIZ DE COMPETÊNCIAS EXECUTIVAS & TRAITS") + "                                               │\n")
	b.WriteString(fmt.Sprintf("│  Inteligência: %-2d  Ambição:   %-2d  Disciplina: %-2d  Finanças:    %-2d  Liderança:  %-2d        │\n",
		attr.Intelligence, attr.Ambition, attr.Discipline, attr.Finance, attr.Leadership))
	b.WriteString(fmt.Sprintf("│  Tecnologia:   %-2d  Política:  %-2d  Network:    %-2d  Negociação:  %-2d  Criatividade: %-2d      │\n",
		attr.Technology, attr.Politics, attr.Network, attr.Negotiation, attr.Creativity))

	// Traits
	traitStrs := make([]string, len(player.Traits))
	for i, t := range player.Traits {
		traitStrs[i] = purpleStyle.Render(string(t))
	}
	b.WriteString(fmt.Sprintf("│  Características Psicológicas: %-59s │\n", strings.Join(traitStrs, ", ")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Family House & Lineage
	b.WriteString(fmt.Sprintf("│  "+purpleStyle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname)))+"  Prestígio: %-3d/100  Fundo Fiduciário: %-12s  Geração: %-2d │\n",
		fam.Prestige, goldStyle.Render(FormatMoney(fam.TrustFundCash)), fam.GenerationsCount))

	spouseStr := grayStyle.Render("Solteiro (Cortejo aberto para alianças matrimoniais)")
	if player.SpouseID != "" {
		if sp, ok := w.People[player.SpouseID]; ok {
			spouseStr = fmt.Sprintf("%s (%d anos)", purpleStyle.Render(sp.FullName()), sp.Age)
		}
	}
	b.WriteString(fmt.Sprintf("│  Cônjuge: %-78s │\n", spouseStr))

	b.WriteString("│  Herdeiros & Descendentes:                                                                 │\n")
	if len(player.ChildrenIDs) == 0 {
		b.WriteString("│    Nenhum filho direto ainda. Casamentos dinásticos garantem a linhagem sucessória.        │\n")
	} else {
		for i, cID := range player.ChildrenIDs {
			if child, ok := w.People[cID]; ok {
				b.WriteString(fmt.Sprintf("│    • [%d] %-25s Idade: %-3d  Papel: %-20s  Patrimônio: %-10s │\n",
					i+1, cyanStyle.Render(child.FullName()), child.Age, grayStyle.Render(string(child.Role)), goldStyle.Render(FormatMoney(child.Wealth))))
			}
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Succession Will
	b.WriteString("│  " + goldStyle.Render("TESTAMENTO DINÁSTICO & DIRETRIZES DE SUCESSÃO") + "                                            │\n")
	heirName := "Não Designado"
	if fam.Will.PrimaryHeirID != "" {
		if h, ok := w.People[fam.Will.PrimaryHeirID]; ok {
			heirName = h.FullName()
		}
	}
	b.WriteString(fmt.Sprintf("│  Herdeiro Principal Nomeado: %-24s  Cota do Herdeiro: %-4s  Trust Fund: %-4s │\n",
		greenStyle.Render(heirName),
		goldStyle.Render(fmt.Sprintf("%.0f%%", fam.Will.HeirSharePct*100)),
		purpleStyle.Render(fmt.Sprintf("%.0f%%", fam.Will.TrustPct*100))))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

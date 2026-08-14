package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderDynasty renders the family tree, character traits, trust funds, and succession wills.
func RenderDynasty(w *domain.World, selectedMemberIdx int, width int) string {
	var b strings.Builder
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil || fam == nil {
		return "Nenhum protagonista ou dinastia ativa."
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	b.WriteString("╭─ " + titleStyle.Render("PROTAGONISTA, LINHAGEM DINÁSTICA & FUNDO FAMILIAR") + " ─────────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  NOME: %-25s  IDADE: %-3d  GÊNERO: %-6s  CARGO: %-24s │\n",
		cyanStyle.Render(player.FullName()), player.Age, player.Gender, goldStyle.Render(player.PositionTitle)))

	hBar := RenderProgressBar(float64(player.Health), 100, 8, "#10B981", "#334155")
	tBar := RenderProgressBar(float64(player.PublicTrust), 100, 8, "#38BDF8", "#334155")
	b.WriteString(fmt.Sprintf("│  SAÚDE: %s  CONFIANÇA: %s  FORTUNA PESSOAL: %-16s │\n",
		hBar, tBar, goldStyle.Render(FormatMoney(player.Wealth))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Attributes
	attr := player.Attributes
	b.WriteString("│  " + cyanStyle.Render("MATRIZ DE COMPETÊNCIAS EXECUTIVAS DO PATRIARCA/MATRIARCA") + "                                    │\n")
	b.WriteString(fmt.Sprintf("│  Inteligência: %-2d  Ambição:   %-2d  Disciplina: %-2d  Finanças:    %-2d  Liderança:  %-2d        │\n",
		attr.Intelligence, attr.Ambition, attr.Discipline, attr.Finance, attr.Leadership))
	b.WriteString(fmt.Sprintf("│  Tecnologia:   %-2d  Política:  %-2d  Network:    %-2d  Negociação:  %-2d  Criatividade: %-2d      │\n",
		attr.Technology, attr.Politics, attr.Network, attr.Negotiation, attr.Creativity))

	// Traits
	traitStrs := make([]string, len(player.Traits))
	for i, t := range player.Traits {
		traitStrs[i] = purpleStyle.Render(string(t))
	}
	b.WriteString(fmt.Sprintf("│  Traços Psicológicos: %-66s │\n", strings.Join(traitStrs, ", ")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Family Dynasty & Trust Fund
	b.WriteString(fmt.Sprintf("│  "+purpleStyle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname)))+"  Prestígio: %-3d/100  Fundo Fiduciário: %-12s  Geração: %-2d │\n",
		fam.Prestige, goldStyle.Render(FormatMoney(fam.TrustFundCash)), fam.GenerationsCount))

	spouseStr := grayStyle.Render("Solteiro (Cortejo aberto para pactos matrimoniais)")
	if player.SpouseID != "" {
		if sp, ok := w.People[player.SpouseID]; ok {
			spouseStr = fmt.Sprintf("%s (%d anos, Fortuna: %s)", purpleStyle.Render(sp.FullName()), sp.Age, FormatMoney(sp.Wealth))
		}
	}
	b.WriteString(fmt.Sprintf("│  Cônjuge: %-78s │\n", spouseStr))

	b.WriteString("│  Membros da Linhagem & Herdeiros:                                                          │\n")
	for i, mID := range fam.MemberIDs {
		if member, ok := w.People[mID]; ok {
			prefix := "    • "
			if i == selectedMemberIdx {
				prefix = "  ► • "
			}

			isPrimary := ""
			if fam.Will.PrimaryHeirID == member.ID {
				isPrimary = " " + greenStyle.Render("★ [HERDEIRO PRINCIPAL]")
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-25s Idade: %-3d  Papel: %-18s  Patrimônio: %-8s%s\n",
				prefix, i+1, cyanStyle.Render(member.FullName()), member.Age, grayStyle.Render(string(member.Role)), FormatMoney(member.Wealth), isPrimary))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Succession Will & Trust Directive
	b.WriteString("│  " + goldStyle.Render("DIRETRIZES DO TESTAMENTO DINÁSTICO & SUCESSÃO") + "                                             │\n")
	heirName := "Não Designado"
	if fam.Will.PrimaryHeirID != "" {
		if h, ok := w.People[fam.Will.PrimaryHeirID]; ok {
			heirName = h.FullName()
		}
	}
	b.WriteString(fmt.Sprintf("│  Sucessor Indicado: %-24s  Cota do Herdeiro: %-4s  Trust Fund: %-4s        │\n",
		greenStyle.Render(heirName),
		goldStyle.Render(fmt.Sprintf("%.0f%%", fam.Will.HeirSharePct*100)),
		purpleStyle.Render(fmt.Sprintf("%.0f%%", fam.Will.TrustPct*100))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES FAMILIARES: %s  %s  %s  %s │\n",
		pillStyle.Render("[F] Mútuo Familiar (Juros 2.0%)"),
		pillStyle.Render("[D] Aportar no Trust ($10M)"),
		pillStyle.Render("[P] Nomear como Sucessor"),
		pillStyle.Render("[W] Testamento")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderDynasty renders the family tree, character traits, trust funds, and succession wills.
func RenderDynasty(w *domain.World, selectedMemberIdx int, width int) string {
	var b strings.Builder
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil || fam == nil {
		return "Nenhum protagonista ou dinastia ativa."
	}

	b.WriteString("╭─ " + StyleTitle.Render("👑 PROTAGONISTA, LINHAGEM DINÁSTICA & FUNDO FAMILIAR") + " ─────────────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  NOME: %-25s  IDADE: %-3d  GÊNERO: %-6s  CARGO: %-24s │\n",
		StyleText.Render(player.FullName()), player.Age, player.Gender, StyleSlate.Render(player.PositionTitle)))

	hGauge := RenderSmoothGauge(float64(player.Health), 100, 7, "#34D399")
	tGauge := RenderSmoothGauge(float64(player.PublicTrust), 100, 7, "#38BDF8")
	b.WriteString(fmt.Sprintf("│  SAÚDE: %s  CONFIANÇA: %s  FORTUNA PESSOAL: %-18s │\n",
		hGauge, tGauge, StyleText.Render(FormatMoney(player.Wealth))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Attributes
	attr := player.Attributes
	b.WriteString("│  " + StyleTitle.Render("🎓 MATRIZ DE COMPETÊNCIAS EXECUTIVAS DO PATRIARCA/MATRIARCA") + "                                │\n")
	b.WriteString(fmt.Sprintf("│  Inteligência: %-2d  Ambição:   %-2d  Disciplina: %-2d  Finanças:    %-2d  Liderança:  %-2d        │\n",
		attr.Intelligence, attr.Ambition, attr.Discipline, attr.Finance, attr.Leadership))
	b.WriteString(fmt.Sprintf("│  Tecnologia:   %-2d  Política:  %-2d  Network:    %-2d  Negociação:  %-2d  Criatividade: %-2d      │\n",
		attr.Technology, attr.Politics, attr.Network, attr.Negotiation, attr.Creativity))

	// Traits
	traitStrs := make([]string, len(player.Traits))
	for i, t := range player.Traits {
		traitStrs[i] = StyleText.Render(string(t))
	}
	b.WriteString(fmt.Sprintf("│  Traços Psicológicos: %-66s │\n", strings.Join(traitStrs, ", ")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Family Dynasty & Trust Fund
	b.WriteString(fmt.Sprintf("│  %s  Prestígio: %-3d/100  Fundo Fiduciário: %-14s  Geração: %-2d │\n",
		StyleTitle.Render(fmt.Sprintf("CASA %s", strings.ToUpper(fam.Surname))),
		fam.Prestige, StyleText.Render(FormatMoney(fam.TrustFundCash)), fam.GenerationsCount))

	spouseStr := StyleSlate.Render("Solteiro (Cortejo aberto para pactos matrimoniais)")
	if player.SpouseID != "" {
		if sp, ok := w.People[player.SpouseID]; ok {
			spouseStr = fmt.Sprintf("%s (%d anos, Fortuna: %s)", StyleText.Render(sp.FullName()), sp.Age, FormatMoney(sp.Wealth))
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
				isPrimary = " " + RenderBadge("HERDEIRO PRINCIPAL", "green")
			}

			goalDesc := member.Goal.Type
			if goalDesc == "" {
				goalDesc = "Desenvolvimento Pessoal"
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-23s Idade: %-3d  Papel: %-14s  Patrimônio: %-8s%s │\n",
				prefix, i+1, StyleText.Render(member.FullName()), member.Age, StyleSlate.Render(string(member.Role)), FormatMoney(member.Wealth), isPrimary))
			b.WriteString(fmt.Sprintf("│      Ambição Pessoal: %-32s  Progresso: %-25s │\n",
				StyleSlate.Render(string(goalDesc)), RenderSmoothGauge(member.Goal.ProgressPct, 100, 5, "#38BDF8")))

			if len(member.Memories) > 0 {
				lastMem := member.Memories[0]
				b.WriteString(fmt.Sprintf("│      Memória Recente: [%s] %-56s │\n",
					StyleSlate.Render(string(lastMem.Type)), StyleSlate.Render(lastMem.Description)))
			}
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + StyleTitle.Render("🏦 HOLDING, RAMOS FAMILIARES & PROTEÇÃO DE CONTROLE") + "                                          │\n")
	if fam.Holding == nil {
		b.WriteString("│      Nenhuma holding constituída: ações pessoais estão expostas a inventário e impostos.   │\n")
		b.WriteString("│      " + StyleCyan.Render("[H] Constituir holding e integralizar 35% das participações pessoais") + "                    │\n")
	} else {
		holdingPortfolio := w.GetHoldingsForEntity(fam.ID)
		holdingValue := int64(0)
		for _, holding := range holdingPortfolio {
			holdingValue += holding.MarketValue
		}
		b.WriteString(fmt.Sprintf("│  %-28s  Coesão: %3d/100  Ativos: %-12s  Política: %-22s │\n", StyleGold.Render(fam.Holding.Name), fam.Holding.GovernanceCohesion, StyleGreen.Render(FormatMoney(holdingValue)), StyleSlate.Render(fam.Holding.VotingPolicy)))
		for _, branch := range fam.Branches {
			founder := branch.FounderPersonID
			if person := w.People[branch.FounderPersonID]; person != nil {
				founder = person.FullName()
			}
			b.WriteString(fmt.Sprintf("│  • %-20s  Líder %-20s  Lealdade %3d  Ambição %3d  %-20s │\n", StyleCyan.Render(branch.Name), founder, branch.Loyalty, branch.Ambition, StyleSlate.Render(branch.VotingStance)))
		}
		b.WriteString(fmt.Sprintf("│  Tributos sucessórios pagos: %-12s  %s │\n", StyleRed.Render(FormatMoney(fam.EstateTaxesPaid)), StyleCyan.Render("[B] convocar conselho familiar ($2M do trust)")))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Personal Equity Portfolio & Net Worth
	b.WriteString("│  " + StyleCyan.Render("💼 PORTFÓLIO DE AÇÕES & PARTICIPAÇÕES SOCIETÁRIAS DO PATRIARCA") + "                         │\n")
	holdings := w.GetHoldingsForEntity(player.ID)
	totalPortfolioVal := int64(0)
	totalAnnualDivs := int64(0)
	for _, h := range holdings {
		totalPortfolioVal += h.MarketValue
		totalAnnualDivs += h.AnnualDividendTotal
	}
	netWorth := player.Wealth + totalPortfolioVal

	b.WriteString(fmt.Sprintf("│  PATRIMÔNIO LÍQUIDO TOTAL (NET WORTH): %-20s  (Caixa: %-8s + Ações: %-8s) │\n",
		StyleGold.Render(FormatMoney(netWorth)), StyleGreen.Render(FormatMoney(player.Wealth)), StyleCyan.Render(FormatMoney(totalPortfolioVal))))
	b.WriteString(fmt.Sprintf("│  FLUXO ANUAL DE DIVIDENDOS PESSOAIS:   %-20s  POSIÇÕES ATIVAS: %-2d              │\n",
		StyleGreen.Render(FormatMoney(totalAnnualDivs)), len(holdings)))

	if len(holdings) > 0 {
		for _, h := range holdings {
			ctrlTag := ""
			if h.IsControlling {
				ctrlTag = " " + RenderBadge("Controlador", "green")
			} else if h.Percentage >= 10.0 {
				ctrlTag = " " + RenderBadge("Conselheiro", "gold")
			}
			b.WriteString(fmt.Sprintf("│  • %-22s %-6s Fatia: %-5.1f%%  Ações: %-9s  Valor: %-9s%s │\n",
				StyleCyan.Render(h.CorpName), StyleGold.Render(h.Ticker), h.Percentage, FormatMoney(h.Shares), StyleGold.Render(FormatMoney(h.MarketValue)), ctrlTag))
		}
	} else {
		b.WriteString("│      Nenhuma participação acionária registrada na carteira pessoal.                       │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Succession Will & Trust Directive
	b.WriteString("│  " + StyleGold.Render("📜 DIRETRIZES DO TESTAMENTO DINÁSTICO & SUCESSÃO DE PATRIMÔNIO") + "                              │\n")
	heirName := "Não Designado"
	if fam.Will.PrimaryHeirID != "" {
		if h, ok := w.People[fam.Will.PrimaryHeirID]; ok {
			heirName = h.FullName()
		}
	}
	b.WriteString(fmt.Sprintf("│  Sucessor Indicado: %-24s  Cota do Herdeiro: %-4s  Trust Fund: %-4s        │\n",
		StyleGreen.Render(heirName),
		StyleGold.Render(fmt.Sprintf("%.0f%%", fam.Will.HeirSharePct*100)),
		StylePurple.Render(fmt.Sprintf("%.0f%%", fam.Will.TrustPct*100))))
	b.WriteString(fmt.Sprintf("│  Divisão entre Demais Herdeiros: %-53s │\n",
		StyleSlate.Render(fmt.Sprintf("%.0f%% das ações e caixa partilhados igualmente", (1.0-fam.Will.HeirSharePct-fam.Will.TrustPct)*100))))
	b.WriteString(fmt.Sprintf("│  AÇÕES FAMILIARES: %s  %s  %s  %s │\n",
		StylePillDark.Render("[M] Casamento de Poder"),
		StylePillDark.Render("[T] Mentoria Herdeiro"),
		StylePillDark.Render("[X] Resolver Escândalo"),
		StylePillDark.Render("[P] Sucessor Primário")))
	b.WriteString(fmt.Sprintf("│  GOVERNANÇA: %s  %s  %s  %s │\n",
		StylePillGold.Render("[H] Holding Familiar"),
		StylePillDark.Render("[B] Conselho"),
		StylePillDark.Render("[F] Mútuo 2%"),
		StylePillDark.Render("[D] Aportar Trust")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

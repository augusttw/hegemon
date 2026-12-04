package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
)

// RenderDynasty renders the protagonist, family, trust, holdings and will.
func RenderDynasty(w *domain.World, selectedMemberIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	fam := w.GetPlayerFamily()
	if player == nil || fam == nil {
		return "Nenhum protagonista ou dinastia ativa."
	}

	holdings := w.GetHoldingsForEntity(player.ID)
	portfolioValue := int64(0)
	annualDividends := int64(0)
	for _, h := range holdings {
		portfolioValue += h.MarketValue
		annualDividends += h.AnnualDividendTotal
	}
	netWorth := player.Wealth + portfolioValue

	var b strings.Builder
	head := []string{
		fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(player.FullName()), StyleFaint.Render(fmt.Sprintf("%d anos", player.Age)), RenderBadge(genderLabel(player.Gender), "dark")),
		StyleMuted.Render(player.PositionTitle),
		"",
	}
	head = append(head, StatGrid(width-4, statCols(width), [][2]string{
		{"Patrimônio líquido", FormatMoney(netWorth)},
		{"Caixa pessoal", FormatMoney(player.Wealth)},
		{"Ações", FormatMoney(portfolioValue)},
		{"Dividendos/ano", FormatMoney(annualDividends)},
		{"Caixa dois", FormatMoney(fam.SlushFundCash)},
		{"Risco de governança", fmt.Sprintf("%d/100", w.RelatedPartyRisk)},
		{"Salário anual", FormatMoney(player.Salary)},
		{"Cargo", string(player.Role)},
	})...)
	head = append(head,
		"",
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("Saúde"), Bar(float64(player.Health), 16, fmt.Sprintf("%d", player.Health)), StyleFaint.Render("Confiança"), Bar(float64(player.PublicTrust), 16, fmt.Sprintf("%d", player.PublicTrust))),
	)
	b.WriteString(strings.Join(Panel("PROTAGONISTA", width, head...), "\n"))

	attr := player.Attributes
	attributes := [][2]string{
		{"Inteligência", fmt.Sprintf("%d", attr.Intelligence)},
		{"Ambição", fmt.Sprintf("%d", attr.Ambition)},
		{"Disciplina", fmt.Sprintf("%d", attr.Discipline)},
		{"Finanças", fmt.Sprintf("%d", attr.Finance)},
		{"Liderança", fmt.Sprintf("%d", attr.Leadership)},
		{"Tecnologia", fmt.Sprintf("%d", attr.Technology)},
		{"Política", fmt.Sprintf("%d", attr.Politics)},
		{"Network", fmt.Sprintf("%d", attr.Network)},
		{"Negociação", fmt.Sprintf("%d", attr.Negotiation)},
		{"Criatividade", fmt.Sprintf("%d", attr.Creativity)},
	}
	attrBody := []string{}
	for i := 0; i < len(attributes); i += 2 {
		line := fmt.Sprintf("%s %s", StyleFaint.Render(Fit(attributes[i][0], 13)), MiniGauge(parseSmallInt(attributes[i][1]), 8)+" "+StyleText.Render(attributes[i][1]))
		if i+1 < len(attributes) {
			line += fmt.Sprintf("   %s %s", StyleFaint.Render(Fit(attributes[i+1][0], 13)), MiniGauge(parseSmallInt(attributes[i+1][1]), 8)+" "+StyleText.Render(attributes[i+1][1]))
		}
		attrBody = append(attrBody, line)
	}
	traits := make([]string, 0, len(player.Traits))
	for _, t := range player.Traits {
		traits = append(traits, string(t))
	}
	attrBody = append(attrBody, "", StyleFaint.Render("Traços: ")+StyleText.Render(strings.Join(traits, " · ")))
	b.WriteString("\n" + strings.Join(Panel("COMPETÊNCIAS", width, attrBody...), "\n"))

	spouse := "Solteiro(a) — cortejo aberto para pactos matrimoniais"
	if player.SpouseID != "" {
		if sp := w.People[player.SpouseID]; sp != nil {
			spouse = fmt.Sprintf("%s (%d anos) · fortuna %s", sp.FullName(), sp.Age, FormatMoney(sp.Wealth))
		}
	}
	famBody := []string{
		fmt.Sprintf("%s  %s  %s", StyleGold.Bold(true).Render("CASA "+strings.ToUpper(fam.Surname)), StyleFaint.Render(fmt.Sprintf("prestígio %d/100", fam.Prestige)), StyleFaint.Render(fmt.Sprintf("geração %d", fam.GenerationsCount))),
		fmt.Sprintf("%s %s  %s %s", StyleFaint.Render("Fundo fiduciário"), FormatMoney(fam.TrustFundCash), StyleFaint.Render("Cônjuge"), StyleText.Render(Truncate(spouse, width-30))),
		"",
		StyleFaint.Render("MEMBROS & HERDEIROS"),
	}
	for i, memberID := range fam.MemberIDs {
		member := w.People[memberID]
		if member == nil {
			continue
		}
		cursor := "  "
		if i == selectedMemberIdx {
			cursor = StyleGold.Render("▸ ")
		}
		heir := ""
		if fam.Will.PrimaryHeirID == member.ID {
			heir = " " + RenderBadge("herdeiro", "green")
		}
		famBody = append(famBody,
			fmt.Sprintf("%s%s  %s  %s%s", cursor, StyleText.Render(Fit(Truncate(member.FullName(), 24), 24)), StyleFaint.Render(fmt.Sprintf("%d anos", member.Age)), StyleMuted.Render(string(member.Role)), heir),
			fmt.Sprintf("   %s %s  %s %s", StyleFaint.Render("patrimônio"), FormatMoney(member.Wealth), StyleFaint.Render("objetivo"), StyleMuted.Render(Truncate(string(member.Goal.Type), 26))),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("DINASTIA", width, famBody...), "\n"))

	holdingBody := []string{}
	if fam.Holding == nil {
		holdingBody = append(holdingBody,
			StyleMuted.Render("Nenhuma holding constituída: as ações pessoais ficam expostas a inventário e imposto sucessório."),
			StyleKey.Render("H")+StyleMuted.Render("  constituir holding e integralizar 35% das participações pessoais"),
		)
	} else {
		value := int64(0)
		for _, h := range w.GetHoldingsForEntity(fam.ID) {
			value += h.MarketValue
		}
		holdingBody = append(holdingBody,
			fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(fam.Holding.Name), StyleFaint.Render(fmt.Sprintf("coesão %d/100", fam.Holding.GovernanceCohesion)), FormatMoney(value)),
		)
		for _, branch := range fam.Branches {
			founder := branch.FounderPersonID
			if p := w.People[branch.FounderPersonID]; p != nil {
				founder = p.FullName()
			}
			holdingBody = append(holdingBody, fmt.Sprintf("  %s  %s  %s", StyleText.Render(Truncate(branch.Name, 22)), StyleFaint.Render("líder "+founder), StyleMuted.Render(fmt.Sprintf("lealdade %d · ambição %d", branch.Loyalty, branch.Ambition))))
		}
	}
	b.WriteString("\n" + strings.Join(Panel("HOLDING & GOVERNANÇA", width, holdingBody...), "\n"))

	portBody := []string{}
	if len(holdings) == 0 {
		portBody = append(portBody, StyleMuted.Render("Nenhuma participação acionária na carteira pessoal."))
	}
	for _, h := range holdings {
		tag := ""
		if h.IsControlling {
			tag = " " + RenderBadge("controle", "green")
		} else if h.Percentage >= 10 {
			tag = " " + RenderBadge("relevante", "gold")
		}
		portBody = append(portBody,
			fmt.Sprintf("%s  %s  %s  %s%s", StyleText.Render(Fit(Truncate(h.CorpName, 24), 24)), StyleFaint.Render(h.Ticker), FormatShares(h.Shares), FormatMoney(h.MarketValue), tag),
			fmt.Sprintf("   %s %s  %s %s", StyleFaint.Render("fatia"), MiniGauge(h.Percentage, 8)+" "+StyleText.Render(fmt.Sprintf("%.1f%%", h.Percentage)), StyleFaint.Render("dividendos/ano"), FormatMoney(h.AnnualDividendTotal)),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("PORTFÓLIO PESSOAL", width, portBody...), "\n"))

	heirName := "não designado"
	if h := w.People[fam.Will.PrimaryHeirID]; h != nil {
		heirName = h.FullName()
	}
	willBody := []string{
		fmt.Sprintf("%s %s  %s %.0f%%  %s %.0f%%", StyleFaint.Render("Sucessor:"), StyleText.Render(heirName), StyleFaint.Render("herdeiro:"), fam.Will.HeirSharePct*100, StyleFaint.Render("trust:"), fam.Will.TrustPct*100),
		fmt.Sprintf("%s %.0f%%", StyleFaint.Render("Demais herdeiros:"), (1-fam.Will.HeirSharePct-fam.Will.TrustPct)*100),
		"",
		StyleKey.Render("M") + StyleMuted.Render(" casamento   ") + StyleKey.Render("T") + StyleMuted.Render(" mentoria   ") + StyleKey.Render("P") + StyleMuted.Render(" sucessor   ") + StyleKey.Render("X") + StyleMuted.Render(" escândalo"),
	}
	b.WriteString("\n" + strings.Join(Panel("TESTAMENTO & SUCESSÃO", width, willBody...), "\n"))
	return b.String()
}

func parseSmallInt(value string) float64 {
	var n int
	fmt.Sscanf(value, "%d", &n)
	return float64(n)
}

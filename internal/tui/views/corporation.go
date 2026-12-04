package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
)

// RenderCorporation renders the corporate balance sheet, cap table,
// governance and credit lines.
func RenderCorporation(w *domain.World, selectedDebtIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}
	player := w.GetPlayer()

	statusBadge := RenderBadge("Capital fechado", "dark")
	if corp.IsPubliclyTraded {
		statusBadge = RenderBadge("Capital aberto", "green")
	}
	if corp.UnderJudicialRecovery {
		statusBadge = RenderBadge("Recuperação judicial", "red")
	} else if corp.IsBankrupt {
		statusBadge = RenderBadge("Falência", "red")
	}

	leverage := 0.0
	if corp.Valuation > 0 {
		leverage = float64(corp.TotalDebt) / float64(corp.Valuation)
	}
	levBadge := RenderBadge(fmt.Sprintf("%.2fx", leverage), "green")
	if leverage > 0.4 {
		levBadge = RenderBadge(fmt.Sprintf("%.2fx alto", leverage), "red")
	} else if leverage > 0.2 {
		levBadge = RenderBadge(fmt.Sprintf("%.2fx médio", leverage), "gold")
	}

	monthRev := corp.TrailingAnnualRevenue / 12
	monthNet := corp.TrailingAnnualNet / 12
	margin := 0.0
	if corp.TrailingAnnualRevenue > 0 {
		margin = float64(corp.TrailingAnnualNet) / float64(corp.TrailingAnnualRevenue) * 100
	}
	head := []string{
		fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(corp.Name), StyleMuted.Render(corp.Ticker)),
		fmt.Sprintf("%s  ·  %s  ·  %s", statusBadge, StyleFaint.Render("rating "+corp.EvaluateCreditRating()), levBadge),
		"",
	}
	head = append(head, StatGrid(width-4, statCols(width), [][2]string{
		{"Valuation", FormatMoney(corp.Valuation)},
		{"Caixa", FormatMoney(corp.Cash)},
		{"Dívida total", FormatMoney(corp.TotalDebt)},
		{"Receita/mês", FormatMoney(monthRev)},
		{"Lucro/mês", fmt.Sprintf("%s (%+.1f%%)", FormatMoney(monthNet), margin)},
		{"Preço/ação", fmt.Sprintf("$%.2f", corp.SharePrice)},
		{"Ações", FormatShares(corp.TotalShares)},
		{"Fundamento", FormatMoney(corp.FundamentalValue)},
		{"Segurança", fmt.Sprintf("%d/100", corp.SecurityRating)},
		{"Marca corporativa", fmt.Sprintf("%d/100", corp.BrandRating)},
	})...)

	var b strings.Builder
	b.WriteString(strings.Join(Panel("BALANÇO CORPORATIVO", width, head...), "\n"))

	// Executive seats
	leadership := []struct{ label, id string }{{"CEO", corp.CEO_ID}, {"CFO", corp.CFO_ID}, {"COO", corp.COO_ID}, {"CTO", corp.CTO_ID}}
	execBody := []string{}
	for _, seat := range leadership {
		name, detail := "VACANTE", "assento sem titular"
		nameStyle := StyleRed
		if exec := w.People[seat.id]; exec != nil && exec.IsAlive {
			name = exec.FullName()
			detail = fmt.Sprintf("Capacidade %d · %s/ano", exec.Attributes.OverallScore(), FormatMoney(exec.Salary))
			nameStyle = StyleText
			if exec.Contract != nil {
				detail = fmt.Sprintf("Performance %d · Moral %d · %s/ano", exec.Contract.PerformanceRating, exec.Contract.Morale, FormatMoney(exec.Contract.AnnualSalary))
			}
		}
		execBody = append(execBody, fmt.Sprintf("%s  %s  %s", StyleKey.Render(Fit(seat.label, 4)), nameStyle.Render(Fit(name, 22)), StyleFaint.Render(detail)))
	}
	execBody = append(execBody, "", StyleMuted.Render(fmt.Sprintf("%d candidatos no mercado executivo · [H] contratar", len(w.ExecutiveMarket))))
	b.WriteString("\n" + strings.Join(Panel("DIRETORIA EXECUTIVA", width, execBody...), "\n"))

	// Cap table
	capBody := []string{}
	playerPct := corp.GetOwnershipPercentage(player.ID)
	control := StyleGreen.Bold(true).Render("Controle majoritário absoluto")
	if playerPct < 50 {
		allied := playerPct
		for _, m := range corp.Board {
			if !m.IsPlayer && m.Approval >= 60 && corp.TotalShares > 0 {
				allied += float64(m.SharesOwned) / float64(corp.TotalShares) * 100
			}
		}
		if allied >= 50 {
			control = StyleGold.Bold(true).Render(fmt.Sprintf("Controle por bloco (%.1f%%)", allied))
		} else {
			control = StyleRed.Bold(true).Render("Controle minoritário vulnerável")
		}
	}
	capBody = append(capBody,
		fmt.Sprintf("%s  %s", StyleFaint.Render("Seu controle:"), control),
		Bar(playerPct, 24, fmt.Sprintf("%.1f%%", playerPct)),
		"",
	)
	holders := make([]string, 0, len(corp.CapTable))
	for holder := range corp.CapTable {
		holders = append(holders, holder)
	}
	sort.Slice(holders, func(i, j int) bool {
		return corp.CapTable[holders[i]] > corp.CapTable[holders[j]]
	})
	for _, holder := range holders {
		shares := corp.CapTable[holder]
		if shares <= 0 {
			continue
		}
		pct := float64(shares) / float64(corp.TotalShares) * 100
		category, name := "Investidor", holder
		if p, ok := w.People[holder]; ok {
			name = p.FullName()
			category = "Executivo"
			if p.FamilyID == player.FamilyID {
				category = "Família"
			}
		} else if c, ok := w.Corporations[holder]; ok {
			name, category = c.Name, "Megacorp"
		} else if holder == "Public Float" || holder == "public_float" {
			name, category = "Investidores públicos", "Free float"
		} else if holder == "Institutional" || strings.HasPrefix(holder, "inst_") || strings.HasPrefix(holder, "fund_") {
			category = "Fundo"
			if fund := w.InstitutionalFunds[holder]; fund != nil {
				name = fund.Name
			} else {
				name = "Fundos institucionais"
			}
		} else if holder == "creditors_syndicate" {
			name, category = "Sindicato de credores", "Credores"
		}
		capBody = append(capBody,
			fmt.Sprintf("%s %s  %s  %s", StyleFaint.Render(Fit(category, 11)), StyleText.Render(Fit(Truncate(name, 24), 24)), FitLeft(FormatShares(shares), 13), MiniGauge(pct, 7)+" "+StyleFaint.Render(fmt.Sprintf("%.1f%%", pct))),
		)
	}
	if corp.DividendPayoutPct > 0 {
		capBody = append(capBody, "", fmt.Sprintf("%s %.0f%%  %s %s", StyleFaint.Render("Dividendos:"), corp.DividendPayoutPct*100, StyleFaint.Render("pagos:"), FormatMoney(corp.DividendsPaid)))
	} else {
		capBody = append(capBody, "", StyleMuted.Render("Política atual: reinvestimento total (0% de dividendos)."))
	}
	b.WriteString("\n" + strings.Join(Panel("CAP TABLE & CONTROLE", width, capBody...), "\n"))

	// Corporate holdings & subsidiaries
	holdingBody := []string{}
	holdingIDs := make([]string, 0)
	for id, target := range w.Corporations {
		if target == nil || target.IsBankrupt || id == corp.ID {
			continue
		}
		if corp.CapTable[id] > 0 {
			holdingIDs = append(holdingIDs, id)
		}
	}
	sort.Strings(holdingIDs)
	totalInvestment := int64(0)
	for _, id := range holdingIDs {
		target := w.Corporations[id]
		info := InspectControl(w, target)
		shares := target.CapTable[corp.ID]
		value := int64(float64(shares) * target.SharePrice)
		totalInvestment += value
		status := StyleMuted.Render(info.Status)
		if info.IsSubsidiary {
			status = StyleGreen.Bold(true).Render("Subsidiária")
		} else if info.TotalPct >= 10 {
			status = StyleGold.Bold(true).Render("Assento no conselho")
		}
		seat := "sem assento"
		if info.HasSeat {
			seat = info.SeatTitle
		}
		holdingBody = append(holdingBody,
			fmt.Sprintf("%s  %s  %s  %s", StyleText.Bold(true).Render(Truncate(target.Name, 26)), StyleFaint.Render(target.Ticker), status, StyleMuted.Render(seat)),
			fmt.Sprintf("   empresa %.1f%% · grupo %.1f%% · %s", info.CorpPct, info.TotalPct, FormatMoney(value)),
		)
	}
	if len(holdingBody) == 0 {
		holdingBody = append(holdingBody, StyleMuted.Render("Nenhuma participação corporativa. Use Mercados (5) → B para comprar ações com o caixa da empresa."))
	} else {
		holdingBody = append(holdingBody, "", fmt.Sprintf("%s %s", StyleFaint.Render("Valor de mercado das participações:"), FormatMoney(totalInvestment)))
	}
	b.WriteString("\n" + strings.Join(Panel("SUBSIDIÁRIAS & PARTICIPAÇÕES", width, holdingBody...), "\n"))

	// Debt
	debtBody := []string{}
	if len(corp.DebtFacilities) == 0 {
		debtBody = append(debtBody, StyleMuted.Render("Nenhuma dívida ativa. Balanço desalavancado."))
	} else {
		for i, d := range corp.DebtFacilities {
			cursor := "  "
			if i == selectedDebtIdx {
				cursor = "▸ "
			}
			kind := ""
			if d.IsFamilyLoan {
				kind = RenderBadge("mútuo familiar", "purple")
			}
			debtBody = append(debtBody,
				fmt.Sprintf("%s%s  %s  %s  %s %s", StyleGold.Render(cursor), StyleText.Render(Fit(Truncate(d.CreditorName, 28), 28)), FormatMoney(d.Principal), StyleFaint.Render(fmt.Sprintf("%.2f%%", d.InterestRate*100)), StyleFaint.Render(fmt.Sprintf("%d sem", d.MaturityWeeks)), kind),
			)
		}
	}
	if len(corp.DebtFacilities) > 0 {
		debtBody = append(debtBody, "", StyleKey.Render("R")+StyleMuted.Render("  amortizar até $25M do contrato selecionado (↑/↓)"))
	}
	b.WriteString("\n" + strings.Join(Panel("DÍVIDAS & CRÉDITO", width, debtBody...), "\n"))

	// Banks
	bankBody := []string{}
	for _, bank := range corporation.AvailableBanks() {
		country := countryName(w, bank.CountryID)
		bankBody = append(bankBody,
			fmt.Sprintf("%s  %s  %s  %s", StyleText.Render(Fit(Truncate(bank.Name, 28), 28)), StyleFaint.Render(fmt.Sprintf("taxa %.2f%%", bank.BaseRate*100)), StyleFaint.Render("teto "+FormatMoney(bank.MaxLoanCap)), StyleMuted.Render(country)),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("MERCADO BANCÁRIO", width, bankBody...), "\n"))

	// Board
	boardBody := []string{}
	for i, m := range corp.Board {
		name := m.PersonID
		if m.IsPlayer {
			name = "Protagonista"
		} else if p, ok := w.People[m.PersonID]; ok {
			name = p.FullName()
		}
		pref := "Crescimento"
		switch m.Preference {
		case corporation.DirectorPrefDividends:
			pref = "Dividendos"
		case corporation.DirectorPrefInnovation:
			pref = "Inovação"
		case corporation.DirectorPrefConservative:
			pref = "Conservador"
		}
		boardBody = append(boardBody,
			fmt.Sprintf("[%d] %s  %s", i+1, StyleText.Render(Fit(Truncate(name, 22), 22)), StyleMuted.Render(m.SeatTitle)),
			fmt.Sprintf("    %s %s  %s %s  %s %s", StyleFaint.Render("aprovação"), MiniGauge(float64(m.Approval), 6), StyleFaint.Render("lealdade"), MiniGauge(float64(m.Loyalty), 6), StyleFaint.Render("perfil"), StyleText.Render(pref)),
		)
	}
	if player != nil && corp.CEO_ID != player.ID {
		boardBody = append(boardBody, "", StyleKey.Render("K")+StyleMuted.Render("  articular moção de destituição do CEO (proxy fight, custa $5M)"))
	} else if player != nil {
		boardBody = append(boardBody, "", StyleGreen.Render("Você é o CEO desta corporação."))
	}
	b.WriteString("\n" + strings.Join(Panel("CONSELHO DE ADMINISTRAÇÃO", width, boardBody...), "\n"))

	contractBody := []string{}
	for _, contract := range w.IntercompanyContracts {
		if contract.BuyerCorpID != corp.ID && contract.SellerCorpID != corp.ID {
			continue
		}
		counterpartID := contract.SellerCorpID
		role := "contratada"
		if contract.SellerCorpID == corp.ID {
			counterpartID = contract.BuyerCorpID
			role = "contratante"
		}
		counterpart := counterpartID
		if c := w.Corporations[counterpartID]; c != nil {
			counterpart = c.Name
		}
		mode := RenderBadge("sigiloso", "red")
		if contract.Disclosed {
			mode = RenderBadge("divulgado", "gold")
		}
		related := ""
		if contract.RelatedParty {
			related = "  " + RenderBadge("parte relacionada", "purple")
		}
		contractBody = append(contractBody,
			fmt.Sprintf("%s %s  %s", StyleText.Render(string(contract.Service)), StyleMuted.Render(role+": "+Truncate(counterpart, 22)), mode+related),
			fmt.Sprintf("   %s/semana · %d semanas restantes", FormatMoney(contract.WeeklyAmount), contract.RemainingWeeks),
		)
	}
	if len(contractBody) == 0 {
		contractBody = append(contractBody, StyleMuted.Render("Nenhum contrato intercompany ativo. Pressione T para contratar outra empresa."))
	}
	b.WriteString("\n" + strings.Join(Panel("CONTRATOS INTERCOMPANY", width, contractBody...), "\n"))

	return b.String()
}

func statCols(width int) int {
	switch {
	case width >= 96:
		return 4
	case width >= 72:
		return 2
	default:
		return 2
	}
}

func countryName(w *domain.World, countryID string) string {
	if c, ok := w.Countries[countryID]; ok && c.Name != "" {
		return c.Name
	}
	return countryID
}

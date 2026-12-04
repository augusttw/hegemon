package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
	"strings"
)

// RenderCorporation renders corporate finance, balance sheet, debt facilities, cap table, and board governance.
func RenderCorporation(w *domain.World, selectedDebtIdx int, width int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	if corp == nil {
		return "Nenhuma corporação ativa do jogador."
	}
	player := w.GetPlayer()

	status := RenderBadge("Capital Fechado", "dark")
	if corp.IsPubliclyTraded {
		status = RenderBadge("IPO Aberto em Bolsa", "green")
	}

	leverage := float64(corp.TotalDebt) / float64(corp.Valuation)
	levBadge := RenderBadge(fmt.Sprintf("%.2fx Alavancagem", leverage), "green")
	if leverage > 0.4 {
		levBadge = RenderBadge(fmt.Sprintf("%.2fx Alavancagem Alta", leverage), "red")
	} else if leverage > 0.2 {
		levBadge = RenderBadge(fmt.Sprintf("%.2fx Alavancagem Moderada", leverage), "gold")
	}

	var priceVals []float64
	for _, q := range corp.PriceHistory {
		priceVals = append(priceVals, q.Close)
	}
	if len(priceVals) == 0 {
		priceVals = []float64{corp.SharePrice}
	}
	spark := RenderSparkline(priceVals, 10)
	creditRating := corp.EvaluateCreditRating()
	creditBadge := RenderBadge(creditRating, "green")
	if creditRating == "BBB" {
		creditBadge = RenderBadge(creditRating, "gold")
	} else if creditRating == "B" || creditRating == "CCC" {
		creditBadge = RenderBadge(creditRating, "red")
	}
	if corp.UnderJudicialRecovery {
		status = RenderBadge("RECUPERAÇÃO JUDICIAL (CH.11)", "red")
	}

	b.WriteString("╭─ " + StyleTitle.Render("🏛 BALANÇO CORPORATIVO, TESOURARIA & MERCADO DE CAPITAIS") + " ───────────────────╮\n")
	b.WriteString(fmt.Sprintf("│  EMPRESA:     %-28s  TICKER: %-6s  STATUS: %-26s │\n",
		StyleText.Render(corp.Name), StyleText.Render(corp.Ticker), status))
	b.WriteString(fmt.Sprintf("│  VALUATION:   %-15s  PREÇO/AÇÃO: $%-6.2f %s  TOTAL AÇÕES: %-10s │\n",
		StyleText.Render(FormatMoney(corp.Valuation)), corp.SharePrice, StyleCyan.Render(spark), FormatMoney(corp.TotalShares)))
	b.WriteString(fmt.Sprintf("│  CAIXA:       %-15s  DÍVIDA TOTAL:%-14s  RATING: %s  RISCO: %-8s │\n",
		StyleGreen.Render(FormatMoney(corp.Cash)), StyleRed.Render(FormatMoney(corp.TotalDebt)), creditBadge, levBadge))
	b.WriteString(fmt.Sprintf("│  RECEITA/ANO: %-15s  LUCRO LÍQUIDO:%-14s  DIVIDENDOS:    %-13s  │\n",
		StyleGreen.Render(FormatMoney(corp.AnnualRevenue)), StyleGreen.Render(FormatMoney(corp.AnnualNetIncome)), StyleText.Render(FormatMoney(corp.DividendsPaid))))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + StyleTitle.Render("◆ DIRETORIA EXECUTIVA & MERCADO DE TALENTOS") + "                                               │\n")
	leadership := []struct{ label, id string }{{"CEO", corp.CEO_ID}, {"CFO", corp.CFO_ID}, {"COO", corp.COO_ID}, {"CTO", corp.CTO_ID}}
	for _, seat := range leadership {
		name, detail := "VACANTE", "capacidade indisponível"
		nameStyle := StyleRed
		if executive := w.People[seat.id]; executive != nil {
			name = executive.FullName()
			detail = fmt.Sprintf("Capacidade %d • Salário %s", executive.Attributes.OverallScore(), FormatMoney(executive.Salary))
			nameStyle = StyleText
			if executive.Contract != nil {
				detail = fmt.Sprintf("Performance %d • Moral %d • %s/ano", executive.Contract.PerformanceRating, executive.Contract.Morale, FormatMoney(executive.Contract.AnnualSalary))
			}
		}
		b.WriteString(fmt.Sprintf("│  %-3s  %-25s  %-56s │\n", seat.label, nameStyle.Render(name), StyleSlate.Render(detail)))
	}
	b.WriteString(fmt.Sprintf("│  HEADHUNTER: %d candidatos globais disponíveis  %s │\n", len(w.ExecutiveMarket), StyleCyan.Render("[H] contratar melhor candidato disponível")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Ownership Cap Table & Corporate Control
	b.WriteString("│  " + StyleTitle.Render("📊 QUADRO SOCIETÁRIO (CAP TABLE), CONTROLE VOTANTE & PROVENTOS") + "                        │\n")
	pPct := corp.GetOwnershipPercentage(player.ID)
	pGauge := RenderSmoothGauge(pPct, 100, 7, "#10B981")

	controlStatus := StyleGreen.Render("★ CONTROLE MAJORITÁRIO ABSOLUTO (>50% DOS VOTOS)")
	if pPct < 50.0 {
		// Calculate coalition power with friendly board members & family
		alliedPct := pPct
		for _, m := range corp.Board {
			if !m.IsPlayer && m.Approval >= 60 {
				alliedPct += (float64(m.SharesOwned) / float64(corp.TotalShares)) * 100.0
			}
		}
		if alliedPct >= 50.0 {
			controlStatus = StyleGold.Render(fmt.Sprintf("● CONTROLE POR BLOCO ACIONÁRIO & ALIANÇAS (%.1f%%)", alliedPct))
		} else {
			controlStatus = StyleRed.Render("⚠ CONTROLE MINORITÁRIO VULNERÁVEL A TAKEOVER / PROXY FIGHT")
		}
	}
	b.WriteString(fmt.Sprintf("│  STATUS DE COMANDO: %-81s │\n", controlStatus))

	payoutPctStr := fmt.Sprintf("%.0f%%", corp.DividendPayoutPct*100)
	if corp.DividendPayoutPct == 0 {
		payoutPctStr = "0% (Reinvestimento Total)"
	}
	b.WriteString(fmt.Sprintf("│  POLÍTICA DE DIVIDENDOS: %-18s  TOTAL PAGO NO ANO: %-26s │\n",
		StyleGold.Render(payoutPctStr), StyleGold.Render(FormatMoney(corp.DividendsPaid))))
	b.WriteString("│                                                                                            │\n")

	b.WriteString(fmt.Sprintf("│  • [Protagonista] %-20s %10s ações  %s (%5.1f%% Votos) │\n",
		StyleGreen.Render("Você (Fundador)"), FormatMoney(corp.CapTable[player.ID]), pGauge, pPct))

	// Categorized Shareholders
	for holder, shares := range corp.CapTable {
		if holder != player.ID && shares > 0 {
			pct := (float64(shares) / float64(corp.TotalShares)) * 100.0
			hGauge := RenderSmoothGauge(pct, 100, 7, "#38BDF8")

			holderCategory := "Investidor"
			holderName := holder
			if p, ok := w.People[holder]; ok {
				holderName = p.FullName()
				if p.FamilyID == player.FamilyID {
					holderCategory = "Família"
				} else {
					holderCategory = "Executivo"
				}
			} else if c, ok := w.Corporations[holder]; ok {
				holderCategory = "Megacorp"
				holderName = c.Name
			} else if holder == "Public Float" || holder == "public_float" {
				holderCategory = "Free Float"
				holderName = "Investidores Públicos (Bolsa)"
			} else if holder == "Institutional" || strings.HasPrefix(holder, "inst_") || strings.HasPrefix(holder, "fund_") {
				holderCategory = "Fundo Inst."
				if fund := w.InstitutionalFunds[holder]; fund != nil {
					holderName = fund.Name
				} else {
					holderName = "Fundos Soberanos / Institucionais"
				}
			}

			b.WriteString(fmt.Sprintf("│  • [%-10s] %-20s %10s ações  %s (%5.1f%% Votos) │\n",
				StyleSlate.Render(holderCategory), StyleCyan.Render(holderName), FormatMoney(shares), hGauge, pct))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Credit Lines & Outstanding Debt
	b.WriteString("│  " + StyleRed.Render("💳 LINHAS DE CRÉDITO BANCÁRIAS & MÚTUOS ATIVOS") + "                                            │\n")
	if len(corp.DebtFacilities) > 0 {
		for i, d := range corp.DebtFacilities {
			prefix := "  "
			if i == selectedDebtIdx {
				prefix = "► "
			}

			creditorRender := d.CreditorName
			if d.IsFamilyLoan {
				creditorRender = StylePurple.Render(d.CreditorName) + " " + RenderBadge("Mútuo 2.0%", "purple")
			} else {
				creditorRender = StyleCyan.Render(d.CreditorName)
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %-36s Principal: %-10s Taxa: %-4.2f%% Venc: %-3d sem │\n",
				prefix, i+1, creditorRender, StyleRed.Render(FormatMoney(d.Principal)), d.InterestRate*100, d.MaturityWeeks))
		}
	} else {
		b.WriteString("│      Nenhuma dívida ativa. Balanço 100% desalavancado e livre de encargos.                 │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Available Banks in the Global Financial System
	b.WriteString("│  " + StyleGold.Render("🏦 MERCADO BANCÁRIO & INSTITUIÇÕES FINANCEIRAS CREDORAS") + "                                  │\n")
	for _, bank := range corporation.AvailableBanks() {
		b.WriteString(fmt.Sprintf("│  • %-28s  Taxa Base: %-4.2f%%  Teto: %-8s  Rating Mín: %-3s  %-15s │\n",
			StyleGold.Render(bank.Name), bank.BaseRate*100, FormatMoney(bank.MaxLoanCap), StyleCyan.Render(bank.MinRating), StyleSlate.Render(bank.CountryID)))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Board of Directors
	b.WriteString("│  " + StylePurple.Render("👥 CONSELHO DE ADMINISTRAÇÃO (BOARD OF DIRECTORS) & DIRETRIZES") + "                             │\n")
	for i, m := range corp.Board {
		appGauge := RenderSmoothGauge(float64(m.Approval), 100, 5, "#38BDF8")
		loyGauge := RenderSmoothGauge(float64(m.Loyalty), 100, 5, "#34D399")

		pName := m.PersonID
		if m.IsPlayer {
			pName = "Protagonista (Você)"
		} else if p, ok := w.People[m.PersonID]; ok {
			pName = p.FullName()
		}

		prefBadge := RenderBadge("Crescimento", "green")
		switch m.Preference {
		case corporation.DirectorPrefDividends:
			prefBadge = RenderBadge("Dividendos", "gold")
		case corporation.DirectorPrefInnovation:
			prefBadge = RenderBadge("Inovação P&D", "purple")
		case corporation.DirectorPrefConservative:
			prefBadge = RenderBadge("Conservador", "red")
		}

		b.WriteString(fmt.Sprintf("│  [%d] %-24s  Assento: %-20s  Aprovação: %s  Lealdade: %s │\n",
			i+1, StyleGold.Render(pName), StyleSlate.Render(m.SeatTitle), appGauge, loyGauge))
		b.WriteString(fmt.Sprintf("│      Diretriz: %-22s  Exigência: %-44s │\n",
			prefBadge, StyleCyan.Render(m.Demands)))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES SOCIETÁRIAS: %s  %s  %s  %s │\n",
		StylePillDark.Render("[O] OPA Hostil"),
		StylePillDark.Render("[W] Poison Pill"),
		StylePillDark.Render("[I] Propor IPO"),
		StylePillDark.Render("[E] Emitir Ações (Diluição)")))
	b.WriteString(fmt.Sprintf("│  GOVERNANÇA & CRÉDITO: %s  %s  %s  %s │\n",
		StylePillDark.Render("[V] Votação"),
		StylePillDark.Render("[C] Bonificar Conselheiro"),
		StylePillDark.Render("[P] Dividendos"),
		StylePillDark.Render("[D] Empréstimo")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

package views

import (
	"fmt"
	"hegemon/internal/domain"
	"hegemon/internal/domain/politics"
	"sort"
	"strings"
)

// RenderPolitics renders national parliamentary politics, legislation, and corporate lobbying.
func RenderPolitics(w *domain.World, selectedTenderIdx int, width int) string {
	if width > 0 && width < 96 {
		return renderCompactPolitics(w, selectedTenderIdx)
	}
	var b strings.Builder
	pCorp := w.GetPlayerCorp()
	countryID := "country_aethelgard"
	if pCorp != nil {
		countryID = pCorp.CountryID
	}

	parl := w.Parliaments[countryID]
	salience := w.IssueSalience[countryID]

	b.WriteString("╭─ " + StyleTitle.Render("🏛 PODER DE ESTADO, LEGISLAÇÃO & LOBBYING POLÍTICO") + " ─────────────────────────╮\n")
	if parl != nil {
		pmStr := "Gabinete de Coalizão"
		if parl.PrimeMinisterPersonID != "" {
			if pm, ok := w.People[parl.PrimeMinisterPersonID]; ok {
				pmStr = fmt.Sprintf("%s (%s)", pm.FullName(), pm.PositionTitle)
			}
		}

		b.WriteString(fmt.Sprintf("│  PARLAMENTO: %-18s  PRIMEIRO-MINISTRO: %-38s │\n",
			StyleText.Render(countryID), StyleText.Render(pmStr)))
		b.WriteString(fmt.Sprintf("│  CADEIRAS TOTAIS: %-3d          PRÓXIMA ELEIÇÃO GERAL: %-27s │\n",
			parl.TotalSeats, StyleRed.Render(fmt.Sprintf("%d semanas", parl.WeeksUntilElection))))
		b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

		// Parliamentary Parties
		b.WriteString("│  " + StyleTitle.Render("🗳 BANCADAS PARLAMENTARES & GOVERNABILIDADE") + "                                                  │\n")
		for _, party := range parl.Parties {
			statusBadge := RenderBadge("Oposição", "dark")
			nameRender := StyleSlate.Render(party.Name)
			if party.InPower {
				statusBadge = RenderBadge("GOVERNISTA", "green")
				nameRender = StyleText.Render(party.Name)
			}
			seatGauge := RenderSmoothGauge(float64(party.Seats), float64(parl.TotalSeats), 6, "#38BDF8")
			b.WriteString(fmt.Sprintf("│  • %-26s  %s (%3d cad.)  Afinidade: %3.0f%%  %-14s │\n",
				nameRender, seatGauge, party.Seats, party.CorporateAffinity, statusBadge))
		}
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Issue Salience (Agenda da Opinião Pública)
	if salience != nil {
		b.WriteString("│  " + StyleTitle.Render("📊 AGENDA PÚBLICA & RELEVÂNCIA TEMÁTICA (ISSUE SALIENCE)") + "                                     │\n")
		b.WriteString(fmt.Sprintf("│  Custo de Vida:   %s  Empregos: %s  Anti-Monopólio: %s │\n",
			RenderSmoothGauge(float64(salience.LivingCosts), 100, 4, "#38BDF8"),
			RenderSmoothGauge(float64(salience.JobSecurity), 100, 4, "#38BDF8"),
			RenderSmoothGauge(float64(salience.TechMonopolies), 100, 4, "#38BDF8")))
		b.WriteString(fmt.Sprintf("│  Defesa Nacional: %s  Saúde:    %s  Transição Verde: %s │\n",
			RenderSmoothGauge(float64(salience.NationalDefense), 100, 4, "#38BDF8"),
			RenderSmoothGauge(float64(salience.Healthcare), 100, 4, "#38BDF8"),
			RenderSmoothGauge(float64(salience.GreenTransition), 100, 4, "#38BDF8")))
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + StyleTitle.Render("▣ IMPRENSA, PROPRIEDADE & AGENDA EDITORIAL") + "                                                   │\n")
	mediaIDs := make([]string, 0)
	for id, outlet := range w.MediaHouses {
		if outlet.CountryID == countryID {
			mediaIDs = append(mediaIDs, id)
		}
	}
	sort.Strings(mediaIDs)
	for _, id := range mediaIDs {
		outlet := w.MediaHouses[id]
		owner := "Independente"
		ownerStyle := StyleSlate
		if outlet.OwnerCorpID == w.PlayerCorpID {
			owner = "SEU GRUPO"
			ownerStyle = StyleGreen
		} else if outlet.OwnerCorpID != "" {
			owner = outlet.OwnerCorpID
		}
		b.WriteString(fmt.Sprintf("│  • %-24s Alcance %2d  Cred. %2d  Agenda: %-16s %-14s │\n",
			StyleCyan.Render(outlet.Name), outlet.AudienceReach, outlet.Credibility, StyleGold.Render(outlet.EditorialAgenda), ownerStyle.Render(owner)))
	}
	b.WriteString(fmt.Sprintf("│  CAMPANHAS ATIVAS: %-3d  %s │\n", len(w.MediaCampaigns), StyleSlate.Render("[M] adquirir veículo / lançar próxima campanha temática")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Public procurement connects political access to real operating revenue.
	b.WriteString("│  " + StyleGold.Render("⚖ LICITAÇÕES PÚBLICAS & CONTRATOS GOVERNAMENTAIS") + "                                             │\n")
	if len(w.GovTenders) == 0 {
		b.WriteString("│      Nenhum edital aberto ou recentemente adjudicado.                                       │\n")
	} else {
		limit := len(w.GovTenders)
		if limit > 6 {
			limit = 6
		}
		for i := 0; i < limit; i++ {
			tender := w.GovTenders[i]
			cursor := " "
			if i == selectedTenderIdx {
				cursor = "►"
			}
			statusType := "dark"
			if tender.Status == politics.TenderOpen {
				statusType = "green"
			} else if tender.WinnerCorpID == w.PlayerCorpID {
				statusType = "gold"
			}
			bidMark := "sem proposta"
			if tender.PlayerBid != nil {
				bidMark = string(tender.PlayerBid.Strategy)
			}
			b.WriteString(fmt.Sprintf("│ %s [%d] %-31s  %s  Orç: %-9s  Prazo: S%-5d │\n",
				cursor, i+1, StyleCyan.Render(truncateText(tender.Title, 31)), RenderBadge(string(tender.Status), statusType),
				StyleGreen.Render(FormatMoney(tender.AnnualBudget)), tender.DeadlineWeek))
			b.WriteString(fmt.Sprintf("│      Setor: %-13s  Requisitos: Tech %d / Governo %d  Proposta: %-21s │\n",
				StylePurple.Render(tender.SectorID), tender.RequiredTechRating, tender.RequiredGovAccess, StyleSlate.Render(bidMark)))
		}
	}
	activeContracts := 0
	annualContractValue := int64(0)
	for _, contract := range w.GovContracts {
		if contract.WinnerCorpID == w.PlayerCorpID && contract.RemainingYears > 0 {
			activeContracts++
			annualContractValue += contract.AnnualValue
		}
	}
	b.WriteString(fmt.Sprintf("│  CARTEIRA PÚBLICA: %s contratos ativos  Receita anual: %-12s  %s │\n",
		StyleGold.Render(fmt.Sprintf("%d", activeContracts)), StyleGreen.Render(FormatMoney(annualContractValue)), StyleSlate.Render("[B/Enter] Preparar proposta")))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Legislative Bills
	b.WriteString("│  " + StyleCyan.Render("📜 PROJETOS DE LEI EM TRAMITAÇÃO & MARCO REGULATÓRIO") + "                                          │\n")
	if parl != nil && len(parl.ActiveBills) > 0 {
		for i, bill := range parl.ActiveBills {
			b.WriteString(fmt.Sprintf("│  [%d] %-28s  Tipo: %-12s  Apoio: %2d%% Público / %2d%% Empresarial │\n",
				i+1, StyleGold.Render(bill.Name), StyleSlate.Render(bill.Category), bill.PublicSupport, bill.BusinessSupport))
			b.WriteString(fmt.Sprintf("│      %s\n", StyleSlate.Render(bill.Description)))
		}
	} else {
		b.WriteString("│      Nenhum projeto de lei com tramitação em regime de urgência nesta sessão.              │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s  %s │\n",
		StylePillDark.Render("[R] Audiência com Primeiro-Ministro"),
		StylePillDark.Render("[L] Contratar Lobbying Político"),
		StylePillDark.Render("[M] Campanha de Relações Públicas")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

func renderCompactPolitics(w *domain.World, selectedTenderIdx int) string {
	var b strings.Builder
	corp := w.GetPlayerCorp()
	countryID := ""
	if corp != nil {
		countryID = corp.CountryID
	}
	b.WriteString(StyleTitle.Render("🏛 ESTADO & LICITAÇÕES") + "\n")
	if parliament := w.Parliaments[countryID]; parliament != nil {
		b.WriteString(fmt.Sprintf("Parlamento %s  Eleição em %d sem\n", StyleCyan.Render(countryID), parliament.WeeksUntilElection))
		for _, party := range parliament.Parties {
			mark := " "
			if party.InPower {
				mark = "◆"
			}
			b.WriteString(fmt.Sprintf("%s %-25s %3d cad.  Afinidade %.0f\n", mark, truncateText(party.Name, 25), party.Seats, party.CorporateAffinity))
		}
	}
	b.WriteString("\n" + StyleGold.Render("LICITAÇÕES") + "\n")
	if len(w.GovTenders) == 0 {
		b.WriteString("Nenhum edital disponível.\n")
	}
	limit := len(w.GovTenders)
	if limit > 5 {
		limit = 5
	}
	for i := 0; i < limit; i++ {
		tender := w.GovTenders[i]
		cursor := " "
		if i == selectedTenderIdx {
			cursor = "►"
		}
		b.WriteString(fmt.Sprintf("%s %s\n", cursor, StyleCyan.Render(truncateText(tender.Title, 43))))
		b.WriteString(fmt.Sprintf("  %s  %s/ano  Tech %d Gov %d  S%d\n",
			RenderBadge(string(tender.Status), "dark"), FormatMoney(tender.AnnualBudget), tender.RequiredTechRating, tender.RequiredGovAccess, tender.DeadlineWeek))
	}
	active, value := 0, int64(0)
	for _, contract := range w.GovContracts {
		if contract.WinnerCorpID == w.PlayerCorpID && contract.RemainingYears > 0 {
			active++
			value += contract.AnnualValue
		}
	}
	b.WriteString(fmt.Sprintf("\nCarteira pública: %d contratos  %s/ano\n", active, StyleGreen.Render(FormatMoney(value))))
	ownedMedia := 0
	for _, outlet := range w.MediaHouses {
		if outlet.OwnerCorpID == w.PlayerCorpID {
			ownedMedia++
		}
	}
	b.WriteString(fmt.Sprintf("Mídia: %d veículos controlados  %d campanhas ativas\n", ownedMedia, len(w.MediaCampaigns)))
	b.WriteString(StyleSlate.Render("↑/↓ edital  B/Enter proposta  R audiência  L lobby  M mídia") + "\n")
	return b.String()
}

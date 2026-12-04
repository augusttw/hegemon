package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
	"hegemon/internal/domain/politics"
)

// RenderPolitics renders parliament, public agenda, media, procurement and
// legislation for the player's country.
func RenderPolitics(w *domain.World, selectedTenderIdx, selectedBillIdx, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	countryID := "country_aethelgard"
	if corp != nil {
		countryID = corp.CountryID
	}
	parl := w.Parliaments[countryID]
	salience := w.IssueSalience[countryID]

	var b strings.Builder
	head := []string{StyleGold.Bold(true).Render(countryName(w, countryID))}
	if parl != nil {
		pm := "Gabinete de coalizão"
		if parl.PrimeMinisterPersonID != "" {
			if p := w.People[parl.PrimeMinisterPersonID]; p != nil {
				pm = p.FullName()
			}
		}
		head = append(head,
			fmt.Sprintf("%s %s  %s %d  %s %d sem", StyleFaint.Render("Primeiro-ministro"), StyleText.Render(pm), StyleFaint.Render("cadeiras"), parl.TotalSeats, StyleFaint.Render("eleição em"), parl.WeeksUntilElection),
		)
	}
	b.WriteString(strings.Join(Panel("PODER DE ESTADO", width, head...), "\n"))

	if parl != nil {
		partyBody := []string{}
		for _, party := range parl.Parties {
			status := StyleMuted.Render("oposição")
			if party.InPower {
				status = StyleGreen.Render("governo")
			}
			pct := 0.0
			if parl.TotalSeats > 0 {
				pct = float64(party.Seats) / float64(parl.TotalSeats) * 100
			}
			partyBody = append(partyBody,
				fmt.Sprintf("%s  %s  %s  %s", StyleText.Render(Fit(Truncate(party.Name, 30), 30)), MiniGauge(pct, 10), StyleFaint.Render(fmt.Sprintf("%3d cad.", party.Seats)), status),
				fmt.Sprintf("   %s %s", StyleFaint.Render("afinidade corporativa"), Bar(party.CorporateAffinity, 14, fmt.Sprintf("%.0f%%", party.CorporateAffinity))),
			)
		}
		b.WriteString("\n" + strings.Join(Panel("BANCADAS PARLAMENTARES", width, partyBody...), "\n"))
	}

	if salience != nil {
		agenda := [][2]string{
			{"Custo de vida", fmt.Sprintf("%d", salience.LivingCosts)},
			{"Empregos", fmt.Sprintf("%d", salience.JobSecurity)},
			{"Anti-monopólio", fmt.Sprintf("%d", salience.TechMonopolies)},
			{"Defesa", fmt.Sprintf("%d", salience.NationalDefense)},
			{"Saúde", fmt.Sprintf("%d", salience.Healthcare)},
			{"Transição verde", fmt.Sprintf("%d", salience.GreenTransition)},
		}
		agendaBody := []string{}
		for i := 0; i < len(agenda); i += 2 {
			line := fmt.Sprintf("%s %s", StyleFaint.Render(Fit(agenda[i][0], 16)), MiniGauge(parseSmallInt(agenda[i][1]), 8)+" "+StyleText.Render(agenda[i][1]))
			if i+1 < len(agenda) {
				line += fmt.Sprintf("   %s %s", StyleFaint.Render(Fit(agenda[i+1][0], 16)), MiniGauge(parseSmallInt(agenda[i+1][1]), 8)+" "+StyleText.Render(agenda[i+1][1]))
			}
			agendaBody = append(agendaBody, line)
		}
		b.WriteString("\n" + strings.Join(Panel("AGENDA PÚBLICA", width, agendaBody...), "\n"))
	}

	mediaIDs := make([]string, 0)
	for id, outlet := range w.MediaHouses {
		if outlet.CountryID == countryID {
			mediaIDs = append(mediaIDs, id)
		}
	}
	sort.Strings(mediaIDs)
	mediaBody := []string{}
	for _, id := range mediaIDs {
		outlet := w.MediaHouses[id]
		owner := "independente"
		ownerStyle := StyleMuted
		if outlet.OwnerCorpID == w.PlayerCorpID {
			owner, ownerStyle = "seu grupo", StyleGreen
		} else if c := w.Corporations[outlet.OwnerCorpID]; c != nil {
			owner = c.Name
		}
		mediaBody = append(mediaBody,
			fmt.Sprintf("%s  %s  %s  %s", StyleText.Render(Fit(Truncate(outlet.Name, 28), 28)), StyleFaint.Render(fmt.Sprintf("alcance %d", outlet.AudienceReach)), StyleFaint.Render(fmt.Sprintf("cred. %d", outlet.Credibility)), ownerStyle.Render(owner)),
			fmt.Sprintf("   %s %s", StyleFaint.Render("agenda"), StyleGold.Render(outlet.EditorialAgenda)),
		)
	}
	if len(mediaBody) == 0 {
		mediaBody = append(mediaBody, StyleMuted.Render("Nenhum veículo de imprensa nesta jurisdição."))
	}
	b.WriteString("\n" + strings.Join(Panel("IMPRENSA & AGENDA EDITORIAL", width, mediaBody...), "\n"))

	tenderBody := []string{}
	if len(w.GovTenders) == 0 {
		tenderBody = append(tenderBody, StyleMuted.Render("Nenhum edital aberto ou recentemente adjudicado."))
	}
	limit := len(w.GovTenders)
	if limit > 6 {
		limit = 6
	}
	for i := 0; i < limit; i++ {
		tender := w.GovTenders[i]
		cursor := "  "
		if i == selectedTenderIdx {
			cursor = StyleGold.Render("▸ ")
		}
		status := RenderBadge(string(tender.Status), "dark")
		if tender.Status == politics.TenderOpen {
			status = RenderBadge("aberta", "green")
		} else if tender.WinnerCorpID == w.PlayerCorpID {
			status = RenderBadge("sua", "gold")
		}
		bid := "sem proposta"
		if tender.PlayerBid != nil {
			bid = string(tender.PlayerBid.Strategy)
		}
		tenderBody = append(tenderBody,
			fmt.Sprintf("%s%s  %s  %s", cursor, StyleText.Bold(true).Render(Truncate(tender.Title, width-30)), status, StyleFaint.Render(FormatMoney(tender.AnnualBudget)+"/ano")),
			fmt.Sprintf("   %s  %s  %s  %s", StyleFaint.Render(sectorLabel(tender.SectorID)), StyleFaint.Render(fmt.Sprintf("tech %d", tender.RequiredTechRating)), StyleFaint.Render(fmt.Sprintf("governo %d", tender.RequiredGovAccess)), StyleMuted.Render("prazo S"+fmt.Sprintf("%d", tender.DeadlineWeek)+" · "+bid)),
		)
	}
	contracts, contractValue := 0, int64(0)
	for _, contract := range w.GovContracts {
		if contract.WinnerCorpID == w.PlayerCorpID && contract.RemainingYears > 0 {
			contracts++
			contractValue += contract.AnnualValue
		}
	}
	tenderBody = append(tenderBody, "", fmt.Sprintf("%s %d  %s %s/ano  %s", StyleFaint.Render("Carteira pública:"), contracts, StyleFaint.Render("receita"), FormatMoney(contractValue), StyleKey.Render("B/Enter")+StyleMuted.Render(" preparar proposta")))
	b.WriteString("\n" + strings.Join(Panel("LICITAÇÕES PÚBLICAS", width, tenderBody...), "\n"))

	billBody := []string{}
	if parl != nil {
		for i, bill := range parl.ActiveBills {
			cursor := "  "
			name := StyleText.Bold(true).Render(Truncate(bill.Name, 34))
			if i == selectedBillIdx {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(Truncate(bill.Name, 34))
			}
			stage := RenderBadge(string(bill.Stage), "dark")
			if bill.Stage == politics.LawCommittee {
				stage = RenderBadge(string(bill.Stage), "gold")
			} else if bill.Stage == politics.LawFloor {
				stage = RenderBadge(string(bill.Stage), "red")
			}
			support := ""
			if bill.SupportScore > 0 {
				support = fmt.Sprintf("  %s %d%%", StyleFaint.Render("apoio estimado"), bill.SupportScore)
			}
			billBody = append(billBody,
				fmt.Sprintf("%s%s  %s  %s%s", cursor, name, StyleFaint.Render(string(bill.Category)), stage, support),
				"   "+StyleMuted.Render(Truncate(bill.Description, width-8)),
				fmt.Sprintf("   %s %s  %s %s  %s %+d", StyleFaint.Render("público"), Bar(float64(bill.PublicSupport), 10, fmt.Sprintf("%d%%", bill.PublicSupport)), StyleFaint.Render("empresarial"), Bar(float64(bill.BusinessSupport), 10, fmt.Sprintf("%d%%", bill.BusinessSupport)), StyleFaint.Render("seu lobby"), bill.PlayerSupport),
			)
		}
	}
	if len(billBody) == 0 {
		billBody = append(billBody, StyleMuted.Render("Nenhum projeto de lei em regime de urgência nesta sessão."))
	}
	b.WriteString("\n" + strings.Join(Panel("PROJETOS DE LEI", width, billBody...), "\n"))

	actions := []string{
		StyleKey.Render("B/Enter") + StyleMuted.Render("  licitação"),
		StyleKey.Render("R") + StyleMuted.Render("  audiência com primeiro-ministro"),
		StyleKey.Render("[ ]") + StyleMuted.Render("  projeto   ") + StyleKey.Render("O/P") + StyleMuted.Render("  apoiar/combater   ") + StyleKey.Render("C") + StyleMuted.Render("  doar ao governo"),
		StyleKey.Render("L") + StyleMuted.Render("  lobbying"),
		StyleKey.Render("M") + StyleMuted.Render("  mídia e campanhas"),
	}
	b.WriteString("\n" + strings.Join(Panel("AÇÕES POLÍTICAS", width, actions...), "\n"))
	return b.String()
}

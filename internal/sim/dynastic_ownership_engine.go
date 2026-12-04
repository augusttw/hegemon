package sim

import (
	"fmt"
	"hegemon/internal/calendar"
	"hegemon/internal/domain"
	"hegemon/internal/domain/family"
	"hegemon/internal/domain/person"
	"hegemon/internal/rng"
	"sort"
)

// TickDynasticOwnership creates political family branches and lets their
// loyalties generate actual capital movements and governance events.
func TickDynasticOwnership(w *domain.World, cal *calendar.Date, prng *rng.PRNG, isYearEnd bool) {
	fam := w.GetPlayerFamily()
	if fam == nil {
		return
	}
	initializeMarriageContract(w, fam, cal)
	if !isYearEnd {
		return
	}
	head := w.People[fam.HeadPersonID]
	if head == nil {
		return
	}
	branchFounders := make(map[string]bool)
	for _, branch := range fam.Branches {
		branchFounders[branch.FounderPersonID] = true
	}
	children := append([]string(nil), head.ChildrenIDs...)
	sort.Strings(children)
	for _, childID := range children {
		child := w.People[childID]
		if child == nil || !child.IsAlive || child.Age < 25 || branchFounders[childID] {
			continue
		}
		fam.Branches = append(fam.Branches, family.FamilyBranch{
			ID: "branch_" + childID, Name: "Ramo de " + child.FirstName,
			FounderPersonID: childID, MemberIDs: []string{childID},
			Loyalty: prng.IntRange(58, 88), Ambition: child.Attributes.Ambition,
			VotingStance: "Preservar controle familiar",
		})
	}

	loyaltySum := 0
	for i := range fam.Branches {
		branch := &fam.Branches[i]
		founder := w.People[branch.FounderPersonID]
		if founder == nil || !founder.IsAlive {
			continue
		}
		branch.Loyalty += prng.IntRange(-7, 5)
		if branch.Loyalty < 0 {
			branch.Loyalty = 0
		} else if branch.Loyalty > 100 {
			branch.Loyalty = 100
		}
		loyaltySum += branch.Loyalty
		if branch.Loyalty < 35 && prng.Chance(0.32) {
			liquidateBranchStake(w, cal, founder)
			branch.VotingStance = "Independente / dissidente"
		} else if branch.Ambition > 82 && fam.TrustFundCash >= 5_000_000 && prng.Chance(0.25) {
			fam.TrustFundCash -= 5_000_000
			founder.Wealth += 5_000_000
			branch.Loyalty -= 5
			w.Archive.AddNews(cal.String(), "Dinastias", fmt.Sprintf("%s Financia Novo Veículo de Investimento", founder.FullName()), "Um ramo da família obteve capital próprio e passou a perseguir uma agenda empresarial independente.", "Crônica das Casas")
		}
	}
	if fam.Holding != nil {
		fam.Holding.ChairPersonID = fam.HeadPersonID
		if len(fam.Branches) > 0 {
			fam.Holding.GovernanceCohesion = loyaltySum / len(fam.Branches)
		}
		if fam.Holding.GovernanceCohesion < 40 {
			w.Archive.AddNews(cal.String(), "Governança Familiar", fmt.Sprintf("Ramos da Casa %s Contestam Política da Holding", fam.Surname), "A fragmentação de votos ameaça a estratégia de longo prazo e pode exigir um acordo de acionistas.", "Dynasty Governance Review")
		}
	}
}

func initializeMarriageContract(w *domain.World, fam *family.Family, cal *calendar.Date) {
	head := w.People[fam.HeadPersonID]
	if head == nil || head.SpouseID == "" {
		return
	}
	for _, contract := range fam.MarriageContracts {
		if (contract.PersonAID == head.ID && contract.PersonBID == head.SpouseID) || (contract.PersonBID == head.ID && contract.PersonAID == head.SpouseID) {
			return
		}
	}
	fam.MarriageContracts = append(fam.MarriageContracts, family.MarriageContract{PersonAID: head.ID, PersonBID: head.SpouseID, SeparateProperty: true, SpouseInheritancePct: 0.10, SignedYear: cal.Year})
}

func liquidateBranchStake(w *domain.World, cal *calendar.Date, founder *person.Person) {
	for _, corpID := range sortedCorpIDs(w) {
		corp := w.Corporations[corpID]
		shares := corp.CapTable[founder.ID] / 4
		if shares <= 0 || !corp.IsPubliclyTraded {
			continue
		}
		_ = corp.TransferShares(founder.ID, "Public Float", shares)
		proceeds := int64(float64(shares) * corp.SharePrice)
		founder.Wealth += proceeds
		corp.MarketSentiment = clampFloat(corp.MarketSentiment-2, 0, 100)
		w.Archive.AddNews(cal.String(), "Dinastias", fmt.Sprintf("%s Rompe Bloco e Vende Ações de %s", founder.FullName(), corp.Name), "Divergências familiares transformaram uma disputa privada em pressão vendedora no mercado.", "Family Office Journal")
		return
	}
}

func settleEstateTax(w *domain.World, fam *family.Family, deceased *person.Person, cal *calendar.Date) {
	if deceased == nil {
		return
	}
	taxDue := deceased.Wealth * 12 / 100
	for _, corp := range w.Corporations {
		shares := corp.CapTable[deceased.ID]
		if shares > 0 {
			taxDue += int64(float64(shares)*corp.SharePrice) * 8 / 100
		}
	}
	if taxDue <= 0 {
		return
	}
	remaining := taxDue
	cashPaid := deceased.Wealth
	if cashPaid > remaining {
		cashPaid = remaining
	}
	deceased.Wealth -= cashPaid
	remaining -= cashPaid
	paid := cashPaid
	if remaining > 0 {
		for _, corpID := range sortedCorpIDs(w) {
			corp := w.Corporations[corpID]
			owned := corp.CapTable[deceased.ID]
			if owned <= 0 || corp.SharePrice <= 0 {
				continue
			}
			sharesNeeded := int64(float64(remaining)/corp.SharePrice) + 1
			if sharesNeeded > owned {
				sharesNeeded = owned
			}
			if sharesNeeded <= 0 {
				continue
			}
			_ = corp.TransferShares(deceased.ID, "Public Float", sharesNeeded)
			value := int64(float64(sharesNeeded) * corp.SharePrice)
			paid += value
			remaining -= value
			if remaining <= 0 {
				break
			}
		}
	}
	fam.EstateTaxesPaid += paid
	if paid > 0 {
		w.Archive.AddNews(cal.String(), "Sucessão & Patrimônio", fmt.Sprintf("Espólio da Casa %s Liquida $%dM em Tributos", fam.Surname, paid/1_000_000), "Ativos mantidos pessoalmente sofreram tributação; participações previamente integralizadas na holding permaneceram sob controle coletivo.", "Estate & Trust Review")
	}
}

func spouseHasSeparateProperty(fam *family.Family, personAID, personBID string) bool {
	for _, contract := range fam.MarriageContracts {
		if ((contract.PersonAID == personAID && contract.PersonBID == personBID) || (contract.PersonAID == personBID && contract.PersonBID == personAID)) && contract.SeparateProperty {
			return true
		}
	}
	return false
}

package views

import (
	"fmt"
	"sort"
	"strings"

	"hegemon/internal/domain"
	"hegemon/internal/domain/corporation"
)

var contractServices = []corporation.ServiceType{
	corporation.ServiceConsulting,
	corporation.ServiceComponents,
	corporation.ServiceChips,
	corporation.ServiceMarketing,
	corporation.ServiceSecurity,
	corporation.ServiceIP,
}

func contractSellers(w *domain.World) []*corporation.Corporation {
	playerCorp := w.GetPlayerCorp()
	sellers := make([]*corporation.Corporation, 0)
	for _, corp := range w.Corporations {
		if corp != nil && !corp.IsBankrupt && (playerCorp == nil || corp.ID != playerCorp.ID) {
			sellers = append(sellers, corp)
		}
	}
	sort.Slice(sellers, func(i, j int) bool {
		relatedI := contractOwnership(w, sellers[i]) >= 25
		relatedJ := contractOwnership(w, sellers[j]) >= 25
		if relatedI != relatedJ {
			return relatedI
		}
		if sellers[i].Valuation == sellers[j].Valuation {
			return sellers[i].ID < sellers[j].ID
		}
		return sellers[i].Valuation > sellers[j].Valuation
	})
	return sellers
}

// ContractSellers exposes the ordered supplier list to the TUI package.
func ContractSellers(w *domain.World) []*corporation.Corporation {
	return contractSellers(w)
}

// ContractBuyers returns companies the player can commit to a contract, i.e.
// where the player is CEO or a 50%+ beneficial owner.
func ContractBuyers(w *domain.World) []*corporation.Corporation {
	player := w.GetPlayer()
	if player == nil {
		return nil
	}
	buyers := make([]*corporation.Corporation, 0)
	for _, corp := range w.Corporations {
		if corp == nil || corp.IsBankrupt {
			continue
		}
		if corp.CEO_ID == player.ID || contractOwnership(w, corp) >= 50 {
			buyers = append(buyers, corp)
		}
	}
	sort.Slice(buyers, func(i, j int) bool {
		primaryID := w.PlayerCorpID
		if (buyers[i].ID == primaryID) != (buyers[j].ID == primaryID) {
			return buyers[i].ID == primaryID
		}
		return buyers[i].Valuation > buyers[j].Valuation
	})
	return buyers
}

func contractOwnership(w *domain.World, corp *corporation.Corporation) float64 {
	if corp == nil || corp.TotalShares <= 0 {
		return 0
	}
	owned := int64(0)
	if player := w.GetPlayer(); player != nil {
		owned += corp.CapTable[player.ID]
	}
	if fam := w.GetPlayerFamily(); fam != nil {
		owned += corp.CapTable[fam.ID]
	}
	if primary := w.GetPlayerCorp(); primary != nil && primary.ID != corp.ID {
		owned += corp.CapTable[primary.ID]
	}
	return float64(owned) / float64(corp.TotalShares) * 100
}

// RenderModalContract renders the intercompany contracting flow.
func RenderModalContract(w *domain.World, step, buyerIdx, sellerIdx, serviceIdx, amountIdx, weeksIdx int, disclosed bool, width int) string {
	if width <= 0 {
		width = 100
	}
	buyers := ContractBuyers(w)
	if len(buyers) == 0 {
		return Modal("CONTRATOS INTERCOMPANY", width, StyleMuted.Render("Nenhuma compradora sob seu controle."))
	}
	if buyerIdx < 0 || buyerIdx >= len(buyers) {
		buyerIdx = 0
	}
	buyer := buyers[buyerIdx]
	allSellers := contractSellers(w)
	sellers := make([]*corporation.Corporation, 0, len(allSellers))
	for _, candidate := range allSellers {
		if candidate.ID != buyer.ID {
			sellers = append(sellers, candidate)
		}
	}
	if len(sellers) == 0 {
		return Modal("CONTRATOS INTERCOMPANY", width, StyleMuted.Render("Nenhum fornecedor disponível."))
	}
	sellerLimit := len(sellers)
	if sellerLimit > 8 {
		sellerLimit = 8
	}
	if sellerIdx < 0 || sellerIdx >= sellerLimit {
		sellerIdx = 0
	}
	seller := sellers[sellerIdx]
	amounts := []int64{1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}
	weeksOptions := []int{4, 13, 26, 52}
	if amountIdx < 0 || amountIdx >= len(amounts) {
		amountIdx = 1
	}
	if weeksIdx < 0 || weeksIdx >= len(weeksOptions) {
		weeksIdx = 1
	}

	switch step {
	case 0:
		body := []string{StyleGold.Bold(true).Render("1. ESCOLHA A COMPRADORA")}
		for i, c := range buyers {
			cursor := "  "
			name := StyleText.Render(Truncate(c.Name, 30))
			if i == buyerIdx {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(Truncate(c.Name, 30))
			}
			body = append(body, fmt.Sprintf("%s%s  %s  %s", cursor, name, StyleFaint.Render(FormatMoney(c.Cash)), StyleFaint.Render("CEO: "+corpCEO(w, c))))
		}
		body = append(body, "", StyleMuted.Render("↑/↓ compradora   Enter continuar   Esc voltar"))
		return Modal("CONTRATOS INTERCOMPANY", width, body...)

	case 1:
		body := []string{
			fmt.Sprintf("%s  %s %s", StyleText.Bold(true).Render(buyer.Name), StyleFaint.Render("caixa"), FormatMoney(buyer.Cash)),
			"",
			StyleGold.Bold(true).Render("2. ESCOLHA O FORNECEDOR"),
		}
		limit := len(sellers)
		if limit > 8 {
			limit = 8
		}
		for i := 0; i < limit; i++ {
			c := sellers[i]
			cursor := "  "
			name := StyleText.Render(Truncate(c.Name, 30))
			if i == sellerIdx {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(Truncate(c.Name, 30))
			}
			ownership := contractOwnership(w, c)
			related := ""
			if ownership >= 25 {
				related = " " + RenderBadge("seu capital", "gold")
			}
			body = append(body, fmt.Sprintf("%s%s  %s  %s%s", cursor, name, StyleFaint.Render(FormatMoney(c.Valuation)), StyleFaint.Render(fmt.Sprintf("%.0f%% seu", ownership)), related))
		}
		body = append(body, "", StyleMuted.Render("↑/↓ fornecedor   Enter continuar   Esc voltar"))
		return Modal("CONTRATOS INTERCOMPANY", width, body...)

	case 2:
		valid := make([]corporation.ServiceType, 0, len(contractServices))
		for _, service := range contractServices {
			if corporation.SellerCanDeliver(seller, service) {
				valid = append(valid, service)
			}
		}
		if len(valid) == 0 {
			valid = contractServices
		}
		if serviceIdx < 0 || serviceIdx >= len(valid) {
			serviceIdx = 0
		}
		body := []string{
			fmt.Sprintf("%s %s", StyleFaint.Render("fornecedor"), StyleText.Bold(true).Render(seller.Name)),
			"",
			StyleGold.Bold(true).Render("3. ESCOLHA O SERVIÇO"),
		}
		for i, service := range valid {
			cursor := "  "
			name := StyleText.Render(string(service))
			if i == serviceIdx {
				cursor = StyleGold.Render("▸ ")
				name = StyleGold.Bold(true).Render(string(service))
			}
			body = append(body, cursor+name)
		}
		body = append(body, "", StyleMuted.Render("↑/↓ serviço   Enter continuar   Esc voltar"))
		return Modal("CONTRATOS INTERCOMPANY", width, body...)

	default:
		valid := make([]corporation.ServiceType, 0, len(contractServices))
		for _, service := range contractServices {
			if corporation.SellerCanDeliver(seller, service) {
				valid = append(valid, service)
			}
		}
		if len(valid) == 0 {
			valid = contractServices
		}
		chosenService := valid[serviceIdx%len(valid)]
		fairValue := corporation.FairWeeklyServiceRate(chosenService, buyer)
		weekly := amounts[amountIdx]
		over := 0.0
		if fairValue > 0 {
			over = float64(weekly)/float64(fairValue) - 1
		}
		related := contractOwnership(w, seller) >= 25
		relatedBadge := RenderBadge("FORNECEDOR INDEPENDENTE", "green")
		if related {
			relatedBadge = RenderBadge("PARTE RELACIONADA", "red")
		}
		mode := RenderBadge("SIGILOSO", "red")
		if disclosed {
			mode = RenderBadge("DIVULGADO", "gold")
		}
		body := []string{
			fmt.Sprintf("%s %s", StyleFaint.Render("compradora"), StyleText.Bold(true).Render(buyer.Name)),
			fmt.Sprintf("%s %s", StyleFaint.Render("fornecedor"), StyleText.Bold(true).Render(seller.Name)),
			fmt.Sprintf("%s %s", StyleFaint.Render("serviço"), StyleText.Render(string(chosenService))),
			"",
			relatedBadge + "  " + mode,
			fmt.Sprintf("%s %s", StyleFaint.Render("valor justo estimado"), FormatMoney(fairValue)),
			"",
			StyleGold.Bold(true).Render("4. VALOR SEMANAL"),
		}
		for i, amount := range amounts {
			cursor := "  "
			label := FormatMoney(amount)
			if i == amountIdx {
				cursor = StyleGold.Render("▸ ")
				label = StyleGold.Bold(true).Render(label)
			}
			body = append(body, cursor+label)
		}
		body = append(body,
			"",
			fmt.Sprintf("%s %s   %s %d semanas   %s %s", StyleFaint.Render("total"), FormatMoney(weekly*int64(weeksOptions[weeksIdx])), StyleFaint.Render("prazo"), weeksOptions[weeksIdx], StyleFaint.Render("prêmio"), StyleMuted.Render(fmt.Sprintf("%+.0f%% vs. justo", over*100))),
			StyleMuted.Render("↑/↓ valor   ←/→ prazo   Tab divulgar/sigilo   Enter assinar"),
		)
		return Modal("CONTRATOS INTERCOMPANY", width, body...)
	}
}

// ServiceName is a helper for compact chips.
func ServiceName(service corporation.ServiceType) string {
	return strings.TrimSpace(string(service))
}

func corpCEO(w *domain.World, c *corporation.Corporation) string {
	if c == nil {
		return "—"
	}
	if p := w.People[c.CEO_ID]; p != nil {
		return p.FullName()
	}
	return "vago"
}

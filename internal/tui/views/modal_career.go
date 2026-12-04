package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
)

// RenderModalDiversion renders the related-party cash transfer planning room.
func RenderModalDiversion(w *domain.World, amountIdx int, disclosed bool, width int) string {
	if width <= 0 {
		width = 100
	}
	corp := w.GetPlayerCorp()
	fam := w.GetPlayerFamily()
	if corp == nil || fam == nil {
		return Modal("OPERAÇÕES COM PARTES RELACIONADAS", width, StyleMuted.Render("Corporação ou dinastia indisponível."))
	}
	amounts := []int64{1_000_000, 5_000_000, 10_000_000, 25_000_000, 50_000_000}
	if amountIdx < 0 || amountIdx >= len(amounts) {
		amountIdx = 2
	}
	selected := amounts[amountIdx]
	if selected > corp.Cash {
		selected = corp.Cash
	}
	if selected < 0 {
		selected = 0
	}

	modeBadge := RenderBadge("SIGILOSO", "red")
	modeLine := "Sem ata, sem divulgação. Alimenta o caixa dois e o risco de auditoria."
	if disclosed {
		modeBadge = RenderBadge("DIVULGADO AO CONSELHO", "gold")
		modeLine = "Transação com parte relacionada aprovada e registrada. Risco menor, mas exige apoio do conselho."
	}

	riskBadge := RenderBadge(fmt.Sprintf("%d/100", w.RelatedPartyRisk), "green")
	if w.RelatedPartyRisk >= 60 {
		riskBadge = RenderBadge(fmt.Sprintf("%d/100", w.RelatedPartyRisk), "red")
	} else if w.RelatedPartyRisk >= 30 {
		riskBadge = RenderBadge(fmt.Sprintf("%d/100", w.RelatedPartyRisk), "gold")
	}
	body := []string{
		fmt.Sprintf("%s  %s", StyleText.Bold(true).Render(corp.Name), StyleMuted.Render("CEO: "+playerName(w))),
		fmt.Sprintf("%s %s   %s %s   %s %s", StyleFaint.Render("caixa corporativo"), FormatMoney(corp.Cash), StyleFaint.Render("fundo familiar"), FormatMoney(fam.TrustFundCash), StyleFaint.Render("caixa dois"), StyleRed.Render(FormatMoney(fam.SlushFundCash))),
		fmt.Sprintf("%s %s   %s %s", StyleFaint.Render("risco de governança"), riskBadge, StyleFaint.Render("desviado historicamente"), FormatMoney(w.EmbezzledTotal)),
		"",
		fmt.Sprintf("%s %s", StyleFaint.Render("modo"), modeBadge),
		StyleMuted.Render(modeLine),
		"",
		StyleGold.Bold(true).Render("VALOR DA TRANSFERÊNCIA"),
	}
	for i, amount := range amounts {
		label := FormatMoney(amount)
		if amount > corp.Cash {
			label += " (acima do caixa)"
		}
		cursor := "  "
		if i == amountIdx {
			cursor = StyleGold.Render("▸ ")
			label = StyleGold.Bold(true).Render(label)
		}
		body = append(body, cursor+label)
	}
	body = append(body, "",
		fmt.Sprintf("%s %s", StyleFaint.Render("total selecionado"), StyleText.Bold(true).Render(FormatMoney(selected))),
		"",
		StyleMuted.Render("↑/↓ valor   Tab alternar sigiloso/divulgado   Enter executar   Esc voltar"),
	)
	return Modal("OPERAÇÕES COM PARTES RELACIONADAS", width, body...)
}

// CareerItem is one row in the career modal. Kind is "resign", "corp" or
// "found"; CorpID is used for corporate rows.
type CareerItem struct {
	Kind        string
	CorpID      string
	Title       string
	Detail      string
	Eligibility string
}

// RenderModalCareer renders the career room: resign, take over another
// company, or found a new one.
func RenderModalCareer(w *domain.World, items []CareerItem, cursor int, sectorName string, width int) string {
	if width <= 0 {
		width = 100
	}
	player := w.GetPlayer()
	corp := w.GetPlayerCorp()
	if player == nil || corp == nil {
		return Modal("SALA DE CARREIRA", width, StyleMuted.Render("Protagonista ou corporação indisponível."))
	}
	roleLine := "Acionista / sem cargo executivo"
	if corp.CEO_ID == player.ID {
		roleLine = "CEO de " + corp.Name
	}
	body := []string{
		StyleText.Bold(true).Render(player.FullName()),
		fmt.Sprintf("%s %s   %s %s", StyleFaint.Render("cargo"), StyleText.Render(roleLine), StyleFaint.Render("patrimônio"), FormatMoney(player.Wealth)),
		fmt.Sprintf("%s %s", StyleFaint.Render("salário anual"), FormatMoney(player.Salary)),
		"",
		StyleGold.Bold(true).Render("MOVIMENTOS DE CARREIRA"),
	}
	if cursor < 0 || cursor >= len(items) {
		cursor = 0
	}
	for i, item := range items {
		marker := "  "
		title := StyleText.Render(item.Title)
		if i == cursor {
			marker = StyleGold.Render("▸ ")
			title = StyleGold.Bold(true).Render(item.Title)
		}
		body = append(body, marker+title)
		if item.Detail != "" {
			body = append(body, "    "+StyleMuted.Render(Truncate(item.Detail, width-10)))
		}
		if item.Eligibility != "" {
			style := StyleFaint
			if strings.Contains(item.Eligibility, "controle") || strings.Contains(item.Eligibility, "voto") {
				style = StyleGreen
			} else if strings.Contains(item.Eligibility, "renuncie") || strings.Contains(item.Eligibility, "sem acesso") {
				style = StyleRed
			}
			body = append(body, "    "+style.Render(item.Eligibility))
		}
	}
	body = append(body,
		"",
		fmt.Sprintf("%s %s", StyleFaint.Render("setor da nova empresa"), StyleGold.Render(strings.ToUpper(sectorName))),
		"",
		StyleMuted.Render("↑/↓ selecionar   Tab setor da nova empresa   Enter confirmar   Esc voltar"),
	)
	return Modal("SALA DE CARREIRA & CONTROLE", width, body...)
}

func playerName(w *domain.World) string {
	if player := w.GetPlayer(); player != nil {
		return player.FullName()
	}
	return "—"
}

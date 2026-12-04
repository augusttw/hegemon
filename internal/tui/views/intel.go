package views

import (
	"fmt"
	"strings"

	"hegemon/internal/domain"
)

// RenderIntel renders the intelligence budget, operations, rumors and dossiers.
func RenderIntel(w *domain.World, selectedDossierIdx int, width int) string {
	if width <= 0 {
		width = 100
	}
	agency := w.GetPlayerIntel()
	corp := w.GetPlayerCorp()
	if agency == nil || corp == nil {
		return "Nenhum aparelho de inteligência corporativa ativo."
	}

	var b strings.Builder
	head := []string{
		fmt.Sprintf("%s  %s  %s", StyleFaint.Render("Orçamento semanal"), StyleMoneyPos.Render(FormatMoney(agency.WeeklyBudget)), StyleFaint.Render("Contrainteligência "+fmt.Sprintf("%d/100", corp.CounterIntelRating))),
		Bar(float64(corp.CounterIntelRating), 24, ""),
	}
	b.WriteString(strings.Join(Panel("APARELHO DE INTELIGÊNCIA", width, head...), "\n"))

	alloc := agency.Allocation
	allocBody := []string{
		allocRow("Governo", alloc.GovRegulatory),
		allocRow("Concorrentes", alloc.CompetitorCorp),
		allocRow("Macroeconomia", alloc.MacroEconomic),
		allocRow("P&D", alloc.TechDiscovery),
		allocRow("Defesa", alloc.CounterIntel),
	}
	b.WriteString("\n" + strings.Join(Panel("ALOCAÇÃO DOS 5 PILARES", width, allocBody...), "\n"))

	opBody := []string{}
	if len(agency.ActiveOperations) == 0 {
		opBody = append(opBody, StyleMuted.Render("Nenhuma missão ativa. Use O para deflagrar espionagem, sabotagem ou chantagem."))
	}
	for _, op := range agency.ActiveOperations {
		target := op.TargetName
		if target == "" {
			target = op.TargetID
		}
		opBody = append(opBody,
			fmt.Sprintf("%s  %s  %s", StyleText.Bold(true).Render(string(op.Type)), StyleFaint.Render("alvo "+Truncate(target, 24)), StyleMuted.Render(fmt.Sprintf("sucesso %d%%", op.SuccessRate))),
			Bar(float64(op.ProgressWeeks)/float64(maxInt(op.DurationWeeks, 1))*100, 20, fmt.Sprintf("%d/%d sem", op.ProgressWeeks, op.DurationWeeks)),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("OPERAÇÕES CLANDESTINAS", width, opBody...), "\n"))

	rumorBody := []string{}
	if len(w.Rumors) == 0 {
		rumorBody = append(rumorBody, StyleMuted.Render("Nenhum rumor circulando nas mesas de operações."))
	}
	for i, r := range w.Rumors {
		status := RenderBadge("não verificado", "dark")
		statusText := strings.ToLower(string(r.Status))
		switch {
		case strings.Contains(statusText, "investiga"):
			status = RenderBadge("investigando", "purple")
		case strings.Contains(statusText, "confirm"):
			status = RenderBadge("confirmado", "green")
		case strings.Contains(statusText, "desment") || strings.Contains(statusText, "refut"):
			status = RenderBadge("refutado", "red")
		}
		conf := RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "gold")
		if r.ConfidencePct >= 70 {
			conf = RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "green")
		} else if r.ConfidencePct <= 35 {
			conf = RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "red")
		}
		rumorBody = append(rumorBody,
			fmt.Sprintf("%s %s  %s  %s", StyleGold.Render(fmt.Sprintf("[%d]", i+1)), StyleText.Render(Truncate(r.Headline, width-28)), conf, status),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("RUMORES & INTELIGÊNCIA IMPERFEITA", width, rumorBody...), "\n"))

	dossierBody := []string{}
	if len(agency.Dossiers) == 0 {
		dossierBody = append(dossierBody, StyleMuted.Render("Aguardando coleta de dados e relatórios dos analistas em campo."))
	}
	for i, rep := range agency.Dossiers {
		cursor := "  "
		if i == selectedDossierIdx {
			cursor = StyleGold.Render("▸ ")
		}
		conf := RenderBadge(string(rep.Confidence), "dark")
		confidenceText := string(rep.Confidence)
		if strings.HasPrefix(confidenceText, "ALTA") || strings.HasPrefix(confidenceText, "CERTIFICADA") || strings.HasPrefix(confidenceText, "MÉDIA") {
			conf = RenderBadge(string(rep.Confidence), "green")
		}
		dossierBody = append(dossierBody,
			fmt.Sprintf("%s%s  %s  %s", cursor, conf, StyleText.Bold(true).Render(Truncate(rep.Title, 34)), StyleFaint.Render(fmt.Sprintf("%d%%–%d%% · %d sem", rep.EstimatedProbMin, rep.EstimatedProbMax, rep.ExpiresWeeks))),
			"   "+StyleMuted.Render(Truncate(rep.Summary, width-8)),
		)
	}
	b.WriteString("\n" + strings.Join(Panel("DOSSIÊS CLASSIFICADOS", width, dossierBody...), "\n"))

	actions := []string{
		fmt.Sprintf("%s %s   %s %s   %s %s   %s %s", StyleKey.Render("H"), StyleMuted.Render("heist industrial"), StyleKey.Render("O"), StyleMuted.Render("operações"), StyleKey.Render("I"), StyleMuted.Render("investigar"), StyleKey.Render("D"), StyleMuted.Render("desinformação")),
	}
	b.WriteString("\n" + strings.Join(Panel("AÇÕES", width, actions...), "\n"))
	return b.String()
}

func allocRow(label string, pct int) string {
	return fmt.Sprintf("%s %s %s", StyleFaint.Render(Fit(label, 14)), MiniGauge(float64(pct), 8), StyleText.Render(fmt.Sprintf("%3d%%", pct)))
}

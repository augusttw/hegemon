package views

import (
	"fmt"
	"hegemon/internal/domain"
	"strings"
)

// RenderIntel renders the strategic intelligence network, covert operations, and classified dossiers.
func RenderIntel(w *domain.World, selectedDossierIdx int, width int) string {
	var b strings.Builder
	agency := w.GetPlayerIntel()
	corp := w.GetPlayerCorp()
	if agency == nil || corp == nil {
		return "Nenhum aparelho de inteligência corporativa ativo."
	}

	alloc := agency.Allocation
	ciGauge := RenderSmoothGauge(float64(corp.CounterIntelRating), 100, 7, "#38BDF8")

	b.WriteString("╭─ " + StyleTitle.Render("👁 APARELHO DE INTELIGÊNCIA ESTRATÉGICA, ESPIONAGEM & DOSSIÊS") + " ─────────────╮\n")
	b.WriteString(fmt.Sprintf("│  ORÇAMENTO SEMANAL: %-10s  CONTRAINTELIGÊNCIA: %s  AGENTES: %-2d      │\n",
		StyleText.Render(FormatMoney(agency.WeeklyBudget)), ciGauge, len(agency.ActiveOperations)+2))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// 5 Pillars Allocation
	b.WriteString("│  " + StyleTitle.Render("🌐 ALOCAÇÃO DE RECURSOS ENTRE OS 5 PILARES DE INTELIGÊNCIA") + "                               │\n")
	b.WriteString(fmt.Sprintf("│  • Governo & Regulação: %2d%%   • Concorrentes & Megacorps: %2d%%   • Macroeconomia: %2d%%          │\n",
		alloc.GovRegulatory, alloc.CompetitorCorp, alloc.MacroEconomic))
	b.WriteString(fmt.Sprintf("│  • Descobertas de P&D:  %2d%%   • Contrainteligência/Defesa: %2d%%                                │\n",
		alloc.TechDiscovery, alloc.CounterIntel))
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Active Operations
	b.WriteString("│  " + StyleTitle.Render("🕵 OPERAÇÕES CLANDESTINAS EM ANDAMENTO NO TEATRO GLOBAL") + "                                  │\n")
	if len(agency.ActiveOperations) > 0 {
		for _, op := range agency.ActiveOperations {
			opGauge := RenderSmoothGauge(float64(op.ProgressWeeks), float64(op.DurationWeeks), 5, "#38BDF8")
			tName := op.TargetName
			if tName == "" {
				tName = op.TargetID
			}
			b.WriteString(fmt.Sprintf("│  • %-32s Alvo: %-16s  Progresso: %s  Sucesso: %2d%% │\n",
				StyleText.Render(string(op.Type)), StyleSlate.Render(tName), opGauge, op.SuccessRate))
		}
	} else {
		b.WriteString("│      Nenhuma missão ativa. Use [O] para deflagrar espionagem, sabotagem ou chantagem.       │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Classified Rumors & Market Whispers
	b.WriteString("│  " + StyleTitle.Render("📡 QUADRO DE RUMORES DE BASTIDORES & INTELIGÊNCIA IMPERFEITA") + "                                │\n")
	if len(w.Rumors) > 0 {
		for i, r := range w.Rumors {
			statusBadge := RenderBadge("NÃO VERIFICADO", "dark")
			if strings.Contains(string(r.Status), "INVESTIG") {
				pGauge := RenderSmoothGauge(float64(r.InvestigationProgress), 100, 4, "#38BDF8")
				statusBadge = RenderBadge(fmt.Sprintf("INVESTIGANDO %s", pGauge), "purple")
			} else if strings.Contains(string(r.Status), "CONFIRM") {
				statusBadge = RenderBadge("CONFIRMADO ✓", "green")
			} else if strings.Contains(string(r.Status), "REFUT") {
				statusBadge = RenderBadge("BOATO REFUTADO ✕", "red")
			}

			confBadge := RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "gold")
			if r.ConfidencePct >= 70 {
				confBadge = RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "green")
			} else if r.ConfidencePct <= 35 {
				confBadge = RenderBadge(fmt.Sprintf("%d%%", r.ConfidencePct), "red")
			}

			b.WriteString(fmt.Sprintf("│  [%d] %-42s  Confiança: %s  Status: %-22s │\n",
				i+1, StyleCyan.Render(r.Headline), confBadge, statusBadge))
		}
	} else {
		b.WriteString("│      Nenhum rumor circulando nas mesas de operações nesta semana.                          │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")

	// Intelligence Dossiers
	b.WriteString("│  " + StylePurple.Render("📁 DOSSIÊS CLASSIFICADOS & ANÁLISES PROBABILÍSTICAS") + "                                         │\n")
	if len(agency.Dossiers) > 0 {
		for i, rep := range agency.Dossiers {
			prefix := "  "
			if i == selectedDossierIdx {
				prefix = "► "
			}

			confBadge := RenderBadge(string(rep.Confidence), "dark")
			if rep.Confidence == "ALTA" || rep.Confidence == "HIGH" || rep.Confidence == "VERIFIED" {
				confBadge = RenderBadge(string(rep.Confidence), "green")
			}

			b.WriteString(fmt.Sprintf("│ %s[%d] %s %-32s  Probabilidade: %2d%%–%2d%%  Validade: %-2d sem │\n",
				prefix, i+1, confBadge, StyleGold.Render(rep.Title), rep.EstimatedProbMin, rep.EstimatedProbMax, rep.ExpiresWeeks))
			b.WriteString(fmt.Sprintf("│      Síntese: %-81s │\n", StyleSlate.Render(rep.Summary)))
		}
	} else {
		b.WriteString("│      Aguardando coleta de dados e relatórios forenses dos analistas em campo...            │\n")
	}
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString(fmt.Sprintf("│  AÇÕES: %s  %s  %s  %s │\n",
		StylePillDark.Render("[H] Heist Industrial"),
		StylePillDark.Render("[O] Operações Secretas"),
		StylePillDark.Render("[I] Investigar Rumor"),
		StylePillDark.Render("[D] Plantar Desinformação")))
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

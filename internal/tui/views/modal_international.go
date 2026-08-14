package views

import (
	"fmt"
	"hegemon/internal/data"
	"hegemon/internal/domain"
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderModalInternational renders the international division founding wizard.
func RenderModalInternational(w *domain.World, content *data.ContentBundle, selectedCountryIdx int, selectedSectorIdx int, width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	purpleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	b.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	b.WriteString(fmt.Sprintf("║  %s // INSTALAÇÃO DE NOVA PLANTA INDUSTRIAL NO EXTERIOR           ║\n", titleStyle.Render("EXPANSÃO INTERNACIONAL")))
	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("1. SELECIONE O PAÍS SOBERANO DE DESTINO:") + "                                                    ║\n")

	countries := content.Countries
	for i, c := range countries {
		prefix := "  "
		if i == selectedCountryIdx {
			prefix = "► "
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-25s  Impostos: %-4.1f%%  Estabilidade: %-3d  PIB: %-10s  Pop: %-3dM    ║\n",
			prefix, i+1, cyanStyle.Render(c.Name), c.BaseTaxRate*100, c.Stability, greenStyle.Render(FormatMoney(c.GDP)), c.Population/1000000))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + goldStyle.Render("2. SELECIONE O SETOR ESTRATÉGICO DA FILIAL:") + "                                                ║\n")

	sectors := content.Sectors
	for i, sec := range sectors {
		prefix := "  "
		if i == selectedSectorIdx {
			prefix = "► "
		}
		b.WriteString(fmt.Sprintf("║ %s[%d] %-32s  Margem Base: %-4.0f%%  P&D Dep: %-4.0f%%  Risco Reg: %-4.0f%% ║\n",
			prefix, i+1, purpleStyle.Render(sec.Name), sec.BaseMargin*100, sec.TechDependency*100, sec.RegulatoryRisk*100))
	}

	b.WriteString("╠══════════════════════════════════════════════════════════════════════════════════════════════╣\n")
	b.WriteString("║  " + grayStyle.Render("Investimento Inicial de Capex: $25.00M | Criação de 50 postos de trabalho de alta qualificação.") + "   ║\n")
	b.WriteString("║  " + cyanStyle.Render("[↑/↓] Selecionar  [Tab] Alternar País/Setor  [Enter] Fundar Filial Global  [Esc] Cancelar") + "       ║\n")
	b.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")

	return b.String()
}

package views

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderHelp renders the interactive command manual and keybinding references.
func RenderHelp(width int) string {
	var b strings.Builder

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00F2FE"))
	goldStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FCD34D"))
	greenStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#34D399"))
	cyanStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	grayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	pillStyle := lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#1E293B")).Foreground(lipgloss.Color("#38BDF8")).Padding(0, 1)

	b.WriteString("╭─ " + titleStyle.Render("MANUAL EXECUTIVO DE OPERAÇÕES & CONTROLES DO TERMINAL") + " ─────────────────────────╮\n")
	b.WriteString("│  " + goldStyle.Render("NAVEGAÇÃO ENTRE TELAS DO SISTEMA (ABAS)") + "                                                 │\n")
	b.WriteString("│  " + pillStyle.Render("Tab") + " / " + pillStyle.Render("Shift+Tab") + "  Alternar ciclicamente entre as abas estratégicas                  │\n")
	b.WriteString("│  " + pillStyle.Render("1 a 0") + "          Pular diretamente para uma aba numerada:                               │\n")
	b.WriteString("│                   " + cyanStyle.Render("1:Visão Geral  2:Corporação  3:Divisões  4:P&D Tech  5:Mercados") + "      │\n")
	b.WriteString("│                   " + cyanStyle.Render("6:Dinastia     7:Inteligência 8:Política 9:Geopolítica 0:Notícias") + "      │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("PROGRESSÃO TEMPORAL & TURNO") + "                                                            │\n")
	b.WriteString("│  " + pillStyle.Render("n") + " ou " + pillStyle.Render("Espaço") + "     Avançar 1 Semana (1 Turno Operacional)                                    │\n")
	b.WriteString("│  " + pillStyle.Render("N") + "             Avançar 4 Semanas (1 Mês de Consolidação Financeira)                     │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("COMANDOS ESTRATÉGICOS CONTEXTUAIS") + "                                                   │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 2 (Corporação):") + " " + pillStyle.Render("D") + " Empréstimo ($50M)  " + pillStyle.Render("R") + " Amortizar Dívida ($25M)  " + pillStyle.Render("B") + " Recompra ($10M)   │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 3 (Divisões):") + "   " + pillStyle.Render("↑/↓") + " Selecionar  " + pillStyle.Render("Q") + " Qualidade  " + pillStyle.Render("T") + " Tecnologia  " + pillStyle.Render("M") + " Marca  " + pillStyle.Render("E") + " Alcance │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 4 (P&D Tech):") + "   " + pillStyle.Render("↑/↓") + " Selecionar  " + pillStyle.Render("Enter") + " Financiar Pesquisa Selecionada                  │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 7 (Inteligência):") + pillStyle.Render("E") + " Espionagem  " + pillStyle.Render("S") + " Vigilância  " + pillStyle.Render("A") + " Auditoria  " + pillStyle.Render("+/-") + " Verba       │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("GERENCIAMENTO DE CAMPANHA & SISTEMA") + "                                                  │\n")
	b.WriteString("│  " + pillStyle.Render("s") + "             Abrir menu para Salvar Campanha                                         │\n")
	b.WriteString("│  " + pillStyle.Render("l") + "             Abrir menu para Carregar Savegame                                       │\n")
	b.WriteString("│  " + pillStyle.Render("?") + "             Exibir / Ocultar este Manual de Ajuda                                   │\n")
	b.WriteString("│  " + pillStyle.Render("q") + " ou " + pillStyle.Render("Ctrl+C") + "    Sair do Jogo                                                            │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + grayStyle.Render("Pressione qualquer tecla ou [Esc] para fechar o manual e retornar ao jogo.") + "                 │\n")
	b.WriteString("╰────────────────────────────────────────────────────────────────────────────────────────────╯\n")

	return b.String()
}

package views

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderHelp renders the interactive command manual, keybindings, and mechanics guide.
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
	b.WriteString("│  " + pillStyle.Render("Tab") + " / " + pillStyle.Render("Shift+Tab") + "  Alternar ciclicamente entre as 10 abas estratégicas               │\n")
	b.WriteString("│  " + pillStyle.Render("1 a 0") + "          Pular diretamente para uma aba:                                         │\n")
	b.WriteString("│                   " + cyanStyle.Render("1:Visão Geral  2:Corporação  3:Divisões  4:P&D Tech  5:Mercados") + "      │\n")
	b.WriteString("│                   " + cyanStyle.Render("6:Dinastia     7:Inteligência 8:Política 9:Geopolítica 0:Notícias") + "      │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("ROLAGEM DE TELA & NAVEGAÇÃO VERTICAL") + "                                                    │\n")
	b.WriteString("│  " + pillStyle.Render("Scroll do Mouse") + " Rolar telas longas para cima ou para baixo livremente               │\n")
	b.WriteString("│  " + pillStyle.Render("PgDn") + " / " + pillStyle.Render("PgUp") + "       Descer / Subir 8 linhas na visualização                               │\n")
	b.WriteString("│  " + pillStyle.Render("j") + " / " + pillStyle.Render("k") + " ou " + pillStyle.Render("↑/↓") + "   Mover cursor de seleção ou rolar tela linha a linha                   │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("PROGRESSÃO TEMPORAL & TURNO") + "                                                            │\n")
	b.WriteString("│  " + pillStyle.Render("n") + " ou " + pillStyle.Render("Espaço") + "     Avançar 1 Semana (1 Turno Operacional)                                    │\n")
	b.WriteString("│  " + pillStyle.Render("N") + "             Avançar 4 Semanas (1 Mês de Consolidação Financeira)                     │\n")
	b.WriteString("│  " + pillStyle.Render("e") + "             Abrir e Deliberar sobre Situações Críticas & Oportunidades em Andamento │\n")
	b.WriteString("├────────────────────────────────────────────────────────────────────────────────────────────┤\n")
	b.WriteString("│  " + goldStyle.Render("COMANDOS ESTRATÉGICOS CONTEXTUAIS") + "                                                   │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 1 (Visão Geral):") + " " + pillStyle.Render("X") + " Contra-Atacar Rival / Escândalo  " + pillStyle.Render("V") + " Vitórias & Hegemonia           │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 2 (Corporação):") + "  " + pillStyle.Render("O") + " OPA Hostil  " + pillStyle.Render("W") + " Poison Pill  " + pillStyle.Render("I") + " IPO  " + pillStyle.Render("D") + " Empréstimo  " + pillStyle.Render("H") + " Headhunter │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 3 (Divisões):") + "    " + pillStyle.Render("C/Enter") + " Capex  " + pillStyle.Render("P") + " Preço  " + pillStyle.Render("Q") + " Qualidade  " + pillStyle.Render("T") + " Tech  " + pillStyle.Render("M") + " Marca  " + pillStyle.Render("I") + " Expansão  │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 4 (P&D Tech):") + "    " + pillStyle.Render("↑/↓") + " Selecionar  " + pillStyle.Render("Enter") + " Financiar Pesquisa de Inovação de Ponta        │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 5 (Mercados):") + "    " + pillStyle.Render("←/→") + " Alternar País  " + pillStyle.Render("C/Enter") + " Capex  " + pillStyle.Render("G") + " Guerra Preço  " + pillStyle.Render("B/S") + " Ações │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 6 (Dinastia):") + "    " + pillStyle.Render("M") + " Casamento  " + pillStyle.Render("T") + " Mentoria Herdeiro  " + pillStyle.Render("X") + " Escândalo  " + pillStyle.Render("H") + " Holding │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 7 (Inteligência):") + " " + pillStyle.Render("H") + " Heist Industrial (Roubar Tech)  " + pillStyle.Render("O") + " Operação  " + pillStyle.Render("I") + " Investigar  │\n")
	b.WriteString("│  " + greenStyle.Render("Aba 8 (Política):") + "    " + pillStyle.Render("B/Enter") + " Licitação  " + pillStyle.Render("R") + " Audiência PM  " + pillStyle.Render("L") + " Lobbying  " + pillStyle.Render("M") + " Mídia │\n")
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

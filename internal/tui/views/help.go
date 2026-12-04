package views

import (
	"strings"
)

// RenderHelp renders the command manual with aligned key bindings.
func RenderHelp(width int) string {
	if width <= 0 {
		width = 100
	}
	var b strings.Builder

	nav := []string{
		KeyHint("Tab / Shift+Tab", "alternar entre as 10 abas", 18),
		KeyHint("1 … 0", "ir direto para uma aba", 18),
		KeyHint("PgUp / PgDn", "rolar a tela", 18),
		KeyHint("↑/↓ ou j/k", "mover seleção", 18),
		KeyHint("scroll do mouse", "rolar livremente", 18),
		KeyHint("n ou Espaço", "avançar 1 semana", 18),
		KeyHint("N", "avançar 1 mês (4 semanas)", 18),
		KeyHint("e", "abrir situações críticas", 18),
		KeyHint("?", "abrir/fechar este manual", 18),
		KeyHint("s / l", "salvar / carregar campanha", 18),
		KeyHint("q / Ctrl+C", "sair do jogo", 18),
	}
	b.WriteString(strings.Join(Panel("NAVEGAÇÃO & TEMPO", width, nav...), "\n"))

	type action struct{ key, description string }
	type group struct {
		title   string
		actions []action
	}
	groups := []group{
		{"Aba 1 · Visão Geral", []action{{"J", "sala de carreira: renunciar, assumir ou fundar"}, {"U", "sala de defesa criminal"}, {"X", "ciclar contra-medida do rival"}, {"x", "executar contra-medida (recomendada)"}, {"V", "vitórias e hegemonia"}}},
		{"Aba 2 · Corporação", []action{{"O", "OPA hostil"}, {"W", "poison pill"}, {"K", "golpe de conselho / proxy fight"}, {"I", "IPO"}, {"D", "bancos e crédito"}, {"R", "amortizar dívida"}, {"H", "headhunter"}, {"V", "votação do conselho"}, {"U", "emitir ações"}, {"T", "contrato intercompany"}, {"Y", "renegociar salário de CEO"}, {"Z", "programa de segurança"}, {"M", "campanha de marca"}}},
		{"Aba 3 · Divisões", []action{{"C / Enter", "estúdio de capex"}, {"P", "estratégia de preço"}, {"I", "nova filial internacional"}, {"S", "diversificar fornecedor"}}},
		{"Aba 4 · P&D", []action{{"↑/↓", "selecionar tecnologia"}, {"Enter", "financiar pesquisa"}}},
		{"Aba 5 · Mercados", []action{{"←/→", "trocar país"}, {"B / S", "comprar / vender ações"}, {"10% / 50%", "assento no conselho / controle"}, {"G", "guerra de preços"}, {"A", "aquisição"}, {"E", "expandir operação"}}},
		{"Aba 6 · Dinastia", []action{{"G", "desviar caixa para a dinastia"}, {"L", "lavar caixa dois"}, {"V", "subornar conselheiro"}, {"M", "casamento de poder"}, {"T", "mentoria de herdeiro"}, {"H", "holding familiar"}, {"X", "resolver escândalo"}, {"P", "sucessor primário"}}},
		{"Aba 7 · Inteligência", []action{{"H", "heist industrial"}, {"O", "operações secretas"}, {"I", "investigar rumor selecionado"}, {"R", "ciclar rumor"}, {"T", "ciclar alvo"}, {"P", "priorizar pilar de inteligência"}, {"D", "desinformação"}, {"E", "espionagem"}, {"+ / -", "orçamento semanal"}}},
		{"Aba 8 · Política", []action{{"B / Enter", "licitação"}, {"R", "audiência com primeiro-ministro"}, {"[ ]", "selecionar projeto de lei"}, {"O / P", "apoiar / combater projeto"}, {"C", "doar ao partido no poder"}, {"L", "lobbying geral"}, {"M", "mídia e campanhas"}}},
	}
	context := []string{}
	for _, g := range groups {
		context = append(context, StyleGold.Bold(true).Render(g.title))
		if width < 100 {
			for _, a := range g.actions {
				context = append(context, "  "+KeyHint(a.key, a.description, 10))
			}
			continue
		}
		for i := 0; i < len(g.actions); i += 2 {
			line := "  " + KeyHint(g.actions[i].key, g.actions[i].description, 10)
			if i+1 < len(g.actions) {
				line += "   " + KeyHint(g.actions[i+1].key, g.actions[i+1].description, 10)
			}
			context = append(context, line)
		}
	}
	b.WriteString("\n" + strings.Join(Panel("COMANDOS POR TELA", width, context...), "\n"))

	tips := []string{}
	for _, tip := range []string{
		"O jogo avança em semanas, mas a receita só entra no caixa no fechamento mensal. Use N para avançar o mês inteiro (4 semanas).",
		"Sua empresa cresce quando você investe em capacidade, qualidade e distribuição. Participação de mercado sozinha não cria caixa.",
		"Dilemas têm consequências reais: requisitos, risco e desdobramentos posteriores. Ignorar um prazo também custa caro.",
		"O diretor narrativo evita repetir o mesmo tipo de crise. Arcos de vários capítulos aparecem ao longo das décadas.",
		"Transações com partes relacionadas e contratos intercompany movem caixa de verdade. O sigilo cria caixa dois; o risco de governança alto atrai auditoria forense.",
		"Pressione J na visão geral para renunciar ao cargo de CEO, assumir outra empresa ou fundar uma nova com capital pessoal.",
		"Se a auditoria virar processo criminal, pressione U: contrate defesa, negocie delação, destrua provas, articule no MP, fuja para o exílio ou busque perdão político.",
		"Pressione qualquer tecla ou Esc para voltar ao jogo.",
	} {
		for _, line := range Wrap(tip, width-4) {
			tips = append(tips, StyleMuted.Render(line))
		}
		tips = append(tips, "")
	}
	b.WriteString("\n" + strings.Join(Panel("COMO JOGAR", width, tips...), "\n"))
	return b.String()
}

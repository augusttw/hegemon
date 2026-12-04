"""Interactive Terminal UI application powered by Textual and Rich."""
from textual.app import App as TextualApp, ComposeResult
from textual.containers import Container, Horizontal, Vertical, VerticalScroll
from textual.screen import Screen, ModalScreen
from textual.widgets import (
    Button, DataTable, Footer, Header, Label, ProgressBar,
    Static, TabbedContent, TabPane, Input, Select
)
from textual.binding import Binding

from hegemon.app.app import App
from hegemon.app.commands import (
    InvestCapexCommand, SetPricingStrategyCommand, TakeBankLoanCommand,
    RepayBankLoanCommand, StartRDProjectCommand, StartIntelOperationCommand,
    SubmitTenderBidCommand, DepositTrustFundCommand, FoundHoldingCompanyCommand,
    ChooseSituationOptionCommand
)
from hegemon.domain.models import get_available_banks


def fmt_money(amount: int) -> str:
    if abs(amount) >= 1_000_000_000:
        return f"${amount / 1_000_000_000:.2f}B"
    if abs(amount) >= 1_000_000:
        return f"${amount / 1_000_000:.2f}M"
    if abs(amount) >= 1_000:
        return f"${amount / 1_000:.1f}K"
    return f"${amount:,}"


class SituationModal(ModalScreen[None]):
    """Modal displaying multi-turn dilemmas and choices."""

    def __init__(self, situation, app_core: App):
        super().__init__()
        self.situation = situation
        self.app_core = app_core

    def compose(self) -> ComposeResult:
        with Vertical(id="situation_dialog"):
            yield Label(f"⚡ {self.situation.title}", id="situation_title")
            yield Label(f"Categoria: {self.situation.category} | Prazo Restante: {self.situation.remaining_weeks} semanas", id="situation_meta")
            yield Static(f"\n{self.situation.context}\n", id="situation_context")
            
            if self.situation.known_info:
                yield Label("Informações Confirmadas:", classes="section_title")
                for k in self.situation.known_info:
                    yield Label(f"  • {k}")

            if self.situation.uncertain_info:
                yield Label("\nInformações de Inteligência:", classes="section_title")
                for u in self.situation.uncertain_info:
                    yield Label(f"  ? {u}")

            yield Label("\nOpções Estratégicas de Resolução:", classes="section_title")
            with VerticalScroll(id="situation_options"):
                for opt in self.situation.options:
                    cost_str = f" [Custo: {fmt_money(opt.min_cash)}]" if opt.min_cash > 0 else ""
                    risk_str = f" [Risco: {opt.risk_pct}%]" if opt.risk_pct > 0 else ""
                    yield Button(
                        f"{opt.label}{cost_str}{risk_str}\n  → {opt.description}",
                        id=f"opt_{opt.id}",
                        classes="situation_btn"
                    )

    def on_button_pressed(self, event: Button.Pressed) -> None:
        btn_id = event.button.id
        if btn_id and btn_id.startswith("opt_"):
            opt_id = btn_id[4:]
            try:
                self.app_core.dispatch(ChooseSituationOptionCommand(
                    situation_id=self.situation.id,
                    option_id=opt_id
                ))
            except Exception as e:
                self.app_core.last_feedback = f"Erro: {e}"
            self.dismiss()


class MainGameScreen(Screen):
    """Main Game Interface with live multi-system tabs."""

    BINDINGS = [
        Binding("space", "tick", "Avançar Semana (Turno)", priority=True),
        Binding("n", "tick", "Avançar Semana"),
        Binding("s", "save", "Salvar Jogo"),
        Binding("escape", "quit_menu", "Menu Principal"),
    ]

    def __init__(self, app_core: App):
        super().__init__()
        self.app_core = app_core

    def compose(self) -> ComposeResult:
        yield Header(show_clock=True)
        
        # Empire Status Banner
        with Horizontal(id="status_bar"):
            yield Label(id="header_date")
            yield Label(id="header_player")
            yield Label(id="header_corp")
            yield Label(id="header_tier")

        # Multi-tab view
        with TabbedContent():
            with TabPane("Visão Geral", id="tab_overview"):
                with VerticalScroll():
                    yield Label("📊 RESUMO EXECUTIVO DO IMPÉRIO", classes="pane_header")
                    yield Static(id="overview_metrics")
                    yield Label("\n📰 ÚLTIMAS NOTÍCIAS GLOBAIS", classes="pane_header")
                    yield DataTable(id="news_table")
                    yield Label("\n📜 CRÔNICA HISTÓRICA DA DINASTIA", classes="pane_header")
                    yield DataTable(id="chronicle_table")

            with TabPane("Corporação", id="tab_corp"):
                with VerticalScroll():
                    yield Label("🏢 FILIAIS & OPERAÇÕES INDUSTRIAIS", classes="pane_header")
                    yield DataTable(id="divisions_table")
                    yield Label("\n🔬 PROJETOS ATIVOS DE PESQUISA & DESENVOLVIMENTO (P&D)", classes="pane_header")
                    yield DataTable(id="rd_table")
                    yield Label("\n👥 CONSELHO DE ADMINISTRAÇÃO & GOVERNANÇA", classes="pane_header")
                    yield DataTable(id="board_table")
                    yield Label("\n💳 ESTRUTURA DE CAPITAL & LINHAS DE DÍVIDA", classes="pane_header")
                    yield DataTable(id="debt_table")

            with TabPane("Mercados & Bolsa", id="tab_markets"):
                with VerticalScroll():
                    yield Label("📈 COTAÇÕES NA BOLSA DE VALORES", classes="pane_header")
                    yield DataTable(id="stocks_table")
                    yield Label("\n🌐 PARTICIPAÇÃO DE MERCADO POR SETOR", classes="pane_header")
                    yield DataTable(id="markets_table")

            with TabPane("Dinastia", id="tab_dynasty"):
                with VerticalScroll():
                    yield Label("👑 LINHAGEM DINÁSTICA & SUCESSÃO", classes="pane_header")
                    yield Static(id="dynasty_summary")
                    yield Label("\n🌳 MEMBROS DA FAMÍLIA & HERDEIROS", classes="pane_header")
                    yield DataTable(id="family_table")

            with TabPane("Governo & Licitações", id="tab_politics"):
                with VerticalScroll():
                    yield Label("🏛️ LICITAÇÕES PÚBLICAS DISPONÍVEIS", classes="pane_header")
                    yield DataTable(id="tenders_table")
                    yield Label("\n📜 CONTRATOS GOVERNAMENTAIS VIGENTES", classes="pane_header")
                    yield DataTable(id="contracts_table")

            with TabPane("Inteligência & Mídia", id="tab_intel"):
                with VerticalScroll():
                    yield Label("🕵️ OPERAÇÕES DE INTELIGÊNCIA & ESPIONAGEM", classes="pane_header")
                    yield DataTable(id="intel_table")
                    yield Label("\n📡 RUMORES DE MERCADO SOB INVESTIGAÇÃO", classes="pane_header")
                    yield DataTable(id="rumors_table")

            with TabPane("Rivalidade & Nêmesis", id="tab_rivalry"):
                with VerticalScroll():
                    yield Label("⚔️ NÊMESIS CORPORATIVA", classes="pane_header")
                    yield Static(id="nemesis_summary")

            with TabPane("Campanha & Objetivos", id="tab_campaign"):
                with VerticalScroll():
                    yield Label("🎯 MANDATOS DA CAMPANHA", classes="pane_header")
                    yield DataTable(id="objectives_table")

        with Horizontal(id="footer_bar"):
            yield Button("Avançar Semana [Space]", id="btn_tick", variant="primary")
            yield Button("Salvar Jogo [S]", id="btn_save")
            yield Label(id="feedback_label")

        yield Footer()

    def on_mount(self) -> None:
        self.refresh_all_views()

    def action_tick(self) -> None:
        """Advance one week simulation tick."""
        try:
            self.app_core.tick()
        except Exception as e:
            self.app_core.last_feedback = f"Erro na simulação: {e}"

        self.refresh_all_views()
        self.check_pending_situations()

    def action_save(self) -> None:
        try:
            path = self.app_core.save_game()
            self.app_core.last_feedback = f"Salvo com sucesso em {path.name}"
        except Exception as e:
            self.app_core.last_feedback = f"Erro ao salvar: {e}"
        self.refresh_all_views()

    def action_quit_menu(self) -> None:
        self.app.pop_screen()

    def on_button_pressed(self, event: Button.Pressed) -> None:
        if event.button.id == "btn_tick":
            self.action_tick()
        elif event.button.id == "btn_save":
            self.action_save()

    def check_pending_situations(self) -> None:
        if self.app_core.world and self.app_core.world.pending_situation:
            sit = self.app_core.world.pending_situation
            self.app.push_screen(SituationModal(sit, self.app_core))

    def refresh_all_views(self) -> None:
        w = self.app_core.world
        cal = self.app_core.calendar
        if not w:
            return

        player = w.get_player()
        player_corp = w.get_player_corp()
        player_fam = w.get_player_family()

        # Header Status
        self.query_one("#header_date", Label).update(f"📅 {cal.formatted()}")
        p_wealth = fmt_money(player.wealth) if player else "$0"
        p_name = player.full_name if player else "Nenhum"
        self.query_one("#header_player", Label).update(f"👤 {p_name} | Fortuna: {p_wealth}")
        
        c_val = fmt_money(player_corp.valuation) if player_corp else "$0"
        c_cash = fmt_money(player_corp.cash) if player_corp else "$0"
        c_name = player_corp.name if player_corp else "Sem Conglomerado"
        self.query_one("#header_corp", Label).update(f"🏢 {c_name} | Val: {c_val} | Caixa: {c_cash}")
        
        tier = w.hegemon_status.tier_title
        power = w.hegemon_status.power_score
        self.query_one("#header_tier", Label).update(f"🏆 {tier} ({power} pts)")

        # Feedback
        self.query_one("#feedback_label", Label).update(self.app_core.last_feedback or "Pronto. Pressione [Space] para avançar.")

        # Overview Metrics
        if player_corp and player and player_fam:
            ov_text = (
                f"• Conglomerado: {player_corp.name} ({player_corp.ticker})\n"
                f"• Valuation: {fmt_money(player_corp.valuation)} | Caixa Líquido: {fmt_money(player_corp.cash)} | Dívida Total: {fmt_money(player_corp.total_debt)}\n"
                f"• Receita Semanal: {fmt_money(player_corp.weekly_revenue)} | Lucro Líquido Semanal: {fmt_money(player_corp.weekly_net_income)}\n"
                f"• Rating Tecnológico: {player_corp.tech_rating}/100 | Confiança Pública: {player_corp.public_trust}/100 | Acesso Governamental: {player_corp.gov_access}/100\n"
                f"• Dinastia: Casa {player_fam.surname} (Geração {player_fam.generations_count}) | Prestígio: {player_fam.prestige} | Fundo Fiduciário: {fmt_money(player_fam.trust_fund_cash)}"
            )
            self.query_one("#overview_metrics", Static).update(ov_text)

        # News Table
        news_dt = self.query_one("#news_table", DataTable)
        news_dt.clear(columns=True)
        news_dt.add_columns("Data", "Editoria", "Manchete", "Veículo")
        for n in w.archive.news[:8]:
            news_dt.add_row(n.date_str, n.category, n.headline, n.publisher)

        # Chronicle Table
        chron_dt = self.query_one("#chronicle_table", DataTable)
        chron_dt.clear(columns=True)
        chron_dt.add_columns("Semana", "Marco", "Descrição", "Categoria")
        for ch in w.archive.chronicle[:8]:
            chron_dt.add_row(f"Ano {ch.year} Sem {ch.week}", ch.title, ch.description, ch.category)

        # Divisions Table
        div_dt = self.query_one("#divisions_table", DataTable)
        div_dt.clear(columns=True)
        div_dt.add_columns("Setor", "Nome da Filial", "País", "Qualidade", "Tecnologia", "Estratégia de Preço")
        if player_corp:
            for d in player_corp.divisions:
                div_dt.add_row(d.sector_id.upper(), d.name, d.country_id, f"{d.quality_rating:.1f}", f"{d.tech_advantage:.1f}", d.pricing_strategy)

        # R&D Table
        rd_dt = self.query_one("#rd_table", DataTable)
        rd_dt.clear(columns=True)
        rd_dt.add_columns("Tecnologia", "Setor", "Progresso", "Semanas Restantes", "Aporte Semanal")
        if player_corp:
            for rd in player_corp.active_rd_projects:
                rd_dt.add_row(rd.tech_name, rd.sector_id, f"{rd.progress_pct:.1f}%", str(rd.remaining_weeks), fmt_money(rd.weekly_funding))

        # Board Table
        board_dt = self.query_one("#board_table", DataTable)
        board_dt.clear(columns=True)
        board_dt.add_columns("Conselheiro", "Ações", "Participação", "Aprovação", "Lealdade", "Preferencia")
        if player_corp:
            for bm in player_corp.board:
                pct = (bm.shares_owned / max(1, player_corp.total_shares)) * 100.0
                board_dt.add_row(bm.person_name, f"{bm.shares_owned:,}", f"{pct:.1f}%", f"{bm.approval}%", f"{bm.loyalty}%", bm.preference)

        # Debt Table
        debt_dt = self.query_one("#debt_table", DataTable)
        debt_dt.clear(columns=True)
        debt_dt.add_columns("Credor", "Principal", "Taxa de Juros", "Maturidade")
        if player_corp:
            for debt in player_corp.debt_facilities:
                debt_dt.add_row(debt.creditor_name, fmt_money(debt.principal), f"{debt.interest_rate*100:.2f}% a.a.", f"{debt.maturity_weeks} semanas")

        # Stocks Table
        stocks_dt = self.query_one("#stocks_table", DataTable)
        stocks_dt.clear(columns=True)
        stocks_dt.add_columns("Ticker", "Empresa", "Preço da Ação", "Variação", "Valuation", "Sentimento")
        for c in sorted(w.corporations.values(), key=lambda x: x.valuation, reverse=True):
            if c.is_publicly_traded and not c.is_bankrupt:
                var = ((c.share_price - c.previous_close) / max(0.01, c.previous_close)) * 100.0
                stocks_dt.add_row(c.ticker, c.name, f"${c.share_price:.2f}", f"{var:+.2f}%", fmt_money(c.valuation), f"{c.market_sentiment:.1f}")

        # Markets Table
        m_dt = self.query_one("#markets_table", DataTable)
        m_dt.clear(columns=True)
        m_dt.add_columns("Mercado", "Tamanho Anual", "Sua Participação", "Líder de Mercado")
        for m_key, m in sorted(w.markets.items()):
            p_share = m.market_shares.get(player_corp.id if player_corp else "", 0.0)
            top_corp_id = max(m.market_shares, key=m.market_shares.get) if m.market_shares else "Nenhum"
            top_corp_name = w.corporations[top_corp_id].name if top_corp_id in w.corporations else top_corp_id
            m_dt.add_row(m_key, fmt_money(m.annual_market_size), f"{p_share:.1f}%", f"{top_corp_name} ({m.market_shares.get(top_corp_id, 0):.1f}%)")

        # Dynasty Summary
        if player_fam and player:
            dyn_text = (
                f"• Chefe da Casa: {player.full_name} (Idade: {player.age} anos, Saúde: {player.health}%)\n"
                f"• Cônjuge: {w.people[player.spouse_id].full_name if player.spouse_id in w.people else 'Solteiro'}\n"
                f"• Herdeiro Presuntivo: {w.people[player_fam.will.primary_heir_id].full_name if player_fam.will.primary_heir_id in w.people else 'Não Designado'}\n"
                f"• Fundo Fiduciário Familiar: {fmt_money(player_fam.trust_fund_cash)}\n"
                f"• Holding Familiar: {player_fam.holding.name if player_fam.holding else 'Nenhuma Constituída'}"
            )
            self.query_one("#dynasty_summary", Static).update(dyn_text)

        # Family Table
        fam_dt = self.query_one("#family_table", DataTable)
        fam_dt.clear(columns=True)
        fam_dt.add_columns("Nome", "Papel", "Idade", "Patrimônio", "Liderança", "Finanças", "Tecnologia")
        if player_fam:
            for m_id in player_fam.member_ids:
                p = w.people.get(m_id)
                if p and p.is_alive:
                    fam_dt.add_row(p.full_name, p.role, str(p.age), fmt_money(p.wealth), str(p.attributes.leadership), str(p.attributes.finance), str(p.attributes.technology))

        # Tenders Table
        tenders_dt = self.query_one("#tenders_table", DataTable)
        tenders_dt.clear(columns=True)
        tenders_dt.add_columns("Licitação", "Setor", "País", "Orçamento Anual", "Prazo", "Sua Proposta")
        for t in w.gov_tenders:
            if t.status == "Aberta":
                bid_text = f"${t.player_bid.annual_price:,}/ano" if t.player_bid else "Não Enviada"
                tenders_dt.add_row(t.title, t.sector_id.upper(), t.country_id, fmt_money(t.annual_budget), f"{t.deadline_weeks - cal.total_weeks} sem", bid_text)

        # Contracts Table
        contracts_dt = self.query_one("#contracts_table", DataTable)
        contracts_dt.clear(columns=True)
        contracts_dt.add_columns("Contrato", "Setor", "País", "Valor Anual", "Ganhador", "Anos Restantes")
        for c in w.gov_contracts:
            w_name = w.corporations[c.winner_corp_id].name if c.winner_corp_id in w.corporations else c.winner_corp_id
            contracts_dt.add_row(c.title, c.sector_id.upper(), c.country_id, fmt_money(c.annual_value), w_name, f"{c.remaining_years} anos")

        # Intel Table
        intel_dt = self.query_one("#intel_table", DataTable)
        intel_dt.clear(columns=True)
        intel_dt.add_columns("Tipo de Operação", "Alvo", "Custo/Sem", "Progresso", "Chance de Sucesso")
        for op in w.intel_operations:
            intel_dt.add_row(op.type, op.target_name, fmt_money(op.weekly_cost), f"{op.progress_weeks}/{op.duration_weeks} sem", f"{op.success_rate}%")

        # Rumors Table
        rumors_dt = self.query_one("#rumors_table", DataTable)
        rumors_dt.clear(columns=True)
        rumors_dt.add_columns("Categoria", "Manchete do Boato", "Alvo", "Confiança", "Status")
        for rm in w.rumors:
            rumors_dt.add_row(rm.category, rm.headline, rm.target_name, f"{rm.confidence_pct}%", rm.status)

        # Nemesis Summary
        nem = w.nemesis
        if nem:
            nem_text = (
                f"• Megacorporação Nêmesis: {nem.arch_rival_corp_name}\n"
                f"• CEO Rival: {nem.ceo_name}\n"
                f"• Nível de Hostilidade: {nem.hostility_level} (Pontuação de Rivalidade: {nem.rivalry_score}/100)\n"
                f"• Esquema Hostil em Curso: '{nem.active_scheme_title}'\n"
                f"  → {nem.active_scheme_desc}\n"
                f"• Progresso do Esquema: {nem.scheme_progress_weeks}/{nem.scheme_total_weeks} semanas"
            )
        else:
            nem_text = "Nenhuma nêmesis ativa no momento."
        self.query_one("#nemesis_summary", Static).update(nem_text)

        # Campaign Objectives Table
        obj_dt = self.query_one("#objectives_table", DataTable)
        obj_dt.clear(columns=True)
        obj_dt.add_columns("Objetivo", "Descrição", "Meta", "Valor Atual", "Status")
        if w.campaign:
            for obj in w.campaign.objectives:
                st = "✓ CONCLUÍDO" if obj.is_completed else "EM ANDAMENTO"
                obj_dt.add_row(obj.title, obj.description, f"{obj.target_value:,.0f}", f"{obj.current_value:,.0f}", st)


class TitleScreen(Screen):
    """Title Screen and New Game Configuration."""

    def compose(self) -> ComposeResult:
        with Vertical(id="title_container"):
            yield Label("⚡ H E G E M O N ⚡", id="title_ascii")
            yield Label("Corporate Dynasty & Grand Strategy Engine in Terminal", id="title_subtitle")
            
            with Vertical(id="menu_buttons"):
                yield Button("▶ Iniciar Nova Campanha", id="btn_new_game", variant="primary")
                yield Button("⚙️ Benchmark Headless (100 Anos)", id="btn_benchmark")
                yield Button("❌ Sair", id="btn_exit")

    def on_button_pressed(self, event: Button.Pressed) -> None:
        if event.button.id == "btn_new_game":
            app_core = self.app.app_core  # type: ignore
            app_core.new_game()
            self.app.push_screen(MainGameScreen(app_core))
        elif event.button.id == "btn_benchmark":
            from hegemon.sim.headless import run_headless_benchmark
            run_headless_benchmark(years=10, seed=424242, verbose=True)
            self.app.exit()
        elif event.button.id == "btn_exit":
            self.app.exit()


class HegemonTUIApp(TextualApp):
    """Main Textual Application entry point."""

    CSS = """
    Screen {
        background: #0d1117;
        color: #c9d1d9;
    }
    #title_container {
        align: center middle;
        text-align: center;
        padding: 4;
    }
    #title_ascii {
        font-size: 24;
        text-style: bold;
        color: #58a6ff;
        padding-bottom: 1;
    }
    #title_subtitle {
        color: #8b949e;
        padding-bottom: 2;
    }
    #menu_buttons {
        width: 40;
        align: center middle;
    }
    #menu_buttons Button {
        width: 100%;
        margin-bottom: 1;
    }
    #status_bar {
        height: 3;
        background: #161b22;
        border-bottom: solid #30363d;
        padding: 0 1;
        align: left middle;
    }
    #status_bar Label {
        margin-right: 2;
        text-style: bold;
    }
    #header_date { color: #7ee787; }
    #header_player { color: #79c0ff; }
    #header_corp { color: #ffa657; }
    #header_tier { color: #d2a8ff; }
    .pane_header {
        text-style: bold;
        color: #58a6ff;
        background: #161b22;
        padding: 0 1;
        margin-top: 1;
        margin-bottom: 1;
    }
    #footer_bar {
        height: 3;
        background: #161b22;
        border-top: solid #30363d;
        align: left middle;
        padding: 0 1;
    }
    #footer_bar Button {
        margin-right: 2;
    }
    #feedback_label {
        color: #e3b341;
        text-style: italic;
    }
    #situation_dialog {
        background: #161b22;
        border: solid #f85149;
        padding: 2;
        width: 80;
        height: 80%;
        align: center middle;
    }
    #situation_title {
        color: #ff7b72;
        font-size: 18;
        text-style: bold;
    }
    #situation_meta {
        color: #8b949e;
        padding-bottom: 1;
    }
    .section_title {
        color: #79c0ff;
        text-style: bold;
        margin-top: 1;
    }
    .situation_btn {
        margin-bottom: 1;
        width: 100%;
    }
    """

    def __init__(self, app_core: App | None = None):
        super().__init__()
        self.app_core: App = app_core or App()

    def on_mount(self) -> None:
        self.push_screen(TitleScreen())

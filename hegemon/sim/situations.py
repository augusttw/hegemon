"""Procedural multi-turn situations and crisis engine."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.situation import Situation, SituationActor, SituationOption, SituationOptionEffects
from hegemon.domain.world import World


def check_and_generate_situations(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Monitors systemic triggers and instantiates multi-turn situations."""
    player = w.get_player()
    player_corp = w.get_player_corp()
    if not player or not player_corp:
        return

    if len(w.active_situations) >= 3 or w.pending_situation is not None:
        return

    turn = cal.total_weeks

    def is_type_active(stype: str) -> bool:
        return any(s.type == stype for s in w.active_situations.values())

    rival_ids = sorted([cid for cid, c in w.corporations.items() if cid != player_corp.id and not c.is_bankrupt])

    # 1. Startup Buyout Opportunity
    if (turn == 3 or (turn % 48 == 16 and prng.chance(0.40))) and not is_type_active("Oportunidade: Startup"):
        startup_name = "Aetheria Synapse Labs"
        sit_id = f"sit_startup_{turn}"
        sit = Situation(
            id=sit_id,
            type="Oportunidade: Startup",
            title=f"Oportunidade: Aquisição da Startup {startup_name}",
            category="Oportunidade",
            stage=1,
            max_stages=1,
            created_week=turn,
            deadline_weeks=4,
            actors=[
                SituationActor(person_name="Dra. Elena Rostova", role_title="Fundadora & Pesquisadora", stance="Buscando Capital"),
                SituationActor(corp_id=player_corp.id, corp_name=player_corp.name, role_title="Investidor Potencial", stance="Avaliador")
            ],
            context=f"A startup acadêmica {startup_name} patenteou uma promissora arquitetura neural. Ela busca um aporte estratégico de capital.",
            known_info=[
                "Valuation da rodada de investimento: $15M por 80% do controle societário.",
                "A tecnologia concede +12 em P&D e eleva a qualidade fabril.",
                "Se você recusar, concorrentes tentarão adquirir a tecnologia em até 4 semanas."
            ],
            uncertain_info=[
                "A fundadora pode trazer patentes adicionais em segredo (Confiança: 70%)."
            ],
            options=[
                SituationOption(
                    id="opt_buyout_controlling",
                    label="Aquisição Integral: Comprar 80% da Startup ($15M)",
                    description="Injeta $15M em caixa da startup e incorpora o laboratório e patentes à sua divisão.",
                    min_cash=15_000_000,
                    risk_pct=10,
                    effects=SituationOptionEffects(cost=15_000_000, tech_bonus=12, margin_delta=0.03, board_approval_delta=5),
                    narrative_outcome="A equipe da Aetheria Synapse Labs foi incorporada ao seu conglomerado. Suas patentes aceleraram sua liderança em P&D."
                ),
                SituationOption(
                    id="opt_angel_investment",
                    label="Aporte Minoritário de Apoio: Investir $5M (20%)",
                    description="Garante participação nos lucros futuros e direitos de preferência sem assumir custos operacionais.",
                    min_cash=5_000_000,
                    risk_pct=25,
                    effects=SituationOptionEffects(cost=5_000_000, tech_bonus=5, board_approval_delta=2),
                    narrative_outcome="Seu aporte minoritário garantiu royalties e transferência de tecnologia sem onerar o fluxo de caixa."
                ),
                SituationOption(
                    id="opt_pass_startup",
                    label="Declinar Oportunidade (Não Investir)",
                    description="Preserva reservas de caixa. A startup buscará capital com seus rivais de mercado.",
                    risk_pct=60,
                    effects=SituationOptionEffects(),
                    narrative_outcome="Você declinou a proposta. A Dra. Elena Rostova buscou capital com outros investidores."
                )
            ]
        )
        w.active_situations[sit_id] = sit
        w.pending_situation = sit
        return

    # 2. Executive Dispute
    if (turn == 8 or (turn % 52 == 24 and prng.chance(0.35))) and not is_type_active("Disputa Executiva") and rival_ids:
        cfo_name = "Marcus Vance-Sterling"
        sit_id = f"sit_exec_dispute_{turn}"
        sit = Situation(
            id=sit_id,
            type="Disputa Executiva",
            title=f"Disputa Interna: O Diretor Financeiro {cfo_name} Exige Maior Poder",
            category="Corporativo",
            stage=1,
            max_stages=2,
            created_week=turn,
            deadline_weeks=4,
            actors=[
                SituationActor(person_name=cfo_name, role_title="Diretor Financeiro (CFO)", stance="Ambicioso / Conspiratório"),
                SituationActor(person_id=player.id, person_name=player.full_name, role_title="Fundador & CEO", stance="Liderança")
            ],
            context=f"Seu CFO, {cfo_name}, articulou apoio reservado com conselheiros independentes e exige a criação de uma vice-presidência executiva com assento no Conselho e bônus de ações.",
            known_info=[
                "Marcus possui forte rede com fundos de investimento institucionais.",
                "Caso seja demitido com desdém, ele buscará ingressar imediatamente em uma concorrente rival."
            ],
            uncertain_info=[
                "Há rumores de que um concorrente já ofereceu o cargo de CEO a ele caso rompa com você."
            ],
            options=[
                SituationOption(
                    id="opt_appease_cfo",
                    label="Acomodar Demandas: Conceder Bônus e Ações ($5M)",
                    description="Atende parcialmente os pleitos, preservando a estabilidade e apoio dos investidores.",
                    min_cash=5_000_000,
                    risk_pct=15,
                    effects=SituationOptionEffects(cost=5_000_000, board_approval_delta=8, target_trust_delta=20),
                    narrative_outcome=f"{cfo_name} agradeceu a confiança e consolidou as relações institucionais com os bancos parceiros."
                ),
                SituationOption(
                    id="opt_dismiss_cfo",
                    label="Demitir Sumariamente por Insubordinação ($8M Rescisão)",
                    description="Expulsa o executivo imediatamente para demonstrar controle absoluto, mas cria um inimigo declarado.",
                    min_cash=8_000_000,
                    risk_pct=40,
                    effects=SituationOptionEffects(cost=8_000_000, board_approval_delta=-10, target_rivalry_delta=50),
                    narrative_outcome=f"{cfo_name} foi escoltado para fora da sede. Ele jurou usar seu conhecimento do negócio contra você."
                ),
                SituationOption(
                    id="opt_investigate_cfo",
                    label="Contraespionagem: Auditar Comunicações & Neutralizar Influência",
                    description="Usa o departamento de inteligência para coletar dossiês comprometedores sobre ele.",
                    min_counter_intel=50,
                    risk_pct=20,
                    effects=SituationOptionEffects(board_approval_delta=5, counter_intel_gain=5, target_trust_delta=-15),
                    narrative_outcome="Seus agentes levantaram irregularidades financeiras de Marcus. Enquadrado a portas fechadas, o CFO recuou de suas exigências."
                )
            ]
        )
        w.active_situations[sit_id] = sit
        w.pending_situation = sit
        return

    # 3. Regulatory Antitrust Investigation
    if (player_corp.valuation > 100_000_000 or player_corp.gov_access < 45) and turn % 36 == 12 and not is_type_active("Inquérito Regulatório"):
        sit_id = f"sit_antitrust_{turn}"
        sit = Situation(
            id=sit_id,
            type="Inquérito Regulatório",
            title="Inquérito Regulatório: Autoridade Concorrencial Abre Investigação",
            category="Político",
            stage=1,
            max_stages=2,
            created_week=turn,
            deadline_weeks=6,
            actors=[
                SituationActor(person_name="Autoridade Concorrencial", role_title="Regulador Estatal", stance="Fiscalizador"),
                SituationActor(corp_id=player_corp.id, corp_name=player_corp.name, role_title="Investigado", stance="Defesa")
            ],
            context="Reguladores estatais abriram procedimento formal para investigar suposta prática predatória e concentração excessiva de mercado em suas filiais.",
            known_info=[
                "Abertura de inquérito formal pode resultar em multas pesadas se não administrado.",
                "Apoio político em alta ou forte atuação de lobbying pode arquivar o processo."
            ],
            uncertain_info=[
                "Suspeita-se que um grupo concorrente financiou dossiês para induzir o Ministério a agir."
            ],
            options=[
                SituationOption(
                    id="opt_hire_lobbyists",
                    label="Mobilizar Assessoria Jurídica de Elite & Lobbying ($12M)",
                    description="Contrata bancas de advocacia de ponta e dialoga com relatores parlamentares para arquivar o caso.",
                    min_cash=12_000_000,
                    risk_pct=15,
                    effects=SituationOptionEffects(cost=12_000_000, gov_access_delta=10, public_trust_delta=5),
                    narrative_outcome="O trabalho técnico e político desmontou as acusações. A comissão julgadora arquivou o processo."
                ),
                SituationOption(
                    id="opt_settle_fine",
                    label="Celebrar Termo de Ajustamento de Conduta (TAC) ($6M)",
                    description="Aceita pagar compromisso pecuniário menor e compromete-se a publicar relatórios de compliance.",
                    min_cash=6_000_000,
                    risk_pct=5,
                    effects=SituationOptionEffects(cost=6_000_000, margin_delta=-0.01, public_trust_delta=10),
                    narrative_outcome="O acordo foi homologado. A empresa encerrou a investigação rapidamente sem escândalos maiores."
                ),
                SituationOption(
                    id="opt_defy_probe",
                    label="Contestar Judicialmente e Atacar Reguladores na Imprensa",
                    description="Recusa qualquer concessão e trava batalha de relações públicas contra o abuso burocrático.",
                    risk_pct=45,
                    risk_consequence="Risco de multa judicial e perda de acesso a licitações públicas.",
                    effects=SituationOptionEffects(gov_access_delta=-15, public_trust_delta=-5),
                    narrative_outcome="A ofensiva midiática gerou polarização intensa. Os reguladores intensificaram a fiscalização."
                )
            ]
        )
        w.active_situations[sit_id] = sit
        w.pending_situation = sit
        return


def process_active_situations(w: World, cal: GameDate, prng: PRNG) -> None:
    """Advances turn counters on ongoing situations and resolves expired ones."""
    for sit_id, sit in list(w.active_situations.items()):
        if sit.is_resolved:
            w.resolved_situations.append(sit)
            del w.active_situations[sit_id]
            continue

        expired = sit.progress_advances()
        if expired and not sit.selected_option_id:
            sit.is_resolved = True
            sit.resolution_summary = "O prazo da situação expirou sem decisão deliberada, resultando em consequências autônomas de mercado."
            w.resolved_situations.append(sit)
            del w.active_situations[sit_id]

            w.add_news(
                date_str=cal.formatted(),
                category="Situações",
                headline=f"Conclusão de Situação Crítica: {sit.title}",
                body=sit.resolution_summary,
                publisher="Gazeta Estratégica",
                week=cal.week,
                year=cal.year
            )


def apply_situation_option_effects(w: World, opt: SituationOption, sit: Situation, cal: GameDate, prng: PRNG) -> None:
    """Applies systemic consequences of a chosen option."""
    eff = opt.effects
    player = w.get_player()
    player_corp = w.get_player_corp()

    # Cash cost & gain
    if eff.cost > 0:
        if player_corp and player_corp.cash >= eff.cost:
            player_corp.cash -= eff.cost
        elif player and player.wealth >= eff.cost:
            player.wealth -= eff.cost

    if eff.cash_gain > 0 and player:
        player.wealth += eff.cash_gain

    if player_corp:
        if eff.tech_bonus > 0:
            player_corp.tech_rating = min(100, player_corp.tech_rating + eff.tech_bonus)
            for div in player_corp.divisions:
                div.tech_advantage = min(100.0, div.tech_advantage + eff.tech_bonus)
        if eff.gov_access_delta != 0:
            player_corp.gov_access = max(0, min(100, player_corp.gov_access + eff.gov_access_delta))
        if eff.public_trust_delta != 0:
            player_corp.public_trust = max(0, min(100, player_corp.public_trust + eff.public_trust_delta))
        if eff.board_approval_delta != 0:
            for bm in player_corp.board:
                if not bm.is_player:
                    bm.approval = max(0, min(100, bm.approval + eff.board_approval_delta))
        if eff.counter_intel_gain > 0:
            player_corp.counter_intel_rating = min(100, player_corp.counter_intel_rating + eff.counter_intel_gain)

    # Acquire division
    if eff.acquire_division_id and player_corp:
        for c in w.corporations.values():
            for i, d in enumerate(list(c.divisions)):
                if d.id == eff.acquire_division_id:
                    c.divisions.pop(i)
                    d.corp_id = player_corp.id
                    player_corp.divisions.append(d)
                    break

    sit.is_resolved = True
    sit.selected_option_id = opt.id
    sit.resolution_summary = opt.narrative_outcome

    w.add_news(
        date_str=cal.formatted(),
        category="Situações",
        headline=f"Resolução: {sit.title}",
        body=opt.narrative_outcome,
        publisher="Gazeta Estratégica",
        week=cal.week,
        year=cal.year
    )
    if player_corp:
        w.add_chronicle(
            year=cal.year,
            week=cal.week,
            date_str=cal.formatted(),
            title=f"Decisão Estratégica: {sit.title}",
            description=opt.narrative_outcome,
            category="Corporativo"
        )


def check_procedural_corporate_crises(w: World, cal: GameDate, prng: PRNG) -> None:
    """Periodically triggers corporate crises based on balance sheet distress."""
    player_corp = w.get_player_corp()
    if not player_corp:
        return

    turn = cal.total_weeks
    if player_corp.cash < 500_000 and player_corp.total_debt > player_corp.valuation and turn % 24 == 0:
        w.add_strategic_alert("Crítico", "Alerta de Liquidez: Caixa corporativo em nível crítico frente ao endividamento.", cal.week)

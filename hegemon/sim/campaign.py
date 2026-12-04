"""Campaign objectives evaluation, Hegemon power tier progression, and player guidance alerts."""
from hegemon.core.calendar import GameDate
from hegemon.domain.world import World


def evaluate_campaign(w: World, cal: GameDate, advance_streaks: bool = True) -> None:
    """Evaluates campaign scenario objectives and victory conditions."""
    if not w.campaign or w.campaign.is_won or w.campaign.is_lost:
        return

    player = w.get_player()
    player_corp = w.get_player_corp()
    player_fam = w.get_player_family()

    if player_corp and player_corp.is_bankrupt:
        w.campaign.is_lost = True
        w.campaign.win_loss_reason = "Sua corporação principal declarou falência definitiva."
        return

    all_completed = len(w.campaign.objectives) > 0
    for obj in w.campaign.objectives:
        if obj.is_completed:
            continue

        metric = obj.target_metric.lower()
        current_val = 0.0

        if metric == "valuation" and player_corp:
            current_val = float(player_corp.valuation)
        elif metric == "revenue" and player_corp:
            current_val = float(player_corp.weekly_revenue * 52)
        elif metric == "tech_rating" and player_corp:
            current_val = float(player_corp.tech_rating)
        elif metric == "personal_wealth" and player:
            current_val = float(w.get_net_worth(player.id))
        elif metric == "dynasty_prestige" and player_fam:
            current_val = float(player_fam.prestige)
        elif metric == "survived_weeks":
            current_val = float(cal.total_weeks)

        obj.current_value = current_val
        if current_val >= obj.target_value:
            obj.is_completed = True
            w.add_chronicle(
                year=cal.year,
                week=cal.week,
                date_str=cal.formatted(),
                title=f"Objetivo Concluído: {obj.title}",
                description=obj.description,
                category="Campanha"
            )
            w.add_news(
                date_str=cal.formatted(),
                category="Campanha",
                headline=f"Marco Histórico: {obj.title}",
                body=f"O grupo empresarial cumpriu o objetivo estratégico: {obj.description}",
                publisher="Hegemon Strategic Review",
                week=cal.week,
                year=cal.year
            )
        else:
            all_completed = False

    if all_completed and not w.campaign.is_won:
        w.campaign.is_won = True
        w.campaign.win_loss_reason = f"Todos os mandatos estratégicos do cenário '{w.campaign.title}' foram concluídos com sucesso!"
        w.add_chronicle(
            year=cal.year,
            week=cal.week,
            date_str=cal.formatted(),
            title="Vitória de Campanha Consolidada",
            description=w.campaign.win_loss_reason,
            category="Campanha"
        )


def process_hegemon_progression(w: World, cal: GameDate) -> None:
    """Calculates multidimensional power score and advances dynastic Hegemon Tier (1 to 5)."""
    player = w.get_player()
    player_corp = w.get_player_corp()
    player_fam = w.get_player_family()
    if not player or not player_corp or not player_fam:
        return

    hs = w.hegemon_status

    # 1. Financial Score (0 - 100)
    net_worth = w.get_net_worth(player.id)
    hs.financial_score = min(100, int(net_worth / 1_000_000_000 * 10))

    # 2. Market Power Score (0 - 100)
    top_share = 0.0
    for m in w.markets.values():
        share = m.market_shares.get(player_corp.id, 0.0)
        if share > top_share:
            top_share = share
    hs.market_power_score = min(100, int(top_share * 1.5))

    # 3. Political Clout (0 - 100)
    hs.political_clout = player_corp.gov_access

    # 4. Intelligence Power (0 - 100)
    hs.intel_power_score = player_corp.counter_intel_rating

    # 5. Dynastic Score (0 - 100)
    hs.dynastic_score = player_fam.prestige

    # Overall Power Score
    hs.power_score = (hs.financial_score * 30 + hs.market_power_score * 25 + hs.political_clout * 20 + hs.intel_power_score * 10 + hs.dynastic_score * 15) // 100

    # Tier Calculation
    if hs.power_score >= 85:
        hs.current_tier = 5
        hs.tier_title = "Hegemon Global Soberano"
    elif hs.power_score >= 65:
        hs.current_tier = 4
        hs.tier_title = "Titã Megacorporativo"
    elif hs.power_score >= 45:
        hs.current_tier = 3
        hs.tier_title = "Magnata Industrial"
    elif hs.power_score >= 25:
        hs.current_tier = 2
        hs.tier_title = "Empresário Consolidado"
    else:
        hs.current_tier = 1
        hs.tier_title = "Operador de Venture"


def tick_player_guidance(w: World, cal: GameDate) -> None:
    """Evaluates user alerts and threshold violations."""
    player_corp = w.get_player_corp()
    if not player_corp:
        return

    for rule in w.alert_rules:
        if not rule.enabled:
            continue
        if rule.metric == "cash" and rule.below is not None:
            if player_corp.cash < rule.below and cal.total_weeks - rule.last_triggered_week >= 8:
                rule.last_triggered_week = cal.total_weeks
                w.add_strategic_alert("Crítico", f"Alerta de Caixa: Reservas em ${player_corp.cash:,} abaixo do limite de segurança.", cal.week)
        elif rule.metric == "leverage" and rule.above is not None:
            if player_corp.valuation > 0:
                lev = float(player_corp.total_debt) / float(player_corp.valuation)
                if lev > rule.above and cal.total_weeks - rule.last_triggered_week >= 12:
                    rule.last_triggered_week = cal.total_weeks
                    w.add_strategic_alert("Aviso", f"Alerta de Alavancagem: Endividamento em {lev*100:.1f}% do valor de mercado.", cal.week)

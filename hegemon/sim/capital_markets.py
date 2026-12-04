"""Capital markets, limit order book, price discovery, and institutional trading engine."""
import math
from hegemon.core.calendar import GameDate
from hegemon.core.rng import PRNG
from hegemon.domain.models import EquityQuote, EarningsReport, InstitutionalFund, StockOrder, ShortPosition
from hegemon.domain.world import World

MAX_EQUITY_HISTORY_WEEKS = 260


def clamp(val: float, low: float, high: float) -> float:
    return max(low, min(high, val))


def sorted_corp_ids(w: World) -> list[str]:
    return sorted(w.corporations.keys())


def initialize_capital_markets(w: World, cal: GameDate, prng: PRNG) -> None:
    """Seeds finite institutional investors and the initial market quote tape."""
    for corp_id in sorted_corp_ids(w):
        corp = w.corporations[corp_id]
        if not corp:
            continue
        if corp.fundamental_value <= 0:
            corp.fundamental_value = corp.valuation
        if corp.share_price <= 0 and corp.total_shares > 0:
            corp.share_price = float(corp.fundamental_value) / float(corp.total_shares)
        if corp.previous_close <= 0:
            corp.previous_close = corp.share_price
        if corp.volatility <= 0:
            corp.volatility = 0.025 + prng.random() * 0.025
        if corp.market_sentiment <= 0:
            corp.market_sentiment = 45.0 + prng.random() * 10.0
        if corp.expected_quarterly_income == 0:
            corp.expected_quarterly_income = corp.annual_net_income // 4 or corp.weekly_net_income * 13

        if corp.is_publicly_traded and not corp.price_history:
            fundamental_price = corp.share_price
            if corp.total_shares > 0 and corp.fundamental_value > 0:
                fundamental_price = float(corp.fundamental_value) / float(corp.total_shares)
            corp.price_history.append(EquityQuote(
                total_week=cal.total_weeks,
                year=cal.year,
                week_of_year=cal.week,
                open=corp.share_price,
                high=corp.share_price,
                low=corp.share_price,
                close=corp.share_price,
                fundamental_price=fundamental_price,
                volume=0,
                sentiment=corp.market_sentiment
            ))


def tick_capital_markets(w: World, cal: GameDate, prng: PRNG, is_month_end: bool) -> None:
    """Clears resting orders, rebalances institutional funds, and computes weekly equity price moves."""
    initialize_capital_markets(w, cal, prng)
    clear_limit_orders(w, cal)
    process_short_positions(w, cal)
    if is_month_end:
        rebalance_institutional_funds(w, cal, prng)

    for corp_id in sorted_corp_ids(w):
        corp = w.corporations[corp_id]
        if not corp or corp.is_bankrupt or not corp.is_publicly_traded or corp.total_shares <= 0:
            continue

        open_p = max(0.01, corp.share_price)
        fair = float(max(1, corp.fundamental_value)) / float(corp.total_shares)
        gap = clamp((fair - open_p) / open_p, -0.30, 0.30)
        sentiment_pressure = (corp.market_sentiment - 50.0) / 50.0

        macro_pressure = 0.0
        econ = w.economies.get(corp.country_id)
        if econ:
            macro_pressure = econ.gdp_growth_rate - econ.inflation_rate * 0.35 - econ.central_bank_rate * 0.20

        noise = prng.random() * (corp.volatility * 2.0) - corp.volatility
        move = gap * 0.10 + sentiment_pressure * 0.018 + macro_pressure * 0.06 + noise
        move = clamp(move, -0.18, 0.18)

        close_price = max(0.01, open_p * (1.0 + move))
        intraday = abs(prng.random() * corp.volatility * 0.65)
        high = max(open_p, close_price) * (1.0 + intraday)
        low = max(0.01, min(open_p, close_price) * (1.0 - intraday))

        corp.previous_close = open_p
        corp.share_price = close_price
        corp.valuation = int(close_price * corp.total_shares)
        corp.volatility = clamp(corp.volatility * 0.84 + abs(move) * 0.16, 0.008, 0.18)
        corp.market_sentiment = clamp(corp.market_sentiment * 0.96 + 50.0 * 0.04, 0.0, 100.0)

        if corp.weekly_volume <= 0:
            corp.weekly_volume = int(corp.total_shares * (0.001 + prng.random() * 0.011))

        corp.price_history.append(EquityQuote(
            total_week=cal.total_weeks,
            year=cal.year,
            week_of_year=cal.week,
            open=open_p,
            high=high,
            low=low,
            close=close_price,
            fundamental_price=fair,
            volume=corp.weekly_volume,
            sentiment=corp.market_sentiment
        ))
        if len(corp.price_history) > MAX_EQUITY_HISTORY_WEEKS:
            corp.price_history = corp.price_history[-MAX_EQUITY_HISTORY_WEEKS:]
        corp.weekly_volume = 0


def clear_limit_orders(w: World, cal: GameDate) -> None:
    """Fills active resting limit orders crossed by current price."""
    remaining = []
    for order in w.stock_orders:
        if order.status != "Active" or order.expires_week < cal.total_weeks:
            continue
        corp = w.corporations.get(order.corp_id)
        if not corp or corp.is_bankrupt or not corp.is_publicly_traded:
            continue

        if order.side == "buy" and corp.share_price <= order.limit_price:
            cost = int(order.shares * corp.share_price)
            # Transfer shares from float to buyer
            if corp.cap_table.get("Public Float", 0) >= order.shares:
                corp.cap_table["Public Float"] -= order.shares
                corp.cap_table[order.owner_id] = corp.cap_table.get(order.owner_id, 0) + order.shares
                order.status = "Filled"
                corp.weekly_volume += order.shares
            else:
                remaining.append(order)
        elif order.side == "sell" and corp.share_price >= order.limit_price:
            if corp.cap_table.get(order.owner_id, 0) >= order.shares:
                corp.cap_table[order.owner_id] -= order.shares
                corp.cap_table["Public Float"] = corp.cap_table.get("Public Float", 0) + order.shares
                order.status = "Filled"
                corp.weekly_volume += order.shares
            else:
                remaining.append(order)
        else:
            remaining.append(order)
    w.stock_orders = remaining


def process_short_positions(w: World, cal: GameDate) -> None:
    """Processes margin collateral and borrow fees on short positions."""
    remaining = []
    for pos in w.short_positions:
        target = w.corporations.get(pos.corp_id)
        if not target or target.is_bankrupt:
            continue
        weekly_fee = int(pos.shares * target.share_price * pos.borrow_fee_pct / 52.0)
        liability = int(pos.shares * target.share_price)
        margin_call = (liability + weekly_fee) > pos.collateral

        if not margin_call:
            pos.collateral -= weekly_fee
            remaining.append(pos)
        else:
            # Margin called
            target.short_interest_shares = max(0, target.short_interest_shares - pos.shares)
            target.weekly_volume += pos.shares
            target.market_sentiment = clamp(target.market_sentiment + 4.0, 0.0, 100.0)
            if pos.owner_id in (w.player_person_id, w.player_corp_id):
                w.add_news(
                    date_str=cal.formatted(),
                    category="Bolsa de Valores",
                    headline=f"Chamada de Margem Força Recompra em {target.ticker}",
                    body="A corretora liquidou compulsoriamente a posição vendida após insuficiência de garantias.",
                    publisher="Clearing House Bulletin",
                    week=cal.week,
                    year=cal.year
                )
    w.short_positions = remaining


def publish_quarterly_results(w: World, cal: GameDate, prng: PRNG) -> None:
    """Publishes quarterly earnings surprises and updates market expectations."""
    year = cal.year
    quarter = ((cal.week - 1) // 13) + 1

    for corp_id in sorted_corp_ids(w):
        corp = w.corporations[corp_id]
        if not corp or corp.is_bankrupt:
            continue

        actual = corp.quarter_net_income
        expected = corp.expected_quarterly_income or actual
        denom = max(abs(float(expected)), 1_000_000.0)
        surprise = clamp(float(actual - expected) / denom, -1.5, 1.5)
        market_move = clamp(surprise * 0.16, -0.22, 0.22)
        guidance_growth = prng.random() * 0.20 - 0.08
        guidance = int(actual * (1.0 + guidance_growth)) if actual > 0 else expected

        corp.earnings_history.insert(0, EarningsReport(
            year=year,
            quarter=quarter,
            revenue=corp.quarter_revenue,
            net_income=actual,
            expected_income=expected,
            surprise_pct=surprise * 100.0,
            post_market_move=market_move * 100.0,
            management_guidance=guidance
        ))
        if len(corp.earnings_history) > 24:
            corp.earnings_history = corp.earnings_history[:24]

        corp.expected_quarterly_income = guidance
        corp.market_sentiment = clamp(corp.market_sentiment + surprise * 24.0, 0.0, 100.0)


def rebalance_institutional_funds(w: World, cal: GameDate, prng: PRNG) -> None:
    """Autonomous institutional investors rebalance their holdings based on strategy."""
    for fund_id in sorted(w.institutional_funds.keys()):
        fund = w.institutional_funds[fund_id]
        if not fund or fund.cash <= 0:
            continue

        for corp_id in sorted_corp_ids(w):
            corp = w.corporations[corp_id]
            if not corp or not corp.is_publicly_traded or corp.is_bankrupt:
                continue

            current_shares = fund.holdings.get(corp_id, 0)
            target_allocation = 0
            if fund.strategy == "Crescimento & Tecnologia" and corp.tech_rating > 70:
                target_allocation = int(corp.total_shares * 0.05)
            elif fund.strategy == "Valor & Dividendos" and corp.dividend_payout_pct > 0.10:
                target_allocation = int(corp.total_shares * 0.05)
            elif fund.strategy == "Ativismo & Governança" and corp.public_trust < 50:
                target_allocation = int(corp.total_shares * 0.06)

            if target_allocation > current_shares and fund.cash > 10_000_000:
                shares_to_buy = min(target_allocation - current_shares, int(fund.cash // (corp.share_price + 0.01)))
                if shares_to_buy > 0 and corp.cap_table.get("Public Float", 0) >= shares_to_buy:
                    cost = int(shares_to_buy * corp.share_price)
                    corp.cap_table["Public Float"] -= shares_to_buy
                    corp.cap_table[fund_id] = corp.cap_table.get(fund_id, 0) + shares_to_buy
                    fund.holdings[corp_id] = fund.holdings.get(corp_id, 0) + shares_to_buy
                    fund.cash -= cost
                    corp.weekly_volume += shares_to_buy

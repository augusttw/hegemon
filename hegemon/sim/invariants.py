"""Validation of simulation invariants and mathematical consistency."""
import math
from hegemon.domain.world import World


class InvariantViolation(Exception):
    """Raised when a fundamental invariant of the simulation is broken."""
    pass


def validate_invariants(w: World) -> None:
    """Enforces strict mathematical, logical, and entity sanity checks."""

    # 1. Validate People
    for p_id, p in w.people.items():
        if p.age < 0:
            raise InvariantViolation(f"Person {p.full_name} has negative age: {p.age}")

        if not p.is_alive:
            for corp in w.corporations.values():
                if corp.ceo_id == p.id or corp.cfo_id == p.id or corp.coo_id == p.id or corp.cto_id == p.id:
                    raise InvariantViolation(f"Deceased person {p.full_name} still holds an executive seat at {corp.name}")
                for director in corp.board:
                    if director.person_id == p.id or director.representing_id == p.id:
                        raise InvariantViolation(f"Deceased person {p.full_name} is still on the board of {corp.name}")
                for division in corp.divisions:
                    if division.manager_person_id == p.id:
                        raise InvariantViolation(f"Deceased person {p.full_name} still manages {division.name}")

            for parliament in w.parliaments.values():
                if parliament.prime_minister_person_id == p.id:
                    raise InvariantViolation(f"Deceased person {p.full_name} is still prime minister")
                for party in parliament.parties:
                    if party.leader_person_id == p.id:
                        raise InvariantViolation(f"Deceased person {p.full_name} still leads a political party")

        if p.contract is not None:
            if p.contract.annual_salary < 0 or p.contract.remaining_weeks < 0 or p.contract.morale < 0 or p.contract.morale > 100:
                raise InvariantViolation(f"Invalid employment contract for {p.full_name}")
            if p.contract.corp_id and p.contract.corp_id not in w.corporations:
                raise InvariantViolation(f"Executive {p.full_name} references missing employer {p.contract.corp_id}")

    # 2. Validate Corporations
    for c_id, c in w.corporations.items():
        if math.isnan(c.share_price) or math.isinf(c.share_price):
            raise InvariantViolation(f"Corp {c.name} has NaN/Inf share price")
        if c.valuation < 0:
            raise InvariantViolation(f"Corp {c.name} has negative valuation: {c.valuation}")
        if c.total_shares < 0:
            raise InvariantViolation(f"Corp {c.name} has negative total shares")
        if c.fundamental_value < 0 or math.isnan(c.volatility) or math.isinf(c.volatility) or c.volatility < 0:
            raise InvariantViolation(f"Corp {c.name} has invalid capital-market fundamentals")
        if math.isnan(c.market_sentiment) or c.market_sentiment < 0 or c.market_sentiment > 100:
            raise InvariantViolation(f"Corp {c.name} has invalid market sentiment {c.market_sentiment}")
        if c.short_interest_shares < 0 or c.short_interest_shares > c.total_shares:
            raise InvariantViolation(f"Corp {c.name} has invalid short interest {c.short_interest_shares}")

        for quote in c.price_history:
            if quote.close < 0.01 or math.isnan(quote.close) or math.isinf(quote.close) or quote.volume < 0:
                raise InvariantViolation(f"Corp {c.name} has invalid equity quote in price history")

        # Cap table check
        total_cap_shares = sum(c.cap_table.values())
        if c.total_shares > 0 and total_cap_shares != c.total_shares:
            raise InvariantViolation(f"Corp {c.name} cap table sum ({total_cap_shares}) != total shares ({c.total_shares})")

    # 3. Validate Institutional Portfolios & Exchange
    for fund_id, fund in w.institutional_funds.items():
        if fund.cash < 0:
            raise InvariantViolation(f"Institutional fund {fund_id} has negative cash")
        for corp_id, shares in fund.holdings.items():
            corp = w.corporations.get(corp_id)
            if not corp or shares < 0:
                raise InvariantViolation(f"Fund {fund_id} holding mismatch in {corp_id}")

    for order in w.stock_orders:
        if order.shares <= 0 or order.limit_price < 0.01 or order.corp_id not in w.corporations:
            raise InvariantViolation(f"Invalid stock order {order.id}")

    # 4. Validate Markets
    for m_key, m in w.markets.items():
        if m.annual_market_size < 0:
            raise InvariantViolation(f"Market {m_key} has negative annual size")
        if math.isnan(m.growth_rate) or math.isinf(m.growth_rate):
            raise InvariantViolation(f"Market {m_key} has NaN/Inf growth rate")

        if m.market_shares:
            sum_shares = 0.0
            for corp_id, share in m.market_shares.items():
                if math.isnan(share) or math.isinf(share):
                    raise InvariantViolation(f"Market {m_key} has NaN share for {corp_id}")
                if share < 0:
                    raise InvariantViolation(f"Market {m_key} has negative share for {corp_id}: {share}")
                sum_shares += share
            if abs(sum_shares - 100.0) > 1.5:
                raise InvariantViolation(f"Market {m_key} shares sum to {sum_shares:.2f}% (expected 100%)")

    # 5. Validate Economies
    for e_id, econ in w.economies.items():
        if math.isnan(econ.inflation_rate) or math.isinf(econ.inflation_rate):
            raise InvariantViolation(f"Economy {e_id} has NaN/Inf inflation")
        if math.isnan(econ.central_bank_rate) or math.isinf(econ.central_bank_rate):
            raise InvariantViolation(f"Economy {e_id} has NaN/Inf central bank rate")
        if econ.gdp < 0:
            raise InvariantViolation(f"Economy {e_id} has negative GDP: {econ.gdp}")

    # 6. Validate Public Procurement
    for tender in w.gov_tenders:
        if tender.annual_budget < 0 or math.isnan(tender.winning_score) or math.isinf(tender.winning_score):
            raise InvariantViolation(f"Invalid tender economics for {tender.id}")
        if tender.player_bid is not None:
            if tender.player_bid.corp_id not in w.corporations:
                raise InvariantViolation(f"Tender {tender.id} bid references missing corporation {tender.player_bid.corp_id}")
            if tender.player_bid.annual_price < 0 or tender.player_bid.preparation_spend < 0:
                raise InvariantViolation(f"Invalid player bid economics for tender {tender.id}")
        if tender.winner_corp_id and tender.winner_corp_id not in w.corporations:
            raise InvariantViolation(f"Tender {tender.id} winner {tender.winner_corp_id} does not exist")

    for contract in w.gov_contracts:
        if contract.annual_value < 0 or contract.remaining_years < 0:
            raise InvariantViolation(f"Invalid government contract economics for {contract.id}")
        if contract.winner_corp_id and contract.winner_corp_id not in w.corporations:
            raise InvariantViolation(f"Government contract {contract.id} winner {contract.winner_corp_id} does not exist")

    # 7. Validate Media Houses & Public Salience
    for mh_id, mh in w.media_houses.items():
        if mh.valuation < 0 or mh.cash < 0 or mh.reach < 0 or mh.reach > 100 or mh.credibility < 0 or mh.credibility > 100:
            raise InvariantViolation(f"Invalid media house {mh_id}")
        if mh.owner_corp_id and mh.owner_corp_id not in w.corporations:
            raise InvariantViolation(f"Media house {mh_id} has missing owner corp {mh.owner_corp_id}")

    for country_id, salience in w.issue_salience.items():
        for f in ["living_costs", "job_security", "tech_monopolies", "national_defense", "healthcare", "corruption", "green_transition"]:
            val = getattr(salience, f, 50)
            if val < 0 or val > 100:
                raise InvariantViolation(f"Invalid issue salience {f}={val} in {country_id}")

    # 8. Validate Supply Chains
    for s_id, node in w.supply_chains.items():
        if node.global_supply_index < 0 or node.available_units < -0.001 or math.isnan(node.available_units):
            raise InvariantViolation(f"Invalid supply node {s_id}")

    # 9. Validate Merger Deals
    for m_id, deal in w.merger_deals.items():
        if deal.acquirer_corp_id not in w.corporations or deal.target_corp_id not in w.corporations:
            raise InvariantViolation(f"Merger deal {m_id} references missing corporation")
        if deal.acquirer_corp_id == deal.target_corp_id:
            raise InvariantViolation(f"Merger deal {m_id} has identical acquirer and target")
        if deal.integration_progress < 0 or deal.integration_progress > 100 or math.isnan(deal.integration_progress):
            raise InvariantViolation(f"Invalid merger deal integration progress in {m_id}")

    # 10. Validate Families
    for f_id, fam in w.families.items():
        if fam.estate_taxes_paid < 0:
            raise InvariantViolation(f"Invalid family {f_id} negative estate taxes")
        if fam.holding is not None:
            if fam.holding.chair_person_id not in w.people:
                raise InvariantViolation(f"Holding company chair {fam.holding.chair_person_id} not found in world")
            if fam.holding.governance_cohesion < 0 or fam.holding.governance_cohesion > 100:
                raise InvariantViolation(f"Invalid holding governance cohesion in family {f_id}")

    if w.insider_trading_risk < 0 or w.insider_trading_risk > 100 or w.tutorial.step < 0:
        raise InvariantViolation("Invalid player guidance state")

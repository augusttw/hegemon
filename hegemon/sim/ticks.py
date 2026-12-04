"""Weekly, monthly, quarterly, and annual cadence ticks."""
import math
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import (
    Person, Corporation, Division, BoardMember, AttributeSet, PersonalGoal,
    CompetitorProfile, EquityQuote, EarningsReport
)
from hegemon.domain.world import World


def sorted_corp_ids(w: World) -> list[str]:
    return sorted(w.corporations.keys())


def sorted_people_ids(w: World) -> list[str]:
    return sorted(w.people.keys())


def sorted_market_keys(w: World) -> list[str]:
    return sorted(w.markets.keys())


def sorted_economy_ids(w: World) -> list[str]:
    return sorted(w.economies.keys())


def sorted_parliament_ids(w: World) -> list[str]:
    return sorted(w.parliaments.keys())


def tick_weekly(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Processes 7-day operational updates."""
    corp_ids = sorted_corp_ids(w)

    # 1. Process Active R&D Projects
    for c_id in corp_ids:
        corp = w.corporations[c_id]
        if corp.is_bankrupt:
            continue

        remaining_projects = []
        for proj in corp.active_rd_projects:
            proj.remaining_weeks -= 1
            proj.total_invested += proj.weekly_funding
            if proj.total_weeks > 0:
                proj.progress_pct = float(proj.total_weeks - proj.remaining_weeks) / float(proj.total_weeks) * 100.0

            if proj.remaining_weeks <= 0:
                corp.unlocked_tech_ids.append(proj.tech_id)
                corp.tech_rating = min(100, corp.tech_rating + 5)
                div = corp.find_division_by_sector(proj.sector_id)
                if div is not None:
                    div.tech_advantage = min(100.0, div.tech_advantage + 10.0)
                    div.quality_rating = min(100.0, div.quality_rating + 8.0)

                w.add_news(
                    date_str=cal.formatted(),
                    category="Tecnologia",
                    headline=f"{corp.name} Conclui Pesquisa em {proj.tech_name}",
                    body="Nova propriedade intelectual patenteada, elevando a competitividade setorial.",
                    publisher="Tech Frontier Journal",
                    week=cal.week,
                    year=cal.year
                )
                if corp.id == w.player_corp_id:
                    w.add_chronicle(
                        year=cal.year,
                        week=cal.week,
                        date_str=cal.formatted(),
                        title="Avanço Tecnológico",
                        description=f"Concluída a pesquisa em {proj.tech_name}.",
                        category="Tecnologia"
                    )
            else:
                remaining_projects.append(proj)
        corp.active_rd_projects = remaining_projects

    # 2. Process Covert Intel Operations
    for op in list(w.intel_operations):
        if op.is_completed:
            continue
        op.progress_weeks += 1
        if op.progress_weeks >= op.duration_weeks:
            op.is_completed = True
            success = prng.randint(0, 100) < op.success_rate
            exposed = prng.randint(0, 100) < op.exposure_risk
            t_corp = w.corporations.get(op.target_id)
            target_name = t_corp.name if t_corp else op.target_id

            if success:
                op.result_summary = f"Missão de {op.type} contra {target_name} concluída com sucesso e dados obtidos."
            else:
                op.result_summary = f"Missão contra {target_name} abortada por contramedidas ativas."

            if exposed and op.corp_id == w.player_corp_id:
                w.add_news(
                    date_str=cal.formatted(),
                    category="Inteligência",
                    headline="Infiltração de Espionagem Corporativa Detectada",
                    body="Autoridades de contrainteligência reportam tentativa ilícita de vigilância no setor corporativo.",
                    publisher="Sentinela de Inteligência",
                    week=cal.week,
                    year=cal.year
                )

    # 3. Weekly Revenue & Market Performance Settlement
    m_keys = sorted_market_keys(w)
    for m_key in m_keys:
        m = w.markets[m_key]
        weekly_market_pool = float(m.annual_market_size) / 52.0

        for corp_id, share_pct in sorted(m.market_shares.items()):
            corp = w.corporations.get(corp_id)
            if not corp or corp.is_bankrupt:
                continue
            div = corp.find_division_by_sector(m.sector_id)
            if div is None:
                continue

            utilization = div.capacity_utilization / 100.0
            if utilization <= 0:
                utilization = 1.0

            earned_revenue = int(weekly_market_pool * (share_pct / 100.0) * utilization)
            div.revenue += earned_revenue
            corp.weekly_revenue += earned_revenue

    # 4. Government Procurement Contracts Revenue
    for contract in w.gov_contracts:
        if contract.remaining_years <= 0 or not contract.winner_corp_id:
            continue
        winner = w.corporations.get(contract.winner_corp_id)
        if winner and not winner.is_bankrupt:
            winner.weekly_revenue += contract.annual_value // 52


def tick_monthly(w: World, cal: GameDate, prng: PRNG) -> None:
    """Processes 4-week financial, payroll, and macroeconomic cycles."""
    corp_ids = sorted_corp_ids(w)

    for c_id in corp_ids:
        corp = w.corporations[c_id]
        if corp.is_bankrupt:
            continue

        monthly_opex = 0
        for div in corp.divisions:
            op_cost = int(div.revenue * (1.0 - div.profit_margin))
            payroll = div.employee_count * 1000 * 4
            div.operating_expense = op_cost + payroll
            monthly_opex += div.operating_expense
            div.revenue = 0

        # R&D Funding
        rd_cost = sum(proj.weekly_funding * 4 for proj in corp.active_rd_projects)
        monthly_opex += rd_cost

        # Intelligence Agency Funding
        if corp.id in w.intel_agencies:
            monthly_opex += w.intel_agencies[corp.id].weekly_budget * 4

        # Executive Salaries
        for p_id in sorted_people_ids(w):
            person = w.people[p_id]
            if person.is_alive and person.employer_corp_id == corp.id and person.salary > 0:
                monthly_opex += person.salary // 12

        # Debt Facilities Interest
        monthly_interest = sum(int(debt.principal * (debt.interest_rate / 12.0)) for debt in corp.debt_facilities)

        total_inflow = corp.weekly_revenue
        total_outflow = monthly_opex + monthly_interest
        monthly_net_income = total_inflow - total_outflow

        corp.cash += monthly_net_income
        corp.weekly_opex = monthly_opex // 4
        corp.weekly_net_income = monthly_net_income // 4
        corp.annual_revenue += total_inflow
        corp.annual_net_income += monthly_net_income
        corp.quarter_revenue += total_inflow
        corp.quarter_net_income += monthly_net_income
        corp.weekly_revenue = 0

        if corp.cash < -100_000_000 and corp.total_debt > corp.valuation * 2:
            corp.is_bankrupt = True
            w.add_news(
                date_str=cal.formatted(),
                category="Empresas",
                headline=f"{corp.name} Entra em Recuperação Judicial por Insolvência",
                body="Grave crise de liquidez força o conglomerado a intervenção por credores.",
                publisher="Gazeta Financeira Global",
                week=cal.week,
                year=cal.year
            )

        corp.recalculate_valuation()

    # People Salaries & Wealth
    for p_id in sorted_people_ids(w):
        person = w.people[p_id]
        if not person.is_alive:
            continue
        person.wealth += person.salary // 12

    # Economies Inflation & Macro Cycle
    for e_id in sorted_economy_ids(w):
        econ = w.economies[e_id]
        econ.inflation_rate += prng.random() * 0.002 - 0.001
        econ.inflation_rate = max(0.005, econ.inflation_rate)
        econ.update_central_bank_rate()
        econ.progress_macro_cycle()


def tick_quarterly(w: World, cal: GameDate, prng: PRNG) -> None:
    """Processes 13-week fiscal filings, tax, dividends, and market share rebalancing."""
    corp_ids = sorted_corp_ids(w)

    for c_id in corp_ids:
        corp = w.corporations[c_id]
        if corp.is_bankrupt:
            continue

        tax_rate = 0.25
        country = w.countries.get(corp.country_id)
        if country:
            tax_rate = country.base_tax_rate

        quarterly_profit = corp.quarter_net_income
        if quarterly_profit > 0:
            tax_due = int(quarterly_profit * tax_rate)
            corp.cash -= tax_due

            payout_pct = corp.dividend_payout_pct
            if payout_pct <= 0 and corp.is_publicly_traded:
                payout_pct = 0.15

            if corp.cash > 5_000_000 and payout_pct > 0:
                div_pool = int(quarterly_profit * payout_pct)
                div_pool = min(div_pool, corp.cash // 2)
                corp.cash -= div_pool
                corp.dividends_paid += div_pool

                if corp.total_shares > 0:
                    for shareholder_id, shares in sorted(corp.cap_table.items()):
                        payout = int(div_pool * (shares / corp.total_shares))
                        person = w.people.get(shareholder_id)
                        if person and person.is_alive:
                            person.wealth += payout
                        elif shareholder_id in w.corporations and not w.corporations[shareholder_id].is_bankrupt:
                            w.corporations[shareholder_id].cash += payout
                        elif shareholder_id in w.families:
                            w.families[shareholder_id].trust_fund_cash += payout
                        elif shareholder_id in w.institutional_funds:
                            w.institutional_funds[shareholder_id].cash += payout

        for member in corp.board:
            if quarterly_profit > 0:
                gain = prng.randint(1, 4)
                if member.preference == "Dividendos & Liquidez aos Acionistas" and corp.dividend_payout_pct > 0:
                    gain += 2
                member.approval = min(100, member.approval + gain)
            else:
                member.approval = max(0, member.approval - prng.randint(1, 5))

        corp.earnings_history.insert(0, EarningsReport(
            year=cal.year,
            quarter=((cal.week - 1) // 13) + 1,
            revenue=corp.quarter_revenue,
            net_income=corp.quarter_net_income,
            expected_income=corp.expected_quarterly_income or int(corp.quarter_net_income * 0.95),
            surprise_pct=0.05,
            post_market_move=0.02
        ))
        if len(corp.earnings_history) > 20:
            corp.earnings_history = corp.earnings_history[:20]

        corp.recalculate_valuation()
        corp.quarter_revenue = 0
        corp.quarter_net_income = 0

    # Systemic Multi-Factor Market Shares Recalculation
    for m_key in sorted_market_keys(w):
        m = w.markets[m_key]
        competitors = []
        for corp in w.corporations.values():
            if corp.is_bankrupt:
                continue
            div = corp.find_division_by_sector_and_country(m.sector_id, m.country_id)
            if div is not None:
                price_level = 1.0
                if div.pricing_strategy == "Agressivo (Guerra de Preços)":
                    price_level = 0.75
                elif div.pricing_strategy == "Premium (Alta Margem)":
                    price_level = 1.30
                competitors.append(CompetitorProfile(
                    corp_id=corp.id,
                    price_level=price_level,
                    quality_rating=div.quality_rating,
                    tech_advantage=div.tech_advantage,
                    brand_power=div.brand_power,
                    distribution_reach=div.distribution_reach
                ))
        if competitors:
            m.recalculate_market_shares(competitors)


def tick_annual(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Processes 52-week aging, natural mortality, succession, marriages, births, and elections."""
    # 1. Gov Contracts Remaining Years Decrement
    for contract in w.gov_contracts:
        if contract.remaining_years > 0:
            contract.remaining_years -= 1

    for c_id in sorted_corp_ids(w):
        corp = w.corporations[c_id]
        corp.recalculate_valuation()
        corp.annual_revenue = 0
        corp.annual_net_income = 0

    # 2. Dynastic Births & Spousal Marriage for Protagonist Family
    player = w.get_player()
    fam = w.get_player_family()
    if player and player.is_alive and fam:
        # Marriage Chance
        if not player.spouse_id and 24 <= player.age <= 50 and prng.chance(0.20):
            culture = "Aethelgardian"
            country = w.countries.get(player.country_id)
            if country:
                culture = country.culture
            c_names = content.culture_names.get(culture, {})
            first_names = c_names.get("first_names_female", ["Victoria", "Sophia", "Isabella"])
            surnames = c_names.get("surnames", ["Mercer", "Davenport", "Cross"])
            s_first = prng.choice(first_names) if first_names else "Victoria"
            s_last = prng.choice(surnames) if surnames else "Mercer"

            spouse_id = f"person_spouse_{cal.total_weeks}"
            spouse = Person(
                id=spouse_id,
                first_name=s_first,
                last_name=s_last,
                gender="F",
                birth_year=cal.year - prng.randint(22, 38),
                age=prng.randint(22, 38),
                country_id=player.country_id,
                family_id=fam.id,
                spouse_id=player.id,
                wealth=20_000_000,
                salary=500_000,
                health=95,
                energy=95,
                public_trust=75,
                role="Cônjuge Dinástico",
                employer_corp_id=player.employer_corp_id,
                position_title="Presidente Filantrópica & Cônjuge",
                traits=["Diplomatic", "Charismatic"],
                biography="Parceira dinástica unindo redes influentes de capital."
            )
            w.people[spouse_id] = spouse
            player.spouse_id = spouse_id
            fam.add_member(spouse_id)

            w.add_chronicle(
                year=cal.year,
                week=cal.week,
                date_str=cal.formatted(),
                title="Casamento Dinástico",
                description=f"{player.full_name} contraiu matrimônio com {spouse.full_name} da Casa {s_last}.",
                category="Pessoal"
            )

        # Children Birth Chance
        if player.spouse_id and 22 <= player.age <= 48 and len(player.children_ids) < 4 and prng.chance(0.35):
            culture = "Aethelgardian"
            country = w.countries.get(player.country_id)
            if country:
                culture = country.culture
            c_names = content.culture_names.get(culture, {})
            is_female = prng.chance(0.50)
            if is_female:
                names = c_names.get("first_names_female", ["Victoria", "Elizabeth", "Diana"])
                gender = "F"
            else:
                names = c_names.get("first_names_male", ["Alexander", "William", "Arthur"])
                gender = "M"
            child_first = prng.choice(names) if names else "Alexander"

            child_id = f"person_child_{cal.total_weeks}_{len(player.children_ids)+1}"
            child = Person(
                id=child_id,
                first_name=child_first,
                last_name=fam.surname,
                gender=gender,
                birth_year=cal.year,
                age=0,
                country_id=player.country_id,
                family_id=fam.id,
                father_id=player.id,
                mother_id=player.spouse_id,
                wealth=1_000_000,
                salary=0,
                health=100,
                energy=100,
                public_trust=50,
                role="Herdeiro Dinástico",
                position_title="Herdeiro Dinástico",
                traits=["Prodigy", "Visionary"],
                attributes=AttributeSet(
                    intelligence=prng.randint(75, 98),
                    charisma=prng.randint(70, 95),
                    ambition=prng.randint(80, 98),
                    discipline=prng.randint(75, 95),
                    creativity=prng.randint(75, 95),
                    leadership=prng.randint(75, 95),
                    finance=prng.randint(75, 95),
                    technology=prng.randint(75, 95)
                ),
                biography=f"Filho direto de {player.full_name}, preparado para a liderança do império."
            )
            w.people[child_id] = child
            player.add_child(child_id)
            fam.add_member(child_id)

            if not fam.will.primary_heir_id or fam.will.primary_heir_id == player.id:
                fam.will.primary_heir_id = child_id

            w.add_chronicle(
                year=cal.year,
                week=cal.week,
                date_str=cal.formatted(),
                title="Nascimento de um Herdeiro",
                description=f"Nasceu um novo herdeiro, {child.full_name}, filho de {player.full_name}.",
                category="Pessoal"
            )

    # 3. Dynastic Aging & Natural Mortality
    for p_id in sorted_people_ids(w):
        p = w.people[p_id]
        if not p.is_alive:
            continue
        p.age += 1

        if p.age > 65:
            p.health = max(0, p.health - prng.randint(2, 8))

        mortality_risk = 0.0
        if p.age > 90:
            mortality_risk = 0.80
        elif p.age > 85:
            mortality_risk = 0.50
        elif p.age > 80:
            mortality_risk = 0.30
        elif p.age > 75:
            mortality_risk = 0.15
        elif p.age > 70 or p.health <= 15:
            mortality_risk = 0.08

        if mortality_risk > 0 and prng.chance(mortality_risk):
            p.is_alive = False
            p.death_year = cal.year
            p.death_cause = "Causas naturais"
            vacated_corps = vacate_deceased_offices(w, p)

            w.add_news(
                date_str=cal.formatted(),
                category="Sociedade",
                headline=f"Falecimento de Figura Proeminente: {p.full_name}",
                body=f"{p.full_name} faleceu aos {p.age} anos de idade.",
                publisher="Arquivo Necrológico",
                week=cal.week,
                year=cal.year
            )

            if p.id == w.player_person_id:
                execute_dynastic_succession(w, cal, prng)

            for vacated_corp in vacated_corps:
                if not vacated_corp.ceo_id:
                    appoint_new_ai_ceo(w, vacated_corp, cal, prng, content)

    # 4. Parliamentary Elections
    for p_id in sorted_parliament_ids(w):
        parl = w.parliaments[p_id]
        parl.weeks_until_election -= 52
        if parl.weeks_until_election <= 0:
            parl.weeks_until_election = 208
            total_popularity = 0.0
            for party in parl.parties:
                party.popularity = max(5.0, party.popularity + prng.random() * 12.0 - 6.0)
                total_popularity += party.popularity

            max_seats = 0
            winner_idx = 0
            for i, party in enumerate(parl.parties):
                party.seats = int(round((party.popularity / total_popularity) * parl.total_seats))
                party.in_power = False
                if party.seats > max_seats:
                    max_seats = party.seats
                    winner_idx = i
            parl.parties[winner_idx].in_power = True

            w.add_news(
                date_str=cal.formatted(),
                category="Política",
                headline=f"Resultados das Eleições: {parl.parties[winner_idx].name} Vence",
                body=f"Maioria parlamentar consolidada com {max_seats} cadeiras conquistadas.",
                publisher="Gazeta Nacional",
                week=cal.week,
                year=cal.year
            )

    # 5. Macro GDP Growth
    for e_id in sorted_economy_ids(w):
        econ = w.economies[e_id]
        growth_factor = 1.0 + econ.gdp_growth_rate
        econ.gdp = max(1_000_000_000, int(econ.gdp * growth_factor))


def vacate_deceased_offices(w: World, deceased: Person) -> list[Corporation]:
    """Removes active authority references of deceased individuals."""
    vacated_ceo_seats = []
    for corp_id in sorted_corp_ids(w):
        corp = w.corporations[corp_id]
        if corp.ceo_id == deceased.id:
            corp.ceo_id = ""
            vacated_ceo_seats.append(corp)
        if corp.cfo_id == deceased.id:
            corp.cfo_id = ""
        if corp.coo_id == deceased.id:
            corp.coo_id = ""
        if corp.cto_id == deceased.id:
            corp.cto_id = ""
        corp.board = [d for d in corp.board if d.person_id != deceased.id and d.representing_id != deceased.id]
        for div in corp.divisions:
            if div.manager_person_id == deceased.id:
                div.manager_person_id = ""

    for parliament in w.parliaments.values():
        if parliament.prime_minister_person_id == deceased.id:
            parliament.prime_minister_person_id = ""
        for party in parliament.parties:
            if party.leader_person_id == deceased.id:
                party.leader_person_id = ""

    deceased.contract = None
    deceased.employer_corp_id = ""
    deceased.role = "Falecido"
    deceased.position_title = "Falecido"
    return vacated_ceo_seats


def appoint_new_ai_ceo(w: World, corp: Corporation, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Generates and installs a new CEO when an AI leader passes away."""
    culture = "Aethelgardian"
    country = w.countries.get(corp.country_id)
    if country:
        culture = country.culture
    c_names = content.culture_names.get(culture, {})
    first_names = c_names.get("first_names_male", ["Arthur", "Victor", "Lucian"])
    surnames = c_names.get("surnames", ["Pendleton", "Cross", "Sterling"])
    first = prng.choice(first_names) if first_names else "Arthur"
    last = prng.choice(surnames) if surnames else "Pendleton"

    new_ceo_id = f"person_ceo_{corp.ticker}_{cal.total_weeks}"
    new_ceo = Person(
        id=new_ceo_id,
        first_name=first,
        last_name=last,
        gender="M",
        birth_year=cal.year - prng.randint(42, 58),
        age=prng.randint(42, 58),
        country_id=corp.country_id,
        wealth=int(corp.valuation * 0.02),
        salary=3_000_000,
        health=90,
        energy=92,
        public_trust=corp.public_trust,
        role="Diretor-Presidente (CEO)",
        employer_corp_id=corp.id,
        position_title=f"Diretor-Presidente (CEO) de {corp.name}",
        is_alive=True,
        traits=[corp.personality],
        attributes=AttributeSet(
            intelligence=prng.randint(75, 95),
            charisma=prng.randint(70, 90),
            ambition=prng.randint(80, 95),
            discipline=prng.randint(75, 90),
            leadership=prng.randint(80, 95),
            finance=prng.randint(75, 90),
            administration=prng.randint(75, 90),
            technology=corp.tech_rating
        ),
        biography=f"Novo CEO assumindo a liderança de {corp.name}."
    )
    w.people[new_ceo_id] = new_ceo
    corp.ceo_id = new_ceo_id
    if corp.board:
        corp.board[0].person_id = new_ceo_id
        corp.board[0].approval = 85


def execute_dynastic_succession(w: World, cal: GameDate, prng: PRNG) -> None:
    """Transitions empire leadership to the appointed heir or family member."""
    player_fam = w.get_player_family()
    if not player_fam:
        w.game_over = True
        w.game_over_reason = "Seu protagonista faleceu sem uma dinastia familiar estruturada."
        return

    old_player = w.people.get(w.player_person_id)
    successor = None

    if player_fam.will.primary_heir_id and player_fam.will.primary_heir_id != w.player_person_id:
        heir = w.people.get(player_fam.will.primary_heir_id)
        if heir and heir.is_alive and heir.age >= 18:
            successor = heir

    if successor is None:
        successor = best_dynastic_successor(w, player_fam.member_ids, w.player_person_id, adults_only=True)

    regency = False
    if successor is None:
        successor = best_dynastic_successor(w, player_fam.member_ids, w.player_person_id, adults_only=False)
        regency = successor is not None and successor.age < 18

    if successor is None:
        w.game_over = True
        w.game_over_reason = "A Casa foi extinta: nenhum membro vivo permaneceu para assumir a sucessão."
        return

    corp = w.get_player_corp()
    corp_name = corp.name if corp else "o conglomerado familiar"
    if corp:
        successor.employer_corp_id = corp.id

    w.player_person_id = successor.id
    if regency:
        successor.role = "Herdeiro sob Regência"
        successor.position_title = f"Herdeiro sob Regência da Casa {player_fam.surname}"
    else:
        successor.role = "CEO"
        successor.position_title = f"Herdeiro Dinástico & CEO de {corp_name}"

    player_fam.head_person_id = successor.id
    player_fam.generations_count += 1
    w.game_over = False
    w.game_over_reason = ""

    # Will asset distribution
    heir_pct = player_fam.will.heir_share_pct / 100.0 if player_fam.will.heir_share_pct > 1.0 else player_fam.will.heir_share_pct
    trust_pct = player_fam.will.trust_pct / 100.0 if player_fam.will.trust_pct > 1.0 else player_fam.will.trust_pct
    rem_pct = max(0.0, 1.0 - heir_pct - trust_pct)

    if old_player:
        inherited_cash = int(old_player.wealth * heir_pct)
        trust_cash = int(old_player.wealth * trust_pct)
        player_fam.trust_fund_cash += trust_cash
        successor.wealth += inherited_cash

        # Transfer old player shares
        for c in w.corporations.values():
            if not c.cap_table:
                continue
            old_shares = c.cap_table.get(old_player.id, 0)
            if old_shares <= 0:
                continue
            del c.cap_table[old_player.id]

            trust_shares = int(old_shares * trust_pct)
            if trust_shares > 0:
                c.cap_table[player_fam.id] = c.cap_table.get(player_fam.id, 0) + trust_shares

            successor_shares = old_shares - trust_shares
            if successor_shares > 0:
                c.cap_table[successor.id] = c.cap_table.get(successor.id, 0) + successor_shares

            for bm in c.board:
                if bm.person_id == old_player.id:
                    bm.person_id = successor.id
                    bm.shares_owned = c.cap_table.get(successor.id, 0)
                    bm.is_player = (successor.id == w.player_person_id)
                    bm.approval = 90
                    bm.loyalty = 100

    if corp:
        corp.ceo_id = successor.id

    w.add_chronicle(
        year=cal.year,
        week=cal.week,
        date_str=cal.formatted(),
        title="Sucessão Dinástica",
        description=f"{successor.full_name} assumiu a liderança da Casa {player_fam.surname} (Geração {player_fam.generations_count}).",
        category="Pessoal"
    )


def best_dynastic_successor(w: World, member_ids: list[str], excluded_id: str, adults_only: bool = True) -> Person | None:
    candidates = []
    for m_id in member_ids:
        if m_id == excluded_id:
            continue
        person = w.people.get(m_id)
        if not person or not person.is_alive:
            continue
        if adults_only and person.age < 18:
            continue
        candidates.append(person)

    if not candidates:
        return None

    def sort_key(p: Person) -> tuple[bool, int, int, str]:
        is_child = (p.father_id == excluded_id or p.mother_id == excluded_id)
        score = p.attributes.leadership + p.attributes.finance + p.attributes.politics
        return (is_child, score, p.age, p.id)

    candidates.sort(key=sort_key, reverse=True)
    return candidates[0]

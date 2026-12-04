"""Procedural seed-based world generator and scenario bootstrap."""
from typing import Any
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle, get_content
from hegemon.core.rng import PRNG
from hegemon.domain.models import (
    Person, Family, Corporation, Division, Product, Market, Economy, Country, DiplomaticRelation,
    Parliament, PoliticalParty, Law, MediaHouse, IssueSalience, IntelAgency,
    BoardMember, AttributeSet, PersonalGoal, MemoryFact, NemesisProfile, SuccessionWill,
    InstitutionalFund, SupplyChainNode, GovTender, Campaign, CampaignObjective,
    HegemonStatus, AlertRule, TutorialState
)
from hegemon.domain.world import World


def generate_world(
    seed: int = 424242,
    scenario_id: str = "scenario_sandbox",
    player_name: str = "Alistair Vance",
    player_age: int = 28,
    player_gender: str = "M",
    family_surname: str = "Vance",
    corp_name: str = "Apex Inovações",
    country_id: str = "country_aethelgard",
    sector_id: str = "ai",
    content: ContentBundle | None = None,
) -> tuple[World, GameDate, PRNG]:
    """Generates a complete new game world deterministically from a seed."""
    if content is None:
        content = get_content()

    prng = PRNG(seed)
    scenario = content.get_scenario(scenario_id) or {}
    start_year = scenario.get("year", 2030)
    cal = GameDate(year=start_year, week=1, total_weeks=0)

    world = World(seed=seed, scenario_id=scenario_id)

    # 1. Countries, Economies & Issue Salience
    country_ids = []
    for c_data in content.countries:
        c_id = c_data["id"]
        country_ids.append(c_id)
        country = Country(
            id=c_id,
            name=c_data["name"],
            tag=c_data["tag"],
            capital=c_data["capital"],
            population=c_data["population"],
            gdp=c_data["gdp"],
            base_tax_rate=c_data["base_tax_rate"],
            base_interest_rate=c_data["base_interest_rate"],
            inflation=c_data["inflation"],
            unemployment=c_data["unemployment"],
            public_debt_gdp=c_data["public_debt_gdp"],
            culture=c_data["culture"],
            stability=c_data["stability"],
            description=c_data["description"],
            key_sectors=c_data.get("key_sectors", [])
        )
        world.countries[c_id] = country

        world.economies[c_id] = Economy(
            country_id=c_id,
            gdp=c_data["gdp"],
            gdp_growth_rate=0.028 + prng.random() * 0.025 - 0.01,
            inflation_rate=c_data["inflation"],
            central_bank_rate=c_data["base_interest_rate"],
            unemployment_rate=c_data["unemployment"],
            public_debt_to_gdp=c_data["public_debt_gdp"],
            consumer_confidence=float(c_data["stability"]),
            macro_cycle="Expansão"
        )

        world.issue_salience[c_id] = IssueSalience(
            country_id=c_id,
            living_costs=prng.randint(45, 75),
            job_security=prng.randint(40, 70),
            tech_monopolies=prng.randint(35, 70),
            national_defense=prng.randint(40, 75),
            healthcare=prng.randint(45, 75),
            corruption=prng.randint(30, 65),
            green_transition=prng.randint(40, 70)
        )

    # 2. Bilateral Diplomacy
    for i in range(len(country_ids)):
        for j in range(i + 1, len(country_ids)):
            cA, cB = country_ids[i], country_ids[j]
            score = prng.randint(15, 80)
            key = f"{min(cA, cB)}_{max(cA, cB)}"
            world.diplomacy[key] = DiplomaticRelation(
                country_a_id=cA,
                country_b_id=cB,
                relation_score=score,
                trade_tariff_pct=0.05,
                has_free_trade=score > 60,
                has_sanctions=score < 25
            )

    # 3. Parliaments, Parties & Prime Ministers
    for c_id in country_ids:
        c_data = next((c for c in content.countries if c["id"] == c_id), {})
        tag = c_data.get("tag", "NAT")
        pm_id = f"person_pm_{tag}"
        pm = Person(
            id=pm_id,
            first_name="Arthur" if tag != "SRF" else "Kaelen",
            last_name="Sterling" if tag != "SRF" else "Vance",
            gender="M",
            birth_year=start_year - 52,
            age=52,
            country_id=c_id,
            wealth=15_000_000,
            salary=650_000,
            health=90,
            energy=88,
            public_trust=72,
            role="Primeiro-Ministro",
            employer_corp_id="",
            position_title=f"Primeiro-Ministro de {c_data.get('name', 'Nação')}",
            traits=["Diplomatic", "Charismatic"],
            attributes=AttributeSet(
                intelligence=85, charisma=88, politics=92, negotiation=84, leadership=86, administration=82, network=90, finance=75
            ),
            biography=f"Chefe de governo de {c_data.get('name', '')}, liderando as diretrizes econômicas nacionais.",
            goal=PersonalGoal(type="Consolidar Poder Político")
        )
        world.people[pm_id] = pm

        parties = [
            PoliticalParty(
                id=f"party_{tag}_lib",
                country_id=c_id,
                name="Aliança de Livre Iniciativa",
                ideology="Liberal de Livre Mercado",
                popularity=32.0,
                seats=64,
                leader_person_id=pm_id,
                corporate_affinity=85.0,
                in_power=True
            ),
            PoliticalParty(
                id=f"party_{tag}_soc",
                country_id=c_id,
                name="Coalizão Social Trabalhista",
                ideology="Social Progressista",
                popularity=28.0,
                seats=56,
                corporate_affinity=40.0,
                in_power=False
            ),
            PoliticalParty(
                id=f"party_{tag}_tech",
                country_id=c_id,
                name="Movimento Centro Tecnocrático",
                ideology="Centro Tecnocrático",
                popularity=24.0,
                seats=48,
                corporate_affinity=75.0,
                in_power=False
            ),
            PoliticalParty(
                id=f"party_{tag}_nat",
                country_id=c_id,
                name="Frente Soberana Nacional",
                ideology="Nacionalista",
                popularity=16.0,
                seats=32,
                corporate_affinity=60.0,
                in_power=False
            )
        ]

        bills = [Law.model_validate(l) for l in content.laws]
        world.parliaments[c_id] = Parliament(
            id=f"parl_{c_id}",
            country_id=c_id,
            total_seats=200,
            prime_minister_person_id=pm_id,
            weeks_until_election=prng.randint(24, 156),
            parties=parties,
            active_bills=bills[:2],
            enacted_laws=bills[2:4]
        )

        # Media Houses
        m_id = f"media_{c_id}"
        world.media_houses[m_id] = MediaHouse(
            id=m_id,
            name=f"Gazeta de {c_data.get('name', 'Nação')}",
            country_id=c_id,
            reach=prng.randint(60, 85),
            audience_reach=prng.randint(60, 85),
            credibility=prng.randint(65, 85),
            bias="Neutro",
            valuation=500_000_000,
            cash=15_000_000,
            weekly_cash_flow=prng.randint(400_000, 800_000)
        )

    # 4. Markets (Country x Sector)
    for c_id in country_ids:
        country_obj = world.countries[c_id]
        for s_data in content.sectors:
            s_id = s_data["id"]
            m_key = f"{c_id}:{s_id}"
            base_size = int(country_obj.gdp * s_data.get("base_margin", 0.20) * 0.12)
            base_size = max(10_000_000, base_size)

            world.markets[m_key] = Market(
                country_id=c_id,
                sector_id=s_id,
                annual_market_size=base_size,
                growth_rate=s_data.get("base_growth", 0.05) + prng.random() * 0.04 - 0.02,
                competition_intensity=0.50,
                regulatory_barrier=s_data.get("regulatory_risk", 0.30),
                tax_rate=country_obj.base_tax_rate,
                labor_cost_index=1.0,
                market_shares={}
            )

    # 5. Supply Chain Nodes
    for s_data in content.sectors:
        s_id = s_data["id"]
        world.supply_chains[s_id] = SupplyChainNode(
            sector_id=s_id,
            name=s_data.get("name", s_id.upper()),
            global_supply_index=1.0,
            spot_price_per_unit=100.0,
            available_units=50000.0,
            controlling_country_id="country_aethelgard",
            chokepoint_active=False
        )

    # 6. Institutional Funds
    world.institutional_funds["fund_vanguard"] = InstitutionalFund(
        id="fund_vanguard",
        name="Vanguard Global Asset Management",
        country_id="country_seraphis",
        strategy="Valor & Dividendos",
        cash=500_000_000,
        risk_tolerance=0.40,
        activism=30
    )
    world.institutional_funds["fund_blackrock"] = InstitutionalFund(
        id="fund_blackrock",
        name="Blackstone Sovereign Partners",
        country_id="country_aethelgard",
        strategy="Crescimento & Tecnologia",
        cash=750_000_000,
        risk_tolerance=0.70,
        activism=60
    )
    world.institutional_funds["fund_elliott"] = InstitutionalFund(
        id="fund_elliott",
        name="Elliott Activist Capital",
        country_id="country_vandoria",
        strategy="Ativismo & Governança",
        cash=300_000_000,
        risk_tolerance=0.85,
        activism=90
    )
    world.institutional_funds["fund_oryx_sovereign"] = InstitutionalFund(
        id="fund_oryx_sovereign",
        name="Oryx Sovereign Wealth Fund",
        country_id="country_oryx",
        strategy="Soberano & Estratégico",
        cash=1_200_000_000,
        risk_tolerance=0.50,
        activism=40
    )

    # 7. AI Megacorporations & Executives
    for c_def in content.starting_corps:
        corp_id = c_def["id"]
        c_country = c_def.get("country_id", "country_aethelgard")
        ticker = c_def.get("ticker", corp_id[:4].upper())
        val = c_def.get("valuation", 40_000_000_000)
        total_shares = 10_000_000
        share_price = float(val) / total_shares

        # CEO Person
        ceo_id = f"person_ceo_{ticker}"
        first_names = ["Marcus", "Elena", "Dmitri", "Victoria", "Tariq", "Lars", "Lucian", "Valeria", "Stanislav", "Celeste"]
        last_names = ["Sterling", "Blackwood", "Volkov", "Cross", "Al-Mansoor", "Lindqvist", "Laurent", "Davenport", "Morozov", "Belrose"]
        ceo_fn = prng.choice(first_names)
        ceo_ln = prng.choice(last_names)

        ceo = Person(
            id=ceo_id,
            first_name=ceo_fn,
            last_name=ceo_ln,
            gender="M",
            birth_year=start_year - prng.randint(48, 62),
            age=prng.randint(48, 62),
            country_id=c_country,
            wealth=int(val * 0.03),
            salary=3_000_000,
            health=prng.randint(75, 95),
            energy=prng.randint(75, 95),
            public_trust=c_def.get("public_trust", 65),
            role="Diretor-Presidente (CEO)",
            employer_corp_id=corp_id,
            position_title=f"CEO de {c_def['name']}",
            traits=[c_def.get("personality", "Technocrat")],
            attributes=AttributeSet(
                intelligence=prng.randint(75, 95),
                charisma=prng.randint(70, 90),
                ambition=prng.randint(80, 95),
                discipline=prng.randint(75, 90),
                leadership=prng.randint(80, 95),
                finance=prng.randint(75, 90),
                negotiation=prng.randint(70, 90),
                politics=prng.randint(65, 85)
            ),
            biography=f"Líder executivo no comando de {c_def['name']}.",
            goal=PersonalGoal(type="Expandir Conglomerado", target_id=corp_id, target_name=c_def["name"])
        )
        world.people[ceo_id] = ceo

        # Corporation
        vanguard_shares = int(total_shares * 0.30)
        blackrock_shares = int(total_shares * 0.35)
        ceo_shares = int(total_shares * 0.15)
        public_shares = total_shares - (vanguard_shares + blackrock_shares + ceo_shares)
        corp = Corporation(
            id=corp_id,
            name=c_def["name"],
            ticker=ticker,
            country_id=c_country,
            ceo_id=ceo_id,
            is_publicly_traded=True,
            valuation=val,
            share_price=share_price,
            fundamental_value=val,
            previous_close=share_price,
            total_shares=total_shares,
            cap_table={
                "fund_vanguard": vanguard_shares,
                "fund_blackrock": blackrock_shares,
                ceo_id: ceo_shares,
                "Public Float": public_shares
            },
            cash=c_def.get("cash", 4_000_000_000),
            total_debt=c_def.get("debt", 6_000_000_000),
            weekly_revenue=c_def.get("revenue", 12_000_000_000) // 52,
            weekly_opex=int((c_def.get("revenue", 12_000_000_000) // 52) * (1.0 - c_def.get("profit_margin", 0.20))),
            weekly_net_income=int((c_def.get("revenue", 12_000_000_000) // 52) * c_def.get("profit_margin", 0.20)),
            public_trust=c_def.get("public_trust", 65),
            gov_access=c_def.get("gov_access", 70),
            brand_rating=c_def.get("brand_rating", 65),
            tech_rating=c_def.get("tech_rating", 75),
            security_rating=65,
            counter_intel_rating=65,
            credit_rating="AA" if val > 80_000_000_000 else "A",
            personality=c_def.get("personality", "Technocrat"),
            description=c_def.get("description", ""),
            board=[
                BoardMember(
                    person_id=ceo_id,
                    seat_title="Diretor-Presidente (CEO)",
                    shares_owned=int(total_shares * 0.15),
                    loyalty=50,
                    approval=75,
                    is_player=False,
                    preference="Crescimento & M&A Agressivo"
                )
            ]
        )

        # Update institutional funds holdings
        world.institutional_funds["fund_vanguard"].holdings[corp_id] = int(total_shares * 0.30)
        world.institutional_funds["fund_blackrock"].holdings[corp_id] = int(total_shares * 0.35)

        # Divisions for rival
        primary_sectors = c_def.get("primary_sectors", ["ai"])
        for s_id in primary_sectors:
            div_id = f"div_{corp_id}_{s_id}"
            div_rev = corp.weekly_revenue // len(primary_sectors)
            div = Division(
                id=div_id,
                corp_id=corp_id,
                name=f"Divisão de {s_id.upper()} - {corp.name}",
                country_id=c_country,
                sector_id=s_id,
                revenue=div_rev,
                operating_expense=int(div_rev * (1.0 - c_def.get("profit_margin", 0.20))),
                profit_margin=c_def.get("profit_margin", 0.20),
                quality_rating=float(corp.tech_rating),
                tech_advantage=float(corp.tech_rating),
                brand_power=float(corp.brand_rating),
                distribution_reach=70.0,
                employee_count=c_def.get("employees", 15000) // len(primary_sectors),
                manager_person_id=ceo_id,
                pricing_strategy="Competitivo (Equilibrado)",
                products=[
                    Product(
                        id=f"prod_{corp_id}_{s_id}_v1",
                        division_id=div_id,
                        name=f"Plataforma Enterprise {ticker}",
                        category="Série Principal",
                        quality=float(corp.tech_rating),
                        unit_cost=100.0,
                        unit_price=150.0,
                        innovation=float(corp.tech_rating),
                        reputation=float(corp.brand_rating)
                    )
                ]
            )
            corp.divisions.append(div)

            # Assign market share
            m_key = f"{c_country}:{s_id}"
            if m_key in world.markets:
                world.markets[m_key].market_shares[corp_id] = 100.0 / len(primary_sectors)

        world.corporations[corp_id] = corp

    # 8. Protagonist Character & Dynasty
    p_names = player_name.strip().split(maxsplit=1)
    p_fn = p_names[0] if p_names else "Alistair"
    p_ln = p_names[1] if len(p_names) > 1 else family_surname

    player_id = "player_protagonist"
    fam_id = "player_family"
    player_corp_id = "player_corp"

    player = Person(
        id=player_id,
        first_name=p_fn,
        last_name=p_ln,
        gender=player_gender,
        birth_year=start_year - player_age,
        age=player_age,
        country_id=country_id,
        family_id=fam_id,
        wealth=scenario.get("starting_cash", 5_000_000),
        salary=scenario.get("starting_salary", 500_000),
        health=95,
        energy=95,
        public_trust=70,
        role="Presidente do Conselho & Fundador",
        employer_corp_id=player_corp_id,
        position_title="Presidente do Conselho & Fundador",
        traits=["Visionary", "Ambitious"] if scenario_id == "scenario_sandbox" else ["Prodigy"],
        attributes=AttributeSet(
            intelligence=prng.randint(75, 90),
            charisma=prng.randint(75, 88),
            ambition=prng.randint(85, 98),
            leadership=prng.randint(75, 90),
            finance=prng.randint(75, 90),
            negotiation=prng.randint(75, 88),
            technology=prng.randint(78, 92)
        ),
        biography=f"Fundador da dinastia {p_ln} e arquiteto da {corp_name}."
    )
    world.people[player_id] = player

    family = Family(
        id=fam_id,
        surname=p_ln,
        origin_country_id=country_id,
        head_person_id=player_id,
        prestige=65,
        trust_fund_cash=1_500_000,
        member_ids=[player_id],
        founding_year=start_year,
        generations_count=1,
        will=SuccessionWill(primary_heir_id="", trust_pct=25.0, heir_share_pct=75.0)
    )
    world.families[fam_id] = family

    # 9. Protagonist Corporation
    p_val = scenario.get("initial_corp_valuation", 25_000_000)
    p_shares = 1_000_000
    p_share_price = float(p_val) / p_shares
    p_ownership_pct = scenario.get("starting_ownership_pct", 80) / 100.0
    p_ticker = "APEX" if "Apex" in corp_name else corp_name[:4].upper()

    # Initial CFO
    cfo_id = "person_cfo_initial"
    cfo = Person(
        id=cfo_id,
        first_name="Helena",
        last_name="Mercer",
        gender="F",
        birth_year=start_year - 36,
        age=36,
        country_id=country_id,
        wealth=650_000,
        salary=350_000,
        health=92,
        energy=90,
        public_trust=68,
        role="Diretora Financeira (CFO)",
        employer_corp_id=player_corp_id,
        position_title="Chief Financial Officer",
        traits=["Conservative", "Loyal"],
        attributes=AttributeSet(finance=88, administration=82, negotiation=75),
        goal=PersonalGoal(type="Acumular Fortuna Pessoal")
    )
    world.people[cfo_id] = cfo

    p_player_shares = int(p_shares * p_ownership_pct)
    p_blackrock_shares = p_shares - p_player_shares
    p_corp = Corporation(
        id=player_corp_id,
        name=corp_name,
        ticker=p_ticker,
        country_id=country_id,
        ceo_id=player_id,
        cfo_id=cfo_id,
        is_publicly_traded=(scenario_id in ["scenario_fallen_dynasty", "scenario_hostile_world"]),
        valuation=p_val,
        share_price=p_share_price,
        fundamental_value=p_val,
        previous_close=p_share_price,
        total_shares=p_shares,
        cap_table={
            player_id: p_player_shares,
            "fund_blackrock": p_blackrock_shares
        },
        cash=scenario.get("starting_cash", 5_000_000),
        total_debt=scenario.get("starting_debt", 0),
        weekly_revenue=scenario.get("starting_weekly_revenue", 250_000),
        weekly_opex=int(scenario.get("starting_weekly_revenue", 250_000) * 0.75),
        weekly_net_income=int(scenario.get("starting_weekly_revenue", 250_000) * 0.25),
        public_trust=68,
        gov_access=scenario.get("starting_gov_access", 55),
        brand_rating=scenario.get("starting_brand_rating", 55),
        tech_rating=scenario.get("starting_tech_rating", 75),
        security_rating=65,
        counter_intel_rating=60,
        credit_rating="A",
        personality="Visionary",
        unlocked_tech_ids=scenario.get("starting_unlocked_tech_ids", []),
        board=[
            BoardMember(
                person_id=player_id,
                seat_title="Presidente do Conselho & Fundador",
                shares_owned=int(p_shares * p_ownership_pct),
                loyalty=100,
                approval=100,
                is_player=True,
                preference="Crescimento & M&A Agressivo"
            ),
            BoardMember(
                person_id=cfo_id,
                seat_title="Diretora Financeira (CFO)",
                shares_owned=0,
                loyalty=85,
                approval=85,
                is_player=False,
                preference="Conservadorismo & Desalavancagem"
            )
        ]
    )

    # Initial Division for player
    p_div = Division(
        id=f"div_{player_corp_id}_{sector_id}",
        corp_id=player_corp_id,
        name=f"Divisão de {sector_id.upper()} de Alta Performance",
        country_id=country_id,
        sector_id=sector_id,
        revenue=p_corp.weekly_revenue,
        operating_expense=p_corp.weekly_opex,
        profit_margin=0.25,
        quality_rating=float(p_corp.tech_rating),
        tech_advantage=float(p_corp.tech_rating),
        brand_power=float(p_corp.brand_rating),
        distribution_reach=55.0,
        employee_count=p_corp.calculate_total_employees() or 50,
        manager_person_id=player_id,
        pricing_strategy="Competitivo (Equilibrado)",
        products=[
            Product(
                id=f"prod_{player_corp_id}_alpha",
                division_id=f"div_{player_corp_id}_{sector_id}",
                name="Série Alfa Core",
                category="Produto Principal",
                quality=float(p_corp.tech_rating),
                unit_cost=80.0,
                unit_price=120.0,
                innovation=75.0,
                reputation=60.0
            )
        ]
    )
    p_corp.divisions.append(p_div)
    world.corporations[player_corp_id] = p_corp

    world.player_person_id = player_id
    world.player_family_id = fam_id
    world.player_corp_id = player_corp_id

    # 10. Systemic Multi-Factor Market Shares Settlement for All Markets
    from hegemon.domain.models import CompetitorProfile
    for m_key, m in world.markets.items():
        competitors = []
        for corp in world.corporations.values():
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
        else:
            m.market_shares = {}

    # 11. Arch-Rival Nemesis
    rival_candidates = [cid for cid in world.corporations if cid != player_corp_id]
    if rival_candidates:
        nemesis_corp_id = rival_candidates[0]
        n_corp = world.corporations[nemesis_corp_id]
        n_ceo = world.people.get(n_corp.ceo_id)
        world.nemesis = NemesisProfile(
            arch_rival_corp_id=n_corp.id,
            arch_rival_corp_name=n_corp.name,
            ceo_person_id=n_ceo.id if n_ceo else "",
            ceo_name=n_ceo.full_name if n_ceo else "CEO Rival",
            rivalry_score=55,
            hostility_level="Adversário Comercial",
            scheme_progress_weeks=0,
            scheme_total_weeks=16,
            active_scheme_title="Guerra de Preços e Aquisição de Fornecedores",
            active_scheme_desc=f"{n_corp.name} planeja lançar uma ofensiva comercial agressiva para capturar clientes-chave."
        )

    # 12. Public Procurement Tenders
    world.gov_tenders = [
        GovTender(
            id="tender_defense_ai_01",
            title="Sistemas Autônomos de Defesa Aeroespacial",
            sector_id="defense",
            country_id="country_aethelgard",
            annual_budget=150_000_000,
            annual_value=150_000_000,
            duration_years=3,
            required_tech_rating=70,
            status="Aberta",
            deadline_weeks=6
        ),
        GovTender(
            id="tender_grid_infra_01",
            title="Modernização da Rede Quântica de Energia",
            sector_id="energy",
            country_id="country_seraphis",
            annual_budget=200_000_000,
            annual_value=200_000_000,
            duration_years=4,
            required_tech_rating=65,
            status="Aberta",
            deadline_weeks=8
        )
    ]

    # 13. Campaign Objectives
    objectives = []
    for obj_data in scenario.get("objectives", []):
        objectives.append(CampaignObjective(
            id=obj_data.get("id", "obj_1"),
            title=obj_data.get("title", "Objetivo Estratégico"),
            description=obj_data.get("description", ""),
            target_metric=obj_data.get("target_metric", "valuation"),
            target_value=float(obj_data.get("target_value", 100_000_000_000))
        ))
    world.campaign = Campaign(
        scenario_id=scenario_id,
        title=scenario.get("title", "Sandbox"),
        difficulty=scenario.get("difficulty", "Normal"),
        starting_debt=scenario.get("starting_debt", 0),
        objectives=objectives
    )

    # 14. Strategic Early Warnings & Alert Rules
    world.alert_rules = [
        AlertRule(id="rule_cash", label="Caixa Baixo (< $2M)", metric="cash", below=2_000_000.0, severity="Crítico"),
        AlertRule(id="rule_leverage", label="Alavancagem Alta (> 60%)", metric="leverage", above=0.60, severity="Aviso"),
        AlertRule(id="rule_market_share", label="Queda de Market Share (< 10%)", metric="market_share", below=10.0, severity="Aviso")
    ]
    world.tutorial = TutorialState(enabled=True, step=0, completed=False)
    world.hegemon_status = HegemonStatus()

    # 15. Initial Chronicle & News Archive
    world.add_chronicle(
        year=start_year,
        week=1,
        date_str=cal.formatted(),
        title="Fundação da Dinastia",
        description=f"{player.full_name} estabelece formalmente a Casa {family.surname} e assume a liderança da {p_corp.name}.",
        category="Dinastia"
    )

    world.add_news(
        week=1,
        year=start_year,
        date_str=cal.formatted(),
        category="Negócios",
        headline=f"{p_corp.name} Inicia Operações Estratégicas em {world.countries[country_id].name}",
        body=f"Sob a liderança de {player.full_name}, o novo empreendimento corporativo mira expansão acelerada no setor de {sector_id.upper()}.",
        publisher="Global Financial Herald"
    )

    return world, cal, prng

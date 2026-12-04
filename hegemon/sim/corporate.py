"""Corporate solvency, executive talent market, M&A deals, and hostile takeovers."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import Person, AttributeSet, PersonalGoal, MergerDeal, HostileTenderOffer
from hegemon.domain.world import World


def initialize_executive_market(w: World, cal: GameDate, content: ContentBundle, prng: PRNG) -> None:
    """Populates candidate pool of available executive talent."""
    if len(w.executive_market) >= 6:
        return

    first_names = ["Gustav", "Adriana", "Leon", "Katarina", "Soren", "Clara", "Julian", "Amira"]
    last_names = ["Vane", "Kowalski", "Dumont", "Althaus", "Moreau", "Huxley", "Bisset", "Vargas"]

    while len(w.executive_market) < 6:
        cand_id = f"person_exec_cand_{cal.total_weeks}_{len(w.executive_market)+1}"
        fn = prng.choice(first_names)
        ln = prng.choice(last_names)
        cand = Person(
            id=cand_id,
            first_name=fn,
            last_name=ln,
            gender="M" if prng.chance(0.5) else "F",
            birth_year=cal.year - prng.randint(35, 55),
            age=prng.randint(35, 55),
            country_id="country_aethelgard",
            wealth=prng.randint(500_000, 5_000_000),
            salary=prng.randint(300_000, 900_000),
            health=prng.randint(80, 98),
            energy=prng.randint(80, 98),
            public_trust=prng.randint(55, 80),
            role="Executivo Disponível",
            position_title="Diretor Executivo Sênior",
            is_alive=True,
            traits=[prng.choice(["Visionary", "Technocrat", "Aggressive", "Conservative", "Diplomatic"])],
            attributes=AttributeSet(
                intelligence=prng.randint(70, 92),
                finance=prng.randint(70, 92),
                administration=prng.randint(70, 90),
                leadership=prng.randint(70, 90),
                negotiation=prng.randint(70, 90),
                technology=prng.randint(65, 90)
            ),
            biography=f"Executivo experiente com sólida trajetória corporativa internacional.",
            goal=PersonalGoal(type="Assumir Diretoria de Megacorporação")
        )
        w.people[cand_id] = cand
        w.executive_market.append(cand_id)


def tick_executive_market(w: World, cal: GameDate, content: ContentBundle, prng: PRNG, is_month_end: bool) -> None:
    """Refreshes executive market talent and autonomous hiring."""
    initialize_executive_market(w, cal, content, prng)


def tick_merger_deals(w: World, cal: GameDate, prng: PRNG) -> None:
    """Advances multi-week M&A transaction stages and integration."""
    for deal_id, deal in list(w.merger_deals.items()):
        if deal.stage in ("Concluída", "Fracassada"):
            continue

        deal.stage_weeks_remaining -= 1
        if deal.stage_weeks_remaining <= 0:
            if deal.stage == "Due Diligence":
                deal.stage = "Financiamento"
                deal.stage_weeks_remaining = 4
            elif deal.stage == "Financiamento":
                deal.stage = "Análise Antitruste"
                deal.stage_weeks_remaining = 4
            elif deal.stage == "Análise Antitruste":
                if deal.antitrust_risk > 75 and prng.chance(0.40):
                    deal.stage = "Fracassada"
                    deal.failure_reason = "Veto da autoridade concorrencial antitruste."
                else:
                    deal.stage = "Aprovação Acionária"
                    deal.stage_weeks_remaining = 4
            elif deal.stage == "Aprovação Acionária":
                deal.stage = "Integração Pós-Fusão"
                deal.stage_weeks_remaining = 24
                # Execute corporate ownership transfer
                acquirer = w.corporations.get(deal.acquirer_corp_id)
                target = w.corporations.get(deal.target_corp_id)
                if acquirer and target:
                    target.parent_corp_id = acquirer.id
            elif deal.stage == "Integração Pós-Fusão":
                deal.integration_progress = min(100.0, deal.integration_progress + 100.0 / 24.0)
                if deal.integration_progress >= 100.0:
                    deal.stage = "Concluída"
                    deal.realized_synergy_annual = deal.target_synergy_annual


def simulate_corporate_solvency_and_recovery(w: World, cal: GameDate, prng: PRNG) -> None:
    """Monitors distress, restructuring, and insolvency emergence."""
    for corp in w.corporations.values():
        if corp.is_bankrupt:
            continue
        if corp.cash < 0 and corp.total_debt > corp.valuation:
            corp.insolvency_weeks += 1
            if corp.insolvency_weeks >= 12:
                corp.under_judicial_recovery = True
        else:
            corp.insolvency_weeks = max(0, corp.insolvency_weeks - 1)

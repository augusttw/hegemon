"""Dynastic management, heir mentoring, family branches, and holding vehicle cohesion."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import Family, HoldingCompany, FamilyBranch
from hegemon.domain.world import World


def process_dynasty_rpg(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Processes heir mentoring progress, dynastic scandals, and marriage offers."""
    fam = w.get_player_family()
    if not fam:
        return

    # 1. Heir Mentoring Curriculum
    for heir_id, training in list(w.heir_trainings.items()):
        heir = w.people.get(heir_id)
        if not heir or not heir.is_alive:
            del w.heir_trainings[heir_id]
            continue

        training.progress_weeks += 1
        if training.progress_weeks >= training.total_weeks:
            attr = training.focus_attribute.lower()
            current_val = getattr(heir.attributes, attr, 50)
            setattr(heir.attributes, attr, min(100, current_val + 8))
            del w.heir_trainings[heir_id]
            w.add_chronicle(
                year=cal.year,
                week=cal.week,
                date_str=cal.formatted(),
                title="Conclusão de Mentoria do Herdeiro",
                description=f"{heir.full_name} concluiu o currículo de capacitação em {training.focus_attribute}.",
                category="Pessoal"
            )

    # 2. Dynasty Scandals
    for scandal in list(w.active_scandals):
        scandal.weeks_remaining -= 1
        if scandal.weeks_remaining <= 0:
            w.active_scandals.remove(scandal)


def tick_dynastic_ownership(w: World, cal: GameDate, prng: PRNG, is_year_end: bool) -> None:
    """Updates holding company governance and family trust returns."""
    for fam in w.families.values():
        if fam.holding is not None:
            # Rebalance holding governance cohesion
            fam.holding.governance_cohesion = max(20, min(100, fam.holding.governance_cohesion + prng.randint(-2, 3)))
        for branch in fam.branches:
            branch.loyalty = max(10, min(100, branch.loyalty + prng.randint(-1, 2)))

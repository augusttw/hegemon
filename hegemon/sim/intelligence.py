"""Intelligence agency operations, tactical covert heists, and rumor verification."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.models import Rumor
from hegemon.domain.world import World


def process_rumors_and_intel(w: World, cal: GameDate, prng: PRNG) -> None:
    """Updates rumor investigation progress and generates new rumors."""
    for rumor in list(w.rumors):
        if rumor.status == "Em Investigação":
            rumor.investigation_progress += 25
            if rumor.investigation_progress >= 100:
                rumor.status = "Confirmado" if rumor.true_fact else "Desmentido"
        rumor.expires_weeks -= 1
        if rumor.expires_weeks <= 0:
            w.rumors.remove(rumor)

    # Periodic new rumor generation
    if len(w.rumors) < 5 and prng.chance(0.25):
        rival_corps = [c for c in w.corporations.values() if c.id != w.player_corp_id and not c.is_bankrupt]
        if rival_corps:
            target = prng.choice(rival_corps)
            r_id = f"rumor_{cal.total_weeks}_{len(w.rumors)+1}"
            categories = ["Corporativo", "Político", "Tech", "Bancário"]
            cat = prng.choice(categories)
            w.rumors.append(Rumor(
                id=r_id,
                category=cat,
                headline=f"Auditoria Interna Aponta Desvios em {target.name}",
                details=f"Fontes anônimas relatam investigações reservadas sobre balanços de {target.name}.",
                confidence_pct=prng.randint(30, 85),
                true_fact=prng.chance(0.60),
                target_entity_id=target.id,
                target_name=target.name,
                week_generated=cal.total_weeks,
                expires_weeks=12
            ))


def process_covert_tactical_ops(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Processes covert tactical heists and industrial counter-intelligence."""
    pass

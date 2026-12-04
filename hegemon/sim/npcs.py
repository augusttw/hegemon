"""Autonomous NPC decision engine, personal ambitions, and career actions."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.world import World


def process_npc_goals_and_initiatives(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Updates NPC personal life goals and autonomous actions."""
    for p in w.people.values():
        if not p.is_alive or p.id == w.player_person_id:
            continue

        if p.goal and not p.goal.is_completed:
            p.goal.progress_pct = min(100.0, p.goal.progress_pct + 1.5)
            if p.goal.progress_pct >= 100.0:
                p.goal.is_completed = True

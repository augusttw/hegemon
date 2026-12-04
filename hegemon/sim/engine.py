"""Top-level simulation step coordinator and invariant validation."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle, get_content
from hegemon.core.rng import PRNG
from hegemon.domain.world import World
from hegemon.sim.ai import process_ai_megacorps
from hegemon.sim.campaign import evaluate_campaign, process_hegemon_progression, tick_player_guidance
from hegemon.sim.capital_markets import tick_capital_markets
from hegemon.sim.corporate import tick_executive_market, tick_merger_deals, simulate_corporate_solvency_and_recovery
from hegemon.sim.dynasty import process_dynasty_rpg, tick_dynastic_ownership
from hegemon.sim.intelligence import process_rumors_and_intel, process_covert_tactical_ops
from hegemon.sim.invariants import validate_invariants
from hegemon.sim.market_warfare import tick_supply_chains, process_market_warfare
from hegemon.sim.media import tick_media_and_public_agenda
from hegemon.sim.meetings import generate_meeting, conclude_meeting
from hegemon.sim.npcs import process_npc_goals_and_initiatives
from hegemon.sim.procurement import process_government_procurement
from hegemon.sim.rivalry import process_nemesis_and_rivalries
from hegemon.sim.situations import check_and_generate_situations, check_procedural_corporate_crises, process_active_situations
from hegemon.sim.ticks import tick_weekly, tick_monthly, tick_quarterly, tick_annual


def step(w: World, cal: GameDate, prng: PRNG, content: ContentBundle | None = None) -> None:
    """Advances the entire world simulation by 1 week (1 turn)."""
    if content is None:
        content = get_content()

    # 1. Weekly sub-systems
    tick_weekly(w, cal, prng, content)
    tick_supply_chains(w, cal, prng, content)
    check_and_generate_situations(w, cal, prng, content)
    check_procedural_corporate_crises(w, cal, prng)
    process_active_situations(w, cal, prng)
    process_rumors_and_intel(w, cal, prng)
    process_npc_goals_and_initiatives(w, cal, prng, content)
    process_nemesis_and_rivalries(w, cal, prng, content)
    process_market_warfare(w, cal, prng)
    process_dynasty_rpg(w, cal, prng, content)
    process_covert_tactical_ops(w, cal, prng, content)
    process_hegemon_progression(w, cal)
    simulate_corporate_solvency_and_recovery(w, cal, prng)

    # 2. Calendar advancement
    is_month_end, is_quarter_end, is_year_end = cal.advance()

    # 3. Monthly sub-systems
    if is_month_end:
        tick_monthly(w, cal, prng)
        process_ai_megacorps(w, cal, prng, content)

    # 4. Quarterly sub-systems
    if is_quarter_end:
        tick_quarterly(w, cal, prng)

    # 5. Annual sub-systems
    if is_year_end:
        tick_annual(w, cal, prng, content)

    # 6. Capital markets & Executive landscape
    tick_capital_markets(w, cal, prng, is_month_end)
    tick_media_and_public_agenda(w, cal, prng, is_month_end)
    tick_executive_market(w, cal, content, prng, is_month_end)
    tick_merger_deals(w, cal, prng)
    tick_dynastic_ownership(w, cal, prng, is_year_end)

    # 7. Government Procurement
    process_government_procurement(w, cal, prng, content)

    # 8. Campaign mandates & Player guidance
    evaluate_campaign(w, cal, advance_streaks=True)
    tick_player_guidance(w, cal)

    # 9. Enforce Invariant Sanity
    validate_invariants(w)

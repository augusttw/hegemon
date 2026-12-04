"""Media landscape, public narrative campaigns, and issue salience tracking."""
from hegemon.core.calendar import GameDate
from hegemon.core.rng import PRNG
from hegemon.domain.world import World


def tick_media_and_public_agenda(w: World, cal: GameDate, prng: PRNG, is_month_end: bool) -> None:
    """Processes active media narrative campaigns and public issue salience shifts."""
    for campaign in list(w.media_campaigns):
        campaign.remaining_weeks -= 1
        if campaign.remaining_weeks <= 0:
            w.media_campaigns.remove(campaign)
            corp = w.corporations.get(campaign.corp_id)
            if corp:
                corp.public_trust = min(100, corp.public_trust + 4)
                corp.brand_rating = min(100, corp.brand_rating + 5)

    if is_month_end:
        for salience in w.issue_salience.values():
            salience.living_costs = max(10, min(95, salience.living_costs + prng.randint(-2, 3)))
            salience.tech_monopolies = max(10, min(95, salience.tech_monopolies + prng.randint(-2, 3)))
            salience.green_transition = max(10, min(95, salience.green_transition + prng.randint(-2, 3)))

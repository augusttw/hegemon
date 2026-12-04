"""Supply chain dynamics, resource bottlenecks, and price warfare."""
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle
from hegemon.core.rng import PRNG
from hegemon.domain.world import World


def initialize_supply_chains(w: World, content: ContentBundle, prng: PRNG) -> None:
    """Ensures all global strategic sectors have an active supply node."""
    if not content or not content.sectors:
        return
    for s_data in content.sectors:
        s_id = s_data["id"]
        if s_id not in w.supply_chains:
            from hegemon.domain.models import SupplyChainNode
            w.supply_chains[s_id] = SupplyChainNode(
                sector_id=s_id,
                name=s_data.get("name", s_id.upper()),
                global_supply_index=1.0,
                spot_price_per_unit=100.0,
                available_units=50000.0,
                controlling_country_id="country_aethelgard"
            )


def tick_supply_chains(w: World, cal: GameDate, prng: PRNG, content: ContentBundle) -> None:
    """Updates raw material supply indices and division capacity utilization."""
    initialize_supply_chains(w, content, prng)

    for node in w.supply_chains.values():
        jitter = prng.random() * 0.04 - 0.02
        node.global_supply_index = max(0.5, min(1.5, node.global_supply_index + jitter))

    # Calculate capacity utilization for divisions
    for corp in w.corporations.values():
        if corp.is_bankrupt:
            continue
        for div in corp.divisions:
            node = w.supply_chains.get(div.sector_id)
            if node:
                div.capacity_utilization = max(40.0, min(100.0, node.global_supply_index * 100.0))


def process_market_warfare(w: World, cal: GameDate, prng: PRNG) -> None:
    """Monitors aggressive pricing strategies and escalates competitive price wars."""
    for m in w.markets.values():
        predatory_corps = []
        for corp in w.corporations.values():
            if corp.is_bankrupt:
                continue
            div = corp.find_division_by_sector_and_country(m.sector_id, m.country_id)
            if div and div.pricing_strategy == "Agressivo (Guerra de Preços)":
                predatory_corps.append(corp)

        if len(predatory_corps) >= 2:
            m.competition_intensity = min(1.0, m.competition_intensity + 0.05)

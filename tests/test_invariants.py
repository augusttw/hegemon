"""Unit tests for simulation invariants and conservation laws."""
import pytest
from hegemon.sim.generator import generate_world
from hegemon.sim.invariants import validate_invariants


def test_initial_world_invariants():
    world, cal, prng = generate_world(seed=424242)
    validate_invariants(world)
    assert world.player_corp_id in world.corporations
    assert world.player_person_id in world.people
    assert world.player_family_id in world.families

    player_corp = world.get_player_corp()
    assert player_corp is not None
    assert sum(player_corp.cap_table.values()) == player_corp.total_shares


def test_market_shares_sum_100():
    world, cal, prng = generate_world(seed=12345)
    for m_key, m in world.markets.items():
        if m.market_shares:
            total_share = sum(m.market_shares.values())
            assert 98.5 <= total_share <= 101.5, f"Market {m_key} shares do not sum to 100%: {total_share}"

"""Unit tests for deterministic step simulation and multi-year execution."""
import pytest
from hegemon.sim.engine import step
from hegemon.sim.generator import generate_world
from hegemon.sim.invariants import validate_invariants


def test_step_one_year():
    world, cal, prng = generate_world(seed=777)
    for _ in range(52):
        step(world, cal, prng)

    assert cal.year == 2031
    assert cal.week == 1
    validate_invariants(world)
    assert world.get_player().is_alive


def test_step_five_years_determinism():
    world1, cal1, prng1 = generate_world(seed=999)
    for _ in range(260):
        step(world1, cal1, prng1)

    world2, cal2, prng2 = generate_world(seed=999)
    for _ in range(260):
        step(world2, cal2, prng2)

    assert cal1.total_weeks == cal2.total_weeks
    assert world1.get_player().wealth == world2.get_player().wealth
    assert world1.get_player_corp().cash == world2.get_player_corp().cash
    assert world1.get_player_corp().valuation == world2.get_player_corp().valuation

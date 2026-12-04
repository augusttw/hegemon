"""Headless simulation benchmark runner for multi-decade stress tests."""
import time
from hegemon.core.loader import ContentBundle, get_content
from hegemon.sim.engine import step
from hegemon.sim.generator import generate_world
from hegemon.sim.invariants import validate_invariants


def run_headless_benchmark(years: int = 100, seed: int = 424242, verbose: bool = True) -> None:
    """Runs a complete headless simulation over multi-decade spans to benchmark performance and invariants."""
    start_time = time.time()
    content = get_content()
    world, cal, prng = generate_world(seed=seed, content=content)

    total_ticks = years * 52
    if verbose:
        print(f"================================================================")
        print(f" HEGEMON SIMULATION BENCHMARK (Python Engine)")
        print(f" Target: {years} Years ({total_ticks:,} Weeks) | Seed: {seed}")
        print(f"================================================================")

    for i in range(1, total_ticks + 1):
        step(world, cal, prng, content)

        if verbose and i % 520 == 0:  # Every 10 years
            cur_year = cal.year
            player = world.get_player()
            fam = world.get_player_family()
            corp = world.get_player_corp()
            elapsed = time.time() - start_time
            ticks_per_sec = i / elapsed if elapsed > 0 else 0

            p_name = player.full_name if player else "Nenhum"
            p_age = player.age if player else 0
            gen = fam.generations_count if fam else 1
            corp_val = (corp.valuation // 1_000_000_000) if corp else 0

            print(f"[Year {cur_year}] Gen {gen} | Head: {p_name} (Age {p_age}) | Corp: ${corp_val:,}B | Speed: {ticks_per_sec:.1f} w/s")

    # Final invariant sanity check
    validate_invariants(world)
    elapsed_total = time.time() - start_time
    avg_speed = total_ticks / elapsed_total if elapsed_total > 0 else 0

    if verbose:
        print(f"================================================================")
        print(f" BENCHMARK COMPLETED SUCCESSFULLY!")
        print(f" Total Time: {elapsed_total:.2f}s | Average Speed: {avg_speed:.1f} weeks/sec")
        print(f" Final Year: {cal.year} | Invariant Status: 100% PASS")
        print(f"================================================================")


if __name__ == "__main__":
    run_headless_benchmark(years=100, seed=424242)

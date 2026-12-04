"""CLI Entrypoint for Hegemon in Python."""
import argparse
import sys
from hegemon.sim.headless import run_headless_benchmark
from hegemon.tui.app import HegemonTUIApp


def main() -> None:
    parser = argparse.ArgumentParser(
        prog="hegemon",
        description="HEGEMON — Corporate Dynasty Grand Strategy & Simulation Engine"
    )
    parser.add_argument(
        "--headless",
        action="store_true",
        help="Runs headless decade-scale simulation benchmark without TUI"
    )
    parser.add_argument(
        "--years",
        type=int,
        default=100,
        help="Number of simulation years for headless benchmark (default: 100)"
    )
    parser.add_argument(
        "--seed",
        type=int,
        default=424242,
        help="Deterministic PRNG initial seed (default: 424242)"
    )

    args = parser.parse_args()

    if args.headless:
        run_headless_benchmark(years=args.years, seed=args.seed, verbose=True)
    else:
        app = HegemonTUIApp()
        app.run()


if __name__ == "__main__":
    main()

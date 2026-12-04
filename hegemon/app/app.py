"""Application session manager, command dispatcher, and save/load serializer."""
import json
from pathlib import Path
from hegemon.app.commands import Command
from hegemon.core.calendar import GameDate
from hegemon.core.loader import ContentBundle, get_content
from hegemon.core.rng import PRNG
from hegemon.domain.world import World
from hegemon.sim.engine import step
from hegemon.sim.generator import generate_world

DEFAULT_SAVES_DIR = Path.home() / ".hegemon" / "saves"


class App:
    """Orchestrates gameplay session, command dispatch, and simulation steps."""

    def __init__(self, content: ContentBundle | None = None):
        self.content: ContentBundle = content or get_content()
        self.world: World | None = None
        self.calendar: GameDate = GameDate()
        self.prng: PRNG = PRNG(424242)
        self.current_scenario: str = "custom"
        self.last_feedback: str = ""
        self.is_running: bool = True

    def new_game(
        self,
        scenario_id: str = "custom",
        player_name: str = "Alistair Vance",
        corp_name: str = "Vance Dynamics",
        country_id: str = "country_aethelgard",
        seed: int = 424242
    ) -> None:
        """Bootstraps a fresh universe."""
        self.prng = PRNG(seed)
        self.world, self.calendar, self.prng = generate_world(
            seed=seed,
            content=self.content,
            scenario_id=scenario_id,
            player_name=player_name,
            corp_name=corp_name,
            country_id=country_id
        )
        self.current_scenario = scenario_id
        player = self.world.get_player()
        p_name = player.full_name if player else "Protagonista"
        self.last_feedback = f"Bem-vindo ao Hegemon, {p_name}. Comande seu império."

    def tick(self) -> None:
        """Advances the simulation by 1 week (1 turn)."""
        if not self.world:
            raise ValueError("Nenhum jogo ativo.")
        step(self.world, self.calendar, self.prng, self.content)

    def dispatch(self, cmd: Command) -> None:
        """Executes a player-initiated command."""
        cmd.execute(self)

    def save_game(self, filepath: str | Path | None = None) -> Path:
        """Saves current universe state into a JSON file."""
        if not self.world:
            raise ValueError("Nenhum jogo ativo para salvar.")

        if filepath is None:
            DEFAULT_SAVES_DIR.mkdir(parents=True, exist_ok=True)
            filepath = DEFAULT_SAVES_DIR / f"save_{self.calendar.year}_w{self.calendar.week:02d}.json"
        else:
            filepath = Path(filepath)
            filepath.parent.mkdir(parents=True, exist_ok=True)

        payload = {
            "version": "1.0.0",
            "calendar": self.calendar.model_dump(),
            "prng_state": self.prng.snapshot(),
            "scenario_id": self.current_scenario,
            "world": self.world.model_dump()
        }

        with open(filepath, "w", encoding="utf-8") as f:
            json.dump(payload, f, indent=2)

        self.last_feedback = f"Jogo salvo com sucesso em {filepath.name}."
        return filepath

    def load_game(self, filepath: str | Path) -> None:
        """Restores universe state from a JSON savegame."""
        filepath = Path(filepath)
        if not filepath.exists():
            raise FileNotFoundError(f"Arquivo de savegame não encontrado: {filepath}")

        with open(filepath, "r", encoding="utf-8") as f:
            payload = json.load(f)

        self.calendar = GameDate.model_validate(payload["calendar"])
        self.prng = PRNG.from_snapshot(payload["prng_state"])
        self.current_scenario = payload.get("scenario_id", "custom")
        self.world = World.model_validate(payload["world"])
        self.last_feedback = f"Jogo carregado com sucesso ({self.calendar.formatted()})."

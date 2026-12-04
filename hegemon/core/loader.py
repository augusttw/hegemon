"""Content and static template asset loader."""
import json
from pathlib import Path
from typing import Any

CONTENT_DIR = Path(__file__).parent.parent / "content"


class ContentBundle:
    """Manages loaded static game content."""

    def __init__(self, content_dir: Path | None = None):
        self.content_dir = content_dir or CONTENT_DIR
        self.sectors: list[dict[str, Any]] = self._load_json("sectors.json")
        self.countries: list[dict[str, Any]] = self._load_json("countries.json")
        self.technologies: list[dict[str, Any]] = self._load_json("technologies.json")
        self.scenarios: list[dict[str, Any]] = self._load_json("scenarios.json")
        self.starting_corps: list[dict[str, Any]] = self._load_json("starting_corps.json")
        self.laws: list[dict[str, Any]] = self._load_json("laws.json")
        self.names: dict[str, Any] = self._load_json("names.json")
        self.culture_names: dict[str, Any] = self.names

    def _load_json(self, filename: str) -> Any:
        filepath = self.content_dir / filename
        if filepath.exists():
            with open(filepath, "r", encoding="utf-8") as f:
                return json.load(f)
        return []

    def get_country(self, country_id: str) -> dict[str, Any] | None:
        for c in self.countries:
            if c.get("id") == country_id:
                return c
        return None

    def get_sector(self, sector_id: str) -> dict[str, Any] | None:
        for s in self.sectors:
            if s.get("id") == sector_id:
                return s
        return None

    def get_tech(self, tech_id: str) -> dict[str, Any] | None:
        for t in self.technologies:
            if t.get("id") == tech_id:
                return t
        return None

    def get_scenario(self, scenario_id: str) -> dict[str, Any] | None:
        for sc in self.scenarios:
            if sc.get("id") == scenario_id:
                return sc
        return None


# Global singleton
_BUNDLE: ContentBundle | None = None


def get_content() -> ContentBundle:
    global _BUNDLE
    if _BUNDLE is None:
        _BUNDLE = ContentBundle()
    return _BUNDLE

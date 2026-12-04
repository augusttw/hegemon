"""SQLite database persistence for Hegemon game saves."""
import json
import sqlite3
from pathlib import Path
from typing import Any
from hegemon.core.calendar import GameDate
from hegemon.core.rng import PRNG
from hegemon.domain.world import World

DEFAULT_DB_PATH = Path("hegemon_saves.db")


class SaveManager:
    """Manages SQLite game saves and metadata."""

    def __init__(self, db_path: Path | str = DEFAULT_DB_PATH):
        self.db_path = Path(db_path)
        self._init_db()

    def _init_db(self) -> None:
        with sqlite3.connect(self.db_path) as conn:
            conn.execute("""
                CREATE TABLE IF NOT EXISTS saves (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    slot_name TEXT UNIQUE NOT NULL,
                    player_name TEXT,
                    corp_name TEXT,
                    valuation INTEGER,
                    game_date_str TEXT,
                    year INTEGER,
                    week INTEGER,
                    seed INTEGER,
                    world_json TEXT NOT NULL,
                    calendar_json TEXT NOT NULL,
                    rng_json TEXT NOT NULL,
                    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
                );
            """)
            conn.commit()

    def save(self, slot_name: str, world: World, cal: GameDate, prng: PRNG) -> None:
        player = world.get_player()
        corp = world.get_player_corp()
        player_name = player.full_name if player else "Fundador Desconhecido"
        corp_name = corp.name if corp else "Corporação"
        val = corp.valuation if corp else 0

        world_json = world.model_dump_json()
        calendar_json = cal.model_dump_json()
        rng_json = json.dumps(prng.snapshot())

        with sqlite3.connect(self.db_path) as conn:
            conn.execute("""
                INSERT INTO saves (
                    slot_name, player_name, corp_name, valuation, game_date_str,
                    year, week, seed, world_json, calendar_json, rng_json, updated_at
                ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
                ON CONFLICT(slot_name) DO UPDATE SET
                    player_name=excluded.player_name,
                    corp_name=excluded.corp_name,
                    valuation=excluded.valuation,
                    game_date_str=excluded.game_date_str,
                    year=excluded.year,
                    week=excluded.week,
                    seed=excluded.seed,
                    world_json=excluded.world_json,
                    calendar_json=excluded.calendar_json,
                    rng_json=excluded.rng_json,
                    updated_at=CURRENT_TIMESTAMP;
            """, (
                slot_name, player_name, corp_name, val, cal.formatted(),
                cal.year, cal.week, world.seed, world_json, calendar_json, rng_json
            ))
            conn.commit()

    def load(self, slot_name: str) -> tuple[World, GameDate, PRNG]:
        with sqlite3.connect(self.db_path) as conn:
            cursor = conn.cursor()
            cursor.execute("""
                SELECT world_json, calendar_json, rng_json FROM saves WHERE slot_name = ?
            """, (slot_name,))
            row = cursor.fetchone()
            if not row:
                raise ValueError(f"Save slot '{slot_name}' not found.")
            world_data = json.loads(row[0])
            cal_data = json.loads(row[1])
            rng_data = json.loads(row[2])

            world = World.model_validate(world_data)
            cal = GameDate.model_validate(cal_data)
            prng = PRNG.from_snapshot(rng_data)
            return world, cal, prng

    def list_saves(self) -> list[dict[str, Any]]:
        with sqlite3.connect(self.db_path) as conn:
            cursor = conn.cursor()
            cursor.execute("""
                SELECT slot_name, player_name, corp_name, valuation, game_date_str, year, week, seed, updated_at
                FROM saves ORDER BY updated_at DESC
            """)
            rows = cursor.fetchall()
            saves = []
            for r in rows:
                saves.append({
                    "slot_name": r[0],
                    "player_name": r[1],
                    "corp_name": r[2],
                    "valuation": r[3],
                    "game_date_str": r[4],
                    "year": r[5],
                    "week": r[6],
                    "seed": r[7],
                    "updated_at": r[8],
                })
            return saves

    def delete(self, slot_name: str) -> bool:
        with sqlite3.connect(self.db_path) as conn:
            cursor = conn.cursor()
            cursor.execute("DELETE FROM saves WHERE slot_name = ?", (slot_name,))
            conn.commit()
            return cursor.rowcount > 0

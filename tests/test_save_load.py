"""Unit tests for save and load serialization roundtrip fidelity."""
import tempfile
from pathlib import Path
from hegemon.app.app import App


def test_save_load_roundtrip():
    app1 = App()
    app1.new_game(seed=10101)
    
    # Run 10 ticks
    for _ in range(10):
        app1.tick()

    with tempfile.TemporaryDirectory() as tmpdir:
        save_path = Path(tmpdir) / "test_save.json"
        app1.save_game(save_path)
        assert save_path.exists()

        app2 = App()
        app2.load_game(save_path)

        assert app2.calendar.total_weeks == app1.calendar.total_weeks
        assert app2.world.player_person_id == app1.world.player_person_id
        assert app2.world.get_player().wealth == app1.world.get_player().wealth
        assert app2.world.get_player_corp().cash == app1.world.get_player_corp().cash
        assert app2.world.get_player_corp().valuation == app1.world.get_player_corp().valuation

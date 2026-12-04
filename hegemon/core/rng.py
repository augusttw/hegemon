"""Deterministic PRNG with snapshot serialization."""
import random
from typing import Any, Sequence, TypeVar

T = TypeVar("T")


class PRNG:
    """Deterministic, serializable pseudo-random number generator."""

    def __init__(self, seed: int = 12345):
        self.initial_seed = seed
        self._rng = random.Random(seed)
        self.call_count = 0

    def reseed(self, seed: int) -> None:
        self.initial_seed = seed
        self._rng.seed(seed)
        self.call_count = 0

    def random(self) -> float:
        self.call_count += 1
        return self._rng.random()

    def uniform(self, a: float, b: float) -> float:
        self.call_count += 1
        return self._rng.uniform(a, b)

    def randint(self, a: int, b: int) -> int:
        self.call_count += 1
        return self._rng.randint(a, b)

    def choice(self, seq: Sequence[T]) -> T:
        if not seq:
            raise IndexError("Cannot choose from an empty sequence")
        self.call_count += 1
        return self._rng.choice(seq)

    def sample(self, population: Sequence[T], k: int) -> list[T]:
        self.call_count += 1
        return self._rng.sample(population, min(k, len(population)))

    def shuffle(self, seq: list[Any]) -> None:
        self.call_count += 1
        self._rng.shuffle(seq)

    def chance(self, probability: float) -> bool:
        """Returns True with probability in range [0.0, 1.0]."""
        self.call_count += 1
        return self._rng.random() < probability

    def gaussian(self, mu: float = 0.0, sigma: float = 1.0) -> float:
        self.call_count += 1
        return self._rng.gauss(mu, sigma)

    def snapshot(self) -> dict[str, Any]:
        """Serialize state for savegame."""
        state = self._rng.getstate()
        return {
            "initial_seed": self.initial_seed,
            "call_count": self.call_count,
            "state_version": state[0],
            "state_tuple": list(state[1]),
            "state_gauss": state[2],
        }

    @classmethod
    def from_snapshot(cls, data: dict[str, Any]) -> "PRNG":
        """Restore PRNG state from snapshot."""
        inst = cls(seed=data["initial_seed"])
        inst.call_count = data.get("call_count", 0)
        state_tuple = tuple(data["state_tuple"])
        full_state = (data["state_version"], state_tuple, data["state_gauss"])
        inst._rng.setstate(full_state)
        return inst

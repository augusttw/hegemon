package rng_test

import (
	"encoding/json"
	"hegemon/internal/rng"
	"testing"
)

func TestPRNG_Deterministic(t *testing.T) {
	p1 := rng.New(12345)
	p2 := rng.New(12345)

	for i := 0; i < 1000; i++ {
		v1 := p1.NextUint64()
		v2 := p2.NextUint64()
		if v1 != v2 {
			t.Fatalf("mismatch at step %d: %d != %d", i, v1, v2)
		}
	}
}

func TestPRNG_Serialization(t *testing.T) {
	p1 := rng.New(987654)
	for i := 0; i < 50; i++ {
		p1.NextUint64()
	}

	data, err := json.Marshal(p1)
	if err != nil {
		t.Fatalf("failed to marshal PRNG: %v", err)
	}

	var p2 rng.PRNG
	if err := json.Unmarshal(data, &p2); err != nil {
		t.Fatalf("failed to unmarshal PRNG: %v", err)
	}

	for i := 0; i < 100; i++ {
		v1 := p1.NextUint64()
		v2 := p2.NextUint64()
		if v1 != v2 {
			t.Fatalf("deserialization divergence at step %d: %d != %d", i, v1, v2)
		}
	}
}

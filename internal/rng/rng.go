package rng

import (
	"encoding/json"
	"fmt"
	"math"
)

// PRNG is a deterministic, serializable pseudo-random number generator (PCG-style).
type PRNG struct {
	state uint64
	inc   uint64
}

// New creates a new PRNG initialized with the given seed.
func New(seed uint64) *PRNG {
	p := &PRNG{}
	p.Seed(seed)
	return p
}

// Seed initializes the PRNG state.
func (p *PRNG) Seed(seed uint64) {
	p.state = 0
	p.inc = (seed << 1) | 1
	p.NextUint64()
	p.state += seed
	p.NextUint64()
}

// NextUint64 generates the next 64-bit unsigned integer.
func (p *PRNG) NextUint64() uint64 {
	oldState := p.state
	// Linear Congruential Generator step
	p.state = oldState*6364136223846793005 + p.inc
	// Output permutation (PCG-XSH-RR)
	xorshifted := uint32(((oldState >> 18) ^ oldState) >> 27)
	rot := uint32(oldState >> 59)
	res32 := (xorshifted >> rot) | (xorshifted << ((-rot) & 31))

	// Second round for full 64-bit output
	oldState2 := p.state
	p.state = oldState2*6364136223846793005 + p.inc
	xorshifted2 := uint32(((oldState2 >> 18) ^ oldState2) >> 27)
	rot2 := uint32(oldState2 >> 59)
	res32_2 := (xorshifted2 >> rot2) | (xorshifted2 << ((-rot2) & 31))

	return (uint64(res32) << 32) | uint64(res32_2)
}

// Float64 returns a pseudo-random float64 in [0.0, 1.0).
func (p *PRNG) Float64() float64 {
	return float64(p.NextUint64()>>11) / (1 << 53)
}

// Float64Range returns a float64 in [min, max).
func (p *PRNG) Float64Range(min, max float64) float64 {
	if min >= max {
		return min
	}
	return min + p.Float64()*(max-min)
}

// Intn returns a pseudo-random int in [0, n).
func (p *PRNG) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(p.NextUint64() % uint64(n))
}

// IntRange returns a pseudo-random int in [min, max].
func (p *PRNG) IntRange(min, max int) int {
	if min >= max {
		return min
	}
	return min + p.Intn(max-min+1)
}

// Bool returns a boolean with probability p.
func (p *PRNG) Chance(prob float64) bool {
	if prob <= 0 {
		return false
	}
	if prob >= 1.0 {
		return true
	}
	return p.Float64() < prob
}

// Normal returns a normal-distributed float with given mean and stddev (Box-Muller).
func (p *PRNG) Normal(mean, stddev float64) float64 {
	u1 := p.Float64()
	for u1 <= 1e-15 {
		u1 = p.Float64()
	}
	u2 := p.Float64()
	z0 := math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
	return mean + z0*stddev
}

// State returns the serialized state of the generator.
func (p *PRNG) State() uint64 {
	return p.state
}

// Increment returns the serialized PCG stream selector. State alone is not a
// complete snapshot: restoring it with a different increment forks the world.
func (p *PRNG) Increment() uint64 {
	return p.inc
}

// SetState restores state.
func (p *PRNG) SetState(state, inc uint64) {
	p.state = state
	p.inc = inc
}

// MarshalJSON implements json.Marshaler.
func (p *PRNG) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		State uint64 `json:"state"`
		Inc   uint64 `json:"inc"`
	}{
		State: p.state,
		Inc:   p.inc,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (p *PRNG) UnmarshalJSON(data []byte) error {
	var s struct {
		State uint64 `json:"state"`
		Inc   uint64 `json:"inc"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("failed to unmarshal PRNG: %w", err)
	}
	p.state = s.State
	p.inc = s.Inc
	return nil
}

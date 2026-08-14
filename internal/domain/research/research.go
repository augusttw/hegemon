package research

import "fmt"

// Technology represents an unlockable technological discovery.
type Technology struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	SectorID      string   `json:"sector_id"`
	Tier          int      `json:"tier"`
	Cost          int64    `json:"cost"`
	DurationWeeks int      `json:"duration_weeks"`
	Prerequisites []string `json:"prerequisites"`
	QualityBonus  float64  `json:"quality_bonus"`  // e.g. 0.15 = +15%
	CostReduction float64  `json:"cost_reduction"` // e.g. 0.10 = -10% unit cost
	Description   string   `json:"description"`
}

// TechTree manages available and researched technologies.
type TechTree struct {
	Technologies map[string]Technology `json:"technologies"`
}

// NewTechTree creates an empty technology tree.
func NewTechTree() *TechTree {
	return &TechTree{
		Technologies: make(map[string]Technology),
	}
}

// AddTech registers a technology node.
func (tt *TechTree) AddTech(tech Technology) {
	tt.Technologies[tech.ID] = tech
}

// CanResearch checks if all prerequisites are already unlocked.
func (tt TechTree) CanResearch(techID string, unlockedIDs []string) bool {
	tech, exists := tt.Technologies[techID]
	if !exists {
		return false
	}
	// Check already unlocked
	for _, u := range unlockedIDs {
		if u == techID {
			return false
		}
	}
	// Check all prerequisites are in unlockedIDs
	unlockedMap := make(map[string]bool)
	for _, u := range unlockedIDs {
		unlockedMap[u] = true
	}
	for _, prereq := range tech.Prerequisites {
		if !unlockedMap[prereq] {
			return false
		}
	}
	return true
}

// String returns formatted tech string.
func (t Technology) String() string {
	return fmt.Sprintf("Tier %d: %s (%s) — $%dM, %d wks",
		t.Tier, t.Name, t.SectorID, t.Cost/1000000, t.DurationWeeks)
}

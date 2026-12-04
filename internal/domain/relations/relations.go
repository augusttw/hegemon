package relations

import (
	"fmt"
)

// Relationship represents personal & professional ties between two individuals.
type Relationship struct {
	PersonAID              string `json:"person_a_id"`
	PersonBID              string `json:"person_b_id"`
	Trust                  int    `json:"trust"`                   // -100 to +100
	Friendship             int    `json:"friendship"`              // -100 to +100
	Respect                int    `json:"respect"`                 // 0 to 100
	Loyalty                int    `json:"loyalty"`                 // 0 to 100
	Rivalry                int    `json:"rivalry"`                 // 0 to 100
	ProfessionalDependency int    `json:"professional_dependency"` // 0 to 100
	LastInteractionYear    int    `json:"last_interaction_year"`
}

// MakeKey generates canonical undirected key for pair lookup.
func MakeKey(idA, idB string) string {
	if idA < idB {
		return fmt.Sprintf("%s:%s", idA, idB)
	}
	return fmt.Sprintf("%s:%s", idB, idA)
}

// Clamp ensures values stay in valid ranges.
func (r *Relationship) Clamp() {
	clampRange := func(v *int, min, max int) {
		if *v < min {
			*v = min
		} else if *v > max {
			*v = max
		}
	}
	clampRange(&r.Trust, -100, 100)
	clampRange(&r.Friendship, -100, 100)
	clampRange(&r.Respect, 0, 100)
	clampRange(&r.Loyalty, 0, 100)
	clampRange(&r.Rivalry, 0, 100)
	clampRange(&r.ProfessionalDependency, 0, 100)
}

// RecordInteraction applies the consequences of a memorable interaction between two people.
func (r *Relationship) RecordInteraction(year int, deltaTrust, deltaFriendship, deltaRespect, deltaLoyalty, deltaRivalry int) {
	r.Trust += deltaTrust
	r.Friendship += deltaFriendship
	r.Respect += deltaRespect
	r.Loyalty += deltaLoyalty
	r.Rivalry += deltaRivalry
	r.LastInteractionYear = year
	r.Clamp()
}

// Graph tracks all relationships and calculates influence pathways.
type Graph struct {
	Edges map[string]*Relationship `json:"edges"`
}

// NewGraph creates an empty relationship network.
func NewGraph() *Graph {
	return &Graph{
		Edges: make(map[string]*Relationship),
	}
}

// GetRelationship retrieves or initializes relationship between two people.
func (g *Graph) GetRelationship(idA, idB string) *Relationship {
	if idA == idB {
		return nil
	}
	key := MakeKey(idA, idB)
	if rel, exists := g.Edges[key]; exists {
		return rel
	}
	rel := &Relationship{
		PersonAID:              idA,
		PersonBID:              idB,
		Trust:                  0,
		Friendship:             0,
		Respect:                50,
		Loyalty:                50,
		Rivalry:                0,
		ProfessionalDependency: 0,
	}
	g.Edges[key] = rel
	return rel
}

// FindInfluencePath returns shortest BFS path between startID and targetID through positive trust ties (>20).
func (g *Graph) FindInfluencePath(startID, targetID string) []string {
	if startID == targetID {
		return []string{startID}
	}

	adj := make(map[string][]string)
	for _, rel := range g.Edges {
		if rel.Trust > 15 || rel.Friendship > 15 || rel.ProfessionalDependency > 30 {
			adj[rel.PersonAID] = append(adj[rel.PersonAID], rel.PersonBID)
			adj[rel.PersonBID] = append(adj[rel.PersonBID], rel.PersonAID)
		}
	}

	queue := [][]string{{startID}}
	visited := map[string]bool{startID: true}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		curr := path[len(path)-1]

		if curr == targetID {
			return path
		}

		for _, neighbor := range adj[curr] {
			if !visited[neighbor] {
				visited[neighbor] = true
				newPath := make([]string, len(path)+1)
				copy(newPath, path)
				newPath[len(path)] = neighbor
				queue = append(queue, newPath)
			}
		}
	}

	return nil
}

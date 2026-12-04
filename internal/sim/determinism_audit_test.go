package sim_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoPRNGInsideMapIteration guards the determinism rule: map iteration
// order is randomized, so consuming the PRNG (or writing order-sensitive
// state) inside a range over a world map would make identical seeds diverge.
func TestNoPRNGInsideMapIteration(t *testing.T) {
	mapFields := map[string]bool{
		"Markets": true, "Corporations": true, "People": true, "Economies": true,
		"Parliaments": true, "Families": true, "IntelAgencies": true,
		"InstitutionalFunds": true, "SupplyChains": true, "MergerDeals": true,
		"ActiveSituations": true, "MediaHouses": true, "Relations": true,
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	violations := 0

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			rng, ok := n.(*ast.RangeStmt)
			if !ok {
				return true
			}
			sel, ok := rng.X.(*ast.SelectorExpr)
			if !ok || !mapFields[sel.Sel.Name] {
				return true
			}
			usesPRNG := false
			ast.Inspect(rng.Body, func(inner ast.Node) bool {
				call, ok := inner.(*ast.CallExpr)
				if !ok {
					return true
				}
				if s, ok := call.Fun.(*ast.SelectorExpr); ok {
					if id, ok := s.X.(*ast.Ident); ok && (id.Name == "prng" || id.Name == "PRNG") {
						usesPRNG = true
					}
				}
				return true
			})
			if usesPRNG {
				pos := fset.Position(rng.Pos())
				t.Errorf("%s:%d: PRNG consumed inside range over map %s; iterate a sorted key slice instead", name, pos.Line, sel.Sel.Name)
				violations++
			}
			return true
		})
	}
	if violations > 0 {
		t.Fatalf("%d determinism violation(s) found", violations)
	}
}

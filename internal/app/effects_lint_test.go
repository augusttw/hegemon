package app_test

import (
	"hegemon/internal/domain/events"
	"hegemon/internal/domain/situation"
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestEveryDeclaredEffectIsApplied reads the command resolver source and
// verifies that each field of the effect structs is actually referenced.
// This is the guard that prevents a new JSON key from being silently ignored.
func TestEveryDeclaredEffectIsApplied(t *testing.T) {
	source, err := os.ReadFile("commands.go")
	if err != nil {
		t.Fatalf("read commands.go: %v", err)
	}
	text := string(source)

	// Fields that are consumed by presentation rather than the resolver.
	allowedUnexplained := map[string]bool{
		"RequirementsText": true, // rendered by the decision modal
	}

	check := func(structName string, typ reflect.Type, _ string) {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if allowedUnexplained[field.Name] {
				continue
			}
			needle := "." + field.Name
			if !strings.Contains(text, needle) {
				t.Errorf("%s.%s is declared but never applied by the resolver (looked for %q)", structName, field.Name, needle)
			}
		}
	}

	check("events.EventChoice", reflect.TypeOf(events.EventChoice{}), "choice.")
	check("situation.SituationOptionEffects", reflect.TypeOf(situation.SituationOptionEffects{}), "eff.")
}

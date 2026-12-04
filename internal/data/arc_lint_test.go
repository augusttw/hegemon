package data_test

import (
	"encoding/json"
	"hegemon/content"
	"hegemon/internal/data"
	"hegemon/internal/domain/narrative"
	"hegemon/internal/domain/situation"
	"reflect"
	"testing"
)

// TestArcContentIsValid guarantees that every authored arc chapter has real
// choices, explicit outcomes, and only effect keys the resolver understands.
func TestArcContentIsValid(t *testing.T) {
	bundle, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	if len(bundle.Arcs) < 6 {
		t.Fatalf("expected at least 6 arcs, got %d", len(bundle.Arcs))
	}
	arcOptionFields := jsonFields(reflect.TypeOf(narrative.ArcOption{}))
	effectFields := jsonFields(reflect.TypeOf(situation.SituationOptionEffects{}))

	raw, err := content.FS.ReadFile("arcs/arcs.json")
	if err != nil {
		t.Fatalf("read arcs: %v", err)
	}
	var generic []map[string]interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		t.Fatalf("arcs JSON invalid: %v", err)
	}

	seen := map[string]bool{}
	for _, arc := range generic {
		id, _ := arc["id"].(string)
		if id == "" || seen[id] {
			t.Errorf("arc id missing or duplicated: %q", id)
		}
		seen[id] = true
		chapters, _ := arc["chapters"].([]interface{})
		if len(chapters) < 2 {
			t.Errorf("arc %s has %d chapters; expected at least 2", id, len(chapters))
		}
		for ci, chapterAny := range chapters {
			chapter, _ := chapterAny.(map[string]interface{})
			options, _ := chapter["options"].([]interface{})
			if len(options) < 2 {
				t.Errorf("arc %s chapter %d has fewer than 2 options", id, ci)
			}
			for oi, optionAny := range options {
				option, _ := optionAny.(map[string]interface{})
				for key := range option {
					if !arcOptionFields[key] {
						t.Errorf("arc %s chapter %d option %d: unknown key %q", id, ci, oi, key)
					}
				}
				if outcome, _ := option["narrative_outcome"].(string); outcome == "" {
					t.Errorf("arc %s chapter %d option %d: missing narrative_outcome", id, ci, oi)
				}
				effects, _ := option["effects"].(map[string]interface{})
				for key := range effects {
					if !effectFields[key] {
						t.Errorf("arc %s chapter %d option %d: unknown effect key %q", id, ci, oi, key)
					}
				}
			}
		}
	}
}

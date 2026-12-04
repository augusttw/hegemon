package data_test

import (
	"encoding/json"
	"hegemon/content"
	"hegemon/internal/data"
	"hegemon/internal/domain/events"
	"reflect"
	"testing"
)

// TestEventContentUsesKnownEffectKeys ensures every JSON key in the embedded
// event library maps to a real struct field. Silently ignored keys were the
// root cause of the "choices that do nothing" problem.
func TestEventContentUsesKnownEffectKeys(t *testing.T) {
	bundle, err := data.LoadAllContent()
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	if len(bundle.Events) == 0 {
		t.Fatal("no events loaded")
	}

	eventFields := jsonFields(reflect.TypeOf(events.GameEvent{}))
	choiceFields := jsonFields(reflect.TypeOf(events.EventChoice{}))

	rawFiles := map[string][]byte{}
	for _, name := range []string{
		"events/corporate_events.json",
		"events/economic_events.json",
		"events/intel_events.json",
		"events/international_events.json",
		"events/personal_events.json",
		"events/political_events.json",
		"events/expansion_events.json",
	} {
		raw, err := content.FS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		rawFiles[name] = raw
	}

	for name, raw := range rawFiles {
		var generic []map[string]interface{}
		if err := json.Unmarshal(raw, &generic); err != nil {
			t.Fatalf("%s: invalid JSON: %v", name, err)
		}
		for i, ev := range generic {
			for key := range ev {
				if key == "id" || key == "title" || key == "category" || key == "description" || key == "choices" {
					continue
				}
				if !eventFields[key] {
					t.Errorf("%s[%d]: event key %q has no field in events.GameEvent", name, i, key)
				}
			}
			choices, ok := ev["choices"].([]interface{})
			if !ok || len(choices) < 2 {
				t.Errorf("%s[%d]: every event must offer at least two choices", name, i)
				continue
			}
			for j, ch := range choices {
				choiceMap, ok := ch.(map[string]interface{})
				if !ok {
					continue
				}
				for key := range choiceMap {
					if !choiceFields[key] {
						t.Errorf("%s[%d].choices[%d]: effect key %q has no field in events.EventChoice", name, i, j, key)
					}
				}
			}
		}
	}
}

func jsonFields(t reflect.Type) map[string]bool {
	out := make(map[string]bool, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		for j := 0; j < len(tag); j++ {
			if tag[j] == ',' {
				tag = tag[:j]
				break
			}
		}
		out[tag] = true
	}
	return out
}

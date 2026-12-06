package book

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// Cada recurso que o `book` lê em Go é o que o JSON dele daria: o oráculo pega o campo que o leitor esqueceu.
func TestEveryResourceTheBookReadsInGoMatchesItsJSON(t *testing.T) {
	for _, c := range []struct {
		resource string
		fromGo   any
		viaJSON  any
	}{
		{"general-powers", generalPowersFromTranscript(), &[]GeneralPower{}},
		{"general-powers", powerModifiersFromTranscript(), &[]PowerModifiers{}},
		{"tormenta-powers", tormentaPowersFromTranscript(), &map[string]GeneralPower{}},
		{"origins", originsFromTranscript(), &[]Origin{}},
		{"classes", classesFromTranscript(), &[]Class{}},
		{"races", racesFromTranscript(), &map[string]Race{}},
		{"race-defs", raceDefinitionsFromTranscript(), &[]RaceForScreen{}},
		{"spells", spellsFromTranscript(), &map[string]Spell{}},
		{"items", itemsFromTranscript(), &[]Item{}},
		{"bestiary", creaturesFromTranscript(), &[]Entry{}},
		{"activations", activationsFromTranscript(), &[]Activation{}},
	} {
		raw, ok := transcript.ResourceJSON(c.resource)
		if !ok {
			t.Fatalf("o transcript não tem o recurso %q", c.resource)
		}
		if err := json.Unmarshal(raw, c.viaJSON); err != nil {
			t.Fatalf("%s: %v", c.resource, err)
		}
		want := reflect.ValueOf(c.viaJSON).Elem().Interface()
		if !reflect.DeepEqual(c.fromGo, want) {
			t.Errorf("%s (%T): o leitor em Go difere do JSON — %s", c.resource, want, transcript.FirstDifference(c.fromGo, want))
		}
	}
}

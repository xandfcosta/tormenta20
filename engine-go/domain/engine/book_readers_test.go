package engine

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// Cada recurso que o motor lê em Go é o que o JSON dele daria: o oráculo pega o campo que o leitor esqueceu.
func TestEveryResourceTheEngineReadsInGoMatchesItsJSON(t *testing.T) {
	for _, c := range []struct {
		resource string
		fromBook any
		viaJSON  any
	}{
		{"partner-types", partnerTypesFromBook(), &[]PartnerType{}},
		{"granted-powers", grantedPowersFromBook(), &[]GrantedPower{}},
		{"races", raceAttributesFromBook(), &map[string]RaceAttributeEntry{}},
		{"origins", originsFromBook(), &[]OriginDefinition{}},
		{"race-defs", raceDefinitionsFromBook(), &[]RaceDefinition{}},
		{"general-powers", generalPowersFromBook(), &[]GeneralPower{}},
		{"items", itemsFromBook(), &[]CatalogItem{}},
		{"class-powers", classPowersFromBook(), &[]ClassPower{}},
		{"tormenta-powers", tormentaPowersFromBook(), &map[string]tormentaPower{}},
	} {
		raw, ok := transcript.ResourceJSON(c.resource)
		if !ok {
			t.Fatalf("o transcript não tem o recurso %q", c.resource)
		}
		if err := json.Unmarshal(raw, c.viaJSON); err != nil {
			t.Fatalf("%s: %v", c.resource, err)
		}
		want := reflect.ValueOf(c.viaJSON).Elem().Interface()
		if reflect.ValueOf(want).Len() == 0 {
			t.Fatalf("%s: o recurso veio vazio, e a comparação não mediria nada", c.resource)
		}
		if !reflect.DeepEqual(c.fromBook, want) {
			t.Errorf("%s: o leitor em Go difere do JSON — %s", c.resource, transcript.FirstDifference(c.fromBook, want))
		}
	}
}

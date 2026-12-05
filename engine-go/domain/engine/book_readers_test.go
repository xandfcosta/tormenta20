package engine

import (
	"encoding/json"
	"fmt"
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
	} {
		raw, ok := transcript.ResourceJSON(c.resource)
		if !ok {
			t.Fatalf("o transcript não tem o recurso %q", c.resource)
		}
		if err := json.Unmarshal(raw, c.viaJSON); err != nil {
			t.Fatalf("%s: %v", c.resource, err)
		}
		want := reflect.ValueOf(c.viaJSON).Elem().Interface()
		if !reflect.DeepEqual(c.fromBook, want) {
			t.Errorf("%s: o leitor em Go difere do JSON — %s", c.resource, firstDifference(c.fromBook, want))
		}
	}
}

// firstDifference aponta o primeiro verbete que difere, para a falha dizer onde procurar.
func firstDifference(got, want any) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	if g.Kind() == reflect.Map && w.Kind() == reflect.Map {
		if g.Len() != w.Len() {
			return fmt.Sprintf("o Go tem %d verbetes e o JSON %d", g.Len(), w.Len())
		}
		for _, key := range w.MapKeys() {
			if gv := g.MapIndex(key); !gv.IsValid() || !reflect.DeepEqual(gv.Interface(), w.MapIndex(key).Interface()) {
				return fmt.Sprintf("verbete %v:\nGo   %+v\nJSON %+v", key, gv, w.MapIndex(key))
			}
		}
		return "a diferença não está nos verbetes"
	}
	if g.Kind() != reflect.Slice || w.Kind() != reflect.Slice {
		return fmt.Sprintf("o recurso não é lista nem mapa:\nGo   %+v\nJSON %+v", got, want)
	}
	if g.Len() != w.Len() {
		return fmt.Sprintf("o Go tem %d verbetes e o JSON %d", g.Len(), w.Len())
	}
	for i := range g.Len() {
		if !reflect.DeepEqual(g.Index(i).Interface(), w.Index(i).Interface()) {
			return fmt.Sprintf("verbete %d:\nGo   %+v\nJSON %+v", i, g.Index(i).Interface(), w.Index(i).Interface())
		}
	}
	return "a diferença não está nos verbetes"
}

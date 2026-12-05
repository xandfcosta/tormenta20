package engine

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// A PORTA EM GO DÁ O QUE A PORTA JSON DAVA.
//
// O motor lê o catálogo de duas formas: direto dos valores Go do `transcript` (`modifierFromBook`, e os
// leitores de recurso feitos com ela) e, nos recursos que ainda não passaram, pelo JSON (`Modifier.UnmarshalJSON`).
// A conversão de unidade mora nas duas, e o JSON é o ORÁCULO: ele casa campo por chave sem ninguém lembrar, então
// o campo que a conversão escrita à mão esquecer aparece aqui como diferença, com o recurso e o verbete.

// bookResources são os valores do livro transcrito, pelo nome do recurso. A lista é de todos, e não só dos que
// têm modificador hoje: o recurso novo reprova até entrar aqui, e a varredura não perde quem ganhar um.
var bookResources = map[string]any{
	"activations": transcript.Activations, "bestiary": transcript.Bestiary,
	"class-expertises": transcript.ClassExpertises, "class-powers": transcript.ClassPowers,
	"classes": transcript.Classes, "conditions": transcript.Conditions, "devotee-terms": transcript.DevoteeTerms,
	"dungeon-design": transcript.DungeonDesign, "effect-types": transcript.EffectTypes,
	"expertises": transcript.Expertises, "general-powers": transcript.GeneralPowers,
	"gm-tables": transcript.GMTables, "gods": transcript.Gods, "granted-powers": transcript.GrantedPowers,
	"hazards": transcript.Hazards, "items": transcript.Items, "options": transcript.CreationOptions,
	"origins": transcript.Origins, "race-defs": transcript.RaceDefinitions,
	"partner-types": transcript.PartnerTypes, "races": transcript.Races,
	"spell-schools": transcript.SpellSchools, "spells": transcript.Spells,
	"threat-stats": transcript.ThreatStats, "tormenta-powers": transcript.TormentaPowers,
}

func TestEveryBookModifierConvertsLikeItsJSON(t *testing.T) {
	for _, name := range transcript.Resources {
		if _, ok := bookResources[name]; !ok {
			t.Errorf("o recurso %q não está em bookResources: ponha-o lá, para os modificadores dele serem medidos", name)
		}
	}
	measured, displacement := 0, 0
	for name, value := range bookResources {
		var found []transcript.Modifier
		collectBookModifiers(reflect.ValueOf(value), &found)
		for i, m := range found {
			measured++
			if m.Target.Kind == "displacement" && m.Amount != 0 {
				displacement++
			}
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatalf("%s, modificador %d: %v", name, i, err)
			}
			var viaJSON Modifier
			if err := json.Unmarshal(raw, &viaJSON); err != nil {
				t.Fatalf("%s, modificador %d (%s): %v", name, i, raw, err)
			}
			if got := modifierFromBook(m); !reflect.DeepEqual(got, viaJSON) {
				t.Errorf("%s, modificador %d (%s): a conversão em Go dá\n%+v\ne o JSON dá\n%+v", name, i, raw, got, viaJSON)
			}
		}
	}
	// Sem estes pisos, uma varredura que não acha nada passa verde.
	if measured == 0 || displacement == 0 {
		t.Fatalf("a varredura achou %d modificadores, %d de deslocamento: ela não está alcançando o catálogo", measured, displacement)
	}
}

// collectBookModifiers junta todo `transcript.Modifier` alcançável a partir do valor, em qualquer profundidade.
func collectBookModifiers(v reflect.Value, out *[]transcript.Modifier) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			collectBookModifiers(v.Elem(), out)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			collectBookModifiers(v.Index(i), out)
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			collectBookModifiers(it.Value(), out)
		}
	case reflect.Struct:
		if m, ok := v.Interface().(transcript.Modifier); ok {
			*out = append(*out, m)
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				collectBookModifiers(v.Field(i), out)
			}
		}
	}
}

// Cada recurso que o motor lê em Go é o que o JSON dele daria: o oráculo pega o campo que o leitor esqueceu.
func TestEveryResourceTheEngineReadsInGoMatchesItsJSON(t *testing.T) {
	for _, c := range []struct {
		resource string
		fromBook any
		viaJSON  any
	}{
		{"partner-types", partnerTypesFromBook(), &[]PartnerType{}},
		{"granted-powers", grantedPowersFromBook(), &[]GrantedPower{}},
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
	if g.Kind() != reflect.Slice || w.Kind() != reflect.Slice {
		return fmt.Sprintf("o recurso não é lista:\nGo   %+v\nJSON %+v", got, want)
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

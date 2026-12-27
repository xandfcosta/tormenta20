package catalog_test

import (
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/catalog"
)

// O QUE O CATÁLOGO DECLARA, O MOTOR TEM DE LER.
//
// Fora dos leitores dele, o `scale` é IGNORADO e o modificador vale o `amount` cru — não estoura, não avisa, e o
// verbete passa a prometer um número que ninguém soma. Foi assim que o "+Constituição na Defesa" da Torre Inabalável
// (p55) virou +1.

type writtenModifier struct {
	Target struct {
		K string `json:"k"`
	} `json:"target"`
	Dice  string `json:"dice"`
	Scale *struct {
		Per string `json:"per"`
	} `json:"scale"`
	Condition *struct {
		C    string `json:"c"`
		Note string `json:"note"`
	} `json:"condition"`
}

// modifierList é uma lista `modifiers` do catálogo, com o recurso e o verbete mais próximo que a contém.
type modifierList struct {
	resource  string
	entry     string
	modifiers []writtenModifier
}

// resourcesWithModifiers são os recursos em que a varredura TEM de achar modificador. A lista não limita o que se
// varre: ela impede que um recurso cuja forma mudou passe a medir zero em silêncio.
var resourcesWithModifiers = []string{
	"activations", "class-powers", "general-powers", "granted-powers", "items", "origins", "partner-types",
	"race-defs", "spells", "tormenta-powers",
}

// everyModifierList varre a ÁRVORE de todo recurso, e não o topo: o modificador da origem mora no poder único dela, o
// da raça na habilidade, e o do parceiro no patamar.
func everyModifierList(t *testing.T) []modifierList {
	t.Helper()
	var all []modifierList
	perResource := map[string]int{}
	for _, resource := range catalog.Resources() {
		raw, ok := catalog.Resource(resource)
		if !ok {
			t.Fatalf("o recurso %q está no registro e não abre — o guarda deixaria de medi-lo", resource)
		}
		var tree any
		if err := json.Unmarshal(raw, &tree); err != nil {
			t.Fatalf("%s: %v", resource, err)
		}
		walkModifierLists(tree, "", func(entry string, written any) {
			modifiers := modifiersIn(t, resource, entry, written)
			perResource[resource] += len(modifiers)
			all = append(all, modifierList{resource: resource, entry: entry, modifiers: modifiers})
		})
	}
	for _, resource := range resourcesWithModifiers {
		if perResource[resource] == 0 {
			t.Errorf("nenhum modificador em %q — a varredura parou de alcançar o recurso", resource)
		}
	}
	return all
}

func walkModifierLists(node any, entry string, visit func(entry string, written any)) {
	switch value := node.(type) {
	case map[string]any:
		if id, ok := value["id"].(string); ok {
			entry = id
		}
		if written, ok := value["modifiers"].([]any); ok {
			visit(entry, written)
		}
		for key, child := range value {
			// A magia é um mapa pelo id, e o `buff` dela não tem id próprio.
			if entry == "" {
				walkModifierLists(child, key, visit)
				continue
			}
			walkModifierLists(child, entry, visit)
		}
	case []any:
		for _, child := range value {
			walkModifierLists(child, entry, visit)
		}
	}
}

func modifiersIn(t *testing.T, resource, entry string, written any) []writtenModifier {
	t.Helper()
	raw, err := json.Marshal(written)
	if err != nil {
		t.Fatalf("%s/%s: %v", resource, entry, err)
	}
	var modifiers []writtenModifier
	if err := json.Unmarshal(raw, &modifiers); err != nil {
		t.Fatalf("%s/%s: a lista `modifiers` não tem a forma de modificador: %v", resource, entry, err)
	}
	return modifiers
}

// resourcesOfTheMaximums são os que o `VitalContextFor` junta para o PV e o PM máximos: os poderes, a raça, a origem, os
// itens e o parceiro. O efeito em vigor de um poder usado ou de uma magia não entra nele.
var resourcesOfTheMaximums = []string{
	"class-powers", "general-powers", "granted-powers", "items", "origins", "partner-types", "race-defs",
}

// scaleIsRead diz se alguém no motor lê a escala deste modificador. Cada ramo é um leitor.
func scaleIsRead(resource string, m writtenModifier) bool {
	target := m.Target.K
	// O PM e o PV temporários são poças, que leem o `amount` do efeito como está.
	if target == "tempHp" || target == "tempMp" {
		return false
	}
	isMaximum := target == "maxPv" || target == "maxPm"
	inTheMaximum := isMaximum && slices.Contains(resourcesOfTheMaximums, resource)
	switch m.Scale.Per {
	case "attribute":
		// O `evalModifierScale` nos máximos, e a segunda passada do `EffectsOf` no resto — menos na soma que
		// mira um atributo, que é o que ela lê.
		return inTheMaximum || (!isMaximum && target != "attribute")
	case "shieldDefense":
		// A Solidez: a segunda passada do `EffectsOf`.
		return !isMaximum
	case "level", "levelStep":
		// O `evalModifierScale` nos máximos, e o `growDice` no dado do poder de classe.
		return inTheMaximum || (resource == "class-powers" && m.Dice != "")
	case "patamar":
		return inTheMaximum
	case "tormentaPowers":
		// O `GrownByTormenta`: na coleta dos poderes da Tormenta, e no uso de um poder, pelo que ele concede.
		return resource == "tormenta-powers" || resource == "activations"
	}
	return false
}

// NENHUM `scale` FORA DOS LEITORES DELE, porque fora deles ele não é lido.
func TestNoModifierScalesWhereNobodyReadsTheScale(t *testing.T) {
	for _, list := range everyModifierList(t) {
		for _, m := range list.modifiers {
			if m.Scale != nil && !scaleIsRead(list.resource, m) {
				t.Errorf("%s/%s declara a escala %q num alvo %q, e ninguém no motor a lê ali (ver `scaleIsRead`): o "+
					"modificador vale o `amount` cru e o resto some em silêncio",
					list.resource, list.entry, m.Scale.Per, m.Target.K)
			}
		}
	}
}

// O JULGAMENTO MORDE: o mesmo modificador passa onde tem leitor e é acusado onde não tem.
func TestTheScaleReadersAreToldApart(t *testing.T) {
	for _, c := range []struct {
		name, resource, written string
		want                    bool
	}{
		{"o PV por nível da raça", "race-defs", `{"target":{"k":"maxPv"},"scale":{"per":"level"}}`, true},
		{"o PV por nível num poder usado", "activations", `{"target":{"k":"maxPv"},"scale":{"per":"level"}}`, false},
		{"a Defesa por nível", "class-powers", `{"target":{"k":"defense"},"scale":{"per":"level"}}`, false},
		{"o dado por nível na classe", "class-powers", `{"target":{"k":"damage"},"dice":"1d6","scale":{"per":"levelStep"}}`, true},
		{"o dado por nível num item", "items", `{"target":{"k":"damage"},"dice":"1d6","scale":{"per":"levelStep"}}`, false},
		{"o Carisma na resistência", "activations", `{"target":{"k":"resistance"},"scale":{"per":"attribute"}}`, true},
		{"o atributo somado num atributo", "class-powers", `{"target":{"k":"attribute"},"scale":{"per":"attribute"}}`, false},
		{"o atributo no PV temporário", "activations", `{"target":{"k":"tempHp"},"scale":{"per":"attribute"}}`, false},
		{"a Defesa do escudo na resistência", "class-powers", `{"target":{"k":"resistance"},"scale":{"per":"shieldDefense"}}`, true},
		{"a Defesa do escudo no PV", "class-powers", `{"target":{"k":"maxPv"},"scale":{"per":"shieldDefense"}}`, false},
		{"o patamar no PM da origem", "origins", `{"target":{"k":"maxPm"},"scale":{"per":"patamar"}}`, true},
		{"o patamar na perícia", "origins", `{"target":{"k":"expertise"},"scale":{"per":"patamar"}}`, false},
		{"a Tormenta no poder da Tormenta", "tormenta-powers", `{"target":{"k":"defense"},"scale":{"per":"tormentaPowers"}}`, true},
		{"a Tormenta na raça", "race-defs", `{"target":{"k":"defense"},"scale":{"per":"tormentaPowers"}}`, false},
		{"a escala que ninguém conhece", "items", `{"target":{"k":"defense"},"scale":{"per":"nivel"}}`, false},
	} {
		var m writtenModifier
		if err := json.Unmarshal([]byte(c.written), &m); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := scaleIsRead(c.resource, m); got != c.want {
			t.Errorf("%s: a escala tem leitor = %t, want %t", c.name, got, c.want)
		}
	}
}

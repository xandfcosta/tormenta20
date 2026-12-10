package catalog_test

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"

	"t20engine/domain/catalog"
)

// AS LISTAS DE CRIAÇÃO LIDAS EM GO SÃO AS MESMAS DA LEITURA PELO JSON. O oráculo é a leitura que o catalog fazia
// antes: as listas do `options` decodificadas num mapa, e o id de cada linha de raça, origem e deus. Ele compara
// cada lista que a semente confere.
func TestTheCreationListsReadInGoMatchTheJSONReading(t *testing.T) {
	want := creationListsFromJSON(t)
	for _, kind := range []string{"races", "classes", "origins", "gods", "sizes"} {
		if len(want[kind]) == 0 {
			t.Fatalf("a leitura pelo JSON deu a lista %q vazia: o oráculo não compararia nada", kind)
		}
		if got := catalog.OptionList(kind); !reflect.DeepEqual(got, want[kind]) {
			t.Errorf("a lista %q lida em Go difere da leitura pelo JSON:\nGo   %v\nJSON %v", kind, got, want[kind])
		}
	}
}

func creationListsFromJSON(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := catalog.Options()
	if err != nil {
		t.Fatalf("ler o options: %v", err)
	}
	lists := map[string][]string{}
	_ = json.Unmarshal(raw, &lists) // as perícias são objetos, e o decode as recusa; as listas de nomes chegam
	lists["races"] = idsOfResource(t, "races")
	lists["origins"] = idsOfResource(t, "origins")
	lists["gods"] = idsOfResource(t, "gods")
	return lists
}

func idsOfResource(t *testing.T, resource string) []string {
	t.Helper()
	raw, ok := catalog.Resource(resource)
	if !ok {
		t.Fatalf("o recurso %s não existe", resource)
	}
	type row struct {
		ID string `json:"id"`
	}
	ids := []string{}
	var list []row
	if json.Unmarshal(raw, &list) == nil {
		for _, r := range list {
			if r.ID != "" {
				ids = append(ids, r.ID)
			}
		}
		return ids
	}
	var byKey map[string]row
	if err := json.Unmarshal(raw, &byKey); err != nil {
		t.Fatalf("o recurso %s não é lista nem mapa: %v", resource, err)
	}
	for key, r := range byKey {
		if r.ID != "" {
			ids = append(ids, r.ID)
			continue
		}
		ids = append(ids, key)
	}
	sort.Strings(ids)
	return ids
}

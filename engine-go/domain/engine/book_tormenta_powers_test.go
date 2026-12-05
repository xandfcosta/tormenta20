package engine

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// O motor pergunta aos poderes da Tormenta só duas coisas — quais ids são deles, e a arma natural dos que dão uma
// (p137) —, e a leitura em Go responde o que o JSON do recurso responderia.
func TestTheTormentaPowersFromTheBookAreWhatTheJSONGave(t *testing.T) {
	raw, ok := transcript.ResourceJSON("tormenta-powers")
	if !ok {
		t.Fatal("o transcript não tem o recurso tormenta-powers")
	}
	var byID map[string]struct {
		NaturalWeapon *NaturalWeapon `json:"naturalWeapon"`
	}
	if err := json.Unmarshal(raw, &byID); err != nil {
		t.Fatalf("tormenta-powers devia ser um mapa por id: %v", err)
	}
	wantIDs, wantWeapons := map[string]bool{}, map[string]NaturalWeapon{}
	for id, p := range byID {
		wantIDs[id] = true
		if p.NaturalWeapon != nil {
			wantWeapons[id] = *p.NaturalWeapon
		}
	}
	if len(wantWeapons) == 0 {
		t.Fatal("nenhum poder da Tormenta dá arma natural: a comparação não está medindo a arma")
	}
	ids, weapons := tormentaPowersFromBook()
	if !reflect.DeepEqual(ids, wantIDs) {
		t.Errorf("os ids da Tormenta lidos em Go (%d) diferem dos do JSON (%d)", len(ids), len(wantIDs))
	}
	if !reflect.DeepEqual(weapons, wantWeapons) {
		t.Errorf("as armas naturais lidas em Go diferem das do JSON:\nGo   %+v\nJSON %+v", weapons, wantWeapons)
	}
}

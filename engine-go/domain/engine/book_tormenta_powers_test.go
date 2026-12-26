package engine

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// O motor lê dos poderes da Tormenta o nome, a arma natural e os números (p136-137), e a leitura em Go responde o que o JSON
// do recurso responderia.
func TestTheTormentaPowersFromTheBookAreWhatTheJSONGave(t *testing.T) {
	raw, ok := transcript.ResourceJSON("tormenta-powers")
	if !ok {
		t.Fatal("o transcript não tem o recurso tormenta-powers")
	}
	var want map[string]tormentaPower
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("tormenta-powers devia ser um mapa por id: %v", err)
	}
	weapons, modified := 0, 0
	for _, p := range want {
		if p.NaturalWeapon != nil {
			weapons++
		}
		if len(p.Modifiers) > 0 {
			modified++
		}
	}
	if weapons == 0 || modified == 0 {
		t.Fatalf("a comparação não mede nada: %d com arma natural e %d com número", weapons, modified)
	}
	if got := tormentaPowersFromBook(); !reflect.DeepEqual(got, want) {
		t.Errorf("os poderes da Tormenta lidos em Go diferem dos do JSON:\nGo   %+v\nJSON %+v", got, want)
	}
}

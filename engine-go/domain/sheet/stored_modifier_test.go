package sheet

import (
	"encoding/json"
	"reflect"
	"testing"

	"t20engine/domain/engine"
)

// O modificador gravado vai e volta INTEIRO: os campos que o motor lê, e o `gained` que só a ficha lê. Um
// tipo que embutisse o do motor e esquecesse o `gained` perderia a contagem do bônus cumulativo (p42) na
// primeira reescrita da poça — em silêncio, porque o motor nunca o leu.
func TestTheStoredModifierKeepsEveryFieldOnTheWayBack(t *testing.T) {
	written := []StoredModifier{
		{Modifier: engine.Modifier{
			Target: engine.ModifierTarget{K: TempMpTarget}, Amount: 3, BonusType: "untyped", Dice: "1d6", Note: "PM temporários",
		}, Gained: 7},
		{Modifier: engine.Modifier{
			Target: engine.ModifierTarget{K: "displacement"}, Amount: -2, BonusType: "armor",
		}},
	}
	blob, err := json.Marshal(written)
	if err != nil {
		t.Fatalf("gravar: %v", err)
	}
	var read []StoredModifier
	if err := json.Unmarshal(blob, &read); err != nil {
		t.Fatalf("ler %s: %v", blob, err)
	}
	// O deslocamento é o alvo cuja unidade o motor converte (metros no fio, quadrados dentro): a volta tem de
	// desfazer a ida, e não converter duas vezes.
	if !reflect.DeepEqual(read, written) {
		t.Errorf("voltou %+v de %s; want %+v", read, blob, written)
	}
}

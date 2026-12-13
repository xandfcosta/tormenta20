package sheet

import (
	"encoding/json"
	"testing"

	"t20engine/domain/engine"
)

// O modificador gravado vai e volta INTEIRO: os campos que o motor lê, e o `gained` que só a ficha lê. Um
// tipo que embutisse o do motor e esquecesse o `gained` perderia a contagem do bônus cumulativo (p42) na
// primeira reescrita da poça — em silêncio, porque o motor nunca o leu.
func TestTheStoredModifierKeepsEveryFieldOnTheWayBack(t *testing.T) {
	written := []StoredModifier{
		{Modifier: engine.Modifier{
			Target: engine.ModifierTarget{K: TempMpTarget}, Amount: 3, BonusType: "untyped", Note: "PM temporários",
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
	if len(read) != 2 {
		t.Fatalf("leu %d modificadores de %s; want 2", len(read), blob)
	}
	if got := read[0]; got.Gained != 7 || got.Amount != 3 || got.Note != "PM temporários" || got.Target.K != TempMpTarget {
		t.Errorf("a poça voltou como %+v de %s", got, blob)
	}
	// O deslocamento é o alvo cuja unidade o motor converte (metros no fio, quadrados dentro): a volta tem de
	// desfazer a ida, e não converter duas vezes.
	if got := read[1]; got.Amount != -2 || got.Gained != 0 {
		t.Errorf("o deslocamento voltou como %+v de %s", got, blob)
	}
}

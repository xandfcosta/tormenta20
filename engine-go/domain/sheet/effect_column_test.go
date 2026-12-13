package sheet

import (
	"testing"

	"t20engine/domain/engine"
)

// A linha de efeito ativo chega ao motor com os modificadores já lidos, na unidade dele: a ficha guarda a
// lista tipada, e a passagem para o motor não relê texto nenhum. O deslocamento é o alvo cuja unidade muda
// (metros no fio, quadrados no motor), e é ele que prova que a conversão aconteceu uma vez só.
func TestTheActiveEffectReachesTheEngineAlreadyTyped(t *testing.T) {
	dto := CharacterDTO{ActiveEffects: []EffectDTO{{
		CatalogID: "class.barbaro.furia", Scope: "scene",
		Modifiers: []StoredModifier{
			{Modifier: engine.Modifier{Target: engine.ModifierTarget{K: "displacement"}, Amount: 2, BonusType: "untyped"}},
			{Modifier: engine.Modifier{Target: engine.ModifierTarget{K: TempMpTarget}, Amount: 3, BonusType: "untyped"}, Gained: 5},
		},
	}}}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		t.Fatal(err)
	}
	if len(ec.ActiveEffects) != 1 || len(ec.ActiveEffects[0].Modifiers) != 2 {
		t.Fatalf("o motor recebeu %+v", ec.ActiveEffects)
	}
	if got := ec.ActiveEffects[0].Modifiers[0]; got.Target.K != "displacement" || got.Amount != 2 {
		t.Errorf("o deslocamento chegou como %+v; want 2 quadrados", got)
	}
	if got := ec.ActiveEffects[0].Modifiers[1]; got.Amount != 3 {
		t.Errorf("a poça chegou como %+v; want 3", got)
	}
}

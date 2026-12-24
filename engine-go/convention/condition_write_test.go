package convention

import "testing"

// TODA ESCRITA DE CONDIÇÃO PASSA PELO FUNIL: o `sheet.Decision.ChangeConditions` decide os fatos, e só a mudança de linha
// deles grava a tabela.
//
// O que ele protege é o que uma condição DESFAZ ao entrar: a Inconsciente reverte a forma selvagem (p63), e a
// condição gravada por fora também não vira fato na linha do tempo do personagem. Um fato de condição montado
// fora do funil pularia essa decisão, e deixaria o druida desmaiado ainda na forma do animal, sem erro nenhum. A
// escrita por SQL à parte é do guarda do diário (`TestEveryProjectionWriteCommitsWithItsFact`), que reprova a
// projeção sem o fato.
func TestEveryConditionWriteGoesThroughTheFunnel(t *testing.T) {
	const funnelFile = "domain/sheet/conditions_write.go"
	conditionFacts := map[string]bool{"ConditionMarked": true, "ConditionCleared": true, "WildShapeReverted": true}

	measured, funnelBuilds := sweepForTheFactBuilders(t, conditionFacts, funnelFile, func(at, fact string) {
		t.Errorf("%s monta um %s fora do funil.\n"+
			"Decidir as condições por aqui pula o que uma delas desfaz ao entrar: a Inconsciente\n"+
			"reverte a forma selvagem (p63). Use o `sheet.Decision.ChangeConditions`, que decide os fatos.",
			at, fact)
	})

	if measured < 200 {
		t.Fatalf("o guarda leu só %d arquivos — ele está medindo a árvore errada", measured)
	}
	if funnelBuilds != len(conditionFacts) {
		t.Fatalf("o funil monta os fatos das condições %d vezes, e devia montar cada um uma vez: se ele parou de "+
			"decidir, este guarda estaria verde sobre uma ficha que não guarda condição", funnelBuilds)
	}
}

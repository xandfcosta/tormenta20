package engine

import "testing"

// "Reduções de custo de catalisadores acumulam com outras reduções de custo" (p160), e o piso de 1 PM continua (p226).
func TestTheCatalystCutStacksWithTheOthers(t *testing.T) {
	world := BookRuleset(primeBook(t))
	druid := attributeSumHero("Druida", 20, `["foco-em-magia"]`)
	druid.PowerChoices = `{"foco-em-magia":["bola-de-fogo"]}`
	at := SpellAt{Tradition: "divina", Spell: "bola-de-fogo"}
	focused := world.EffectsOf(druid, nil).SpellPmCost(6, 0, at)
	if focused >= 6 {
		t.Fatalf("o Foco em Magia não cortou nada (%d PM): a soma não seria medida", focused)
	}
	at.CatalystCut = -1
	if got := world.EffectsOf(druid, nil).SpellPmCost(6, 0, at); got != focused-1 {
		t.Errorf("com o Foco e o catalisador, %d PM; want %d", got, focused-1)
	}
	if got := world.EffectsOf(druid, nil).SpellPmCost(1, 0, at); got != 1 {
		t.Errorf("a magia de 1 PM saiu por %d; want o piso de 1", got)
	}
}

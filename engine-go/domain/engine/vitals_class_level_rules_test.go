package engine

import (
	"slices"
	"testing"
)

// "+1 ponto de mana por nível de ARCANISTA" (Poder Mágico, p38): os níveis das outras classes não contam, e a conta
// nível a nível põe cada ponto no nível de arcanista que o deu.
func TestAClassPowerThatGrowsWithLevelCountsOnlyItsClass(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ctx := VitalContext{
		Level:      4,
		Classes:    []ClassEntry{{ClassName: "Guerreiro", Level: 2}, {ClassName: "Arcanista", Level: 2}},
		AttrTotals: map[string]int{},
	}
	record := []string{"Guerreiro", "Arcanista", "Guerreiro", "Arcanista"}
	_, nextWarrior := world.NextLevelVitals(ctx, "Guerreiro")
	_, nextArcanist := world.NextLevelVitals(ctx, "Arcanista")
	ctx.PowerIDs = []string{"class.arcanista.poder-magico"}

	// Guerreiro 3 por nível, Arcanista 6 e mais 1 do poder.
	got := world.VitalLevelsFor(ctx, record)
	if want := []int{3, 7, 3, 7}; !slices.Equal(levelTotals(got.PM), want) {
		t.Errorf("PM por nível = %v, want %v", levelTotals(got.PM), want)
	}
	if pm := world.ComputeVitals(ctx).PmMax; pm != 20 {
		t.Errorf("PM máximo = %d, want 20: 6 do guerreiro, 12 do arcanista e 2 do Poder Mágico", pm)
	}
	if _, pm := world.NextLevelVitals(ctx, "Guerreiro"); pm.Total != nextWarrior.Total {
		t.Errorf("o próximo nível de guerreiro dá %d PM, want %d: o Poder Mágico não cresce com ele", pm.Total, nextWarrior.Total)
	}
	if _, pm := world.NextLevelVitals(ctx, "Arcanista"); pm.Total != nextArcanist.Total+1 {
		t.Errorf("o próximo nível de arcanista dá %d PM, want %d", pm.Total, nextArcanist.Total+1)
	}
}

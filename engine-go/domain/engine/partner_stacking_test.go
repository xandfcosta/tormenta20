package engine

import (
	"strings"
	"testing"
)

// PARCEIROS NÃO ACUMULAM ENTRE SI (p226): em cada número vale o maior bônus de parceiro, que soma com as outras fontes, e
// o que ficou de fora aparece na conta com o motivo.
func TestPartnersDoNotStackWithEachOther(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := druidWithCompanion(18, "fortao")
	ch.ClassPowers = "[]"
	alone := world.ComputeSheet(ch, nil)
	ch.ActiveEffects = []ActiveEffectRow{broughtBy(
		EffectPartner{Position: 1, Type: "guardiao", Tier: "iniciante"},
		EffectPartner{Position: 2, Type: "guardiao", Tier: "veterano"},
		EffectPartner{Position: 3, Type: "combatente", Tier: "iniciante"},
	)}
	sheet := world.ComputeSheet(ch, nil)
	if got := sheet.Defense.Total; got != alone.Defense.Total+3 {
		t.Errorf("com um guardião iniciante e um veterano a Defesa foi de %d a %d; want +3, a do maior (p226)", alone.Defense.Total, got)
	}
	effects := world.EffectsOf(ch, nil)
	defense := StatFor(effects, ModifierTarget{K: "defense"})
	if len(defense.Dropped) != 1 || !strings.Contains(defense.Dropped[0].Source, "guardião iniciante") || defense.Dropped[0].Note == "" {
		t.Errorf("a conta da Defesa deixou de fora %+v; want o guardião iniciante, com o motivo", defense.Dropped)
	}
	if attack := StatFor(effects, ModifierTarget{K: "attack", Scope: "all"}); attack.Total != 2 {
		t.Errorf("o combatente dá %d no ataque; want 2: ele não disputa com quem dá outro número", attack.Total)
	}
}

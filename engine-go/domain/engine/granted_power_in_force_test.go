package engine

import (
	"slices"
	"testing"
)

// O poder concedido SOMA enquanto a ficha pode tê-lo: o deus dela o dá, ou uma regra ligada da mesa empresta a lista
// do deus que o dá. Guardado sem isso, ele fica na ficha e não soma — é o que faz a regra que deixou de emprestar
// se resolver só com a ficha recalculada, sem apagar a escolha do jogador.
//
// O controle é a mesma ficha sem poder nenhum: sem ele, um +2 que viesse de outro lugar passaria pelo poder.
func TestAGrantedPowerCountsOnlyWhileTheSheetCanHaveIt(t *testing.T) {
	god := func(name string) *string { return &name }
	escamas := []string{"escamas-draconicas"} // de Kallyadranoch (p133): +2 na Defesa
	lends := TableRule{ID: "r1", Name: "Azgher empresta Kallyadranoch", Applies: EveryoneIn(),
		When:   []RuleCondition{{Kind: RuleOnDevotion, Value: "azgher"}},
		Effect: RuleEffect{Kind: RuleBorrowsPowers, God: "kallyadranoch"}}
	book := BookRuleset(primeBook(t))
	lending := RulesetOf(primeBook(t), Amendments{Rules: []TableRule{lends}})

	defense := func(world *Ruleset, ch Character) int {
		return StatFor(resolveInWorld(world.ActiveItemsFor(ch), nil), ModifierTarget{K: "defense"}).Total
	}
	for _, c := range []struct {
		name  string
		world *Ruleset
		god   *string
		want  int
	}{
		{"o deus da ficha dá", book, god("kallyadranoch"), 2},
		{"outro deus, sem regra", book, god("azgher"), 0},
		{"outro deus, com a regra que empresta", lending, god("azgher"), 2},
		{"sem deus", book, nil, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			bare := defense(c.world, Character{Level: 1, God: c.god})
			held := defense(c.world, Character{Level: 1, God: c.god, GodPowers: escamas})
			if got := held - bare; got != c.want {
				t.Errorf("Escamas Dracônicas guardada somou %d na Defesa, e devia somar %d", got, c.want)
			}
		})
	}
}

// godGranting é o deus que dá todos os poderes `ids`, para a ficha de teste que os guarda: sem o deus, eles não
// somam (`grantedPowersInForce`).
func godGranting(t *testing.T, ids ...string) *string {
	t.Helper()
	world := BookRuleset(primeBook(t))
	first := world.grantedPowerByID(ids[0])
	if first == nil {
		t.Fatalf("o poder concedido %q não está no catálogo", ids[0])
	}
	for _, god := range first.Gods {
		all := true
		for _, id := range ids[1:] {
			power := world.grantedPowerByID(id)
			all = all && power != nil && slices.Contains(power.Gods, god)
		}
		if all {
			return &god
		}
	}
	t.Fatalf("nenhum deus dá todos os poderes %v", ids)
	return nil
}

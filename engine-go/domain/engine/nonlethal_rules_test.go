package engine

import (
	"path/filepath"
	"testing"
)

// O DANO NÃO LETAL (p236), e ele é a única forma de dano que o motor trata de
// um jeito diferente do resto.
//
//	"Dano não letal conta para determinar quando você cai inconsciente, mas não
//	 para determinar quando você começa a sangrar ou morre. Efeitos de cura
//	 recuperam primeiro pontos de vida perdidos por dano não letal."
//
// São TRÊS regras numa frase, e cada uma puxa um lado diferente do mesmo
// número. O motor hoje não tem o conceito: nove verbetes do catálogo o citam —
// o encanto Piedosa, o Ataque Piedoso de Lena e de Thyatis, a Briga do
// lutador — e os nove viram dano comum.

// Os DOIS PRIMEIROS, na mesma queda de 12 para 0 PV: o não letal DERRUBA como o comum, e NÃO FAZ SANGRAR. O que
// sangra é a parte LETAL.
func TestTheFallToZeroAlwaysKnocksOutAndOnlyLethalDamageBleeds(t *testing.T) {
	for _, c := range []struct {
		name      string
		nonLethal int64
		bleeds    bool
	}{
		{"os 12 letais", 0, true},
		{"8 não letais e 4 letais: o PV letal ainda é 8", 8, false},
		{"os 12 não letais", 12, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			add, _ := DyingConditionChangeWith(12, 0, 12, c.nonLethal)
			if !temCondicao(add, ConditionUnconscious) {
				t.Errorf("a queda a 0 PV não derrubou: %v", add)
			}
			if got := temCondicao(add, ConditionBleeding); got != c.bleeds {
				t.Errorf("sangrando deu %v, want %v: %v", got, c.bleeds, add)
			}
		})
	}
}

// O TERCEIRO: ele NÃO MATA. O limiar da p236 é sobre o PV LETAL, e um herói de
// 12 PV morre em –10 (ou metade dos totais, o que for mais baixo).
func TestNonLethalDamageNeverKills(t *testing.T) {
	// 30 de dano, TODO não letal, num herói de 12 PV: ele está em –18, bem
	// abaixo do limiar, e não morreu.
	if got := VitalStateWith(-18, 12, 30, true); got == VitalDead {
		t.Errorf("30 de dano não letal matou um herói de 12 PV, e a p236 diz que " +
			"dano não letal não determina quando se morre")
	}
	// O CONTROLE: o mesmo –18 de dano LETAL mata.
	if got := VitalStateWith(-18, 12, 0, true); got != VitalDead {
		t.Fatalf("o controle já estava errado: –18 de dano letal num herói de 12 PV "+
			"deu %q, e o limiar é –10", got)
	}
}

// E A CURA PAGA O NÃO LETAL PRIMEIRO. Quatro de cura sobre 8 não letal + 4
// letal deixa o herói com 4 de dano LETAL e nenhum não letal.
func TestHealingPaysTheNonLethalFirst(t *testing.T) {
	naoLetal, letal := HealingSpends(4, 8, 4)
	if naoLetal != 4 || letal != 4 {
		t.Errorf("4 de cura sobre 8 não letal e 4 letal deixaram %d não letal e %d letal, "+
			"e a p236 manda pagar o não letal primeiro: 4 e 4", naoLetal, letal)
	}
	// E O QUE SOBRA desce no letal: 10 de cura paga os 8 e ainda tira 2 do letal.
	if naoLetal, letal := HealingSpends(10, 8, 4); naoLetal != 0 || letal != 2 {
		t.Errorf("10 de cura deixaram %d não letal e %d letal, e o esperado é 0 e 2",
			naoLetal, letal)
	}
	// E ela não cria PV do nada: 50 de cura zera os dois e não passa disso.
	if naoLetal, letal := HealingSpends(50, 8, 4); naoLetal != 0 || letal != 0 {
		t.Errorf("50 de cura deixaram %d não letal e %d letal, e os dois têm piso em zero",
			naoLetal, letal)
	}
}

func temCondicao(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

// A PIEDOSA FAZ TODO O DANO DA ARMA SER NÃO LETAL (p336).
//
//	"A arma causa +1d8 de dano, mas todo o dano causado é não letal."
//
// São DUAS metades, o +1d8 e o dano não letal, e a segunda é só da arma que tem o encanto: a adaga comum da
// outra mão continua letal.
func TestThePiedosaMakesOnlyItsOwnWeaponNonLethal(t *testing.T) {
	catalogs := primeBook(t)
	ptr := func(s string) *string { return &s }
	var oracle struct {
		Char Character `json:"char"`
	}
	readJSON(t, filepath.Join(mustWd(t), "..", "..", "parity", "bardo-versatil-nv7.json"), &oracle)
	cards := func(enchants ...string) map[string]WeaponCard {
		ch := oracle.Char
		ch.Items = []CharacterItem{
			{CatalogID: ptr("espada-longa"), Name: "Espada longa", Equipped: ptr("wielded"), Improvements: "[]", Enchants: enchants},
			{CatalogID: ptr("adaga"), Name: "Adaga", Equipped: ptr("wielded2"), Improvements: "[]"},
		}
		byName := map[string]WeaponCard{}
		for _, card := range BookRuleset(catalogs).ComputeWeaponCards(ch, map[string]bool{}) {
			byName[card.Name] = card
		}
		for _, name := range []string{"Espada longa", "Adaga"} {
			if _, ok := byName[name]; !ok {
				t.Fatalf("a ficha não tem a carta da %s, e o caso não a mede (cartas: %v)", name, byName)
			}
		}
		return byName
	}

	// O CONTROLE: a espada nua causa dano letal, como toda arma.
	if cards()["Espada longa"].NonLethal {
		t.Fatal("o controle já estava errado: uma espada longa sem encanto causa dano letal")
	}
	enchanted := cards("encanto-piedosa")
	sword := enchanted["Espada longa"]
	if !sword.NonLethal {
		t.Error("a espada Piedosa causa dano letal, e a p336 diz que TODO o dano dela é não letal")
	}
	if len(sword.ExtraDamage) != 1 || sword.ExtraDamage[0].Dice != "1d8" {
		t.Errorf("a espada Piedosa veio com as parcelas %+v, e a p336 diz +1d8", sword.ExtraDamage)
	}
	if enchanted["Adaga"].NonLethal {
		t.Error("a adaga comum ficou não letal pela Piedosa da espada da outra mão")
	}
}

// E O ATAQUE DIZ QUANTO FOI NÃO LETAL.
//
// TUDO, quando a arma é Piedosa: o livro diz "todo o dano causado", e isso
// inclui o bônus de Força e as parcelas dos outros encantos — a arma é que é
// piedosa, não um dos dados dela.
func TestTheAttackReportsHowMuchDamageWasNonLethal(t *testing.T) {
	weapon := aWeapon("1d8", 3, 20, 2, 5)
	weapon.NonLethal = true

	out, err := suggestedAttack(weapon, AttackTarget{Defense: 10}, 15, fixedDice(t, 6))
	if err != nil {
		t.Fatalf("resolver: %v", err)
	}
	if out.Damage != 9 {
		t.Fatalf("o controle já estava errado: 1d8 deu 6 mais 3 de bônus é 9, e veio %d",
			out.Damage)
	}
	if out.NonLethal != 9 {
		t.Errorf("o ataque com arma Piedosa causou %d de dano e disse que %d foi não "+
			"letal — a p336 diz que TODO o dano dela é", out.Damage, out.NonLethal)
	}

	// E A ARMA COMUM não reporta nada: o campo existe para o caso raro, e um
	// número onde não há regra faria a mesa procurar de onde ele saiu.
	comum, err := suggestedAttack(aWeapon("1d8", 3, 20, 2, 5), AttackTarget{Defense: 10}, 15, fixedDice(t, 6))
	if err != nil {
		t.Fatalf("resolver: %v", err)
	}
	if comum.NonLethal != 0 {
		t.Errorf("uma espada comum reportou %d de dano não letal", comum.NonLethal)
	}
}

// SANGRANDO SÓ SAI COM CURA: "qualquer efeito que cure pelo menos 1 PV" (p236). O mestre marca a condição em quem ainda
// está de pé, e gastar mana ou levar outra pancada não desfaz o que ele marcou.
func TestOnlyHealingStopsTheBleedingOfWhoIsStillUp(t *testing.T) {
	cases := []struct {
		what                     string
		before, after, nonLethal int64
		stops                    bool
	}{
		{"o PV não mudou", 8, 8, 0, false},
		{"levou dano e ficou de pé", 8, 5, 0, false},
		{"levou dano não letal e ficou de pé", 8, 5, 3, false},
		{"apagou de dano não letal", 8, 0, 8, false},
		{"foi curado", 5, 6, 0, true},
	}
	for _, c := range cases {
		add, drop := DyingConditionChangeWith(c.before, c.after, 12, c.nonLethal)
		if got := temCondicao(drop, ConditionBleeding); got != c.stops {
			t.Errorf("%s (%d → %d PV): tirar o Sangrando deu %v, want %v", c.what, c.before, c.after, got, c.stops)
		}
		if temCondicao(add, ConditionBleeding) {
			t.Errorf("%s (%d → %d PV) ligou o Sangrando: %v", c.what, c.before, c.after, add)
		}
	}
}

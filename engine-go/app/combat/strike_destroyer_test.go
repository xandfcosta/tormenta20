package combat

import (
	"slices"
	"testing"

	"t20engine/domain/engine"
)

// O DESTRUIDOR NO DANO ROLADO. Quem decide se a carta rola de novo os 1 e 2 é o motor
// (`destroyer_rules_test.go`); aqui se prende o que ESTA camada faz: a conta inteira é refeita com os dados da
// arma novos e os extras de antes, a partir da carta congelada, e a carta do mestre fica sabendo o que mudou.

// aGreatsword é um montante com o Destruidor e um dado de fogo a mais, que o Destruidor não alcança.
func aGreatsword() engine.WeaponCard {
	return engine.WeaponCard{Name: "Montante", Skill: "Luta", Damage: "2d6", DamageBonus: 3, Attack: 5,
		CritRange: 19, CritMult: 2, RerollsLowDice: true,
		ExtraDamage: []engine.ExtraDamage{{Dice: "1d6", Type: "fogo"}}}
}

// destroyerOnTheTable propõe o golpe do montante, o mestre diz acerto, e quem atacou rola o dano na mão.
func destroyerOnTheTable(t *testing.T, card engine.WeaponCard, damage ...int) duel {
	t.Helper()
	d := newDuel(Combatant{Weapons: []engine.WeaponCard{card}}, Combatant{Defense: 10})
	if out := d.proposes(t, heroStrike(15)); out.RerollsLowDice != card.RerollsLowDice {
		t.Errorf("o provisório saiu com RerollsLowDice %v, e a carta diz %v", out.RerollsLowDice, card.RerollsLowDice)
	}
	d.hits(t)
	d.rollsDamage(t, damage...)
	return d
}

func TestTheDestroyerRerollsTheWeaponOnesAndTwosAndRedoesTheDamage(t *testing.T) {
	// 2d6 (1, 6) + 1d6 de fogo (2) + 3. O 1 da arma se rola de novo; o 2 do fogo não, porque não é da arma.
	for _, c := range []struct {
		why  string
		hand []int
		want []int
	}{
		{"na mão", []int{5}, []int{5, 6}},
		{"no app", nil, []int{4, 6}}, // o dado do caso é 4
	} {
		d := destroyerOnTheTable(t, aGreatsword(), 1, 6, 2)
		out, err := d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, c.hand)
		if err != nil {
			t.Fatalf("%s: rolar de novo os 1 e 2: %v", c.why, err)
		}
		fire := 0
		for _, group := range out.ExtraDice {
			for _, value := range group.Dice {
				fire += value
			}
		}
		if !slices.Equal(out.Dice, c.want) || fire != 2 || !slices.Equal(out.DamageRerolledFrom, []int{1, 6}) {
			t.Errorf("%s: a arma ficou %v, o fogo %d e antes %v; want %v, o fogo 2 e antes [1 6]",
				c.why, out.Dice, fire, out.DamageRerolledFrom, c.want)
		}
		if want := c.want[0] + c.want[1] + 2 + 3; out.Damage != want {
			t.Errorf("%s: o dano refeito foi %d, want %d", c.why, out.Damage, want)
		}
	}
}

func TestTheDestroyerIsRefusedWhenItDoesNotApply(t *testing.T) {
	d := destroyerOnTheTable(t, aGreatsword(), 1, 6, 2)
	_, err := d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, []int{5, 5})
	wantRefusal(t, "dois dados digitados para um 1", err, "1 dado")
	if _, err := d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, nil); err != nil {
		t.Fatalf("rolar de novo: %v", err)
	}
	_, err = d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, nil)
	wantRefusal(t, "a segunda vez", err, "já")

	d = destroyerOnTheTable(t, aGreatsword(), 3, 6, 1)
	_, err = d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, nil)
	wantRefusal(t, "sem 1 nem 2 na arma (o 1 é do fogo)", err, "nenhum dado da arma")

	plain := aGreatsword()
	plain.RerollsLowDice = false
	d = destroyerOnTheTable(t, plain, 1, 6, 2)
	_, err = d.strike.RerollLowDamage(t.Context(), heroOwner, "player", 1, nil)
	wantRefusal(t, "a arma sem o Destruidor", err, "Destruidor")
}

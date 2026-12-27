package engine

import "testing"

// O EXTRA DO CRÍTICO VIAJA SEPARADO, e a razão é a MESA (ALE-436).
//
// O livro dá a um alvo "chance de ignorar o dano extra de acertos críticos e
// ataques furtivos" (o encanto Fortificado, p338; o aço-rubi, p166), e a
// decisão do dono é que o app INFORMA essa chance em vez de rolá-la. Para a
// frase do mestre ter o que tirar, o número precisa existir: um total de 21 não
// diz quanto dele veio do crítico.
//
// Os dados são FIXOS no caso — é o que separa "a conta está certa" de "o
// sorteio foi bonzinho".
func TestTheCriticalExtraTravelsAsItsOwnShare(t *testing.T) {
	for _, c := range []struct {
		name          string
		multiplier    int
		criticalBonus int
		d20           int
		dice          []int
		damage, extra int
	}{
		// O +3 de bônus não é extra: ele vale no acerto normal também (p231).
		{"o x2 acrescenta um dado, o de 5", 2, 0, 19, []int{8, 5}, 16, 5},
		{"o x3 acrescenta dois, o de 5 e o de 7", 3, 0, 20, []int{8, 5, 7}, 23, 12},
		// Fora do crítico o +10 da Dilacerante não existe (p336), e por isso ele é extra.
		{"o +10 que só existe no crítico é extra também", 2, 10, 19, []int{8, 5}, 26, 15},
		{"o acerto normal não tem extra", 2, 0, 18, []int{8}, 11, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			weapon := aWeapon("1d8", 3, 19, c.multiplier, 5)
			weapon.CriticalBonus = c.criticalBonus
			out, err := suggestedAttack(weapon, AttackTarget{Defense: 15}, c.d20, fixedDice(t, c.dice...))
			if err != nil {
				t.Fatalf("resolver: %v", err)
			}
			if out.Damage != c.damage || out.CriticalExtra != c.extra {
				t.Errorf("dano %d com %d de extra do crítico, want %d e %d", out.Damage, out.CriticalExtra, c.damage, c.extra)
			}
		})
	}
}

// A CHANCE DO ALVO VOLTA NO RESULTADO, e só quando há extra (ALE-436).
//
// O app INFORMA a chance e a mesa rola (decisão do dono). Anunciá-la num acerto
// normal mandaria o mestre rolar por nada: não há o que ignorar.
func TestTheTargetsChanceEchoesOnlyWhenThereIsExtraToIgnore(t *testing.T) {
	weapon := aWeapon("1d8", 3, 19, 2, 5)
	target := AttackTarget{Defense: 15, CritExtraIgnoreChance: 50}

	critico, err := suggestedAttack(weapon, target, 19, fixedDice(t, 8, 5))
	if err != nil {
		t.Fatalf("resolver: %v", err)
	}
	if critico.CritExtraIgnoreChance != 50 {
		t.Errorf("o crítico devolveu %d%% de chance, e o alvo tem 50%% (p338)",
			critico.CritExtraIgnoreChance)
	}
	normal, err := suggestedAttack(weapon, target, 18, fixedDice(t, 8))
	if err != nil {
		t.Fatalf("resolver: %v", err)
	}
	if normal.CritExtraIgnoreChance != 0 {
		t.Errorf("o acerto normal anuncia %d%% de ignorar um extra que não existe",
			normal.CritExtraIgnoreChance)
	}
}

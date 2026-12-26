package engine

import (
	"encoding/json"
	"testing"
)

// tormentaFillers são poderes da Tormenta que não dão número à ficha: eles só fazem os outros crescerem.
var tormentaFillers = []string{"sangue-acido", "fome-de-mana", "membros-estendidos", "cuspir-enxame"}

// withTormentaPowers é um guerreiro de 10º nível com `power` e `others` outros poderes da Tormenta.
func withTormentaPowers(t *testing.T, power string, others int) Character {
	t.Helper()
	blob, err := json.Marshal(append([]string{power}, tormentaFillers[:others]...))
	if err != nil {
		t.Fatalf("escrever os poderes: %v", err)
	}
	return Character{
		Level: 10, Classes: []CharacterClass{{ClassName: "Guerreiro", Level: 10}},
		ClassPowers: string(blob), PowerChoices: "{}", OriginChoices: "[]", RaceAttributeChoices: "{}",
	}
}

// OS PODERES DA TORMENTA que valem sempre somam na ficha, e crescem com os outros que ela tem (p136-137): a tabela dá o
// número com nenhum, um, dois e quatro outros.
func TestTheTormentaPowersGrowWithTheOthers(t *testing.T) {
	world := BookRuleset(primeBook(t))
	everyTwo, everyFour := [4]int{1, 1, 2, 3}, [4]int{1, 1, 1, 2}
	cases := []struct {
		power  string
		target ModifierTarget
		want   [4]int
	}{
		{"antenas", ModifierTarget{K: "expertise", Name: "Iniciativa"}, everyTwo},
		{"antenas", ModifierTarget{K: "expertise", Name: "Percepção"}, everyTwo},
		{"antenas", ModifierTarget{K: "expertise", Name: "Vontade"}, everyTwo},
		{"articulacoes-flexiveis", ModifierTarget{K: "expertise", Name: "Acrobacia"}, everyTwo},
		{"articulacoes-flexiveis", ModifierTarget{K: "expertise", Name: "Furtividade"}, everyTwo},
		{"articulacoes-flexiveis", ModifierTarget{K: "expertise", Name: "Reflexos"}, everyTwo},
		{"carapaca", ModifierTarget{K: "defense"}, everyTwo},
		{"maos-membranosas", ModifierTarget{K: "expertise", Name: "Atletismo"}, everyTwo},
		{"maos-membranosas", ModifierTarget{K: "expertise", Name: "Fortitude"}, everyTwo},
		{"maos-membranosas", ModifierTarget{K: "maneuver", Name: "agarrar"}, everyTwo},
		{"olhos-vermelhos", ModifierTarget{K: "expertise", Name: "Intimidação"}, everyTwo},
		{"corpo-aberrante", ModifierTarget{K: "damageStep", Scope: UnarmedScope}, everyFour},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "ácido"}, [4]int{2, 2, 4, 6}},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "eletricidade"}, [4]int{2, 2, 4, 6}},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "fogo"}, [4]int{2, 2, 4, 6}},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "frio"}, [4]int{2, 2, 4, 6}},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "luz"}, [4]int{2, 2, 4, 6}},
		{"pele-corrompida", ModifierTarget{K: "damageReduction", DamageType: "trevas"}, [4]int{2, 2, 4, 6}},
	}
	for _, maneuver := range ManeuversOfTheBook() {
		cases = append(cases, struct {
			power  string
			target ModifierTarget
			want   [4]int
		}{"legiao-aberrante", ModifierTarget{K: "maneuver", Name: maneuver, Scope: string(ManeuverDefense)}, everyTwo})
	}
	for _, c := range cases {
		for i, others := range []int{0, 1, 2, 4} {
			got := StatFor(world.EffectsOf(withTormentaPowers(t, c.power, others), nil), c.target).Total
			if got != c.want[i] {
				t.Errorf("%s com %d outros poderes dá %d em %s, e o livro dá %d (p136-137)", c.power, others, got, targetKey(c.target), c.want[i])
			}
		}
	}
}

// O DESARMADO de quem tem o Corpo Aberrante sobe um passo, de 1d3 para 1d4 (p136).
func TestTheAberrantBodyRaisesTheUnarmedDie(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for power, want := range map[string]string{"sangue-acido": "1d3", "corpo-aberrante": "1d4"} {
		ch := withTormentaPowers(t, power, 0)
		cards := world.ComputeWeaponCards(ch, nil)
		if got := cards[len(cards)-1]; got.Name != UnarmedName || got.Damage != want {
			t.Errorf("com %s, a carta %q dá %s, e devia ser o desarmado com %s", power, got.Name, got.Damage, want)
		}
	}
}

// O BÔNUS DE SITUAÇÃO não soma no total: ele aparece dizendo contra o quê, já com o número crescido (p137).
func TestTheSituationalTormentaBonusesSayAgainstWhat(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for power, against := range map[string]string{
		"mente-aberrante":  "contra: efeitos mentais",
		"legiao-aberrante": "contra: efeitos que têm você como alvo (não de área)",
	} {
		effects := world.EffectsOf(withTormentaPowers(t, power, 2), nil)
		if got := StatFor(effects, ModifierTarget{K: "resistance"}).Total; got != 0 {
			t.Errorf("%s soma %d em toda resistência, e só vale contra alguns efeitos", power, got)
		}
		found := false
		for _, c := range effects.Conditional {
			if c.Target.K == "resistance" && c.Note == against {
				found = true
				if c.Amount != 2 {
					t.Errorf("%s com dois outros poderes oferece %d, e o livro dá 2", power, c.Amount)
				}
			}
		}
		if !found {
			t.Errorf("%s não oferece o bônus %q: %+v", power, against, effects.Conditional)
		}
	}
}

// A DEFORMIDADE do lefou conta: cada bônus de perícia e o poder que um deles virou são poderes da Tormenta, menos para a
// perda de Carisma (p24).
func TestTheDeformityCountsAsTormentaPowers(t *testing.T) {
	world := BookRuleset(primeBook(t))
	defense, charisma := ModifierTarget{K: "defense"}, ModifierTarget{K: "attribute", Name: "charisma"}
	for name, picks := range map[string]string{
		"duas perícias":         `{"abilityPicks":{"lefou-deformidade":["Intimidação","Luta"]}}`,
		"uma perícia, um poder": `{"abilityPicks":{"lefou-deformidade":["Intimidação","sangue-acido"]}}`,
	} {
		ch := withTormentaPowers(t, "carapaca", 0)
		ch.Races = []CharacterRace{{Race: "lefou"}}
		without := world.EffectsOf(ch, nil)
		ch.RaceAttributeChoices = picks
		with := world.EffectsOf(ch, nil)
		if got := StatFor(with, defense).Total; got != 2 {
			t.Errorf("%s: a Carapaça dá %d, e com os dois da Deformidade ela dá 2 (p24, p136)", name, got)
		}
		if before, after := StatFor(without, charisma).Total, StatFor(with, charisma).Total; before != after {
			t.Errorf("%s: a Deformidade mudou o Carisma de %d para %d, e ela não conta para a perda (p24)", name, before, after)
		}
	}
}

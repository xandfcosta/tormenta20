package api

import (
	"testing"

	"t20engine/domain/engine"
)

// OS PODERES DA TORMENTA QUE CUSTAM 1 PM põem o número na ficha quando são usados, já crescido com os outros que ela tem
// (p136-137): com dois outros, +2; e o voo de 9m ganha 1,5m por cada outro.
func TestThePaidTormentaPowersPutTheirGrownNumberOnTheSheet(t *testing.T) {
	cases := []struct {
		power  string
		target engine.ModifierTarget
		want   int
	}{
		{"empunhadura-rubra", engine.ModifierTarget{K: "expertise", Name: "Luta"}, 2},
		{"visco-rubro", engine.ModifierTarget{K: "damage", Scope: "melee"}, 2},
		{"asas-insetoides", engine.ModifierTarget{K: "flySpeed"}, 8},
	}
	for _, c := range cases {
		f, id := barbaro(t, 12)
		choiceCom(t, f, id, `["`+c.power+`","sangue-acido","fome-de-mana"]`, `[]`)
		before := statOf(t, f, id, c.target)
		if before != 0 {
			t.Fatalf("a ficha já tem %d em %+v antes do gesto: o caso não mede o poder", before, c.target)
		}
		if refusal := powerCommand(t, f, id, "usa/"+c.power, ""); refusal != "" {
			t.Fatalf("usar %s foi recusado: %q", c.power, refusal)
		}
		if got := statOf(t, f, id, c.target); got != c.want {
			t.Errorf("%s com dois outros poderes deu %d, e o livro dá %d (p136-137)", c.power, got, c.want)
		}
	}
}

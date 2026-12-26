package engine

import "testing"

// A parte de Arma do material é da arma feita dele (p167). No escudo e na armadura ela melhorava a espada da outra mão: o
// escudo de mitral dava margem de ameaça, e o de matéria vermelha, 1d6 de dano.
func TestTheWeaponPartOfTheMaterialStaysOnTheWeaponMadeOfIt(t *testing.T) {
	world := BookRuleset(primeBook(t))
	swordBeside := func(host, slot, material string) WeaponCard {
		ch := wielding(attributeSumHero("Guerreiro", 5, `[]`), "espada-longa")
		if host == "" {
			ch.Items[0].Material = &material
		} else {
			ch.Items = append(ch.Items, CharacterItem{CatalogID: &host, Name: host, Quantity: 1, Equipped: &slot, Material: &material})
		}
		return cardAttack(t, world, ch, "espada-longa")
	}
	for _, c := range []struct {
		host, slot string
		crit, dice int
	}{{"", "", 18, 1}, {"escudo-leve", "wielded", 19, 0}, {"armadura-completa", "vested", 19, 0}, {"cetro-elemental", "wielded", 19, 0}} {
		if got := swordBeside(c.host, c.slot, "material-mitral").CritRange; got != c.crit {
			t.Errorf("com o mitral em %q, a espada ameaça a partir de %d; o livro dá %d", c.host, got, c.crit)
		}
		if got := len(swordBeside(c.host, c.slot, "material-materia-vermelha").ExtraDamage); got != c.dice {
			t.Errorf("com a matéria vermelha em %q, a espada tem %d dado(s) a mais; o livro dá %d", c.host, got, c.dice)
		}
	}
}

package engine

import (
	"encoding/json"
	"testing"
)

// O esotérico também se faz de material especial (p166). A madeira tollon dá +2 em resistência a magia ao "Escudo e
// Esotérico" (p167), e a parte de Arma dos outros não vale nele: o cajado de adamante não muda a espada.
func TestTheMaterialOfTheEsotericGivesOnlyTheEsotericPart(t *testing.T) {
	world := BookRuleset(primeBook(t))
	mageWith := func(material string) Character {
		ch := wielding(attributeSumHero("Arcanista", 5, `[]`), "espada-longa")
		id, slot := "cetro-elemental", "wielded"
		wand := CharacterItem{CatalogID: &id, Name: "Cetro elemental", Quantity: 1, Equipped: &slot}
		if material != "" {
			wand.Material = &material
		}
		ch.Items = append(ch.Items, wand)
		return ch
	}
	againstMagic := func(ch Character) int {
		total := 0
		for _, offered := range resolveInWorld(world.ActiveItemsFor(ch), nil).Conditional {
			if offered.Target.K == "resistance" {
				total += offered.Amount
			}
		}
		return total
	}
	if got := againstMagic(mageWith("material-madeira-tollon")) - againstMagic(mageWith("")); got != 2 {
		t.Errorf("o cetro de madeira tollon deu %+d contra magia; o livro dá +2", got)
	}
	written := func(ch Character) string {
		raw, err := json.Marshal(struct {
			Sheet ComputedSheet
			Cards []WeaponCard
		}{world.ComputeSheet(ch, nil), world.ComputeWeaponCards(ch, nil)})
		if err != nil {
			t.Fatalf("escrever a ficha: %v", err)
		}
		return string(raw)
	}
	plain := written(mageWith(""))
	for _, material := range []string{"material-aco-rubi", "material-adamante", "material-gelo-eterno", "material-mitral"} {
		if written(mageWith(material)) != plain {
			t.Errorf("o cetro de %s mudou a conta da ficha, e o efeito dele no esotérico é da magia, que o mestre aplica", material)
		}
	}
}

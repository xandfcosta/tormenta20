package engine

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// itemsFromBook são os itens do livro na forma do motor: o que eles somam na ficha, a arma, o encanto que
// cobra PM no golpe e, no item composto, de que base, material, melhorias e encantos ele é feito. Toda
// lista é copiada, para o motor nunca escrever no livro compilado.
func itemsFromBook() []CatalogItem {
	out := make([]CatalogItem, len(transcript.Items))
	for i, item := range transcript.Items {
		out[i] = CatalogItem{
			ID:        item.ID,
			Name:      item.Name,
			Category:  item.Category,
			Equip:     item.Equip,
			Slots:     item.Slots,
			AppliesTo: bookStrings(item.AppliesTo),
			Modifiers: ModifiersFromBook(item.Modifiers),
			SkillTies: slices.Clone(item.SkillTies),
			Esoteric:  item.Esoteric,
		}
		if item.Weapon != nil {
			weapon := *item.Weapon
			weapon.Traits = slices.Clone(weapon.Traits)
			out[i].Weapon = &weapon
		}
		if c := item.ComposedOf; c != nil {
			out[i].ComposedOf = &Composition{
				Base:         c.Base,
				Material:     c.Material,
				Improvements: bookStrings(c.Improvements),
				Enchants:     bookStrings(c.Enchants),
			}
		}
		if b := item.Boost; b != nil {
			boost := &ItemBoost{
				PM:           b.PM,
				Modifiers:    ModifiersFromBook(b.Modifiers),
				HitPointCost: b.HitPointCost,
				AgainstOneOf: bookStrings(b.AgainstOneOf),
			}
			if b.Instead != nil {
				instead := *b.Instead
				instead.SaveAttributes = slices.Clone(instead.SaveAttributes)
				boost.Instead = &instead
			}
			out[i].Boost = boost
		}
	}
	return out
}

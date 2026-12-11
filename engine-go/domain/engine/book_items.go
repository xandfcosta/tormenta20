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
			BookPage:  item.BookPage,
		}
		if item.Partner != nil {
			partner := *item.Partner
			partner.Types = slices.Clone(partner.Types)
			out[i].Partner = &partner
		}
		if item.Weapon != nil {
			weapon := *item.Weapon
			weapon.Traits = slices.Clone(weapon.Traits)
			out[i].Weapon = &weapon
		}
		out[i].ComposedOf = CompositionFromBook(item.ComposedOf)
		out[i].Boost = ItemBoostFromBook(item.Boost)
	}
	return out
}

// CompositionFromBook converte o item composto do livro — a base, o material, as melhorias e os encantos — na
// forma do motor, com as listas copiadas; nil continua nil. O book o chama também, para os dois lerem a mesma
// composição.
//
// Exemplo: `CompositionFromBook(item.ComposedOf)` dá a receita de um item composto, como o machado de guerra de
// gelo eterno com dois encantos.
func CompositionFromBook(c *transcript.ItemComposition) *Composition {
	if c == nil {
		return nil
	}
	return &Composition{
		Base:         c.Base,
		Material:     c.Material,
		Improvements: bookStrings(c.Improvements),
		Enchants:     bookStrings(c.Enchants),
	}
}

// ItemBoostFromBook converte o encanto que cobra PM no golpe na forma do motor: os modificadores passam pela
// porta das unidades, e a alternativa é copiada; nil continua nil. O book o chama também.
//
// Exemplo: `ItemBoostFromBook(item.Boost)` dá o que o golpe ganha ao pagar o PM.
func ItemBoostFromBook(b *transcript.ItemBoost) *ItemBoost {
	if b == nil {
		return nil
	}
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
	return boost
}

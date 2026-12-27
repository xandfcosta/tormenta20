package book

import (
	"slices"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// itemsFromTranscript são os itens do livro na forma da tela, direto em Go. A composição e o aprimoramento
// passam pela conversão do motor, para os dois lerem o mesmo item.
func itemsFromTranscript() []Item {
	out := make([]Item, len(transcript.Items))
	for i, it := range transcript.Items {
		item := Item{
			ID:           it.ID,
			Name:         it.Name,
			Category:     it.Category,
			Price:        it.Price,
			PriceByItem:  engine.CopyOf(it.PriceByItem),
			Slots:        it.Slots,
			BookPage:     it.BookPage,
			Equip:        it.Equip,
			Hands:        it.Hands,
			Esoteric:     it.Esoteric,
			AppliesTo:    cloneOrNil(it.AppliesTo),
			Armor:        engine.CopyOf(it.Armor),
			Shield:       engine.CopyOf(it.Shield),
			Consumable:   consumableFromTranscript(it.Consumable),
			Modifiers:    engine.ModifiersFromBook(it.Modifiers),
			SkillTies:    cloneOrNil(it.SkillTies),
			PowerChanges: cloneOrNil(it.PowerChanges),
			RollMin:      it.RollMin,
			RollMax:      it.RollMax,
			Artifact:     it.Artifact,
			CountsAs:     it.CountsAs,
			Requires:     it.Requires,
			FitsOnly:     it.FitsOnly.Copy(),
			ComposedOf:   engine.CompositionFromBook(it.ComposedOf),
			Boost:        engine.ItemBoostFromBook(it.Boost),
			Description:  it.Description,
			Partner:      it.Partner.Copy(),
		}
		if w := it.Weapon; w != nil {
			item.Weapon = &Weapon{
				Hand:      w.Hand,
				Damage:    w.Damage,
				CritRange: w.CritRange,
				CritMult:  w.CritMult,
				Type:      w.Type,
				Purpose:   w.Purpose,
				Traits:    slices.Clone(w.Traits),
			}
		}
		out[i] = item
	}
	return out
}

func consumableFromTranscript(c *transcript.Consumable) *Consumable {
	if c == nil {
		return nil
	}
	consumable := &Consumable{
		Scope:       c.Scope,
		Modifiers:   slices.Clone(c.Modifiers),
		OncePerDay:  c.OncePerDay,
		Spell:       c.Spell,
		Kind:        c.Kind,
		Augment:     c.Augment,
		Dose:        engine.CopyOf(c.Dose),
		Poison:      engine.CopyOf(c.Poison),
		MundaneCure: c.MundaneCure,
		Catalyst:    engine.CopyOf(c.Catalyst),
	}
	if c.Instant != nil {
		consumable.Instant = &ImmediateGain{HP: engine.CopyOf(c.Instant.HP), MP: engine.CopyOf(c.Instant.MP)}
	}
	return consumable
}

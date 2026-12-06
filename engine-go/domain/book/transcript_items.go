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
			Slots:        it.Slots,
			BookPage:     it.BookPage,
			Equip:        it.Equip,
			Hands:        it.Hands,
			AppliesTo:    cloneOrNil(it.AppliesTo),
			Armor:        armorFromTranscript(it.Armor),
			Shield:       armorFromTranscript(it.Shield),
			Consumable:   consumableFromTranscript(it.Consumable),
			Modifiers:    engine.ModifiersFromBook(it.Modifiers),
			SkillTies:    cloneOrNil(it.SkillTies),
			PowerChanges: cloneOrNil(it.PowerChanges),
			RollMin:      it.RollMin,
			RollMax:      it.RollMax,
			Artifact:     it.Artifact,
			CountsAs:     it.CountsAs,
			Requires:     it.Requires,
			ComposedOf:   engine.CompositionFromBook(it.ComposedOf),
			Boost:        engine.ItemBoostFromBook(it.Boost),
			Description:  it.Description,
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

func armorFromTranscript(a *transcript.ArmorStats) *Armor {
	if a == nil {
		return nil
	}
	return &Armor{Defense: a.Defense, Penalty: a.Penalty, Heavy: a.Heavy}
}

func consumableFromTranscript(c *transcript.Consumable) *Consumable {
	if c == nil {
		return nil
	}
	consumable := &Consumable{
		Scope:       c.Scope,
		Spell:       c.Spell,
		Kind:        c.Kind,
		Augment:     c.Augment,
		Dose:        engine.CopyOf(c.Dose),
		Poison:      engine.CopyOf(c.Poison),
		MundaneCure: c.MundaneCure,
	}
	if c.Instant != nil {
		consumable.Instant = &ImmediateGain{HP: gainRollFromTranscript(c.Instant.HP), MP: gainRollFromTranscript(c.Instant.MP)}
	}
	return consumable
}

func gainRollFromTranscript(r *transcript.RecoveryDice) *GainRoll {
	if r == nil {
		return nil
	}
	return &GainRoll{Dice: r.Dice, Bonus: r.Bonus}
}

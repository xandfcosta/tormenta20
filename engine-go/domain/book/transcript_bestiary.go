package book

import (
	"slices"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/creature"
	"t20engine/domain/engine"
)

// creaturesFromTranscript são as criaturas do Capítulo 7 na forma da ficha de ameaça, direto em Go: a linha de
// estatísticas, os atributos, os ataques, as perícias e as habilidades especiais.
func creaturesFromTranscript() []Entry {
	out := make([]Entry, len(transcript.Bestiary))
	for i, c := range transcript.Bestiary {
		entry := Entry{
			ID:               c.ID,
			Name:             c.Name,
			ND:               c.ND,
			Kind:             c.Type,
			Size:             c.Size,
			HP:               c.HP,
			Defense:          c.Defense,
			Initiative:       c.Initiative,
			Perception:       c.Perception,
			Fortitude:        c.Fortitude,
			Reflex:           c.Reflexes,
			Will:             c.Will,
			Speed:            c.Displacement,
			Strength:         engine.CopyOf(c.Strength),
			Dexterity:        &c.Dexterity,
			Constitution:     &c.Constitution,
			Intelligence:     engine.CopyOf(c.Intelligence),
			Wisdom:           &c.Wisdom,
			Charisma:         &c.Charisma,
			SpecialAbilities: slices.Clone(c.SpecialAbilities),
			Equipment:        c.Equipment,
			Treasure:         c.Treasure,
			BookPage:         c.BookPage,
		}
		// O PM 0 não chega ao JSON (`omitempty`), e a ficha de ameaça o lê como "sem PM".
		if c.PM != 0 {
			entry.PM = &c.PM
		}
		if c.Attacks != nil {
			entry.Attacks = make([]creature.Attack, len(c.Attacks))
		}
		for j, a := range c.Attacks {
			entry.Attacks[j] = creature.Attack{Name: a.Name, AttackBonus: a.AttackBonus, Damage: a.Damage, Special: a.Special, Ranged: a.Ranged}
		}
		if c.Skills != nil {
			entry.Skills = make([]creature.Skill, len(c.Skills))
		}
		for j, s := range c.Skills {
			entry.Skills[j] = creature.Skill{Name: s.Name, Bonus: s.Bonus, Note: s.Note}
		}
		out[i] = entry
	}
	return out
}

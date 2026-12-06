package book

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// spellsFromTranscript são as magias do livro, por id, direto em Go.
func spellsFromTranscript() map[string]Spell {
	out := make(map[string]Spell, len(transcript.Spells))
	for _, s := range transcript.Spells {
		spell := Spell{
			ID:             s.ID,
			Name:           s.Name,
			Circle:         s.Circle,
			School:         s.School,
			Execution:      s.Execution,
			Range:          s.Range,
			Targeting:      s.Targeting,
			Duration:       s.Duration,
			SaveType:       s.SaveType,
			DurationNote:   s.DurationNote,
			DurationText:   s.DurationText,
			ExecutionNote:  s.ExecutionNote,
			RangeNote:      s.RangeNote,
			ResistanceNote: s.ResistanceNote,
			BaseEffect:     s.BaseEffect,
			Classes:        slices.Clone(s.Classes),
			BookPage:       s.BookPage,
			Rolls:          cloneOrNil(s.Rolls),
			TurnRoll:       copyOrNil(s.TurnRoll),
			Actions:        copyOrNil(s.Actions),
			Lingering:      copyOrNil(s.Lingering),
		}
		if s.Resistance != nil {
			spell.Resistance = *s.Resistance
		}
		if s.Augments != nil {
			spell.Augments = make([]SpellAugment, len(s.Augments))
		}
		for i := range s.Augments {
			spell.Augments[i] = *spellAugmentFromTranscript(&s.Augments[i])
		}
		if s.Buff != nil {
			spell.Buff = &SpellBuff{DefaultScope: s.Buff.DefaultScope, Modifiers: slices.Clone(s.Buff.Modifiers)}
		}
		out[s.ID] = spell
	}
	return out
}

// copyOrNil devolve uma cópia do valor apontado, para quem lê não alcançar o livro por um ponteiro.
func copyOrNil[T any](v *T) *T {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

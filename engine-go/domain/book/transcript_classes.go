package book

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// classesFromTranscript são as classes do livro (p36-84) no que a tela lê delas, direto em Go: o nome, a página, as
// proficiências e o que a conjuradora destrava. O resto do `Class` (as perícias, os poderes) é derivado de outros
// catálogos pelo `ClassesWithKnownExpertises`.
func classesFromTranscript() []Class {
	out := make([]Class, len(transcript.Classes))
	for i, c := range transcript.Classes {
		out[i] = Class{
			ID:            c.ID,
			Name:          c.Name,
			BookPage:      c.BookPage,
			Proficiencies: slices.Clone(c.Proficiencies),
			Spellcasting:  spellProgressionFromTranscript(c.Spellcasting),
		}
	}
	return out
}

// spellProgressionFromTranscript copia o nível em que cada círculo abre, com o nulo de "nunca chega lá" intacto.
func spellProgressionFromTranscript(s *transcript.Spellcasting) *SpellProgression {
	if s == nil {
		return nil
	}
	progression := &SpellProgression{List: s.List, MaxCircle: s.MaxCircle}
	if s.UnlockLevel != nil {
		progression.UnlockLevel = make(map[string]*int, len(s.UnlockLevel))
	}
	for _, e := range s.UnlockLevel {
		var level *int
		if e.Value != nil {
			v := *e.Value
			level = &v
		}
		progression.UnlockLevel[e.Key] = level
	}
	return progression
}

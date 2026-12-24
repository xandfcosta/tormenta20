package book

import (
	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// Os conversores da escolha, do pré-requisito e do aprimoramento do livro para a forma da tela. Eles servem a
// todo leitor de poder que lê o livro em Go, e deixam ausente o que o JSON omite: lista vazia vira nil, e o
// número zero que a tela lê como ponteiro também.

func powerChoiceFromTranscript(c *transcript.PowerChoice) *PowerChoice {
	if c == nil {
		return nil
	}
	choice := &PowerChoice{
		Kind:                 c.Kind,
		Label:                c.Label,
		Repeatable:           c.Repeatable,
		CountAttribute:       c.CountAttribute,
		Count:                c.Count,
		SwapFor:              c.SwapFor,
		CountLevels:          cloneOrNil(c.CountLevels),
		Exclude:              cloneOrNil(c.Exclude),
		RequiresProficiency:  c.RequiresProficiency,
		AmongPicksOf:         c.AmongPicksOf,
		PairsWith:            c.PairsWith,
		GrantsSpellAttribute: c.GrantsSpellAttribute,
	}
	for _, o := range c.Options {
		choice.Options = append(choice.Options, PowerChoiceOption{ID: o.ID, Name: o.Name, Note: o.Note, MinLevel: o.MinLevel})
	}
	return choice
}

func prerequisitesFromTranscript(prereqs []transcript.Prerequisite) []PowerPrerequisite {
	var out []PowerPrerequisite
	for _, p := range prereqs {
		out = append(out, PowerPrerequisite{
			Kind:        p.Kind,
			ID:          p.ID,
			IDs:         cloneOrNil(p.IDs),
			Expertise:   p.Expertise,
			Attr:        p.Attr,
			Min:         p.Min,
			Label:       p.Label,
			Description: p.Description,
		})
	}
	return out
}

func spellAugmentFromTranscript(a *transcript.SpellAugment) *SpellAugment {
	if a == nil {
		return nil
	}
	augment := &SpellAugment{
		PmCost:          a.PMCost,
		Kind:            a.Kind,
		Description:     a.Description,
		WhenPicked:      a.WhenPicked,
		Exclusive:       a.Exclusive,
		Cantrip:         a.Cantrip,
		ClassOnly:       a.ClassOnly,
		ReplacesTheBuff: a.ReplacesTheBuff,
		Execution:       a.Execution,
		Adds:            cloneOrNil(a.Adds),
		Rolls:           cloneOrNil(a.Rolls),
		ChangesTheRoll:  a.ChangesTheRoll,
		Charges:         a.Charges,
		ManeuverBonus:   a.ManeuverBonus,
		LingerAdds:      cloneOrNil(a.LingerAdds),
		Partner:         engine.CopyOf(a.Partner),
	}
	// O círculo 0 não chega ao JSON (`omitempty`), e a tela o lê como "não exige".
	if a.RequiresCircle != 0 {
		circle := a.RequiresCircle
		augment.RequiresCircle = &circle
	}
	if a.Sustains != nil {
		sustains := *a.Sustains
		augment.Sustains = &sustains
	}
	if a.Actions != nil {
		actions := *a.Actions
		augment.Actions = &actions
	}
	return augment
}

// cloneOrNil copia a lista do livro, para a tela não escrever no valor compilado; a vazia vira nil, como o
// JSON a omite.
func cloneOrNil[T any](s []T) []T {
	if len(s) == 0 {
		return nil
	}
	return append([]T(nil), s...)
}

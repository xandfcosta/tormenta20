package engine

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// A conversão do modificador que os leitores do livro em Go usam (`book_<recurso>.go`): neles o valor do
// `transcript` vira o tipo do motor, sem a ida e volta pelo JSON.
// Por que as cópias de tipo continuam, e o JSON do `Modifier` também, está em "A FRONTEIRA JSON do `Modifier`",
// no `catalog.md`.

// ModifierTargetFromBook é o alvo de um modificador do livro na forma do motor. O book o chama também, para o
// alvo do acúmulo de uma ativação.
//
// Exemplo: `ModifierTargetFromBook(transcript.ModifierTarget{Kind: "maneuver", Name: "derrubar"})` mira a manobra
// Derrubar.
func ModifierTargetFromBook(t transcript.ModifierTarget) ModifierTarget {
	return ModifierTarget{
		K:              t.Kind,
		Name:           t.Name,
		Attribute:      t.Attribute,
		Scope:          t.Scope,
		School:         t.School,
		Tradition:      t.Tradition,
		Range:          t.Range,
		Spell:          t.Spell,
		ResistanceTest: t.ResistanceTest,
		DamageType:     t.DamageType,
	}
}

// modifierFromBook é o modificador do livro na forma do motor, com o `amount` na unidade dele
// (`amountInEngineUnits`), como o `Modifier.UnmarshalJSON` faz.
//
//	mod := modifierFromBook(transcript.PartnerTypes[0].Tiers[0].Modifiers[0])
func modifierFromBook(m transcript.Modifier) Modifier {
	target := ModifierTargetFromBook(m.Target)
	out := Modifier{
		Target:            target,
		Amount:            amountInEngineUnits(target, m.Amount),
		Dice:              m.Dice,
		FromChoice:        m.FromChoice,
		BonusType:         m.BonusType,
		Note:              m.Note,
		AppliesToCategory: bookStrings(m.AppliesToCategory),
		StacksWith:        bookStrings(m.StacksWith),
		StacksWithAll:     m.StacksWithAll,
		RaisesItem:        m.RaisesItem,
	}
	if c := m.Condition; c != nil {
		out.Condition = &ModifierCondition{
			C: c.Kind, Type: c.Type, Trait: c.Trait, Note: c.Note, Flag: c.Flag, Flags: bookStrings(c.Flags),
			Label: c.Label, Ends: c.Ends, Requires: bookStrings(c.Requires), Unless: bookStrings(c.Unless),
		}
	}
	if s := m.Scale; s != nil {
		out.Scale = &VitalScale{
			Per: s.Per, Step: s.Step, Round: s.Round, Attribute: s.Attribute, Cap: s.Cap, Min: s.Min,
			RepeatBonus: s.RepeatBonus, Each: s.Each,
		}
	}
	if f := m.Factor; f != nil {
		out.Factor = &Ratio{Num: f.Num, Den: f.Den}
	}
	return out
}

// ModifiersFromBook converte a lista inteira, e a deixa ausente ou vazia como o livro a escreveu: o campo
// que o JSON omite quando vazio chega nil, e o `modifiers` do item, que ele escreve sempre, chega vazio. É a
// porta única da conversão de unidade: o `book` também a usa quando lê o livro em Go.
//
//	mods := engine.ModifiersFromBook(transcript.GeneralPowers[0].Modifiers)
func ModifiersFromBook(mods []transcript.Modifier) []Modifier {
	if mods == nil {
		return nil
	}
	out := make([]Modifier, len(mods))
	for i, m := range mods {
		out[i] = modifierFromBook(m)
	}
	return out
}

// bookStrings copia a lista do livro, para o motor não escrever no valor compilado. Como o ModifiersFromBook,
// ela fica ausente ou vazia como o livro a escreveu.
func bookStrings(s []string) []string {
	return slices.Clone(s)
}

// CopyOf copia o valor apontado, para quem lê o livro compilado nunca escrever nele; nil continua nil. Serve aos
// tipos do livro usados como estão e que não carregam lista: a cópia é rasa.
//
// Exemplo: `CopyOf(s.TurnRoll)` devolve um *SpellTurnRoll novo, ou nil se a magia não tem teste por turno.
func CopyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

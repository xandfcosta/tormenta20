package engine

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// Os leitores do livro em Go: o valor do `transcript` vira o tipo do motor aqui, sem a ida e volta pelo JSON.
// Por que as cópias de tipo continuam, e o JSON do `Modifier` também, está em "A FRONTEIRA JSON do `Modifier`",
// no `catalog.md`.

// modifierFromBook é o modificador do livro na forma do motor, com o `amount` na unidade dele
// (`amountInEngineUnits`), como o `Modifier.UnmarshalJSON` faz.
//
//	mod := modifierFromBook(transcript.PartnerTypes[0].Tiers[0].Modifiers[0])
func modifierFromBook(m transcript.Modifier) Modifier {
	target := ModifierTarget{
		K:              m.Target.Kind,
		Name:           m.Target.Name,
		Attribute:      m.Target.Attribute,
		Scope:          m.Target.Scope,
		School:         m.Target.School,
		Tradition:      m.Target.Tradition,
		Range:          m.Target.Range,
		Spell:          m.Target.Spell,
		ResistanceTest: m.Target.ResistanceTest,
		DamageType:     m.Target.DamageType,
	}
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
			RepeatBonus: s.RepeatBonus,
		}
	}
	if f := m.Factor; f != nil {
		out.Factor = &Ratio{Num: f.Num, Den: f.Den}
	}
	return out
}

// modifiersFromBook converte a lista inteira; a lista vazia vira nil, como no JSON, que a omite.
func modifiersFromBook(mods []transcript.Modifier) []Modifier {
	if len(mods) == 0 {
		return nil
	}
	out := make([]Modifier, len(mods))
	for i, m := range mods {
		out[i] = modifierFromBook(m)
	}
	return out
}

// bookStrings copia a lista do livro, para o motor não escrever no valor compilado; vazia vira nil, como no JSON.
func bookStrings(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return slices.Clone(s)
}

// partnerTypesFromBook são os tipos de parceiro do livro (p260-262) na forma do motor.
func partnerTypesFromBook() []PartnerType {
	out := make([]PartnerType, len(transcript.PartnerTypes))
	for i, kind := range transcript.PartnerTypes {
		// A espécie que usa os números de outra (o pônei, p262) não tem patamar próprio, e fica nil como no livro.
		var tiers []PartnerTier
		for _, tier := range kind.Tiers {
			tiers = append(tiers, PartnerTier{
				Tier:       tier.Tier,
				Modifiers:  modifiersFromBook(tier.Modifiers),
				Unmodeled:  tier.Unmodeled,
				LandMetres: tier.LandMetres,
				FlyMetres:  tier.FlyMetres,
				Unrideable: tier.Unrideable,
			})
		}
		out[i] = PartnerType{ID: kind.ID, Name: kind.Name, BookPage: kind.BookPage, Tiers: tiers, Special: kind.Special}
		if kind.Mount != nil {
			mount := *kind.Mount
			mount.Sizes = bookStrings(mount.Sizes)
			out[i].Mount = &mount
		}
	}
	return out
}

// grantedPowersFromBook são os poderes concedidos do livro na forma do motor, que lê deles só o que soma na ficha.
func grantedPowersFromBook() []GrantedPower {
	out := make([]GrantedPower, len(transcript.GrantedPowers))
	for i, p := range transcript.GrantedPowers {
		out[i] = GrantedPower{ID: p.ID, Name: p.Name, Modifiers: modifiersFromBook(p.Modifiers)}
		if p.NaturalWeapon != nil {
			weapon := *p.NaturalWeapon
			out[i].NaturalWeapon = &weapon
		}
	}
	return out
}

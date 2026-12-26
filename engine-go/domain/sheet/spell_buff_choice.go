package sheet

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// A VERSÃO ESCOLHIDA DA MAGIA (a proteção mental ou a física da Invulnerabilidade, p195) se grava como uma flag entre os
// modificadores do efeito. Uma coluna só para ela pediria migração por uma magia, e o Aplicar já reescreve os
// modificadores da linha, o que troca a versão sem deixar as duas.

// BuffModifiers são os modificadores que o Aplicar grava para a magia, com a versão escolhida quando ela pede uma. A
// magia com versões recusa a escolha que falta, e toda magia recusa a que não tem.
//
//	sheet.BuffModifiers("invulnerabilidade", "mental")
func BuffModifiers(spellID, choice string) ([]engine.Modifier, error) {
	spell, known := book.SpellByID(spellID)
	if !known || spell.Buff == nil {
		return nil, fmt.Errorf("a magia %q não deixa efeito para aplicar", spellID)
	}
	modifiers := engine.ModifiersFromBook(spell.Buff.Modifiers)
	if len(spell.Buff.Choices) == 0 && choice == "" {
		return modifiers, nil
	}
	if len(spell.Buff.Choices) == 0 {
		return nil, fmt.Errorf("%s não tem o que escolher, e veio %q", spell.Name, choice)
	}
	if !slices.ContainsFunc(spell.Buff.Choices, func(c book.BuffChoice) bool { return c.ID == choice }) {
		labels := make([]string, 0, len(spell.Buff.Choices))
		for _, c := range spell.Buff.Choices {
			labels = append(labels, c.Label)
		}
		return nil, fmt.Errorf("%s pede uma escolha entre %s, e veio %q", spell.Name, strings.Join(labels, " e "), choice)
	}
	return append(modifiers, engine.Modifier{
		Target: engine.ModifierTarget{K: "flag", Name: buffChoiceFlag(spellID, choice)}, Amount: 1, BonusType: "untyped",
	}), nil
}

// ChosenBuff é a versão da magia que o efeito gravou, e se ele gravou uma: a linha de antes da escolha não tem.
func ChosenBuff(effect EffectDTO) (book.BuffChoice, bool) {
	spell, known := book.SpellByID(effect.CatalogID)
	if !known || spell.Buff == nil {
		return book.BuffChoice{}, false
	}
	for _, choice := range spell.Buff.Choices {
		if slices.ContainsFunc(effect.Modifiers, func(m StoredModifier) bool {
			return m.Target.K == "flag" && m.Target.Name == buffChoiceFlag(spell.ID, choice.ID)
		}) {
			return choice, true
		}
	}
	return book.BuffChoice{}, false
}

// SummedModifiers são os modificadores do efeito sem a flag da versão escolhida, que não é conta: a tela a diz pelo nome.
func SummedModifiers(effect EffectDTO) []StoredModifier {
	choice, chosen := ChosenBuff(effect)
	if !chosen {
		return effect.Modifiers
	}
	return slices.DeleteFunc(slices.Clone(effect.Modifiers), func(m StoredModifier) bool {
		return m.Target.K == "flag" && m.Target.Name == buffChoiceFlag(effect.CatalogID, choice.ID)
	})
}

func buffChoiceFlag(spellID, choice string) string { return spellID + "-" + choice }

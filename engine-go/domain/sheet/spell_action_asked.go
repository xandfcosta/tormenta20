package sheet

import (
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// SpellActionOf é a opção `option` (o índice dela) das ações da magia em vigor na linha `effectID` (ver GLOSSARY,
// **ação da magia**), com o dado já montado com os aprimoramentos da conjuração: a opção diz quanto ela custa da vez
// e se é uma vez por turno. A rota a lê para despachar a manobra, e o `Commands.ActOnSpell` para fazer as outras.
func SpellActionOf(dto CharacterDTO, effectID int64, option int) (SpellActionAsked, error) {
	spellEffect, err := CasterOf(dto).SpellEffect(effectID)
	if err != nil {
		return SpellActionAsked{}, err
	}
	action, parts, err := spellEffect.Action(option)
	if err != nil {
		return SpellActionAsked{}, err
	}
	return SpellActionAsked{
		SpellEffect: spellEffect, Action: action, Parts: parts, OncePerTurn: spellEffect.Actions().OncePerTurn,
	}, nil
}

// SpellActionAsked é a ação da magia pedida, pronta para rolar: o efeito da magia de onde ela sai, a opção e o dado.
// O campo `Action` é a opção pedida, e cobre o método do efeito que a acha.
type SpellActionAsked struct {
	SpellEffect
	Action      book.SpellAction
	Parts       []book.SpellRoll
	OncePerTurn bool
}

// ManeuverBonus é o que a mão soma ao d20 da opção que é manobra (`ManeuverBonusOf`), com a ficha computada aqui.
func (a SpellActionAsked) ManeuverBonus(dto CharacterDTO) (int, error) {
	computed, err := Compute(dto)
	if err != nil {
		return 0, fmt.Errorf("computar a ficha para a manobra de %s: %w", a.Spell.Spell.Name, err)
	}
	bonus, found := ManeuverBonusOf(computed, a.Action)
	if !found {
		return 0, fmt.Errorf("a ficha não tem a perícia %q que a manobra de %s soma", a.Action.Skill, a.Spell.Spell.Name)
	}
	return bonus, nil
}

// ManeuverBonusOf é o que a mão de uma magia soma ao d20 da manobra: o total da perícia de quem conjurou e o bônus
// da opção — o Misticismo mais 10 da Mão Poderosa (p198). Falso quando a ficha não tem a perícia. A aba Ações e o
// gesto leem a mesma conta.
//
//	bonus, ok := ManeuverBonusOf(computed, grab) // Misticismo +10
func ManeuverBonusOf(computed engine.ComputedSheet, action book.SpellAction) (int, bool) {
	total, found := ExpertiseTotalOf(computed, action.Skill)
	return total + action.Bonus, found
}

// OnceKey é a marca do "uma vez por turno" desta magia na rodada de quem a conjurou, vazia na que não tem o
// limite. A marca é da MAGIA, e não da opção: as quatro tempestades da Fúria dividem a mesma vez.
func (a SpellActionAsked) OnceKey() string {
	if !a.OncePerTurn {
		return ""
	}
	return "magia:" + a.Spell.Spell.ID
}

// SpendTheSpellAction grava o que a ação pedida gasta da magia: o dardo sai das cargas, e o último — como a opção
// que termina a magia (a energia mista, p204) — encerra a linha em vigor.
//
//	err := d.SpendTheSpellAction(asked)
func (d *Decision) SpendTheSpellAction(asked SpellActionAsked) error {
	ends := asked.Action.Ends
	if charges, counted := asked.Charges(); counted {
		left := charges - 1
		if err := d.SetEffectCharges(asked.Effect.ID, int64(left)); err != nil {
			return fmt.Errorf("gastar uma carga de %s: %w", asked.Spell.Spell.Name, err)
		}
		ends = ends || left <= 0
	}
	if ends {
		if err := d.EndEffects(asked.Effect.ID); err != nil {
			return fmt.Errorf("encerrar o efeito %d: %w", asked.Effect.ID, err)
		}
	}
	return nil
}

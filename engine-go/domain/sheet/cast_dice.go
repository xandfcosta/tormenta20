package sheet

import "t20engine/domain/book"

// CastDice é o dado desta conjuração com tudo o que age nele antes de rolar (ver GLOSSARY, **dado da magia**): os
// aprimoramentos, os poderes que se pagam junto, o catalisador, e as parcelas que os poderes somam. É a conta ÚNICA: a
// conjuração rola o que sai daqui, e a folha escreve o mesmo antes de conjurar.
type CastDice struct {
	CastRoll
	PoweredCast
	// Bonuses são as parcelas fixas dos poderes de quem conjura, cada uma com o nome dele.
	Bonuses []SpellBonus
}

// Dice monta o dado da conjuração pedida. A ordem é regra: os aprimoramentos, depois os poderes, e o catalisador por
// último — o fogo que a Magia Sagrada trocou por luz não é mais fogo para a Essência abissal, o frio que virou luz não
// ganha o Aspecto do Inverno, e o dado da baga continua fogo.
//
//	dice, err := asked.Dice(dto, sheet.SpellRollPowersOf(dto, computed), picks.PowerAugments)
func (asked CastAsked) Dice(dto CharacterDTO, powers SpellRollPowers, powerAugments []PowerAugmentPick) (CastDice, error) {
	roll, err := asked.OnSheet.CastRoll(asked.Augments)
	if err != nil {
		return CastDice{}, err
	}
	god := ""
	if dto.God != nil {
		god = *dto.God
	}
	powered, err := PoweredCastOf(powerAugments, book.GodEnergy(god))
	if err != nil {
		return CastDice{}, err
	}
	roll.Parts = powered.Apply(roll.Parts)
	// No dado que se rola PELO TEXTO o app não tem parcela para o catalisador mexer, e a faixa diz o que ele faz.
	if !roll.ByText {
		if roll.Parts, err = asked.ImprovedByTheCatalyst(roll.Parts); err != nil {
			return CastDice{}, err
		}
	}
	dice := CastDice{CastRoll: roll, PoweredCast: powered}
	// AS CARGAS valem em vez do efeito normal (p196): a conjuração que só as cria não atinge ninguém.
	if roll.Charges == 0 {
		dice.Bonuses = powers.CastBonuses(roll.Parts)
	}
	return dice, nil
}

// DiceBeforeTheCast é o dado que a conjuração de `onSheet` rolaria com estas escolhas, sem conferir se ela cabe: o PM
// que falta e o parceiro por escolher são recusa de conjurar, e não mudam o dado. O erro é uma frase para a folha.
//
//	dice, err := sheet.DiceBeforeTheCast(dto, powers, onSheet, picks)
func DiceBeforeTheCast(dto CharacterDTO, powers SpellRollPowers, onSheet SpellOnTheSheet, picks CastPicks) (CastDice, *Catalyst, error) {
	catalyst, err := catalystChosen(dto, onSheet.Spell, picks.CatalystItem)
	if err != nil {
		return CastDice{}, nil, err
	}
	asked := CastAsked{SpellID: onSheet.Spell.ID, OnSheet: onSheet, Augments: picks.Augments, Catalyst: catalyst}
	dice, err := asked.Dice(dto, powers, picks.PowerAugments)
	return dice, catalyst, err
}

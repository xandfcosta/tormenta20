package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// RollTurn rola o dado da vez da magia em vigor na linha `effectID` da ficha (ver GLOSSARY, **dado da vez**), com
// os aprimoramentos escolhidos ao conjurá-la, ou confere o total que a mesa rolou na mão. Não cobra nada: o PM
// foi pago na conjuração, e a manutenção da sustentada é cobrada na entrada da vez. Quem diz se é a hora é a
// mesa.
//
// A versão é a que quem joga apertou, no Manto do Cruzado; vazia na magia de versão única. A rolagem vai à faixa
// das mesas do personagem na transação do comando, que não grava nada na ficha.
//
//	err := cmds.RollTurn(ctx, who, 7, 12, "", nil) // os dados da magia em vigor na linha 12, rolados no app
func (cmds Commands) RollTurn(
	ctx context.Context, who app.Caller, characterID, effectID int64, version string, fromTheTable []int,
) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "rolar o dado da vez",
		func(_ *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			cast, err := cmds.rollDie.theTurn(*dto, effectID, version, fromTheTable)
			if err != nil {
				return nil, err
			}
			roll := cast.TableRoll(dto.Name, characterID, dto.OwnerID)
			return func(ctx context.Context) error { return cmds.turn.RecordRollOnTheTablesOf(ctx, characterID, roll) }, nil
		})
}

// theTurn rola o dado da vez da linha `effectID` (`Commands.RollTurn`).
func (die dieRoller) theTurn(dto sheet.CharacterDTO, effectID int64, version string, fromTheTable []int) (SpellCast, error) {
	spellEffect, err := sheet.CasterOf(dto).SpellEffect(effectID)
	if err != nil {
		return SpellCast{}, err
	}
	parts, err := spellEffect.TurnRoll(version)
	if err != nil {
		return SpellCast{}, err
	}
	cast, powers, err := spellCastOf(dto, spellEffect.Spell)
	if err != nil {
		return SpellCast{}, err
	}
	cast.Kind, cast.Moment = live.RollOfTheTurn, spellEffect.Spell.Spell.TurnRoll.At
	if version != "" {
		cast.Name += " (" + version + ")"
	}
	if cast.Parts, err = die.theParts(cast.Name, parts, fromTheTable); err != nil {
		return SpellCast{}, err
	}
	cast.Bonuses = powers.LaterBonuses(parts)
	return cast, nil
}

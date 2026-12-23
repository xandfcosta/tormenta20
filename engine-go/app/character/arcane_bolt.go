package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// FireArcaneBolt dispara o Raio Arcano da ficha (ver GLOSSARY, **raio arcano**): rola o dado — ou confere o total que
// a mesa rolou na mão —, cobra o 1 PM do Raio Elemental quando ele muda o tipo, e põe o raio na faixa da magia, com
// as parcelas dos poderes que beneficiam as magias, porque ele "conta como uma magia" (p39). É ação padrão,
// perguntada à vez antes de rolar e cobrada na mesma transação do PM.
//
//	err := cmds.FireArcaneBolt(ctx, who, 7, "fogo", nil)
func (cmds Commands) FireArcaneBolt(ctx context.Context, who app.Caller, characterID int64, element string, fromTheTable []int) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "disparar o Raio Arcano",
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			var cast SpellCast
			spends, err := cmds.costsTheTurn(ctx, characterID, engine.ActionStandard, func() (err error) {
				cast, err = cmds.firesArcaneBolt(d, dto, element, fromTheTable)
				return err
			})
			if err != nil {
				return nil, err
			}
			roll := cast.TableRoll(dto.Name, characterID, dto.OwnerID)
			return func(ctx context.Context) error {
				if err := spends(ctx); err != nil {
					return err
				}
				return cmds.turn.RecordRollOnTheTablesOf(ctx, characterID, roll)
			}, nil
		})
}

// firesArcaneBolt rola o raio e decide o PM do Elemental.
func (cmds Commands) firesArcaneBolt(d *sheet.Decision, dto *sheet.CharacterDTO, element string, fromTheTable []int) (SpellCast, error) {
	computed, err := sheet.Compute(*dto)
	if err != nil {
		return SpellCast{}, fmt.Errorf("computar a ficha para o Raio Arcano: %w", err)
	}
	bolt, has := sheet.ArcaneBoltOf(*dto, computed)
	if !has {
		return SpellCast{}, errors.New("a ficha não tem o Raio Arcano (p39)")
	}
	parts, err := bolt.Roll(element)
	if err != nil {
		return SpellCast{}, err
	}
	// O PM DO ELEMENTAL é conferido antes de rolar, pela regra de toda conjuração: a recusa não gasta nada.
	if element != "" && dto.ManaAvailable() < sheet.ArcaneBoltElementPM {
		return SpellCast{}, fmt.Errorf("faltam PM: o Raio Elemental custa %d e restam %d", sheet.ArcaneBoltElementPM, dto.ManaAvailable())
	}
	cast := SpellCast{
		Name: "Raio Arcano", Save: "Reflexos reduz à metade", DC: bolt.DC, Range: bolt.Range,
		Kind: live.RollOfTheCast,
	}
	if cast.Parts, err = cmds.rollDie.theParts(cast.Name, parts, fromTheTable); err != nil {
		return SpellCast{}, err
	}
	cast.Bonuses = sheet.SpellRollPowersOf(*dto, computed).CastBonuses(parts)
	if element != "" {
		if _, _, err := d.SpendMana(dto, sheet.ArcaneBoltElementPM); err != nil {
			return SpellCast{}, err
		}
	}
	return cast, nil
}

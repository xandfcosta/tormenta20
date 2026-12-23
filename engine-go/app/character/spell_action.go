package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// ActOnSpell faz a ação da magia em vigor na linha `effectID`, a opção `option`: confere a vez — a ação e o "uma
// vez por turno" — antes de rolar, rola ou confere o total que a mesa rolou na mão, grava o que ela gasta da magia,
// e cobra a vez e põe o resultado na faixa da mesa na mesma transação. A opção que é MANOBRA não sai por aqui: ela
// vai pela proposta da mesa, e quem lê a opção e despacha é a rota (decisão do dono).
//
//	err := cmds.ActOnSpell(ctx, who, 7, 41, 0, nil)
func (cmds Commands) ActOnSpell(
	ctx context.Context, who app.Caller, characterID, effectID int64, option int, fromTheTable []int,
) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "agir com a magia em vigor",
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			asked, err := sheet.SpellActionOf(*dto, effectID, option)
			if err != nil {
				return nil, err
			}
			if asked.Action.Maneuver != "" {
				return nil, fmt.Errorf("%s de %s é manobra, e a manobra vai pela proposta da mesa",
					asked.Action.Name, asked.Spell.Spell.Name)
			}
			var cast SpellCast
			charges, err := cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{
				Action:  engine.ActionCost(asked.Action.Action),
				OnceKey: asked.OnceKey(),
				OnceRefusal: fmt.Sprintf("%s é uma vez por turno (p%d), e já saiu nesta vez",
					asked.Spell.Spell.Name, asked.Spell.Spell.BookPage),
			}, func() (err error) {
				cast, err = cmds.actsOnSpell(d, *dto, asked, fromTheTable)
				return err
			})
			if err != nil {
				return nil, err
			}
			return cmds.recordsTheRoll(charges, characterID, cast.TableRoll(dto.Name, characterID, dto.OwnerID)), nil
		})
}

// actsOnSpell rola a ação pedida e decide o que ela gasta da magia: o dardo sai das cargas, e o último — como a
// opção que termina a magia (a energia mista, p204) — encerra a linha em vigor.
func (cmds Commands) actsOnSpell(d *sheet.Decision, dto sheet.CharacterDTO, asked sheet.SpellActionAsked, fromTheTable []int) (SpellCast, error) {
	cast, powers, err := spellCastOf(dto, asked.Spell)
	if err != nil {
		return SpellCast{}, err
	}
	cast.Kind, cast.Option = live.RollOfTheAction, asked.Action.Name
	if asked.Action.Save != "" {
		cast.Save = asked.Action.Save
	}
	parts := asked.Parts
	if asked.Action.Note != "" && len(parts) > 0 && parts[0].Note == "" {
		parts = append([]book.SpellRoll{}, parts...)
		parts[0].Note = asked.Action.Note
	}
	if cast.Parts, err = cmds.rollDie.theParts(cast.Name, parts, fromTheTable); err != nil {
		return SpellCast{}, err
	}
	cast.Bonuses = powers.LaterBonuses(parts)
	// A AÇÃO COM O EFEITO NORMAL da magia deixa a marca dela, como a conjuração: o dardo de lava põe o alvo em
	// chamas (p196; ver GLOSSARY, **marca na fila**).
	if asked.Action.CastRoll {
		if cast.Lingering, err = lingeringOf(asked.Spell, asked.Effect.CastAugments, cast, powers); err != nil {
			return SpellCast{}, err
		}
	}
	ends := asked.Action.Ends
	if charges, counted := asked.Charges(); counted {
		left := charges - 1
		if err := d.SetEffectCharges(asked.Effect.ID, int64(left)); err != nil {
			return SpellCast{}, fmt.Errorf("gastar uma carga de %s: %w", asked.Spell.Spell.Name, err)
		}
		ends = ends || left <= 0
	}
	if ends {
		if err := d.EndEffects(asked.Effect.ID); err != nil {
			return SpellCast{}, fmt.Errorf("encerrar o efeito %d: %w", asked.Effect.ID, err)
		}
	}
	return cast, nil
}

package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// Cast conjura pela ficha, e cobra da vez a execução da conjuração — a da magia, a do aprimoramento escolhido, a
// da Acelerada ou a do ritual, respondida pelo conjurador (p233). O PM, o ritual gasto, a linha em vigor da
// sustentada e a magia na faixa da mesa saem na mesma transação que a vez cobrada.
//
//	err := cmds.Cast(ctx, who, 7, "bola-de-fogo", nil, nil, nil)
func (cmds Commands) Cast(
	ctx context.Context, who app.Caller, characterID int64, catalogSpellID string,
	augments []sheet.AugmentPick, powerAugments []sheet.PowerAugmentPick, fromTheTable []int,
) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "conjurar "+catalogSpellID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			if _, known := book.SpellByID(catalogSpellID); !known {
				return nil, fmt.Errorf("a magia %q não existe no livro", catalogSpellID)
			}
			caster := sheet.CasterOf(*dto)
			cost := caster.Spell(catalogSpellID).Execution(augments, powerAugments)
			charge := engine.TurnCharge{Action: cost}
			if err := cmds.turn.TurnChargeFits(ctx, characterID, charge); err != nil {
				if caster.CastsAsRitual() {
					return nil, fmt.Errorf("como ritual, a magia leva 1 hora (p131), e ela não cabe numa cena de ação: " +
						"desligue o Celebrar Ritual para conjurá-la na vez")
				}
				return nil, err
			}
			cast, err := cmds.casts(d, dto, catalogSpellID, augments, powerAugments, fromTheTable)
			if err != nil {
				return nil, err
			}
			return cmds.turn.SettleOnTheTables(ctx, characterID, &charge, cast.TableRoll(dto.Name, characterID, dto.OwnerID))
		})
}

// casts é a conjuração INTEIRA sobre a decisão: as recusas do livro e o PM (`sheet.CastAskedOf`), o dado da magia
// e a baixa (`sheet.Decision.SpendTheCast`). A regra é uma só para a ficha e para a Mesa: escrever as recusas de
// novo noutro lugar daria DUAS regras para a mesma pergunta, e elas divergiriam no dia em que uma mudasse.
//
// A recusa volta como uma FRASE para um humano ler numa tela — ver por que ela
// não é tipada no `doc.go` do pacote.
func (cmds Commands) casts(
	d *sheet.Decision, dto *sheet.CharacterDTO, catalogSpellID string,
	augments []sheet.AugmentPick, powerAugments []sheet.PowerAugmentPick, fromTheTable []int,
) (SpellCast, error) {
	asked, err := sheet.CastAskedOf(*dto, catalogSpellID, augments, powerAugments)
	if err != nil {
		return SpellCast{}, err
	}
	// O DADO é rolado depois das recusas e antes da cobrança: o total da mesa que os dados não tiram é recusado
	// sem gastar nada.
	cast, err := cmds.rollDie.theCast(*dto, asked.OnSheet, augments, powerAugments, fromTheTable)
	if err != nil {
		return SpellCast{}, err
	}
	return cast, d.SpendTheCast(dto, asked)
}

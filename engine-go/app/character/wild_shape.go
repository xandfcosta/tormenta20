package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// A FORMA SELVAGEM (p62-63): transformar é ação completa, paga o PM do nível e grava a forma; voltar ao normal
// apaga a forma e não devolve nada. O PM, a forma e a vez cobrada saem na mesma transação: PM cobrado sem forma,
// ou forma sem PM, seria a metade de um gesto.

// TakeWildShape transforma o druida na forma escolhida. Quem já está numa forma troca de forma, pagando de novo:
// é uma transformação nova.
//
//	err := cmds.TakeWildShape(ctx, who, 7, engine.WildShape{Form: "feroz", Tier: "normal", DamageType: "perfuracao"})
func (cmds Commands) TakeWildShape(ctx context.Context, who app.Caller, characterID int64, shape engine.WildShape) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "assumir a forma selvagem",
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: engine.ActionFull}, withoutRoll(func() error {
				shape, cost, err := sheet.WildShapeFits(*dto, shape)
				if err != nil {
					return err
				}
				return d.TakeWildShape(dto, shape, cost)
			}))
		})
}

package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// MONTAR E DESMONTAR (p261): os dois são ação de movimento, e a regra mora na decisão (`sheet.Decision.Mount`).

// Mount põe o personagem na montaria desta chave, e cobra a ação de movimento da vez.
//
//	err := cmds.Mount(ctx, who, 7, "class.cavaleiro.caminho-montaria:cavalo")
func (cmds Commands) Mount(ctx context.Context, who app.Caller, characterID int64, key string) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "montar",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: engine.ActionMovement}, withoutRoll(func() error { return d.Mount(key) }))
		})
}

// Dismount tira o personagem da montaria, e cobra a ação de movimento da vez. A pé, a ficha fica como está.
//
//	err := cmds.Dismount(ctx, who, 7)
func (cmds Commands) Dismount(ctx context.Context, who app.Caller, characterID int64) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "desmontar",
		func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: engine.ActionMovement}, withoutRoll(d.Dismount))
		})
}

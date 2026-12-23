package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// SetAttribute grava o valor livre de um atributo; a regra (a Inteligência que não desce abaixo das perícias
// escolhidas, e o PV que segue a Constituição) é do `sheet.Decision.SetAttribute`.
//
//	err := commands.SetAttribute(ctx, who, 7, "constitution", 3)
func (cmds Commands) SetAttribute(ctx context.Context, who app.Caller, characterID int64, key string, value int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "gravar o atributo",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.SetAttribute(dto, key, value)
		})
}

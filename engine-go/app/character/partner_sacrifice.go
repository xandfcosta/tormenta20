package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// SacrificeThePartner é o Dano que sacrifica o parceiro chamado por `calledBy` (decisão do dono): o dono sofre só
// metade do dano, arredondada para baixo (p226), e o parceiro é destruído — o efeito que o chamou sai. O cadáver do
// Zumbificar (p136) é o caso.
//
//	err := commands.SacrificeThePartner(ctx, who, 7, "deus.tenebra.zumbificar", 7) // perde 3 PV, e o cadáver sai
func (cmds Commands) SacrificeThePartner(
	ctx context.Context, who app.Caller, characterID int64, calledBy string, damage int,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "sacrificar o parceiro",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.SacrificeThePartner(dto, calledBy, damage)
		})
}

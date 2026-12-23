package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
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
			if damage <= 0 {
				return fmt.Errorf("o dano do sacrifício é um valor positivo, e veio %d", damage)
			}
			world, ec, err := sheet.EngineSheetOf(*dto, "sacrificar o parceiro")
			if err != nil {
				return err
			}
			partners, _ := world.PartnersOf(ec)
			if partner, called := engine.PartnerCalledBy(partners, calledBy); !called || !partner.Sacrificable() {
				return errors.New("não há parceiro presente para sacrificar")
			}
			if err := damagesHitPoints(decision, dto, damage/2); err != nil {
				return err
			}
			if err := decision.EndEffectsOf(calledBy); err != nil {
				return fmt.Errorf("tirar o efeito de %q da ficha %d: %w", calledBy, characterID, err)
			}
			return nil
		})
}

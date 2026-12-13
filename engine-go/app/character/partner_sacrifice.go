package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// SacrificeThePartner é o Dano que sacrifica o parceiro chamado por `calledBy` (decisão do dono): o dono sofre só
// metade do dano, arredondada para baixo (p226), e o parceiro é destruído — o efeito que o chamou sai. O cadáver do
// Zumbificar (p136) é o caso.
//
//	err := plays.SacrificeThePartner(ctx, row, dto, "deus.tenebra.zumbificar", 7) // perde 3 PV, e o cadáver sai
func (p Plays) SacrificeThePartner(ctx context.Context, row sqlcgen.Character, dto sheet.CharacterDTO, calledBy string, damage int) error {
	if damage <= 0 {
		return fmt.Errorf("o dano do sacrifício é um valor positivo, e veio %d", damage)
	}
	if dto.Ruleset == nil {
		return fmt.Errorf("a ficha %d chegou sem o mundo dela, e sacrificar o parceiro pergunta ao motor", row.ID)
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return err
	}
	partners, _ := dto.Ruleset.PartnersOf(ec)
	if partner, called := engine.PartnerCalledBy(partners, calledBy); !called || !partner.Sacrificable() {
		return errors.New("não há parceiro presente para sacrificar")
	}
	return p.inTx(ctx, "sacrificar o parceiro", func(q *sqlcgen.Queries) error {
		if err := p.loseHitPoints(ctx, q, row, damage/2); err != nil {
			return err
		}
		if err := q.DeleteEffectsByCatalog(ctx, sqlcgen.DeleteEffectsByCatalogParams{Characterid: row.ID, Catalogid: calledBy}); err != nil {
			return fmt.Errorf("tirar o efeito de %q da ficha %d: %w", calledBy, row.ID, err)
		}
		return nil
	})
}

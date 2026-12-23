package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/engine"
)

// SacrificeThePartner decide o Dano que sacrifica o parceiro chamado por `calledBy`: o dono sofre só metade do dano,
// arredondada para baixo (p226), e o efeito que chamou o parceiro sai. Sem parceiro presente que se sacrifique, a
// recusa diz isso.
//
//	err := d.SacrificeThePartner(&dto, "deus.tenebra.zumbificar", 7) // perde 3 PV, e o cadáver sai
func (d *Decision) SacrificeThePartner(dto *CharacterDTO, calledBy string, damage int) error {
	if damage <= 0 {
		return fmt.Errorf("o dano do sacrifício é um valor positivo, e veio %d", damage)
	}
	world, ec, err := EngineSheetOf(*dto, "sacrificar o parceiro")
	if err != nil {
		return err
	}
	partners, _ := world.PartnersOf(ec)
	if partner, called := engine.PartnerCalledBy(partners, calledBy); !called || !partner.Sacrificable() {
		return errors.New("não há parceiro presente para sacrificar")
	}
	if err := d.DamageHitPoints(dto, damage/2); err != nil {
		return err
	}
	if err := d.EndEffectsOf(calledBy); err != nil {
		return fmt.Errorf("tirar o efeito de %q da ficha %d: %w", calledBy, dto.ID, err)
	}
	return nil
}

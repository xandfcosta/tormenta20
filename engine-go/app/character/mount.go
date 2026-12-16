package character

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// MONTAR E DESMONTAR (p261): os dois são ação de movimento, e o estado fica guardado até desmontar, como a Forma
// Selvagem. Quem diz se o personagem pode montar é o motor (`engine.Ruleset.MountRefusal`); se ele caiu, quem diz
// é o mestre, e o jogador desmonta.

// Mount põe o personagem na montaria desta chave (`engine.Partner.Key`). Quem já está numa troca de montaria.
func (p Plays) Mount(ctx context.Context, row sqlcgen.Character, dto sheet.CharacterDTO, key string) error {
	world, ec, err := engineSheetOf(dto, "montar")
	if err != nil {
		return err
	}
	if refusal := world.MountRefusal(ec, key); refusal != "" {
		return errors.New(refusal)
	}
	// A montaria CHAMADA sai com o efeito que a chamou, e quem tira o efeito grava o desmontar junto: o fim da cena,
	// o descanso e o Tirar não precisam lembrar dele.
	var presence *int64
	if called := world.MountPresence(ec, key); called != "" {
		at := slices.IndexFunc(dto.ActiveEffects, func(e sheet.EffectDTO) bool { return e.CatalogID == called })
		if at < 0 {
			return fmt.Errorf("a montaria %q é chamada por %q, e a ficha %d não tem o efeito dela", key, called, row.ID)
		}
		presence = &dto.ActiveEffects[at].ID
	}
	if err := sheet.Mount(ctx, p.gestureTx.Queries(ctx), row.ID, key, presence); err != nil {
		return fmt.Errorf("montar %d em %q: %w", row.ID, key, err)
	}
	return nil
}

// Dismount tira o personagem da montaria. A pé, não há o que desfazer, e a ficha fica como está.
func (p Plays) Dismount(ctx context.Context, row sqlcgen.Character) error {
	if err := sheet.Dismount(ctx, p.gestureTx.Queries(ctx), row.ID); err != nil {
		return fmt.Errorf("desmontar %d: %w", row.ID, err)
	}
	return nil
}

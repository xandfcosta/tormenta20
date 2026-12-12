package character

import (
	"context"
	"database/sql"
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
	if dto.Ruleset == nil {
		return fmt.Errorf("a ficha %d chegou sem o mundo dela, e montar pergunta ao motor", row.ID)
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return err
	}
	if refusal := dto.Ruleset.MountRefusal(ec, key); refusal != "" {
		return errors.New(refusal)
	}
	// A montaria CHAMADA sai com o efeito que a chamou, e o "montado" vai junto, em cascata no banco: o fim da cena,
	// o descanso e o Tirar não precisam lembrar de desmontar.
	var presence sql.NullInt64
	if called := dto.Ruleset.MountPresence(ec, key); called != "" {
		at := slices.IndexFunc(dto.ActiveEffects, func(e sheet.EffectDTO) bool { return e.CatalogID == called })
		if at < 0 {
			return fmt.Errorf("a montaria %q é chamada por %q, e a ficha %d não tem o efeito dela", key, called, row.ID)
		}
		presence = sql.NullInt64{Int64: dto.ActiveEffects[at].ID, Valid: true}
	}
	if err := p.queries.SaveCharacterMount(ctx, sqlcgen.SaveCharacterMountParams{
		Characterid: row.ID, Partner: key, Presenceeffectid: presence,
	}); err != nil {
		return fmt.Errorf("montar %d em %q: %w", row.ID, key, err)
	}
	return nil
}

// Dismount tira o personagem da montaria. A pé, não há o que desfazer, e a ficha fica como está.
func (p Plays) Dismount(ctx context.Context, row sqlcgen.Character) error {
	if err := p.queries.ClearCharacterMount(ctx, row.ID); err != nil {
		return fmt.Errorf("desmontar %d: %w", row.ID, err)
	}
	return nil
}

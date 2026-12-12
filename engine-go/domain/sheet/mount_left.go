package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// DismountWhenTheMountLeft apaga o "montado" da ficha cuja montaria foi embora: a invocação acabou, e o parceiro
// chamado dela está ausente (`engine.Ruleset.MountLeft`). Quem a chama é todo gesto que leva um efeito em vigor — o
// fim da cena, o descanso e o Tirar (decisão do dono). Sem isso o "montado" ficava gravado, e a montaria chamada de
// novo chegava com o cavaleiro nela, sem o gesto Montar.
//
//	if err := sheet.DismountWhenTheMountLeft(ctx, q, catalogs, paladin); err != nil { … }
func DismountWhenTheMountLeft(ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64) error {
	// A pé, não há o que conferir: o fim da cena passa por todo o grupo, e montar a ficha inteira de quem não monta
	// seria trabalho jogado fora.
	mounts, err := q.GetCharacterMount(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler a montaria do personagem %d: %w", characterID, err)
	}
	if len(mounts) == 0 {
		return nil
	}
	row, err := q.GetCharacter(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler o personagem %d para conferir a montaria: %w", characterID, err)
	}
	dto, err := Load(ctx, q, cat, row)
	if err != nil {
		return fmt.Errorf("montar a ficha %d para conferir a montaria: %w", characterID, err)
	}
	if dto.Ruleset == nil {
		return nil
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return err
	}
	if !dto.Ruleset.MountLeft(ec) {
		return nil
	}
	if err := q.ClearCharacterMount(ctx, characterID); err != nil {
		return fmt.Errorf("desmontar o personagem %d da montaria que foi embora: %w", characterID, err)
	}
	return nil
}

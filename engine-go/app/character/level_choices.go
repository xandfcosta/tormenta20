package character

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// saveChoiceBlobs leva os textos do gesto para as linhas.
func saveChoiceBlobs(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	row sqlcgen.Character, classPowers, powerChoices *string,
) error {
	rows, err := q.ListLevelChoicesByCharacter(ctx, row.ID)
	if err != nil {
		return fmt.Errorf("ler as escolhas da ficha %d: %w", row.ID, err)
	}
	diff := sheet.DiffChoiceBlobs(sheet.LevelChoicesFrom(rows), classPowers, powerChoices)
	if err := sheet.SetPowerChoices(ctx, q, row.ID, diff); err != nil {
		return err
	}
	return sheet.PlaceLevelChoices(ctx, q, cat, row)
}

// SyncAllLevelChoices situa as escolhas de toda ficha. Roda no boot, porque a migração não
// tem como fazer isto: a conta precisa do catálogo, que não mora em SQL. Refazer é seguro, e
// é o que leva uma correção do catálogo às automáticas guardadas.
func (p Plays) SyncAllLevelChoices(ctx context.Context) error {
	ids, err := p.gestureTx.Queries(ctx).ListCharacterIDs(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas: %w", err)
	}
	for _, id := range ids {
		row, err := p.gestureTx.Queries(ctx).GetCharacter(ctx, id)
		if err != nil {
			return fmt.Errorf("ler a ficha %d: %w", id, err)
		}
		if err := p.inTx(ctx, "situar as escolhas", func(ctx context.Context, q *sqlcgen.Queries) error {
			return sheet.PlaceLevelChoices(ctx, q, p.catalogs, row)
		}); err != nil {
			return err
		}
	}
	return nil
}

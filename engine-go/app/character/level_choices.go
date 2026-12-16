package character

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// syncLevelChoices acerta as linhas com o `sheet.PlanLevelRows`, pelo decisor da situação
// (`sheet.PlaceLevelChoices`). Quem chama é todo gesto que muda classe, nível ou escolha, na
// mesma transação, e o boot, para as fichas que vieram da migração.
func syncLevelChoices(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character,
) error {
	return sheet.PlaceLevelChoices(ctx, q, cat, row)
}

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
	return syncLevelChoices(ctx, q, cat, row)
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
			return syncLevelChoices(ctx, q, p.catalogs, row)
		}); err != nil {
			return err
		}
	}
	return nil
}

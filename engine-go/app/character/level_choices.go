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

// RecordMissingGeneses grava a gênese de toda ficha que ainda não tem linha do
// tempo — as de antes do diário. Roda no boot, ANTES da situação das escolhas,
// que grava fato e pede a linha do tempo começada; a ficha que já tem uma não é
// tocada, então rodar de novo não grava nada.
func (p Plays) RecordMissingGeneses(ctx context.Context) error {
	ids, err := p.gestureTx.Queries(ctx).ListCharacterIDsWithoutTimeline(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas sem linha do tempo: %w", err)
	}
	for _, id := range ids {
		if err := p.inTx(ctx, "gravar a gênese", func(ctx context.Context, q *sqlcgen.Queries) error {
			return sheet.RecordGenesis(ctx, q, id)
		}); err != nil {
			return err
		}
	}
	return nil
}

// RecordPendingMigrations grava a ficha inteira de cada ficha que uma migração de dados marcou, como ela ficou, e
// apaga a marca no mesmo gesto (ver GLOSSARY, **migração da ficha**). Roda no boot, DEPOIS da gênese das fichas sem
// linha do tempo e ANTES da situação das escolhas, que decide sobre a ficha refeita; sem marca, não grava nada.
func (p Plays) RecordPendingMigrations(ctx context.Context) error {
	ids, err := p.gestureTx.Queries(ctx).ListPendingCharacterMigrations(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas migradas: %w", err)
	}
	for _, id := range ids {
		if err := p.inTx(ctx, "gravar a migração da ficha", func(ctx context.Context, q *sqlcgen.Queries) error {
			if err := sheet.RecordMigration(ctx, q, id); err != nil {
				return err
			}
			return q.DeletePendingCharacterMigration(ctx, id)
		}); err != nil {
			return err
		}
	}
	return nil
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

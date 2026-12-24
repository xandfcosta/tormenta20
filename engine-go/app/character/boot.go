package character

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Boot põe toda ficha em condição de ser jogada, antes de o servidor atender: a linha do tempo de quem ainda não tem
// uma, a ficha que a migração reescreveu, e as escolhas no nível em que o catálogo de hoje as situa. Rodar de novo
// não estraga nada.
//
// Ele lê e grava na mesma transação, ao contrário do comando (ADR 0014): na subida não há outro escritor para a
// trava fazer esperar.
type Boot struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
}

// NewBoot é o passo de subida da ficha sobre este banco.
func NewBoot(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Boot {
	return Boot{gestureTx: gestureTx, catalogs: catalogs}
}

// inTx roda o corpo numa transação, com o contexto e o caderno DELA: o fato gravado pelo contexto de fora sairia
// fora da transação. O `which` diz, na falha, qual dos passos estourou.
func (b Boot) inTx(ctx context.Context, which string, body func(context.Context, *sqlcgen.Queries) error) error {
	return b.gestureTx.Do(ctx, which, func(ctx context.Context) error { return body(ctx, b.gestureTx.Queries(ctx)) })
}

// RecordMissingGeneses grava a gênese de toda ficha que ainda não tem linha do
// tempo — as de antes do diário. Roda no boot, ANTES da situação das escolhas,
// que grava fato e pede a linha do tempo começada; a ficha que já tem uma não é
// tocada, então rodar de novo não grava nada.
func (b Boot) RecordMissingGeneses(ctx context.Context) error {
	ids, err := b.gestureTx.Queries(ctx).ListCharacterIDsWithoutTimeline(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas sem linha do tempo: %w", err)
	}
	for _, id := range ids {
		if err := b.inTx(ctx, "gravar a gênese", func(ctx context.Context, q *sqlcgen.Queries) error {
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
func (b Boot) RecordPendingMigrations(ctx context.Context) error {
	ids, err := b.gestureTx.Queries(ctx).ListPendingCharacterMigrations(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas migradas: %w", err)
	}
	for _, id := range ids {
		if err := b.inTx(ctx, "gravar a migração da ficha", func(ctx context.Context, q *sqlcgen.Queries) error {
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
func (b Boot) SyncAllLevelChoices(ctx context.Context) error {
	ids, err := b.gestureTx.Queries(ctx).ListCharacterIDs(ctx)
	if err != nil {
		return fmt.Errorf("listar as fichas: %w", err)
	}
	for _, id := range ids {
		row, err := b.gestureTx.Queries(ctx).GetCharacter(ctx, id)
		if err != nil {
			return fmt.Errorf("ler a ficha %d: %w", id, err)
		}
		if err := b.inTx(ctx, "situar as escolhas", func(ctx context.Context, q *sqlcgen.Queries) error {
			return sheet.PlaceLevelChoices(ctx, q, b.catalogs, row)
		}); err != nil {
			return err
		}
	}
	return nil
}

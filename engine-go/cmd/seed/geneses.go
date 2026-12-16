package main

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordSeedGeneses troca a história que o gerador gravou por uma gênese por ficha, montada do que o despejo leva:
// a semente é dado de ANTES do diário, como as fichas de produção que ganham a gênese no boot. Os fatos do gerador
// não serviriam, porque ele grava parte da ficha por fora do fato, e a ficha refeita não bateria com a despejada.
//
// As tabelas da ficha que o despejo não leva são esvaziadas ANTES da gênese: o conteúdo delas não chega ao
// `seed.sql` de qualquer jeito, e a gênese que as levasse refaria uma ficha diferente da carregada.
func recordSeedGeneses(database *sql.DB) error {
	ctx := context.Background()
	if _, err := database.ExecContext(ctx, `DELETE FROM facts`); err != nil {
		return fmt.Errorf("apagar os fatos do gerador: %w", err)
	}
	tables, err := database.QueryContext(ctx,
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'character\_%' ESCAPE '\' ORDER BY name`)
	if err != nil {
		return fmt.Errorf("listar as tabelas da ficha: %w", err)
	}
	var undumped []string
	for tables.Next() {
		var name string
		if err := tables.Scan(&name); err != nil {
			return err
		}
		if !slices.Contains(dumpTables, name) {
			undumped = append(undumped, name)
		}
	}
	if err := tables.Close(); err != nil {
		return err
	}
	for _, table := range undumped {
		// table vem do sqlite_master, e não de fora.
		if _, err := database.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s`, table)); err != nil {
			return fmt.Errorf("esvaziar %s, que o despejo não leva: %w", table, err)
		}
	}
	q := sqlcgen.New(database)
	ids, err := q.ListCharacterIDsWithoutTimeline(ctx)
	if err != nil {
		return err
	}
	gestureTx := journal.NewGestureTx(database, q)
	for _, id := range ids {
		if err := gestureTx.Do(ctx, "gravar a gênese da semente", func(ctx context.Context) error {
			return sheet.RecordGenesis(ctx, gestureTx.Queries(ctx), id)
		}); err != nil {
			return err
		}
	}
	return nil
}

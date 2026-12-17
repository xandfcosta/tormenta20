package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
)

// A MIGRAÇÃO DE DADOS CHEGA À FICHA REFEITA pela marca: a migração que muda linhas da ficha marca a ficha, e o boot
// grava a ficha inteira como ela ficou (`character-migrated`). Sem isso, o decisor decidiria sobre a ficha de antes
// da migração, e a tela mostraria a de depois.
func TestTheBootRecordsTheSheetAMigrationLeft(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	if _, err := f.s.db.ExecContext(ctx, `UPDATE characters SET tibar = 321 WHERE id = ?`, f.charID); err != nil {
		t.Fatalf("simular a migração: %v", err)
	}
	if _, err := f.s.db.ExecContext(ctx,
		`INSERT INTO pending_character_migrations (characterId) VALUES (?)`, f.charID); err != nil {
		t.Fatalf("marcar a ficha migrada: %v", err)
	}

	if err := f.s.RecordPendingMigrations(ctx); err != nil {
		t.Fatalf("gravar as fichas migradas: %v", err)
	}

	inGesture := playerGestureOf(t, f)
	inGesture("ler a ficha migrada", func(ctx context.Context) error {
		dto, err := sheet.LoadRebuilt(ctx, f.s.gestureTx.Queries(ctx), f.s.catalogs, f.charID)
		if err != nil {
			return err
		}
		if dto.Tibar != 321 {
			t.Errorf("a ficha refeita tem T$ %v, e a migração deixou T$ 321", dto.Tibar)
		}
		return nil
	})
	if kinds := timelineKindsOf(t, f); !slices.Contains(kinds, "character-migrated") {
		t.Errorf("a linha do tempo não ganhou a migração: %v", kinds)
	}
	var marks int
	if err := f.s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pending_character_migrations`).Scan(&marks); err != nil {
		t.Fatal(err)
	}
	if marks != 0 {
		t.Errorf("sobraram %d marcas depois do boot", marks)
	}
	if err := f.s.RecordPendingMigrations(ctx); err != nil {
		t.Fatalf("rodar o boot de novo: %v", err)
	}
	kinds := timelineKindsOf(t, f)
	if migrated := len(slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k != "character-migrated" })); migrated != 1 {
		t.Errorf("o boot rodou duas vezes e a linha do tempo tem %d migrações, e não uma: %v", migrated, kinds)
	}
}

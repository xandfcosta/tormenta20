package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// As condições de cada ficha atravessam a migração que as tira da coluna JSON: a ficha caída e sangrando
// continua caída e sangrando, a que não tinha nada continua sem nada, e a coluna sai. O esquema é montado à
// mão, só com o que a migração toca, para o teste valer depois das próximas colunas que saírem.
func TestTheConditionsSurviveTheMoveToTheirOwnTable(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT NOT NULL, activeConditions TEXT NOT NULL DEFAULT '[]')`,
		`INSERT INTO characters (id, name, activeConditions) VALUES
			(1, 'caída e sangrando', '["sangrando","caido"]'),
			(2, 'sem nada', '[]'),
			(3, 'atordoada', '["atordoado"]')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	raw, err := os.ReadFile("migrations/00042_character_active_conditions.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}

	for id, want := range map[int64][]string{1: {"caido", "sangrando"}, 2: nil, 3: {"atordoado"}} {
		rows, err := database.QueryContext(ctx,
			`SELECT conditionId FROM character_active_conditions WHERE characterId = ? ORDER BY conditionId`, id)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var condition string
			if err := rows.Scan(&condition); err != nil {
				t.Fatal(err)
			}
			got = append(got, condition)
		}
		_ = rows.Close()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("a ficha %d saiu da migração com as condições %v, want %v", id, got, want)
		}
	}
	if _, err := database.ExecContext(ctx, `SELECT activeConditions FROM characters`); err == nil {
		t.Error("a coluna activeConditions continua em characters: a lista teria duas verdades")
	}
}

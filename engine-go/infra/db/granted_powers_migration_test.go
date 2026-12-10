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

// Os poderes concedidos de cada ficha atravessam a migração que os tira da coluna JSON: o NOME vira o id do
// catálogo, a ordem da escolha fica, a ficha sem poder continua sem poder, e a coluna sai. Um nome que o mapa
// não conhece passa como está — os leitores já o ignoram, e apagá-lo perderia o dado em silêncio. O esquema é
// montado à mão, só com o que a migração toca.
func TestTheGrantedPowersSurviveTheMoveToTheirOwnTable(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT NOT NULL, godPowers TEXT NOT NULL DEFAULT '')`,
		`INSERT INTO characters (id, name, godPowers) VALUES
			(1, 'devoto de Khalmyr, fora da ordem alfabética', '["Dom da Verdade","Coragem Total"]'),
			(2, 'sem deus', '[]'),
			(3, 'com acento', '["Êxtase da Loucura"]'),
			(4, 'com um nome que o livro não tem', '["Poder Inventado","Bênção do Mana"]')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	raw, err := os.ReadFile("migrations/00043_character_granted_powers.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}

	want := map[int64][]string{
		1: {"dom-da-verdade", "coragem-total"},
		2: nil,
		3: {"extase-da-loucura"},
		4: {"Poder Inventado", "bencao-do-mana"},
	}
	for id, expected := range want {
		rows, err := database.QueryContext(ctx,
			`SELECT powerId FROM character_granted_powers WHERE characterId = ? ORDER BY id`, id)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var power string
			if err := rows.Scan(&power); err != nil {
				t.Fatal(err)
			}
			got = append(got, power)
		}
		_ = rows.Close()
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("a ficha %d saiu da migração com %v; want %v", id, got, expected)
		}
	}
	if _, err := database.ExecContext(ctx, `SELECT godPowers FROM characters`); err == nil {
		t.Error("a coluna godPowers continua na tabela characters depois da migração")
	}
}

package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// O ELEMENTO E O MORTO-VIVO VIRAM A VARIEDADE, na tabela e nos fatos gravados: a lista de parceiros do efeito aplicado e a
// linha dentro do fato de ficha inteira. O parceiro sem variedade fica como estava, e a ficha tocada fica marcada para o
// boot. O esquema é montado à mão, só com o que a migração toca.
func TestTheElementAndTheUndeadBecomeTheVarietyEverywhereTheyAreStored(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	previous, err := os.ReadFile("migrations/00054_effect_partner_nature.sql")
	if err != nil {
		t.Fatal(err)
	}
	// A tabela é a que a 00054 deixou, e não uma cópia dela escrita aqui.
	_, rest, _ := strings.Cut(string(previous), "DROP TABLE effect_partners;")
	table, _, _ := strings.Cut(rest, "INSERT INTO")
	for _, statement := range []string{
		`CREATE TABLE active_effects (id INTEGER PRIMARY KEY, characterId INTEGER)`,
		`CREATE TABLE facts (id INTEGER PRIMARY KEY, kind TEXT, payload TEXT, characterId INTEGER)`,
		`CREATE TABLE pending_character_migrations (characterId INTEGER PRIMARY KEY)`,
		table,
		`INSERT INTO active_effects VALUES (10, 1), (20, 2), (30, 3)`,
		`INSERT INTO effect_partners (effectId, position, type, tier, sizeSteps, maxPmPenalty, secondType, element, withAlly, raises, nature) VALUES
			(10, 1, 'trobo', 'mestre', 1, 0, 'guardiao', 'terra', 1, '', ''),
			(20, 1, '', 'iniciante', 0, 0, '', '', 0, '', 'zumbi'),
			(30, 2, 'ponei', 'mestre', 0, 3, '', '', 0, 'x', '')`,
		`INSERT INTO facts VALUES
			(1, 'effect-applied', '{"effect":{"id":10,"modifiers":"[{\"element\":\"fogo\"}]"},"partners":[{"position":1,"type":"trobo","element":"terra","withAlly":true},{"position":2,"type":"ponei"},{"position":3,"type":"","nature":"zumbi"}]}', 1),
			(2, 'effect-applied', '{"effect":{"id":11}}', 1),
			(3, 'character-portrait', '{"rows":[{"table":"active_effects","key":{"id":20},"row":{"id":20}},{"table":"effect_partners","key":{"effectId":20,"position":1},"row":{"effectId":20,"element":"","nature":"zumbi","type":""}}]}', 2),
			(4, 'arcane-bolt', '{"element":"fogo"}', 1)`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	raw, err := os.ReadFile("migrations/00055_effect_partner_variety.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}
	for _, c := range []struct{ query, want string }{
		{`SELECT group_concat(effectId || ':' || type || ':' || secondType || ':' || variety || ':' || withAlly || ':' || raises || ':' || maxPmPenalty, ' ')
			FROM (SELECT * FROM effect_partners ORDER BY effectId)`, "10:trobo:guardiao:terra:1::0 20:::zumbi:0::0 30:ponei:::0:x:3"},
		{`SELECT payload FROM facts WHERE id = 1`, `{"effect":{"id":10,"modifiers":"[{\"element\":\"fogo\"}]"},"partners":[` +
			`{"position":1,"type":"trobo","withAlly":true,"variety":"terra"},{"position":2,"type":"ponei"},{"position":3,"type":"","variety":"zumbi"}]}`},
		{`SELECT payload FROM facts WHERE id = 2`, `{"effect":{"id":11}}`},
		{`SELECT payload FROM facts WHERE id = 3`, `{"rows":[{"table":"active_effects","key":{"id":20},"row":{"id":20}},` +
			`{"table":"effect_partners","key":{"effectId":20,"position":1},"row":{"effectId":20,"type":"","variety":"zumbi"}}]}`},
		{`SELECT payload FROM facts WHERE id = 4`, `{"element":"fogo"}`},
		{`SELECT group_concat(characterId, ' ') FROM (SELECT * FROM pending_character_migrations ORDER BY characterId)`, "1 2"},
	} {
		var got string
		if err := database.QueryRowContext(ctx, c.query).Scan(&got); err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if got != c.want {
			t.Errorf("%s\n  deu    %s\n  queria %s", c.query, got, c.want)
		}
	}
}

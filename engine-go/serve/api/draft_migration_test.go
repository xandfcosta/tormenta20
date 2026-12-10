package api

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A migração põe os dados antigos na regra: quem está em campanha vira ficha que joga, e o
// rascunho perde o que tinha de jogo. Sem isso o herói ferido continuaria ferido na lista.
//
// O esquema é montado à mão, só com as tabelas que a migração toca e na forma da época: rodá-la sobre o
// esquema de hoje deixa de ser possível a cada coluna que sai (a das condições já saiu).
func TestTheMigrationCleansDraftsAndKeepsWhatPlays(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	const draftID, memberID, campaignID = 1, 2, 7
	playTables := []string{"character_damage", "active_effects", "character_conditionals", "character_power_uses", "character_stances", "character_nonlethal_damage"}
	statements := []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, campaignId INTEGER, activeConditions TEXT NOT NULL DEFAULT '[]')`,
		`CREATE TABLE campaign_members (campaignId INTEGER NOT NULL, characterId INTEGER NOT NULL)`,
		// O membro chega SEM campanha na ficha: é o dado antigo que a migração conserta.
		`INSERT INTO characters (id, campaignId, activeConditions) VALUES (1, NULL, '["caido"]'), (2, NULL, '["caido"]')`,
		`INSERT INTO campaign_members (campaignId, characterId) VALUES (7, 2)`,
	}
	for _, table := range playTables {
		statements = append(statements,
			`CREATE TABLE `+table+` (characterId INTEGER NOT NULL)`,
			`INSERT INTO `+table+` (characterId) VALUES (1), (2)`)
	}
	for _, statement := range statements {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	raw, err := os.ReadFile("../../infra/db/migrations/00023_draft_without_play_state.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}

	count := func(table string, id int64) int {
		t.Helper()
		var n int
		if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table+` WHERE characterId = ?`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range playTables {
		if got := count(table, draftID); got != 0 {
			t.Errorf("o rascunho ficou com %d linhas em %s", got, table)
		}
		if got := count(table, memberID); got == 0 {
			t.Errorf("a ficha de campanha perdeu %s", table)
		}
	}
	conditionsOf := func(id int64) string {
		t.Helper()
		var conditions string
		if err := database.QueryRowContext(ctx, `SELECT activeConditions FROM characters WHERE id = ?`, id).Scan(&conditions); err != nil {
			t.Fatal(err)
		}
		return conditions
	}
	if got := conditionsOf(draftID); got != "[]" {
		t.Errorf("o rascunho ficou com as condições %s", got)
	}
	if got := conditionsOf(memberID); got != `["caido"]` {
		t.Errorf("a ficha de campanha perdeu as condições: ficou %s", got)
	}
	var campaign sql.NullInt64
	if err := database.QueryRowContext(ctx, `SELECT campaignId FROM characters WHERE id = ?`, memberID).Scan(&campaign); err != nil {
		t.Fatal(err)
	}
	if !campaign.Valid || campaign.Int64 != campaignID {
		t.Errorf("a ficha em campanha devia apontar a campanha %d, e ficou %v", campaignID, campaign)
	}
}

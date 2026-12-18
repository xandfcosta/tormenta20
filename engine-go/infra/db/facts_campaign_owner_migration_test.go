package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// O DIÁRIO GANHA A CAMPANHA COMO DONA SEM PERDER NADA: os fatos que havia voltam com o MESMO id, que é a ordem
// global que junta as abas e a sessão, e a sequência do AUTOINCREMENT continua onde estava, para o id de um fato
// apagado não voltar. Depois dela, o fato da campanha entra, o que tem dois donos ou nenhum é recusado, e apagar a
// campanha leva a história dela. O esquema é montado à mão, só com o que a migração toca.
func TestTheDiaryGainsTheCampaignAsOwnerAndKeepsItsFacts(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	database.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = database.Close() })
	before, err := os.ReadFile("migrations/00045_facts.sql")
	if err != nil {
		t.Fatal(err)
	}
	oldFacts, _, _ := strings.Cut(string(before), "-- +goose Down")
	for _, statement := range []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE campaigns (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE sessions (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE characters (id INTEGER PRIMARY KEY)`,
		oldFacts,
		`INSERT INTO users VALUES (1)`,
		`INSERT INTO campaigns VALUES (3), (4)`,
		`INSERT INTO sessions VALUES (7)`,
		`INSERT INTO characters VALUES (8)`,
		`INSERT INTO facts (id, timeline, position, kind, payload, actorId, recordedAt, sessionId, characterId) VALUES
			(1, 'session/7', 1, 'session-genesis', '{}', 1, 't1', 7, NULL),
			(2, 'character/8', 1, 'character-genesis', '{}', NULL, 't2', NULL, 8),
			(5, 'session/7', 2, 'turn-passed', '{}', 1, 't5', 7, NULL),
			(9, 'session/7', 3, 'turn-passed', '{}', 1, 't9', 7, NULL)`,
		// O fato 9 sai: a sequência fica em 9, e é ela que impede o 9 de voltar.
		`DELETE FROM facts WHERE id = 9`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	raw, err := os.ReadFile("migrations/00049_facts_campaign_owner.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}

	for _, c := range []struct{ query, want string }{
		{`SELECT group_concat(id || ':' || kind || ':' || recordedAt, ' ') FROM (SELECT * FROM facts ORDER BY id)`,
			"1:session-genesis:t1 2:character-genesis:t2 5:turn-passed:t5"},
		{`SELECT seq FROM sqlite_sequence WHERE name = 'facts'`, "9"},
		{`SELECT count(*) FROM sqlite_master WHERE name IN ('facts_copy', 'facts_sequence')`, "0"},
	} {
		var got string
		if err := database.QueryRowContext(ctx, c.query).Scan(&got); err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if got != c.want {
			t.Errorf("%s = %q; want %q", c.query, got, c.want)
		}
	}

	if _, err := database.ExecContext(ctx, `INSERT INTO facts (timeline, position, kind, payload, recordedAt, campaignId)
		VALUES ('campaign/3', 1, 'campaign-genesis', '{}', 't10', 3), ('campaign/4', 1, 'campaign-genesis', '{}', 't11', 4)`); err != nil {
		t.Fatalf("o fato da campanha foi recusado: %v", err)
	}
	var first int64
	if err := database.QueryRowContext(ctx, `SELECT id FROM facts WHERE timeline = 'campaign/3'`).Scan(&first); err != nil {
		t.Fatal(err)
	}
	if first != 10 {
		t.Errorf("o fato novo ganhou o id %d, e o 9, apagado, não pode voltar: want 10", first)
	}
	for which, insert := range map[string]string{
		"dois donos": `INSERT INTO facts (timeline, position, kind, payload, recordedAt, sessionId, campaignId)
			VALUES ('x', 1, 'k', '{}', 't', 7, 3)`,
		"nenhum dono": `INSERT INTO facts (timeline, position, kind, payload, recordedAt) VALUES ('y', 1, 'k', '{}', 't')`,
	} {
		if _, err := database.ExecContext(ctx, insert); err == nil {
			t.Errorf("o fato com %s entrou no diário", which)
		}
	}

	if _, err := database.ExecContext(ctx, `DELETE FROM campaigns WHERE id = 3`); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := database.QueryRowContext(ctx, `SELECT count(*) FROM facts WHERE campaignId IS NOT NULL`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 1 {
		t.Errorf("apagar a campanha 3 deixou %d fatos de campanha; want 1, o da campanha 4", left)
	}
}

package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// A MUDANÇA DE LINHA QUE A FICHA REFEITA APLICARIA DIFERENTE NÃO CHEGA AO BANCO. As tabelas e a ficha refeita leem
// a mesma lista de mudanças; o que as separaria é o que só o esquema sabe — a chave primária, as colunas, o padrão
// da coluna esquecida, a linha que não existe —, e é aí que a gravação recusa, dizendo o que está errado.
func TestTheRowChangesRefuseWhatTheReplayWouldApplyDifferently(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sheet.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT NOT NULL, updatedAt TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE character_active_conditions (characterId INTEGER NOT NULL, conditionId TEXT NOT NULL,
			PRIMARY KEY (characterId, conditionId))`,
		`CREATE TABLE campaigns (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`INSERT INTO characters (id, name) VALUES (1, 'Kael')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	// O controle: as três formas, e a condição posta duas vezes continua uma linha.
	condition := PutRow("character_active_conditions", map[string]any{"characterId": 1, "conditionId": "caido"},
		"characterId", "conditionId")
	if err := WriteCharacterRows(ctx, database, condition, condition,
		PatchRow("characters", map[string]any{"id": 1}, map[string]any{"updatedAt": "2026-12-01T10:00:00.000Z"}),
		PutRow("characters", map[string]any{"id": 2, "name": "Lin", "updatedAt": "x"}, "id"),
		DeleteRow("characters", map[string]any{"id": 2}),
	); err != nil {
		t.Fatalf("o controle, sem erro nenhum, foi recusado: %v", err)
	}
	var conditions int
	var stamp string
	if err := database.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM character_active_conditions),
		(SELECT updatedAt FROM characters WHERE id = 1)`).Scan(&conditions, &stamp); err != nil {
		t.Fatal(err)
	}
	if conditions != 1 || stamp != "2026-12-01T10:00:00.000Z" {
		t.Fatalf("o controle deixou %d condições e o carimbo %q", conditions, stamp)
	}

	for refusal, change := range map[string]RowChange{
		"não é da ficha":  PutRow("campaigns", map[string]any{"id": 1, "name": "x"}, "id"),
		"não é a de":      DeleteRow("character_active_conditions", map[string]any{"characterId": 1}),
		"não existe em":   PatchRow("characters", map[string]any{"id": 1}, map[string]any{"updateAt": "x"}),
		"a linha inteira": PutRow("characters", map[string]any{"id": 3, "name": "Rui"}, "id"),
		"devia alcançar":  PatchRow("characters", map[string]any{"id": 9}, map[string]any{"name": "x"}),
		"que é da chave": PatchRow("character_active_conditions",
			map[string]any{"characterId": 1, "conditionId": "caido"}, map[string]any{"conditionId": "x"}),
	} {
		err := WriteCharacterRows(ctx, database, change)
		if err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("a mudança %+v devia ser recusada com %q, e deu %v", change, refusal, err)
		}
	}
}

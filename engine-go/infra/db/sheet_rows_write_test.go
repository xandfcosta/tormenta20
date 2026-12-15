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

// O APAGAR QUE LEVARIA FILHOS É RECUSADO. No banco, apagar um efeito leva as cargas dele pela chave estrangeira; a
// ficha refeita apaga só a linha pedida. O fato que apaga o pai apaga antes os filhos, e a lista dele continua
// sendo tudo o que mudou.
func TestTheRowDeleteRefusesToTakeRowsThatPointAtIt(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sheet.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE active_effects (id INTEGER PRIMARY KEY,
			characterId INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE)`,
		`CREATE TABLE effect_charges (effectId INTEGER PRIMARY KEY REFERENCES active_effects(id) ON DELETE CASCADE,
			used INTEGER NOT NULL)`,
		`INSERT INTO characters (id, name) VALUES (1, 'Kael')`,
		`INSERT INTO active_effects (id, characterId) VALUES (5, 1), (6, 1)`,
		`INSERT INTO effect_charges (effectId, used) VALUES (5, 2)`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	err = WriteCharacterRows(ctx, database, DeleteRow("active_effects", map[string]any{"id": 5}))
	if err == nil || !strings.Contains(err.Error(), "effect_charges") {
		t.Fatalf("apagar o efeito 5 levaria a carga dele, e deu %v", err)
	}
	if err := WriteCharacterRows(ctx, database, DeleteRow("active_effects", map[string]any{"id": 6}),
		DeleteRow("effect_charges", map[string]any{"effectId": 5}),
		DeleteRow("active_effects", map[string]any{"id": 5})); err != nil {
		t.Fatalf("o efeito sem filhos, e o que teve os filhos apagados antes, saem sem erro: %v", err)
	}
	var left int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM active_effects`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("sobraram %d efeitos (%v)", left, err)
	}
}

// O APAGAR POR CHAVE PARCIAL LEVA TODAS AS LINHAS QUE ELE ALCANÇA, E SÓ ELAS, e recusa como o apagar de uma linha
// a que tem filhos — também quando o filho aponta por chave composta, como a escolha do encanto aponta para o
// encanto (item e encanto). É assim que o item sai com o que pende dele, cada tabela dita no fato.
func TestTheRowsDeletedByAPartialKeyGoTogetherAndRefuseTheirChildren(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sheet.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE character_items (id INTEGER PRIMARY KEY, characterId INTEGER NOT NULL, name TEXT NOT NULL)`,
		`CREATE TABLE character_item_enchants (itemId INTEGER NOT NULL REFERENCES character_items(id) ON DELETE CASCADE,
			enchantId TEXT NOT NULL, PRIMARY KEY (itemId, enchantId))`,
		`CREATE TABLE character_item_enchant_choices (itemId INTEGER NOT NULL, enchantId TEXT NOT NULL,
			choice TEXT NOT NULL, PRIMARY KEY (itemId, enchantId),
			FOREIGN KEY (itemId, enchantId) REFERENCES character_item_enchants(itemId, enchantId) ON DELETE CASCADE)`,
		`INSERT INTO character_items (id, characterId, name) VALUES (5, 1, 'Espada'), (6, 1, 'Machado')`,
		`INSERT INTO character_item_enchants (itemId, enchantId) VALUES (5, 'anticriatura'), (5, 'formidavel'),
			(6, 'formidavel')`,
		`INSERT INTO character_item_enchant_choices (itemId, enchantId, choice) VALUES (5, 'anticriatura', 'morto-vivo')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	count := func(table string) int {
		t.Helper()
		var n int
		if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	enchantsOfFive := DeleteRowsWhere("character_item_enchants", map[string]any{"itemId": 5})
	err = WriteCharacterRows(ctx, database, enchantsOfFive)
	if err == nil || !strings.Contains(err.Error(), "character_item_enchant_choices") {
		t.Fatalf("apagar os encantos do item 5 levaria a escolha da Anticriatura, e deu %v", err)
	}
	for refusal, change := range map[string]RowChange{
		"não existe em":      DeleteRowsWhere("character_item_enchants", map[string]any{"item": 5}),
		"sem coluna nenhuma": DeleteRowsWhere("character_item_enchants", map[string]any{}),
	} {
		if err := WriteCharacterRows(ctx, database, change); err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("a mudança %+v devia ser recusada com %q, e deu %v", change, refusal, err)
		}
	}
	if err := WriteCharacterRows(ctx, database,
		DeleteRowsWhere("character_item_enchant_choices", map[string]any{"itemId": 5}), enchantsOfFive,
		DeleteRow("character_items", map[string]any{"id": 5})); err != nil {
		t.Fatalf("os netos, os filhos e o item, nessa ordem, saem sem erro: %v", err)
	}
	if items, enchants := count("character_items"), count("character_item_enchants"); items != 1 || enchants != 1 {
		t.Fatalf("o item 6 e o encanto dele deviam ficar: sobraram %d itens e %d encantos", items, enchants)
	}
}

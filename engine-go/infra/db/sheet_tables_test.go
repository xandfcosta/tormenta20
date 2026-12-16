package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"t20engine/infra/db/sqlcgen"
)

// A GÊNESE NÃO SAI PELA METADE. A leitura do esquema que para no meio — a lista das tabelas ou as colunas de uma
// delas — é erro, e não uma ficha com tabelas a menos: a gênese fica gravada como a ficha inicial do personagem.
func TestTheCharacterRowsRefuseASchemaReadThatStopsHalfway(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "sheet.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE character_active_conditions (characterId INTEGER NOT NULL, conditionId TEXT NOT NULL,
			PRIMARY KEY (characterId, conditionId))`,
		`INSERT INTO characters (id, name) VALUES (1, 'Kael')`,
		`INSERT INTO character_active_conditions VALUES (1, 'caido')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := CharacterRows(ctx, database, 1)
	if err != nil || len(rows) != 2 {
		t.Fatalf("o controle, sem falha, devia ler as duas linhas: %d linhas, erro %v", len(rows), err)
	}

	// O SQLite estoura o abs do menor inteiro AO PASSAR pela segunda linha: o Next para e o erro fica no Err.
	for which, halting := range map[string]haltingConn{
		"a lista das tabelas": {DBTX: database, of: "sqlite_master", query: `SELECT
			CASE WHEN n = 1 THEN 'characters' ELSE abs(-9223372036854775807 - 1) END
			FROM (SELECT 1 AS n UNION ALL SELECT 2)`},
		// Só a das condições, e parando depois da coluna que a liga ao personagem: sem o Err, ela sairia válida
		// e sem o conditionId.
		"as colunas": {DBTX: database, of: "pragma_table_info", table: "character_active_conditions", query: `SELECT
			CASE WHEN n = 1 THEN 'characterId' ELSE abs(-9223372036854775807 - 1) END, 1, 'INTEGER'
			FROM (SELECT 1 AS n UNION ALL SELECT 2)`},
	} {
		if _, err := CharacterRows(ctx, halting, 1); err == nil {
			t.Errorf("a leitura de %s parou no meio, e a gênese saiu sem erro", which)
		}
	}
}

// haltingConn troca a consulta que menciona `of` (e, com `table`, só a dessa tabela) por `query`, que para no
// meio da iteração.
type haltingConn struct {
	sqlcgen.DBTX
	of, table, query string
}

func (c haltingConn) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if strings.Contains(query, c.of) && (c.table == "" || len(args) > 0 && args[0] == c.table) {
		return c.DBTX.QueryContext(ctx, c.query)
	}
	return c.DBTX.QueryContext(ctx, query, args...)
}

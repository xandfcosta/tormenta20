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
func TestTheSheetRowsRefuseASchemaReadThatStopsHalfway(t *testing.T) {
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

	rows, err := SheetRows.Rows(ctx, database, 1)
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
		if _, err := SheetRows.Rows(ctx, halting, 1); err == nil {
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

// A CAMPANHA É OUTRA FAMÍLIA DE LINHAS: `campaigns` e toda `campaign_*`, achadas pelo ESQUEMA como as da ficha. A
// gênese de uma campanha leva as linhas dela e de nenhuma outra, e não leva a ficha, que tem `campaignId` mas é da
// família dela. A gravação da campanha recusa a tabela da ficha, e a da ficha, a da campanha.
func TestTheCampaignRowsAreTheCampaignAndItsTablesAndNothingElse(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE campaigns (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE campaign_creatures (id INTEGER PRIMARY KEY, campaignId INTEGER NOT NULL, name TEXT NOT NULL)`,
		`CREATE TABLE characters (id INTEGER PRIMARY KEY, campaignId INTEGER, name TEXT NOT NULL)`,
		`INSERT INTO campaigns VALUES (1, 'Mesa'), (2, 'Outra mesa')`,
		`INSERT INTO campaign_creatures VALUES (10, 1, 'Goblin'), (11, 2, 'Orc')`,
		`INSERT INTO characters VALUES (5, 1, 'Kael')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := CampaignRows.Rows(ctx, database, 1)
	if err != nil {
		t.Fatalf("ler a campanha 1: %v", err)
	}
	var read []string
	for _, row := range rows {
		read = append(read, row.Table+" "+string(row.Key))
	}
	if want := []string{`campaign_creatures {"id":10}`, `campaigns {"id":1}`}; strings.Join(read, "; ") != strings.Join(want, "; ") {
		t.Errorf("a gênese da campanha 1 leu %v; want %v", read, want)
	}

	if err := CampaignRows.Write(ctx, database, PatchRow("characters", map[string]any{"id": 5},
		map[string]any{"name": "Outro"})); err == nil || !strings.Contains(err.Error(), "não é da campanha") {
		t.Errorf("a gravação da campanha aceitou a tabela da ficha (erro %v)", err)
	}
	if err := SheetRows.Write(ctx, database, PatchRow("campaign_creatures", map[string]any{"id": 10},
		map[string]any{"name": "Outro"})); err == nil || !strings.Contains(err.Error(), "não é da ficha") {
		t.Errorf("a gravação da ficha aceitou a tabela da campanha (erro %v)", err)
	}
}

// A TABELA SEM CHAVE PRIMÁRIA tem a linha inteira como chave: duas linhas diferentes do mesmo dono são duas no
// estado refeito, e não a mesma chave vazia, em que a segunda apagaria a primeira.
func TestATableWithoutAPrimaryKeyIsKeyedByTheWholeRow(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE campaigns (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE campaign_without_key (campaignId INTEGER NOT NULL, term TEXT NOT NULL)`,
		`INSERT INTO campaigns VALUES (1)`,
		`INSERT INTO campaign_without_key VALUES (1, 'a'), (1, 'b')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := CampaignRows.Rows(ctx, database, 1)
	if err != nil {
		t.Fatal(err)
	}
	var state RowState
	if err := state.Start(rows); err != nil {
		t.Fatal(err)
	}
	if got := len(state.Rows["campaign_without_key"]); got != 2 {
		t.Errorf("o estado refeito tem %d linhas (%v); want 2", got, state.Rows["campaign_without_key"])
	}
}

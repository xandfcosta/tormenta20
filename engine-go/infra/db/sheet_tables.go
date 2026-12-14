package db

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"t20engine/infra/db/sqlcgen"
)

// IsSheetTable diz se a tabela é da FICHA: `characters`, toda `character_*` e as dos efeitos ativos. A ficha não
// é um JSON numa coluna, e sim as linhas destas tabelas, e são elas que o guarda do diário cobra.
//
// Pelo PREFIXO, e não por lista: uma tabela nova `character_*` cai no guarda do diário sem ninguém lembrar dela.
func IsSheetTable(name string) bool {
	switch name {
	case "characters", "active_effects", "effect_charges", "effect_cast_augments":
		return true
	}
	return strings.HasPrefix(name, "character_")
}

// CharacterRow é uma linha de uma tabela da ficha: a chave primária e a linha inteira, em JSON, com as colunas
// pelo nome do esquema.
type CharacterRow struct {
	Table string          `json:"table"`
	Key   json.RawMessage `json:"key"`
	Row   json.RawMessage `json:"row"`
}

// CharacterRows são todas as linhas da ficha de um personagem, tabela a tabela, lidas por `conn` (a transação do
// gesto). É a GÊNESE da linha do tempo dele: a ficha como estava quando o diário começou a contá-la.
//
// As tabelas e as colunas vêm do ESQUEMA, e não de uma lista: a tabela nova da ficha entra na gênese sem ninguém
// lembrar dela.
func CharacterRows(ctx context.Context, conn sqlcgen.DBTX, characterID int64) ([]CharacterRow, error) {
	shapes, err := sheetShapes(ctx, conn)
	if err != nil {
		return nil, err
	}
	var out []CharacterRow
	for _, s := range shapes {
		query := fmt.Sprintf("SELECT %s, %s FROM %s WHERE %s = ? ORDER BY rowid",
			jsonObjectOf(s.table, s.key), jsonObjectOf(s.table, s.columns), s.table, s.characterOf())
		rows, err := conn.QueryContext(ctx, query, characterID)
		if err != nil {
			return nil, fmt.Errorf("ler as linhas de %s do personagem %d: %w", s.table, characterID, err)
		}
		for rows.Next() {
			var key, row string
			if err := rows.Scan(&key, &row); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, CharacterRow{Table: s.table, Key: json.RawMessage(key), Row: json.RawMessage(row)})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// sheetShape é a forma de uma tabela da ficha: as colunas na ordem do esquema e as da chave primária.
type sheetShape struct {
	table   string
	columns []string
	key     []string
}

func sheetShapes(ctx context.Context, conn sqlcgen.DBTX) ([]sheetShape, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listar as tabelas da ficha: %w", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		if IsSheetTable(name) {
			tables = append(tables, name)
		}
	}
	rows.Close()
	// Uma leitura que para no meio daria uma gênese com tabelas a menos, gravada como a ficha inicial para sempre.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar as tabelas da ficha: %w", err)
	}
	shapes := make([]sheetShape, 0, len(tables))
	for _, table := range tables {
		shape, err := sheetShapeOf(ctx, conn, table)
		if err != nil {
			return nil, err
		}
		shapes = append(shapes, shape)
	}
	return shapes, nil
}

func sheetShapeOf(ctx context.Context, conn sqlcgen.DBTX, table string) (sheetShape, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name, pk, type FROM pragma_table_info(?) ORDER BY cid`, table)
	if err != nil {
		return sheetShape{}, fmt.Errorf("ler as colunas de %s: %w", table, err)
	}
	defer rows.Close()
	shape := sheetShape{table: table}
	keyAt := map[string]int{}
	for rows.Next() {
		var name, kind string
		var pk int
		if err := rows.Scan(&name, &pk, &kind); err != nil {
			return sheetShape{}, err
		}
		if strings.EqualFold(kind, "BLOB") {
			return sheetShape{}, fmt.Errorf("a coluna %s.%s é BLOB, e a gênese da ficha a lê por json_object, que não a aceita",
				table, name)
		}
		shape.columns = append(shape.columns, name)
		if pk > 0 {
			shape.key = append(shape.key, name)
			keyAt[name] = pk
		}
	}
	if err := rows.Err(); err != nil {
		return sheetShape{}, fmt.Errorf("ler as colunas de %s: %w", table, err)
	}
	slices.SortFunc(shape.key, func(a, b string) int { return keyAt[a] - keyAt[b] })
	if shape.characterOf() == "" {
		return sheetShape{}, fmt.Errorf("a tabela %s da ficha não chega ao personagem: ela precisa de characterId, ou "+
			"de itemId/effectId que o characterOf saiba seguir", table)
	}
	return shape, nil
}

// characterOf é a expressão SQL que acha o personagem da linha: a própria linha, a coluna `characterId`, ou o
// item e o efeito de que ela pende. Vazio quando a tabela não chega ao personagem.
func (s sheetShape) characterOf() string {
	switch {
	case s.table == "characters":
		return s.table + ".id"
	case slices.Contains(s.columns, "characterId"):
		return s.table + ".characterId"
	case slices.Contains(s.columns, "itemId"):
		return "(SELECT characterId FROM character_items WHERE id = " + s.table + ".itemId)"
	case slices.Contains(s.columns, "effectId"):
		return "(SELECT characterId FROM active_effects WHERE id = " + s.table + ".effectId)"
	}
	return ""
}

func jsonObjectOf(table string, columns []string) string {
	pairs := make([]string, len(columns))
	for i, c := range columns {
		pairs[i] = fmt.Sprintf("'%s', %s.%s", c, table, c)
	}
	return "json_object(" + strings.Join(pairs, ", ") + ")"
}

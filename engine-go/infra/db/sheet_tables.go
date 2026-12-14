package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// IsSheetTable diz se a tabela é da FICHA: `characters`, toda `character_*` e as dos efeitos ativos. A ficha não
// é um JSON numa coluna, e sim as linhas destas tabelas; gatilhos copiam cada linha gravada para a espera
// (`sheet_rows`), de onde a transação faz o fato do herói antes do commit (ver "O diário" em docs/infra.md).
//
// Pelo PREFIXO, e não por lista: uma tabela nova `character_*` entra no diário sem ninguém lembrar dela, e o
// `TestEverySheetTableHasItsTriggers` cobra os gatilhos dela.
func IsSheetTable(name string) bool {
	switch name {
	case "characters", "active_effects", "effect_charges", "effect_cast_augments":
		return true
	}
	return strings.HasPrefix(name, "character_")
}

// Querier é o que a leitura das tabelas da ficha precisa do banco: o `*sql.DB` ou a `*sql.Tx` do gesto.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// SheetShape é a forma de uma tabela da ficha: as colunas na ordem do esquema e as da chave primária.
type SheetShape struct {
	Table   string
	Columns []string
	Key     []string
}

// SheetShapes lê do esquema a forma de toda tabela da ficha, em ordem de nome.
func SheetShapes(ctx context.Context, conn Querier) ([]SheetShape, error) {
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
	shapes := make([]SheetShape, 0, len(tables))
	for _, table := range tables {
		shape, err := sheetShapeOf(ctx, conn, table)
		if err != nil {
			return nil, err
		}
		shapes = append(shapes, shape)
	}
	return shapes, nil
}

func sheetShapeOf(ctx context.Context, conn Querier, table string) (SheetShape, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name, pk, type FROM pragma_table_info(?) ORDER BY cid`, table)
	if err != nil {
		return SheetShape{}, fmt.Errorf("ler as colunas de %s: %w", table, err)
	}
	defer rows.Close()
	shape := SheetShape{Table: table}
	keyAt := map[string]int{}
	for rows.Next() {
		var name, kind string
		var pk int
		if err := rows.Scan(&name, &pk, &kind); err != nil {
			return SheetShape{}, err
		}
		if strings.EqualFold(kind, "BLOB") {
			return SheetShape{}, fmt.Errorf("a coluna %s.%s é BLOB, e o json_object do diário da ficha não a aceita", table, name)
		}
		shape.Columns = append(shape.Columns, name)
		if pk > 0 {
			shape.Key = append(shape.Key, name)
			keyAt[name] = pk
		}
	}
	slices.SortFunc(shape.Key, func(a, b string) int { return keyAt[a] - keyAt[b] })
	if shape.HeroOf("x") == "" {
		return SheetShape{}, fmt.Errorf("a tabela %s da ficha não chega ao herói: ela precisa de characterId, ou de "+
			"itemId/effectId que o HeroOf saiba seguir", table)
	}
	return shape, nil
}

// HeroOf é a expressão SQL que acha o herói da linha `row` (NEW, OLD ou o nome da tabela): a própria linha, a
// coluna `characterId`, ou o item e o efeito de que ela pende. Vazio quando a tabela não chega ao herói.
func (s SheetShape) HeroOf(row string) string {
	switch {
	case s.Table == "characters":
		return row + ".id"
	case slices.Contains(s.Columns, "characterId"):
		return row + ".characterId"
	case slices.Contains(s.Columns, "itemId"):
		return "(SELECT characterId FROM character_items WHERE id = " + row + ".itemId)"
	case slices.Contains(s.Columns, "effectId"):
		return "(SELECT characterId FROM active_effects WHERE id = " + row + ".effectId)"
	}
	return ""
}

// JSONOf é o `json_object` das colunas da linha `row`.
func JSONOf(row string, columns []string) string {
	pairs := make([]string, len(columns))
	for i, c := range columns {
		pairs[i] = fmt.Sprintf("'%s', %s.%s", c, row, c)
	}
	return "json_object(" + strings.Join(pairs, ", ") + ")"
}

// HeroRow é uma linha de uma tabela da ficha: a chave e a linha inteira, em JSON.
type HeroRow struct {
	Table string
	Key   json.RawMessage
	Row   json.RawMessage
}

// HeroRows são todas as linhas da ficha de um herói, tabela a tabela. É a GÊNESE preguiçosa dele: quem chama
// desfaz por cima o que o gesto em curso gravou.
func HeroRows(ctx context.Context, conn Querier, shapes []SheetShape, heroID int64) ([]HeroRow, error) {
	var out []HeroRow
	for _, s := range shapes {
		query := fmt.Sprintf("SELECT %s, %s FROM %s WHERE %s = ? ORDER BY rowid",
			JSONOf(s.Table, s.Key), JSONOf(s.Table, s.Columns), s.Table, s.HeroOf(s.Table))
		rows, err := conn.QueryContext(ctx, query, heroID)
		if err != nil {
			return nil, fmt.Errorf("ler as linhas de %s do herói %d: %w", s.Table, heroID, err)
		}
		for rows.Next() {
			var key, row string
			if err := rows.Scan(&key, &row); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, HeroRow{Table: s.Table, Key: json.RawMessage(key), Row: json.RawMessage(row)})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

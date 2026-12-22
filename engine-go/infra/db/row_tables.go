package db

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"t20engine/infra/db/sqlcgen"
)

// RowFamily é um estado do jogo que mora nas LINHAS de várias tabelas, e não num JSON numa coluna: a ficha de um
// personagem e a campanha. O fato de cada um diz a mudança como dado (`RowChange`), e duas coisas a aplicam sem
// conhecer fato nenhum: a projeção nas tabelas (`Write`) e o estado refeito em memória (`RowState`). A família diz
// quais tabelas são dela e como uma linha chega ao dono; as tabelas e as colunas vêm do ESQUEMA, e não de uma
// lista, e por isso a tabela nova da família não pede código aqui.
type RowFamily struct {
	// name é como a recusa chama a família ("ficha", "campanha").
	name string
	// owns diz se a tabela é da família.
	owns func(table string) bool
	// ownerOf é a expressão SQL que acha o dono da linha, ou vazio quando a tabela não chega a ele.
	ownerOf func(rowShape) string
	// ownerHint diz o que falta à tabela que não chega ao dono.
	ownerHint string
}

// SheetRows é a FICHA: `characters`, toda `character_*` e as dos efeitos ativos. O dono é o personagem.
//
// Pelo PREFIXO, e não por lista: uma tabela nova `character_*` cai no guarda do diário sem ninguém lembrar dela.
var SheetRows = RowFamily{
	name: "ficha",
	owns: func(table string) bool {
		switch table {
		case "characters", "active_effects", "effect_charges", "effect_cast_augments":
			return true
		}
		return strings.HasPrefix(table, "character_")
	},
	ownerOf: func(s rowShape) string {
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
	},
	ownerHint: "characterId, ou itemId/effectId que o SheetRows saiba seguir",
}

// CampaignRows é a CAMPANHA: `campaigns` e toda `campaign_*`. O dono é a campanha. A ficha copiada para a mesa
// tem `campaignId`, mas é da família dela: a campanha só sabe QUEM está sentado (`campaign_members`).
var CampaignRows = RowFamily{
	name: "campanha",
	owns: func(table string) bool { return table == "campaigns" || strings.HasPrefix(table, "campaign_") },
	ownerOf: func(s rowShape) string {
		switch {
		case s.table == "campaigns":
			return s.table + ".id"
		case slices.Contains(s.columns, "campaignId"):
			return s.table + ".campaignId"
		}
		return ""
	},
	ownerHint: "campaignId",
}

// Owns diz se a tabela é da família. É ela que o guarda do diário cobra.
func (f RowFamily) Owns(table string) bool { return f.owns(table) }

// Row é uma linha de uma tabela da família: a chave primária e a linha inteira, em JSON, com as colunas pelo nome
// do esquema.
type Row struct {
	Table string          `json:"table"`
	Key   json.RawMessage `json:"key"`
	Row   json.RawMessage `json:"row"`
}

// Rows são todas as linhas do dono, tabela a tabela, lidas por `conn` (a transação do comando). É a GÊNESE da linha
// do tempo dele: o estado como estava quando o diário começou a contá-lo.
//
//	rows, err := db.SheetRows.Rows(ctx, conn, characterID)
func (f RowFamily) Rows(ctx context.Context, conn sqlcgen.DBTX, ownerID int64) ([]Row, error) {
	shapes, err := f.shapes(ctx, conn)
	if err != nil {
		return nil, err
	}
	var out []Row
	for _, s := range shapes {
		query := fmt.Sprintf("SELECT %s, %s FROM %s WHERE %s = ? ORDER BY rowid",
			jsonObjectOf(s.table, s.key), jsonObjectOf(s.table, s.columns), s.table, f.ownerOf(s))
		rows, err := conn.QueryContext(ctx, query, ownerID)
		if err != nil {
			return nil, fmt.Errorf("ler as linhas de %s da %s %d: %w", s.table, f.name, ownerID, err)
		}
		for rows.Next() {
			var key, row string
			if err := rows.Scan(&key, &row); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, Row{Table: s.table, Key: json.RawMessage(key), Row: json.RawMessage(row)})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// rowShape é a forma de uma tabela da família: as colunas na ordem do esquema e as da chave primária.
type rowShape struct {
	table   string
	columns []string
	key     []string
}

func (f RowFamily) shapes(ctx context.Context, conn sqlcgen.DBTX) ([]rowShape, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listar as tabelas da %s: %w", f.name, err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		if f.owns(name) {
			tables = append(tables, name)
		}
	}
	rows.Close()
	// Uma leitura que para no meio daria uma gênese com tabelas a menos, gravada como o estado inicial para sempre.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar as tabelas da %s: %w", f.name, err)
	}
	shapes := make([]rowShape, 0, len(tables))
	for _, table := range tables {
		shape, err := f.shapeOf(ctx, conn, table)
		if err != nil {
			return nil, err
		}
		shapes = append(shapes, shape)
	}
	return shapes, nil
}

func (f RowFamily) shapeOf(ctx context.Context, conn sqlcgen.DBTX, table string) (rowShape, error) {
	rows, err := conn.QueryContext(ctx, `SELECT name, pk, type FROM pragma_table_info(?) ORDER BY cid`, table)
	if err != nil {
		return rowShape{}, fmt.Errorf("ler as colunas de %s: %w", table, err)
	}
	defer rows.Close()
	shape := rowShape{table: table}
	keyAt := map[string]int{}
	for rows.Next() {
		var name, kind string
		var pk int
		if err := rows.Scan(&name, &pk, &kind); err != nil {
			return rowShape{}, err
		}
		if strings.EqualFold(kind, "BLOB") {
			return rowShape{}, fmt.Errorf("a coluna %s.%s é BLOB, e a gênese da %s a lê por json_object, que não a aceita",
				table, name, f.name)
		}
		shape.columns = append(shape.columns, name)
		if pk > 0 {
			shape.key = append(shape.key, name)
			keyAt[name] = pk
		}
	}
	if err := rows.Err(); err != nil {
		return rowShape{}, fmt.Errorf("ler as colunas de %s: %w", table, err)
	}
	slices.SortFunc(shape.key, func(a, b string) int { return keyAt[a] - keyAt[b] })
	// Sem chave primária, todas as linhas do dono teriam o mesmo lugar no estado refeito, e a última apagaria as
	// outras.
	if len(shape.key) == 0 {
		return rowShape{}, fmt.Errorf("a tabela %s da %s não tem chave primária, e o estado refeito separa as linhas "+
			"do dono por ela: declare uma (PRIMARY KEY)", table, f.name)
	}
	if f.ownerOf(shape) == "" {
		return rowShape{}, fmt.Errorf("a tabela %s da %s não chega ao dono: ela precisa de %s", table, f.name,
			f.ownerHint)
	}
	return shape, nil
}

func jsonObjectOf(table string, columns []string) string {
	pairs := make([]string, len(columns))
	for i, c := range columns {
		pairs[i] = fmt.Sprintf("'%s', %s.%s", c, table, c)
	}
	return "json_object(" + strings.Join(pairs, ", ") + ")"
}
